import {onFictionalLand,fictionalSeaSegment} from './fictional-coasts.ts';
import {shortenSeaPath} from './sea-visibility.ts';
import graph from './ocean-graph.json' with {type:'json'};
import {ports,activePorts} from './world.ts';
import {overlandAccess} from './place-names.ts';
import {waterways} from './waterways.ts';
export type GeoPoint=[number,number];
export const SEA_ROUTE_VERSION=7;
export function geoKm(a:GeoPoint,b:GeoPoint){const d=Math.PI/180,h=Math.sin((b[1]-a[1])*d/2)**2+Math.cos(a[1]*d)*Math.cos(b[1]*d)*Math.sin((b[0]-a[0])*d/2)**2;return 6371*2*Math.asin(Math.sqrt(Math.min(1,h)));}
const nodes=(graph.nodes as GeoPoint[]).slice();
// All graph edges were checked offline against unsimplified Natural Earth land.
// A* searches the certified mesh; conservative coastline visibility shortens its sea runs.
type Edge={to:number;km:number;waterway?:string;points?:GeoPoint[];canal?:boolean};
const extras=new Map<number,Edge[]>(),riverAnchors=new Map<number,number>();
function nearest(p:GeoPoint){let best=0,d=Infinity;for(let i=0;i<graph.nodes.length;i++){if(onFictionalLand(nodes[i][0],nodes[i][1]))continue;const next=geoKm(p,nodes[i]);if(next<d){d=next;best=i;}}return best;}
function connection(a:number,b:number,points:GeoPoint[],waterway:string,canal:boolean){const km=points.slice(1).reduce((sum,p,i)=>sum+geoKm(points[i],p),0);extras.set(a,[...(extras.get(a)||[]),{to:b,km,waterway,points,canal}]);extras.set(b,[...(extras.get(b)||[]),{to:a,km,waterway,points:[...points].reverse(),canal}]);}
const riverNodes=new Map<string,number>();
function riverNode(p:GeoPoint){const key=p.join(',');let id=riverNodes.get(key);if(id===undefined){id=nodes.length;nodes.push(p);riverNodes.set(key,id);}return id;}
for(const w of waterways){if(w.port){const port=activePorts.find(p=>p.name===w.port);if(!port)continue;w.points[0]=[port.lon,port.lat];const points:GeoPoint[]=[[port.lon,port.lat],...w.points.slice(1)];let last=riverNode(points[0]);riverAnchors.set(port.id,last);for(const p of points.slice(1)){const id=riverNode(p);if(id!==last)connection(last,id,[nodes[last],p],w.id,false);last=id;}const end=nearest(points.at(-1)!);connection(last,end,[nodes[last],nodes[end]],w.id,false);}else if(w.ends){const ps=w.ends.map(name=>activePorts.find(p=>p.name===name)!);const a=graph.ports[ps[0].id]??nearest(w.points[0]),b=graph.ports[ps[1].id]??nearest(w.points.at(-1)!);connection(a,b,[nodes[a],...w.points,nodes[b]],w.id,true);}}
for(const [name,access] of Object.entries(overlandAccess)){const city=activePorts.find(p=>p.name===name),harbor=activePorts.find(p=>p.name===access.harbor);if(city&&harbor)riverAnchors.set(city.id,nearest([harbor.lon,harbor.lat]));}
let links:{offset:Uint32Array;to:Uint32Array;km:Float64Array}|undefined;
function adjacency(){if(!links){const islandSafeEdges:number[]=[];for(let i=0;i<graph.edges.length;i+=2)if(fictionalSeaSegment(nodes[graph.edges[i]],nodes[graph.edges[i+1]]))islandSafeEdges.push(graph.edges[i],graph.edges[i+1]);const offset=new Uint32Array(nodes.length+1);for(const id of islandSafeEdges)offset[id+1]++;for(let i=1;i<offset.length;i++)offset[i]+=offset[i-1];const cursor=offset.slice(),to=new Uint32Array(islandSafeEdges.length),km=new Float64Array(islandSafeEdges.length);for(let i=0;i<islandSafeEdges.length;i+=2){const a=islandSafeEdges[i],b=islandSafeEdges[i+1],d=geoKm(nodes[a],nodes[b]),ia=cursor[a]++,ib=cursor[b]++;to[ia]=b;km[ia]=d;to[ib]=a;km[ib]=d;}links={offset,to,km};}return links;}
class Queue{
 items:{id:number;f:number}[]=[];
 push(id:number,f:number){const v={id,f};let i=this.items.length;this.items.push(v);while(i>0){const p=(i-1)>>1;if(this.items[p].f<=f)break;this.items[i]=this.items[p];i=p;}this.items[i]=v;}
 pop(){const root=this.items[0],tail=this.items.pop()!;if(this.items.length){let i=0;while(i*2+1<this.items.length){let j=i*2+1;if(j+1<this.items.length&&this.items[j+1].f<this.items[j].f)j++;if(this.items[j].f>=tail.f)break;this.items[i]=this.items[j];i=j;}this.items[i]=tail;}return root;}
}
const coordinates=new Map(activePorts.map(p=>[`${p.lon},${p.lat}`,p.id]));
const additionalAnchors=new Map<number,number>();
const nodeCoordinates=new Map(nodes.map((p,i)=>[p.join(','),i]));
function anchor(p:GeoPoint){const port=coordinates.get(`${p[0]},${p[1]}`);if(port!==undefined){const known=riverAnchors.get(port)??graph.ports[ports[port].anchorSourceId]??additionalAnchors.get(port);if(known!==undefined)return known;const id=nearest(p);additionalAnchors.set(port,id);return id;}return nodeCoordinates.get(p.join(','))??nearest(p);}
export const portAnchorage=(id:number)=>nodes[anchor([ports[id].lon,ports[id].lat])];
export const portApproachKm=(id:number)=>riverAnchors.has(id)?0:graph.approachKm[ports[id].anchorSourceId]??geoKm([ports[id].lon,ports[id].lat],portAnchorage(id));
type SeaRoute={points:GeoPoint[];km:number;canals:string[]};
const cache=new Map<string,SeaRoute>();
export function oceanRoute(a:GeoPoint,b:GeoPoint,allowCanals=false):SeaRoute{
 const from=anchor(a),to=anchor(b),key=`${from}:${to}:${allowCanals}`,cached=cache.get(key);if(cached)return {canals:[...cached.canals],km:cached.km,points:cached.points.map(p=>[...p] as GeoPoint)};
 const distance=new Float64Array(nodes.length).fill(Infinity),previous=new Int32Array(nodes.length).fill(-1),closed=new Uint8Array(nodes.length),queue=new Queue(),edges=adjacency();distance[from]=0;queue.push(from,geoKm(nodes[from],nodes[to]));
 while(queue.items.length){const {id}=queue.pop();if(closed[id])continue;if(id===to)break;closed[id]=1;for(let e=edges.offset[id];e<edges.offset[id+1];e++){const next=edges.to[e];if(closed[next])continue;const d=distance[id]+edges.km[e];if(d<distance[next]){distance[next]=d;previous[next]=id;queue.push(next,d+geoKm(nodes[next],nodes[to]));}}for(const edge of extras.get(id)||[]){if(edge.canal&&!allowCanals||closed[edge.to])continue;const d=distance[id]+edge.km;if(d<distance[edge.to]){distance[edge.to]=d;previous[edge.to]=id;queue.push(edge.to,d+geoKm(nodes[edge.to],nodes[to]));}}}
 if(!Number.isFinite(distance[to]))throw Error('연결된 해상 항로를 찾지 못했습니다. 다른 항구를 선택하세요.');
 const ids=[to];while(ids[ids.length-1]!==from){const prev=previous[ids[ids.length-1]];if(prev<0)throw Error('해상 항로를 복원하지 못했습니다.');ids.push(prev);}ids.reverse();if(ids.length===1)ids.push(from);
 const points:GeoPoint[]=[[...nodes[from]]],canals:string[]=[];let sea:GeoPoint[]=[[...nodes[from]]];
 const flush=()=>{points.push(...shortenSeaPath(sea,geoKm).slice(1));sea=[points.at(-1)!];};
 for(let i=1;i<ids.length;i++){const edge=extras.get(ids[i-1])?.find(e=>e.to===ids[i]&&(!e.canal||allowCanals));if(edge?.points){flush();points.push(...edge.points.slice(1));sea=[points.at(-1)!];if(edge.canal&&edge.waterway&&!canals.includes(edge.waterway))canals.push(edge.waterway);}else sea.push([...nodes[ids[i]]]);}flush();
 if(points.length===1)points.push([...points[0]]);
 const result={points,canals,km:Math.round(points.slice(1).reduce((n,p,i)=>n+geoKm(points[i],p),0))};if(cache.size>=128)cache.delete(cache.keys().next().value!);cache.set(key,result);return {canals:[...result.canals],km:result.km,points:result.points.map(p=>[...p] as GeoPoint)};
}
const metrics=new WeakMap<GeoPoint[],{lengths:number[];total:number}>();
export function positionOnRoute(points:GeoPoint[],fraction:number):GeoPoint{if(points.length<2)return points[0]||[0,0];if(fraction<=0)return points[0];if(fraction>=1)return points.at(-1)!;let m=metrics.get(points);if(!m){const lengths=points.slice(1).map((p,i)=>geoKm(points[i],p));m={lengths,total:lengths.reduce((a,b)=>a+b,0)};metrics.set(points,m);}let remain=m.total*Math.max(0,Math.min(1,fraction));for(let i=0;i<m.lengths.length;i++){if(remain<=m.lengths[i]||i===m.lengths.length-1){const a=points[i],b=points[i+1],f=m.lengths[i]?Math.min(1,remain/m.lengths[i]):1;let dx=b[0]-a[0];if(dx>180)dx-=360;if(dx< -180)dx+=360;let lon=a[0]+dx*f;if(lon>180)lon-=360;if(lon< -180)lon+=360;return [lon,a[1]+(b[1]-a[1])*f];}remain-=m.lengths[i];}return points.at(-1)!;}
export function routePath(points:GeoPoint[]){let d='';points.forEach((p,i)=>{const x=(p[0]+180)/360*1000,y=(90-p[1])/180*500;d+=(i===0||Math.abs(p[0]-points[i-1][0])>180?'M':'L')+x.toFixed(3)+','+y.toFixed(3);});return d;}

// Return to either end of the current certified sea segment before joining a new
// route. Never snap the moving ship to a nearby node across a headland or riverbank.
export function redirectSeaRoute(points:GeoPoint[],fraction:number,to:GeoPoint,allowCanals:boolean):SeaRoute{
 const current=positionOnRoute(points,fraction),lengths=points.slice(1).map((p,i)=>geoKm(points[i],p));
 let remaining=lengths.reduce((a,b)=>a+b,0)*Math.max(0,Math.min(1,fraction)),segment=0;
 while(segment<lengths.length-1&&remaining>lengths[segment])remaining-=lengths[segment++];
 const candidates:SeaRoute[]=[];
 for(const direction of [-1,1]){
  let index=direction<0?segment:segment+1;const prefix:GeoPoint[]=[current];
  // Canal polylines can contain points between graph nodes; follow them exactly.
  while(index>=0&&index<points.length){const p=points[index];prefix.push(p);if(nodeCoordinates.has(p.join(','))){const tail=oceanRoute(p,to,allowCanals),path=[...prefix,...tail.points.slice(1)];candidates.push({points:path,canals:tail.canals,km:Math.round(path.slice(1).reduce((sum,p,i)=>sum+geoKm(path[i],p),0))});break;}index+=direction;}
 }
 if(!candidates.length)throw Error('현재 수로에서 연결 가능한 항구를 찾지 못했습니다.');
 return candidates.sort((a,b)=>a.km-b.km)[0];
}
