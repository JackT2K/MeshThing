# Map and waypoints

The Nodes tab **Map** button opens a fully offline map stored on the Car Thing. No Wi-Fi, mobile data, or internet connection is used.

## Table of contents

- [Opening the map](#opening-the-map)
- [Map markers and labels](#map-markers-and-labels)
- [Estimated coverage blobs](#estimated-coverage-blobs)
- [Waypoints](#waypoints)
- [Waypoint list and visibility](#waypoint-list-and-visibility)
- [Panning, zooming and smoothness](#panning-zooming-and-smoothness)

## Opening the map

![Node map](../screenshots/map.png)

Tap **Map** in the Nodes toolbar to open the offline map.

- Colored markers show nodes that have reported a position; labels identify them.
- Tap a marker (or press the knob near one) to open that node's details.
- Use **−**, **+**, **Fit**, **Coverage**, **Waypoints**, **WP List**, **Drop**, and **List** buttons as needed.
- **Waypoints** toggles waypoint markers on the map; **Hidden N** appears when waypoints are hidden locally and restores them.
- **WP List** opens a waypoint list; tapping a waypoint centers the map on it and closes the list.
- Filters from the Nodes tab apply to the map, and hidden-by-filter counts are shown in the footer.

## Map markers and labels

Progressive labels adapt to the visible area with overlap avoidance:

- Whole-country/continent views show country and state names only.
- Multi-state views add main cities.
- State/local views show all named populated places: Natural Earth worldwide plus US/Canadian towns and municipalities from GeoNames (~31.7k total). Deeper zoom separates and reveals smaller towns.
- Regional detail adds country borders, state/province borders, rivers, lakes, railways, urban areas, local roads, main roads, and coastlines (10m Natural Earth data, ~0.005° simplification).

Map detail layers are loaded per layer/region on demand and dropped from the in-memory cache when outside the view, keeping the Car Thing's 512 MB RAM and root storage safe.

## Estimated coverage blobs

**Coverage** (off by default) overlays soft, merged estimated direct-coverage blobs around located nodes. Blob size comes from the current modem preset's typical Meshtastic range (for example Long Fast ~10 km, Short Fast ~3 km, Long Moderate ~20 km), staying readable around markers when zoomed out and expanding to mapped scale as you zoom in.

- A small legend in the map corner shows the active estimate while it is on.
- Tap **Coverage** in the map toolbar to show or hide the overlay; off keeps the map clean.
- These are rough planning estimates; terrain, antennas, height, and foliage change real coverage.

![Estimated coverage blobs](../screenshots/map-coverage.png)

## Waypoints

Shared **waypoints** appear as diamond markers with their names. Tap a waypoint to see its name, description, coordinates, **Distance to pin** and **Heading to pin** computed from the connected node's position, and expiry, with **Hide** and **Delete** actions. If the connected node has not reported a position, distance and heading show as unavailable.

- **WP List** in the map toolbar opens a scrollable list of active waypoints with channel, description, expiry and distance/bearing. Tap a row to close the list and center the map on that waypoint; use **Hide/Show** to hide it locally from the list.

- **Hide** removes the waypoint only from this Car Thing's map (stored locally). Tap the map's **Hidden N** button to show hidden waypoints again.
- **Delete** asks for a second tap, then broadcasts a Meshtastic deletion (`expire=1`) on the waypoint's channel so other nodes remove it too.
- **Waypoints** in the map toolbar toggles waypoint markers on and off.

| Waypoint details | Waypoint list |
| --- | --- |
| ![Waypoint details over the map](../screenshots/waypoint.png) | ![Waypoint list](../screenshots/waypoint-list.png) |

To send a waypoint:

1. Tap **Drop**, then tap the map to place the new waypoint.
2. Enter a name and optional description.
3. Choose the target **Channel** from the custom picker (defaults to the primary channel).
4. Choose **Expires** from Never, 1 hour, 8 hours, 1 day, 3 days, 7 days, or 30 days (default 7 days).
5. Tap **Send waypoint** to broadcast it on that channel.

The Drop button stays highlighted while placement mode is active; close the map or tap Drop again to cancel.

| Waypoint channel picker | Expires picker | Drop waypoint dialog |
| --- | --- | --- |
| ![Waypoint channel picker](../screenshots/waypoint-channel.png) | ![Waypoint expiry picker](../screenshots/waypoint-expiry.png) | ![Drop waypoint dialog](../screenshots/waypoint-drop.png) |

## Waypoint list and visibility

- **WP List** shows every active waypoint with its channel, description, expiry, and distance/bearing from the connected node. Each row has a **Hide/Show** button.
- Tapping a row closes the list and centers the map on that waypoint; hidden waypoints are shown automatically when you jump to them.
- **Hide** is stored locally on the Car Thing and removes the waypoint only from this device's map. The map's **Hidden N** button restores hidden waypoints.
- **Waypoints** in the map toolbar toggles all waypoint markers off and on without changing the list.
- **Delete** in the waypoint details panel asks for a second tap, then broadcasts a Meshtastic deletion (`expire=1`) on the waypoint's channel so other nodes remove it too.

![Waypoint list, hide/show, map centering, and marker toggle](../screenshots/waypoint-list.gif)

## Panning, zooming and smoothness

- **Drag** to pan. Turn the **rotary knob** or mouse wheel to zoom in/out.
- Heavy detail (coastlines, borders, rivers, lakes, roads, and all text labels) hides while you drag or zoom so movement only draws the cached world texture, grid, and markers. It returns shortly after the map is still, keeping panning and knob/wheel zooming smooth even at deep zoom.
- The map uses built-in map data and works without Wi-Fi or mobile data.

![Map pan and zoom](../screenshots/map-pan-zoom.gif)

**Coverage overlay:** toggle Coverage, zoom and pan with the estimated blobs, then toggle it off.

![Coverage overlay animation](../screenshots/map-coverage.gif)
