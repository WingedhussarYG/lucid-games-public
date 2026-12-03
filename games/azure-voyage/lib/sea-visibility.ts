import {fictionalRings} from './fictional-coasts.ts';
import blockers from './sea-blockers.json' with {type:'json'};
import type {GeoPoint} from './sea-route.ts';
// Conservative coastline, generated from the same unsimplified Natural Earth 5.1.1
// land as the certified mesh. Buffering is outward: shortcuts never cut a headland.
type Ring=number[][];
type Polygon={rings:Ring[];box:number[]};
type Segment={a:number[];b:number[]};
const CELL=5,SEG_CELL=2;
type CoastIndex={polygons:Polygon[];grid:Map<string,number[]>;segments:Segment[];segmentGrid:Map<string,number[]>};
let coastIndex:CoastIndex|undefined;
// Coastline indexing is only needed for visibility checks on an actual route.
function coastline(){
 if(coastIndex)return coastIndex;
const polygons:Polygon[]=(blockers as number[][][][]).map(rings=>{const xs=rings[0].map(p=>p[0]),ys=rings[0].map(p=>p[1]);return {rings,box:[Math.min(...xs),Math.min(...ys),Math.max(...xs),Math.max(...ys)]};});
// Fictional islands are navigation obstacles too.
for(const ring of fictionalRings){const xs=ring.map(p=>p[0]),ys=ring.map(p=>p[1]);polygons.push({rings:[ring],box:[Math.min(...xs),Math.min(...ys),Math.max(...xs),Math.max(...ys)]});}
const grid=new Map<string,number[]>();
for(let i=0;i<polygons.length;i++){const [x0,y0,x1,y1]=polygons[i].box;for(let x=Math.floor(x0/CELL);x<=Math.floor(x1/CELL);x++)for(let y=Math.floor(y0/CELL);y<=Math.floor(y1/CELL);y++){const k=`${x}:${y}`;grid.set(k,[...(grid.get(k)||[]),i]);}}
const segments:Segment[]=[],segmentGrid=new Map<string,number[]>();
for(const poly of polygons)for(const ring of poly.rings)for(let i=1;i<ring.length;i++){const a=ring[i-1],b=ring[i],id=segments.length;segments.push({a,b});for(let x=Math.floor(Math.min(a[0],b[0])/SEG_CELL);x<=Math.floor(Math.max(a[0],b[0])/SEG_CELL);x++)for(let y=Math.floor(Math.min(a[1],b[1])/SEG_CELL);y<=Math.floor(Math.max(a[1],b[1])/SEG_CELL);y++){const k=`${x}:${y}`,list=segmentGrid.get(k);if(list)list.push(id);else segmentGrid.set(k,[id]);}}
 return coastIndex={polygons,grid,segments,segmentGrid};
}
const cross=(a:number[],b:number[],c:number[])=>(b[0]-a[0])*(c[1]-a[1])-(b[1]-a[1])*(c[0]-a[0]);
function inside(p:GeoPoint,ring:Ring){let yes=false;for(let i=0,j=ring.length-1;i<ring.length;j=i++){const a=ring[i],b=ring[j];if((a[1]>p[1])!==(b[1]>p[1])&&p[0]<(b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0])yes=!yes;}return yes;}
const waterPoints=new Map<string,boolean>();
function waterPoint(p:GeoPoint){const key=p.join(','),known=waterPoints.get(key);if(known!==undefined)return known;let clear=true;const {polygons,grid}=coastline();for(const id of grid.get(`${Math.floor(p[0]/CELL)}:${Math.floor(p[1]/CELL)}`)||[]){const {box,rings}=polygons[id];if(p[0]<box[0]||p[0]>box[2]||p[1]<box[1]||p[1]>box[3])continue;if(inside(p,rings[0])&&!rings.slice(1).some(r=>inside(p,r))){clear=false;break;}}if(waterPoints.size>12000)waterPoints.clear();waterPoints.set(key,clear);return clear;}
function planarClear(a:GeoPoint,b:GeoPoint){const {segments,segmentGrid}=coastline();if(!waterPoint(a)||!waterPoint(b))return false;const x0=Math.min(a[0],b[0]),y0=Math.min(a[1],b[1]),x1=Math.max(a[0],b[0]),y1=Math.max(a[1],b[1]),ids=new Set<number>();
 // Walk all crossed grid cells, including both sides of exact grid corners.
 const dx=b[0]-a[0],dy=b[1]-a[1],ts=[0,1];if(dx)for(let x=Math.floor(x0/SEG_CELL)+1;x*SEG_CELL<x1;x++)ts.push((x*SEG_CELL-a[0])/dx);if(dy)for(let y=Math.floor(y0/SEG_CELL)+1;y*SEG_CELL<y1;y++)ts.push((y*SEG_CELL-a[1])/dy);ts.sort((u,v)=>u-v);
 for(let i=1;i<ts.length;i++){const t=(ts[i]+ts[i-1])/2,x=a[0]+dx*t,y=a[1]+dy*t;for(const ox of [-1e-8,1e-8])for(const oy of [-1e-8,1e-8])for(const id of segmentGrid.get(`${Math.floor((x+ox)/SEG_CELL)}:${Math.floor((y+oy)/SEG_CELL)}`)||[]){if(ids.has(id))continue;ids.add(id);const {a:c,b:d}=segments[id];if(Math.min(c[0],d[0])>x1||Math.max(c[0],d[0])<x0||Math.min(c[1],d[1])>y1||Math.max(c[1],d[1])<y0)continue;if(cross(a,b,c)*cross(a,b,d)<=0&&cross(c,d,a)*cross(c,d,b)<=0)return false;}}
 return true;
}
const visibility=new Map<string,boolean>();
export function clearSeaSegment(a:GeoPoint,b:GeoPoint){const key=[a.join(','),b.join(',')].sort().join('|'),known=visibility.get(key);if(known!==undefined)return known;let clear:boolean;
 if(Math.abs(a[0]-b[0])>180){let west=a,east=b;if(west[0]>east[0])[west,east]=[east,west];const f=(-180-west[0])/(east[0]-360-west[0]),lat=west[1]+(east[1]-west[1])*f;clear=planarClear(west,[-180,lat])&&planarClear([180,lat],east);}else clear=planarClear(a,b);
 if(visibility.size>16384)visibility.clear();visibility.set(key,clear);return clear;
}
// Dynamic programming finds the shortest visible subsequence, instead of choosing
// the farthest point greedily (which can introduce a new detour at the next cape).
export function shortenSeaPath(points:GeoPoint[],km:(a:GeoPoint,b:GeoPoint)=>number){if(points.length<3)return points;const best=new Float64Array(points.length).fill(Infinity),prev=new Int32Array(points.length);best[0]=0;for(let j=1;j<points.length;j++){best[j]=best[j-1]+km(points[j-1],points[j]);prev[j]=j-1;for(let i=0;i<j-1;i++){const d=best[i]+km(points[i],points[j]);if(d+1e-6<best[j]&&clearSeaSegment(points[i],points[j])){best[j]=d;prev[j]=i;}}}const ids=[points.length-1];while(ids.at(-1)!>0)ids.push(prev[ids.at(-1)!]);return ids.reverse().map(i=>points[i]);}
