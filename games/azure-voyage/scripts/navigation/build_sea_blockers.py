"""Rebuild v28 conservative sea-shortcut obstacles from Natural Earth 10m land 5.1.1.

Usage: python build_sea_blockers.py ne_10m_land.geojson lib/sea-blockers.json
Source: https://www.naturalearthdata.com/downloads/10m-physical-vectors/10m-land/
Requires Shapely 2. The original coastline must be completely covered.
"""
import json
import sys
from pathlib import Path
from shapely.geometry import shape, Polygon
from shapely.ops import unary_union

source, target = map(Path, sys.argv[1:])
land = unary_union([shape(f['geometry']) for f in json.loads(source.read_text())['features']])
guard = land.buffer(.012, quad_segs=1).simplify(.008, preserve_topology=True).buffer(.009, quad_segs=1).simplify(.0005, preserve_topology=True)
rows = []
for p in guard.geoms:
    rows.append([[[round(x, 5), round(y, 5)] for x, y in ring.coords] for ring in [p.exterior, *p.interiors]])
rounded = unary_union([Polygon(r[0], r[1:]) for r in rows])
assert land.difference(rounded).area < 1e-9, 'Simplification exposed original land'
target.write_text(json.dumps(rows, separators=(',', ':')) + '\n')
print(f'Certified {len(rows)} conservative polygons; no original land exposed.')
