package tlsutil

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func CaricaConfigMTLS(percorsoCA, percorsoCert, percorsoChiave string, latoServer bool, nomeServer string) (*tls.Config, error) {
	caPEM, err := os.ReadFile(percorsoCA)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("tlsutil: certificato CA non valido")
	}
	coppia, err := tls.LoadX509KeyPair(percorsoCert, percorsoChiave)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{coppia},
	}
	if latoServer {
		cfg.ClientCAs = pool
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
	} else {
		cfg.RootCAs = pool
		cfg.ServerName = nomeServer
	}
	return cfg, nil
}

func GeneraCertificatiMTLS(ipVPS, cartella string) error {
	if err := os.MkdirAll(cartella, 0700); err != nil {
		return err
	}
	chiaveCA, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	modCA := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "CA Locale Unisci Connessioni"},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	derCA, err := x509.CreateCertificate(rand.Reader, modCA, modCA, &chiaveCA.PublicKey, chiaveCA)
	if err != nil {
		return err
	}
	certCA, err := x509.ParseCertificate(derCA)
	if err != nil {
		return err
	}
	if err := scriviBloccoPEM(filepath.Join(cartella, "ca.crt"), "CERTIFICATE", derCA, 0644); err != nil {
		return err
	}

	if err := creaFoglia(certCA, chiaveCA, "unisci-server", net.ParseIP(ipVPS), true,
		filepath.Join(cartella, "server.crt"), filepath.Join(cartella, "server.key")); err != nil {
		return err
	}
	return creaFoglia(certCA, chiaveCA, "unisci-client", nil, false,
		filepath.Join(cartella, "client.crt"), filepath.Join(cartella, "client.key"))
}

func creaFoglia(ca *x509.Certificate, chiaveCA *ecdsa.PrivateKey, nome string, ip net.IP, server bool, fileCert, fileKey string) error {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	seriale, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	uso := x509.ExtKeyUsageClientAuth
	if server {
		uso = x509.ExtKeyUsageServerAuth
	}
	mod := &x509.Certificate{
		SerialNumber: seriale,
		Subject:      pkix.Name{CommonName: nome},
		NotBefore:    time.Now().Add(-1 * time.Hour),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{uso},
		DNSNames:     []string{nome},
	}
	if ip != nil {
		mod.IPAddresses = []net.IP{ip}
	}
	der, err := x509.CreateCertificate(rand.Reader, mod, ca, &priv.PublicKey, chiaveCA)
	if err != nil {
		return err
	}
	if err := scriviBloccoPEM(fileCert, "CERTIFICATE", der, 0644); err != nil {
		return err
	}
	rawKey, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return err
	}
	return scriviBloccoPEM(fileKey, "EC PRIVATE KEY", rawKey, 0600)
}

func scriviBloccoPEM(percorso, tipo string, dati []byte, perm os.FileMode) error {
	f, err := os.OpenFile(percorso, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer f.Close()
	return pem.Encode(f, &pem.Block{Type: tipo, Bytes: dati})
}
