import ancientIslands from './mythic-islands.json' with {type:'json'};
type Point=readonly number[];
const ellipses=[[123.65,38.75,.06,.043],[129.2,24.75,.095,.08]];
export const fictionalRings=[...ancientIslands.map(x=>x.ring),...ellipses.map(([x,y,rx,ry])=>Array.from({length:25},(_,i)=>[x+Math.cos(i*Math.PI/12)*rx,y+Math.sin(i*Math.PI/12)*ry]))];
const boxes=fictionalRings.map(r=>[Math.min(...r.map(p=>p[0])),Math.min(...r.map(p=>p[1])),Math.max(...r.map(p=>p[0])),Math.max(...r.map(p=>p[1]))]);
function inside(p:Point,r:Point[]){let yes=false;for(let i=0,j=r.length-1;i<r.length;j=i++){const a=r[i],b=r[j];if((a[1]>p[1])!==(b[1]>p[1])&&p[0]<(b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0])yes=!yes;}return yes;}
export function onFictionalLand(lon:number,lat:number){return fictionalRings.some((r,i)=>lon>=boxes[i][0]&&lon<=boxes[i][2]&&lat>=boxes[i][1]&&lat<=boxes[i][3]&&inside([lon,lat],r));}
const cross=(a:Point,b:Point,c:Point)=>(b[0]-a[0])*(c[1]-a[1])-(b[1]-a[1])*(c[0]-a[0]);
export function fictionalSeaSegment(a:Point,b:Point){if(Math.abs(a[0]-b[0])>180){const shifted=[b[0]+(b[0]<a[0]?360:-360),b[1]];return fictionalSeaSegment(a,shifted);}const x0=Math.min(a[0],b[0]),x1=Math.max(a[0],b[0]),y0=Math.min(a[1],b[1]),y1=Math.max(a[1],b[1]);for(let k=0;k<fictionalRings.length;k++){const box=boxes[k];if(box[0]>x1||box[2]<x0||box[1]>y1||box[3]<y0)continue;const r=fictionalRings[k];if(inside(a,r)||inside(b,r))return false;for(let i=1;i<r.length;i++){const c=r[i-1],d=r[i];if(Math.min(c[0],d[0])>x1||Math.max(c[0],d[0])<x0||Math.min(c[1],d[1])>y1||Math.max(c[1],d[1])<y0)continue;if(cross(a,b,c)*cross(a,b,d)<=0&&cross(c,d,a)*cross(c,d,b)<=0)return false;}}return true;}
