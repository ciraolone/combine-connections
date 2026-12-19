<!-- Problemi reali incontrati costruendo e provando il sistema, con causa tecnica esatta e soluzione. -->

# Trappole note e soluzioni

## Collegamento delle linee

- **Due router identici sulla stessa sottorete locale (es. due TP-Link Deco su `192.168.68.1` o `192.168.1.1`).** Quando colleghi al PC due router uguali, entrambi usano di fabbrica gli stessi indirizzi LAN: il sistema operativo confonde i gateway e usa una linea sola. Cambia l'indirizzo LAN del secondo router in `192.168.2.1` (e del terzo in `192.168.3.1`). `unisci diagnostica` segnala subito questa collisione.
- **Smartphone collegato via USB ma ancora agganciato al Wi-Fi di casa.** Il telefono condivide via cavo la stessa linea Wi-Fi domestica invece del 5G: da sole le linee fanno ~300 Mbit/s, ma insieme scendono a ~150 ciascuna perché dividono lo stesso router. Spegni il Wi-Fi sul telefono e ricontrolla con `unisci diagnostica` che gli IP pubblici siano diversi.
- **Windows disattiva il Wi-Fi appena inserisci un cavo di rete.** Imposta `fMinimizeConnections = 0` in `HKLM:\SOFTWARE\Policies\Microsoft\Windows\WcmSvc\GroupPolicy` e riavvia `WcmSvc`.
- **Linux rifiuta `SO_BINDTODEVICE` senza permessi (`operation not permitted`).** Anche sui kernel Linux recenti (>= 5.7) l'opzione `SO_BINDTODEVICE` richiede la capacità `CAP_NET_RAW`. Per far girare il client come utente normale senza `sudo`, assegna una sola volta il permesso all'eseguibile con `sudo setcap cap_net_raw+ep ./unisci` e imposta `rp_filter=2` (modalità permissiva) sulle schede secondarie (`docs/systems/linux.md`).
- **File JSON salvati con BOM da Windows PowerShell 5.1.** Il carattere invisibile iniziale blocca i lettori JSON standard: `unisci` rimuove automaticamente un eventuale BOM UTF-8 all'apertura di `config.json`.

## Velocità e unione di 3 o più connessioni

- **La terza connessione non si sommava (taglio a `+40 ms` e code da 2 MB).** Escludere rigidamente una linea appena il suo ping sotto carico supera di 40 ms la linea migliore taglia fuori quasi subito una terza connessione 5G o USB; d'altra parte, dare pacchetti alla cieca a 16 socket con 128 KB di buffer ciascuno accumula 2 MB sulla linea più lenta bloccando il riordino. Lo smistatore in `pkg/smistatore` regola il tetto di byte in volo di ogni linea in base al suo RTT istantaneo senza espellerla.
- **Controllo di congestione CUBIC invece di BBR.** Senza `BBR` sui socket della VPS, una linea 5G nel tunnel perde fino a un terzo della velocità. `unisci server` attiva `BBR` e `TCP_NOTSENT_LOWAT = 128 KB` direttamente sui socket Linux.
- **Ping sotto carico troppo alto (bufferbloat oltre 250–350 ms).** I modem 5G hanno code interne ampie: impostando `max_mbps` in `config.json` intorno al 92% della velocità reale di ciascuna linea, la coda resta nello smistatore locale invece di intasare il router.
- **Finestra di flusso troppo piccola o contatori a 32 bit.** Con 5G sotto carico serve una finestra per flusso ampia (es. 64 MB) e contatori `uint64` per non bloccare i file superiori a 4 GB.

## Continuità e affidabilità

- **Buio di 45 secondi ogni 4 ore su WindTre quando la seconda linea è staccata.** Le SIM consumer WindTre rinnovano la sessione IP ogni 4 ore impiegando circa 6–10 secondi, mentre il cavo Ethernet tra PC e router resta attivo. La vecchia regola *"dopo 3 cadute in 2 minuti metti la linea a riposo per 1 minuto"* scattava durante quei 10 secondi e teneva spenta per altri ~45–50 secondi l'unica linea presente in casa. In `pkg/smistatore` la pausa di raffreddamento non scatta sull'ultima linea rimasta connessa, limitando l'interruzione ai pochi secondi tecnici del cambio IP del router.
- **File troncati a fine download su linee asimmetriche.** Se il pacchetto `ChiudiFlusso` non porta il numero di sequenza finale, arriva sulla linea veloce prima degli ultimi dati rimasti sulla linea lenta e tronca la connessione: in `pkg/protocollo` la chiusura attende in coda l'ultimo blocco dati.
- **Lentezza apertura pagine causata da `isInNet` nel file PAC.** Chiamare `isInNet(host, ...)` su nomi di dominio nel file PAC costringe Windows a risolvere ogni sito via DNS locale prima di contattare il proxy: `pkg/pac` verifica gli indirizzi privati tramite espressione regolare solo quando `host` è già un indirizzo IP numerico.
