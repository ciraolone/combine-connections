<!-- Domande iniziali per l'utente e primi controlli sul computer prima di configurare il sistema. -->

# Domande iniziali e controlli sul computer

Poni le domande in modo chiaro e semplice. Non procedere finché non conosci le connessioni da unire e i dati della VPS.

## Le domande

1. **Quali connessioni vuoi unire?** Devono essere linee fisicamente separate (anche dello stesso operatore, purché su SIM o impianti distinti): collegare Wi-Fi e cavo allo stesso router non somma nulla perché la linea verso internet resta una sola.
   - Un computer ha di norma **una sola scheda Wi-Fi**: la seconda o terza connessione richiede quindi un cavo Ethernet (anche con adattatore USB-Ethernet) oppure uno smartphone collegato in **tethering USB** con il Wi-Fi del telefono spento.
   - Se usi **due o tre router identici** (ad esempio due router 5G dello stesso modello), controlla subito che non abbiano lo stesso indirizzo locale (es. entrambi `192.168.1.1` o `192.168.68.1`): ogni router deve avere una sottorete diversa (`192.168.1.1`, `192.168.2.1`, `192.168.3.1`).
2. **Qualcuna delle linee ha un limite di gigabyte?** Uno speedtest a centinaia di Mbit/s consuma facilmente oltre 1 GB. Se usi l'hotspot del telefono con pochi giga, chiedi se preferisce tenerlo in modalità **"solo riserva"** (consumo quasi nullo finché le linee principali funzionano) o impostare una soglia massima in megabyte.
3. **Hai già una VPS Linux?** Serve una VPS con Ubuntu 24.04 o Debian 12. Scegli un datacenter **vicino all'utente**: per chi vive in Italia conviene scegliere **Milano** (collegata direttamente al MIX) invece di Francoforte o altre città estere, risparmiando tipicamente 15–25 ms di ping e ottenendo un indirizzo IP italiano.
   - Genera sul computer una chiave SSH dedicata (`ssh-keygen -t ed25519`) e fai incollare all'utente **solo la chiave pubblica `.pub`** nel pannello web del fornitore VPS, così la password di `root` non passa nella chat.
4. **Vuoi che parta da solo all'accensione del computer?**
5. **Conosci già siti che devono uscire diretti fuori dalla VPS?** Alcuni siti (come grandi portali di e-commerce, es. IKEA, o home banking) diffidano degli indirizzi IP dei datacenter: si possono inserire subito nella lista `siti_diretti` di `config.json` (ed è facile aggiungerne altri dal pannello locale `http://127.0.0.1:1081`). Videochiamate e giochi online su protocollo UDP escono già diretti per conto proprio.

## Controlli sul computer

- Sistema operativo, versione e presenza del compilatore Go (`>= 1.22`).
- Elenco delle schede di rete attive con il loro **nome** (`Ethernet`, `Wi-Fi`, `en0`, `eth0`) e sottorete IPv4: il programma identifica ogni linea dal **nome della scheda** (non dall'IP locale, che può cambiare) e verifica che non esistano due schede sulla stessa sottorete locale.
- Verifica tramite `unisci diagnostica` che ciascuna scheda esca su internet da sola con un indirizzo IP pubblico differente (`docs/04-connections.md`).
