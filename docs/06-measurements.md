<!-- Come misurare in modo onesto e confrontabile la velocità delle linee singole e unite. -->

# Misurazioni

Per trarre conclusioni corrette occorre confrontare **lo stesso strumento contro lo stesso server**, eseguendo le prove una subito dopo l'altra (le reti mobili 5G variano sensibilmente nel giro di pochi minuti). Avvisa l'utente del consumo dati prima di iniziare se usa una SIM a consumo.

## 1. Prima: ogni linea da sola

- Usa Speedtest a riga di comando di Ookla vincolato a una scheda alla volta (`speedtest --ip=<indirizzo_IPv4_scheda> -s <id_server>`) scegliendo un server italiano fisso vicino alla VPS (ad esempio Milano), oppure metti in modalità `attiva` una sola linea dal pannello `http://127.0.0.1:1081` spegnendo il tunnel.
- Annota download, upload e ping sotto carico per ciascuna linea.

## 2. Dopo: linee unite

- Apri nel browser lo stesso identico server (`https://www.speedtest.net/server/<id>`) con tutte le linee in modalità `attiva` (lo Speedtest da riga di comando ignora il proxy di sistema, quindi la prova combinata va eseguita dal browser oppure con `curl --socks5-hostname 127.0.0.1:1080` su trasferimenti sostenuti di almeno 20–30 secondi, ad esempio da archivi di test OVH).
- Osserva durante il test nel pannello `http://127.0.0.1:1081` che i megabyte avanzino su tutte le linee attive.

## Come leggere i numeri

- Il tetto teorico è la **somma delle linee**: se il risultato resta sensibilmente inferiore alla somma (su 2, 3 o più connessioni), prova **una linea alla volta dentro il tunnel** lasciando `attiva` solo quella scheda nel pannello locale. Se già una singola linea nel tunnel rende molto meno che diretta, controlla in `docs/07-pitfalls.md` che `bbr` sia attivo sui socket della VPS.
- Se il ping sotto carico supera i 200–300 ms, imposta `max_mbps` in `config.json` leggermente sotto la velocità massima di ciascuna linea (~92%) per evitare l'accumulo nei buffer del router 5G.
