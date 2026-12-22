# Tips and troubleshooting

## Table of contents

- [Flashing](#flashing)
- [Bluetooth](#bluetooth)
- [Screen and controls](#screen-and-controls)
- [Messages and map](#messages-and-map)
- [Offline and independence](#offline-and-independence)

## Flashing

- **Restore times out during `env import`:** unplug the USB-C cable, put the Car Thing back into burn mode by holding preset buttons **1 + 4** while plugging in, and retry the restore.
- **Terbium cannot see the device:** make sure the cable is data-capable, enter burn mode again, and try a different USB port. On Windows install the Terbium USB driver; on Linux install the Terbium udev rules.
- **Flashing erased my setup:** that is expected. A custom image flash wipes pairing, preferences, and history. Reconnect your radio from the Radio tab.

## Bluetooth

- **Radio does not show in Scan:** close the Meshtastic app on your phone, make sure the radio is powered and nearby, then scan again.
- **Pairing fails or asks for a PIN:** enter the PIN shown on the radio's screen; many nodes use `123456`.
- **First connection feels slow:** a large mesh can take 20–60 seconds to sync. Leave the Car Thing on the Radio tab until it shows **ONLINE**.
- **Phone app cannot connect:** disconnect MeshThing on the Radio tab. Only one Bluetooth client can be connected to a Meshtastic radio at a time.

## Screen and controls

- **Screen is dim:** tap the screen or turn the knob to wake it, or change **Screen timeout** in Settings.
- **Screen is off:** tap the screen, turn the knob, press a preset button, or press the **fifth top button**. If it was put to sleep with the fifth button, touch, knob, and preset buttons are ignored to prevent pocket bumps — press the **fifth button** again to wake it, or receive a message allowed by **Settings → Screen & Wake → Wake for messages** (All messages / DMs & favorites only / Never). Check **Quiet hours** and **Keep locked on message wake** if messages do not wake or unlock the screen as expected.
- **Mesh links is empty:** enable the Neighbor Info module on a node (**Settings → Meshtastic node → Neighbor Info**) and wait for its next broadcast.
- **No waypoint markers:** waypoints come from other nodes via the Waypoint app; use **Map → Drop** to send one from MeshThing.
- **Node settings missing sections:** some firmware builds omit optional config or module sections; only what the connected node reports is shown.
- **Fifth button does nothing:** make sure the device is running the current image; the fifth button is mapped to sleep/wake, while the first four preset buttons switch tabs.
- **Knob feels backwards:** turn on **Knob direction → Reversed** in Settings.
- **Small mystery:** five quick taps on the top-left **MESHTHING** wordmark might wake something up.

## Messages and map

- **No messages appear after reconnecting:** a Meshtastic radio does not replay messages that arrived while the Car Thing was disconnected. Keep the Car Thing powered/connected (screen sleep keeps Bluetooth active) if you want to catch messages continuously.
- **A message has `no ack`:** the receiving node did not confirm delivery. It may still have arrived; check with the other node.
- **Map markers have no names:** update to the latest build; marker labels are shown for all visible located nodes in the current version.
- **Map streets disappear while dragging:** this is intentional to keep dragging fast. They return shortly after the map stops moving.
- **Clock is wrong after power loss:** the Car Thing syncs its clock from the Meshtastic node; connect the radio and wait a few seconds.

## Offline and independence

MeshThing runs entirely on the Car Thing. It does not need a phone, Wi-Fi, internet, or any online account. Map data, predictive text dictionaries, themes, settings, and message history are built into or stored on the device.

## Where to go next

- [Controls and screen sleep](Controls-and-Sleep)
- [Settings](Settings)
- [Remote admin and backups](Remote-Admin-and-Backups)
- [Using MeshThing guide contents](Using-MeshThing)
