import land from '../../lib/land-paths.json' with {type:'json'};
import {onFictionalLand} from '../../lib/fictional-coasts.ts';
import {TERRAIN_ATLAS} from '../../lib/terrain.ts';
import {waterways} from '../../lib/waterways.ts';
import {routePath,type GeoPoint} from '../../lib/sea-route.ts';
import {quarterSailingProjection,wrapLongitude} from '../../lib/sailing-view.ts';
import {QUARTER_X,QUARTER_Y} from '../../lib/quarter-view.ts';
import {harborAtlas} from '../../lib/harbor-scenery.ts';
import {createHarborRenderer} from './harbor-scenery.ts';
import {coastlineInView} from '../../lib/sailing-coasts.ts';

type ChartInput={center:GeoPoint;width:number;height:number;from:number;to:number;knownPorts:ReadonlySet<number>;translate?:(text:string)=>string};
// A bounded overscan image pans with the ship. Coastline clipping, biome
// sampling, port fitting and label layout only run when this image is rebuilt.
export function createSailingChart(invalidate:()=>void){
 const sheet=document.createElement('canvas'),ctx=sheet.getContext('2d')!;
 const coast=new Path2D(land.join(''));
 // This atlas already includes Haerang, Yuldo and all three ancient islands.
 const mask=document.createElement('canvas');mask.width=1000;mask.height=500;const probe=mask.getContext('2d')!;probe.fill(coast,'evenodd');
 const pixels=probe.getImageData(0,0,1000,500).data;mask.width=mask.height=1;
 const onLand=(lon:number,lat:number)=>{lon=wrapLongitude(lon);return onFictionalLand(lon,lat)||pixels[(Math.max(0,Math.min(499,Math.floor((90-lat)/.36)))*1000+Math.floor((lon+180)/.36))*4+3]>200;};
 const riverPaths=waterways.map(r=>new Path2D(routePath(r.points)));
 let disposed=false,dirty=true,previous:ChartInput|undefined,projection:ReturnType<typeof quarterSailingProjection>|undefined;
 const ready=()=>{if(disposed)return;dirty=true;invalidate();};
 // A lost or purged backing store (mobile browsers in the background) would
 // leave the land blank until the next rebuild; redraw it at once instead.
 const shown=()=>{if(!document.hidden)ready();};
 sheet.addEventListener('contextlost',ready);sheet.addEventListener('contextrestored',ready);document.addEventListener('visibilitychange',shown);
 const towns=new Image();towns.onload=ready;towns.src=harborAtlas;
 const drawHarbors=createHarborRenderer(onLand,towns,ready);
 const terrain=new Image();terrain.onload=ready;terrain.src=TERRAIN_ATLAS;
 const margin=112;
 function rebuild(input:ChartInput){
  previous={...input,center:[...input.center]};projection=quarterSailingProjection(input.center,input.width,input.height);
  const {width,height,center,from,to,knownPorts}=input,{scale,longitudeScale}=projection;
  sheet.width=Math.ceil(width+margin*2);sheet.height=Math.ceil(height+margin*2);ctx.clearRect(0,0,sheet.width,sheet.height);
  ctx.save();ctx.translate(margin,margin);
  const project=(p:GeoPoint)=>projection!.project(p),landMask=new Path2D();
  const wx=(center[0]+180)/.36,wy=(90-center[1])/.36,sx=scale*.36*longitudeScale,sy=scale*.36;
  const corners=[[-margin-8,-margin-8],[width+margin+8,-margin-8],[width+margin+8,height+margin+8],[-margin-8,height+margin+8]].map(([x,y])=>projection!.unproject(x,y));
  const west=Math.min(...corners.map(p=>p[0])),east=Math.max(...corners.map(p=>p[0])),south=Math.max(-90,Math.min(...corners.map(p=>p[1]))),north=Math.min(90,Math.max(...corners.map(p=>p[1])));
  for(const ring of coastlineInView({left:(west+180)/.36,right:(east+180)/.36,top:(90-north)/.36,bottom:(90-south)/.36})){
   ring.forEach(([x,y],i)=>{const [px,py]=project([x*.36-180,90-y*.36]);if(i)landMask.lineTo(px,py);else landMask.moveTo(px,py);});landMask.closePath();
  }
  // Bright shallows and a firm coast edge replace the old fog-like relief.
  ctx.strokeStyle='#6eb0a3';ctx.lineWidth=11;ctx.stroke(landMask);ctx.strokeStyle='#acd0ad';ctx.lineWidth=5;ctx.stroke(landMask);
  ctx.fillStyle='#84945d';ctx.fill(landMask,'evenodd');
  ctx.save();ctx.clip(landMask,'evenodd');
  if(terrain.complete&&terrain.naturalWidth){
   ctx.save();ctx.translate(width*.5,height*.63);ctx.transform(QUARTER_X*sx,QUARTER_Y*sx,-QUARTER_X*sy,QUARTER_Y*sy,0,0);ctx.translate(-wx,-wy);
   ctx.imageSmoothingEnabled=true;ctx.imageSmoothingQuality='high';
   for(const wrap of [-1000,0,1000])ctx.drawImage(terrain,wrap,0,1000,500);
   ctx.restore();
  }
  ctx.restore();ctx.strokeStyle='#e0d4a0';ctx.lineWidth=1.4;ctx.stroke(landMask);
  ctx.save();ctx.translate(width*.5,height*.63);ctx.transform(QUARTER_X*sx,QUARTER_Y*sx,-QUARTER_X*sy,QUARTER_Y*sy,0,0);ctx.translate(-wx,-wy);ctx.lineCap='round';ctx.lineJoin='round';
  for(const wrap of [-1000,0,1000]){ctx.save();ctx.translate(wrap,0);for(const path of riverPaths){ctx.strokeStyle='#94b9a0';ctx.lineWidth=18/sy;ctx.stroke(path);ctx.strokeStyle='#2a6575';ctx.lineWidth=13/sy;ctx.stroke(path);}ctx.restore();}ctx.restore();
  const riverSegments=waterways.flatMap(r=>r.points.slice(1).map((p,i)=>[project(r.points[i]),project(p)]));
  const onDry=(x:number,y:number)=>onLand(...projection!.unproject(x,y))&&!riverSegments.some(([a,b])=>{const dx=b[0]-a[0],dy=b[1]-a[1],f=Math.max(0,Math.min(1,((x-a[0])*dx+(y-a[1])*dy)/(dx*dx+dy*dy||1)));return Math.hypot(x-a[0]-f*dx,y-a[1]-f*dy)<10;});
  drawHarbors(ctx,{point:center,project,width,height,scale,from,to,landMask,onDry,knownPorts,translate:input.translate})();
  ctx.restore();dirty=false;
 }
 return {
  prepare(input:ChartInput){
   let offset=projection?.project(input.center);
   if(!previous||dirty||previous.width!==input.width||previous.height!==input.height||previous.from!==input.from||previous.to!==input.to||previous.knownPorts!==input.knownPorts||previous.translate!==input.translate||!offset||Math.abs(offset[0]-input.width*.5)>margin*.65||Math.abs(offset[1]-input.height*.63)>margin*.65){rebuild(input);offset=projection!.project(input.center);}
   // Keep the cached projection until the next rebuild, avoiding scale jitter.
   const x=input.width*.5-offset![0],y=input.height*.63-offset![1];
   return {scale:projection!.scale,longitudeScale:projection!.longitudeScale,draw:(target:CanvasRenderingContext2D)=>target.drawImage(sheet,x-margin,y-margin),project:(p:GeoPoint):GeoPoint=>{const q=projection!.project(p);return [q[0]+x,q[1]+y];}};
  },
  dispose(){disposed=true;towns.onload=null;terrain.onload=null;sheet.removeEventListener('contextlost',ready);sheet.removeEventListener('contextrestored',ready);document.removeEventListener('visibilitychange',shown);sheet.width=sheet.height=1;}
 };
}
