#!/usr/bin/env bash
set -euo pipefail

PORTA_UNISCI="${PORTA_UNISCI:-8443}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "Esegui con sudo dopo l'accesso tramite chiave SSH." >&2
  exit 1
fi

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq unattended-upgrades ca-certificates

modprobe tcp_bbr || true
echo "tcp_bbr" >/etc/modules-load.d/unisci-bbr.conf

dpkg-reconfigure -f noninteractive unattended-upgrades || true

if ! id -u unisci >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin unisci
fi

install -d -m 0750 -o root -g unisci /etc/unisci
install -m 0755 ./unisci /usr/local/bin/unisci
install -m 0640 -o root -g unisci ./ca.crt /etc/unisci/ca.crt
install -m 0640 -o root -g unisci ./server.crt /etc/unisci/server.crt
install -m 0640 -o root -g unisci ./server.key /etc/unisci/server.key

if command -v ufw >/dev/null 2>&1 && ufw status | grep -q "Status: active"; then
  ufw allow "${PORTA_UNISCI}/tcp" >/dev/null
fi

cat >/etc/systemd/system/unisci-server.service <<EOF
[Unit]
Description=Server Multipath Unisci Connessioni (mTLS 1.3, BBR per socket, nessun registro siti)
After=network-online.target
Wants=network-online.target

[Service]
User=unisci
Group=unisci
ExecStart=/usr/local/bin/unisci server -ascolto :${PORTA_UNISCI} -ca /etc/unisci/ca.crt -cert /etc/unisci/server.crt -chiave /etc/unisci/server.key
Restart=always
RestartSec=2
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now unisci-server.service
echo "VPS pronta: unisci-server attivo sulla porta ${PORTA_UNISCI} con utente isolato e nessun registro siti."
