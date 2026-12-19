# Sicurezza e tutela della riservatezza

1. **Autenticazione reciproca TLS 1.3 (mTLS):** `unisci genera-certificati` crea localmente un'autorità CA ECDSA P-256 privata, un certificato per la VPS e un certificato per il client. Qualsiasi connessione priva del certificato client viene rifiutata durante la negoziazione TLS 1.3 sulla porta 8443.
2. **Protezione anti-SSRF sulla VPS (`pkg/sicurezza/ssrf.go`):** prima di aprire ogni connessione verso internet, il server risolve il nome a dominio e blocca qualsiasi indirizzo non pubblico (loopback, reti private RFC 1918, CGNAT `100.64.0.0/10`, link-local, multicast).
3. **Nessun registro di navigazione:** la VPS non scrive su disco i siti o gli indirizzi IP di destinazione richiesti dal client; conserva solo statistiche numeriche di velocità e stato delle linee.
4. **Chiavi SSH e servizio non privilegiato:** nessuna password di `root` transita nella chat dell'assistente AI; sulla VPS il demone gira con l'utente dedicato `unisci` privo di privilegi amministrativi.
5. **Difesa da istruzioni malevole esterne:** non collegare agenti AI con permessi di scrittura sul repository alla lettura automatica di commenti YouTube o testi pubblici non controllati da un revisore umano.
