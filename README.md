# MeshThing — Meshtastic on the Spotify Car Thing

A self-contained firmware platform that turns a Spotify Car Thing into a
touchscreen + knob **Meshtastic client**. It connects over **Bluetooth LE** to
any stock Meshtastic node and turns the Car Thing into a proper mesh messaging
terminal: channels, direct messages, node roster, delivery tracking and radio
status.

No custom firmware is needed on the Meshtastic radio. The Car Thing speaks the
official Meshtastic BLE Phone API (the same protocol as the phone apps) and
runs a Chromium kiosk UI.

Screenshots and animations use the built-in themes (**Forest**, **Ocean**, **Ember**, **Violet**, **Daylight**) with anonymized, live-style sample data (ONLINE device, generic channels, nodes, messages, and locations).

> **User guide / wiki:** step-by-step flashing, Bluetooth pairing, and a
> walkthrough of every tab and control are in the
> [MeshThing Wiki](https://github.com/JackT2K/MeshThing/wiki) (also mirrored in
> [docs/wiki/Home.md](docs/wiki/Home.md)) — written as a practical guide rather
> than a technical reference.

![Chats](docs/screenshots/chats.png)

**Message search and quick replies** (search by sender, channel, or text; send saved quick replies from Chats):

| Message search | Quick replies |
| --- | --- |
| ![Message search](docs/screenshots/search.png) | ![Quick replies](docs/screenshots/quick-replies.png) |

**Channel details and analytics** (long-press a channel name in Chats to edit, share, mute, clear, and inspect local analytics):

| Channel details | Channel analytics |
| --- | --- |
| ![Channel details](docs/screenshots/channel-detail.png) | ![Channel analytics](docs/screenshots/channel-analytics.png) |

**Single-channel sharing** (generate a Meshtastic-standard QR/link containing only that channel from Channel details):

![Single-channel share QR](docs/screenshots/channel-share.png)

| On-screen keyboard | Nodes | Radio |
| --- | --- | --- |
| ![Keyboard](docs/screenshots/keyboard.png) | ![Nodes](docs/screenshots/nodes.png) | ![Radio](docs/screenshots/radio.png) |

**Settings categories and live search:** Settings opens on a category menu instead of one long page. Car Thing categories and dynamic Meshtastic node sections each open a focused sub-page, while the search field stays at the top and filters live across every page as you type.

| Settings category menu | Live settings search |
| --- | --- |
| ![Settings category menu](docs/screenshots/settings.png) | ![Live settings search](docs/screenshots/settings-search.png) |

**Nodes filter sheet** (heard-within window, direct-only, and MQTT visibility):

![Nodes filter menu](docs/screenshots/nodes-filter.png)

**Node map** (offline, works without Wi-Fi/internet; anonymized sample nodes):

![Node map](docs/screenshots/map.png)

**Estimated coverage blobs** (Coverage toggle; soft planning overlay sized from the current modem preset):

![Estimated coverage blobs](docs/screenshots/map-coverage.png)

**Node details, trends, neighbors, and traceroute** (tap a node for hardware, battery, position, telemetry, sparklines, neighbor links, and live tool replies):

| Node details | Traceroute response |
| --- | --- |
| ![Node details](docs/screenshots/node-detail.png) | ![Traceroute response](docs/screenshots/traceroute.png) |

**Mesh links topology** (Neighbor Info reports shown as a topology diagram and SNR link list from Nodes → Links):

![Mesh links topology](docs/screenshots/topology.png)

**Remote node management:** remote nodes have a **Remote admin** button in Node Details. It can send PKI-encrypted admin actions (reboot, shutdown, reset config, reset node DB, factory reset) and read/edit remote configuration one section at a time over LoRa (identity, LoRa, device, position, power, display, Bluetooth, security and local modules). Only the selected section is fetched to keep mesh traffic low; changes are sent with a session passkey and may restart the remote node. The remote node must list the connected radio's public key in its **Security → Admin keys**. Settings → Meshtastic node → **Security** shows the node's own public key and three editable **Admin key** slots (base64, 32 bytes).

| Remote admin over the mesh | Security and admin keys |
| --- | --- |
| ![Remote admin modal](docs/screenshots/remote-admin.png) | ![Security and admin keys settings](docs/screenshots/node-security.png) |

**Setup admin wizard:** Radio → **Setup admin on another node…** walks through authorizing the current radio on a second BLE node: it captures the current radio's public key, can temporarily disconnect and scan nearby BLE nodes, connects to the target with its PIN, adds the public key to the target's Security admin keys (if not already present), and automatically reconnects the original radio. If anything fails, the original radio is still restored.

![Setup admin wizard](docs/screenshots/admin-setup.png)

**Node config backup:** Settings → **Backup & Restore** saves the connected radio's owner names, editable settings and enabled channels to a local JSON backup on the Car Thing (mode 0600, under `node-backups/` beside the other MeshThing state). **Restore backup…** lists saved backups with date, node, section/channel counts and size; restoring uses an admin edit transaction to write all sections/channels before one reboot, and requires a two-tap confirmation. Backups contain channel encryption keys and admin public keys (not the radio's private key), so treat them as sensitive; restoring overwrites the connected node's config and channels.

| Backup & Restore page | Saved backups list |
| --- | --- |
| ![Backup and Restore page](docs/screenshots/node-backup.png) | ![Saved node config backups](docs/screenshots/node-backup-list.png) |

**Waypoints on the offline map** (received waypoints appear as diamonds; tap one for description, distance/heading from the connected node, expiry, Hide or Delete; **WP List** opens a scrollable waypoint list that centers the map when a row is tapped; use the **Waypoints** toolbar button to show/hide markers and **Hidden** to restore locally hidden ones; Drop places a new one with channel and expiry options):

| Waypoint details | Waypoint list |
| --- | --- |
| ![Waypoint details](docs/screenshots/waypoint.png) | ![Waypoint list](docs/screenshots/waypoint-list.png) |

**Dropping a waypoint on a specific channel with an expiry** (custom pickers default to Primary and 7 days):

| Waypoint channel picker | Expires picker | Drop waypoint dialog |
| --- | --- | --- |
| ![Waypoint channel picker](docs/screenshots/waypoint-channel.png) | ![Waypoint expiry picker](docs/screenshots/waypoint-expiry.png) | ![Drop waypoint dialog](docs/screenshots/waypoint-drop.png) |

**Waypoint list and map visibility:** open **WP List**, hide one waypoint locally, tap a row to center the map on it, restore hidden waypoints, then toggle **Waypoints** markers off and back on.

![Waypoint list and map visibility](docs/screenshots/waypoint-list.gif)

**Node actions and local module configuration** (each is its own Settings sub-page):

| Node actions | Module settings |
| --- | --- |
| ![Node actions](docs/screenshots/node-admin.png) | ![Module settings](docs/screenshots/node-modules.png) |

**Setting explanations and storage history** (tap the small **i** beside any Settings section for a guide; tap **View** beside Storage for the 30-day use-over-time popup):

| Setting explanation guide | Device & System status |
| --- | --- |
| ![Setting explanation guide](docs/screenshots/settings-guide.png) | ![System storage summary](docs/screenshots/storage-summary.png) |

![Storage use over time](docs/screenshots/storage-history.png)

**Pairing a radio** (Scan, pick a Meshtastic node, PIN, Connect):

![Radio pairing](docs/screenshots/radio-pairing.png)

**Knob-aware scrolling animations:** the physical Car Thing dial overhangs the upper-right of the screen, so controls near it shift left as they scroll past and slide back when clear.

| Nodes list | Settings categories and sub-pages |
| --- | --- |
| ![Nodes scrolling with dynamic knob-safe layout](docs/screenshots/nodes-scroll.gif) | ![Settings categories and sub-page navigation](docs/screenshots/settings-scroll.gif) |

**Map zoom and pan:** drag to pan, turn the knob or use the buttons to zoom; streets hide while moving and return when still.

![Map pan and zoom](docs/screenshots/map-pan-zoom.gif)

**Coverage overlay:** toggle Coverage on, zoom and pan with the soft estimated-coverage blobs, then toggle it off again.

![Coverage overlay animation](docs/screenshots/map-coverage.gif)

**On-screen keyboard animations** (live-style sample data):

| Touch typing | Rotary-dial typing | Predictive typing |
| --- | --- | --- |
| ![Touch typing on the on-screen keyboard](docs/screenshots/keyboard-touch.gif) | ![Dial typing on the on-screen keyboard](docs/screenshots/keyboard-dial.gif) | ![Predictive typing on the on-screen keyboard](docs/screenshots/keyboard-predictive.gif) |

> **Status.** The daemon, protocol client, BLE transport, HTTP/SSE API and
> kiosk UI are implemented and covered by automated tests (including the race
> detector and a headless‑Chromium UI smoke test against the built‑in mock
> node). It has also been brought up **live on a physical Spotify Car Thing
> running Thing Labs firmware connected to a stock Meshtastic node**: scanning,
> legacy passkey pairing, encrypted GATT access, full config sync (nodes,
> channels and radio config), the Chromium 69 kiosk UI, rolling message
> history, live channel and direct messaging, the Settings page (brightness,
> auto brightness, UI preferences, live CPU/RAM stats, maintenance), node
> info panels with position/telemetry/traceroute tools, channel management,
> and Meshtastic node admin reads/writes over BLE were verified. The prebuilt
> custom image (Thing Labs 8.9.2 base + MeshThing + boot splash) is tested on
> the physical Car Thing, including warm-reboot recovery via GPIO493. See
> [Status & known limitations](#status--known-limitations).

---

## How it works

```
 ┌────────────────────────── Spotify Car Thing (Amlogic S905D2, Linux) ─────────────────────────┐
 │                                                                                              │
 │   Chromium kiosk (800×480 touch UI)          meshthing daemon (static Go binary)             │
 │   ┌───────────────────────────────┐  SSE/HTTP  ┌──────────────────────────────┐              │
 │   │  Chats · Nodes · Radio        │◄──────────►│  supervisor / auto-reconnect │              │
 │   │  on-screen keyboard, knob     │            │  Meshtastic phone API client │              │
 │   └───────────────────────────────┘            │  evdev knob/button bridge    │              │
 │                                                └──────────────┬───────────────┘              │
 └───────────────────────────────────────────────────────────────┼──────────────────────────────┘
                                                                 │ BLE GATT (BlueZ / D-Bus)
                                                   ┌─────────────▼─────────────┐
                                                   │  Stock Meshtastic node    │
                                                   │  Stock Meshtastic node    │
                                                   │  (LoRa mesh underneath)   │
                                                   └───────────────────────────┘
```

- **One static binary.** `meshthing` embeds the web UI, talks to BlueZ over the
  system D‑Bus (no cgo, no Python/Node on the device) and serves the UI on
  `127.0.0.1:8787`.
- **BLE only.** The Car Thing has no Wi‑Fi and no LoRa radio; Bluetooth 4.2
  (BR/EDR + BLE, via the Cypress/Infineon CYW20706) is its only radio. ESP32‑S3
  and nRF52840 Meshtastic boards are BLE‑only, so BLE is the one common link.
- **Stock node, no custom radio firmware.** The daemon connects as a BLE central
  to the node's Meshtastic GATT service, performs `want_config`, syncs nodes,
  channels and LoRa config, then sends/receives `TEXT_MESSAGE_APP` packets and
  correlates `ROUTING_APP` ACKs for delivery status.
- **One BLE client at a time.** A Meshtastic node accepts a single BLE
  connection; close the phone app while the Car Thing is connected.

### Meshtastic BLE protocol used

| Purpose | UUID |
| --- | --- |
| Mesh service | `6ba1b218-15a8-461f-9fa8-5dcae273eafd` |
| `toradio` (write, request) | `f75c76d2-129e-4dad-a1dd-7866124401e7` |
| `fromradio` (read, one packet per read; empty = drained) | `2c55e69e-4993-11ed-b878-0242ac120002` |
| `fromnum` (notify wake counter) | `ed9da18c-a800-4f66-a670-aa7547e34453` |

Pairing uses a BlueZ agent registered by the daemon. Default PIN is `123456`;
if your node shows a random PIN on its screen, enter it in **Radio → PIN**
before connecting. `fromradio` is drained on every `fromnum` notification, after
every write, and on a short safety timer.

---

## Quick start (no hardware needed)

Requires Go 1.22+ (developed on Go 1.27) to build; the resulting binary has no
runtime dependencies.

```bash
make build
./bin/meshthing --mock --input=false
# open http://127.0.0.1:8787
```

`--mock` starts a simulated Meshtastic node with four nodes, two channels, a
greeting message, auto‑ACK for direct messages and canned replies. It is the
fastest way to explore the UI or develop on a laptop. You can also run
`make run-mock`.

### Real BLE on a Linux desktop / Car Thing

```bash
# needs BlueZ + a system D-Bus, and typically root or bluetooth group
sudo ./bin/meshthing --verbose
# open http://127.0.0.1:8787, go to Radio, Scan, pick your node, Connect
# or pass --addr AA:BB:CC:DD:EE:FF directly
```

Useful flags:

| Flag | Default | Meaning |
| --- | --- | --- |
| `--listen` | `127.0.0.1:8787` | HTTP/SSE listen address |
| `--mock` | off | use the built-in simulated node |
| `--addr` | – | BLE address to connect to at startup |
| `--pin` | `123456` | BLE pairing PIN / passkey |
| `--adapter` | `hci0` | BlueZ adapter id |
| `--state-file` | – | remember last address/PIN for auto-reconnect |
| `--history-file` | – | persist a rolling message log to this JSON file (survives reboots; enabled on Car Thing installs) |
| `--history-limit` | `1000` | number of messages kept in RAM and in the rolling log (50..50000) |
| `--settings-file` | – | persist display settings (auto brightness, manual brightness) to this JSON file |
| `--prefs-file` | – | persist local UI preferences (timeout, clock, layout, history limit, auto-connect) to this JSON file |
| `--input` | on | bridge Linux evdev buttons/knob to the UI |
| `--input-devices` | auto | explicit comma-separated `/dev/input/eventN` list |
| `--input-map` | – | JSON overrides for evdev → action mapping |
| `--input-grab` | off | grab input devices exclusively (prevents double events) |
| `--input-probe` | – | print input device names + events, then exit (Ctrl+C) |
| `--verbose` | off | debug logging |
| `--version` | – | print version |

---

## Running on the Car Thing

The Car Thing needs a community Linux image because Spotify's stock OS cannot
run third-party software. The daemon is image-agnostic: it needs **systemd (or
any init), BlueZ, a Chromium‑based kiosk, and evdev** — which
[thing-revived](https://github.com/andremmfaria/thing-revived) (Yocto +
Chromium 147 kiosk), [bridgething](https://github.com/JoeyEamigh/bridgething),
[NixOS‑superbird](https://github.com/joeyeamigh/nixos-superbird) and similar
images provide.

### 1. Build for the Car Thing

The S905D2 is a 64‑bit Cortex‑A53; some community root filesystems (e.g.
llizardOS) are 32‑bit ARMv7. Build whichever matches your image:

```bash
make dist            # dist/meshthing-arm64, dist/meshthing-armv7, dist/meshthing-amd64
```

Binaries are static (`CGO_ENABLED=0`), stripped, ~11 MB.

### 2. Install

```bash
# from your workstation
scp dist/meshthing-arm64 packaging/* root@<carthing>:/tmp/   # or copy via USB/SD

# on the Car Thing
chmod +x /tmp/install-carthing.sh
/tmp/install-carthing.sh            # add --kiosk to also install the generic Chromium kiosk unit
```

That installs:

- `/usr/local/bin/meshthing`
- `/etc/systemd/system/meshthing.service` (runs `--state-file /var/lib/meshthing/state.json --input-grab`)
- `/usr/local/bin/meshthing-kiosk` + `meshthing-kiosk.service` (if `--kiosk`)

Then:

```bash
systemctl daemon-reload
systemctl enable --now meshthing.service
journalctl -u meshthing -f
```

Open `http://127.0.0.1:8787` on the device (or start the kiosk). In **Radio**,
tap **Scan**, pick your Meshtastic node, check the PIN and **Connect**. The
address/PIN are saved to `/var/lib/meshthing/state.json`, so after a reboot the
daemon reconnects automatically.

**Kiosk integration.** If your image already launches Chromium kiosk for its
own UI (thing-revived, bridgething, DeskThing, …), don't install the generic
kiosk unit — point the existing kiosk's URL/launcher at
`http://127.0.0.1:8787` instead (e.g. patch the image's kiosk service or use its
app/URL setting). `wayland`/DRM/EGL flags for the Car Thing panel are best
taken from the image's existing kiosk command line. The bundled
`meshthing-kiosk.sh` is a generic fallback for images with a working Chromium.

### Thing Labs firmware (tested image)

[Thing Labs firmware](https://thingify.tools/firmware) (8.9.2 is the version
tested) is a Buildroot image using BusyBox init + **supervisord** for
`bluetoothd`, `qt-superbird-app`, Chromium 69 kiosk and `adbd`. MeshThing has a
dedicated installer and two small launchers for it:

```bash
make dist-arm64
adb push dist/meshthing-arm64 packaging/ /tmp/
adb shell
# on the Car Thing (adb shell is already root):
cd /tmp/packaging && sh install-thinglabs.sh        # BIN defaults to ../meshthing-arm64
```

What `install-thinglabs.sh` does:

- copies the binary and helpers to `/home/meshthing/` and points supervisord's
  Chromium program at `/home/meshthing/chrome-start.sh` — a wrapper that waits
  for `http://127.0.0.1:8787/api/state` before starting Chromium with the
  image's original kiosk flags, so the kiosk never lands on a connection error
  page during boot;
- adds a `[program:meshthing]` supervisord entry (priority 80, before Chromium)
  running `/home/meshthing/meshthing-start.sh`;
- starts `bluetoothd` before MeshThing (priority 70 vs 80) and rewrites
  `/etc/start_bluetoothd.sh` to `exec` bluetoothd directly instead of piping
  it through a shell loop, so supervisord can restart it cleanly without
  leaving an orphan holding `org.bluez` (backup:
  `/home/meshthing/start_bluetoothd.sh.orig`);
- backs up the original supervisord config to
  `/home/meshthing/supervisord.conf.orig` (root filesystem is remounted rw for
  the edit and back to ro afterwards).

Two quirks of this image's 4.9 Bluetooth stack are handled by
`meshthing-carthing-launch.sh` and are worth knowing:

1. **SMP fixed channel missing after auto-power-on.** If `hci0` was powered at
   boot, the kernel logs `Bluetooth: SMP security requested but not available`
   and pairing/GATT encryption cannot be set up (characteristic reads/writes
   just hang). A mgmt power cycle (`btmgmt --index 0 power off; … power on`)
   re-registers the SMP channel — confirmed by `le_min_key_size` appearing
   under `/sys/kernel/debug/bluetooth/hci0/`.
2. **LE Secure Connections pairing fails; legacy passkey works.** With SC on,
   the Car Thing's kernel immediately fails the pairing after the node's
   Pairing Response (`SMP: Pairing Failed, Unspecified reason`). Turning SC off
   (`btmgmt --index 0 sc off`) makes the kernel use legacy passkey pairing, at
   which point `Device1.Pair` succeeds using the PIN shown on the node.

`meshthing-start.sh` waits for BlueZ, performs
`power off → le on → sc off → power on`, checks the settings stuck, and then
execs the daemon. The node's legacy bond is stored by BlueZ in
`/var/lib/bluetooth` and persists across boots, so subsequent boots reconnect
without re-entering the PIN.

Other Thing Labs notes from bring-up:

- **Cold boot after a warm reboot.** A warm `reboot` can leave the Bluetooth
  controller uninitialised (`btattach`/`hci0` timeouts, BD address
  `00:00:00:00:00:00`). Unplug USB-C power for a second and plug it back in to
  cold-boot; `hci0` then comes up normally.
- **Clock.** There is no working RTC battery on this unit, so a cold boot
  starts at 2015-01-01. Once the node database arrives, MeshThing syncs the
  system clock from the newest node timestamp (the Meshtastic node's clock is
  GPS/phone-synced), so message times and the header clock are correct.
- **FromNum notifications.** BlueZ 5.49 notifications on this image did not
  reliably wake the reader, so the BLE transport also polls `fromradio` every
  50 ms as a fallback. Syncing 200+ nodes takes roughly 20–45 s over BLE; that
  is normal, and SSE state pushes are coalesced to 300 ms during config sync
  so the kiosk stays responsive while the DB streams in.
- **Kernel device list:** `event0` = `gpio-keys` (back = `KEY_ESC`, presets =
  `KEY_1`..`KEY_4`, knob press = `KEY_ENTER`, fifth top button = `KEY_M`),
  `event1` = `rotary@0` (`REL_HWHEEL`), `event2` = `aml_vkeypad`,
  `event3` = `tlsc6x` touchscreen
  (not grabbed; Chromium gets touch through Weston). The default input map
  covers these codes; `--input-grab` is passed for `event0,event1` so Chromium
  does not also react to raw arrow/Enter keys.

### 3. Knob and buttons (evdev)

The Car Thing's knob, back button and preset buttons are Linux evdev devices;
the daemon bridges them to the UI over SSE, so no browser key mapping is
required.

Default mapping (editable with `--input-map`):

| Input | Action |
| --- | --- |
| Knob rotate / arrow keys | `up` / `down` — move selection in Chats, Nodes, Radio and the on-screen keyboard |
| Knob press / `Enter` | `select` — open composer, send DM, connect to highlighted node, press key |
| Back button / `Esc` | `back` — close keyboard, leave a tab |
| Preset 1–4 (`1`–`4`) | Chats / Nodes / Radio / Settings |
| Fifth top button (`KEY_M`) | `sleep` — turn the screen off; when slept this way, the fifth button (or a message allowed by **Wake for messages**) wakes it. Touch, knob, and preset buttons are ignored so pocket bumps keep it dark. |
| Right arrow | open composer (Chats) |

Because the exact evdev codes emitted by each Car Thing image/device tree can
differ, the fastest way to check yours is:

```bash
meshthing --input-probe
# press every button and turn the knob; note the "type=… code=…" lines
```

Then create an override map, e.g. `/etc/meshthing/input.json`:

```json
{
  "1:103": "up",
  "1:108": "down",
  "1:28": "select",
  "1:1": "back",
  "1:2": "preset1",
  "2:7": "rot:down"
}
```

(`type 1` = `EV_KEY`, `type 2` = `EV_REL`; `rot:X` means positive rotation emits
`X` and negative rotation emits the opposite direction.) Pass
`--input-map /etc/meshthing/input.json`, or `--input-devices
/dev/input/eventN,...` to select devices explicitly. With `--input-grab` the
daemon takes exclusive control of the knob/buttons so Chromium never sees
duplicate arrow/Enter key events; touch and physical keyboards are left alone.
Without `--input-grab`, touch and virtual keys still work — knob presses may
just be processed twice if Chromium also receives them.

The UI can always be driven by touch alone: tap threads, bubbles, tabs, the
composer, and the on-screen QWERTY/numeric keyboard.

---

## Features

- **Knob-aware layout** — the Car Thing's physical rotary dial overhangs a
  circular area in the upper-right of the 800×480 screen. Controls, pickers,
  toggles and list actions that land under that area are detected on render,
  scroll and resize and shifted just clear of it, while the rest of the page
  keeps the full screen width.
- **Chats** — channel threads plus direct-message threads, unread previews,
  sender colours, SNR/hop metadata, timestamps, and own-message delivery state:
  `sending… → sent → ✓ delivered`, or `failed: <routing error>` / `no ack`.
  Tap a sender's name on a message (or in a quoted reply) to open that node's
  details; Back returns to the same chat. The Chats header has an **Unread**
  filter and **Search** sheet (filters by sender, channel, or message text;
  tapping a result jumps to that message). Each conversation's **⋯** menu can
  mark it read/unread, mute the channel, ignore a DM peer, send a quick reply,
  or clear the conversation after confirmation. Per-thread drafts are saved
  locally and restored when switching threads or reloading. Failed/no-ack
  messages can be retried from the message menu (**Resend**). **Press and hold
  a channel name** in the thread list or thread header to open **Channel
  details**: edit that channel, share only that channel as a QR/link, mute it,
  mark it read/unread, or clear its messages, plus local analytics (message and
  24-hour counts, participants, unread, reactions, replies, average/best SNR,
  average hops, last message, top senders, and a 7-day activity chart).
- **Favorites, ignored nodes, and notifications** — star favorite nodes to pin
  them above other nodes, or ignore a node to silence its messages, unread
  badges, and wake alerts. Channels can be muted individually. **Wake for
  messages** supports **All messages**, **DMs & favorites only**, or **Never**;
  optional **Keep locked on message wake** lights the screen with a lock banner
  while still requiring the fifth button to unlock, and **Quiet hours** silence
  wake and toast popups during a daily window.
- **Quick replies** — an editable list of up to 12 canned messages (for example
  “On my way”, “Copy that”, “At camp”). The composer's **Quick** button and
  conversation actions menu send them immediately; edit the list in Settings.
- **Message reactions & replies** — press and hold a message (touch or mouse) to
  open a tapback/reply menu. Pick one of eight color emoji reactions (👍 ❤️ 😂 😮
  😢 🙏 🎉 🔥) or **Reply**; the rotary knob moves focus across the options and
  presses to select. Reactions use the Meshtastic tapback packet format
  (`reply_id` targeting the original packet ID plus the `emoji` indicator), are
  attached to the original message as grouped chips with your own reactions
  highlighted, and are not shown as separate bubbles, unread messages, or thread
  previews. Replies send `reply_id` and show a quoted sender/preview reference in
  both sent and received bubbles, with cancel controls in the thread and keyboard.
- **Sending** — channel broadcast or direct message (`want_ack` on DMs, sent on
  the primary channel as Meshtastic expects), 233-byte UTF-8 limit, byte
  counter, on-screen keyboard (letters, digits/symbols, color emoji panel,
  backspace, comma/period/space) navigable by knob and by touch. A predictive
  suggestion bar completes the current word and predicts likely next words
  from built-in offline data plus your own message history; tapping a
  suggestion inserts it. Shift once
  uppercases the next letter; pressing Shift twice enables **Caps Lock**
  (`CAPS` highlighted), and a third press clears it. The smiley key opens a
  32-emoji color grid (with ABC and backspace) that works by touch or rotary
  knob; emoji backspace removes the whole emoji. Emojis render in color via
  Noto Color Emoji in the draft, thread previews, and sent/received message
  bubbles, while surrounding text keeps the normal UI font. With the keyboard open the
  rotary wheel walks the keys in reading order — left-to-right across a row,
  then onto the next row (reversing the wheel walks backwards; pressing the
  knob types the highlighted key).
- **Nodes** — self node first, then most recently heard; short-name avatar,
  ID, role, battery/voltage (shows `⚡ powered` above 100%), SNR, hops,
  coordinates, relative last-heard. The top bar also shows the local node's
  battery percentage (or `Powered` when on external power) when reported.
  Selecting a node opens a **node info** panel with hardware/role/heartbeat,
  battery, utilization, uptime, position, environment/air-quality telemetry
  and the latest traceroute result. Nodes that report a position get a **View
  on map** button that opens the offline map centered on that node at state
  zoom, with a highlight ring around its marker (works from Chats sender
  details too). From there you can open a DM or request
  **Position**, **Device telemetry**, **Environment**, **Air quality**, or
  **Traceroute**; replies update the panel live over SSE. Node Details also
  shows **Telemetry trends** sparklines built from a local rolling history of
  battery, voltage, SNR, temperature, humidity, pressure, air quality, and IAQ,
  plus a **Neighbors** list from Neighbor Info reports (tap a neighbor to open
  its node details) and distance/bearing from the local node when both
  positions are known. The Nodes toolbar **Links** button opens a **Mesh
  links** sheet with a topology diagram and per-link SNR list. Favorite nodes
  are pinned after the local node and marked with a star; ignored nodes are
  marked and excluded from alerts. The Nodes toolbar
  has a **Sort** picker (**Recent**, **Name A–Z**, **Nearest hops**, **Battery**)
  and a **Filter** sheet: **Heard within** (any time, 15 min, 1 h, 6 h, 24 h,
  3 days, 7 days, 30 days), **Direct nodes only**, and **Hide MQTT nodes**.
  The local node stays pinned first and the toolbar shows filtered/total counts;
  sort and filters are persisted in preferences. The **Map** button opens an
  offline world map (embedded Natural Earth data, no internet or tiles
  required): a 1:110m land texture for the world overview, with 1:10m land
  coastlines, country/territory borders, state/province borders, rivers,
  lakes, railways, urban areas, local/unknown roads, and main roads (major
  highways plus secondary/road lines), simplified at ~0.005° and loaded per
  layer/region on demand (North America, South America, Europe, Africa, Asia,
  Oceania) when zoomed in.
  Progressive **labels** adapt to the visible span with collision avoidance:
  at whole-country/continent scale, country/territory and state names only; at
  multi-state scale, main cities join in; at state/local scale, all named
  populated places (Natural Earth worldwide plus ~25k GeoNames US/Canadian
  towns and municipalities, ~31.7k total) compete for space, with deeper zoom
  separating and revealing smaller towns. The compact global label point file
  is ~1.7 MiB. Zoom is deep (up to 5000×, block/neighborhood scale) with
  adaptive lat/lon grid lines and progressively smaller markers at extreme
  zoom. Located nodes are drawn as coloured markers (local node
  highlighted) with short-name labels for every visible marker, auto-fitted to
  the filtered nodes.
  The **Coverage** button (off by default) overlays soft, merged estimated
  direct-coverage blobs around located nodes, sized from the current modem
  preset's typical Meshtastic range (for example Long Fast ~10 km, Short Fast
  ~3 km, Long Moderate ~20 km). Blobs stay readable around markers at wide
  zoom and expand to mapped scale as you zoom in. A small map legend shows the
  active estimate while coverage is on; tap **Coverage** again to return to
  the clean map. Blobs use one cached sprite stamp per node, so the overlay
  adds negligible CPU cost during pan/zoom. These are planning estimates only
  — terrain, antenna, height and foliage change real coverage.
  Drag to pan, use −/+/Fit/Coverage/Waypoints, turn the rotary knob or mouse wheel to zoom
  (rotating/scrolling down zooms in, up zooms out); tapping a marker (or
  pressing the knob near one) opens the full node
  detail/tools panel. Shared **waypoints** are drawn as diamond markers with
  labels; the **Waypoints** toolbar button toggles their display, **WP List**
  opens a waypoint list where tapping a row centers the map on that waypoint,
  and tapping a marker shows its name, description, expiry, **Distance to pin**
  and **Heading to pin** computed from the connected node's position, plus
  **Hide** (local to this Car Thing) and two-tap **Delete** (broadcasts an
  expiry=1 deletion). A **Hidden N** button restores hidden waypoints. The
  **Drop** button enters placement mode—tap the map to pick coordinates, then
  name/describe, choose the target **Channel** (custom picker, default
  Primary) and **Expires** (Never, 1 h, 8 h, 1 day, 3 days, 7 days, 30 days;
  default 7 days) before broadcasting. Filters
  apply to the map and hidden-by-filter counts are shown in the footer. While
  dragging or zooming, heavy vector layers and text labels are suspended in
  favor of the cached world texture, grid, and markers; they return as soon
  as movement stops, keeping panning and knob/wheel zoom smooth at deep zoom.
  Map detail layers are stored as compact pre-projected little-endian binary
  files (`web/map/*.bin`) and loaded per layer/region on demand, avoiding large
  JSON parse spikes on the Car Thing's 512 MB RAM; regions outside the view are
  dropped from the in-memory cache. The complete map payload is ~15.3 MiB,
  well below 25% of the available storage on the root partition. Map detail
  layers are generated reproducibly by `scripts/make_map_data.py`. The roster is **virtualized**
  (only the visible ~10 rows are in the DOM, with a cheap signature check so
  unchanged telemetry does not trigger rebuilds), which keeps 200+ node
  meshes smooth on the Car Thing's S905D2/Chromium 69.
- **Radio** — connection state, error banner, BLE scan list (Meshtastic nodes
  flagged and sorted first), address/PIN entry with on-screen keyboard,
  Connect / Disconnect, and node info (firmware, region, modem preset, hop
  limit, role, channels).
- **Settings** — local display/UI, maintenance and Meshtastic node admin:
  - **Category menu and sub-pages** — Settings opens on a category menu
    instead of one long page. **Car Thing** categories are Display, Chat &
    Replies, Screen & Wake, Appearance & Controls, Device & System,
    Maintenance, and Backup & Restore. **Meshtastic node** categories are Node
    actions, Channels, and each configurable node section reported by the
    radio. Tapping a category opens its dedicated page; use the on-screen
    **‹ Settings** button, hardware **Back**, or tap the active Settings tab to
    return to the category menu. The search bar stays at the top of every page.
  - **Display** — auto brightness toggle using the Car Thing's TMD2772
    ambient light sensor (smoothed curve with hysteresis; the stock
    `sp-als-backlight` daemon is disabled so MeshThing owns the backlight),
    plus a manual **brightness** slider (5–100 %, left = dim, right = bright)
    with −/+ buttons. The `aml-bl` backlight sysfs value is inverted (lower raw
    value = brighter), which the display manager accounts for. Manual
    brightness is re-applied to the backlight on startup, not only after
    touching the slider; settings persist in `settings.json`.
  - **Chat & Replies / Screen & Wake / Appearance & Controls** — screen
    timeout/dim (off, 30 s, 1 m, 5 m; dims the
    backlight and wakes on any touch/knob input), **Sleep** (off, 30 s–1 h;
    turns the display off after inactivity and restores brightness on touch,
    knob input, or—when **Wake for messages** allows it—a new incoming
    message). Pressing the fifth top button to sleep uses a pocket-safe lock:
    touch, knob, and preset buttons are ignored until that button is pressed
    again, or a message wakes it according to **Wake for messages** (All / DMs
    & favorites / Never). Additional controls: **Keep locked on message wake**
    (light the screen with a lock banner until the fifth button unlocks it),
    **Quiet hours** with start/end time pickers, and an editable **Quick
    replies** list. **Theme**
    (Forest, Ocean, Ember, Violet, Daylight; recolors the
    UI and map), 12/24-hour clock, manual UTC offset, knob/arrow direction
    (normal/reversed), normal/large text size, message history limit
    (250–50000, trims RAM+disk), auto-connect on boot, show/hide message
    details (time/SNR/hops/status), compact chat bubbles, and unread badges on
    threads + Chats tab with a new-message banner toast; persisted history is
    not marked unread after reconnects or reboots. Persists in `prefs.json`.
    All pickers are custom touch sheets (no native `<select>` popups, which
    crash Chromium 69 on the Car Thing's Wayland stack).
  - **Settings search** — a sticky **Search settings…** field at the top of
    Settings opens the on-screen keyboard and filters live across every
    category page: local controls, backups, node actions, channels and
    Meshtastic node sections. Matching is live over labels, descriptions and
    section headings; dependent settings stay hidden, **Clear** restores the
    current sub-page (or the menu), and an empty-state message appears when
    nothing matches.
  - **Device & System / Maintenance** — version, mode, uptime, adapter link, clock
    sync (from live node packet `rx_time`; stale queued packets never move the
    clock backwards), saved node, history count + history file size, live
    **CPU**, **RAM**, load average, thermal temperature, a compact overall
    **Storage** line (used / capacity, with a **View** button), and backlight
    info. **View** opens a storage popup with a 30-day **storage use over
    time** graph (a lightweight sample every 30 minutes, kept in
    `storage-history.json` on the settings volume) plus a per-filesystem
    breakdown (MeshThing data, data partition, system root) and free-space
    stats;
    two-tap-confirmed **Forget node** (clears saved address/PIN, disconnects,
    removes the BlueZ bond), **Clear history** (also resets local unread
    state), **Restart Bluetooth** (power-cycles `hci0` with LE on / Secure
    Connections off, then reconnects), **Reload UI**, **Reboot**, and
    **Factory reset** (forgets node, clears history, resets display +
    preferences, then reboots).
  - **Meshtastic node settings** — live admin over BLE (session passkey
    handshake via `ADMIN_APP`): edit node identity (long/short name), LoRa
    radio (region, preset, hop limit, TX enable/power), Device (role,
    rebroadcast mode, node-info interval, button/LED options), Position,
    Power, node Display, Bluetooth (enabled, pairing mode, fixed PIN),
    **Security** (managed mode, packet signature policy, serial console, debug
    log API, admin channel), and local **Modules** (Telemetry, Store &
    Forward, Range Test, Canned Messages, Neighbor Info, Detection Sensor, Pax
    Counter). Settings that need Wi-Fi or internet service — the node Network
    and MQTT module sections, MQTT ignore, and channel MQTT uplink/downlink —
    are intentionally omitted so every control works locally. Every Settings
    section also has a small **i** button that opens a plain-language
    description of each setting in that section. Dependent options stay
    compact until their parent is enabled — for example manual brightness
    hides under auto brightness, quiet-hour times under quiet hours, module
    fields under a module's Enabled toggle, fixed PIN under Fixed PIN pairing,
    and GPS fields under a fixed position. Forms use touch/number
    steppers plus the on-screen keyboard; every save sends
    `set_config`/`set_owner`/`set_module_config` and the node usually restarts
    to apply it (MeshThing shows a notice, drops/reconnects and re-syncs the
    config). A two-tap-confirmed **Node actions** card sends one-shot admin
    commands: reboot, shutdown, reset config, reset node DB, or factory reset
    the node (the last also clears its BLE pairing).
  - **Channels** — manage the node's channel table over admin messages: edit
    channel name, choose a key (keep current, generate a new random 256-bit
    key, default public key, no encryption, or enter custom base64), add
    secondary channels (up to 8 slots) and delete
    secondary channels (primary cannot be deleted). Custom keys are shown so
    they can be shared with other nodes on that channel. **Share QR** builds a
    Meshtastic-standard `meshtastic.org/e/#…` share URL/ChannelSet (enabled
    channels plus current LoRa config), shows it as text, and renders a QR PNG
    on-device for scanning with the Meshtastic app. **Share channel** in
    Channel Details creates the same share code with only that single channel.
- **Resilience** — startup auto-connect from `--addr`/state file (can be
  disabled in Settings), reconnect (5 s), config handshake retries, 30 s
  heartbeat, link-loss detection, and a serialized BLE drain loop.
- **Mock mode** for full UI/protocol development without hardware.

### HTTP / SSE API

The daemon exposes a small localhost API used by the kiosk UI:

| Endpoint | Description |
| --- | --- |
| `GET /` | embedded kiosk UI (`index.html`, `app.js`, `style.css`) |
| `GET /api/state` | current `mesh.State` snapshot (JSON) |
| `GET /api/events` | SSE stream: `{"type":"state","state":{…}}` and `{"type":"input","action":"…"}` |
| `POST /api/send` | `{"text":…,"channel":0,"dest":0}` — `dest:0` = channel broadcast; `dest:<nodeNum>` = DM |
| `POST /api/connect` | `{"address":"AA:BB:CC:DD:EE:FF","pin":"123456"}` |
| `POST /api/disconnect` | drop link and stop auto-reconnect |
| `GET /api/scan?timeout=6` | BLE scan: `{"devices":[{address,name,rssi,meshtastic},…]}` |
| `GET/POST /api/settings` | display state; POST `{auto_brightness?, brightness?}` |
| `POST /api/display/idle` | `{"idle":true|false}` — dim/restore the backlight |
| `GET/POST /api/prefs` | local UI preferences JSON / partial `PrefsPatch` |
| `GET/POST /api/node-settings` | Meshtastic node settings form schema (including channels); POST `{section, values}` sends admin config |
| `POST /api/node-channels` | `{action:"add|save|delete", …}` — channel name/key management over `set_channel` |
| `POST /api/node/tool` | `{"node_num":…,"action":"position|device|environment|air|traceroute"}` — request node data |
| `POST /api/node/action` | `{"action":"reboot|shutdown|reset_config|reset_nodedb|factory_reset"}` — node admin action |
| `POST /api/resend` | `{"id":…}` — retry a failed/no-ack outgoing message |
| `POST /api/waypoint` | `{"name":…,"description":…,"latitude":…,"longitude":…,"expire":…,"channel":…}` — broadcast a waypoint (`expire` is epoch seconds; `2147483647` means never) |
| `POST /api/waypoint/delete` | `{"id":…,"channel":…}` — broadcast a waypoint deletion (`expire=1`) from its channel |
| `GET /api/channel-share` | Meshtastic channel-share URL, channel names, and QR PNG (`qr_png_base64`); optional `?index=0..7` for one channel |
| `POST /api/maintenance` | `{"action":"clear_history|clear_thread|forget_node|restart_bluetooth|factory_reset|reboot","thread":"ch:0|dm:…"}` |
| `GET/POST /api/remote-node-settings` | Read/write one remote node config section over PKI-encrypted mesh admin (`node_num`, `section`, `values`); `?force=1` bypasses the short cache |
| `POST /api/remote-node/action` | `{"node_num":…,"action":"reboot|shutdown|reset_config|reset_nodedb|factory_reset"}` — remote admin action over LoRa |
| `GET /api/admin-setup/info` | Current radio address/name/public key for the setup-admin wizard |
| `POST /api/admin-setup/scan` | Temporarily disconnect the current radio, scan BLE Meshtastic nodes, then restore the original radio |
| `POST /api/admin-setup/run` | `{"target_addr":…,"target_pin":…}` — add the current radio's public key to another node's admin keys and reconnect |
| `GET /api/node-backups` | List local node config backup files under `<state-dir>/node-backups/` |
| `POST /api/node-backups` | Save a backup of the connected node's owner, editable settings and channels |
| `POST /api/node-backups/apply` | `{"id":…}` — restore one backup using a single admin edit transaction |
| `POST /api/node-backups/delete` | `{"id":…}` — delete one local backup file |

It listens on `127.0.0.1` by default; do not expose it to untrusted networks
(it has no authentication, by design for a device-local kiosk).

---

## Prebuilt custom image (Thing Labs 8.9.2 base)

A ready-to-flash image is attached to the
[v1.10.1 release](https://github.com/JackT2K/MeshThing/releases/tag/v1.10.1):

- [MeshThing-CarThing-ThingLabs-8.9.2.zip](https://github.com/JackT2K/MeshThing/releases/download/v1.10.1/MeshThing-CarThing-ThingLabs-8.9.2.zip)
- [SHA-256 checksum](https://github.com/JackT2K/MeshThing/releases/download/v1.10.1/MeshThing-CarThing-ThingLabs-8.9.2.zip.sha256)

**v1.10.1 brings major waypoint improvements:** fixed tapping the map to drop
a waypoint at the correct longitude, added waypoint expiry choices, local
Hide/Hidden restore, confirmed Delete broadcast, map Waypoints visibility
toggle, a scrollable **WP List** with tap-to-center map navigation, and
distance/heading details from the connected node. README, Wiki, screenshots
and GIFs were refreshed for the new waypoint UI. The previous
[v1.10.0 release](https://github.com/JackT2K/MeshThing/releases/tag/v1.10.0),
[v1.9.2 release](https://github.com/JackT2K/MeshThing/releases/tag/v1.9.2)
and [v1.9.1 release](https://github.com/JackT2K/MeshThing/releases/tag/v1.9.1)
remain available for rollback.

For easy setup, `scripts/build-custom-image.sh` builds a ready-to-flash restore
zip from the Thing Labs 8.9.2 firmware image, with MeshThing baked in and a
custom boot splash:

![MeshThing boot logo](branding/bootlogo-preview.png)

```bash
# once: extract the Thing Labs 8.9.2 restore zip (8.9.2-thinglabs.zip) to /tmp/thinglabs892
# build (host needs root for loop mount, plus unzip/zip/python3/e2fsprogs):
sudo ./scripts/build-custom-image.sh /tmp/8.9.2-thinglabs.zip \
     dist/meshthing-arm64 MeshThing-CarThing-ThingLabs-8.9.2.zip
```

What the image changes vs. the stock Thing Labs 8.9.2 restore folder:

- adds `/usr/share/meshthing/` to `system_a.ext2` and `system_b.ext2` (the
  arm64 daemon, the Car Thing launcher `meshthing-start.sh`, the kiosk wrapper
  `chrome-start.sh`, and copies of the original config files in `orig/`);
- patches `/etc/supervisord.conf` to run `meshthing` at priority 80 (before
  Chromium), starts Chromium through the waiting wrapper, and starts
  `bluetoothd` at priority 70;
- rewrites `/etc/start_bluetoothd.sh` to `exec bluetoothd` directly;
- replaces the `bootup_spotify` BMP in both copies of the `AML_RES!` boot-logo
  partition with the MeshThing splash (`branding/bootlogo.bmp`, 480×800 RGB565
  portrait stored rotated for the panel; CRC updated in the resource table);
- disables the stock `sp-als-backlight` supervisord program (MeshThing's
  Settings page now owns brightness + auto brightness) and passes
  `--settings-file /var/lib/meshthing/settings.json` and
  `--prefs-file /var/lib/meshthing/prefs.json`;
- fixes filesystem bookkeeping offline with `e2fsck -fy` (the factory image is
  dumped "not clean") and keeps every other partition (`boot_*`, `dtbo_*`,
  `fip_*`, `vbmeta_*`, `env`, `misc`, `bootloader`, `env.txt`) unchanged.

Persistent state lives on the device's settings/data partitions:
`/var/lib/meshthing/state.json` (saved node address/PIN),
`/var/lib/meshthing/messages.json` (rolling message log),
`/var/lib/meshthing/settings.json` (brightness / auto brightness) and
`/var/lib/meshthing/prefs.json` (UI preferences) and
`/var/lib/meshthing/storage-history.json` (30 days of used-storage samples,
sampled every 30 minutes). On the Car Thing
`/var/lib/meshthing` is on the 240 MB `/dev/settings` partition while
`/dev/data` (2 GB, mounted at `/var` and `/home`) holds logs/cache and has
about 1.8 GB free; the Settings page reports live used/free space for both
(plus the system rootfs) and for the history file. The image
ships with no saved node, so on first boot the UI opens the **Radio** tab and
starts scanning automatically; pick your node, enter the PIN shown on it, and
connect. Warm reboots are recovered automatically by the launcher (GPIO493
Bluetooth power-cycle + `btattach` restart when `hci0` init fails).

To change the boot logo, edit `scripts/make_bootlogo.py`, run it with Pillow
installed to regenerate `branding/bootlogo.bmp`, and rebuild the image.

### Flashing with Terbium (browser)

The image uses the same Thing Labs restore-folder layout that Terbium expects,
so it works with Terbium's **Restore Local Folder** flow.

Requirements:

- Desktop Chrome, Chromium, or Edge (Terbium needs WebUSB + File System
  Access API).
- A data-capable USB-C cable connected to the Car Thing's USB-C power port.
- **Windows:** install the Terbium USB driver from PowerShell:
  ```powershell
  irm https://driver.terbium.app/get | iex
  ```
- **Linux:** if Terbium cannot see the device, install the udev rules and
  retry:
  ```bash
  curl -fsSL https://terbium.app/install-rules | bash
  ```

Steps:

1. Download the image zip and **extract it to a folder** you can easily find.
   Keep all extracted files together (do not point Terbium at the zip).
2. Open [terbium.app](https://terbium.app/) in Chrome/Chromium/Edge and follow
   the intro prompts.
3. Put the Car Thing into USB burn mode: unplug USB-C, hold the top preset
   buttons **1 and 4** (first and last of the four top buttons), plug USB-C
   into the computer while holding, and keep holding for about 2 seconds. The
   screen stays dark in burn mode.
4. In Terbium, select the device listed as **GX-CHIP**, then click **Connect**.
5. The device briefly reconnects into burn mode. Select the device now shown as
   **unknown device from Amlogic, Inc** (or similar), then click **Connect**
   again.
6. Click **Restore Local Folder**, select the extracted image folder, and allow
   file access when the browser asks (**View files**).
7. Click **Select** to start flashing. Wait about 5–10 minutes and keep
   USB/power connected until it completes.
8. When finished, unplug the Car Thing and plug it back in normally to boot
   MeshThing.

If Terbium cannot connect, confirm the extracted folder has the restore files
at its top level (such as `boot_a.dump`, `env.txt`, `system_a.ext2`), retry
entering burn mode, or check the Windows driver / Linux udev rules above. If
Terbium gets stuck while extracting, extract the zip yourself and use **Restore
Local Folder** instead of passing the zip directly.

### Flashing with superbird_tool (CLI alternative)

1. Extract the image zip into a folder.
2. Put the Car Thing into USB mask-ROM mode: unplug USB-C power, then hold
   preset buttons **1 + 4** while plugging USB-C back in to the computer.
3. Install the dependencies and restore the extracted folder:

```bash
python3 -m pip install git+https://github.com/superna9999/pyamlboot
git clone https://github.com/ThingLabsOSS/superbird-tool
sudo python3 superbird-tool/superbird_tool.py --restore_device ./MeshThing-CarThing folder
```

If the restore times out at `env import` / `bulkcmd` (known quirk), power-cycle
back into mask-ROM mode and retry. `--restore_device` enters burn mode, writes
the partitions, and resets user data (it does a factory reset unless
`--dont_reset` is passed). On the first cold boot after flashing the custom
logo is displayed until Chromium loads the MeshThing UI.

Note the Thing Labs base image contains proprietary components, so check
redistribution terms before sharing the full repacked zip; the builder script
and overlay files are the clean way to reproduce it.

---

## Repository layout

```
cmd/meshthing/         daemon entrypoint, flags, signal handling
internal/app/          connection supervisor, link state, state-file persistence
internal/mesh/         Meshtastic phone API client: handshake, nodes, channels, messaging, ACKs
internal/transport/    Transport interface; BlueZ BLE implementation (Linux); mock node
internal/input/        evdev knob/button bridge + --input-probe (Linux)
internal/server/       HTTP handlers, SSE hub, embedded static files
internal/bus/          tiny in-process pub/sub used by SSE
internal/pb/           generated Go protobufs (Meshtastic protobufs, GPL-3.0)
proto/meshtastic/      vendored .proto definitions for regeneration
web/                   kiosk UI (vanilla HTML/CSS/JS, on-screen keyboard)
packaging/             systemd units, kiosk launcher, install-carthing.sh
scripts/gen-proto.sh   regenerate internal/pb with protoc
docs/screenshots/      UI screenshots
```

The generated protobuf package is committed; `make proto` (needs `protoc` +
`protoc-gen-go`) regenerates it only when updating proto definitions. Refresh
protos by copying the needed files from
[meshtastic/protobufs](https://github.com/meshtastic/protobufs) into
`proto/meshtastic/`.

---

## Testing

```bash
make test    # go test ./...
make race    # go test -race ./...
```

Covered:

- `internal/mesh` — handshake/config retry (stale config-complete rejected),
  broadcast and direct sends, packet fields and hop limit, ACK → `delivered`,
  NAK with routing reason, ACK timeout → `no_ack` (injected clock), validation
  (empty / exactly 233 bytes / multi-byte over limit / unknown channel / DM to
  self), incoming text/hops/SNR, duplicate suppression, own-echo suppression,
  DM filtering, NODEINFO/POSITION/TELEMETRY updates, transport close, and an
  end-to-end run against the mock transport.
- `internal/app` — mock lifecycle, bus state events, Disconnect/Connect,
  validation errors, BLE idle state, persisted address/PIN restore and flags
  precedence.
- `internal/server` — all REST endpoints and errors, embedded static files
  with `no-store`, SSE initial state + forwarded state/input events.
- `internal/input` — default mapping, key/rotation handling, autorepeat rules,
  JSON override merge, invalid map handling.
- `internal/display` — manual brightness/clamping/persistence, manual
  brightness re-applied at startup, auto-brightness curve + smoothing
  convergence, idle dim/restore, reset defaults, unsupported-display behavior.
- `internal/sysinfo` — `/proc/stat` CPU delta calculation, memory and load
  parsing, thermal sensor reading and missing-proc tolerance.
- `internal/app` also covers live storage summary/partition reporting and
  persisted 30-day storage history sampling.
- Map detail assets (`web/map/`, `web/world.js`) are generated from Natural
  Earth data by `scripts/make_map_data.py`: 10m land simplified to ~0.01°,
  10m admin-1 borders and 10m main roads simplified to ~0.005°, with 4-decimal
  (~11 m) coordinates, split into six regional JSON files fetched on demand
  when the map is zoomed in (about 12 MB total; only visible regions load).
- `internal/mesh` also covers rolling history persistence across restarts,
  corrupt-file tolerance, `ClearHistory` wiping RAM + disk, node settings
  schema and admin passkey/set_config handshake + validation, node clock
  `rx_time` callbacks, position/telemetry/traceroute requests and replies,
  environment/air-quality telemetry updates, and channel add/save/delete
  admin (`set_channel`) validation.
- `internal/server` also covers `/api/settings` (GET/POST) and
  `/api/maintenance` (clear_history, clear_thread, forget_node, reboot,
  factory reset, restart Bluetooth) plus preferences/node-settings/node-tool/
  node-action/channel/resend/waypoint/channel-share endpoints.
- `internal/mesh` also covers incoming Neighbor Info and Waypoint packets,
  waypoint broadcast, clear-thread/clear-DM and resend, channel-share
  ChannelSet encoding, node reboot/shutdown/reset actions, and the Security
  and local ModuleConfig admin schema/update paths. `internal/app` covers
  favorites/ignored/muted preferences, wake modes, quiet hours, quick replies,
  and legacy `wake_on_message` migration. Headless-Chromium checks cover
  favorites/ignore/mute, unread filter, message search and jump, thread menu,
  per-thread drafts, resend, quick replies, telemetry sparklines, neighbor
  info/topology, waypoints (view/drop/send/distance), channel share QR, wake
  modes/quiet hours/lock-preview, and node action confirmation.
- UI is also checked against headless Chromium for custom picker controls
  (clock/timezone/knob/text size), node roster sort/filter modes (heard window,
  direct-only, hide MQTT, persistence), offline node map (auto-fit, deep zoom
  to 120×, pan, knob/wheel zoom, regional land/state/road detail loading,
  coverage blob overlay toggle/legend, marker tap → node detail, filters, list
  toggle, deep 5000× zoom, reversed
  wheel/knob zoom direction), system stats, storage summary / history popup,
  unread badges + banners and history reload without false unread, node
  detail + tool buttons, channel editor and key generation, node settings
  forms, text/number on-screen keyboard editing, and maintenance buttons.
- UI — exercised in headless Chromium (Playwright) at 800×480 against the mock
  daemon: composer → on-screen keyboard → send → reply, threads, nodes → DM,
  Radio views, address/PIN on-screen editing, error toasts; no console errors.

Not covered by automated tests: real BlueZ D‑Bus calls and real evdev devices
(no hardware in the build environment).

---

## Status & known limitations

- **Hardware status.** BLE scanning, pairing, encryption, GATT sync, the
  kiosk UI, rolling history, Settings (brightness, auto brightness, UI
  preferences, maintenance), live channel/DM messaging and node admin
  reads/writes are verified on a physical Car Thing with **Thing Labs 8.9.2
  firmware / the prebuilt custom image** and a stock Meshtastic node. Other
  Car Thing images (thing-revived, bridgething, NixOS-superbird, …) use
  different Bluetooth/Bluetoothd setups and are untested; the image-independent
  parts are the daemon, client and UI.
  Warm reboots are auto-recovered on the custom image via GPIO493; a dead
  Bluetooth controller after a warm reboot without the launcher still needs a
  power cycle.
- **Display controls** are implemented for the Car Thing's `aml-bl` backlight
  and TMD2772 ambient light sensor; on other hardware the Settings page shows
  "Display controls are not available".
- **Single BLE client.** Only one central can be connected to a Meshtastic
  node over BLE at a time; the phone app and the Car Thing cannot both be
  attached. (A node can simultaneously run Wi‑Fi/MQTT when BLE isn't in use,
  but this client uses BLE.)
- **Chats, roster, tools and core node admin.** This client handles text
  chats, node roster/config, delivery status and admin editing of the
  identity, LoRa, Device, Position, Power, node Display, Bluetooth and
  Channels sections. Node detail can request position, device/environment/air
  telemetry and traceroute, and displays the results (including environment
  and air-quality metrics and the latest route/SNR hops); telemetry is not
  plotted on graphs or a map. Waypoints and firmware OTA are not implemented;
  node Security and local module settings are editable, while Network/MQTT
  settings and MQTT proxy are intentionally omitted. Incoming encrypted
  packets the node does not decrypt for us are ignored; PKI DMs addressed to
  us arrive decrypted via the phone API and work.
- **Node config changes restart the node.** Applying admin settings over BLE
  can make the node restart to persist them; MeshThing warns in the UI, shows
  the link dropping and re-syncs the config after reconnecting. Changes like
  region/preset/hop limit affect the mesh and Bluetooth pairing-mode/PIN
  changes can require re-pairing.
- **Message history** is a rolling log (default 1000 messages, configurable
  with `--history-file` / `--history-limit`): saved to
  `/home/meshthing/messages.json` on Thing Labs, `/var/lib/meshthing/messages.json`
  in the custom image (or `/var/lib/meshthing/` in the generic unit) and loaded
  at startup, so chats survive reboots and daemon restarts. Nodes, channels and
  config are still re-downloaded from the node on every connect. Pending ACK
  state is not persisted; the Settings page can clear the log.
- **Message payload limit** is 233 UTF‑8 bytes (Meshtastic `DATA_PAYLOAD_LEN`).
- **No Wi‑Fi or LoRa on the Car Thing itself** — it is a BLE companion/display
  for a real Meshtastic node.
- **Car Thing stock OS is not supported**; a rooted/community Linux image is
  required, and modifying the device is at your own risk.
- Kiosk flags may need adapting per image (Chromium build/display stack).
- The `--input-grab` unit may need adjusting if your image exposes the knob via
  different devices; use `--input-probe` and `--input-map`.

### Troubleshooting

| Symptom | Things to check |
| --- | --- |
| `bluetooth adapter hci0 not available` | `bluetoothd` running? adapter id (`hciconfig -a` / `bluetoothctl list`)? `--adapter` flag? |
| Scan returns nothing | node powered and advertising; adapter powered (`bluetoothctl power on`); try `--verbose`; deselect phone app on the node |
| Pairing fails / auth error | PIN shown on the node: enter it in Radio → PIN; remove stale bond (`bluetoothctl remove AA:…`) and retry; defaults `123456` |
| `device … not found` on Connect | power/range; run Scan first so BlueZ caches the device |
| UI shows LINKING forever | check daemon/device log (`/var/log/meshthing.log` on Thing Labs); large node DBs legitimately take 20–45 s over BLE; another BLE client or a missing config-complete can stall it. Idle retry resends want_config after 6 s without packets |
| Bluetooth dead after a warm reboot (`hci0` address 00:00.., `btattach` tx timeouts) | unplug/replug USB-C power for a cold boot (Thing Labs image quirk) |
| Pairing fails immediately on a fresh Thing Labs boot | check `btmgmt --index 0 info`: need `le` on and `secure-conn` off; `meshthing-start.sh` enforces this, or run `power off; le on; sc off; power on` manually |
| Wrong clock after cold boot (2015) or a few minutes behind | MeshThing coarsely syncs from the node DB, then requests a node metadata response and refines from live packet `rx_time` samples; check the log for "system clock synced" |
| Knob does nothing | run `meshthing --input-probe`; add `--input-map` overrides; or use touch |
| Knob moves selection twice | run with `--input-grab` (default in the systemd unit) |
| `sending…` sticks / `no ack` | DM ACKs need the destination node to be reachable; the radio might still deliver the message — check `no ack` vs `failed` |

---

## Credits & attribution

MeshThing is an independent community project. The prebuilt image is built
from the Thing Labs 8.9.2 community firmware base and relies on community
tooling and open-source projects. Full attribution — including Thing Labs,
Bishop Dynamics / `superbird-tool`, `pyamlboot`, Terbium, the Meshtastic
project and protobufs, Spotify Car Thing, Buildroot and the stock image's
bundled open-source components, plus the Natural Earth public-domain map data
(1:110m/1:10m land, 1:10m admin-1 borders and 1:10m roads) used by the offline
node map — is in [CREDITS.md](CREDITS.md), which is also
included inside the custom image at `/usr/share/meshthing/CREDITS.md`.

---

## License

GPL-3.0. The generated protobuf code in `internal/pb` is derived from
[meshtastic/protobufs](https://github.com/meshtastic/protobufs) (GPL-3.0), and
this project interoperates with Meshtastic® firmware. Meshtastic is a
registered trademark of Meshtastic LLC. Not affiliated with Spotify; “Car
Thing” refers to the discontinued hardware.

---

## AI disclosure

AI tools and coding agents were used during the process of making this project, including code, documentation, UI assets, tests, and release preparation.
