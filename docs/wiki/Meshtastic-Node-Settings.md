# Meshtastic node settings

The **Meshtastic node** group on the Settings category menu edits the connected radio over Bluetooth admin messages. Node actions, node configuration sections, channels, and local modules each open on their own sub-page.

## Table of contents

- [Opening node settings](#opening-node-settings)
- [Node actions](#node-actions)
- [Node configuration sections](#node-configuration-sections)
- [Security and admin keys](#security-and-admin-keys)
- [Local modules](#local-modules)
- [Saving changes and dependent options](#saving-changes-and-dependent-options)
- [Channels and channel sharing](#channels-and-channel-sharing)

## Opening node settings

- Open **Settings → Meshtastic node** on the category menu.
- Available node sections are listed dynamically from what the connected radio reports. Optional sections omitted by firmware are simply not shown.
- Changes are sent to the node over Bluetooth admin messages. The node usually restarts to apply them, so the link may drop briefly and MeshThing reconnects automatically.
- The top search field filters across every node page, and each section has a small **i** explanation button.

## Node actions

Two-tap-confirmed admin commands for the connected radio:

- **Reboot node**
- **Shutdown node**
- **Reset config**
- **Reset node DB**
- **Factory reset node** — clears the node's configuration and BLE pairing; use with care.

Tap once to arm the action, then tap the confirmation button to send it.

| Node actions | Module settings |
| --- | --- |
| ![Node actions](../screenshots/node-admin.png) | ![Module settings](../screenshots/node-modules.png) |

## Node configuration sections

Each reported section opens as its own page with fields, an explanation button, and a Save button:

- **Node identity:** long and short names, licensed operator flag.
- **LoRa radio:** region, modem preset, hop limit, transmit enable and power.
- **Device:** role, rebroadcast mode, node-info interval, and button/LED options.
- **Position:** broadcast interval, smart broadcast, fixed position, GPS update interval.
- **Power:** power saving, battery shutdown delay, Bluetooth wait.
- **Node display:** screen time, OLED type, flip screen.
- **Node Bluetooth:** Bluetooth enabled, pairing mode, fixed PIN.
- **Security:** this node's public key, admin keys, managed mode, packet signature policy, serial console, debug log API, and admin channel.

Settings that need Wi-Fi or internet service — node Network, the MQTT module, MQTT ignore, and channel MQTT uplink/downlink — are omitted so every control works locally. Depending on the firmware, some optional sections may not be reported.

## Security and admin keys

**Settings → Meshtastic node → Security** shows:

- **This node's public key** (read-only base64) — add it to another node's admin keys so this radio can administer that node remotely.
- **Admin key 1–3** — editable base64 slots (32 bytes). Leave blank for none. Existing keys are preserved when editing other fields.
- **Managed device**, **Packet signature policy**, **Serial console**, **Debug log API**, and **Admin channel**.

![Security and admin keys settings](../screenshots/node-security.png)

For managing another node over the mesh, authorizing this radio with the setup wizard, or saving/restoring node configs, see [Remote admin and backups](Remote-Admin-and-Backups).

## Local modules

Local **Modules** sections stay on-device and include:

- **Telemetry module:** device, environment, air-quality, and power telemetry intervals.
- **Store & Forward:** enabled/server mode, heartbeat, record counts, and return window.
- **Range Test:** enabled, save results, clear on reboot.
- **Canned Messages:** node-side canned-message module and input broker settings.
- **Neighbor Info:** broadcasts used by the mesh links topology and neighbors list.
- **Detection Sensor:** GPIO sensor name, pin, trigger type, broadcast intervals.
- **Pax Counter:** update interval and WiFi/Bluetooth RSSI thresholds.

## Saving changes and dependent options

- Forms use touch/number steppers plus the on-screen keyboard.
- Every save sends the matching admin configuration write; the node usually restarts, MeshThing shows a notice, drops and reconnects, then re-syncs the config.
- Dependent options stay compact until their parent is enabled — for example module fields under a module's Enabled toggle, server-only Store & Forward options, fixed PIN under Fixed PIN pairing, GPS fields under a fixed position, and dependent telemetry options. Hidden values are preserved when saving.

## Channels and channel sharing

The **Channels** page manages the node's channel table over admin messages:

- Edit channel name, choose a key (keep current, generate a new random 256-bit key, default public key, no encryption, or enter custom base64).
- Add secondary channels up to 8 slots and delete secondary channels (primary cannot be deleted).
- Custom keys are shown so they can be shared with other nodes on that channel.
- **Share QR** builds a Meshtastic-standard `meshtastic.org/e/#…` share URL/ChannelSet (enabled channels plus current LoRa config) and renders a QR PNG on-device for scanning with the Meshtastic app.
- **Channel details → Share channel** creates the same share code for only one channel; see [Chats and channels](Chats-and-Channels).
