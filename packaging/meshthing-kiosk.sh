#!/bin/sh
# Launch a Chromium kiosk window pointed at the local MeshThing daemon.
#
# Images such as thing-revived or bridgething already ship their own Chromium
# kiosk setup; in that case point their existing kiosk URL at
# http://127.0.0.1:8787 instead of using this script. Environment overrides:
#   MESHTHING_URL            default http://127.0.0.1:8787
#   CHROME_BIN               Chromium binary to exec
#   MESHTHING_CHROME_PROFILE profile dir (default /tmp/meshthing-chromium)
set -eu

URL="${MESHTHING_URL:-http://127.0.0.1:8787}"
CHROME="${CHROME_BIN:-}"

if [ -z "$CHROME" ]; then
  for c in chromium chromium-browser google-chrome google-chrome-stable; do
    if command -v "$c" >/dev/null 2>&1; then
      CHROME="$c"
      break
    fi
  done
fi
if [ -z "$CHROME" ]; then
  echo "meshthing-kiosk: no Chromium binary found (set CHROME_BIN)" >&2
  exit 1
fi

# Wait for the daemon's HTTP API to come up (max ~15s).
i=0
while [ "$i" -lt 60 ]; do
  if command -v curl >/dev/null 2>&1; then
    curl -fsS -o /dev/null "$URL/api/state" 2>/dev/null && break
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O /dev/null "$URL/api/state" 2>/dev/null && break
  else
    break
  fi
  i=$((i + 1))
  sleep 0.25
done

exec "$CHROME" \
  --kiosk \
  --app="$URL" \
  --user-data-dir="${MESHTHING_CHROME_PROFILE:-/tmp/meshthing-chromium}" \
  --no-first-run \
  --no-default-browser-check \
  --disable-infobars \
  --disable-session-crashed-bubble \
  --disable-translate \
  --disable-features=TranslateUI,Translate,MediaRouter \
  --autoplay-policy=no-user-gesture-required \
  --check-for-update-interval=31536000 \
  --password-store=basic \
  --force-device-scale-factor=1
