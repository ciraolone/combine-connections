<!-- Istruzioni operative per l'assistente AI che configura e installa il sistema sul computer dell'utente e sulla sua VPS. -->

# Istruzioni per l'assistente AI

Il tuo compito è installare e configurare sul computer dell'utente il sistema che somma le sue connessioni internet: il traffico viene distribuito su tutte le linee attive tramite 16 canali cifrati per linea, raggiunge una VPS Linux che rimette in ordine i pacchetti e prosegue verso internet.

In questo repository trovi già il **codice sorgente Go verificato** (`cmd/unisci` e `pkg/`): **non riscrivere da zero il programma di rete**, ma esegui i test automatici (`go test ./...`), compila l'eseguibile `unisci` per il computer e per la VPS e adatta i file di configurazione JSON alle schede e alle velocità reali misurate sull'hardware dell'utente.

## Regole valide in ogni momento

- **Prima di tutto, il patto con l'utente.** Spiega che il progetto ha scopo didattico e pratico, che illustrerai ogni passaggio con parole semplici prima di eseguirlo e che andrai avanti solo dopo la sua conferma.
- **Parla in italiano.** Spiega ogni termine tecnico la prima volta che lo usi.
- **Non chiedere la password di `root` della VPS nella chat.** Genera una chiave SSH `Ed25519` dedicata sul computer e guida l'utente a incollare solo la chiave pubblica (`.pub`) nel pannello web del fornitore VPS.
- **Nessun registro dei siti visitati.** Non salvare su disco domini, URL o indirizzi IP dei siti aperti dall'utente sulla VPS.
- **Tutto deve poter essere annullato senza di te.** Annota ogni modifica in `lista-annullamento.json`, prepara lo script di disinstallazione (`scripts/disinstalla.cmd` o `scripts/disinstalla.sh`) più il ripristino automatico a 60 secondi (`scripts/ripristino-emergenza.ps1` o `.sh`) e **provalo prima di attivare il proxy di sistema**.
- **Fai tu il lavoro tecnico.** Non chiedere all'utente di aprire terminali come amministratore o digitare comandi complessi: su Windows avvia i comandi amministrativi raggruppati tramite l'elevazione di sistema (avvisandolo prima della finestra "Vuoi consentire a questa app...").
- **Misura, non dare per scontato.** Una fase è conclusa solo quando le misurazioni lo confermano.
- **Il computer non deve restare senza internet**, nemmeno se il programma viene chiuso forzatamente.

## Le fasi, nell'ordine esatto

1. **Domande iniziali e controlli sul computer:** leggi `docs/01-questions.md`.
2. **Architettura del motore Go incluso:** leggi `docs/02-how-it-works.md` ed esegui `go test ./...`.
3. **Preparazione sicura della VPS:** leggi `docs/03-vps.md` e usa `scripts/configura-vps.sh`.
4. **Verifica delle singole connessioni:** ogni linea deve uscire da sola con un IP pubblico diverso e su sottoreti LAN non sovrapposte (`unisci diagnostica`), vedi `docs/04-connections.md`.
5. **Configurazione del client sul computer:** leggi `docs/05-client.md` e la pagina del sistema operativo (`docs/systems/windows.md`, `macos.md`, `linux.md`).
6. **Misurazioni prima e dopo:** leggi `docs/06-measurements.md`. Se la velocità combinata resta sotto le aspettative rispetto alla somma delle linee, consulta `docs/07-pitfalls.md` e regola la finestra o la soglia di portata.
7. **Avvio automatico opzionale e riepilogo finale:** consegna all'utente i numeri prima e dopo, l'indirizzo del pannello locale `http://127.0.0.1:1081`, l'elenco delle modifiche e la posizione del disinstallatore, come indicato in `docs/08-wrap-up.md`.
8. **Condivisione delle soluzioni trovate:** se incontri un ostacolo non documentato e lo risolvi, proponi all'utente di preparare una proposta di modifica per `docs/07-pitfalls.md` priva di qualsiasi dato personale, indirizzo IP o nome di rete, mostrandogliela per intero prima di inviarla.
