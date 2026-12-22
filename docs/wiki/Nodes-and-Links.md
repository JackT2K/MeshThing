# Nodes, telemetry, and mesh links

The Nodes tab shows the mesh roster, node details, local telemetry trends, neighbors, traceroute results, and the mesh links topology.

## Table of contents

- [Nodes list and filters](#nodes-list-and-filters)
- [Favorites and ignored nodes](#favorites-and-ignored-nodes)
- [Opening node details](#opening-node-details)
- [Telemetry trends and neighbors](#telemetry-trends-and-neighbors)
- [Traceroute](#traceroute)
- [Mesh links topology](#mesh-links-topology)

## Nodes list and filters

![Nodes](../screenshots/nodes.png)

- The Nodes tab lists the mesh roster: local node first, then other nodes.
- Use **Sort** to order by **Recent**, **Name A–Z**, **Nearest hops**, or **Battery**.
- Use **Filter** to choose how recently heard a node must be, or to show only direct nodes / hide MQTT nodes.

  ![Nodes filter menu](../screenshots/nodes-filter.png)

## Favorites and ignored nodes

- Favorite nodes are pinned after the local node with a ★.
- Ignoring a node suppresses its unread counts, toast popups, and wake alerts; its messages still remain in history and the node stays visible with an **IGNORED** marker so you can unignore it later.
- Open a node and use **Favorite** or **Ignore** to change these states.

## Opening node details

- Tap a node to open details. If the node reports a position, tap **View on map** to jump to the offline map centered on it at state zoom with a highlight ring (also works from a sender's node details opened in Chats). See [Map and waypoints](Map-and-Waypoints).
- From details you can **Favorite** or **Ignore** the node, message it, or request:
  - **Position**
  - **Device telemetry**
  - **Environment**
  - **Air quality**
  - **Traceroute**
- Remote nodes also have a **Remote admin** button in Node Details; see [Remote admin and backups](Remote-Admin-and-Backups).
- **Back** returns to the node list.

  ![Node details with telemetry trends and neighbor links](../screenshots/node-detail.png)

## Telemetry trends and neighbors

- **Telemetry trends** shows small sparklines and min/max ranges built from a rolling local history of battery, voltage, SNR, temperature, humidity, pressure, air quality, and IAQ on that node.
- **Neighbors** lists nodes reported by the Neighbor Info module with their SNR; tap a neighbor to open its details. Distance and bearing from the Car Thing's local node position are shown when both positions are known.
- Tool replies update the panel live over SSE.

## Traceroute

Request **Traceroute** to see the latest route and per-hop SNR both ways; replies update the panel live.

![Traceroute response](../screenshots/traceroute.png)

## Mesh links topology

**Links** in the Nodes toolbar opens a **Mesh links** sheet with a topology diagram and a list of reporter → neighbor links sorted by SNR. If no reports have arrived, enable the Neighbor Info module on a node in **Settings → Meshtastic node → Neighbor Info**.

![Mesh links topology](../screenshots/topology.png)
