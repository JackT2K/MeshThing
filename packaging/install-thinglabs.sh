#!/bin/sh
# Install MeshThing on a Spotify Car Thing running Thing Labs firmware
# (Buildroot + BusyBox init + supervisord managing bluetoothd, qt-superbird-app
# and the Chromium kiosk).
#
# Usage:
#   sudo BIN=./dist/meshthing-arm64 ./packaging/install-thinglabs.sh
#
# The script is idempotent: it backs up /etc/supervisord.conf and only adds the
# meshthing program / wrapper commands once. Run it over ADB shell or SSH.
set -eu

HERE=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

if [ "$(id -u)" != "0" ]; then
  echo "install-thinglabs: must be run as root (on the Car Thing)" >&2
  exit 1
fi

if [ -z "${BIN:-}" ]; then
  for c in ./meshthing-arm64 ./dist/meshthing-arm64 ./meshthing ./bin/meshthing; do
    if [ -f "$c" ]; then BIN="$c"; break; fi
  done
fi
if [ -z "${BIN:-}" ] || [ ! -f "$BIN" ]; then
  echo "install-thinglabs: set BIN=/path/to/meshthing-arm64 (build with 'make dist-arm64')" >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "install-thinglabs: python3 not found (expected on Thing Labs firmware)" >&2
  exit 1
fi

# Root filesystem is read-only by default on this image.
mount -o remount,rw / 2>/dev/null || true

mkdir -p /home/meshthing /var/lib/meshthing
install -m 0755 "$BIN" /home/meshthing/meshthing
install -m 0755 "$HERE/meshthing-carthing-launch.sh" /home/meshthing/meshthing-start.sh
install -m 0755 "$HERE/chrome-kiosk-thinglabs.sh" /home/meshthing/chrome-start.sh

if [ ! -f /home/meshthing/supervisord.conf.orig ]; then
  cp -p /etc/supervisord.conf /home/meshthing/supervisord.conf.orig
fi

python3 - <<'PY'
import re
p = '/etc/supervisord.conf'
s = open(p).read()

# Point the kiosk program at our wrapper (waits for the daemon, then execs
# Chromium with the original flags).
s2, n = re.subn(
    r'(?m)^command=/usr/bin/chromium-browser/chrome .*$',
    'command=/home/meshthing/chrome-start.sh',
    s,
)
if n != 1:
    raise SystemExit('unexpected /etc/supervisord.conf: chromium command not found')
s = s2

block = '''[program:meshthing]
command=/home/meshthing/meshthing-start.sh --listen 127.0.0.1:8787 --state-file /home/meshthing/state.json --input-grab --input-devices /dev/input/event0,/dev/input/event1 --verbose
directory=/home/meshthing
numprocs=1
autorestart=true
autostart=true
startsecs=1
priority=80
redirect_stderr=true
stdout_logfile=/var/log/meshthing.log
stdout_logfile_maxbytes=1MB
stdout_logfile_backups=2
stdout_events_enabled=false
environment=HOME="/home/meshthing", XDG_CACHE_HOME="/var/cache"

'''
if '[program:meshthing]' not in s:
    marker = '[program:chromium]'
    if marker not in s:
        raise SystemExit('unexpected /etc/supervisord.conf: [program:chromium] not found')
    s = s.replace(marker, block + marker, 1)

open(p, 'w').write(s)
print('patched /etc/supervisord.conf')
PY

sync
supervisorctl reread >/dev/null 2>&1 || true
supervisorctl update 2>&1 | tail -4 || true
mount -o remount,ro / 2>/dev/null || true

echo
echo "MeshThing installed to /home/meshthing and wired into supervisord."
echo "  log:   tail -f /var/log/meshthing.log"
echo "  state: /home/meshthing/state.json"
echo "On first run, open the Radio tab on the Car Thing, Scan, pick your node"
echo "and enter the PIN shown on the node's screen."
echo
echo "Note: on this image a warm 'reboot' may leave the Bluetooth controller"
echo "unresponsive (btattach timeouts). Unplug and replug USB-C power instead."
