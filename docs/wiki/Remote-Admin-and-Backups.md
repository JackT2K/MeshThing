# Remote admin and backups

These pages cover managing another mesh node, authorizing admin keys, and saving/restoring node configuration on the Car Thing.

## Table of contents

- [Remote admin over the mesh](#remote-admin-over-the-mesh)
- [Security admin keys](#security-admin-keys)
- [Setup admin wizard](#setup-admin-wizard)
- [Node config backup and restore](#node-config-backup-and-restore)

## Remote admin over the mesh

Remote nodes have a **Remote admin** button in Node Details. It manages the other node over PKI-encrypted `ADMIN_APP` mesh messages.

- **Remote node actions:** two-tap-confirmed reboot, shutdown, reset config, reset node DB, and factory reset.
- **Remote settings:** pick one configuration section at a time (identity, LoRa radio, device, position, power, node display, Bluetooth, security, and local modules).
- Each section is fetched on demand and cached briefly to keep LoRa traffic low; remote admin round-trips can take several seconds.
- Saving remote settings uses a per-target session passkey and may briefly restart that node and drop it from the mesh.

The remote node must list the connected radio's public key under **Security → Admin keys**.

| Remote admin over the mesh | Security and admin keys |
| --- | --- |
| ![Remote admin modal](../screenshots/remote-admin.png) | ![Security and admin keys settings](../screenshots/node-security.png) |

## Security admin keys

**Settings → Meshtastic node → Security** shows the connected node's **public key** and three editable **Admin key** slots.

- Each admin key is base64 for a 32-byte public key. Leave a slot blank for none.
- **This node's public key** is read-only; add it to another node's admin keys to authorize this radio as a remote administrator.
- Existing keys are preserved when editing other Security or node settings.
- Managed mode requires at least one admin key.

## Setup admin wizard

To authorize the current radio on another BLE node, open **Radio → Setup admin on another node…**.

1. The wizard reads the current radio's address, name, and public key.
2. Optionally tap **Scan nearby nodes**. The Car Thing briefly disconnects from the current radio, scans for BLE Meshtastic nodes, then restores the original radio automatically.
3. Pick a nearby target or enter its Bluetooth address and PIN (many nodes use `123456`).
4. Tap **Start setup**. The wizard connects to the target, reads and updates its Security admin keys, adds this radio's public key (or reports it is already present), then reconnects the original radio.
5. If the target cannot be reached, the original radio is still restored.

![Setup admin wizard](../screenshots/admin-setup.png)

## Node config backup and restore

**Settings → Backup & Restore** saves the connected radio's configuration locally on the Car Thing.

- **Back up node config** reads the node's owner names, editable settings, and enabled channels and stores a JSON backup under `<state-dir>/node-backups/` (mode `0600`).
- **Restore backup…** opens the saved backups list with date, node, section/channel counts, and size.
- **Restore** requires two taps. It writes all sections and channels in one admin edit transaction, then the node normally restarts once.
- **Delete** also requires two taps and removes the local backup file.

Backups include channel encryption keys and admin public keys but **not** the radio's private key. Treat backups as sensitive; restoring overwrites the connected node's settings and channels.

| Backup & Restore page | Saved backups list |
| --- | --- |
| ![Backup and Restore page](../screenshots/node-backup.png) | ![Saved node config backups](../screenshots/node-backup-list.png) |
