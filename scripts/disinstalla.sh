#!/usr/bin/env bash
set -euo pipefail
echo "Arresto di unisci e ripristino della navigazione diretta..."
pkill -f "unisci client" >/dev/null 2>&1 || true
if [[ "$(uname -s)" == "Darwin" ]]; then
  launchctl unload "$HOME/Library/LaunchAgents/it.unisci.client.plist" >/dev/null 2>&1 || true
  rm -f "$HOME/Library/LaunchAgents/it.unisci.client.plist"
  while IFS= read -r svc; do
    [[ -z "$svc" || "$svc" == An* ]] && continue
    networksetup -setautoproxystate "$svc" off >/dev/null 2>&1 || true
  done < <(networksetup -listallnetworkservices)
else
  systemctl --user disable --now unisci.service >/dev/null 2>&1 || true
  rm -f "$HOME/.config/systemd/user/unisci.service"
  if command -v gsettings >/dev/null 2>&1; then
    gsettings set org.gnome.system.proxy mode 'none' >/dev/null 2>&1 || true
  fi
fi
rm -f /tmp/unisci_ripristino_armato.flag
echo "Ripristino completato: il computer naviga direttamente senza proxy."
