import {nearbyHarbors,harborScenery,type HarborScenery} from '../../lib/harbor-scenery.ts';
import type {GeoPoint} from '../../lib/sea-route.ts';

type Point=[number,number];
type Box={x:number;y:number;w:number;h:number};
type View={point:GeoPoint;project:(p:GeoPoint)=>number[];width:number;height:number;from:number;to:number;landMask:Path2D;onDry:(x:number,y:number)=>boolean;knownPorts?:ReadonlySet<number>;translate?:(text:string)=>string};
const unit=(v:number[]):Point=>{const n=Math.hypot(v[0],v[1])||1;return [v[0]/n,v[1]/n];};
const overlap=(a:Box,b:Box)=>a.x<b.x+b.w+6&&a.x+a.w+6>b.x&&a.y<b.y+b.h+5&&a.y+a.h+5>b.y;

export function createHarborRenderer(onLand:(lon:number,lat:number)=>boolean,atlas:CanvasImageSource&{naturalWidth:number;naturalHeight:number;complete:boolean},onReady?:()=>void) {
 const base=new Image();base.onload=onReady??null;base.src='/images/v28/antarctic-human-base.webp';
 const cache=new Map<number,HarborScenery>();
 let lastPoint:GeoPoint|undefined,candidates:ReturnType<typeof nearbyHarbors>=[];
 return (ctx:CanvasRenderingContext2D,view:View)=>{
  const {point,project,width:w,height:h,from,to,landMask,onDry}=view;
  // Refresh the geographic shortlist only after a meaningful move, not per frame.
  if(!lastPoint||Math.abs(point[0]-lastPoint[0])+Math.abs(point[1]-lastPoint[1])>.2){candidates=nearbyHarbors(point);lastPoint=[...point];}
  const ratio=Math.max(.68,Math.min(1.12,w/850));
  const visible=candidates.filter(p=>!view.knownPorts||view.knownPorts.has(p.id)).map(p=>{
   const rough=project([p.lon,p.lat]);if(rough[0]<-220||rough[0]>w+220||rough[1]<-150||rough[1]>h+220)return null;
   let model=cache.get(p.id);if(!model){model=harborScenery(p,onLand);cache.set(p.id,model);}
   const at=project(model.shore),q=project([model.shore[0]+model.inland[0]*.02,model.shore[1]+model.inland[1]*.02]);
   const normal=unit([q[0]-at[0],q[1]-at[1]]),side=project([model.shore[0]+model.inland[1]*.02,model.shore[1]-model.inland[0]*.02]),tangent=unit([side[0]-at[0],side[1]-at[1]]),size=model.size>=2?Math.min(model.width,w*.18*(model.size===3?1:.91)):model.width*ratio;
   // River cities occupy a bank, leaving the rendered navigable channel open.
   const bank=model.river?48*ratio:0,quay:Point=[at[0]+normal[0]*bank,at[1]+normal[1]*bank];
   // Keep the town's footprint landward even when the camera looks toward a
   // southern bank; a fixed offset would place tall buildings over the channel.
   const height=size*.84,depth=size*.44*Math.abs(normal[0])+height*(normal[1]>0?.78*normal[1]:-.12*normal[1]);
   const center:Point=[quay[0]+normal[0]*depth,quay[1]+normal[1]*depth];
   const box={x:center[0]-size*.5,y:center[1]-height*.86,w:size,h:height};
   // Fit the entire sprite inland, then clip as a final guard on tiny islands.
   const fits=()=>[0,.25,.5,.75,1].every(a=>[0,.5,1].every(b=>onDry(box.x+box.w*a,box.y+box.h*b)));
   for(let step=0;step<36&&!fits();step++){box.x+=normal[0]*4;box.y+=normal[1]*4;}
   if(box.x+box.w< -30||box.x>w+30||box.y+box.h< -30||box.y>h+30)return null;
   return {model,quay,normal,tangent,center,size,box,priority:model.id===to?2:model.id===from?1:0};
  }).filter((v):v is NonNullable<typeof v>=>v!==null).sort((a,b)=>b.priority-a.priority||Math.hypot(a.quay[0]-w*.5,a.quay[1]-h*.5)-Math.hypot(b.quay[0]-w*.5,b.quay[1]-h*.5)).slice(0,12);
  // Draw farther towns first. Town sprites remain upright as geographic terrain turns.
  for(const v of [...visible].sort((a,b)=>a.quay[1]-b.quay[1])){
   const {model,quay,normal,tangent,size,box}=v,span=size*.32;
   const local=(x:number,y:number):Point=>[quay[0]+tangent[0]*x+normal[0]*y,quay[1]+tangent[1]*x+normal[1]*y];
   const polygon=(points:Point[],color:string)=>{ctx.beginPath();points.forEach(([x,y],i)=>i?ctx.lineTo(x,y):ctx.moveTo(x,y));ctx.closePath();ctx.fillStyle=color;ctx.fill();};
   polygon([local(-span,-3),local(span,-3),local(span,7),local(-span,7)],'#525849');
   polygon([local(-span,0),local(span,0),local(span,5),local(-span,5)],'#c1b18b');
   const piers=model.size+1;
   for(let i=0;i<piers;i++){
    const x=piers===1?0:(i/(piers-1)-.5)*span*1.6,length=Math.min(size*.25,(22+model.size*7)*ratio),half=2*ratio;
    polygon([local(x-half,1),local(x+half,1),local(x+half,-length),local(x-half,-length)],'#b19a6d');
    ctx.strokeStyle='#554c3b';ctx.lineWidth=.65;
    for(let y=-3;y>-length;y-=5){const a=local(x-half,y),b=local(x+half,y);ctx.beginPath();ctx.moveTo(...a);ctx.lineTo(...b);ctx.stroke();}
   }
   if(model.id===308&&base.complete&&base.naturalWidth){ctx.save();ctx.clip(landMask,'evenodd');ctx.drawImage(base,box.x,box.y,box.w,box.h);ctx.restore();}else if(atlas.complete&&atlas.naturalWidth){const cw=atlas.naturalWidth/4,ch=atlas.naturalHeight/4;ctx.save();ctx.clip(landMask,'evenodd');ctx.drawImage(atlas,model.size*cw,model.row*ch,cw,ch,box.x,box.y,box.w,box.h);ctx.restore();}
   // The anchorage marker identifies the actual endpoint even for offshore roadsteads.
   if(v.priority){const a=project(model.anchorage);if(a[0]>8&&a[0]<w-8&&a[1]>8&&a[1]<h-10){ctx.beginPath();ctx.ellipse(a[0],a[1],11*ratio,5*ratio,0,0,Math.PI*2);ctx.strokeStyle=v.priority===2?'#ffe0a0':'#b0ded4';ctx.lineWidth=1.5;ctx.stroke();}}
  }
  // Labels are drawn after the ship, stay upright, and avoid the existing HUD.
  return ()=>{
   const occupied:Box[]=[{x:0,y:0,w:Math.min(w-10,350),h:w<600?152:140},{x:w-175,y:0,w:175,h:55},{x:w*.53-55*ratio,y:h*.66-90*ratio,w:110*ratio,h:108*ratio}];
   for(const v of visible){
    const {model,quay,box,priority}=v,font=priority?16:14;
    const t=view.translate??((value:string)=>value);
    const caption=t(`${model.sizeName}${priority===2?' · 목적항':priority===1?' · 출발항':model.river?' · 강변':''}`);
    ctx.font='12px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';const captionWidth=ctx.measureText(caption).width;ctx.font=`600 ${font}px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif`;
    let name=t(model.name);const maxWidth=Math.min(w-32,310);
    while(ctx.measureText(name).width>maxWidth-20&&name.length>2)name=name.slice(0,-2)+'…';
    const labelWidth=Math.min(maxWidth,Math.max(104,captionWidth+20,ctx.measureText(name).width+20)),labelHeight=44;
    const starts=[[quay[0]-labelWidth/2,box.y-49],[quay[0]-labelWidth/2,box.y+box.h+8],[box.x+box.w+8,quay[1]-22],[box.x-labelWidth-8,quay[1]-22],[quay[0]-labelWidth/2,h-67]];
    let place:Box|undefined;
    for(const [x,y] of starts){const b={x:Math.max(8,Math.min(w-labelWidth-8,x)),y:Math.max(58,Math.min(h-labelHeight-26,y)),w:labelWidth,h:labelHeight};if(!occupied.some(o=>overlap(b,o))){place=b;break;}}
    // Route endpoints retain their names even in a very crowded narrow viewport.
    if(!place&&priority)place={x:Math.max(8,Math.min(w-labelWidth-8,quay[0]-labelWidth/2)),y:h-labelHeight-27-(priority===1?49:0),w:labelWidth,h:labelHeight};
    if(!place)continue;occupied.push(place);
    ctx.beginPath();ctx.moveTo(quay[0],quay[1]);ctx.lineTo(place.x+place.w*.5,place.y+place.h*.5);ctx.strokeStyle=priority?'#dcca96aa':'#a6c7b37a';ctx.lineWidth=1;ctx.stroke();
    ctx.fillStyle='#092731ed';ctx.strokeStyle=priority?'#d9bb7e':'#6c958a';ctx.lineWidth=1;ctx.beginPath();ctx.roundRect(place.x,place.y,place.w,place.h,5);ctx.fill();ctx.stroke();
    ctx.textAlign='center';ctx.font=`600 ${font}px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif`;ctx.fillStyle=priority?'#ffe6ad':'#f2f3dd';ctx.fillText(name,place.x+place.w/2,place.y+18);
    ctx.font='12px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';ctx.fillStyle='#b9d3c9';ctx.fillText(caption,place.x+place.w/2,place.y+35);ctx.textAlign='start';
   }
  };
 };
}
