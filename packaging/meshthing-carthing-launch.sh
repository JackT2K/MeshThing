#!/bin/sh
# Launcher for the Spotify Car Thing (Amlogic S905D2, stock-derived Buildroot
# images such as Thing Labs firmware).
#
# Handles two kernel/BlueZ quirks of the Car Thing's 4.9 Bluetooth stack before
# starting the MeshThing daemon:
#   1. If hci0 was auto-powered at boot, the LE SMP fixed channel can be
#      missing ("SMP security requested but not available" in dmesg). A mgmt
#      power cycle (re)registers it so bonding/encryption works.
#   2. LE Secure Connections (SC) passkey pairing fails on this stack against
#      the Meshtastic node, while legacy passkey pairing works. Turn SC off
#      for the adapter and make sure LE is enabled.
set -u

LOG=/var/log/meshthing-start.log
log() {
  printf '%s %s\n' "$(date -u '+%Y-%m-%d %H:%M:%S' 2>/dev/null)" "$*" >>"$LOG" 2>/dev/null || true
}

# Wait for BlueZ to export an adapter (supervisord may start us before
# bluetoothd, or D-Bus may still be coming up).
i=0
while [ "$i" -lt 120 ]; do
  if bluetoothctl list 2>/dev/null | grep -q Controller; then
    break
  fi
  i=$((i + 1))
  sleep 0.5
done
log "adapter visible after ${i}x0.5s: $(btmgmt --index 0 info 2>&1 | grep 'current settings' | head -1)"

# Power-cycle the adapter so the kernel registers the SMP fixed channel, with
# LE on and LE Secure Connections off (legacy passkey pairing).
ok=0
i=0
while [ "$i" -lt 30 ]; do
  btmgmt --index 0 power off >/dev/null 2>&1
  btmgmt --index 0 le on >/dev/null 2>&1
  btmgmt --index 0 sc off >/dev/null 2>&1
  btmgmt --index 0 power on >/dev/null 2>&1
  sleep 0.4
  SETTINGS=$(btmgmt --index 0 info 2>/dev/null | grep "current settings:" | head -1)
  if echo "$SETTINGS" | tr ' ' '\n' | grep -qx powered &&
     echo "$SETTINGS" | tr ' ' '\n' | grep -qx le &&
     ! echo "$SETTINGS" | tr ' ' '\n' | grep -qx secure-conn; then
    ok=1
    log "adapter configured on attempt $((i + 1)): $SETTINGS"
    break
  fi
  # Powered but flags didn't stick: try toggling them while powered.
  btmgmt --index 0 le on >/dev/null 2>&1
  btmgmt --index 0 sc off >/dev/null 2>&1
  i=$((i + 1))
  sleep 0.5
done
if [ "$ok" != "1" ]; then
  log "WARNING: adapter setup not confirmed: $(btmgmt --index 0 info 2>&1 | grep 'current settings' | head -1)"
fi

MESHTHING_BIN="${MESHTHING_BIN:-/home/meshthing/meshthing}"
exec "$MESHTHING_BIN" "$@"
