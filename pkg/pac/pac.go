package pac

import (
	"encoding/json"
	"fmt"
	"strings"
)

func GeneraScriptPAC(indirizzoProxy string, sitiDiretti []string) string {
	puliti := make([]string, 0, len(sitiDiretti))
	for _, d := range sitiDiretti {
		s := strings.ToLower(strings.TrimSpace(d))
		s = strings.TrimPrefix(s, ".")
		if s != "" {
			puliti = append(puliti, s)
		}
	}
	elencoJSON, _ := json.Marshal(puliti)

	return fmt.Sprintf(`function FindProxyForURL(url, host) {
  var h = host.toLowerCase();
  if (isPlainHostName(h) || h === "localhost" || shExpMatch(h, "*.local") || shExpMatch(h, "*.lan")) {
    return "DIRECT";
  }
  if (/^\d+\.\d+\.\d+\.\d+$/.test(h)) {
    var p = h.split(".");
    var a = parseInt(p[0], 10), b = parseInt(p[1], 10);
    if (a === 10 || a === 127 || (a === 192 && b === 168) ||
        (a === 172 && b >= 16 && b <= 31) ||
        (a === 169 && b === 254) ||
        (a === 100 && b >= 64 && b <= 127)) {
      return "DIRECT";
    }
  }
  var diretti = %s;
  for (var i = 0; i < diretti.length; i++) {
    var d = diretti[i];
    if (h === d || dnsDomainIs(h, "." + d)) {
      return "DIRECT";
    }
  }
  return "PROXY %s; DIRECT";
}
`, string(elencoJSON), indirizzoProxy)
}
