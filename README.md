# Unisci connessioni (edizione deterministica in italiano)

> **Prima di iniziare.** Questo progetto ha finalità didattiche e pratiche. Il tuo assistente AI configurerà un server virtuale (VPS) e imposterà un proxy automatico reversibile sul tuo computer: chiedigli di spiegarti ogni passaggio e prosegui solo quando tutto ti è chiaro. Ogni modifica può essere annullata anche senza l'assistente AI tramite lo script di disinstallazione locale.

Questo progetto somma due, tre o più connessioni internet separate sullo stesso computer (ad esempio due o tre router 5G, il Wi-Fi di casa più l'hotspot USB dello smartphone, o una linea FWA più Starlink) per scaricare e caricare più velocemente anche un singolo file pesante e restare connessi se una linea cade.

Rispetto alla versione basata sulla sola scrittura estemporanea del codice da parte dell'AI, questo repository include direttamente un **unico programma Go già scritto, verificabile e coperto da test automatici** (`cmd/unisci`, senza librerie esterne né dipendenze CGo), lasciando all'assistente AI il compito guidato di controllare le tue linee, compilare l'eseguibile e preparare la VPS in sicurezza.

## Migliorie tecniche integrate rispetto alla stesura iniziale

* **Codice Go deterministico e verificabile (`cmd/unisci`, `pkg/`):** riduce il rischio che l'assistente AI generi programmi diversi o affetti da blocchi di memoria su ogni PC.
* **Unione efficace di 3 o più connessioni:** sostituisce il taglio rigido a `+40 ms` (che escludeva automaticamente la terza linea sotto carico mobile) con uno smistatore continuo pesato su latenza RTT e dati in volo per ciascuna linea.
* **Soluzione al buio di 45–60 secondi ogni 4 ore su SIM mobili (es. WindTre):** corregge la regola che metteva la linea in pausa per un minuto dopo tre cadute ravvicinate; se le altre linee sono scollegate, l'unica linea presente non entra in pausa punitiva e si riconnette appena il router riceve il nuovo IP.
* **Chiusura ordinata dei flussi e finestra a 64 bit:** il pacchetto di fine flusso porta il numero di sequenza finale (evitando file troncati quando i canali veloci arrivano prima di quelli lenti) e i contatori di flusso a 64 bit superano il limite dei 4 GB.
* **Sicurezza mTLS 1.3, chiavi SSH e nessun registro siti:** autenticazione reciproca TLS 1.3, nessun programma ausiliario per inviare la password di `root` in chat, servizio VPS eseguito con utente privo di privilegi e nessun salvataggio dei siti visitati.
* **Pannello web locale senza CGo (`http://127.0.0.1:1081`):** permette di accendere/spegnere il sistema, vedere la velocità di ogni linea, impostare lo smartphone come sola riserva o lanciare il test di velocità interno su Windows, macOS e Linux.

## Cosa ti serve

* Un computer con Windows 11, Linux o macOS (con Go 1.22 o successivo, installabile dall'assistente AI).
* Almeno due connessioni internet **fisicamente separate** (due router, oppure Wi-Fi + telefono collegato via cavo USB con il Wi-Fi del telefono spento).
* Una VPS Linux (Ubuntu 24.04 o Debian 12) situata vicino a te — per l'Italia è consigliato un datacenter a **Milano** per ridurre il ping ed evitare blocchi geografici.
* Un assistente AI che lavori sul tuo computer (ad esempio Claude Code, Codex o Gemini CLI).

## Come usarlo

Apri il tuo assistente AI e incolla:

> Clona questo repository e segui nell'ordine le istruzioni di `AGENTS.md` per sommare le connessioni internet di questo computer. Parlami in italiano, spiegami ogni passaggio prima di eseguirlo e usa solo chiavi SSH senza chiedermi la password di root della VPS.

## Licenza e crediti

Idea e progetto divulgativo originale di Andrea Ciraolo (`@ciraolone`). La documentazione è distribuita con licenza CC-BY-4.0; il codice Go e gli script sono distribuiti con licenza MIT (vedi [`LICENSE`](LICENSE)).
