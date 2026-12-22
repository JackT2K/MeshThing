# Using MeshThing

MeshThing is designed for the Car Thing's touchscreen, rotary knob, and physical buttons. Everything works locally on the device—no internet is needed.

## Controls at a glance

| Control | What it does |
| --- | --- |
| Touchscreen | Tap buttons, threads, messages, map markers, keyboard keys, and pickers. Press and hold a message for reactions/replies. |
| Rotary knob | Turn to move through lists, scroll, walk keyboard keys, and zoom the map. Press to select, type, or open. |
| Back button (below the knob) | Go back one step, close menus/keyboard, or leave node detail/map. |
| Top preset buttons 1–4 | Jump directly to **Chats**, **Nodes**, **Radio**, and **Settings**. |
| Fifth top button (far right) | Turn the screen off; when asleep this way, press it again to wake. Touch, knob, and preset buttons are ignored so pocket bumps keep it dark. |
| Touch or knob input | Wakes a dimmed screen or a timeout-sleeping screen and restarts the inactivity timers. Does not wake sleep started with the fifth button. |

## Screen sleep and wake

- **Screen timeout** dims the screen after inactivity; touching or turning the knob wakes it fully.
- **Sleep** turns the display completely off after the chosen time (Off, 30 seconds–1 hour). Timeout sleep wakes on touch, knob, preset buttons, or the fifth button.
- Pressing the **fifth top button** while awake turns the screen off in a pocket-safe locked sleep: touch, knob, and preset buttons are ignored so accidental bumps keep it dark. Press the **fifth top button** again to wake it.
- **Wake for messages** chooses what can wake the screen: **All messages**, **DMs & favorites only**, or **Never**. With a wake option enabled, a new incoming message also wakes a locked screen, and normal touch control resumes; set it to **Never** to stay dark until the fifth button is pressed.
- **Keep locked on message wake** lights the screen and shows a lock banner with the waiting-message count while keeping touch, knob, and presets locked. Press the fifth button to unlock. The preview turns itself off after 15 seconds.
- **Quiet hours** suppresses wake and toast popups during a daily start/end window (local time per your UTC offset setting). Messages are still stored and unread badges still update.
- Favorite nodes and DMs can be allowed to wake the screen with **Wake for messages → DMs & favorites only**. Ignored nodes and muted channels never wake, toast, or add unread badges.
- While the screen is off, Bluetooth and message reception stay active.

## Chats

![Chats](../screenshots/chats.png)

- The left column lists channels and direct conversations; unread conversations show a badge. Ignored DMs and muted channels are dimmed and marked **ignored** / **muted**.
- The Chats header has **Unread** (show only unread conversations) and **Search**. Search filters messages by sender, channel, or text; tap a result to jump to that message in its thread.
- Each conversation's **⋯** menu can mark the thread read/unread, mute a channel, ignore a DM node, send a quick reply, or clear the conversation (with confirmation). Clearing removes that conversation's messages on this device; other threads stay.
- Use **Search** in the Chats header to find messages by sender, channel, or text; tap a result to jump to it. Use **Quick** next to the composer to send a saved quick reply.

  | Message search | Quick replies |
  | --- | --- |
  | ![Message search](../screenshots/search.png) | ![Quick replies](../screenshots/quick-replies.png) |
- **Press and hold a channel name** in the thread list or in the thread header to open **Channel details**. This page shows channel settings (index/role, key summary, alert state) and local analytics: message and 24-hour counts, participants, unread, reactions, replies, average/best SNR, average hops, last message, top senders, and a 7-day activity chart. From here you can **Edit channel**, **Share channel** (single-channel QR/link), toggle mute, mark read/unread, or clear that channel's messages after a second confirmation. Tap a sender to open that node's details; Back returns to Chats.

  | Channel details | Channel analytics |
  | --- | --- |
  | ![Channel details](../screenshots/channel-detail.png) | ![Channel analytics](../screenshots/channel-analytics.png) |

  ![Single-channel share QR](../screenshots/channel-share.png)
- Tap a thread to read it. Messages show sender, time, signal/hop info, and delivery status for your own messages.
- **Tap a sender's name** in a message (or in a quoted reply) to open that node's details. Press **Back** to return to the chat.
- Tap **Message…** to open the on-screen keyboard and type. Tap **SEND** to send. Each thread keeps its own draft, restored when you switch threads or reload the UI.
- Tap **Quick** next to the composer to send a saved quick reply immediately. Edit the list in **Settings → Chat & Replies → Quick replies** (up to 12, 120 characters each).
- **Press and hold a message** to react with an emoji or reply to it. A failed or no-ack message also offers **Resend**. See [Keyboard, emoji, reactions, and replies](Keyboard-and-Messages).
- Your rolling message history stays on the device and can be limited in Settings.

## Keyboard

![On-screen keyboard](../screenshots/keyboard.png)

- Tap letters to type; the suggestion bar above the keys offers word completions and next-word suggestions. Tap a suggestion to insert it.
- **Shift** once uppercases one letter. Press it **twice** for **CAPS** lock; press again to turn it off.
- **123** switches to numbers and symbols, **ABC** switches back.
- The **😀** key opens an emoji grid; **ABC** returns to letters and **⌫** deletes.
- **Send** sends from the keyboard; **Close** returns to the message without sending.
- The rotary knob can also walk through the keys: turn to move the highlight, press to type.

| Touch typing | Dial typing | Predictive typing |
| --- | --- | --- |
| ![Touch typing](../screenshots/keyboard-touch.gif) | ![Dial typing](../screenshots/keyboard-dial.gif) | ![Predictive typing](../screenshots/keyboard-predictive.gif) |

## Reactions and replies

- **Press and hold** a message to open the message menu.
- Tap a reaction (👍 ❤️ 😂 😮 😢 🙏 🎉 🔥) to attach it to that message. Incoming reactions appear as chips on the original message, not as new chat bubbles.
- Tap **Reply** to quote the message. A preview appears above the composer and in the keyboard; type your reply and send. Tap the **✕** in the preview to cancel the reply.
- With the rotary knob, turn to highlight a reaction or **Reply**, then press the knob to choose.

## Nodes

![Nodes](../screenshots/nodes.png)

- The Nodes tab lists the mesh roster: local node first, then other nodes.
- Use **Filter** to choose how recently heard a node must be, or to show only direct nodes / hide MQTT nodes.

  ![Nodes filter menu](../screenshots/nodes-filter.png)

- Use **Sort** to order by Recent, Name A–Z, Nearest hops, or Battery. Favorite nodes are pinned after the local node with a ★.
- Tap a node to open details. If the node reports a position, tap **View on map** to jump to the offline map centered on it at state zoom with a highlight ring (also works from a sender's node details opened in Chats). From details you can **Favorite** or **Ignore** the node, message it, or request:
  - **Position**
  - **Device telemetry**
  - **Environment**
  - **Air quality**
  - **Traceroute**

  ![Node details with telemetry trends and neighbor links](../screenshots/node-detail.png)

- **Telemetry trends** shows small sparklines and min/max ranges built from a rolling local history of battery, voltage, SNR, temperature, humidity, pressure, air quality, and IAQ on that node.
- **Neighbors** lists nodes reported by the Neighbor Info module with their SNR; tap a neighbor to open its details. Distance and bearing from the Car Thing's local node position are shown when both positions are known.
- Request **Traceroute** to see the latest route and per-hop SNR both ways; replies update the panel live.

  ![Traceroute response](../screenshots/traceroute.png)

- **Remote admin:** tap **Remote admin** in Node Details to manage another mesh node over LoRa. You can send two-tap-confirmed remote node actions (reboot, shutdown, reset config, reset node DB, factory reset) or pick a configuration section to read and edit one at a time (identity, LoRa, device, position, power, display, Bluetooth, security, and local modules). Each section is fetched on demand because admin round-trips over LoRa take several seconds. The remote node must have the connected radio's public key added under **Security → Admin keys**; remote saves and resets may restart that node and temporarily drop it from the mesh.

  | Remote admin over the mesh | Security and admin keys |
  | --- | --- |
  | ![Remote admin modal](../screenshots/remote-admin.png) | ![Security and admin keys settings](../screenshots/node-security.png) |

- **Admin keys and setup wizard:** **Settings → Meshtastic node → Security** shows the node's **public key** and three editable **Admin key** slots. To authorize the current radio on another BLE node, open **Radio → Setup admin on another node…**: the wizard reads the current radio's public key, can disconnect briefly to scan nearby BLE nodes, connects to the chosen target with its PIN, adds the public key to the target's admin keys (or notices it is already present), then reconnects the original radio automatically. If the target cannot be reached, the original radio is restored.

  ![Setup admin wizard](../screenshots/admin-setup.png)

- **Node config backup:** **Settings → Backup & Restore** saves the connected radio's owner, editable settings and enabled channels to local storage on the Car Thing. **Restore backup…** lists backups with date, node, section/channel counts and size, and can restore or delete one with two-tap confirmation. Restoring overwrites the connected node's settings and channels, then restarts it. Backups contain channel encryption keys and admin public keys (but not the radio's private key), so keep them private.

  | Backup & Restore page | Saved backups list |
  | --- | --- |
  | ![Backup and Restore page](../screenshots/node-backup.png) | ![Saved node config backups](../screenshots/node-backup-list.png) |

- **Back** returns to the node list.
- **Links** in the Nodes toolbar opens a **Mesh links** sheet with a topology diagram and a list of reporter → neighbor links sorted by SNR. If no reports have arrived, enable the Neighbor Info module on a node in **Settings → Meshtastic node → Neighbor Info**.

  ![Mesh links topology](../screenshots/topology.png)
- Ignoring a node suppresses its unread counts, toast popups, and wake alerts; its messages still remain in history and the node stays visible with an **IGNORED** marker so you can unignore it later.

## Node map

![Node map](../screenshots/map.png)

Tap **Map** in the Nodes toolbar to open the offline map.

- Colored markers show nodes that have reported a position; labels identify them.
- **Coverage** (off by default) overlays soft, merged estimated direct-coverage blobs around located nodes. Blob size comes from the current modem preset's typical Meshtastic range (Long Fast ~10 km, Short Fast ~3 km, Long Moderate ~20 km, and so on), staying readable around markers when zoomed out and expanding to mapped scale as you zoom in. A small legend in the map corner shows the active estimate while it is on. Tap **Coverage** in the map toolbar to show or hide the overlay; off keeps the map clean. These are rough planning estimates; terrain, antennas, height and foliage change real coverage.

  ![Estimated coverage blobs](../screenshots/map-coverage.png)
- Progressive labels adapt to the visible area with overlap avoidance: whole-country/continent views show country and state names only; multi-state views add main cities; state/local views show all named populated places (Natural Earth worldwide plus US/Canadian towns/municipalities from GeoNames, ~31.7k total; deeper zoom separates and reveals smaller towns). Regional detail adds country borders, state/province borders, rivers, lakes, railways, urban areas, local roads, main roads and coastlines (10m Natural Earth data, ~0.005° simplification).
- Shared **waypoints** appear as diamond markers with their names. Tap a waypoint to see its name, description, coordinates, distance/bearing from the local node, and expiry.
- Tap **Drop**, then tap the map to place a new waypoint. Enter a name and optional description, choose the target **Channel** from the custom picker (defaults to the primary channel), then tap **Send waypoint** to broadcast it on that channel. The Drop button stays highlighted while placement mode is active; close the map or tap Drop again to cancel.

  ![Waypoint details over the map](../screenshots/waypoint.png)

  | Waypoint channel picker | Drop waypoint dialog |
  | --- | --- |
  | ![Waypoint channel picker](../screenshots/waypoint-channel.png) | ![Drop waypoint dialog](../screenshots/waypoint-drop.png) |
- **Drag** to pan. Turn the **rotary knob** or mouse wheel to zoom in/out. Use **−**, **+**, **Fit**, **Coverage**, **Drop**, and **List** buttons as needed.
- Tap a marker (or press the knob near one) to open that node's details.
- Heavy detail (coastlines, borders, rivers, lakes, roads and all text labels) hides while you drag or zoom so movement only draws the cached world texture, grid, and markers; it returns shortly after the map is still, keeping panning and knob/wheel zooming smooth even at deep zoom.
- The map uses built-in map data; it works without Wi-Fi or mobile data.

![Map pan and zoom](../screenshots/map-pan-zoom.gif)

**Coverage overlay:** toggle Coverage, zoom and pan with the estimated blobs, then toggle it off.

![Coverage overlay animation](../screenshots/map-coverage.gif)

## Radio

![Radio](../screenshots/radio.png)

![Pairing a radio](../screenshots/radio-pairing.png)

- Shows connection state, the **Scan** list, **Node address**, **PIN**, and **Connect / Disconnect** buttons.
- The **Node** card shows the connected radio's name, firmware, role, region, modem preset, hop limit, channels, and node count.
- Disconnecting frees the radio for the Meshtastic phone app; connecting again resumes MeshThing.

## Settings

![Settings](../screenshots/settings.png)

- **Category menu and sub-pages:** Settings opens on a category menu. **Car Thing** pages: Display, Chat & Replies, Screen & Wake, Appearance & Controls, Device & System, Maintenance, and Backup & Restore. **Meshtastic node** pages: Node actions, Channels, and each configurable node section reported by the radio. Tap a category to open its page; use **‹ Settings**, hardware **Back**, or tap the active Settings tab to return to the menu.
- **Search settings:** the field at the top of every Settings page opens the on-screen keyboard and filters live across all categories — local controls, backups, node actions, channels and Meshtastic node sections — by name, description or section heading. Tap **Clear** to restore the current page or menu.

  | Live settings search | Settings categories and sub-pages |
  | --- | --- |
  | ![Live settings search](../screenshots/settings-search.png) | ![Settings categories and sub-pages](../screenshots/settings-scroll.gif) |
- **Display:** Auto brightness from the ambient light sensor, or manual brightness with the slider and −/+ buttons.
- **Screen timeout:** dims the backlight after inactivity.
- **Sleep:** turns the screen off after inactivity.
- **Wake for messages:** choose **All messages**, **DMs & favorites only**, or **Never**.
- **Keep locked on message wake:** lights the screen with a lock banner but still requires the fifth button to unlock.
- **Quiet hours / Quiet start / Quiet end:** suppress wake and toast popups during a daily local-time window. Quiet hours are ignored when start and end are equal.
- **Quick replies:** edit up to 12 canned messages used by the Quick button and conversation menu.
- **Theme:** choose **Forest**, **Ocean**, **Ember**, **Violet**, or **Daylight**.
- **Clock format / UTC offset:** 12- or 24-hour clock and manual timezone.
- **Knob direction:** reverse the rotary knob and arrow direction if preferred.
- **Text size:** normal or large message/node text.
- **Message history limit:** how many messages are kept on the device (250–50,000).
- **Auto-connect on boot:** reconnect to the saved radio automatically.
- **Show message details / Compact chat:** toggle message metadata and tighter bubbles.
- **Device & System / Maintenance:** live CPU, memory, load, temperature, a compact overall **Storage** line (used / capacity), history size, and buttons for forgetting the node, clearing history, restarting Bluetooth, reloading the UI, rebooting, or factory reset. Tap **View** beside Storage to open a popup showing storage use over time (last 30 days, sampled every 30 minutes) along with current free space and a per-filesystem breakdown. Maintenance buttons ask for a second tap to confirm.
- **Node actions:** two-tap-confirmed admin commands for the connected radio: **Reboot node**, **Shutdown node**, **Reset config**, **Reset node DB**, and **Factory reset node**. Factory reset clears the node's configuration and BLE pairing; use with care.

  | Node actions | Module settings |
  | --- | --- |
  | ![Node actions](../screenshots/node-admin.png) | ![Module settings](../screenshots/node-modules.png) |
- **Meshtastic node settings:** beyond identity/LoRa/Device/Position/Power/Display/Bluetooth, the Settings page edits **Security** (managed mode, packet signature policy, console/API/admin channel; existing keys are preserved) and local **Modules** (Telemetry, Store & Forward, Range Test, Canned Messages, Neighbor Info, Detection Sensor, Pax Counter). Settings that need Wi-Fi or internet service — node Network, the MQTT module, MQTT ignore, and channel MQTT uplink/downlink — are hidden so everything in Settings works locally. Saving reboots the node and MeshThing reconnects automatically.
- **Setting explanations:** every Settings section has a small **i** button next to its heading. Tap it to open a guide describing what each setting in that section does; press **Back**, **Close**, or tap outside to dismiss it.
- **Storage history:** the compact overall Storage line opens a popup with a 30-day use-over-time graph and filesystem breakdown. Samples are stored locally every 30 minutes.

  | Setting explanation guide | Device & System status |
  | --- | --- |
  | ![Setting explanation guide](../screenshots/settings-guide.png) | ![System storage summary](../screenshots/storage-summary.png) |

  ![Storage use over time](../screenshots/storage-history.png)
- **Compact dependent settings:** options that only matter when another option is enabled stay hidden until their parent is turned on. Examples: manual brightness hides while auto brightness is enabled, quiet-hour start/end hide until Quiet hours is on, Keep locked hides when Wake for messages is Never, and node module fields, server-only Store & Forward options, fixed PIN, GPS fields, and dependent telemetry options appear only when their parent setting is enabled. Hidden values are preserved when saving.
- **Channel sharing:** in the Channels card, tap **Share QR** to generate a Meshtastic-standard share link and QR code containing the enabled channels and current LoRa config. To share just one channel, open **Channel details → Share channel** (or from any channel name in Chats). Scan it with the Meshtastic app or copy the URL as text; share it only with people you trust to join the mesh.

## Themes

Screenshots use the built-in themes:

- **Forest** — default green/dark
- **Ocean** — blue/dark
- **Ember** — warm amber/dark
- **Violet** — purple/dark
- **Daylight** — light theme

Themes recolor the interface and the offline map. Choose one in **Settings → Appearance & Controls → Theme**.
