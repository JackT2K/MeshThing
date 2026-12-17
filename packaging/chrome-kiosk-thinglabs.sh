#!/bin/sh
# Chromium kiosk launcher for the Thing Labs / stock-derived Car Thing image.
# Waits for the MeshThing daemon to answer before starting Chromium so the
# kiosk never lands on a "connection refused" error page after boot.
#
# Original command on the Thing Labs image (was: --app=file:///usr/share/qt-superbird-app/webapp/index.html):
#   /usr/bin/chromium-browser/chrome --no-sandbox --in-process-gpu \
#     --remote-debugging-port=2222 --user-data-dir=/var/cache/chrome_storage \
#     --kiosk --disable-pinch --allow-file-access-from-files --app=http://127.0.0.1:8787
set -u
URL="${MESHTHING_URL:-http://127.0.0.1:8787}"

i=0
while [ "$i" -lt 240 ]; do
  if curl -fsS -o /dev/null "http://127.0.0.1:8787/api/state" 2>/dev/null; then
    break
  fi
  i=$((i + 1))
  sleep 0.5
done

exec /usr/bin/chromium-browser/chrome \
  --no-sandbox --in-process-gpu \
  --remote-debugging-port=2222 \
  --user-data-dir=/var/cache/chrome_storage \
  --kiosk --disable-pinch --allow-file-access-from-files \
  --app="$URL"
