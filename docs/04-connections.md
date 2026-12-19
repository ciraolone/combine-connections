<!-- Come preparare e controllare le singole connessioni del computer prima di unirle. -->

# Le connessioni del computer

Prima di unire le linee, ciascuna deve raggiungere internet **da sola** attraverso la propria scheda di rete.

## Controlli preliminari con `unisci diagnostica`

Esegui `./unisci diagnostica`: il comando usa lo stesso vincolo hardware dei canali reali (`IP_UNICAST_IF` su Windows, `SO_BINDTODEVICE` su Linux, `IP_BOUND_IF` su macOS) forzando `tcp4` verso `https://api.ipify.org` e verifica due condizioni critiche:

1. **Indirizzi IP pubblici tutti diversi:** se due schede restituiscono lo stesso IP pubblico, stanno passando dallo stesso router (ad esempio cavo + Wi-Fi sullo stesso modem, oppure smartphone in tethering USB con il Wi-Fi del telefono ancora acceso).
2. **Nessuna sottorete locale duplicata:** chi acquista due router 5G identici (es. due TP-Link Deco) si ritrova spesso con entrambi i router configurati sulla stessa rete locale (`192.168.68.1` o `192.168.1.1`). `unisci diagnostica` controlla se due schede hanno sottoreti IPv4 sovrapposte e avvisa di spostare la LAN del secondo router su `192.168.2.1` (e l'eventuale terzo su `192.168.3.1`).

## Ostacoli del sistema e soluzioni pulite

- **Windows spegne il Wi-Fi quando colleghi un cavo Ethernet.** La scheda Wi-Fi sembra connessa ma blocca i pacchetti con errore generale. Si risolve impostando `fMinimizeConnections = 0` (DWORD) in `HKLM:\SOFTWARE\Policies\Microsoft\Windows\WcmSvc\GroupPolicy` e riavviando il servizio `WcmSvc` (annotandolo in `lista-annullamento.json`).
- **IPv6 senza spegnere le schede dell'utente.** A differenza della vecchia procedura, **non occorre disattivare IPv6 sulle schede di rete di Windows** (operazione che causava brevi cadute di rete e poteva disturbare dispositivi locali se non ripristinata): sia `unisci diagnostica` sia il tunnel lavorano esplicitamente in `tcp4`, e per i test singola linea con Speedtest CLI basta passare `--ip=<IPv4_scheda>`.
- **Smartphone in tethering USB:** spegni il Wi-Fi sullo smartphone affinché usi i dati mobili 5G/4G e tienilo collegato in carica con blocco schermo disattivato durante i test lunghi; su iPhone per Windows assicurati che siano presenti i driver Apple (app Dispositivi Apple).
