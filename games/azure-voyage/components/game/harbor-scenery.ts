import {nearbyHarbors,harborScenery,type HarborScenery} from '../../lib/harbor-scenery.ts';
import type {GeoPoint} from '../../lib/sea-route.ts';
import {waterways} from '../../lib/waterways.ts';
import {quarterProject,quarterUnproject} from '../../lib/quarter-view.ts';
import {wrapLongitude} from '../../lib/sailing-view.ts';

type Point=[number,number];
type Box={x:number;y:number;w:number;h:number};
type View={point:GeoPoint;project:(p:GeoPoint)=>number[];width:number;height:number;scale?:number;from:number;to:number;knownPorts?:ReadonlySet<number>;translate?:(text:string)=>string};
type Port=ReturnType<typeof nearbyHarbors>[number];
// A town's place on the map. `geo` is the map coordinate its waterfront anchor
// is pinned to; the sprite corner and the opaque box are pixel offsets from it.
type Town={model:HarborScenery;priority:number;size:number;special:boolean;flip:boolean;front:number;art:boolean;geo:GeoPoint;dx:number;dy:number;box:Box};
type Label=Box&{name:string;caption:string;font:number};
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

// The same quarter-view chart as the voyage screen, centred on one harbour, so
// that a town's layout depends on the map alone and never on where the ship is.
const frame=(c:GeoPoint,scale:number)=>{
 const ls=Math.max(.25,Math.cos(c[1]*Math.PI/180));
 return {
  project:(p:GeoPoint):Point=>quarterProject(wrapLongitude(p[0]-c[0])*scale*ls,(c[1]-p[1])*scale),
  unproject:(x:number,y:number):GeoPoint=>{const q=quarterUnproject(x,y);return [c[0]+q[0]/scale/ls,c[1]-q[1]/scale];}
 };
};
const riverLegs=waterways.flatMap(r=>r.points.slice(1).map((b,i)=>[r.points[i],b] as [GeoPoint,GeoPoint]));

export function createHarborRenderer(onLand:(lon:number,lat:number)=>boolean,atlas:CanvasImageSource&{naturalWidth:number;naturalHeight:number;complete:boolean},onReady?:()=>void) {
 const base=new Image();base.onload=base.onerror=onReady??null;base.src='/images/v28/antarctic-human-base.webp';
 const cache=new Map<number,HarborScenery>(),prints=new Map<string,Footprint>();
 const print=(key:string,make:()=>Footprint)=>{let f=prints.get(key);if(!f){f=make();prints.set(key,f);}return f;};
 const scenery=(p:Port)=>{let model=cache.get(p.id);if(!model){model=harborScenery(p,onLand);cache.set(p.id,model);}return model;};
 let lastPoint:GeoPoint|undefined,candidates:Port[]=[];
 // Every town and name plate is laid out once and kept. The layout is redone
 // only when its inputs change: the chart scale (window size), the route ends,
 // the set of discovered ports, the language, or the artwork finishing loading.
 let townKey='',labelKey='',knownRef:ReadonlySet<number>|undefined,translateRef:View['translate'];
 const towns=new Map<number,Town>(),labels=new Map<number,Label|null>();
 return (ctx:CanvasRenderingContext2D,view:View)=>{
  const {point,project,width:w,height:h,from,to}=view;
  // Refresh the geographic shortlist only after a meaningful move, not per frame.
  if(!lastPoint||Math.abs(point[0]-lastPoint[0])+Math.abs(point[1]-lastPoint[1])>.2){candidates=nearbyHarbors(point);lastPoint=[...point];}
  const ratio=Math.max(.68,Math.min(1.12,w/850)),scale=view.scale??w/9;
  // One cell size for every town, set by the central-city illustration: smaller
  // towns are already drawn smaller inside their cells, so all keep one scale.
  const cell=Math.round(Math.max(62,Math.min(104,scale*.82)));
  const ready=atlas.complete&&atlas.naturalWidth>0,baseReady=base.complete&&base.naturalWidth>0;
  // The layout reads the artwork's own outline, so it waits for both images
  // (a moment, once) instead of being worked out twice.
  if(!atlas.complete||!base.complete)return ()=>{};
  const key=[w,scale,cell,from,to,ready,baseReady].join('|');
  if(key!==townKey||knownRef!==view.knownPorts){townKey=key;knownRef=view.knownPorts;towns.clear();labelKey='';}
  if(labelKey!==key||translateRef!==view.translate){labelKey=key;translateRef=view.translate;labels.clear();}
  const known=(p:Port)=>!view.knownPorts||view.knownPorts.has(p.id);
  const priorityOf=(id:number)=>id===to?2:id===from?1:0;
  // Fixed precedence: route ends, then larger towns, then port number.
  const before=(a:Port,b:Port)=>{const pa=priorityOf(a.id),pb=priorityOf(b.id),sa=scenery(a).size,sb=scenery(b).size;return pa!==pb?pa>pb:sa!==sb?sa>sb:a.id<b.id;};
  const around=(p:Port,degrees:number)=>{const f=Math.max(.25,Math.cos(p.lat*Math.PI/180));return nearbyHarbors([p.lon,p.lat]).filter(n=>n.id!==p.id&&known(n)&&Math.abs(n.lat-p.lat)<degrees&&Math.abs(wrapLongitude(n.lon-p.lon))*f<degrees);};
  const boxIn=(f:ReturnType<typeof frame>,t:Town):Box=>{const a=f.project(t.geo);return {x:a[0]+t.box.x,y:a[1]+t.box.y,w:t.box.w,h:t.box.h};};
  const quayOf=(model:HarborScenery,to:(p:GeoPoint)=>number[])=>{
   const at=to(model.shore),q=to([model.shore[0]+model.inland[0]*.02,model.shore[1]+model.inland[1]*.02]);
   const normal=unit([q[0]-at[0],q[1]-at[1]]),side=to([model.shore[0]+model.inland[1]*.02,model.shore[1]-model.inland[0]*.02]),tangent=unit([side[0]-at[0],side[1]-at[1]]);
   // River cities occupy a bank, leaving the rendered navigable channel open.
   const bank=model.river?16*ratio:0,quay:Point=[at[0]+normal[0]*bank,at[1]+normal[1]*bank];
   return {quay,normal,tangent};
  };
  // Towns are placed in the fixed precedence above. Each one tries a small set
  // of positions around its quay, mirrored or not, and keeps the one whose
  // buildings stand on land, whose piers reach water and which overlaps no town
  // of higher precedence. Navigation coordinates are never changed.
  const town=(p:Port):Town=>{
   const done=towns.get(p.id);if(done)return done;
   const model=scenery(p),priority=priorityOf(p.id),special=model.id===308&&baseReady,f=frame(model.shore,scale);
   const {quay,normal,tangent}=quayOf(model,f.project);
   const placed:Box[]=[];for(const n of around(p,3))if(before(n,p)){const t=town(n);if(t.art)placed.push(boxIn(f,t));}
   // Land lookups are memoised on a 5px grid fixed to this harbour.
   const G=5,R=72,dryGrid=new Int8Array(4*R*R).fill(-1);
   const rivers=riverLegs.filter(leg=>leg.some(q=>Math.abs(q[1]-model.shore[1])<5&&Math.abs(wrapLongitude(q[0]-model.shore[0]))<8)).map(([a,b])=>[f.project(a),f.project(b)]);
   const onDry=(x:number,y:number)=>onLand(...f.unproject(x,y))&&!rivers.some(([a,b])=>{const dx=b[0]-a[0],dy=b[1]-a[1],t=Math.max(0,Math.min(1,((x-a[0])*dx+(y-a[1])*dy)/(dx*dx+dy*dy||1)));return Math.hypot(x-a[0]-t*dx,y-a[1]-t*dy)<10;});
   const dry=(x:number,y:number)=>{const i=Math.floor(x/G)+R,j=Math.floor(y/G)+R;if(i<0||j<0||i>=2*R||j>=2*R)return onDry(x,y);const k=j*2*R+i;if(dryGrid[k]<0)dryGrid[k]=onDry((i-R+.5)*G,(j-R+.5)*G)?1:0;return dryGrid[k]===1;};
   const cw=atlas.naturalWidth/4,ch=atlas.naturalHeight/4;
   const fp=special?print('base',()=>footprint(base,0,0,base.naturalWidth,base.naturalHeight)):ready?print(`${model.size}:${model.row}`,()=>footprint(atlas,model.size*cw,model.row*ch,cw,ch)):FALLBACK;
   const search=(size:number)=>{
    let best:{score:number;tx:number;ty:number;dx:number;dy:number;flip:boolean;front:number;box:Box;crowd:number}|undefined;
    for(const flip of [false,true]){
     const fx=(q:Point)=>flip?1-q[0]:q[0],ax=fx(fp.anchor),ay=fp.anchor[1];
     for(const k of [-.06,0,.07,.15,.24,.35,.48])for(const t of [-.36,-.24,-.12,0,.12,.24,.36]){
      const tx=quay[0]+(normal[0]*k+tangent[0]*t)*size,ty=quay[1]+(normal[1]*k+tangent[1]*t)*size,x=tx-ax*size,y=ty-ay*size;
      let body=0,front=0;
      for(const q of fp.body)if(dry(x+fx(q)*size,y+q[1]*size))body++;
      for(const q of fp.front)if(!dry(x+fx(q)*size,y+q[1]*size))front++;
      const b=fp.bounds,box={x:x+(flip?1-b.x-b.w:b.x)*size,y:y+b.y*size,w:b.w*size,h:b.h*size},area=box.w*box.h||1;
      let crowd=0;for(const o of placed)crowd+=shared(box,o)/area;
      const fr=front/fp.front.length,score=3*body/fp.body.length+1.4*Math.min(fr,.45)/.45-1.1*Math.hypot(k,t)-3*crowd-(flip?.04:0);
      if(!best||score>best.score)best={score,tx,ty,dx:-ax*size,dy:-ay*size,flip,front:fr,box:{x:box.x-tx,y:box.y-ty,w:box.w,h:box.h},crowd};
     }
    }
    return {...best!,size};
   };
   // A crowded coast (several harbours a few kilometres apart) first shrinks
   // the lesser town, then leaves only its quay rather than stacking towns.
   let choice=search(special?cell*1.05:cell);
   if(choice.crowd>.3&&!priority){const small=search(cell*.78);if(small.crowd<choice.crowd)choice=small;}
   const art=choice.crowd<=.45||priority>0;
   const result:Town=art?{model,priority,size:choice.size,special,flip:choice.flip,front:choice.front,art,geo:f.unproject(choice.tx,choice.ty),dx:choice.dx,dy:choice.dy,box:choice.box}
    :{model,priority,size:choice.size,special,flip:false,front:0,art,geo:f.unproject(quay[0],quay[1]),dx:0,dy:0,box:{x:-8,y:-8,w:16,h:16}};
   towns.set(p.id,result);return result;
  };
  // Name plates follow the same rule: one fixed slot beside the town, clear of
  // every town illustration and of the plates of towns with higher precedence.
  const label=(p:Port):Label|null=>{
   const done=labels.get(p.id);if(done!==undefined)return done;
   const own=town(p),{model,priority}=own,f=frame(own.geo,scale),box=own.box,font=priority?16:14;
   const occupied:Box[]=[];
   for(const n of [p,...around(p,6)]){
    const t=town(n),b=boxIn(f,t);
    if(t.art)occupied.push({x:b.x+b.w*.08,y:b.y+b.h*.08,w:b.w*.84,h:b.h*.84});
    if(n!==p&&before(n,p)){const l=label(n);if(l){const a=f.project(t.geo);occupied.push({x:a[0]+l.x,y:a[1]+l.y,w:l.w,h:l.h});}}
   }
   const t=view.translate??((value:string)=>value);
   const caption=t(`${model.sizeName}${priority===2?' · 목적항':priority===1?' · 출발항':model.river?' · 강변':''}`);
   ctx.font=`12px ${FONT}`;const captionWidth=ctx.measureText(caption).width;ctx.font=`600 ${font}px ${FONT}`;
   let name=t(model.name);const maxWidth=Math.min(w-32,310);
   while(ctx.measureText(name).width>maxWidth-20&&name.length>2)name=name.slice(0,-2)+'…';
   const lw=Math.round(Math.min(maxWidth,Math.max(104,captionWidth+20,ctx.measureText(name).width+20))),lh=44,cx=box.x+box.w/2,cy=box.y+box.h/2;
   const starts=[[cx-lw/2,box.y-lh-4],[cx-lw/2,box.y+box.h+4],[box.x+box.w+6,cy-22],[box.x-lw-6,cy-22],[box.x+box.w*.7,box.y-lh-4],[box.x+box.w*.3-lw,box.y-lh-4],[box.x+box.w*.7,box.y+box.h+4],[box.x+box.w*.3-lw,box.y+box.h+4]];
   let place:Box|undefined,least=Infinity;
   for(const [x,y] of starts){const b={x,y,w:lw,h:lh};if(!occupied.some(o=>overlap(b,o))){place=b;break;}}
   // Route endpoints retain their names even on a very crowded coast.
   if(!place&&priority)for(const [x,y] of starts){const b={x,y,w:lw,h:lh},cover=occupied.reduce((sum,o)=>sum+shared(b,o),0);if(cover<least){least=cover;place=b;}}
   const result=place?{...place,name,caption,font}:null;
   labels.set(p.id,result);return result;
  };
  // Per rebuild only the chart projection is applied to the stored layout.
  const edge=130;
  const visible=candidates.filter(known).map(p=>{
   const rough=project([p.lon,p.lat]);if(rough[0]<-260||rough[0]>w+260||rough[1]<-240||rough[1]>h+260)return null;
   const t=town(p),a=project(t.geo),box={x:a[0]+t.box.x,y:a[1]+t.box.y,w:t.box.w,h:t.box.h};
   return {p,t,a,box};
  }).filter((v):v is NonNullable<typeof v>=>v!==null&&!(v.box.x+v.box.w< -edge||v.box.x>w+edge||v.box.y+v.box.h< -edge||v.box.y>h+edge));
  // Draw farther towns first. Town sprites remain upright as geographic terrain turns.
  for(const v of [...visible].sort((a,b)=>a.box.y+a.box.h-b.box.y-b.box.h||a.p.id-b.p.id)){
   const {t,a}=v,{model,size}=t,x=a[0]+t.dx,y=a[1]+t.dy;
   // A town on a coast facing away from the viewer keeps a plain jetty that
   // reaches the actual water, since its illustrated piers stand on land.
   if(t.front<.12||!t.art){
    const {quay,normal,tangent}=quayOf(model,project);
    const local=(lx:number,ly:number):Point=>[quay[0]+tangent[0]*lx+normal[0]*ly,quay[1]+tangent[1]*lx+normal[1]*ly];
    const polygon=(points:Point[],color:string)=>{ctx.beginPath();points.forEach(([px,py],i)=>i?ctx.lineTo(px,py):ctx.moveTo(px,py));ctx.closePath();ctx.fillStyle=color;ctx.fill();};
    const length=size*.24,half=2*ratio;
    for(const lx of model.size>=2?[-size*.08,size*.08]:[0]){
     polygon([local(lx-half,2),local(lx+half,2),local(lx+half,-length),local(lx-half,-length)],'#b19a6d');
     ctx.strokeStyle='#554c3b';ctx.lineWidth=.65;
     for(let ly=-3;ly>-length;ly-=5){const c=local(lx-half,ly),d=local(lx+half,ly);ctx.beginPath();ctx.moveTo(...c);ctx.lineTo(...d);ctx.stroke();}
    }
   }
   if(t.art){ctx.save();if(t.flip){ctx.translate(x*2+size,0);ctx.scale(-1,1);}
   if(t.special)ctx.drawImage(base,x,y,size,size);
   else if(ready){const cw=atlas.naturalWidth/4,ch=atlas.naturalHeight/4;ctx.drawImage(atlas,model.size*cw,model.row*ch,cw,ch,x,y,size,size);}
   ctx.restore();}
   // The anchorage marker identifies the actual endpoint even for offshore roadsteads.
   if(t.priority){const m=project(model.anchorage);if(m[0]>-edge&&m[0]<w+edge&&m[1]>-edge&&m[1]<h+edge){ctx.beginPath();ctx.ellipse(m[0],m[1],11*ratio,5*ratio,0,0,Math.PI*2);ctx.strokeStyle=t.priority===2?'#ffe0a0':'#b0ded4';ctx.lineWidth=1.5;ctx.stroke();}}
  }
  // Labels are drawn after the towns, stay upright and travel with the map.
  return ()=>{
   for(const v of visible){
    const l=label(v.p);if(!l)continue;
    const {box}=v,priority=v.t.priority,place={x:v.a[0]+l.x,y:v.a[1]+l.y,w:l.w,h:l.h},cx=box.x+box.w/2,cy=box.y+box.h/2;
    // The leader runs from the town to the nearest edge of its label.
    const ex=Math.max(place.x,Math.min(place.x+place.w,cx)),ey=Math.max(place.y,Math.min(place.y+place.h,cy)),sx=Math.max(box.x+box.w*.2,Math.min(box.x+box.w*.8,ex)),sy=Math.max(box.y+box.h*.2,Math.min(box.y+box.h*.8,ey));
    if(Math.hypot(ex-sx,ey-sy)>4){ctx.beginPath();ctx.moveTo(sx,sy);ctx.lineTo(ex,ey);ctx.strokeStyle=priority?'#dcca96aa':'#a6c7b37a';ctx.lineWidth=1;ctx.stroke();}
    ctx.fillStyle='#092731ed';ctx.strokeStyle=priority?'#d9bb7e':'#6c958a';ctx.lineWidth=1;ctx.beginPath();ctx.roundRect(place.x,place.y,place.w,place.h,5);ctx.fill();ctx.stroke();
    ctx.textAlign='center';ctx.font=`600 ${l.font}px ${FONT}`;ctx.fillStyle=priority?'#ffe6ad':'#f2f3dd';ctx.fillText(l.name,place.x+place.w/2,place.y+18);
    ctx.font=`12px ${FONT}`;ctx.fillStyle='#b9d3c9';ctx.fillText(l.caption,place.x+place.w/2,place.y+35);ctx.textAlign='start';
   }
  };
 };
}
