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

# The stock start script pipes bluetoothd through a shell loop, so supervisord
# tracks the shell instead of bluetoothd (restarts can orphan the daemon and
# cause "Unable to get on D-Bus" respawn loops). Exec bluetoothd directly.
if [ ! -f /home/meshthing/start_bluetoothd.sh.orig ]; then
  cp -p /etc/start_bluetoothd.sh /home/meshthing/start_bluetoothd.sh.orig
fi
cat > /etc/start_bluetoothd.sh <<'BTD'
#!/bin/sh
exec /usr/libexec/bluetooth/bluetoothd -n -d --plugin=gap,deviceinfo 2>&1
BTD
chmod 0755 /etc/start_bluetoothd.sh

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

# Start bluetoothd before the meshthing launcher (lower priority starts first).
def set_priority(text, name, value):
    pat = re.compile(r'(\[program:' + name + r'\]\n(?:[^\[]*\n)*?priority=)(\d+)')
    return pat.sub(lambda m: m.group(1) + value, text, count=1)

s = set_priority(s, 'bluetoothd', '70')

block = '''[program:meshthing]
command=/home/meshthing/meshthing-start.sh --listen 127.0.0.1:8787 --state-file /home/meshthing/state.json --history-file /home/meshthing/messages.json --history-limit 1000 --settings-file /home/meshthing/settings.json --prefs-file /home/meshthing/prefs.json --input-grab --input-devices /dev/input/event0,/dev/input/event1 --verbose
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
else:
    # Upgrade installs created before the Settings page / preferences existed.
    m = re.search(r'(?m)^(command=/home/meshthing/meshthing-start\.sh .*)$', s)
    if m:
        cmd = m.group(1)
        if '--settings-file' not in cmd:
            cmd += ' --settings-file /home/meshthing/settings.json'
        if '--prefs-file' not in cmd:
            cmd += ' --prefs-file /home/meshthing/prefs.json'
        s = s[:m.start()] + cmd + s[m.end():]

# MeshThing owns backlight/auto-brightness; keep the stock ALS daemon off.
m = re.search(r'\[program:backlight\](?:\n(?![\[]).*)*', s)
if m:
    block = re.sub(r'(?m)^autostart=true$', 'autostart=false', m.group(0), count=1)
    s = s[:m.start()] + block + s[m.end():]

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
