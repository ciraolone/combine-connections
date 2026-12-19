package sicurezza

import (
	"net"
	"testing"
)

func TestBloccoIndirizziPrivatiECGNAT(t *testing.T) {
	vietati := []string{"127.0.0.1", "10.0.0.5", "192.168.1.1", "172.20.0.1", "100.64.12.5", "169.254.169.254", "::1", "fe80::1"}
	for _, s := range vietati {
		if IndirizzoPubblicoSicuro(net.ParseIP(s)) {
			t.Fatalf("l'indirizzo riservato %s doveva essere rifiutato", s)
		}
	}
	pubblici := []string{"1.1.1.1", "8.8.8.8", "93.184.216.34"}
	for _, s := range pubblici {
		if !IndirizzoPubblicoSicuro(net.ParseIP(s)) {
			t.Fatalf("l'indirizzo pubblico %s doveva essere accettato", s)
		}
	}
}
