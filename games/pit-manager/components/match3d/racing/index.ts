// Racing on the match3d core: a staged 3D picture of the race simulation. It only reads where each car is on the
// circuit (the same distance, lane and pit values the 2D map draws); nothing here feeds back into the race, so a race
// plays out identically whether it is watched in 2D, in 3D or not at all.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Stage,type Shot,type ShotMaker} from '../core';
import {BoxGeometry,BufferGeometry,Color,DoubleSide,Float32BufferAttribute,Fog,Group,Mesh,MeshLambertMaterial,PlaneGeometry} from '../core/three';
import {Car3D,carTriangles} from './car';
import type {CarLivery} from '@/lib/car-livery';

export type RaceCar3D={id:string;/** Laps as a fraction: distance / circuit length (keeps growing, never wraps). */progress:number;/** Racing line: metres left (−) or right (+) of the track's centre line. */line:number;/** 0 on track … 1 deepest in the pit lane (the 2D map's pit offset as a fraction). */pit:number;
 /** Team livery (grid scheme or the founded team's own design), race number, seat (0 / 1: camera colour) and tyre compound. */
 livery:CarLivery;number:number;seat:number;tyre:string;own:boolean;/** retired / disqualified cars are drawn faded and parked. */out:boolean;label:string};
export type RaceFrame={key:string;cars:RaceCar3D[];wet:number};
export type RaceSetup={lang?:string;container:HTMLElement;camera:string;tier?:number;giveUp?:boolean;adapt?:boolean;
 /** Circuit outline in the 2D map's units (1000 × 550 view box). */
 points:[number,number][];
 /** Real lap length in metres: sets the scale of the circuit. */
 length:number;
 read:()=>RaceFrame|null;onTier?:(tier:number)=>void;onFail?:(reason:'slow'|'context')=>void};
export type RaceView={setCamera(mode:string):void;stats():Record<string,unknown>;
 /** Diagnostics and screenshots: a close shot of the followed car alone (other cars hidden), or null to return to the camera. */
 closeUp(view:'side'|'front'|'rear'|'three'|null):void;dispose():void};
export const RACE_CAMERAS=['tv','chase','overview'] as const;

// The scene is in metres: the 2D map outline is scaled per circuit so its length matches the real lap length, and
// the cars (about 5.7 m), the track (14 m), the grid slots (8 m) and the racing lines are drawn true to size.
const TRACK=14,KERB=1.6,PIT=9,PIT_MAP=25;
/** Point at a fraction of the lap measured along the outline (so equal race distances look equal everywhere; the
 * outline's points are not evenly spaced), moved `offset` map units sideways. */
function walker(points:[number,number][]){
 const n=points.length,acc=new Float64Array(n+1);for(let i=0;i<n;i++){const a=points[i],b=points[(i+1)%n];acc[i+1]=acc[i]+Math.hypot(b[0]-a[0],b[1]-a[1]);}
 const total=acc[n]||1;
 const at=(progress:number,offset=0)=>{const t=((progress%1)+1)%1*total;let lo=0,hi=n-1;while(lo<hi){const mid=(lo+hi+1)>>1;if(acc[mid]<=t)lo=mid;else hi=mid-1;}
  const a=points[lo],b=points[(lo+1)%n],dx=b[0]-a[0],dy=b[1]-a[1],d=Math.hypot(dx,dy)||1,f=(t-acc[lo])/d;return {x:a[0]+dx*f-dy/d*offset,y:a[1]+dy*f+dx/d*offset};};
 return {at,total};
}
/** A flat strip along a list of map points (closed or open), `width` metres wide, at height `y`. */
function ribbon(points:{x:number;y:number}[],width:number,y:number,closed:boolean,wx:(x:number)=>number,wz:(y:number)=>number){
 const pos:number[]=[],index:number[]=[],n=points.length;
 for(let i=0;i<n;i++){const a=points[closed?(i-1+n)%n:Math.max(0,i-1)],b=points[closed?(i+1)%n:Math.min(n-1,i+1)],dx=wx(b.x)-wx(a.x),dz=wz(b.y)-wz(a.y),d=Math.hypot(dx,dz)||1,nx=-dz/d*width/2,nz=dx/d*width/2,cx=wx(points[i].x),cz=wz(points[i].y);pos.push(cx+nx,y,cz+nz,cx-nx,y,cz-nz);}
 const segs=closed?n:n-1;for(let i=0;i<segs;i++){const a=i*2,b=((i+1)%n)*2;index.push(a,b,a+1,a+1,b,b+1);}
 // Flat ground: every normal points up. (Averaged normals collapse to zero where the inner edge of a tight corner
 // folds over itself, and those faces were drawn black.) Both sides are drawn, so a folded face is not a hole.
 const normals=new Float32Array(pos.length);for(let i=1;i<normals.length;i+=3)normals[i]=1;
 const geo=new BufferGeometry();geo.setAttribute('position',new Float32BufferAttribute(pos,3));geo.setAttribute('normal',new Float32BufferAttribute(normals,3));geo.setIndex(index);return geo;
}
// Cars further than this from the camera (metres) are drawn with the lite model; beyond MARK_FROM they are also
// drawn larger, up to MARK_MAX times, so they stay visible when the whole circuit is on screen.
const LITE_BEYOND=110,MARK_FROM=200,MARK_MAX=9;
/** Ground material: drawn on both sides, pulled towards the camera by `lift` steps so layers never flicker. */
const ground=(colour:string,lift=0)=>new MeshLambertMaterial({color:new Color(colour),side:DoubleSide,polygonOffset:lift>0,polygonOffsetFactor:-lift,polygonOffsetUnits:-lift*2});

import {upperRows,frontRows,signs,tierTexture} from '../core/terrace';
import {MeshBasicMaterial as ScreenMaterial} from '../core/three';
export function createRace3D(setup:RaceSetup):RaceView{
 const pts=setup.points;
 // metres per map unit, from the real lap length
 const path=walker(pts),pointAt=(_:unknown,progress:number,offset=0)=>path.at(progress,offset),perimeter=path.total;
 const S=setup.length>0&&perimeter>0?setup.length/perimeter:2.3,wx=(x:number)=>(x-500)*S,wz=(y:number)=>(y-275)*S;
 // overview frames the whole circuit: aim at its bounding-box centre, back off until the longer side fits
 let minX=Infinity,maxX=-Infinity,minZ=Infinity,maxZ=-Infinity;
 for(const p of pts){minX=Math.min(minX,wx(p[0]));maxX=Math.max(maxX,wx(p[0]));minZ=Math.min(minZ,wz(p[1]));maxZ=Math.max(maxZ,wz(p[1]));}
 if(!Number.isFinite(minX)){minX=minZ=-500*S;maxX=maxZ=500*S;}
 const ocx=(minX+maxX)/2,ocz=(minZ+maxZ)/2,frame=Math.max((maxZ-minZ)*1.25,(maxX-minX)/1.45)*.5/Math.tan(21*Math.PI/180)+80;
 let follow={x:0,z:0,hx:1,hz:0};
 // Fixed trackside positions. Only the head and optical zoom move during a shot.
 const sectors=Math.max(8,Math.min(40,Math.round(setup.length/174)));
 const stations=Array.from({length:sectors},(_,i)=>{
  const t=(i+.68)/sectors,sign=i%2?1:-1;
  const p=pointAt(pts,t,sign*(24+i%3*5)/S);
  return {x:wx(p.x),y:[12,6.5,17,9][i%4],z:wz(p.y)};
 });
 let station=0,director='',until=0;
 const shots:Record<string,ShotMaker>={
  tv:(fx,fz,out)=>{
   const pad=stations[station],d=Math.hypot(fx-pad.x,fz-pad.z,pad.y);
   return Object.assign(out,pad,{lookX:fx,lookY:.95,lookZ:fz,fov:Math.max(7,Math.min(54,360/Math.PI*Math.atan((10+Math.min(d*.028,5))/d)))}) as Shot;
  },
  chase:(fx,fz,out)=>Object.assign(out,{x:fx+39,y:24,z:fz+53,lookX:fx,lookY:1.5,lookZ:fz,fov:25}) as Shot,
  overview:(_fx,_fz,out)=>Object.assign(out,{x:ocx,y:frame*.8,z:ocz+frame*.6,lookX:ocx,lookY:0,lookZ:ocz+(maxZ-minZ)*.06,fov:42}) as Shot,
 };
 const world=new Group();
 const grass=new Mesh(new PlaneGeometry(3000*S,2200*S),ground('#3d6a3c'));grass.rotation.x=-Math.PI/2;world.add(grass);
 const outline=pts.map(p=>({x:p[0],y:p[1]}));
 world.add(new Mesh(ribbon(outline,TRACK+KERB*2,.02,true,wx,wz),ground('#d9dee2',1)));
 const pit=Array.from({length:50},(_,i)=>pointAt(pts,.88+i/49*.18,Math.sin(i/49*Math.PI)*PIT_MAP));
 world.add(new Mesh(ribbon(pit,PIT,.03,false,wx,wz),ground('#8d9a78',2)));
 world.add(new Mesh(ribbon(outline,TRACK,.04,true,wx,wz),ground('#3a4248',3)));
 // start line, grid boxes and a grandstand along the start straight
 const s0=pointAt(pts,0),s1=pointAt(pts,.004),head=Math.atan2(wz(s1.y)-wz(s0.y),wx(s1.x)-wx(s0.x));
 const white=ground('#ffffff',4),side={x:-Math.sin(head),z:Math.cos(head)};
 const line=new Mesh(new BoxGeometry(1.2,.02,TRACK),white);line.position.set(wx(s0.x),.05,wz(s0.y));line.rotation.y=-head;world.add(line);
 // grid slots 8 m apart, two wide (the race puts the cars 4 m left and right of the centre line)
 const slot=new BoxGeometry(.3,.02,2.6);
 for(let i=0;i<24;i++){const back=i*8+4-3.2,lane=i%2===0?-4:4,g=pointAt(pts,-back/setup.length,lane/S),h=pointAt(pts,(-back+2)/setup.length,lane/S),m=new Mesh(slot,white);
  m.position.set(wx(g.x),.05,wz(g.y));m.rotation.y=-Math.atan2(wz(h.y)-wz(g.y),wx(h.x)-wx(g.x));world.add(m);}
 // Start straight grandstand, covered hospitality tier and gantry.
 const grand=new Group(),brands=signs(setup.lang),stands=['#be2635','#28409e','#fc9d2c','#e1dfdc'];
 grand.position.set(wx(s0.x),0,wz(s0.y));grand.rotation.y=-head;world.add(grand);
 const sideAt=TRACK/2+KERB+16;
 const enclosure=(l:number,h:number,d:number,x:number,y:number,z:number,color:string)=>{
  const b=new Mesh(new BoxGeometry(l,h,d),new MeshLambertMaterial({color:new Color(color)}));
  b.position.set(x,y,z);grand.add(b);
 };
 enclosure(156,1.5,17,0,.7,sideAt+8,'#85909a');
 enclosure(156,13,1,0,6.5,sideAt+16,'#485263');
 enclosure(159,.8,20,0,13,sideAt+8,'#f6f8fa');
 const spectators=tierTexture(stands);spectators.repeat.set(8,1.45);
 const seats=new Mesh(new PlaneGeometry(156,18.8),new ScreenMaterial({map:spectators}));
 seats.position.set(0,6.4,sideAt+8);seats.rotation.order='YXZ';seats.rotation.set(-1.02,Math.PI,0,'YXZ');grand.add(seats);
 for(let x=-72;x<=72;x+=18){
  enclosure(.47,12.5,.46,x,6.25,sideAt+15,'#d9dce4');
  enclosure(.4,.5,16,x,12.47,sideAt+8,'#b8bbc2');
 }
 const people=frontRows([{x:0,y:1.4,z:sideAt,angle:Math.PI,length:152}],stands);
 const upper=upperRows([{x:0,y:1.4,z:sideAt,angle:Math.PI,length:152,depth:15.7,slope:.625}],stands);
 grand.add(people,upper);
 for(const sign of [-1,1])enclosure(1,7,1,0,3.5,sign*(TRACK/2+KERB+2),'#c8cccd');
 enclosure(1.2,2.5,TRACK+2*KERB+5,0,7.25,0,'#202838');
 brands.run(77,sideAt-.8,-77,sideAt-.8,.05,1.55,8);
 const span=TRACK/2+KERB+2;
 brands.run(.61,span,.61,-span,6.05,2.37,11);
 brands.run(-.61,-span,-.61,span,6.05,2.37,11);
 grand.add(brands.build());
 // Follow the local track normal. Omit billboards near the pit lane and tight switchbacks.
 const rails=signs(setup.lang),total=Math.max(1,Math.floor(setup.length/12));
 const middle=Array.from({length:total},(_,i)=>pointAt(pts,i/total));
 for(let i=0;i<total;i++){
  const u=i/total;if(u<.09||u>.86||i%12>6)continue;
  const side=(Math.floor(i/12)%2?1:-1)*(TRACK/2+KERB+5)/S;
  const a=pointAt(pts,u,side),b=pointAt(pts,(i+1)/total,side);
  if(middle.some(c=>Math.hypot(c.x-a.x,c.y-a.y)*S<TRACK/2+KERB+2))continue;
  const ax=wx(a.x),az=wz(a.y),bx=wx(b.x),bz=wz(b.y);
  if(Math.hypot(ax-bx,az-bz)>17)continue;
  if((bx-ax)*(wz(middle[i].y)-az)-(bz-az)*(wx(middle[i].x)-ax)>0)rails.run(ax,az,bx,bz,0,1.42,8);
  else rails.run(bx,bz,ax,az,0,1.42,8);
 }
 world.add(rails.build());
 const galleries:typeof people[]=[];
 for(let i=1;i<6;i++){
  const at=i/6,p=pointAt(pts,at),q=pointAt(pts,at+5/setup.length),yaw=Math.atan2(q.y-p.y,q.x-p.x);
  const cx=wx(p.x),cz=wz(p.y),co=Math.cos(yaw),si=Math.sin(yaw);
  if(middle.some(m=>{const x=wx(m.x)-cx,z=wz(m.y)-cz;return Math.abs(x*co+z*si)<96&&Math.abs(z*co-x*si-sideAt-8)<21;}))continue;
  const block=new Group();block.position.set(cx,0,cz);block.rotation.y=-yaw;
  for(const obj of grand.children){
   if(obj===people||obj===upper||obj===grand.children[grand.children.length-1]||obj.position.z<sideAt)continue;
   block.add(obj.clone());
  }
  const guests=upper.clone();galleries.push(guests);block.add(people.clone(),guests);world.add(block);
 }
 const cars=new Map<string,{car:Car3D;shown:number}>(),labels=new Map<string,HTMLDivElement>();
 const cars3d=new Group();world.add(cars3d);
 let key='',wet=-1,followId='',isolate=false;const placed:{c:RaceCar3D;car:Car3D;x:number;z:number}[]=[];const sky=new Color('#9fc4e0'),rain=new Color('#7d8a96');
 function update(dt:number){
  const f=setup.read();if(!f)return;
  if(f.key!==key){key=f.key;director="";until=0;for(const c of cars.values())c.car.dispose();cars.clear();for(const l of labels.values())l.remove();labels.clear();}
  const k=Math.min(1,dt*10);let best:{x:number;z:number;hx:number;hz:number}|null=null,bestProgress=-1e9,bestId='';
  for(const c of f.cars){
   let car=cars.get(c.id);
   if(!car){car={car:new Car3D({livery:c.livery,number:c.number,seat:c.seat},c.tyre,1),shown:c.progress};cars.set(c.id,car);cars3d.add(car.car.group);}
   else{car.car.setLook({livery:c.livery,number:c.number,seat:c.seat});car.car.setTyre(c.tyre);}
   const model=car.car.group;
   // the race state arrives ten times a second; ease towards it so the cars glide instead of stepping
   car.shown=Math.abs(c.progress-car.shown)>.05?c.progress:car.shown+(c.progress-car.shown)*k;
   // sideways: the racing line in metres, blended into the pit lane's offset (map units) while in the pits
   const offset=(c.line*(1-c.pit))/S+c.pit*PIT_MAP;
   const p=pointAt(pts,car.shown,offset),q=pointAt(pts,car.shown+4/setup.length,offset),x=wx(p.x),z=wz(p.y),hx=wx(q.x)-x,hz=wz(q.y)-z,d=Math.hypot(hx,hz)||1;
   model.position.set(x,0,z);model.rotation.y=-Math.atan2(hz,hx);car.car.setFaded(c.out);placed.push({c,car:car.car,x,z});
   if(c.own&&!c.out&&c.progress>bestProgress){bestProgress=c.progress;best={x,z,hx:hx/d,hz:hz/d};bestId=c.id;}
  }
  const tv=stage.rig.getMode()==='tv'&&!isolate;
  // Hold a battle for several camera positions, then select a fresh close pair or the leader.
  if(tv||!best){
   let subject=placed.find(v=>v.c.id===director&&!v.c.out);
   if(!subject||subject.c.progress>=until||subject.c.progress+1<until){
    const order=placed.filter(v=>!v.c.out).sort((a,b)=>b.c.progress-a.c.progress);
    subject=order[0];let gap=32;
    for(let i=1;i<order.length;i++){
     const dist=(order[i-1].c.progress-order[i].c.progress)*setup.length;
     if(dist<gap&&order[i].c.id!==director){gap=dist;subject=order[i];}
    }
    if(subject){director=subject.c.id;until=subject.c.progress+3/sectors;}
   }
   if(subject){bestId=subject.c.id;const pos=cars.get(bestId)!.shown;
    station=Math.floor((((pos%1)+1)%1)*sectors)%sectors;
    const ahead=pointAt(pts,pos+4/Math.max(1,setup.length)),q=pointAt(pts,pos),dx=wx(ahead.x)-wx(q.x),dz=wz(ahead.y)-wz(q.y),dist=Math.hypot(dx,dz)||1;
    best={x:subject.x,z:subject.z,hx:dx/dist,hz:dz/dist};
   }
  }
  followId=bestId;
  if(best){const e=Math.min(1,dt*3);let hx=follow.hx+(best.hx-follow.hx)*e,hz=follow.hz+(best.hz-follow.hz)*e;const h=Math.hypot(hx,hz);if(h<.2){hx=best.hx;hz=best.hz;}else{hx/=h;hz/=h;}follow={x:best.x,z:best.z,hx,hz};stage.focusX=best.x+(tv?best.hx*2:0);stage.focusZ=best.z+(tv?best.hz*2:0);}
  // cars cover a hundred metres or more between frames at race speed, far more than the rig's easing can keep up
  // with, and their positions are already eased above: the camera follows rigidly. The camera is placed now, so sizes and
  // labels are worked out from where it is this frame, not where it was last frame.
  stage.rig.jump();stage.rig.update(0,stage.focusX,stage.focusZ,stage.rig.camera.aspect);
  const {x:ex,y:ey,z:ez}=stage.rig.camera.position;
  for(const {c,car,x,z} of placed){
   const model=car.group,far=Math.hypot(ex-x,ey,ez-z),mark=isolate?1:Math.min(MARK_MAX,Math.max(1,far/MARK_FROM));
   car.setLite(stage.tier>=2||far>LITE_BEYOND);model.scale.setScalar(mark);model.visible=!isolate||c.id===followId;
   if(c.own){let l=labels.get(c.id);if(!l){l=document.createElement('div');l.className='match3d-label';l.setAttribute('translate','no');l.textContent=c.label;setup.container.appendChild(l);labels.set(c.id,l);}
    const p=stage.project(x,1.6*mark+.4,z);if(p&&!c.out&&model.visible){l.style.transform=`translate(-50%,-100%) translate(${p.x.toFixed(1)}px,${p.y.toFixed(1)}px)`;l.style.opacity='1';}else l.style.opacity='0';}
  }
  placed.length=0;
  // the near plane follows the camera's distance, so the ground layers keep enough depth precision far away
  const camera=stage.rig.camera,reach=Math.hypot(camera.position.x-stage.focusX,camera.position.y,camera.position.z-stage.focusZ),near=Math.max(.3,Math.min(40,reach*.012));
  if(Math.abs(camera.near-near)>near*.15){camera.near=near;camera.updateProjectionMatrix();}
  const w=f.wet>.25?1:0;if(w!==wet){wet=w;const c=w?rain:sky;stage.scene.background=c;stage.scene.fog=new Fog(c,(w?600:2200)+frame,(w?3200:7000)+frame);}
 }
 const stage=new Stage({container:setup.container,shots,camera:setup.camera,tier:setup.tier,giveUp:setup.giveUp,adapt:setup.adapt,frame:update,onTier:tier=>{for(const group of [upper,...galleries])group.count=tier<2?group.userData.fullSeats:group.userData.low;setup.onTier?.(tier);},onFail:setup.onFail});
 stage.rig.camera.far=Math.max(9000,frame*2.5);stage.rig.camera.updateProjectionMatrix();
 for(const group of [upper,...galleries])group.count=stage.tier<2?group.userData.fullSeats:group.userData.low;stage.scene.add(world);stage.start();
 return {
  setCamera(mode:string){stage.rig.setMode(mode);stage.rig.jump();},
  closeUp(view){
   isolate=!!view;
   if(!view){stage.rig.clearHighlight();stage.rig.jump();return;}
   const [along,across,height,reach]=({side:[0,1,1.5,8.6],front:[1,.08,1.5,8.8],rear:[-1,.08,1.9,8.8],three:[.75,.85,3.4,9.4]} as const)[view];
   stage.rig.reset();stage.rig.highlight((fx,fz,out)=>{const hx=follow.hx,hz=follow.hz,dx=along*hx-across*hz,dz=along*hz+across*hx,d=Math.hypot(dx,dz)||1;
    return Object.assign(out,{x:fx+dx/d*reach,y:height,z:fz+dz/d*reach,lookX:fx,lookY:.5,lookZ:fz,fov:34}) as Shot;},1e9);stage.rig.jump();
  },
  stats(){return {...stage.stats(),focus:`${stage.focusX.toFixed(1)},${stage.focusZ.toFixed(1)}`,followId,station,camera:stage.rig.getMode(),cars:cars.size,carTriangles:carTriangles(),liteTriangles:carTriangles(true)};},
  dispose(){for(const group of galleries)group.dispose();people.dispose();for(const l of labels.values())l.remove();labels.clear();for(const c of cars.values())c.car.dispose();cars.clear();stage.dispose();},
 };
}
