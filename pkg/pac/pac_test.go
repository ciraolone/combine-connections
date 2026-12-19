package pac

import (
	"strings"
	"testing"
)

func TestPACNonContieneIsInNetSuiDomini(t *testing.T) {
	script := GeneraScriptPAC("127.0.0.1:1080", []string{".ikea.com", "poste.it"})
	if strings.Contains(script, "isInNet(") {
		t.Fatalf("il file PAC non deve contenere isInNet() per evitare rallentamenti e fughe DNS")
	}
	if !strings.Contains(script, `"ikea.com"`) || !strings.Contains(script, `"poste.it"`) {
		t.Fatalf("i domini diretti non sono stati normalizzati correttamente nel PAC")
	}
}
