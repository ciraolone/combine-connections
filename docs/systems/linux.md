<!-- Dettagli specifici quando il computer dell'utente usa Linux: permessi CAP_NET_RAW, rp_filter, proxy PAC e systemd. -->

# Linux (computer dell'utente)

- **Nomi delle schede:** tipicamente `eth0`, `enp2s0`, `wlan0`, `wlp3s0`, oppure `usb0` / `enx...` per uno smartphone in tethering USB.
- **Vincolo del canale alla scheda (`pkg/vincolo/bind_linux.go`) e permesso `CAP_NET_RAW`:** il codice usa `SO_BINDTODEVICE` con il nome della scheda. **Importante:** nel kernel Linux `SO_BINDTODEVICE` richiede la capacità `CAP_NET_RAW` anche sui kernel recenti (>= 5.7); senza di essa un utente normale riceve l'errore `operation not permitted`. Per non far girare il client come `root`, assegna una sola volta la capacità all'eseguibile compilato:
  `sudo setcap cap_net_raw+ep ./unisci`
- **Filtro sul percorso inverso (`rp_filter`) e tabelle di routing:** NetworkManager assegna di solito una rotta predefinita per scheda con metriche diverse, ma diverse distribuzioni attivano `rp_filter=1` (modalità stretta) che scarta i pacchetti di ritorno sulla seconda scheda. Verifica con `sysctl net.ipv4.conf.all.rp_filter` e, se vale `1`, imposta la modalità permissiva `2` sulle schede coinvolte (`sudo sysctl -w net.ipv4.conf.<scheda>.rp_filter=2`, annotandolo per il ripristino).
- **Proxy di sistema:** su ambienti GNOME imposta `gsettings` nello schema `org.gnome.system.proxy` (`mode` = `'auto'` e `autoconfig-url` = `'http://127.0.0.1:1080/proxy.pac?t=...'`); su KDE Plasma o altri ambienti configura l'URL PAC nelle impostazioni di rete o direttamente nel browser, usando il pannello `http://127.0.0.1:1081` (che funziona anche dove le icone tray sono nascoste).
- **Avvio automatico:** servizio utente in `~/.config/systemd/user/unisci.service` attivato con `systemctl --user enable --now unisci.service` (ricorda che dopo una nuova ricompilazione dell'eseguibile va ripetuto `sudo setcap cap_net_raw+ep`).
