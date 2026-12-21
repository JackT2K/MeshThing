#!/usr/bin/env python3
"""Generate the offline map detail layers in web/map/ + web/world.js.

Source data: Natural Earth (public domain) 1:110m land, 1:50m/1:10m land,
1:10m admin-1 boundary lines and 1:10m roads GeoJSON downloads from
https://github.com/nvkelso/natural-earth-vector/tree/master/geojson

Usage:
    python3 scripts/make_map_data.py /path/to/natural-earth-geojson

This is a build-time asset generator only; the derived files are committed
under web/map/ and web/world.js. World overview coordinates are rounded to
2 decimals; regional detail layers keep 4 decimals (~11 m) and are simplified
with Douglas-Peucker so deep zoom (up to 5000x) remains usable.
"""
import array
import json
import math
import os
import struct
import sys

# Sources required by this script (Natural Earth GeoJSON, placed in one dir):
#   110m: ne_110m_land
#   10m: ne_10m_land, ne_10m_admin_0_boundary_lines_land,
#        ne_10m_admin_1_states_provinces_lines, ne_10m_roads,
#        ne_10m_rivers_lake_centerlines, ne_10m_lakes,
#        ne_10m_railroads, ne_10m_urban_areas
#   labels: ne_50m_admin_0_countries, ne_10m_admin_1_states_provinces,
#        ne_10m_populated_places_simple
REGIONS = {
    'north-america': {'lon': (-170, -50), 'lat': (5, 78)},
    'south-america': {'lon': (-90, -30), 'lat': (-60, 15)},
    'europe': {'lon': (-25, 45), 'lat': (30, 72)},
    'africa': {'lon': (-20, 55), 'lat': (-36, 38)},
    'asia': {'lon': (25, 180), 'lat': (-12, 80)},
    'oceania': {'lon': (110, 180), 'lat': (-50, 5)},
}
LAND_TOL = 0.005
LINE_TOL = 0.005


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


def int_attr(props, key, default):
    value = props.get(key)
    return int(value) if value is not None else default


def write_paths_bin(path, lines):
    """Write simplified paths as compact little-endian binary:
    uint32 line count, then uint32 point count per line, then one contiguous
    block of float32 world-coordinate pairs (x=(lon+180)/360*2, y=(90-lat)/180).
    The UI reads metadata + points as typed-array views with no per-line
    objects or JSON parsing, minimizing memory and GC pressure on-device."""
    with open(path, 'wb') as fh:
        fh.write(struct.pack('<I', len(lines)))
        for line in lines:
            fh.write(struct.pack('<I', len(line)))
        pts = array.array('f')
        for line in lines:
            for lon, lat in line:
                pts.append((float(lon) + 180.0) / 360.0 * 2.0)
                pts.append((90.0 - float(lat)) / 180.0)
        if sys.byteorder != 'little':
            pts.byteswap()
        fh.write(pts.tobytes())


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
            s = [[round(x, 4), round(y, 4)] for x, y in s]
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
                land.append([[round(x, 4), round(y, 4)] for x, y in s])
    write_paths_bin(os.path.join(out_dir, 'land.bin'), land)

    states = region_lines(os.path.join(src, 'ne_10m_admin_1_states_provinces_lines.geojson'))
    countries = region_lines(os.path.join(src, 'ne_10m_admin_0_boundary_lines_land.geojson'))
    rivers = region_lines(os.path.join(src, 'ne_10m_rivers_lake_centerlines.geojson'))
    lakes = region_lines(os.path.join(src, 'ne_10m_lakes.geojson'))
    roads = region_lines(
        os.path.join(src, 'ne_10m_roads.geojson'),
        lambda p: p.get('type') in ('Major Highway', 'Beltway', 'Bypass'))
    minor = region_lines(
        os.path.join(src, 'ne_10m_roads.geojson'),
        lambda p: p.get('type') in ('Secondary Highway', 'Road'))
    local = region_lines(
        os.path.join(src, 'ne_10m_roads.geojson'),
        lambda p: p.get('type') in ('Unknown', 'Track', 'Ferry Route', 'Ferry, seasonal'))
    rail = region_lines(os.path.join(src, 'ne_10m_railroads.geojson'))
    urban = region_lines(os.path.join(src, 'ne_10m_urban_areas.geojson'))
    for key in REGIONS:
        layers = {
            'states': states[key], 'major': roads[key], 'minor': minor[key],
            'countries': countries[key], 'rivers': rivers[key], 'lakes': lakes[key],
            'local': local[key], 'rail': rail[key], 'urban': urban[key],
        }
        for layer, data in layers.items():
            write_paths_bin(os.path.join(out_dir, 'region-' + key + '-' + layer + '.bin'), data)
        print(key, 'states', len(states[key]), 'major', len(roads[key]), 'minor', len(minor[key]),
              'countries', len(countries[key]), 'rivers', len(rivers[key]), 'lakes', len(lakes[key]),
              'local', len(local[key]), 'rail', len(rail[key]), 'urban', len(urban[key]))

    # Compact map label points: [name, lat, lon, ...priority/context fields].
    # Label coordinates are rounded to 3 decimals (~110 m); the renderer
    # progressively filters by zoom and avoids overlapping labels.
    labels = {'countries': [], 'states': [], 'cities': []}
    raw = json.load(open(os.path.join(src, 'ne_50m_admin_0_countries.geojson')))
    for f in raw['features']:
        p = f.get('properties', {})
        name = p.get('NAME') or p.get('ADMIN')
        lat, lon = p.get('LABEL_Y'), p.get('LABEL_X')
        if not name or lat is None or lon is None:
            continue
        labels['countries'].append([
            name, round(float(lat), 3), round(float(lon), 3),
            int_attr(p, 'LABELRANK', 9), p.get('TYPE') or '',
        ])
    raw = json.load(open(os.path.join(src, 'ne_10m_admin_1_states_provinces.geojson')))
    for f in raw['features']:
        p = f.get('properties', {})
        name = p.get('name_en') or p.get('name') or p.get('gn_name')
        lat, lon = p.get('latitude'), p.get('longitude')
        if not name or lat is None or lon is None:
            continue
        labels['states'].append([
            name, round(float(lat), 3), round(float(lon), 3),
            p.get('adm0_a3') or '', int_attr(p, 'labelrank', 9),
            round(float(p.get('min_zoom') or 8), 1),
            round(float(p.get('area_sqkm') or 0)),
        ])
    raw = json.load(open(os.path.join(src, 'ne_10m_populated_places_simple.geojson')))
    for f in raw['features']:
        p = f.get('properties', {})
        # US/Canada municipalities are replaced by the denser GeoNames
        # cities500 extract below (which includes Brandon, Humboldt, etc.).
        if (p.get('adm0_a3') or '') in ('USA', 'CAN'):
            continue
        name = p.get('nameascii') or p.get('name') or p.get('name_en')
        lat, lon = p.get('latitude'), p.get('longitude')
        if not name or lat is None or lon is None:
            continue
        labels['cities'].append([
            name, round(float(lat), 3), round(float(lon), 3),
            int_attr(p, 'scalerank', 10), int_attr(p, 'labelrank', 9),
            int(p.get('pop_max') or 0), p.get('adm0_a3') or '',
            int(p.get('adm0cap') or 0), int(p.get('worldcity') or 0),
        ])
    # Optional GeoNames cities500.txt (US/CA towns & municipalities, pop > 500).
    cities_txt = os.path.join(src, 'cities500.txt')
    if os.path.exists(cities_txt):
        def pop_rank(pop):
            if pop >= 1000000: return 2
            if pop >= 500000: return 3
            if pop >= 100000: return 4
            if pop >= 50000: return 5
            if pop >= 10000: return 7
            if pop >= 1000: return 8
            if pop >= 500: return 9
            return 10
        with open(cities_txt, encoding='utf-8', errors='replace') as fh:
            for row in fh:
                cols = row.rstrip('\n').split('\t')
                if len(cols) < 15 or cols[8] not in ('US', 'CA'):
                    continue
                try:
                    lat = float(cols[4]); lon = float(cols[5]); pop = int(cols[14] or 0)
                except ValueError:
                    continue
                name = (cols[2] or cols[1] or '').strip()
                if not name or pop <= 0:
                    continue
                feature = cols[7] or ''
                is_seat = feature in ('PPLC', 'PPLA', 'PPLA2')
                labels['cities'].append([
                    name, round(lat, 3), round(lon, 3),
                    pop_rank(pop), 9, pop, 'USA' if cols[8] == 'US' else 'CAN',
                    1 if is_seat else 0, 0,
                ])
    with open(os.path.join(out_dir, 'labels.json'), 'w', encoding='utf-8') as fh:
        json.dump(labels, fh, separators=(',', ':'), ensure_ascii=False)
    print('labels', {k: len(v) for k, v in labels.items()})


if __name__ == '__main__':
    main()
