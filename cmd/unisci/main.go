package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ciraolone/combine-connections/pkg/pac"
	"github.com/ciraolone/combine-connections/pkg/protocollo"
	"github.com/ciraolone/combine-connections/pkg/sicurezza"
	"github.com/ciraolone/combine-connections/pkg/smistatore"
	"github.com/ciraolone/combine-connections/pkg/tlsutil"
	"github.com/ciraolone/combine-connections/pkg/vincolo"
)

type ConfigScheda struct {
	NomeScheda string                   `json:"nome_scheda"`
	Modalita   smistatore.ModalitaLinea `json:"modalita"`
	MaxMbps    float64                  `json:"max_mbps"`
	LimiteMB   uint64                   `json:"limite_mb"`
}

type ConfigClient struct {
	IndirizzoVPS   string         `json:"indirizzo_vps"`
	ProxyLocale    string         `json:"proxy_locale"`
	PannelloLocale string         `json:"pannello_locale"`
	CanaliPerLinea int            `json:"canali_per_linea"`
	PercorsoCA     string         `json:"percorso_ca"`
	PercorsoCert   string         `json:"percorso_cert"`
	PercorsoChiave string         `json:"percorso_chiave"`
	SitiDiretti    []string       `json:"siti_diretti"`
	Linee          []ConfigScheda `json:"linee"`
}

func leggiJSONSenzaBOM(percorso string, dest any) error {
	dati, err := os.ReadFile(percorso)
	if err != nil {
		return err
	}
	dati = bytes.TrimPrefix(dati, []byte{0xEF, 0xBB, 0xBF})
	return json.Unmarshal(dati, dest)
}

func cercaSchedaEIPv4(nome string) (*net.Interface, net.IP, *net.IPNet, error) {
	ifi, err := net.InterfaceByName(nome)
	if err != nil {
		return nil, nil, nil, err
	}
	if (ifi.Flags & net.FlagUp) == 0 {
		return nil, nil, nil, fmt.Errorf("scheda %s non attiva", nome)
	}
	addrs, err := ifi.Addrs()
	if err != nil {
		return nil, nil, nil, err
	}
	for _, a := range addrs {
		reteIP, ok := a.(*net.IPNet)
		if ok && reteIP.IP.To4() != nil {
			return ifi, reteIP.IP.To4(), reteIP, nil
		}
	}
	return nil, nil, nil, fmt.Errorf("nessun indirizzo IPv4 sulla scheda %s", nome)
}

func eseguiDiagnostica() {
	schede, err := net.Interfaces()
	if err != nil {
		log.Fatalf("impossibile leggere le schede di rete: %v", err)
	}
	fmt.Printf("%-22s %-16s %-18s %-20s\n", "NOME SCHEDA", "IP LOCALE", "SOTTORETE LAN", "IP PUBBLICO USCITA")
	fmt.Println(strings.Repeat("-", 80))

	type voceRete struct {
		nome string
		rete *net.IPNet
	}
	var retiViste []voceRete
	ipPubblici := map[string]string{}

	for _, sc := range schede {
		if (sc.Flags&net.FlagUp) == 0 || (sc.Flags&net.FlagLoopback) != 0 {
			continue
		}
		ifi, ip4, rete, err := cercaSchedaEIPv4(sc.Name)
		if err != nil {
			continue
		}
		pub := rilevaIPPubblicoVincolato(ifi, ip4)
		fmt.Printf("%-22s %-16s %-18s %-20s\n", sc.Name, ip4.String(), rete.String(), pub)

		for _, prec := range retiViste {
			if prec.rete.Contains(ip4) || rete.Contains(prec.rete.IP) {
				fmt.Printf("ATTENZIONE SOTTORETE DUPLICATA: '%s' e '%s' usano la stessa fascia LAN (%s). Cambia l'IP LAN di uno dei due router in 192.168.2.1!\n",
					prec.nome, sc.Name, rete.String())
			}
		}
		retiViste = append(retiViste, voceRete{nome: sc.Name, rete: rete})

		if pub != "non raggiungibile" {
			if altra, dup := ipPubblici[pub]; dup {
				fmt.Printf("ATTENZIONE STESSA LINEA: '%s' e '%s' escono con lo stesso IP pubblico (%s). Spegni il Wi-Fi sul telefono o usa due router separati!\n",
					altra, sc.Name, pub)
			} else {
				ipPubblici[pub] = sc.Name
			}
		}
	}
}

func rilevaIPPubblicoVincolato(ifi *net.Interface, ip4 net.IP) string {
	chiamante := vincolo.CreaDialerVincolato(ifi, ip4)
	chiamante.Timeout = 4 * time.Second
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return chiamante.DialContext(ctx, "tcp4", addr)
		},
	}
	cli := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	risp, err := cli.Get("https://api.ipify.org")
	if err != nil {
		return "non raggiungibile"
	}
	defer risp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(risp.Body, 64))
	if err != nil {
		return "non raggiungibile"
	}
	return strings.TrimSpace(string(b))
}

type flussoServer struct {
	mu       sync.Mutex
	remoto   net.Conn
	riordino *protocollo.CodaRiordino
	chiuso   bool
}

type sessioneVPS struct {
	mu     sync.Mutex
	canali []*canaleProtetto
	rr     uint64
	flussi map[uint32]*flussoServer
}

type canaleProtetto struct {
	mu   sync.Mutex
	conn net.Conn
}

func (cp *canaleProtetto) scrivi(p protocollo.Pacchetto) error {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	return protocollo.ScriviPacchetto(cp.conn, p)
}

func avviaServer(args []string) {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	ascolto := fs.String("ascolto", ":8443", "Porta TCP TLS 1.3 reciproco")
	ca := fs.String("ca", "/etc/unisci/ca.crt", "Certificato CA")
	cert := fs.String("cert", "/etc/unisci/server.crt", "Certificato server")
	chiave := fs.String("chiave", "/etc/unisci/server.key", "Chiave privata server")
	_ = fs.Parse(args)

	cfgTLS, err := tlsutil.CaricaConfigMTLS(*ca, *cert, *chiave, true, "")
	if err != nil {
		log.Fatalf("errore mTLS server: %v", err)
	}
	ln, err := tls.Listen("tcp", *ascolto, cfgTLS)
	if err != nil {
		log.Fatalf("impossibile aprire %s: %v", *ascolto, err)
	}
	log.Printf("unisci-server in ascolto su %s (mTLS 1.3, BBR per socket, nessun registro siti)", *ascolto)

	var sessMu sync.Mutex
	sessioni := map[string]*sessioneVPS{}

	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		if tc, ok := c.(*tls.Conn); ok {
			vincolo.OttimizzaSocketServer(tc.NetConn())
		}
		go func(conn net.Conn) {
			cp := &canaleProtetto{conn: conn}
			saluto, err := protocollo.LeggiPacchetto(conn)
			if err != nil || saluto.Tipo != protocollo.TipoSalutoSessione || len(saluto.Dati) < 16 {
				_ = conn.Close()
				return
			}
			idSess := fmt.Sprintf("%x", saluto.Dati[:16])

			sessMu.Lock()
			sess, ok := sessioni[idSess]
			if !ok {
				sess = &sessioneVPS{flussi: make(map[uint32]*flussoServer)}
				sessioni[idSess] = sess
			}
			sess.mu.Lock()
			sess.canali = append(sess.canali, cp)
			sess.mu.Unlock()
			sessMu.Unlock()

			defer func() {
				sess.mu.Lock()
				rimasti := sess.canali[:0]
				for _, x := range sess.canali {
					if x != cp {
						rimasti = append(rimasti, x)
					}
				}
				sess.canali = rimasti
				sess.mu.Unlock()
				_ = conn.Close()
			}()

			gestisciCanaleVPS(sess, cp)
		}(c)
	}
}

func (s *sessioneVPS) inviaAlClient(p protocollo.Pacchetto) error {
	s.mu.Lock()
	if len(s.canali) == 0 {
		s.mu.Unlock()
		return io.ErrClosedPipe
	}
	idx := atomic.AddUint64(&s.rr, 1) % uint64(len(s.canali))
	bersaglio := s.canali[idx]
	s.mu.Unlock()
	return bersaglio.scrivi(p)
}

func gestisciCanaleVPS(sess *sessioneVPS, cp *canaleProtetto) {
	for {
		p, err := protocollo.LeggiPacchetto(cp.conn)
		if err != nil {
			return
		}
		switch p.Tipo {
		case protocollo.TipoBattitoCanale:
			_ = cp.scrivi(protocollo.Pacchetto{Tipo: protocollo.TipoRispostaCanale, Dati: p.Dati})

		case protocollo.TipoApriFlusso:
			dest := string(p.Dati)
			go apriFlussoRemotoSicuro(sess, p.FlussoID, dest)

		case protocollo.TipoDatiFlusso:
			sess.mu.Lock()
			fl, ok := sess.flussi[p.FlussoID]
			sess.mu.Unlock()
			if !ok {
				continue
			}
			fl.mu.Lock()
			pronti, fine, err := fl.riordino.InserisciDati(p.Seq, p.Dati)
			if err != nil || fl.chiuso {
				fl.mu.Unlock()
				chiudiFlussoVPS(sess, p.FlussoID)
				continue
			}
			for _, b := range pronti {
				if _, werr := fl.remoto.Write(b); werr != nil {
					fl.chiuso = true
					break
				}
			}
			if fine {
				if tc, ok := fl.remoto.(*net.TCPConn); ok {
					_ = tc.CloseWrite()
				}
			}
			chiuso := fl.chiuso
			fl.mu.Unlock()
			if chiuso {
				chiudiFlussoVPS(sess, p.FlussoID)
			}

		case protocollo.TipoChiudiFlusso:
			sess.mu.Lock()
			fl, ok := sess.flussi[p.FlussoID]
			sess.mu.Unlock()
			if ok {
				fl.mu.Lock()
				if fl.riordino.SegnaFineFlusso(p.Seq) {
					if tc, ok := fl.remoto.(*net.TCPConn); ok {
						_ = tc.CloseWrite()
					}
				}
				fl.mu.Unlock()
			}

		case protocollo.TipoRifiutaFlusso:
			chiudiFlussoVPS(sess, p.FlussoID)
		}
	}
}

func apriFlussoRemotoSicuro(sess *sessioneVPS, fid uint32, dest string) {
	remoto, err := sicurezza.ConnettiDestinazionePubblica(context.Background(), dest, 8*time.Second)
	if err != nil {
		_ = sess.inviaAlClient(protocollo.Pacchetto{Tipo: protocollo.TipoRifiutaFlusso, FlussoID: fid})
		return
	}
	fl := &flussoServer{remoto: remoto, riordino: protocollo.NuovaCodaRiordino(4096)}
	sess.mu.Lock()
	sess.flussi[fid] = fl
	sess.mu.Unlock()

	buf := make([]byte, protocollo.MaxCaricoDati)
	var seq uint32
	for {
		n, err := remoto.Read(buf)
		if n > 0 {
			copia := make([]byte, n)
			copy(copia, buf[:n])
			if serr := sess.inviaAlClient(protocollo.Pacchetto{
				Tipo: protocollo.TipoDatiFlusso, FlussoID: fid, Seq: seq, Dati: copia,
			}); serr != nil {
				chiudiFlussoVPS(sess, fid)
				return
			}
			seq++
		}
		if err != nil {
			break
		}
	}
	_ = sess.inviaAlClient(protocollo.Pacchetto{Tipo: protocollo.TipoChiudiFlusso, FlussoID: fid, Seq: seq})
	chiudiFlussoVPS(sess, fid)
}

func chiudiFlussoVPS(sess *sessioneVPS, fid uint32) {
	sess.mu.Lock()
	fl, ok := sess.flussi[fid]
	if ok {
		delete(sess.flussi, fid)
	}
	sess.mu.Unlock()
	if ok && fl.remoto != nil {
		_ = fl.remoto.Close()
	}
}

type motoreClient struct {
	cfg        ConfigClient
	cfgTLS     *tls.Config
	idSessione [16]byte
	attivo     atomic.Bool
	sm         *smistatore.Smistatore
	poolMu     sync.RWMutex
	pool       map[string][]*canaleProtetto
	rrLinea    atomic.Uint64
	flussiMu   sync.RWMutex
	flussi     map[uint32]*flussoClient
	prossimoID atomic.Uint32
	sitiMu     sync.RWMutex
	sitiDir    []string
}

type flussoClient struct {
	mu       sync.Mutex
	locale   net.Conn
	riordino *protocollo.CodaRiordino
	chiuso   bool
}

func avviaClient(args []string) {
	fs := flag.NewFlagSet("client", flag.ExitOnError)
	percorso := fs.String("config", "./config.json", "File di configurazione JSON")
	_ = fs.Parse(args)

	var cfg ConfigClient
	if err := leggiJSONSenzaBOM(*percorso, &cfg); err != nil {
		log.Fatalf("errore lettura %s: %v", *percorso, err)
	}
	if cfg.ProxyLocale == "" {
		cfg.ProxyLocale = "127.0.0.1:1080"
	}
	if cfg.PannelloLocale == "" {
		cfg.PannelloLocale = "127.0.0.1:1081"
	}
	if cfg.CanaliPerLinea <= 0 {
		cfg.CanaliPerLinea = 16
	}

	cfgTLS, err := tlsutil.CaricaConfigMTLS(cfg.PercorsoCA, cfg.PercorsoCert, cfg.PercorsoChiave, false, "unisci-server")
	if err != nil {
		log.Fatalf("errore mTLS client: %v", err)
	}

	var cfgsLinee []smistatore.ConfigLinea
	for _, l := range cfg.Linee {
		cfgsLinee = append(cfgsLinee, smistatore.ConfigLinea{
			NomeScheda: l.NomeScheda,
			Modalita:   l.Modalita,
			MaxMbps:    l.MaxMbps,
			LimiteMB:   l.LimiteMB,
		})
	}

	mc := &motoreClient{
		cfg:     cfg,
		cfgTLS:  cfgTLS,
		sm:      smistatore.Nuovo(cfgsLinee),
		pool:    make(map[string][]*canaleProtetto),
		flussi:  make(map[uint32]*flussoClient),
		sitiDir: append([]string{}, cfg.SitiDiretti...),
	}
	_, _ = rand.Read(mc.idSessione[:])
	mc.attivo.Store(true)

	for _, l := range cfg.Linee {
		for idx := 0; idx < cfg.CanaliPerLinea; idx++ {
			go mc.mantieniCanaleSingolo(l.NomeScheda, idx == 0)
		}
	}

	go mc.avviaPannelloLocale()

	ln, err := net.Listen("tcp", cfg.ProxyLocale)
	if err != nil {
		log.Fatalf("impossibile aprire il proxy locale %s: %v", cfg.ProxyLocale, err)
	}
	avvioTS := time.Now().Unix()
	log.Printf("unisci-client attivo! Proxy HTTP/SOCKS5: %s | URL PAC: http://%s/proxy.pac?t=%d | Pannello: http://%s",
		cfg.ProxyLocale, cfg.ProxyLocale, avvioTS, cfg.PannelloLocale)

	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		go mc.smistaConnessioneLocale(c)
	}
}

func (mc *motoreClient) mantieniCanaleSingolo(nomeScheda string, inviaBattito bool) {
	for {
		if !mc.attivo.Load() {
			time.Sleep(1 * time.Second)
			continue
		}
		ifi, ip4, _, err := cercaSchedaEIPv4(nomeScheda)
		if err != nil {
			mc.sm.RegistraCadutaLinea(nomeScheda, time.Now())
			time.Sleep(2 * time.Second)
			continue
		}
		chiamante := vincolo.CreaDialerVincolato(ifi, ip4)
		chiamante.Timeout = 4 * time.Second
		rawTLS, err := tls.DialWithDialer(chiamante, "tcp4", mc.cfg.IndirizzoVPS, mc.cfgTLS)
		if err != nil {
			mc.sm.RegistraCadutaLinea(nomeScheda, time.Now())
			time.Sleep(2 * time.Second)
			continue
		}

		saluto := append([]byte{}, mc.idSessione[:]...)
		saluto = append(saluto, []byte(nomeScheda)...)
		cp := &canaleProtetto{conn: rawTLS}
		if err := cp.scrivi(protocollo.Pacchetto{Tipo: protocollo.TipoSalutoSessione, Dati: saluto}); err != nil {
			_ = rawTLS.Close()
			time.Sleep(2 * time.Second)
			continue
		}

		mc.poolMu.Lock()
		mc.pool[nomeScheda] = append(mc.pool[nomeScheda], cp)
		mc.poolMu.Unlock()

		_ = cp.scrivi(protocollo.Pacchetto{
			Tipo: protocollo.TipoBattitoCanale,
			Dati: protocollo.CodificaUint64(uint64(time.Now().UnixNano())),
		})

		fine := make(chan struct{})
		if inviaBattito {
			go func() {
				t := time.NewTicker(250 * time.Millisecond)
				defer t.Stop()
				for {
					select {
					case <-fine:
						return
					case ora := <-t.C:
						if err := cp.scrivi(protocollo.Pacchetto{
							Tipo: protocollo.TipoBattitoCanale,
							Dati: protocollo.CodificaUint64(uint64(ora.UnixNano())),
						}); err != nil {
							_ = rawTLS.Close()
							return
						}
					}
				}
			}()
		}

		mc.leggiDalServer(nomeScheda, rawTLS)
		close(fine)

		mc.poolMu.Lock()
		lista := mc.pool[nomeScheda]
		nuova := lista[:0]
		for _, x := range lista {
			if x != cp {
				nuova = append(nuova, x)
			}
		}
		mc.pool[nomeScheda] = nuova
		rimasti := len(nuova)
		mc.poolMu.Unlock()

		if rimasti == 0 {
			mc.sm.RegistraCadutaLinea(nomeScheda, time.Now())
		}
		_ = rawTLS.Close()
		time.Sleep(1 * time.Second)
	}
}

func (mc *motoreClient) leggiDalServer(nomeScheda string, conn net.Conn) {
	for {
		p, err := protocollo.LeggiPacchetto(conn)
		if err != nil {
			return
		}
		switch p.Tipo {
		case protocollo.TipoRispostaCanale:
			if inviato, ok := protocollo.DecodificaUint64(p.Dati); ok {
				rtt := time.Duration(time.Now().UnixNano() - int64(inviato))
				if rtt > 0 && rtt < 10*time.Second {
					mc.sm.RegistraBattito(nomeScheda, rtt, time.Now())
				}
			}
		case protocollo.TipoDatiFlusso:
			mc.flussiMu.RLock()
			fl, ok := mc.flussi[p.FlussoID]
			mc.flussiMu.RUnlock()
			if !ok {
				continue
			}
			fl.mu.Lock()
			pronti, fine, err := fl.riordino.InserisciDati(p.Seq, p.Dati)
			if err != nil || fl.chiuso {
				fl.mu.Unlock()
				mc.chiudiFlussoLocale(p.FlussoID)
				continue
			}
			for _, b := range pronti {
				if _, werr := fl.locale.Write(b); werr != nil {
					fl.chiuso = true
					break
				}
			}
			chiuso := fl.chiuso || fine
			fl.mu.Unlock()
			if chiuso {
				mc.chiudiFlussoLocale(p.FlussoID)
			}
		case protocollo.TipoChiudiFlusso:
			mc.flussiMu.RLock()
			fl, ok := mc.flussi[p.FlussoID]
			mc.flussiMu.RUnlock()
			if ok {
				fl.mu.Lock()
				fine := fl.riordino.SegnaFineFlusso(p.Seq)
				fl.mu.Unlock()
				if fine {
					mc.chiudiFlussoLocale(p.FlussoID)
				}
			}
		case protocollo.TipoRifiutaFlusso:
			mc.chiudiFlussoLocale(p.FlussoID)
		}
	}
}

func (mc *motoreClient) inviaSuTunnel(p protocollo.Pacchetto) error {
	nomeScheda, err := mc.sm.ScegliLinea(len(p.Dati), time.Now())
	if err != nil {
		return err
	}
	defer mc.sm.CompletaInvio(nomeScheda, len(p.Dati))

	mc.poolMu.RLock()
	canali := mc.pool[nomeScheda]
	if len(canali) == 0 {
		mc.poolMu.RUnlock()
		return io.ErrClosedPipe
	}
	idx := mc.rrLinea.Add(1) % uint64(len(canali))
	scelto := canali[idx]
	mc.poolMu.RUnlock()

	return scelto.scrivi(p)
}

func (mc *motoreClient) smistaConnessioneLocale(c net.Conn) {
	lettore := bufio.NewReader(c)
	primo, err := lettore.Peek(1)
	if err != nil {
		_ = c.Close()
		return
	}
	if primo[0] == 0x05 {
		mc.gestisciSOCKS5(c, lettore)
		return
	}
	mc.gestisciHTTPoPAC(c, lettore)
}

func (mc *motoreClient) gestisciHTTPoPAC(c net.Conn, r *bufio.Reader) {
	req, err := http.ReadRequest(r)
	if err != nil {
		_ = c.Close()
		return
	}
	if strings.HasPrefix(req.URL.Path, "/proxy.pac") {
		mc.sitiMu.RLock()
		script := pac.GeneraScriptPAC(mc.cfg.ProxyLocale, mc.sitiDir)
		mc.sitiMu.RUnlock()
		risp := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/x-ns-proxy-autoconfig\r\nCache-Control: no-store\r\nContent-Length: %d\r\n\r\n%s",
			len(script), script)
		_, _ = c.Write([]byte(risp))
		_ = c.Close()
		return
	}

	if req.Method == http.MethodConnect {
		dest := req.Host
		if !strings.Contains(dest, ":") {
			dest += ":443"
		}
		_, _ = c.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
		mc.inoltraFlussoApplicativo(c, r, dest)
		return
	}

	dest := req.Host
	if !strings.Contains(dest, ":") {
		dest += ":80"
	}
	var primoBlocco bytes.Buffer
	_ = req.Write(&primoBlocco)
	mc.inoltraFlussoConPrefisso(c, r, dest, primoBlocco.Bytes())
}

func (mc *motoreClient) gestisciSOCKS5(c net.Conn, r *bufio.Reader) {
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		_ = c.Close()
		return
	}
	metodi := make([]byte, int(h[1]))
	if _, err := io.ReadFull(r, metodi); err != nil {
		_ = c.Close()
		return
	}
	_, _ = c.Write([]byte{0x05, 0x00})

	var req [4]byte
	if _, err := io.ReadFull(r, req[:]); err != nil || req[1] != 0x01 {
		_ = c.Close()
		return
	}
	var host string
	switch req[3] {
	case 0x01:
		var ip [4]byte
		_, _ = io.ReadFull(r, ip[:])
		host = net.IP(ip[:]).String()
	case 0x03:
		var l [1]byte
		_, _ = io.ReadFull(r, l[:])
		d := make([]byte, int(l[0]))
		_, _ = io.ReadFull(r, d)
		host = string(d)
	case 0x04:
		var ip [16]byte
		_, _ = io.ReadFull(r, ip[:])
		host = net.IP(ip[:]).String()
	default:
		_ = c.Close()
		return
	}
	var pBuf [2]byte
	if _, err := io.ReadFull(r, pBuf[:]); err != nil {
		_ = c.Close()
		return
	}
	porta := binary.BigEndian.Uint16(pBuf[:])
	_, _ = c.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
	mc.inoltraFlussoApplicativo(c, r, net.JoinHostPort(host, fmt.Sprintf("%d", porta)))
}

func (mc *motoreClient) inoltraFlussoApplicativo(c net.Conn, r io.Reader, dest string) {
	mc.inoltraFlussoConPrefisso(c, r, dest, nil)
}

func (mc *motoreClient) inoltraFlussoConPrefisso(c net.Conn, r io.Reader, dest string, prefisso []byte) {
	if !mc.attivo.Load() {
		rem, err := net.DialTimeout("tcp", dest, 6*time.Second)
		if err != nil {
			_ = c.Close()
			return
		}
		defer rem.Close()
		defer c.Close()
		if len(prefisso) > 0 {
			_, _ = rem.Write(prefisso)
		}
		go io.Copy(rem, r)
		_, _ = io.Copy(c, rem)
		return
	}

	fid := mc.prossimoID.Add(1)
	mc.flussiMu.Lock()
	mc.flussi[fid] = &flussoClient{locale: c, riordino: protocollo.NuovaCodaRiordino(4096)}
	mc.flussiMu.Unlock()

	if err := mc.inviaSuTunnel(protocollo.Pacchetto{
		Tipo: protocollo.TipoApriFlusso, FlussoID: fid, Dati: []byte(dest),
	}); err != nil {
		mc.chiudiFlussoLocale(fid)
		return
	}

	var seq uint32
	for len(prefisso) > 0 {
		n := len(prefisso)
		if n > protocollo.MaxCaricoDati {
			n = protocollo.MaxCaricoDati
		}
		_ = mc.inviaSuTunnel(protocollo.Pacchetto{
			Tipo: protocollo.TipoDatiFlusso, FlussoID: fid, Seq: seq, Dati: prefisso[:n],
		})
		seq++
		prefisso = prefisso[n:]
	}

	buf := make([]byte, protocollo.MaxCaricoDati)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			copia := make([]byte, n)
			copy(copia, buf[:n])
			if serr := mc.inviaSuTunnel(protocollo.Pacchetto{
				Tipo: protocollo.TipoDatiFlusso, FlussoID: fid, Seq: seq, Dati: copia,
			}); serr != nil {
				mc.chiudiFlussoLocale(fid)
				return
			}
			seq++
		}
		if err != nil {
			break
		}
	}
	_ = mc.inviaSuTunnel(protocollo.Pacchetto{Tipo: protocollo.TipoChiudiFlusso, FlussoID: fid, Seq: seq})
}

func (mc *motoreClient) chiudiFlussoLocale(fid uint32) {
	mc.flussiMu.Lock()
	fl, ok := mc.flussi[fid]
	if ok {
		delete(mc.flussi, fid)
	}
	mc.flussiMu.Unlock()
	if ok && fl.locale != nil {
		_ = fl.locale.Close()
	}
}

func (mc *motoreClient) avviaPannelloLocale() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/stato", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mc.sitiMu.RLock()
		siti := append([]string{}, mc.sitiDir...)
		mc.sitiMu.RUnlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"attivo":       mc.attivo.Load(),
			"linee":        mc.sm.Statistiche(time.Now()),
			"siti_diretti": siti,
		})
	})
	mux.HandleFunc("/api/interruttore", func(w http.ResponseWriter, r *http.Request) {
		mc.attivo.Store(!mc.attivo.Load())
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/modalita", func(w http.ResponseWriter, r *http.Request) {
		scheda := r.URL.Query().Get("scheda")
		mod := smistatore.ModalitaLinea(r.URL.Query().Get("mod"))
		if scheda != "" && (mod == smistatore.ModalitaAttiva || mod == smistatore.ModalitaRiserva || mod == smistatore.ModalitaSpenta) {
			mc.sm.ImpostaModalita(scheda, mod)
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html lang="it"><head><meta charset="utf-8"><title>Unisci Connessioni</title>
<style>body{font-family:system-ui,sans-serif;max-width:720px;margin:2rem auto;padding:0 1rem;background:#f8fafc;color:#0f172a}
.card{background:#fff;border-radius:12px;padding:1.25rem;box-shadow:0 1px 3px rgba(0,0,0,.1);margin-bottom:1rem}
button{padding:.5rem .9rem;border-radius:8px;border:1px solid #cbd5e1;cursor:pointer;background:#0284c7;color:#fff;font-weight:600}
table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:.5rem;border-bottom:1px solid #e2e8f0}</style></head>
<body><div class="card"><h2>Pannello Unisci Connessioni</h2>
<p>Stato unione: <strong id="stato">...</strong> <button onclick="fetch('/api/interruttore').then(aggiorna)">Accendi / Spegni</button></p></div>
<div class="card"><h3>Stato delle linee</h3><table><thead><tr><th>Scheda</th><th>Stato</th><th>Ping</th><th>Dati usati</th><th>Modalità</th></tr></thead><tbody id="righe"></tbody></table></div>
<script>
async function cambia(s,m){await fetch('/api/modalita?scheda='+encodeURIComponent(s)+'&mod='+m);aggiorna();}
async function aggiorna(){
  const r=await (await fetch('/api/stato')).json();
  document.getElementById('stato').textContent=r.attivo?'ATTIVO (linee unite)':'SPENTO (navigazione diretta)';
  const tb=document.getElementById('righe');tb.innerHTML='';
  for(const l of r.linee){
    const tr=document.createElement('tr');
    tr.innerHTML='<td>'+l.nome_scheda+'</td><td>'+(l.viva?'Connessa':'Assente')+'</td><td>'+l.ping_ms+' ms</td><td>'+l.totale_mb+' MB</td>'+
      '<td><select onchange="cambia(\''+l.nome_scheda+'\',this.value)">'+
      ['attiva','riserva','spenta'].map(m=>'<option value="'+m+'"'+(l.modalita===m?' selected':'')+'>'+m+'</option>').join('')+'</select></td>';
    tb.appendChild(tr);
  }
}
setInterval(aggiorna,1500);aggiorna();
</script></body></html>`))
	})
	_ = http.ListenAndServe(mc.cfg.PannelloLocale, mux)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Utilizzo: unisci <server | client | diagnostica | genera-certificati>")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "diagnostica":
		eseguiDiagnostica()
	case "genera-certificati":
		fs := flag.NewFlagSet("genera-certificati", flag.ExitOnError)
		ip := fs.String("ip-vps", "127.0.0.1", "IP pubblico della VPS")
		dir := fs.String("cartella", "./certs", "Cartella certificati")
		_ = fs.Parse(os.Args[2:])
		if err := tlsutil.GeneraCertificatiMTLS(*ip, *dir); err != nil {
			log.Fatalf("errore creazione certificati: %v", err)
		}
		fmt.Printf("Certificati TLS 1.3 reciproci creati con successo in %s\n", *dir)
	case "server":
		avviaServer(os.Args[2:])
	case "client":
		avviaClient(os.Args[2:])
	default:
		log.Fatalf("comando sconosciuto: %s", os.Args[1])
	}
}
