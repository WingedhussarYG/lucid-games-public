import {systems as legacySystems} from './cosmos';

export type MapPoint={x:number;y:number};
type MapSystem=MapPoint&{id:number};
export type TerritoryPiece={system:number;owner:number;polygon:MapPoint[]};
export type TerritoryRegion={owner:number;path:string;border:string;pieces:TerritoryPiece[];labels:{x:number;y:number;width:number;size:number;area:number}[]};
const EPS=1e-6;
const pointKey=(p:MapPoint)=>`${p.x.toFixed(3)},${p.y.toFixed(3)}`;
const path=(polygon:MapPoint[])=>'M'+polygon.map(pointKey).join('L')+'Z';

// Voronoi half-planes keep neutral space neutral and prevent claims from crossing
// a nearer star. Bound each cell by the current stellar footprint as well:
// an unbounded outer Voronoi cell must not claim the empty galaxy canvas.
function clip(polygon:MapPoint[],nx:number,ny:number,limit:number){
 const result:MapPoint[]=[];
 for(let i=0;i<polygon.length;i++){
  const a=polygon[i],b=polygon[(i+1)%polygon.length],da=nx*a.x+ny*a.y-limit,db=nx*b.x+ny*b.y-limit;
  if(da<=EPS)result.push(a);
  if((da<=EPS)!==(db<=EPS)){const t=da/(da-db);result.push({x:a.x+(b.x-a.x)*t,y:a.y+(b.y-a.y)*t});}
 }
 return result;
}
export const territoryGeometryKey=(systems:readonly MapSystem[])=>JSON.stringify(systems.map(({id,x,y})=>[id,x,y]));
const layouts=new Map<string,{radius:number;cells:MapPoint[][]}>();
function layoutFor(systems:readonly MapSystem[]){
 const key=territoryGeometryKey(systems),cached=layouts.get(key);if(cached)return cached;
 // A common, density-scaled radius makes the union of bounded Voronoi cells
 // follow the actual stars, including thin discs, spiral gaps and ring holes.
 // Using one radius preserves shared borders wherever neighbouring cells meet.
 const nearest=systems.map(st=>Math.min(...systems.filter(other=>other.id!==st.id).map(other=>Math.hypot(other.x-st.x,other.y-st.y)))).filter(Number.isFinite).sort((a,b)=>a-b);
 const mid=Math.floor(nearest.length/2),spacing=nearest.length?(nearest[mid]+nearest[Math.floor((nearest.length-1)/2)])/2:40;
 const radius=Math.min(72,Math.max(18,spacing*1.4));
 const cells=systems.map(st=>{
  let polygon=Array.from({length:40},(_,i)=>({x:st.x+radius*Math.cos(i*Math.PI/20),y:st.y+radius*Math.sin(i*Math.PI/20)}));
  // These are viewport edges, not a preselected galaxy shape.
  for(const [nx,ny,limit] of [[-1,0,0],[1,0,1000],[0,-1,0],[0,1,730]])polygon=clip(polygon,nx,ny,limit);
  return systems.reduce((cell,other)=>other.id===st.id?cell:clip(cell,other.x-st.x,other.y-st.y,(other.x**2+other.y**2-st.x**2-st.y**2)/2),polygon);
 });
 const layout={radius,cells};layouts.set(key,layout);if(layouts.size>8)layouts.delete(layouts.keys().next().value!);return layout;
}
export const systemCells=layoutFor(legacySystems).cells;
export function polygonArea(polygon:MapPoint[]){return Math.abs(polygon.reduce((sum,p,i)=>{const q=polygon[(i+1)%polygon.length];return sum+p.x*q.y-q.x*p.y;},0)/2);}
function centroid(polygon:MapPoint[]){
 let area=0,x=0,y=0;
 polygon.forEach((p,i)=>{const q=polygon[(i+1)%polygon.length],a=p.x*q.y-q.x*p.y;area+=a;x+=(p.x+q.x)*a;y+=(p.y+q.y)*a;});
 return {x:x/(3*area),y:y/(3*area)};
}
function contains(polygon:MapPoint[],p:MapPoint){
 let inside=false;
 for(let i=0,j=polygon.length-1;i<polygon.length;j=i++){
  const a=polygon[i],b=polygon[j];
  if((a.y>p.y)!==(b.y>p.y)&&p.x<(b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x)inside=!inside;
 }
 return inside;
}
const edgeDistance=(p:MapPoint,a:MapPoint,b:MapPoint)=>{
 const dx=b.x-a.x,dy=b.y-a.y,t=Math.max(0,Math.min(1,((p.x-a.x)*dx+(p.y-a.y)*dy)/(dx*dx+dy*dy||1)));
 return Math.hypot(p.x-a.x-t*dx,p.y-a.y-t*dy);
};
function makeRegion(owner:number,pieces:TerritoryPiece[],systems:readonly MapSystem[]):TerritoryRegion{
 const vertices=pieces.flatMap(p=>p.polygon),parent=pieces.map((_,i)=>i);
 const root=(i:number):number=>parent[i]===i?i:(parent[i]=root(parent[i]));
 const edges=new Map<string,{a:MapPoint;b:MapPoint;piece:number;count:number}>();
 // Split shared edges at T junctions (mixed-ownership systems) before removing
 // internal borders. Separate enclaves remain separate connected components.
 pieces.forEach((piece,index)=>piece.polygon.forEach((a,i)=>{
  const b=piece.polygon[(i+1)%piece.polygon.length],dx=b.x-a.x,dy=b.y-a.y,len=dx*dx+dy*dy;
  if(len<EPS)return;
  const cuts=[0,1,...vertices.filter(v=>edgeDistance(v,a,b)<.0001).map(v=>((v.x-a.x)*dx+(v.y-a.y)*dy)/len)].map(t=>Math.max(0,Math.min(1,t))).sort((a,b)=>a-b).filter((t,i,list)=>i===0||t-list[i-1]>EPS);
  for(let n=1;n<cuts.length;n++){
   const u={x:a.x+dx*cuts[n-1],y:a.y+dy*cuts[n-1]},v={x:a.x+dx*cuts[n],y:a.y+dy*cuts[n]},key=[pointKey(u),pointKey(v)].sort().join('|');
   const prior=edges.get(key);
   if(prior){prior.count++;parent[root(index)]=root(prior.piece);}else edges.set(key,{a:u,b:v,piece:index,count:1});
  }
 }));
 const borderEdges=[...edges.values()].filter(e=>e.count===1),groups=new Map<number,TerritoryPiece[]>();
 pieces.forEach((piece,i)=>{const id=root(i);groups.set(id,[...(groups.get(id)||[]),piece]);});
 const labels=[...groups.entries()].map(([id,group])=>{
  const area=group.reduce((sum,p)=>sum+polygonArea(p.polygon),0),points=group.flatMap(p=>p.polygon),xs=points.map(p=>p.x),ys=points.map(p=>p.y);
  const left=Math.min(...xs),right=Math.max(...xs),top=Math.min(...ys),bottom=Math.max(...ys),borders=borderEdges.filter(e=>root(e.piece)===id);
  const candidates=[...group.map(p=>centroid(p.polygon)),...Array.from({length:169},(_,i)=>({x:left+(right-left)*(i%13+.5)/13,y:top+(bottom-top)*(Math.floor(i/13)+.5)/13}))];
  const stars=[...new Set(group.map(p=>p.system))].map(i=>systems[i]);
  const ranked=candidates.filter(p=>group.some(g=>contains(g.polygon,p))).map(p=>({p,clearance:Math.min(...borders.map(e=>edgeDistance(p,e.a,e.b)),...stars.map(st=>Math.hypot(st.x-p.x,st.y-p.y)*1.15))})).sort((a,b)=>b.clearance-a.clearance);
  const p=ranked[0]?.p||centroid(group[0].polygon);
  return {...p,area,width:Math.min(190,Math.max(64,(right-left)*.86)),size:Math.min(25,Math.max(15,Math.sqrt(area)*.16))};
 }).sort((a,b)=>b.area-a.area).filter((label,i)=>i===0||label.area>2800);
 return {owner,pieces,path:pieces.map(p=>path(p.polygon)).join(''),border:borderEdges.map(e=>`M${pointKey(e.a)}L${pointKey(e.b)}`).join(''),labels};
}
export function buildTerritories(planetOwners:readonly number[],systems:readonly MapSystem[]=legacySystems){const {radius,cells:systemCells}=layoutFor(systems);
 const pieces:TerritoryPiece[]=[],ownersBySystem=systems.map(st=>[...new Set(planetOwners.slice(st.id*3,st.id*3+3).filter(owner=>owner>=0))]);
 const systemOwners=ownersBySystem.map((owners,i)=>owners.slice().sort((a,b)=>planetOwners.slice(i*3,i*3+3).filter(o=>o===b).length-planetOwners.slice(i*3,i*3+3).filter(o=>o===a).length||a-b)[0]??-1);
 systems.forEach((st,i)=>{
  const owners=ownersBySystem[i],polygon=systemCells[i];
  if(owners.length===1&&polygon.length>=3&&polygonArea(polygon)>EPS)pieces.push({system:i,owner:owners[0],polygon});
  else if(owners.length>1)for(let n=0;n<3;n++){
   const owner=planetOwners[i*3+n];if(owner<0)continue;
   const a=-Math.PI/2+n*2*Math.PI/3,b=a+2*Math.PI/3;
   const first=clip(polygon,Math.sin(a),-Math.cos(a),Math.sin(a)*st.x-Math.cos(a)*st.y);
   const wedge=clip(first,-Math.sin(b),Math.cos(b),-Math.sin(b)*st.x+Math.cos(b)*st.y);
   if(wedge.length>=3&&polygonArea(wedge)>EPS)pieces.push({system:i,owner,polygon:wedge});
  }
 });
 const owners=[...new Set(pieces.map(p=>p.owner))];
 return {radius,systemOwners,ownersBySystem,regions:owners.map(owner=>makeRegion(owner,pieces.filter(p=>p.owner===owner),systems))};
}
export function territoryNameLines(name:string){
 if(name.length<=8)return [name];
 const mid=Math.ceil(name.length/2),breaks=[...name.matchAll(/ /g)].map(m=>m.index!).filter(i=>i>2&&i<name.length-3);
 const split=breaks.sort((a,b)=>Math.abs(a-mid)-Math.abs(b-mid))[0]??mid;
 return [name.slice(0,split).trim(),name.slice(split).trim()];
}
