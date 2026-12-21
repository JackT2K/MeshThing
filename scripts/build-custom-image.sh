#!/bin/bash
# Build a ready-to-flash MeshThing Car Thing image from the Thing Labs 8.9.2
# restore zip (https://thingify.tools/firmware, "8.9.2-thinglabs.zip").
#
# Usage (root needed for loop mount):
#   sudo ./scripts/build-custom-image.sh /path/to/8.9.2-thinglabs.zip \
#        [dist/meshthing-arm64] [MeshThing-CarThing-ThingLabs-8.9.2.zip]
#
# Output: a zip with the same files as the Thing Labs restore folder, but with
# system_a/system_b containing MeshThing preinstalled + configured in
# supervisord, and logo.dump carrying the MeshThing boot splash.
set -euo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
BASE_ZIP=${1:-}
BIN=${2:-$HERE/dist/meshthing-arm64}
OUT=${3:-$PWD/MeshThing-CarThing-ThingLabs-8.9.2.zip}

if [ -z "$BASE_ZIP" ] || [ ! -f "$BASE_ZIP" ]; then
  echo "usage: sudo $0 /path/to/8.9.2-thinglabs.zip [meshthing-arm64] [output.zip]" >&2
  exit 2
fi
if [ "$(id -u)" != "0" ]; then
  echo "build-custom-image: must be run as root (loop mount of system_a.ext2)" >&2
  exit 1
fi
[ -f "$BIN" ] || { echo "missing binary: $BIN (run 'make dist-arm64 VERSION=1.0.0')" >&2; exit 1; }
for tool in unzip zip python3 e2fsck mount; do
  command -v "$tool" >/dev/null || { echo "missing tool: $tool" >&2; exit 1; }
done
case "$OUT" in /*) ;; *) OUT="$PWD/$OUT" ;; esac
mkdir -p "$(dirname "$OUT")"

WORK=$(mktemp -d /tmp/meshthing-image.XXXXXX)
MNT="$WORK/mnt"
ROOT="$WORK/root"
mkdir -p "$MNT" "$ROOT"
cleanup() {
  if mountpoint -q "$MNT"; then umount "$MNT" || true; fi
  rm -rf "$WORK"
}
trap cleanup EXIT

echo "[1/6] extracting $BASE_ZIP"
unzip -q "$BASE_ZIP" -d "$ROOT"
for f in system_a.ext2 system_b.ext2 logo.dump boot_a.dump boot_b.dump; do
  [ -f "$ROOT/$f" ] || { echo "unexpected restore zip: missing $f" >&2; exit 1; }
done
if ! cmp -s "$ROOT/system_a.ext2" "$ROOT/system_b.ext2"; then
  echo "warning: system_a.ext2 and system_b.ext2 differ in base zip; patching slot A then copying to B" >&2
fi
cp "$ROOT/system_a.ext2" "$WORK/system.ext2"

echo "[2/6] mounting system image"
mount -o loop "$WORK/system.ext2" "$MNT"

echo "[3/6] installing MeshThing into rootfs"
install -d -m 0755 "$MNT/usr/share/meshthing" "$MNT/usr/share/meshthing/orig"
install -m 0755 "$BIN" "$MNT/usr/share/meshthing/meshthing"
install -m 0755 "$HERE/packaging/image-rootfs/meshthing-start.sh" "$MNT/usr/share/meshthing/meshthing-start.sh"
install -m 0755 "$HERE/packaging/image-rootfs/chrome-start.sh" "$MNT/usr/share/meshthing/chrome-start.sh"
install -m 0644 "$HERE/CREDITS.md" "$MNT/usr/share/meshthing/CREDITS.md"
cp -p "$MNT/etc/supervisord.conf" "$MNT/usr/share/meshthing/orig/supervisord.conf.orig"
cp -p "$MNT/etc/start_bluetoothd.sh" "$MNT/usr/share/meshthing/orig/start_bluetoothd.sh.orig"
printf 'MeshThing Car Thing image (%s)\n' "$(sha256sum "$BIN" | cut -c1-16)" > "$MNT/usr/share/meshthing/VERSION"

python3 - "$MNT/etc/supervisord.conf" <<'PY'
import re, sys
p = sys.argv[1]
s = open(p).read()

s, n = re.subn(r'(?m)^command=/usr/bin/chromium-browser/chrome .*$',
               'command=/usr/share/meshthing/chrome-start.sh', s)
if n != 1:
    raise SystemExit('chromium program not found in supervisord.conf')

# earlyoom's -f uses raw MemFree (ignoring reclaimable page cache); with the
# offline map layers that lets it kill Chromium during normal navigation.
# Without -f it uses MemAvailable, which is the correct pressure signal.
if '/usr/bin/earlyoom -f -m 1' not in s:
    raise SystemExit('earlyoom command not found in supervisord.conf')
s = s.replace('/usr/bin/earlyoom -f -m 1', '/usr/bin/earlyoom -m 1', 1)

# bluetoothd must start before meshthing (lower priority starts first).
pat = re.compile(r'(\[program:bluetoothd\]\n(?:[^\[]*\n)*?priority=)(\d+)')
s, n = pat.subn(lambda m: m.group(1) + '70', s, count=1)
if n != 1:
    raise SystemExit('bluetoothd program not found in supervisord.conf')

block = '''[program:meshthing]
command=/usr/share/meshthing/meshthing-start.sh --listen 127.0.0.1:8787 --state-file /var/lib/meshthing/state.json --history-file /var/lib/meshthing/messages.json --history-limit 1000 --settings-file /var/lib/meshthing/settings.json --prefs-file /var/lib/meshthing/prefs.json --input-grab --input-devices /dev/input/event0,/dev/input/event1 --verbose
directory=/usr/share/meshthing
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
environment=HOME="/var/lib/meshthing", XDG_CACHE_HOME="/var/cache"

'''
if '[program:meshthing]' not in s:
    marker = '[program:chromium]'
    if marker not in s:
        raise SystemExit('[program:chromium] not found in supervisord.conf')
    s = s.replace(marker, block + marker, 1)
# MeshThing now owns backlight/auto-brightness; keep the stock ALS daemon off.
m = re.search(r'\[program:backlight\](?:\n(?![\[]).*)*', s)
if m:
    block = re.sub(r'(?m)^autostart=true$', 'autostart=false', m.group(0), count=1)
    s = s[:m.start()] + block + s[m.end():]

open(p, 'w').write(s)
print('patched supervisord.conf')
PY

# bluetoothd must be the direct child of supervisord (no shell pipe/loop).
cat > "$MNT/etc/start_bluetoothd.sh" <<'BTD'
#!/bin/sh
exec /usr/libexec/bluetooth/bluetoothd -n -d --plugin=gap,deviceinfo 2>&1
BTD
chmod 0755 "$MNT/etc/start_bluetoothd.sh"

echo "[4/6] verifying and finalizing system images"
umount "$MNT"
# The factory restore image is dumped "not clean" (uninit_bg counters/padding),
# so fix metadata offline first; -fy only touches fs bookkeeping, not files.
e2fsck -fy "$WORK/system.ext2" >/dev/null 2>&1 || true
if ! e2fsck -fn "$WORK/system.ext2" >/dev/null 2>&1; then
  echo "warning: e2fsck still reports issues in the modified system image" >&2
fi
cp "$WORK/system.ext2" "$ROOT/system_a.ext2"
cp "$WORK/system.ext2" "$ROOT/system_b.ext2"

echo "[5/6] patching boot logo"
python3 - "$ROOT/logo.dump" "$HERE/branding/bootlogo.bmp" <<'PY'
import struct, sys, zlib
logo_path, bmp_path = sys.argv[1], sys.argv[2]
new_bmp = open(bmp_path, 'rb').read()
data = bytearray(open(logo_path, 'rb').read())
assert data[:8] == b'\0\0\0\0\2\0\0\0' and data[8:16] == b'AML_RES!', 'unexpected logo.dump header'
for base in (0x0, 0x400000):
    e = base + 0x80
    assert data[e + 32:e + 46] == b'bootup_spotify', 'bootup_spotify entry not found'
    size, off = struct.unpack_from('<II', data, e + 8)
    assert size == len(new_bmp), f'logo BMP size mismatch ({len(new_bmp)} != {size})'
    data[off:off + size] = new_bmp
    struct.pack_into('<I', data, e + 24, zlib.crc32(new_bmp) & 0xffffffff)
open(logo_path, 'wb').write(data)
print('patched logo.dump (bootup_spotify, both copies)')
PY

echo "[6/6] writing $OUT"
rm -f "$OUT"
( cd "$ROOT" && zip -q -r -9 "$OUT" . )
chown "${SUDO_UID:-0}:${SUDO_GID:-0}" "$OUT" 2>/dev/null || true
echo "done: $(ls -lh "$OUT" | awk '{print $5}') $OUT"
sha256sum "$OUT"
