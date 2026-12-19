package smistatore

import (
	"testing"
	"time"
)

func TestTreConnessioniConTerzaLineaPiuLentaOltre40MsContribuisconoTutte(t *testing.T) {
	ora := time.Now()
	sm := Nuovo([]ConfigLinea{
		{NomeScheda: "Ethernet-WindTre", Modalita: ModalitaAttiva, MaxMbps: 340},
		{NomeScheda: "Ethernet-Vodafone", Modalita: ModalitaAttiva, MaxMbps: 260},
		{NomeScheda: "USB-Telefono", Modalita: ModalitaAttiva, MaxMbps: 150},
	})

	sm.RegistraBattito("Ethernet-WindTre", 30*time.Millisecond, ora)
	sm.RegistraBattito("Ethernet-Vodafone", 38*time.Millisecond, ora)
	sm.RegistraBattito("USB-Telefono", 85*time.Millisecond, ora)

	conteggi := map[string]int{}
	for i := 0; i < 300; i++ {
		nome, err := sm.ScegliLinea(16*1024, ora)
		if err != nil {
			t.Fatalf("errore imprevisto: %v", err)
		}
		conteggi[nome]++
	}
	for _, n := range []string{"Ethernet-WindTre", "Ethernet-Vodafone", "USB-Telefono"} {
		if conteggi[n] == 0 {
			t.Fatalf("la terza connessione %s è rimasta inutilizzata invece di sommarsi", n)
		}
	}
}

func TestCambioIPWindTreQuattroOreNonMetteInPausaUnicaLinea(t *testing.T) {
	t0 := time.Now()
	sm := Nuovo([]ConfigLinea{
		{NomeScheda: "Ethernet-WindTre", Modalita: ModalitaAttiva, MaxMbps: 300},
		{NomeScheda: "Ethernet-Vodafone", Modalita: ModalitaAttiva, MaxMbps: 250},
	})

	sm.RegistraBattito("Ethernet-WindTre", 32*time.Millisecond, t0)

	sm.RegistraCadutaLinea("Ethernet-WindTre", t0.Add(15*time.Second))
	sm.RegistraCadutaLinea("Ethernet-WindTre", t0.Add(30*time.Second))
	sm.RegistraCadutaLinea("Ethernet-WindTre", t0.Add(45*time.Second))

	tRitorno := t0.Add(48 * time.Second)
	sm.RegistraBattito("Ethernet-WindTre", 34*time.Millisecond, tRitorno)

	scelta, err := sm.ScegliLinea(16*1024, tRitorno)
	if err != nil || scelta != "Ethernet-WindTre" {
		t.Fatalf("l'unica linea presente è rimasta bloccata in pausa punitiva: scelta=%s err=%v", scelta, err)
	}
}

func TestTelefonoSoloRiservaConsumoZeroFinchePrincipaleTiene(t *testing.T) {
	ora := time.Now()
	sm := Nuovo([]ConfigLinea{
		{NomeScheda: "Ethernet-Principale", Modalita: ModalitaAttiva, MaxMbps: 250},
		{NomeScheda: "USB-Hotspot", Modalita: ModalitaRiserva, MaxMbps: 180},
	})
	sm.RegistraBattito("Ethernet-Principale", 30*time.Millisecond, ora)
	sm.RegistraBattito("USB-Hotspot", 35*time.Millisecond, ora)

	for i := 0; i < 20; i++ {
		scelta, _ := sm.ScegliLinea(16*1024, ora)
		if scelta != "Ethernet-Principale" {
			t.Fatalf("la linea di riserva non deve consumare giga mentre la principale è viva")
		}
		sm.CompletaInvio(scelta, 16*1024)
	}

	sm.RegistraCadutaLinea("Ethernet-Principale", ora.Add(1*time.Second))
	scelta, err := sm.ScegliLinea(16*1024, ora.Add(1*time.Second))
	if err != nil || scelta != "USB-Hotspot" {
		t.Fatalf("la riserva non è subentrata alla caduta della linea principale")
	}
}
