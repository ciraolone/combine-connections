<!-- Configurazione del programma sul computer, proxy PAC sicuro, pannello web locale e disinstallazione autonoma. -->

# Il programma sul computer

## File di configurazione (`config.json`)

Un file JSON accanto all'eseguibile (senza carattere BOM iniziale) con: indirizzo e porta della VPS (`IP:8443`), percorsi dei certificati mTLS (`certs/ca.crt`, `client.crt`, `client.key`), elenco delle linee per **nome della scheda** (`"Ethernet"`, `"Wi-Fi"`) con modalità (`"attiva"` oppure `"riserva"`) ed eventuale limite dati in MB, numero di canali per linea (`16`), indirizzo del proxy locale (`127.0.0.1:1080`), indirizzo del pannello di controllo locale (`127.0.0.1:1081`) ed elenco `siti_diretti`.

Ogni scheda viene cercata per nome ad ogni apertura di canale: se stacchi e riattacchi il telefono USB o il router rinnova l'IP locale, il programma la ritrova da solo.

## Proxy di sistema sicuro tramite file PAC

- All'avvio il client salva le impostazioni proxy esistenti in `stato-proxy-precedente.json` e imposta l'URL di configurazione automatica su `http://127.0.0.1:1080/proxy.pac?t=<timestamp_avvio>` (il parametro `t` impedisce a Windows di tenere in cache una vecchia mancata risposta).
- Alla chiusura normale (`Ctrl+C`, arresto dal pannello o fine sessione) ripristina i valori precedenti ed elimina il file di salvataggio.
- Se il programma viene terminato forzatamente, il file PAC smette di rispondere e il sistema operativo passa alla navigazione diretta (`DIRECT`), evitando di lasciare il computer isolato.

## Pannello di controllo locale (`http://127.0.0.1:1081`)

Al posto di librerie grafiche esterne che richiedono CGo, il client espone solo in locale (`127.0.0.1:1081`) una pagina web leggera in italiano che funziona in modo uniforme su Windows, macOS e Linux:
- Mostra stato, ping RTT e megabyte consumati su ciascuna linea.
- Permette di mettere in pausa o riattivare l'unione delle linee con un clic.
- Permette di scegliere per ciascuna linea la modalità `attiva`, `riserva` (ideale per l'hotspot del telefono) o `spenta`.

## Disinstallazione autonoma e ripristino a 60 secondi

Prima di attivare il proxy di sistema o l'avvio automatico:
1. Registra ogni modifica effettuata in `lista-annullamento.json` e prepara `scripts/disinstalla.cmd` (su Windows) o `scripts/disinstalla.sh` (su macOS e Linux), funzionanti con un doppio clic **senza bisogno dell'AI**.
2. Collauda il ripristino automatico a 60 secondi (`scripts/ripristino-emergenza.ps1` o `.sh`) quando attivi per la prima volta il proxy di sistema, disarmandolo solo dopo aver verificato che una pagina web esterna si apre regolarmente.
