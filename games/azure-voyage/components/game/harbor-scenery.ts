import {nearbyHarbors,harborScenery,type HarborScenery} from '../../lib/harbor-scenery.ts';
import type {GeoPoint} from '../../lib/sea-route.ts';

type Point=[number,number];
type Box={x:number;y:number;w:number;h:number};
type View={point:GeoPoint;project:(p:GeoPoint)=>number[];width:number;height:number;scale?:number;from:number;to:number;landMask:Path2D;onDry:(x:number,y:number)=>boolean;knownPorts?:ReadonlySet<number>;translate?:(text:string)=>string};
// Opaque samples of one illustration cell in 0..1 cell units. `front` is the
// waterfront band (quay wall and piers), `body` the town that must stand on land.
type Footprint={body:Point[];front:Point[];bounds:Box;anchor:Point};
const FONT='Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';
const unit=(v:number[]):Point=>{const n=Math.hypot(v[0],v[1])||1;return [v[0]/n,v[1]/n];};
const overlap=(a:Box,b:Box)=>a.x<b.x+b.w+6&&a.x+a.w+6>b.x&&a.y<b.y+b.h+5&&a.y+a.h+5>b.y;
const shared=(a:Box,b:Box)=>Math.max(0,Math.min(a.x+a.w,b.x+b.w)-Math.max(a.x,b.x))*Math.max(0,Math.min(a.y+a.h,b.y+b.h)-Math.max(a.y,b.y));
// Used only if the atlas pixels cannot be read: the central-city cell layout.
const FALLBACK:Footprint={body:[.2,.35,.5,.65,.8].flatMap(x=>[.2,.32,.44,.56].map(y=>[x,y] as Point)),front:[[.12,.78],[.28,.8],[.45,.78],[.62,.72]],bounds:{x:.06,y:.08,w:.88,h:.78},anchor:[.36,.66]};
const GRID=20;
function footprint(image:CanvasImageSource,sx:number,sy:number,sw:number,sh:number):Footprint{
 try{
  const c=document.createElement('canvas');c.width=c.height=GRID;const g=c.getContext('2d',{willReadFrequently:true})!;
  g.imageSmoothingEnabled=true;g.imageSmoothingQuality='high';g.drawImage(image,sx,sy,sw,sh,0,0,GRID,GRID);
  const a=g.getImageData(0,0,GRID,GRID).data;c.width=c.height=1;
  const solid:Point[]=[];let x0=1,y0=1,x1=0,y1=0;
  for(let y=0;y<GRID;y++)for(let x=0;x<GRID;x++){const v=a[(y*GRID+x)*4+3];if(v>24){x0=Math.min(x0,x/GRID);y0=Math.min(y0,y/GRID);x1=Math.max(x1,(x+1)/GRID);y1=Math.max(y1,(y+1)/GRID);}if(v>110)solid.push([(x+.5)/GRID,(y+.5)/GRID]);}
  if(solid.length<8)return FALLBACK;
  // Every town is drawn as a raised block whose lowest fifth is the waterfront.
  const cut=y1-(y1-y0)*.22,front=solid.filter(p=>p[1]>=cut),body=solid.filter(p=>p[1]<cut);
  if(!front.length||!body.length)return FALLBACK;
  const anchor:Point=[front.reduce((s,p)=>s+p[0],0)/front.length,cut];
  return {body,front,bounds:{x:x0,y:y0,w:x1-x0,h:y1-y0},anchor};
 }catch{return FALLBACK;}
}

export function createHarborRenderer(onLand:(lon:number,lat:number)=>boolean,atlas:CanvasImageSource&{naturalWidth:number;naturalHeight:number;complete:boolean},onReady?:()=>void) {
 const base=new Image();base.onload=onReady??null;base.src='/images/v28/antarctic-human-base.webp';
 const cache=new Map<number,HarborScenery>(),prints=new Map<string,Footprint>();
 const print=(key:string,make:()=>Footprint)=>{let f=prints.get(key);if(!f){f=make();prints.set(key,f);}return f;};
 let lastPoint:GeoPoint|undefined,candidates:ReturnType<typeof nearbyHarbors>=[];
 return (ctx:CanvasRenderingContext2D,view:View)=>{
  const {point,project,width:w,height:h,from,to,onDry}=view;
  // Refresh the geographic shortlist only after a meaningful move, not per frame.
  if(!lastPoint||Math.abs(point[0]-lastPoint[0])+Math.abs(point[1]-lastPoint[1])>.2){candidates=nearbyHarbors(point);lastPoint=[...point];}
  const ratio=Math.max(.68,Math.min(1.12,w/850));
  // One cell size for every town, set by the central-city illustration: smaller
  // towns are already drawn smaller inside their cells, so all keep one scale.
  const cell=Math.round(Math.max(62,Math.min(104,(view.scale??w/9)*.82)));
  // Land lookups are memoised on a 5px screen grid for this rebuild only.
  const G=5,ox=-260,oy=-200,cols=Math.ceil((w+520)/G),rows=Math.ceil((h+460)/G),dryGrid=new Int8Array(cols*rows).fill(-1);
  const dry=(x:number,y:number)=>{const i=Math.floor((x-ox)/G),j=Math.floor((y-oy)/G);if(i<0||j<0||i>=cols||j>=rows)return onDry(x,y);const k=j*cols+i;if(dryGrid[k]<0)dryGrid[k]=onDry(ox+(i+.5)*G,oy+(j+.5)*G)?1:0;return dryGrid[k]===1;};
  const ready=atlas.complete&&atlas.naturalWidth>0;
  const shortlist=candidates.filter(p=>!view.knownPorts||view.knownPorts.has(p.id)).map(p=>{
   const rough=project([p.lon,p.lat]);if(rough[0]<-220||rough[0]>w+220||rough[1]<-150||rough[1]>h+220)return null;
   let model=cache.get(p.id);if(!model){model=harborScenery(p,onLand);cache.set(p.id,model);}
   const at=project(model.shore),q=project([model.shore[0]+model.inland[0]*.02,model.shore[1]+model.inland[1]*.02]);
   const normal=unit([q[0]-at[0],q[1]-at[1]]),side=project([model.shore[0]+model.inland[1]*.02,model.shore[1]-model.inland[0]*.02]),tangent=unit([side[0]-at[0],side[1]-at[1]]);
   // River cities occupy a bank, leaving the rendered navigable channel open.
   const bank=model.river?16*ratio:0,quay:Point=[at[0]+normal[0]*bank,at[1]+normal[1]*bank];
   return {model,quay,normal,tangent,priority:model.id===to?2:model.id===from?1:0};
  }).filter((v):v is NonNullable<typeof v>=>v!==null).sort((a,b)=>b.priority-a.priority||b.model.size-a.model.size||Math.hypot(a.quay[0]-w*.5,a.quay[1]-h*.63)-Math.hypot(b.quay[0]-w*.5,b.quay[1]-h*.63)).slice(0,12);
  // Place towns greedily (route ends, then larger towns first). Each one tries a
  // small set of positions around its quay, mirrored or not, and keeps the one
  // whose buildings stand on land, whose piers reach water and which overlaps
  // no town already placed. Navigation coordinates are never changed.
  const placed:Box[]=[];
  const visible=shortlist.map(v=>{
   const {model,quay,normal,tangent}=v,special=model.id===308&&base.complete&&base.naturalWidth>0;
   const cw=atlas.naturalWidth/4,ch=atlas.naturalHeight/4;
   const fp=special?print('base',()=>footprint(base,0,0,base.naturalWidth,base.naturalHeight)):ready?print(`${model.size}:${model.row}`,()=>footprint(atlas,model.size*cw,model.row*ch,cw,ch)):FALLBACK;
   const search=(size:number)=>{
   let best:{score:number;x:number;y:number;flip:boolean;front:number;box:Box;crowd:number}|undefined;
   for(const flip of [false,true]){
    const fx=(p:Point)=>flip?1-p[0]:p[0],ax=fx(fp.anchor),ay=fp.anchor[1];
    for(const k of [-.06,0,.07,.15,.24,.35,.48])for(const t of [-.36,-.24,-.12,0,.12,.24,.36]){
     const tx=quay[0]+(normal[0]*k+tangent[0]*t)*size,ty=quay[1]+(normal[1]*k+tangent[1]*t)*size,x=tx-ax*size,y=ty-ay*size;
     let body=0,front=0;
     for(const p of fp.body)if(dry(x+fx(p)*size,y+p[1]*size))body++;
     for(const p of fp.front)if(!dry(x+fx(p)*size,y+p[1]*size))front++;
     const b=fp.bounds,box={x:x+(flip?1-b.x-b.w:b.x)*size,y:y+b.y*size,w:b.w*size,h:b.h*size},area=box.w*box.h||1;
     let crowd=0;for(const o of placed)crowd+=shared(box,o)/area;
     const f=front/fp.front.length,score=3*body/fp.body.length+1.4*Math.min(f,.45)/.45-1.1*Math.hypot(k,t)-3*crowd-(flip?.04:0);
     if(!best||score>best.score)best={score,x,y,flip,front:f,box,crowd};
    }
   }
   return {...best!,size};
   };
   // A crowded coast (several harbours a few kilometres apart) first shrinks
   // the lesser town, then leaves only its quay rather than stacking towns.
   let choice=search(special?cell*1.05:cell);
   if(choice.crowd>.3&&!v.priority){const small=search(cell*.78);if(small.crowd<choice.crowd)choice=small;}
   const art=choice.crowd<=.45||v.priority>0;
   if(art)placed.push(choice.box);
   return {...v,size:choice.size,special,choice,art,box:choice.box};
  }).filter(v=>!(v.box.x+v.box.w< -30||v.box.x>w+30||v.box.y+v.box.h< -30||v.box.y>h+30));
  // Draw farther towns first. Town sprites remain upright as geographic terrain turns.
  for(const v of [...visible].sort((a,b)=>a.box.y+a.box.h-b.box.y-b.box.h)){
   const {model,quay,normal,tangent,size,choice}=v;
   // A town on a coast facing away from the viewer keeps a plain jetty that
   // reaches the actual water, since its illustrated piers stand on land.
   if(choice.front<.12||!v.art){
    const local=(x:number,y:number):Point=>[quay[0]+tangent[0]*x+normal[0]*y,quay[1]+tangent[1]*x+normal[1]*y];
    const polygon=(points:Point[],color:string)=>{ctx.beginPath();points.forEach(([x,y],i)=>i?ctx.lineTo(x,y):ctx.moveTo(x,y));ctx.closePath();ctx.fillStyle=color;ctx.fill();};
    const length=size*.24,half=2*ratio;
    for(const x of model.size>=2?[-size*.08,size*.08]:[0]){
     polygon([local(x-half,2),local(x+half,2),local(x+half,-length),local(x-half,-length)],'#b19a6d');
     ctx.strokeStyle='#554c3b';ctx.lineWidth=.65;
     for(let y=-3;y>-length;y-=5){const a=local(x-half,y),b=local(x+half,y);ctx.beginPath();ctx.moveTo(...a);ctx.lineTo(...b);ctx.stroke();}
    }
   }
   if(v.art){ctx.save();if(choice.flip){ctx.translate(choice.x*2+size,0);ctx.scale(-1,1);}
   if(v.special)ctx.drawImage(base,choice.x,choice.y,size,size);
   else if(ready){const cw=atlas.naturalWidth/4,ch=atlas.naturalHeight/4;ctx.drawImage(atlas,model.size*cw,model.row*ch,cw,ch,choice.x,choice.y,size,size);}
   ctx.restore();}
   // The anchorage marker identifies the actual endpoint even for offshore roadsteads.
   if(v.priority){const a=project(model.anchorage);if(a[0]>8&&a[0]<w-8&&a[1]>8&&a[1]<h-10){ctx.beginPath();ctx.ellipse(a[0],a[1],11*ratio,5*ratio,0,0,Math.PI*2);ctx.strokeStyle=v.priority===2?'#ffe0a0':'#b0ded4';ctx.lineWidth=1.5;ctx.stroke();}}
  }
  // Labels are drawn after the ship, stay upright, and avoid the existing HUD
  // and every town illustration.
  return ()=>{
   const occupied:Box[]=[{x:0,y:0,w:Math.min(w-10,350),h:w<600?152:140},{x:w-175,y:0,w:175,h:55},{x:w*.53-55*ratio,y:h*.66-90*ratio,w:110*ratio,h:108*ratio},...visible.filter(v=>v.art).map(v=>({x:v.box.x+v.box.w*.08,y:v.box.y+v.box.h*.08,w:v.box.w*.84,h:v.box.h*.84}))];
   for(const v of visible){
    const {model,priority}=v,box=v.art?v.box:{x:v.quay[0]-8,y:v.quay[1]-8,w:16,h:16},font=priority?16:14;
    const t=view.translate??((value:string)=>value);
    const caption=t(`${model.sizeName}${priority===2?' · 목적항':priority===1?' · 출발항':model.river?' · 강변':''}`);
    ctx.font=`12px ${FONT}`;const captionWidth=ctx.measureText(caption).width;ctx.font=`600 ${font}px ${FONT}`;
    let name=t(model.name);const maxWidth=Math.min(w-32,310);
    while(ctx.measureText(name).width>maxWidth-20&&name.length>2)name=name.slice(0,-2)+'…';
    const labelWidth=Math.min(maxWidth,Math.max(104,captionWidth+20,ctx.measureText(name).width+20)),labelHeight=44,cx=box.x+box.w/2,cy=box.y+box.h/2;
    const starts=[[cx-labelWidth/2,box.y-labelHeight-4],[cx-labelWidth/2,box.y+box.h+4],[box.x+box.w+6,cy-22],[box.x-labelWidth-6,cy-22],[box.x+box.w*.7,box.y-labelHeight-4],[box.x+box.w*.3-labelWidth,box.y-labelHeight-4],[box.x+box.w*.7,box.y+box.h+4],[box.x+box.w*.3-labelWidth,box.y+box.h+4],[cx-labelWidth/2,h-67]];
    let place:Box|undefined;
    for(const [x,y] of starts){const b={x:Math.max(8,Math.min(w-labelWidth-8,x)),y:Math.max(58,Math.min(h-labelHeight-26,y)),w:labelWidth,h:labelHeight};if(!occupied.some(o=>overlap(b,o))){place=b;break;}}
    // Route endpoints retain their names even in a very crowded narrow viewport.
    if(!place&&priority)place={x:Math.max(8,Math.min(w-labelWidth-8,cx-labelWidth/2)),y:h-labelHeight-27-(priority===1?49:0),w:labelWidth,h:labelHeight};
    if(!place)continue;occupied.push(place);
    // The leader runs from the town to the nearest edge of its label.
    const ex=Math.max(place.x,Math.min(place.x+place.w,cx)),ey=Math.max(place.y,Math.min(place.y+place.h,cy)),sx=Math.max(box.x+box.w*.2,Math.min(box.x+box.w*.8,ex)),sy=Math.max(box.y+box.h*.2,Math.min(box.y+box.h*.8,ey));
    if(Math.hypot(ex-sx,ey-sy)>4){ctx.beginPath();ctx.moveTo(sx,sy);ctx.lineTo(ex,ey);ctx.strokeStyle=priority?'#dcca96aa':'#a6c7b37a';ctx.lineWidth=1;ctx.stroke();}
    ctx.fillStyle='#092731ed';ctx.strokeStyle=priority?'#d9bb7e':'#6c958a';ctx.lineWidth=1;ctx.beginPath();ctx.roundRect(place.x,place.y,place.w,place.h,5);ctx.fill();ctx.stroke();
    ctx.textAlign='center';ctx.font=`600 ${font}px ${FONT}`;ctx.fillStyle=priority?'#ffe6ad':'#f2f3dd';ctx.fillText(name,place.x+place.w/2,place.y+18);
    ctx.font=`12px ${FONT}`;ctx.fillStyle='#b9d3c9';ctx.fillText(caption,place.x+place.w/2,place.y+35);ctx.textAlign='start';
   }
  };
 };
}
