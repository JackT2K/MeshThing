# Chats and channels

Chats is the first tab. It lists channels and direct conversations, lets you search local history, and opens channel details and analytics.

## Table of contents

- [Chats overview](#chats-overview)
- [Reading and sending](#reading-and-sending)
- [Message search](#message-search)
- [Quick replies](#quick-replies)
- [Channel details and analytics](#channel-details-and-analytics)
- [Sharing a channel](#sharing-a-channel)
- [Message history](#message-history)

## Chats overview

![Chats](../screenshots/chats.png)

- The left column lists channels and direct conversations; unread conversations show a badge. Ignored DMs and muted channels are dimmed and marked **ignored** / **muted**.
- Each conversation's **⋯** menu can mark the thread read/unread, mute a channel, ignore a DM node, send a quick reply, or clear the conversation (with confirmation). Clearing removes that conversation's messages on this device; other threads stay.
- Tap a thread to read it. Messages show sender, time, signal/hop info, and delivery status for your own messages.

## Reading and sending

- **Tap a sender's name** in a message (or in a quoted reply) to open that node's details. Press **Back** to return to the chat.
- Tap **Message…** to open the on-screen keyboard and type. Tap **SEND** to send. Each thread keeps its own draft, restored when you switch threads or reload the UI.
- **Press and hold a message** to react with an emoji or reply to it. A failed or no-ack message also offers **Resend**. See [Keyboard, emoji, reactions, and replies](Keyboard-and-Messages).
- Your rolling message history stays on the device and can be limited in **Settings → Chat & Replies → Message history limit**.

## Message search

Use **Search** in the Chats header to find messages by sender, channel, or text. Tap a result to jump to that message in its thread.

| Message search | Quick replies |
| --- | --- |
| ![Message search](../screenshots/search.png) | ![Quick replies](../screenshots/quick-replies.png) |

The Chats header also has **Unread** to show only conversations with unread messages.

## Quick replies

- Tap **Quick** next to the composer to send a saved quick reply immediately.
- Edit the list in **Settings → Chat & Replies → Quick replies** (up to 12, 120 characters each).
- The conversation's **⋯** menu can also send a quick reply.

## Channel details and analytics

**Press and hold a channel name** in the thread list or in the thread header to open **Channel details**. This page shows channel settings (index/role, key summary, alert state) and local analytics: message and 24-hour counts, participants, unread, reactions, replies, average/best SNR, average hops, last message, top senders, and a 7-day activity chart.

From here you can:

- **Edit channel**
- **Share channel** (single-channel QR/link)
- Toggle mute
- Mark read/unread
- Clear that channel's messages after a second confirmation

Tap a sender to open that node's details; Back returns to Chats.

| Channel details | Channel analytics |
| --- | --- |
| ![Channel details](../screenshots/channel-detail.png) | ![Channel analytics](../screenshots/channel-analytics.png) |

## Sharing a channel

![Single-channel share QR](../screenshots/channel-share.png)

To share just one channel, open **Channel details → Share channel** (or from any channel name in Chats). MeshThing builds a Meshtastic-standard share link and QR code containing that channel's settings. Scan it with the Meshtastic app or copy the URL as text; share it only with people you trust to join the channel.

To share all enabled channels plus the current LoRa config, use **Settings → Meshtastic node → Channels → Share QR**. See [Meshtastic node settings](Meshtastic-Node-Settings).

## Message history

- Message history is rolling and stored locally on the Car Thing.
- The limit is adjustable from 250 to 50,000 messages in **Settings → Chat & Replies → Message history limit**.
- Clearing a conversation from its **⋯** menu removes its messages on this device; other threads stay.
