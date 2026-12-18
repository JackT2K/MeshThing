# Credits & attribution

MeshThing is an independent, community-built project. It is not affiliated
with or endorsed by Spotify or Thing Labs.

The prebuilt MeshThing Car Thing image is a modified restore image built on
top of the community Thing Labs 8.9.2 firmware. Attribution is based on the
notices and metadata present in this repository and in the base image
(`/etc/os-release`, the license file bundled with the stock image, and the
flashing tools' own credits).

## Base image and flashing

- **Thing Labs 8.9.2 firmware** — <https://thingify.tools/firmware>  
  Stock Car Thing Buildroot restore image used as the base for the prebuilt
  MeshThing custom image. The base image supplies the kernel/device blobs,
  Buildroot 2019.02.1 userspace, Chromium, Weston/Wayland, BlueZ, supervisord
  and the stock `qt-superbird-app`/boot assets. All credit for those components
  belongs to their respective authors and Thing Labs.
- **superbird-tool** — Thing Labs and Bishop Dynamics, forked from
  `bishopdynamics/superbird-tool`: <https://github.com/ThingLabsOSS/superbird-tool>  
  Partition layout, USB burn/restore protocol and restore tooling used to flash
  the image.
- **pyamlboot** by superna9999 — <https://github.com/superna9999/pyamlboot>  
  Amlogic USB boot/burning protocol library used by `superbird-tool`.
- **Terbium** — <https://terbium.app/>  
  Browser-based Car Thing flashing tool; the README and release notes include
  Terbium instructions alongside the CLI `superbird-tool` flow.

## Meshtastic

- **Meshtastic project** — <https://meshtastic.org/>  
  Open-source mesh networking firmware, phone API and ecosystem. MeshThing
  speaks the Meshtastic BLE Phone API and is not affiliated with or endorsed
  by Meshtastic LLC. Meshtastic is a registered trademark of Meshtastic LLC.
- **meshtastic/protobufs** — <https://github.com/meshtastic/protobufs> (GPL-3.0)  
  The generated Go protobuf code under `internal/pb/` is derived from these
  protocol definitions.

## Stock platform, hardware and open-source components

- **Spotify Car Thing** — the discontinued hardware this project targets.
  “Spotify” and “Car Thing” are trademarks of Spotify AB. This project is not
  affiliated with or endorsed by Spotify.
- **Buildroot 2019.02.1 and packages in the base image** — the base rootfs is a
  Buildroot system including Chromium, BlueZ, Weston/Wayland, Mali GPU blobs,
  Python, supervisor and other open-source/proprietary components. The stock
  image includes their license notices at
  `/usr/share/qt-superbird-app/webapp/license/os-license.txt`. When
  redistributing a modified or stripped image, retain that license notice (or
  an equivalent copy under `/usr/share/meshthing/licenses/`).

## Map data

- **Natural Earth** — <https://www.naturalearthdata.com/>  
  The offline node-map land outlines in `web/world.js` are derived from Natural
  Earth 1:110m land polygons. Natural Earth data is in the public domain.

## MeshThing

- MeshThing daemon, kiosk UI, image builder, boot splash and documentation are
  part of this repository and licensed under GPL-3.0 (see `LICENSE`).
