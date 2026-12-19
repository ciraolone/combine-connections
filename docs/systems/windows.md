<!-- Dettagli specifici per Windows 11: elevazione permessi, vincolo IP_UNICAST_IF, proxy PAC e attività pianificata. -->

# Windows

- **Permessi di amministratore.** Non chiedere all'utente di aprire un terminale come amministratore: quando serve una modifica di sistema (come `fMinimizeConnections` sotto `HKLM`), raggruppa i comandi in un'unica chiamata `Start-Process powershell -Verb RunAs -Wait -ArgumentList '-NoProfile','-Command',"<comandi>"` avvisando prima l'utente della finestra di conferma di Windows. Non usare `-ExecutionPolicy Bypass`.
- **Nomi delle schede:** `net.Interfaces()` in Go restituisce i nomi amichevoli di Windows (`"Ethernet"`, `"Ethernet 2"`, `"Wi-Fi"`), identici a `Get-NetAdapter`.
- **Vincolo del canale alla scheda (`pkg/vincolo/bind_windows.go`):** usa l'opzione socket `IP_UNICAST_IF` (`IPPROTO_IP = 0`, opzione `31`) passando l'indice della scheda convertito in **ordine di rete big-endian**, oltre al vincolo sull'indirizzo IPv4 locale della scheda.
- **Proxy di sistema PAC:** nella chiave utente `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings` imposta `AutoConfigURL` su `http://127.0.0.1:1080/proxy.pac?t=<timestamp_avvio>` e `ProxyEnable = 0`, notificando subito `wininet.dll` (`InternetSetOptionW` con opzioni `39` e `37`). Il parametro `?t=` cambia a ogni avvio per evitare che Windows ricordi in cache una mancata risposta precedente.
- **Avvio automatico:** attività pianificata all'accesso utente (`schtasks /Create /SC ONLOGON`) eseguita tramite `conhost.exe --headless <percorso>\unisci.exe client -config <percorso>\config.json` per non lasciare finestre nere aperte.
- **Scrittura file UTF-8 senza BOM:** in PowerShell 5.1 scrivi i file JSON con `[IO.File]::WriteAllText($percorso, $testo, (New-Object Text.UTF8Encoding $false))` (il programma Go ignora comunque un eventuale BOM in lettura).
