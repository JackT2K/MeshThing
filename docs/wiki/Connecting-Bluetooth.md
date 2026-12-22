# Connect the Car Thing to your Meshtastic radio

MeshThing talks directly to a stock Meshtastic node over Bluetooth LE. Your phone is not needed once the Car Thing is paired.

## Table of contents

- [Before you connect](#before-you-connect)
- [Pair from the Radio tab](#pair-from-the-radio-tab)
- [Radio tab overview](#radio-tab-overview)
- [Reconnecting later](#reconnecting-later)
- [Setup admin on another node](#setup-admin-on-another-node)
- [Bluetooth tips](#bluetooth-tips)

## Before you connect

- Power on your Meshtastic radio and keep it near the Car Thing.
- **Close the Meshtastic phone app** (or disconnect it from the radio). A Meshtastic radio accepts one Bluetooth connection at a time.
- Make sure the radio is advertising over Bluetooth.

## Pair from the Radio tab

1. On the Car Thing, tap the **Radio** tab at the bottom.
2. Tap **Scan**. Wait for nearby Meshtastic radios to appear.
3. Tap your radio in the list.
4. Enter the **PIN** if needed. Many nodes use `123456`; if your node shows a different PIN on its screen, use that.
5. Tap **Connect**.
6. The status at the top changes to **ONLINE** once the radio finishes syncing.

![Radio pairing screen](../screenshots/radio-pairing.png)

![Connected Radio tab](../screenshots/radio.png)

The first connection can take 20–60 seconds for a large mesh because the Car Thing downloads the node list and channel setup. The Radio tab shows connection progress and the node's name, firmware, region, modem preset, hop limit, role, and channels.

## Radio tab overview

![Connected Radio tab](../screenshots/radio.png)

- Shows connection state, the **Scan** list, **Node address**, **PIN**, and **Connect / Disconnect** buttons.
- The **Node** card shows the connected radio's name, firmware, role, region, modem preset, hop limit, channels, and node count.
- Disconnecting frees the radio for the Meshtastic phone app; connecting again resumes MeshThing.

## Reconnecting later

- With **Auto-connect on boot** enabled in Settings, the Car Thing reconnects to the saved radio automatically whenever both are powered on.
- If you tap **Disconnect**, the link closes and auto-reconnect pauses until you connect again. This is useful when you want to use the phone app instead.
- To pair a different radio, go to **Radio → Scan** and select the new node.

## Setup admin on another node

**Radio → Setup admin on another node…** reads the current radio's public key, can temporarily disconnect to scan nearby BLE nodes, connects to a target with its PIN, adds the current radio's public key to that target's admin keys, and reconnects the original radio. See [Remote admin and backups](Remote-Admin-and-Backups) for the full walkthrough.

## Bluetooth tips

- If the radio does not appear, make sure no phone is connected to it, move the Car Thing closer, then scan again.
- Bluetooth pairing is remembered after reboots. Flashing a new image erases the saved pairing, so you will connect again after a flash.
- The Car Thing's Bluetooth link stays active while the screen is off/asleep; incoming messages can wake it according to **Settings → Screen & Wake → Wake for messages**. Ignored nodes, muted channels, and quiet hours suppress alerts without disconnecting the radio.
