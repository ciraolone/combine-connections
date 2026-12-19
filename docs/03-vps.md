<!-- Come preparare e mettere in sicurezza la VPS Linux senza esporre password di root in chat. -->

# La VPS

## Requisiti

- **Posizione geografica consigliata:** scegli un datacenter il più vicino possibile all'utente. Dall'Italia conviene scegliere **Milano** (vicino al punto di interscambio MIX) per risparmiare tipicamente 15–25 ms di latenza rispetto a Francoforte ed evitare problemi con siti che richiedono un indirizzo IP italiano; qualsiasi fornitore affidabile con piano KVM da almeno 1–2 vCPU, 2+ GB di RAM e porta da 1 Gbit/s è adatto.
- Distribuzione Linux recente (Ubuntu 24.04 o Debian 12) con modulo kernel `tcp_bbr` disponibile.
- Traffico mensile adeguato (ricorda che ogni gigabyte scaricato entra nella VPS e riesce verso il PC).

## Passaggi operativi

1. **Accesso tramite chiave SSH (nessuna password in chat).** Genera sul computer una chiave dedicata (`ssh-keygen -t ed25519 -f ~/.ssh/unisci_ed25519 -N ""`). Chiedi all'utente di incollare il contenuto di `unisci_ed25519.pub` nella sezione **Chiavi SSH** del pannello del fornitore VPS. **Non costruire programmi ausiliari per inviare la password di `root` dalla chat**: in questo modo la password principale non resta scritta nella cronologia dell'AI.
2. **Rispetto degli altri servizi presenti.** Se la VPS ospita già altri siti o applicazioni, non riscrivere il firewall da zero e non alterare impostazioni globali invasive: `unisci server` attiva `BBR` e `TCP_NOTSENT_LOWAT` direttamente sui propri socket.
3. **Generazione dei certificati mTLS 1.3.** Sul computer esegui:
   `./unisci genera-certificati -ip-vps <IP_VPS> -cartella ./certs`
4. **Compilazione e caricamento.** Compila l'eseguibile Linux (`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./dist/unisci ./cmd/unisci`), copia sulla VPS `unisci`, `certs/ca.crt`, `certs/server.crt`, `certs/server.key` e `scripts/configura-vps.sh`, quindi avvia `sudo bash configura-vps.sh`.
5. **Servizio isolato non privilegiato.** Lo script crea l'utente di sistema `unisci` (senza privilegi di `root`), carica il modulo `tcp_bbr`, apre la sola porta TCP `8443` (annotando il comando per chiuderla), attiva gli aggiornamenti automatici di sicurezza (`unattended-upgrades`) e avvia il servizio `systemd` con `LimitNOFILE=1048576`.

## Verifiche finali sulla VPS

- `systemctl is-active unisci-server` risponde `active`.
- `ss -tin sport = :8443` mostra `bbr` sui canali attivi.
- Nei registri (`journalctl -u unisci-server`) non compare alcun nome di sito web visitato.
