#!/usr/bin/env python3
"""Generate the offline map detail layers in web/map/ + web/world.js.

Source data: Natural Earth (public domain) 1:110m land, 1:50m/1:10m land,
1:10m admin-1 boundary lines and 1:10m roads GeoJSON downloads from
https://github.com/nvkelso/natural-earth-vector/tree/master/geojson

Usage:
    python3 scripts/make_map_data.py /path/to/natural-earth-geojson

This is a build-time asset generator only; the derived files are committed
under web/map/ and web/world.js. Coordinates are rounded to 2 decimals (~1 km)
and simplified with Douglas-Peucker to keep the embedded payload compact while
allowing deep zoom (up to 120x) with on-demand regional detail layers.
"""
import json
import math
import os
import sys

REGIONS = {
    'north-america': {'lon': (-170, -50), 'lat': (5, 78)},
    'south-america': {'lon': (-90, -30), 'lat': (-60, 15)},
    'europe': {'lon': (-25, 45), 'lat': (30, 72)},
    'africa': {'lon': (-20, 55), 'lat': (-36, 38)},
    'asia': {'lon': (25, 180), 'lat': (-12, 80)},
    'oceania': {'lon': (110, 180), 'lat': (-50, 5)},
}
LAND_TOL = 0.04
LINE_TOL = 0.02


def lines_of(g):
    if not g:
        return []
    t = g['type']
    if t == 'LineString':
        return [g['coordinates']]
    if t == 'MultiLineString':
        return g['coordinates']
    if t == 'Polygon':
        return g['coordinates']
    if t == 'MultiPolygon':
        return [r for p in g['coordinates'] for r in p]
    return []


def simplify(pts, tol):
    if len(pts) <= 2:
        return pts
    keep = bytearray(len(pts))
    keep[0] = keep[-1] = 1
    stack = [(0, len(pts) - 1)]
    while stack:
        a, b = stack.pop()
        if b <= a + 1:
            continue
        ax, ay = pts[a]
        bx, by = pts[b]
        dx, dy = bx - ax, by - ay
        den = dx * dx + dy * dy
        md, mi = -1.0, -1
        for i in range(a + 1, b):
            px, py = pts[i]
            if den == 0:
                d = math.hypot(px - ax, py - ay)
            else:
                t = ((px - ax) * dx + (py - ay) * dy) / den
                t = 0 if t < 0 else (1 if t > 1 else t)
                d = math.hypot(px - (ax + t * dx), py - (ay + t * dy))
            if d > md:
                md, mi = d, i
        if md > tol:
            keep[mi] = 1
            stack.append((a, mi))
            stack.append((mi, b))
    return [p for i, p in enumerate(pts) if keep[i]]


def intersects(line, reg, margin=0.5):
    lons = [p[0] for p in line]
    lats = [p[1] for p in line]
    a, b = reg['lon']
    c, d = reg['lat']
    return (max(lons) >= a - margin and min(lons) <= b + margin and
            max(lats) >= c - margin and min(lats) <= d + margin)


def region_lines(path, pred=None):
    d = json.load(open(path))
    out = {k: [] for k in REGIONS}
    for f in d['features']:
        if pred and not pred(f.get('properties', {})):
            continue
        for line in lines_of(f.get('geometry')):
            s = simplify([(float(x), float(y)) for x, y in line], LINE_TOL)
            if len(s) < 2:
                continue
            s = [[round(x, 2), round(y, 2)] for x, y in s]
            for key, reg in REGIONS.items():
                if intersects(s, reg):
                    out[key].append(s)
    return out


def main():
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    src = sys.argv[1]
    here = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    out_dir = os.path.join(here, 'web', 'map')
    os.makedirs(out_dir, exist_ok=True)

    # 110m land for the fast world-overview texture.
    raw110 = json.load(open(os.path.join(src, 'ne_110m_land.geojson')))
    rings110 = []
    for f in raw110['features']:
        for ring in lines_of(f['geometry']):
            rings110.append([[round(float(x), 2), round(float(y), 2)] for x, y in ring])
    with open(os.path.join(here, 'web', 'world.js'), 'w') as fh:
        fh.write('window.WORLD_LAND=' + json.dumps(rings110, separators=(',', ':')) + ';\n')

    # 10m land simplified for vector coastlines at regional/deep zoom.
    raw10 = json.load(open(os.path.join(src, 'ne_10m_land.geojson')))
    land = []
    for f in raw10['features']:
        for ring in lines_of(f['geometry']):
            s = simplify([(float(x), float(y)) for x, y in ring], LAND_TOL)
            if len(s) >= 2:
                land.append([[round(x, 2), round(y, 2)] for x, y in s])
    with open(os.path.join(out_dir, 'land.json'), 'w') as fh:
        json.dump(land, fh, separators=(',', ':'))

    states = region_lines(os.path.join(src, 'ne_10m_admin_1_states_provinces_lines.geojson'))
    roads = region_lines(
        os.path.join(src, 'ne_10m_roads.geojson'),
        lambda p: p.get('type') in ('Major Highway', 'Beltway', 'Bypass'))
    minor = region_lines(
        os.path.join(src, 'ne_10m_roads.geojson'),
        lambda p: p.get('type') in ('Secondary Highway', 'Road'))
    for key in REGIONS:
        obj = {'states': states[key], 'major': roads[key], 'minor': minor[key]}
        with open(os.path.join(out_dir, 'region-' + key + '.json'), 'w') as fh:
            json.dump(obj, fh, separators=(',', ':'))
        print(key, 'states', len(states[key]), 'major', len(roads[key]), 'minor', len(minor[key]))


if __name__ == '__main__':
    main()
