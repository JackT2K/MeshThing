#!/bin/sh
# Install MeshThing on a Spotify Car Thing running a community Linux image
# (thing-revived / bridgething / NixOS-superbird / anything with systemd,
# BlueZ and Chromium).
#
# Usage:
#   sudo BIN=./meshthing-arm64 ./packaging/install-carthing.sh [--kiosk]
#
# --kiosk installs and enables the generic Chromium kiosk unit. Skip it if your
# image already launches its own kiosk (point that kiosk at http://127.0.0.1:8787).
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
KIOSK=0
for arg in "$@"; do
  case "$arg" in
    --kiosk) KIOSK=1 ;;
    *) echo "usage: BIN=/path/to/meshthing ./packaging/install-carthing.sh [--kiosk]" >&2; exit 2 ;;
  esac
done

if [ "$(id -u)" != "0" ]; then
  echo "install-carthing: must be run as root" >&2
  exit 1
fi

if [ -z "${BIN:-}" ]; then
  for c in ./meshthing-arm64 ./dist/meshthing-arm64 ./meshthing ./bin/meshthing; do
    if [ -f "$c" ]; then BIN="$c"; break; fi
  done
fi
if [ -z "${BIN:-}" ] || [ ! -f "$BIN" ]; then
  echo "install-carthing: set BIN=/path/to/meshthing-arm64 (build with 'make dist-arm64')" >&2
  exit 1
fi

install -D -m 0755 "$BIN" /usr/local/bin/meshthing
install -D -m 0644 "$HERE/meshthing.service" /etc/systemd/system/meshthing.service
install -D -m 0755 "$HERE/meshthing-kiosk.sh" /usr/local/bin/meshthing-kiosk
mkdir -p /var/lib/meshthing

if [ "$KIOSK" = "1" ]; then
  install -D -m 0644 "$HERE/meshthing-kiosk.service" /etc/systemd/system/meshthing-kiosk.service
fi

echo "Installed /usr/local/bin/meshthing:"
/usr/local/bin/meshthing --version || true
echo
echo "Next steps:"
echo "  1. systemctl daemon-reload"
echo "  2. systemctl enable --now meshthing.service"
echo "  3. Open http://127.0.0.1:8787 on the device and connect to your node, or"
echo "     enable the kiosk: systemctl enable --now meshthing-kiosk.service"
echo
echo "Notes:"
echo "  - If your image already starts a Chromium kiosk (thing-revived, bridgething,"
echo "    DeskThing, ...), point that kiosk at http://127.0.0.1:8787 instead of"
echo "    enabling meshthing-kiosk.service."
echo "  - Check what the Car Thing's knob/buttons emit with: meshthing --input-probe"
echo "  - Check the daemon log with: journalctl -u meshthing -f"
