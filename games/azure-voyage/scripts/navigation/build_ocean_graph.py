"""Offline sea navigation mesh. Run with Shapely, NumPy, SciPy.
Usage: python build_ocean_graph.py LAND_GEOJSON PORTS_JSON OUTPUT_DIR
Every exported edge is checked against unsimplified land polygons.
"""
import sys,json,math,time
from pathlib import Path
import numpy as np
import shapely as S
from shapely.geometry import shape,Point,LineString,box
from shapely.ops import unary_union,nearest_points
from scipy.spatial import Delaunay,cKDTree
from scipy.sparse import csr_matrix
from scipy.sparse.csgraph import connected_components
start=time.time();source,portfile,out=sys.argv[1:];out=Path(out);out.mkdir(parents=True,exist_ok=True)
features=json.load(open(source))['features'];polys=[]
for f in features:
 g=shape(f['geometry']);polys.extend(list(g.geoms) if g.geom_type=='MultiPolygon' else [g])
land=unary_union(polys);S.prepare(land);print('Loaded land',len(polys),round(time.time()-start,1),flush=True)
# Keep coast guard nodes outside actual land, with a small offshore clearance.
guide=land.buffer(.006,quad_segs=1).simplify(.045,preserve_topology=True)
raw=[]
for p in (list(guide.geoms) if guide.geom_type=='MultiPolygon' else [guide]):
 if p.area<.003:continue
 ring=list(p.exterior.coords)
 for a,b in zip(ring,ring[1:]):
  steps=max(1,math.ceil(math.hypot(b[0]-a[0],b[1]-a[1])/.7))
  for i in range(steps):
   x=a[0]+(b[0]-a[0])*i/steps;y=a[1]+(b[1]-a[1])*i/steps
   if -179.999<x<179.999 and -71<y<80:raw.append((round(x,5),round(y,5)))
# Ocean mesh, including the southern passage around Cape Horn.
raw.extend((x,y) for y in np.arange(-69,80,2.) for x in np.arange(-179,180,2.))
# Additional resolution at winding straits, fjords and tidal river mouths.
for x0,x1,y0,y1,step in [(28.96,29.23,40.94,41.29,.003),(26.12,26.75,39.91,40.53,.006),(36.3,36.8,45,45.6,.01),(35,39.8,45.5,47.4,.1),(-6,-2,50.5,52,.06),(-124.85,-122.1,47.15,50.1,.035),(-71.5,-68.8,46.7,48.5,.03)]:
 raw.extend((round(x,5),round(y,5)) for y in np.arange(y0,y1,step) for x in np.arange(x0,x1,step))
# Narrow straits: points are retained only if the source coastline says water.
raw.extend([(29.04,41.02),(29.06,41.08),(29.09,41.16),(29.14,41.23),(29.16,41.25),(28.99,40.97),(28.90,40.84),(26.18,40.04),(26.39,40.16),(26.58,40.39),(-5.64,35.97),(-5.35,35.99),(-5.85,35.97),(1.45,51.04),(1.8,51.25),(9.8,57.8),(11.8,56.7),(12.72,55.89),(12.71,55.7),(12.69,55.52),(12.7,55.3),(10.95,55.7),(10.9,55.5),(11.1,55.25),(11.4,54.85),(103.65,1.15),(103.85,1.15),(104.08,1.12),(104.43,1.0),(100.4,3.6),(99.3,4.8),(130.5,33.93),(130.9,33.93),(131.05,33.98),(131.2,33.95)])
ports=json.load(open(portfile));anchors=[]
for port in ports:
 if not port['inland']:
  raw.extend((round(port['lon']+x,5),round(port['lat']+y,5)) for y in np.arange(-.35,.351,.05) for x in np.arange(-.35,.351,.05))
# Inland cities are served at offshore anchorages; the ship never sails over land.
coast=land.boundary
for port in ports:
 p=Point(port['lon'],port['lat'])
 if not land.intersects(p):anchor=p
 else:
  c=nearest_points(p,coast)[1];anchor=None
  for radius in [.008,.02,.05,.12,.25,.5,1.]:
   candidates=[Point(c.x+radius*math.cos(a),c.y+radius*math.sin(a)) for a in np.linspace(0,2*math.pi,48,endpoint=False)]
   water=[v for v in candidates if not land.intersects(v)]
   if water:anchor=min(water,key=lambda q:p.distance(q));break
  if anchor is None:raise RuntimeError('No water at '+port['name'])
 anchors.append((anchor.x,anchor.y));raw.append((round(anchor.x,5),round(anchor.y,5)))
pts=np.array(sorted(set(raw)),dtype=float);pts=pts[~S.intersects_xy(land,pts[:,0],pts[:,1])]
print('Water nodes',len(pts),round(time.time()-start,1),flush=True)
# Periodic triangulation across the date line.
west=np.flatnonzero(pts[:,0]<-175);east=np.flatnonzero(pts[:,0]>175)
expanded=np.vstack([pts,pts[west]+[360,0],pts[east]-[360,0]])
ids=np.r_[np.arange(len(pts)),west,east];tri=Delaunay(expanded);pairs=set()
for a,b,c in tri.simplices:
 for i,j in [(a,b),(b,c),(c,a)]:
  if i>=len(pts) and j>=len(pts):continue
  u,v=int(ids[i]),int(ids[j])
  if u!=v:pairs.add(tuple(sorted((u,v))))
pairs=np.array(sorted(pairs),dtype=np.int32);lines=[];normal=[];seam=[]
for i,(u,v) in enumerate(pairs):
 a,b=pts[u],pts[v]
 if abs(a[0]-b[0])>180:seam.append(i)
 else:normal.append(i);lines.append(LineString([a,b]))
# STRtree exact intersection rejects coast crossings, island crossings and touches.
print('Testing coastline intersections',len(lines),round(time.time()-start,1),flush=True)
blocked=set(np.flatnonzero(S.intersects(land,np.array(lines,dtype=object))).tolist())
valid=[normal[i] for i in range(len(normal)) if i not in blocked]
for i in seam:
 a,b=pts[pairs[i,0]].copy(),pts[pairs[i,1]].copy()
 if a[0]>b[0]:a,b=b,a
 bx=b[0]-360;f=(-180-a[0])/(bx-a[0]);y=a[1]+(b[1]-a[1])*f
 if not land.intersects(LineString([a,(-180,y)])) and not land.intersects(LineString([(180,y),b])):valid.append(i)
edges=pairs[valid];rows=np.r_[edges[:,0],edges[:,1]];cols=np.r_[edges[:,1],edges[:,0]]
count,labels=connected_components(csr_matrix((np.ones(len(rows)),(rows,cols)),shape=(len(pts),len(pts))))
counts=np.bincount(labels);main=int(np.argmax(counts));keep=np.flatnonzero(labels==main);remap=np.full(len(pts),-1,dtype=np.int32);remap[keep]=np.arange(len(keep))
print('Graph components',count,'ocean nodes',len(keep),'other largest',sorted(counts.tolist(),reverse=True)[:10],round(time.time()-start,1),flush=True)
edges=edges[(labels[edges[:,0]]==main)&(labels[edges[:,1]]==main)];edges=remap[edges];pts=pts[keep]
def nearest(p):
 # Exact great-circle nearest node, only in the connected ocean component.
 lons,lats=np.radians(pts[:,0]),np.radians(pts[:,1]);lon,lat=np.radians(p)
 h=np.sin((lats-lat)/2)**2+np.cos(lat)*np.cos(lats)*np.sin((lons-lon)/2)**2
 i=int(np.argmin(h));return i,6371*2*math.asin(math.sqrt(min(1,float(h[i]))))
portnodes=[];approach=[]
for p in ports:
 i,km=nearest((p['lon'],p['lat']));portnodes.append(i);approach.append(round(km,1))
 if km>100:print('Offshore transfer',p['name'],round(km),'km',flush=True)
(out/'ocean-graph.json').write_text(json.dumps({'version':2,'source':'Natural Earth 1:10m land 5.1.1','nodes':pts.tolist(),'edges':edges.flatten().tolist(),'ports':portnodes,'approachKm':approach},separators=(',',':')))
# Matching land used by the map. Simplify only for drawing; navigation uses originals.
paths=[]
for poly in polys:
 p=poly.simplify(.025,preserve_topology=True)
 if p.area<.003:continue
 rings=[]
 for ring in [p.exterior,*p.interiors]:
  coords=list(ring.coords);rings.append('M'+'L'.join(f'{(x+180)/360*1000:.3f},{(90-y)/180*500:.3f}' for x,y in coords)+'Z')
 paths.append(''.join(rings))
(out/'land-paths.json').write_text(json.dumps(paths,separators=(',',':')))
print('Saved',len(pts),'nodes',len(edges),'validated ocean edges;',round(time.time()-start,1),'seconds',flush=True)
