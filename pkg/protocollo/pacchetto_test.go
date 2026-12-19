package protocollo

import "testing"

func TestChiusuraOrdinataNonTroncaDatiSuLineaLenta(t *testing.T) {
	coda := NuovaCodaRiordino(64)

	if fine := coda.SegnaFineFlusso(2); fine {
		t.Fatalf("il flusso non deve chiudersi finché mancano i blocchi 0 e 1")
	}

	pronti, fine, err := coda.InserisciDati(1, []byte("secondo"))
	if err != nil || len(pronti) != 0 || fine {
		t.Fatalf("attesa sospensione finché manca il blocco 0")
	}

	pronti, fine, err = coda.InserisciDati(0, []byte("primo"))
	if err != nil || len(pronti) != 2 || !fine {
		t.Fatalf("all'arrivo del blocco 0 devono uscire entrambi i blocchi e scattare la chiusura ordinata")
	}
	if string(pronti[0]) != "primo" || string(pronti[1]) != "secondo" {
		t.Fatalf("ordine dati errato")
	}
}
