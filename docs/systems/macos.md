<!-- Dettagli specifici per macOS: ordine byte IP_BOUND_IF, networksetup PAC e LaunchAgent. -->

# macOS

Verifica ogni passaggio insieme all'utente controllando l'uscita effettiva con `./unisci diagnostica`.

- **Nomi delle schede:** `en0`, `en1`, `en2`… (`networksetup -listallhardwareports` mostra quale porta corrisponde al Wi-Fi, all'adattatore Ethernet o all'iPhone/Android via USB).
- **Vincolo del canale alla scheda (`pkg/vincolo/bind_darwin.go`):** usa l'opzione socket `IP_BOUND_IF` (`IPPROTO_IP = 0`, valore `25`) passando l'indice numerico della scheda (`ifi.Index`) nell'**ordine di byte nativo del processore** (a differenza di Windows che richiede il big-endian), abbinato all'indirizzo IPv4 locale della scheda.
- **Proxy di sistema:** tramite `networksetup`, per ciascun servizio di rete attivo (`networksetup -listallnetworkservices`, ignorando le voci con asterisco): salva lo stato precedente di `-getautoproxyurl <servizio>`, imposta `-setautoproxyurl <servizio> "http://127.0.0.1:1080/proxy.pac?t=<avvio>"` e `-setautoproxystate <servizio> on`. Nota che Safari, Chrome e le app di sistema seguono il file PAC, mentre i comandi da terminale come `curl` richiedono `-x http://127.0.0.1:1080` o `--socks5-hostname 127.0.0.1:1080`.
- **Avvio automatico:** file `.plist` in `~/Library/LaunchAgents/it.unisci.client.plist` con `RunAtLoad` e `KeepAlive`, caricato tramite `launchctl`.
