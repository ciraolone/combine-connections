<!-- Architettura tecnica e protocollo del motore Go deterministico incluso in cmd/unisci e pkg/. -->

# Come funziona

## Visione d'insieme

```
browser e app ──► proxy locale sul computer ──► 16 canali TLS 1.3 per linea ──► VPS ──► sito web reale
                  (127.0.0.1:1080 + PAC)        (ciascuno vincolato alla         (riordina i pacchetti e
                  pannello web (127.0.0.1:1081)  scheda fisica della linea)       apre la connessione)
```

Un unico programma in Go puro (`cmd/unisci`, compilabile senza dipendenze esterne con `CGO_ENABLED=0`) svolge il ruolo di **client** sul computer, **server** sulla VPS, strumento di **diagnostica** delle schede e **generatore dei certificati**.

## Il client sul computer

- Apre un **proxy locale unificato** su `127.0.0.1:1080` capace di parlare sia **SOCKS5** sia **HTTP** (`CONNECT` per HTTPS, richieste standard per HTTP), distinguendoli dal primo byte ricevuto (`0x05` = SOCKS5).
- Sullo stesso indirizzo serve il file di configurazione automatica **PAC** (`/proxy.pac?t=<istante_avvio>`): gli indirizzi privati/locali e i domini in `siti_diretti` vanno `DIRECT`, tutto il resto usa `PROXY 127.0.0.1:1080; DIRECT`. Se il programma viene chiuso, il sistema torna diretto da solo senza bloccare internet. Inoltre la funzione PAC controlla gli IP privati tramite espressione regolare su stringhe numeriche, evitando che `isInNet` provochi lente interrogazioni DNS sincrone sul sistema.
- Apre un **pannello web locale** leggero su `http://127.0.0.1:1081` (al posto di librerie di icona tray basate su CGo che richiedono pacchetti di sviluppo GTK su Linux) per vedere stato e ping di ogni linea, attivare/disattivare singole linee o impostare il telefono in modalità `riserva`.
- Per ciascuna linea attiva apre **16 canali TCP cifrati** verso la VPS, vincolati direttamente alla scheda fisica tramite le opzioni del sistema operativo (`pkg/vincolo`), con buffer di invio contenuto a **128 KB** e buffer di ricezione a **8 MB**.

## Autenticazione e sicurezza dei canali

- Tutti i canali usano **TLS 1.3 con certificati reciproci (mTLS)** generati localmente tramite `unisci genera-certificati`: chiunque provi a collegarsi alla porta `8443` della VPS senza il certificato privato del client viene respinto durante l'handshake TLS.
- All'apertura di ogni canale il client invia l'identificativo casuale di sessione a 16 byte e il nome logico della linea, così il server raggruppa tutti i canali provenienti dallo stesso computer (anche su 2, 3 o più operatori diversi).

## Protocollo dei pacchetti (correzioni rispetto alla prima specifica)

Ogni connessione aperta da un'applicazione diventa un **flusso** numerato. I pacchetti hanno un'intestazione binaria fissa seguita da massimo **16 KB** di dati:
- `ApriFlusso`: contiene `host:porta` di destinazione.
- `DatiFlusso`: contiene il numero di sequenza progressivo del frammento nel flusso.
- `ChiudiFlusso`: **porta il numero di sequenza finale (`ultimo_seq + 1`)**. In questo modo, se il segnale di chiusura viaggia su una linea veloce mentre gli ultimi blocchi `DatiFlusso` stanno ancora arrivando su una linea 5G più lenta, la coda di riordino attende tutti i blocchi precedenti prima di chiudere il flusso, evitando file troncati.
- `ConfermaFlusso`: riporta il totale dei byte consegnati codificato a **64 bit (`uint64`)**, evitando il blocco dei download superiori a 4 GB, con una finestra di flusso predefinita di **64 MB** adatta anche a linee mobili sotto carico.
- `BattitoCanale` / `RispostaCanale`: inviato ogni **250 ms** con marca temporale in nanosecondi per misurare il ping reale (RTT) di ciascuna linea e verificare che raggiunga davvero la VPS.

## Smistamento su 2, 3 o più linee e gestione delle cadute

- **Perché ora 3 o più linee si sommano efficacemente:** nella stesura precedente qualsiasi linea con ritardo superiore di `+40 ms` rispetto alla più veloce veniva esclusa del tutto (tagliando fuori spesso la terza connessione mobile), mentre la coda cieca riempiva 2 MB di buffer sulla linea lenta. Lo smistatore in `pkg/smistatore` assegna invece i pacchetti stimando il tempo di arrivo (`RTT_smussato + byte_in_volo / portata_stimata`) e regola i byte in volo sulle linee più lente senza escluderle.
- **Correzione del buio di 45–60 secondi ogni 4 ore (caso SIM WindTre):** nella specifica iniziale una linea con tre cadute in due minuti veniva messa a riposo per un minuto intero, lasciando l'utente senza internet per ~45 secondi durante il cambio IP ogni 4 ore quando la seconda linea era staccata. Ora gli episodi di caduta vengono contati a livello di intera linea (non per singolo socket su 16) e **una linea non entra in pausa punitiva se in quel momento non c'è almeno un'altra linea attiva e funzionante**.

## Il server sulla VPS

- Ascolta sulla porta TCP `8443`, applica `BBR` e `TCP_NOTSENT_LOWAT = 128 KB` **solo sui propri socket** (senza stravolgere i parametri globali se la VPS ospita altri servizi).
- **Blocca gli indirizzi non pubblici** (`pkg/sicurezza/ssrf.go`: la VPS stessa, reti private, `100.64.0.0/10`, loopback, link-local, multicast) controllando l'IP reale risolto al momento della connessione.
- **Non registra i siti visitati:** nessun dominio o indirizzo di destinazione viene scritto nei file di log.
