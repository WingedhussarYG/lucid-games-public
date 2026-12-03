import {activePorts} from './world.ts';
import {citySize,citySizeNames,cultureOf} from './port-culture.ts';
import {dualName} from './place-names.ts';
import {portAnchorage,type GeoPoint} from './sea-route.ts';
import {waterways} from './waterways.ts';

export const harborWidths=[90,70,96,105] as const;
export const harborAtlas='/images/harbors/sailing-towns.webp';
const wrap=(n:number)=>(n+540)%360-180;
export const nearbyHarbors=(point:GeoPoint)=>activePorts.filter(p=>Math.abs(p.lat-point[1])<5&&Math.abs(wrap(p.lon-point[0]))*Math.max(.25,Math.cos(point[1]*Math.PI/180))<6);
type Port=typeof activePorts[number];
export function harborStyle(p:Port){const culture=cultureOf(p);return [8,9,10].includes(culture)?2:[4,5].includes(culture)?1:[6,7].includes(culture)||p.region==='오세아니아'?3:0;}
export type HarborScenery={id:number;name:string;size:number;sizeName:string;row:number;width:number;shore:GeoPoint;inland:GeoPoint;anchorage:GeoPoint;river:boolean};

// Resolve once per visible port. Navigation, saved coordinates and route endpoints
// are untouched; only the town's illustrated footprint sits just inland of a quay.
export function harborScenery(p:Port,onLand:(lon:number,lat:number)=>boolean):HarborScenery {
 const size=citySize(p),anchorage=portAnchorage(p.id),river=waterways.find(w=>w.port===p.name);
 const latFactor=Math.max(.25,Math.cos(p.lat*Math.PI/180));
 let shore:GeoPoint=[p.lon,p.lat],inland:GeoPoint=[0,1];
 if(river){
  const a=river.points[0],b=river.points[1],dx=wrap(b[0]-a[0])*latFactor,dy=b[1]-a[1],length=Math.hypot(dx,dy)||1;
  // Use the bank on the far side of an upstream arrival. The town then stays
  // visible above the channel instead of falling beneath the voyage viewport.
  inland=[dy/length/latFactor,-dx/length];
 }else{
  // Search a small, bounded neighbourhood using the same coast mask as the scene.
  let best=Infinity;
  for(let radius=0;radius<=.72;radius+=.06)for(let k=0;k<24;k++){
   const angle=k*Math.PI/12,q:GeoPoint=[wrap(p.lon+Math.cos(angle)*radius/latFactor),p.lat+Math.sin(angle)*radius];
   if(!onLand(q[0],q[1]))continue;
   const score=Math.hypot(wrap(q[0]-anchorage[0])*latFactor,q[1]-anchorage[1])+radius*.4;
   if(score<best){best=score;shore=q;}
  }
  const dx=wrap(shore[0]-anchorage[0])*latFactor,dy=shore[1]-anchorage[1],length=Math.hypot(dx,dy);
  if(length>.015)inland=[dx/length/latFactor,dy/length];
  else {
   let x=0,y=0;
   for(let k=0;k<24;k++){const a=k*Math.PI/12;if(onLand(wrap(shore[0]+Math.cos(a)*.18/latFactor),shore[1]+Math.sin(a)*.18)){x+=Math.cos(a);y+=Math.sin(a);}}
   const n=Math.hypot(x,y);inland=n>1e-3?[x/n/latFactor,y/n]:[0,1];
  }
 }
 return {id:p.id,name:dualName(p),size,sizeName:citySizeNames[size],row:harborStyle(p),width:harborWidths[size],shore,inland,anchorage,river:!!river};
}
