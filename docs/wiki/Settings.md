# Settings on the Car Thing

Settings is the fourth tab. It opens on a category menu with dedicated sub-pages for local controls, status, maintenance, backups, and Meshtastic node configuration. Everything here works locally on the Car Thing.

## Table of contents

- [Category menu and sub-pages](#category-menu-and-sub-pages)
- [Search settings](#search-settings)
- [Display](#display)
- [Chat & Replies](#chat--replies)
- [Screen & Wake](#screen--wake)
- [Appearance & Controls](#appearance--controls)
- [Device & System](#device--system)
- [Maintenance](#maintenance)
- [Backup & Restore](#backup--restore)
- [Setting explanations](#setting-explanations)
- [Compact dependent settings](#compact-dependent-settings)
- [Storage history](#storage-history)

## Category menu and sub-pages

![Settings](../screenshots/settings.png)

- **Car Thing** categories: **Display**, **Chat & Replies**, **Screen & Wake**, **Appearance & Controls**, **Device & System**, **Maintenance**, and **Backup & Restore**.
- **Meshtastic node** categories: **Node actions**, **Channels**, and each configurable node section reported by the radio. See [Meshtastic node settings](Meshtastic-Node-Settings).
- Tap a category to open its page. Use the on-screen **‹ Settings** button, hardware **Back**, or tap the active **Settings** tab to return to the category menu.
- The search bar stays at the top of every Settings page.

## Search settings

The **Search settings…** field opens the on-screen keyboard and filters live on every keypress or backspace across all categories:

- Local controls, status, maintenance, and backups
- Node actions
- Channels
- Every Meshtastic node section

Matching covers setting names, descriptions, section headings, values, and button labels. Tap **Clear** to restore the current page or the category menu. Dependent settings stay hidden while their parent setting is off. A **No settings match** message appears when nothing matches; hardware Back clears the search first.

| Live settings search | Settings categories and sub-pages |
| --- | --- |
| ![Live settings search](../screenshots/settings-search.png) | ![Settings categories and sub-pages](../screenshots/settings-scroll.gif) |

## Display

- **Auto brightness** uses the Car Thing's ambient light sensor to adjust the backlight automatically.
- **Brightness** sets the manual backlight level from 5% to 100% with the slider and −/+ buttons. Manual brightness is hidden while auto brightness is enabled.
- Both settings are local to the Car Thing and take effect immediately.

## Chat & Replies

- **Quick replies:** edit up to 12 canned messages (120 characters each) used by the Quick button and conversation menu. See [Chats and channels](Chats-and-Channels).
- **Message history limit:** how many messages are kept on the device (250–50,000).
- **Show message details / Compact chat:** toggle message metadata (time, SNR, hops, delivery status) and tighter chat bubbles.
- These settings are stored locally.

## Screen & Wake

- **Screen timeout:** dims the backlight after inactivity.
- **Sleep:** turns the screen off after inactivity.
- **Wake for messages:** choose **All messages**, **DMs & favorites only**, or **Never**.
- **Keep locked on message wake:** lights the screen with a lock banner but still requires the fifth button to unlock.
- **Quiet hours / Quiet start / Quiet end:** suppress wake and toast popups during a daily local-time window. Quiet hours are ignored when start and end are equal; quiet start/end stay hidden until Quiet hours is on.
- See [Controls and screen sleep](Controls-and-Sleep) for how sleep and wake interact with the buttons and knob.

## Appearance & Controls

- **Theme:** choose **Forest**, **Ocean**, **Ember**, **Violet**, or **Daylight**. Themes recolor the interface and the offline map.
- **Clock format / UTC offset:** 12- or 24-hour clock and manual timezone used for clocks and timestamps.
- **Knob direction:** reverse the rotary knob and arrow direction if preferred.
- **Text size:** normal or large message and node text.

## Device & System

- **Auto-connect on boot:** reconnect to the saved radio automatically when MeshThing starts.
- Status rows: version, mode, uptime, adapter link, clock sync, saved node, history count/size, live CPU, memory, load average, and temperature when available.
- Compact overall **Storage** line showing used/capacity with a **View** button for the storage history popup.

## Maintenance

Buttons ask for a second tap to confirm:

- **Forget node:** clears the saved node address, disconnects, and removes the Bluetooth bond. Messages and preferences stay.
- **Clear history:** deletes stored message history from the Car Thing.
- **Restart Bluetooth:** power-cycles the Car Thing Bluetooth adapter and reconnects to the node.
- **Reload UI:** refreshes the interface without restarting MeshThing.
- **Reboot:** reboots the Car Thing; the screen and Bluetooth connection restart.
- **Factory reset:** erases MeshThing pairing, message history, and settings on the Car Thing, then reboots. It does not reset the Meshtastic radio.

## Backup & Restore

**Settings → Backup & Restore** saves and restores the connected radio's owner, editable settings, and enabled channels on the Car Thing. See [Remote admin and backups](Remote-Admin-and-Backups) for details and warnings.

## Setting explanations

Every Settings section has a small **i** button next to its heading. Tap it to open a guide describing what each setting in that section does; press **Back**, **Close**, or tap outside to dismiss it.

| Setting explanation guide | Device & System status |
| --- | --- |
| ![Setting explanation guide](../screenshots/settings-guide.png) | ![System storage summary](../screenshots/storage-summary.png) |

## Compact dependent settings

Options that only matter when another option is enabled stay hidden until their parent is turned on. Examples:

- Manual brightness hides while auto brightness is enabled.
- Quiet-hour start/end hide until Quiet hours is on.
- Keep locked hides when Wake for messages is Never.
- Node module fields, server-only Store & Forward options, fixed PIN, GPS fields, and dependent telemetry options appear only when their parent setting is enabled.

Hidden values are preserved when saving.

## Storage history

The compact overall Storage line opens a popup with a 30-day use-over-time graph, current free space, and a per-filesystem breakdown (MeshThing data, data partition, system root). Samples are stored locally every 30 minutes.

![Storage use over time](../screenshots/storage-history.png)
