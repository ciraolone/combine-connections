package sicurezza

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"
)

var ErrIndirizzoNonPubblico = errors.New("sicurezza: rifiutata connessione verso indirizzo non pubblico")

var blocchiRiservati []*net.IPNet

func init() {
	cidrs := []string{
		"0.0.0.0/8",
		"10.0.0.0/8",
		"100.64.0.0/10",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"172.16.0.0/12",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"192.168.0.0/16",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"224.0.0.0/4",
		"240.0.0.0/4",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
		"ff00::/8",
	}
	for _, c := range cidrs {
		_, rete, err := net.ParseCIDR(c)
		if err == nil {
			blocchiRiservati = append(blocchiRiservati, rete)
		}
	}
}

func IndirizzoPubblicoSicuro(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	for _, rete := range blocchiRiservati {
		if rete.Contains(ip) {
			return false
		}
	}
	return true
}

func ConnettiDestinazionePubblica(ctx context.Context, destinazione string, timeout time.Duration) (net.Conn, error) {
	host, porta, err := net.SplitHostPort(destinazione)
	if err != nil {
		return nil, err
	}
	risolutore := net.Resolver{}
	ctxDNS, annulla := context.WithTimeout(ctx, timeout)
	defer annulla()

	ips, err := risolutore.LookupIPAddr(ctxDNS, host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("risoluzione fallita: %w", err)
	}
	var ipScelto net.IP
	for _, candidato := range ips {
		if !IndirizzoPubblicoSicuro(candidato.IP) {
			return nil, ErrIndirizzoNonPubblico
		}
		if ipScelto == nil {
			ipScelto = candidato.IP
		}
	}
	chiamante := net.Dialer{Timeout: timeout}
	return chiamante.DialContext(ctx, "tcp", net.JoinHostPort(ipScelto.String(), porta))
}
