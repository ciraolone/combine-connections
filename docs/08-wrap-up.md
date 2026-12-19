<!-- Cosa consegnare all'utente a lavoro finito e funzioni già pronte da attivare a scelta. -->

# Riepilogo finale e funzioni aggiuntive

Al termine della configurazione consegna all'utente, con parole semplici:

- **I numeri ottenuti:** velocità di download, upload e ping sotto carico di ciascuna linea da sola e delle linee unite, misurati sullo stesso server.
- **Come controllarlo:** l'indirizzo del pannello locale `http://127.0.0.1:1081` per accendere/spegnere o cambiare modalità alle linee, e se l'avvio automatico all'accensione è attivo.
- **L'elenco completo delle modifiche (`lista-annullamento.json`):** file creati sul computer, proxy PAC, eventuale impostazione `fMinimizeConnections`, servizio `unisci-server`, utente `unisci`, porta `8443` e chiave SSH sulla VPS.
- **Come rimuovere tutto senza l'AI:** la posizione precisa di `disinstalla.cmd` (o `disinstalla.sh`), già provato prima dell'attivazione definitiva.
- **Promemoria sui siti diretti:** uscendo con l'indirizzo IP della VPS, se un sito (es. un negozio online come IKEA o la banca) mostra blocchi anomali basta aggiungerlo a `siti_diretti` in `config.json`.

## Funzioni già integrate nel motore Go configurabili su richiesta

1. **Telefono solo come riserva (`"modalita": "riserva"`):** la linea dello smartphone resta in attesa e subentra automaticamente se cadono le linee principali; dal pannello `http://127.0.0.1:1081` si passa ad `"attiva"` con un clic quando serve la somma della velocità.
2. **Tetto massimo di megabyte sulla linea mobile (`"limite_mb"`):** raggiunta la soglia impostata in `config.json`, quella linea smette automaticamente di inviare dati per proteggere il piano tariffario.
