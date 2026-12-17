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

adapter_ready() {
  hciconfig hci0 2>/dev/null | grep -q "UP RUNNING" &&
    bluetoothctl list 2>/dev/null | grep -q Controller
}

# Fast path: wait briefly for the normal cold-boot controller init.
i=0
while [ "$i" -lt 40 ]; do
  if adapter_ready; then
    break
  fi
  i=$((i + 1))
  sleep 0.5
done

# Recovery path: after a warm reboot the CYW20706 can be left at its previous
# UART baud rate, so btattach/hci0 init times out. Power-cycle the Bluetooth
# chip via GPIO 493 (the board's BT power/reset line) and restart btattach.
if ! adapter_ready; then
  log "hci0 not ready after ${i}x0.5s; hardware-resetting Bluetooth chip (GPIO493 + btattach)"
  kill -9 $(pidof btattach) 2>/dev/null
  sleep 0.4
  echo 0 > /sys/class/gpio/gpio493/value 2>/dev/null
  sleep 0.8
  echo 1 > /sys/class/gpio/gpio493/value 2>/dev/null
  sleep 0.3
  (btattach -P bcm -B /dev/ttyS1 >/dev/null 2>&1 </dev/null &)
  i=0
  while [ "$i" -lt 60 ]; do
    if adapter_ready; then
      break
    fi
    i=$((i + 1))
    sleep 0.5
  done
  log "after hardware reset: hci0='$(hciconfig hci0 2>/dev/null | head -4 | tr '\n' ' ')' controller='$(bluetoothctl list 2>/dev/null | head -1)'"
fi
log "adapter visible after wait: $(btmgmt --index 0 info 2>&1 | grep 'current settings' | head -1)"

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
