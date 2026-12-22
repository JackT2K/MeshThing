# Flash MeshThing onto your Car Thing

MeshThing is installed as a complete custom image for the Spotify Car Thing (Thing Labs 8.9.2 restore layout). Flashing replaces the Car Thing's stock software with MeshThing and its custom boot splash.

> **Flashing wipes saved pairing, preferences, and message history.** Back up anything you want to keep first.

## Table of contents

- [What you need](#what-you-need)
- [1. Download and extract the image](#1-download-and-extract-the-image)
- [2. Put the Car Thing in burn mode](#2-put-the-car-thing-in-burn-mode)
- [3. Flash with Terbium (browser)](#3-flash-with-terbium-browser)
- [4. Flash with superbird_tool (command line)](#4-flash-with-superbird_tool-command-line)
- [5. First boot](#5-first-boot)

## What you need

- A Spotify Car Thing with a data-capable USB-C cable.
- The latest MeshThing release zip: [`MeshThing-CarThing-ThingLabs-8.9.2.zip`](https://github.com/JackT2K/MeshThing/releases/latest) and its `.sha256` file.
- Either:
  - **Terbium** in a desktop Chrome, Chromium, or Edge browser (easiest), or
  - The **superbird_tool** command-line utility with Python.

## 1. Download and extract the image

1. Download both files from the latest release.
2. Check that the zip matches the SHA-256 checksum in the `.sha256` file.
3. Extract the zip into a normal folder. Keep all files together at the top level of that folder.

## 2. Put the Car Thing in burn mode

The Car Thing has four preset buttons along the top edge and a fifth Settings button at the far right. For burn mode, you need the **first and fourth preset buttons** (buttons 1 and 4, not the fifth one).

1. Unplug the USB-C cable.
2. Hold preset buttons **1 and 4** down together.
3. Plug the USB-C cable back in while still holding both buttons.
4. Keep holding for about 2 seconds, then let go. The screen stays dark in burn mode.

![Car Thing boot splash](../../branding/bootlogo-preview.png)

## 3. Flash with Terbium (browser)

1. Open [terbium.app](https://terbium.app/) in desktop Chrome, Chromium, or Edge.
2. Follow Terbium's connection prompts. When the Car Thing is listed as **GX-CHIP**, click **Connect**.
3. Let the device reconnect when asked, select it again, and click **Connect**.
4. Choose **Restore Local Folder**.
5. Select the folder you extracted (the one containing `boot_a.dump`, `system_a.ext2`, etc.). Allow file access when your browser asks.
6. Click **Select** and wait. Flashing usually takes 5–10 minutes. Keep USB connected until it finishes.
7. When Terbium says it is done, unplug the USB-C cable and plug it back in normally (do **not** hold any buttons).

## 4. Flash with superbird_tool (command line)

1. Unplug the Car Thing and put it in burn mode again using presets **1 + 4** as above.
2. Restore the extracted folder:

   ```bash
   python superbird_tool.py --restore_device /path/to/extracted-image
   ```

3. Wait for the restore to finish, then unplug and plug the Car Thing back in normally.

If the restore stops at `env import` or a USB timeout, unplug the cable, put the Car Thing back into burn mode with presets **1 + 4**, and retry. It may take more than one attempt.

## 5. First boot

- The MeshThing boot splash appears.
- The kiosk opens on the **Radio** tab because no radio is paired yet.
- Plug the Car Thing into power/USB-C in the car as normal; it can stay completely offline and independent after flashing.

Next: [Connect over Bluetooth](Connecting-Bluetooth).
