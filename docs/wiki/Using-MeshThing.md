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
- With **Wake on new message** on, a new incoming message also wakes a locked screen, and normal touch control resumes. Turn it off to stay dark until the fifth button is pressed.
- While the screen is off, Bluetooth and message reception stay active.

## Chats

![Chats](../screenshots/chats.png)

- The left column lists channels and direct conversations; unread conversations show a badge.
- Tap a thread to read it. Messages show sender, time, signal/hop info, and delivery status for your own messages.
- **Tap a sender's name** in a message (or in a quoted reply) to open that node's details. Press **Back** to return to the chat.
- Tap **Message…** to open the on-screen keyboard and type. Tap **SEND** to send.
- **Press and hold a message** to react with an emoji or reply to it. See [Keyboard, emoji, reactions, and replies](Keyboard-and-Messages).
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

- Use **Sort** to order by Recent, Name A–Z, Nearest hops, or Battery.
- Tap a node to open details. From there you can message the node or request:
  - **Position**
  - **Device telemetry**
  - **Environment**
  - **Air quality**
  - **Traceroute**

  ![Node details](../screenshots/node-detail.png)

- Request **Traceroute** to see the latest route and per-hop SNR both ways; replies update the panel live.

  ![Traceroute response](../screenshots/traceroute.png)

- **Back** returns to the node list.

## Node map

![Node map](../screenshots/map.png)

Tap **Map** in the Nodes toolbar to open the offline map.

- Colored markers show nodes that have reported a position; labels identify them.
- **Drag** to pan. Turn the **rotary knob** or mouse wheel to zoom in/out. Use **−**, **+**, **Fit**, and **List** buttons as needed.
- Tap a marker (or press the knob near one) to open that node's details.
- Streets hide while you drag or zoom to keep movement fast, then return when the map is still.
- The map uses built-in map data; it works without Wi-Fi or mobile data.

![Map pan and zoom](../screenshots/map-pan-zoom.gif)

## Radio

![Radio](../screenshots/radio.png)

![Pairing a radio](../screenshots/radio-pairing.png)

- Shows connection state, the **Scan** list, **Node address**, **PIN**, and **Connect / Disconnect** buttons.
- The **Node** card shows the connected radio's name, firmware, role, region, modem preset, hop limit, channels, and node count.
- Disconnecting frees the radio for the Meshtastic phone app; connecting again resumes MeshThing.

## Settings

![Settings](../screenshots/settings.png)

- **Display:** Auto brightness from the ambient light sensor, or manual brightness with the slider and −/+ buttons.
- **Screen timeout:** dims the backlight after inactivity.
- **Sleep:** turns the screen off after inactivity.
- **Wake on new message:** wakes the screen for incoming messages when on.
- **Theme:** choose **Forest**, **Ocean**, **Ember**, **Violet**, or **Daylight**.
- **Clock format / UTC offset:** 12- or 24-hour clock and manual timezone.
- **Knob direction:** reverse the rotary knob and arrow direction if preferred.
- **Text size:** normal or large message/node text.
- **Message history limit:** how many messages are kept on the device (250–5000).
- **Auto-connect on boot:** reconnect to the saved radio automatically.
- **Show message details / Compact chat:** toggle message metadata and tighter bubbles.
- **System & Maintenance:** live CPU, memory, load, temperature, storage space, history size, and buttons for forgetting the node, clearing history, restarting Bluetooth, reloading the UI, rebooting, or factory reset. Maintenance buttons ask for a second tap to confirm.

## Themes

Screenshots use the built-in themes:

- **Forest** — default green/dark
- **Ocean** — blue/dark
- **Ember** — warm amber/dark
- **Violet** — purple/dark
- **Daylight** — light theme

Themes recolor the interface and the offline map. Choose one in **Settings → Theme**.
