#!/usr/bin/env bash
set -euo pipefail

AZIONE="${1:-arma}"
SECONDI="${2:-60}"
SENTINELLA="/tmp/unisci_ripristino_armato.flag"

ripristina() {
  pkill -f "unisci client" >/dev/null 2>&1 || true
  if [[ "$(uname -s)" == "Darwin" ]]; then
    while IFS= read -r svc; do
      [[ -z "$svc" || "$svc" == An* ]] && continue
      networksetup -setautoproxystate "$svc" off >/dev/null 2>&1 || true
    done < <(networksetup -listallnetworkservices)
  elif command -v gsettings >/dev/null 2>&1; then
    gsettings set org.gnome.system.proxy mode 'none' >/dev/null 2>&1 || true
  fi
  rm -f "${SENTINELLA}"
  echo "Ripristino completato: proxy PAC disattivato e navigazione diretta attiva."
}

case "${AZIONE}" in
  ripristina) ripristina ;;
  disarma) rm -f "${SENTINELLA}"; echo "Ripristino automatico disarmato." ;;
  arma)
    date -u +"%Y-%m-%dT%H:%M:%SZ" > "${SENTINELLA}"
    ( sleep "${SECONDI}"; [[ -f "${SENTINELLA}" ]] && ripristina ) >/dev/null 2>&1 &
    echo "Ripristino automatico armato per ${SECONDI} secondi."
    ;;
  *) echo "Uso: $0 {arma|disarma|ripristina} [secondi]" >&2; exit 1 ;;
esac
