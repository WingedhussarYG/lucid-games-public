// Racing on the match3d core: a staged 3D picture of the race simulation. It only reads where each car is on the
// circuit (the same distance, lane and pit values the 2D map draws); nothing here feeds back into the race, so a race
// plays out identically whether it is watched in 2D, in 3D or not at all.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Stage,type Shot,type ShotMaker} from '../core';
import {BoxGeometry,BufferGeometry,Color,Float32BufferAttribute,Fog,Group,Mesh,MeshLambertMaterial,PlaneGeometry} from '../core/three';

export type RaceCar3D={id:string;/** Laps as a fraction: distance / circuit length (keeps growing, never wraps). */progress:number;/** Sideways offset in map units (lane or pit lane). */offset:number;colour:string;own:boolean;/** retired / disqualified cars are drawn faded and parked. */out:boolean;label:string};
export type RaceFrame={key:string;cars:RaceCar3D[];wet:number};
export type RaceSetup={container:HTMLElement;camera:string;tier?:number;giveUp?:boolean;adapt?:boolean;
 /** Circuit outline in the 2D map's units (1000 × 550 view box). */
 points:[number,number][];
 read:()=>RaceFrame|null;onTier?:(tier:number)=>void;onFail?:(reason:'slow'|'context')=>void};
export type RaceView={setCamera(mode:string):void;stats():Record<string,unknown>;dispose():void};
export const RACE_CAMERAS=['tv','chase','overview'] as const;

const S=.5,TRACK=11,PIT=5;
const wx=(x:number)=>(x-500)*S,wz=(y:number)=>(y-275)*S;
function pointAt(points:[number,number][],progress:number,offset=0){const n=points.length,p=((progress%1)+1)%1*n,i=Math.floor(p),f=p-i,a=points[i],b=points[(i+1)%n],dx=b[0]-a[0],dy=b[1]-a[1],d=Math.hypot(dx,dy)||1;return {x:a[0]+dx*f-dy/d*offset,y:a[1]+dy*f+dx/d*offset};}
/** A flat strip along a list of map points (closed or open), `width` metres wide, at height `y`. */
function ribbon(points:{x:number;y:number}[],width:number,y:number,closed:boolean){
 const pos:number[]=[],index:number[]=[],n=points.length;
 for(let i=0;i<n;i++){const a=points[closed?(i-1+n)%n:Math.max(0,i-1)],b=points[closed?(i+1)%n:Math.min(n-1,i+1)],dx=wx(b.x)-wx(a.x),dz=wz(b.y)-wz(a.y),d=Math.hypot(dx,dz)||1,nx=-dz/d*width/2,nz=dx/d*width/2,cx=wx(points[i].x),cz=wz(points[i].y);pos.push(cx+nx,y,cz+nz,cx-nx,y,cz-nz);}
 const segs=closed?n:n-1;for(let i=0;i<segs;i++){const a=i*2,b=((i+1)%n)*2;index.push(a,b,a+1,a+1,b,b+1);}
 const geo=new BufferGeometry();geo.setAttribute('position',new Float32BufferAttribute(pos,3));geo.setIndex(index);geo.computeVertexNormals();return geo;
}
function carModel(colour:string,shared:{dark:any;body:any;wing:any;nose:any}){
 const g=new Group(),paint=new MeshLambertMaterial({color:new Color(colour)});
 const body=new Mesh(shared.body,paint);body.position.y=.45;g.add(body);
 const nose=new Mesh(shared.nose,paint);nose.position.set(2.9,.35,0);g.add(nose);
 const rear=new Mesh(shared.wing,shared.dark);rear.position.set(-2.4,1,0);g.add(rear);
 const front=new Mesh(shared.wing,shared.dark);front.position.set(3.6,.18,0);front.scale.set(.6,.4,1.1);g.add(front);
 g.scale.setScalar(.75);
 return g;
}

export function createRace3D(setup:RaceSetup):RaceView{
 const pts=setup.points;
 let follow={x:0,z:0,hx:1,hz:0};
 const shots:Record<string,ShotMaker>={
  tv:(fx,fz,out)=>Object.assign(out,{x:fx+38,y:42,z:fz+52,lookX:fx,lookY:0,lookZ:fz,fov:30}) as Shot,
  chase:(fx,fz,out)=>Object.assign(out,{x:fx-follow.hx*16,y:6.5,z:fz-follow.hz*16,lookX:fx+follow.hx*12,lookY:1,lookZ:fz+follow.hz*12,fov:48}) as Shot,
  overview:(_fx,_fz,out)=>Object.assign(out,{x:0,y:330,z:250,lookX:0,lookY:0,lookZ:-10,fov:42}) as Shot,
 };
 const world=new Group();
 const grass=new Mesh(new PlaneGeometry(1500,1100),new MeshLambertMaterial({color:new Color('#3d6a3c')}));grass.rotation.x=-Math.PI/2;world.add(grass);
 const outline=pts.map(p=>({x:p[0],y:p[1]}));
 world.add(new Mesh(ribbon(outline,TRACK+2.4,.02,true),new MeshLambertMaterial({color:new Color('#d9dee2')})));
 world.add(new Mesh(ribbon(outline,TRACK,.04,true),new MeshLambertMaterial({color:new Color('#3a4248')})));
 const pit=Array.from({length:50},(_,i)=>pointAt(pts,.88+i/49*.18,Math.sin(i/49*Math.PI)*25));
 world.add(new Mesh(ribbon(pit,PIT,.03,false),new MeshLambertMaterial({color:new Color('#8d9a78')})));
 // start line and a grandstand along the start straight
 const s0=pointAt(pts,0),s1=pointAt(pts,.004),head=Math.atan2(wz(s1.y)-wz(s0.y),wx(s1.x)-wx(s0.x));
 const line=new Mesh(new BoxGeometry(1.2,.05,TRACK),new MeshLambertMaterial({color:new Color('#ffffff')}));line.position.set(wx(s0.x),.06,wz(s0.y));line.rotation.y=-head;world.add(line);
 const stand=new Mesh(new BoxGeometry(60,8,10),new MeshLambertMaterial({color:new Color('#56606a')}));const side={x:-Math.sin(head),z:Math.cos(head)};
 stand.position.set(wx(s0.x)+side.x*22,4,wz(s0.y)+side.z*22);stand.rotation.y=-head;world.add(stand);
 const shared={dark:new MeshLambertMaterial({color:new Color('#15191d')}),body:new BoxGeometry(4.6,.7,1.7),wing:new BoxGeometry(.5,.12,2.2),nose:new BoxGeometry(1.6,.35,.7)};
 const cars=new Map<string,{model:any;shown:number;faded:boolean}>(),labels=new Map<string,HTMLDivElement>();
 const cars3d=new Group();world.add(cars3d);
 let key='',wet=-1;const sky=new Color('#9fc4e0'),rain=new Color('#7d8a96');
 function update(dt:number){
  const f=setup.read();if(!f)return;
  if(f.key!==key){key=f.key;for(const c of cars.values())cars3d.remove(c.model);cars.clear();for(const l of labels.values())l.remove();labels.clear();}
  const k=Math.min(1,dt*10);let best:{x:number;z:number;hx:number;hz:number}|null=null,bestProgress=-1e9;
  for(const c of f.cars){
   let car=cars.get(c.id);if(!car){car={model:carModel(c.colour,shared),shown:c.progress,faded:false};cars.set(c.id,car);cars3d.add(car.model);}
   // the race state arrives ten times a second; ease towards it so the cars glide instead of stepping
   car.shown=Math.abs(c.progress-car.shown)>.05?c.progress:car.shown+(c.progress-car.shown)*k;
   const p=pointAt(pts,car.shown,c.offset),q=pointAt(pts,car.shown+.0015,c.offset),x=wx(p.x),z=wz(p.y),hx=wx(q.x)-x,hz=wz(q.y)-z,d=Math.hypot(hx,hz)||1;
   car.model.position.set(x,0,z);car.model.rotation.y=-Math.atan2(hz,hx);
   if(car.faded!==c.out){car.faded=c.out;car.model.traverse((m:any)=>{if(m.material&&m.material!==shared.dark){m.material.transparent=c.out;m.material.opacity=c.out?.35:1;}});}
   if(c.own&&!c.out&&c.progress>bestProgress){bestProgress=c.progress;best={x,z,hx:hx/d,hz:hz/d};}
   if(c.own){let l=labels.get(c.id);if(!l){l=document.createElement('div');l.className='match3d-label';l.setAttribute('translate','no');l.textContent=c.label;setup.container.appendChild(l);labels.set(c.id,l);}
    const s=stage.project(x,3.2,z);if(s&&!c.out){l.style.transform=`translate(-50%,-100%) translate(${s.x.toFixed(1)}px,${s.y.toFixed(1)}px)`;l.style.opacity='1';}else l.style.opacity='0';}
  }
  if(best){follow={x:best.x,z:best.z,hx:follow.hx+(best.hx-follow.hx)*Math.min(1,dt*3),hz:follow.hz+(best.hz-follow.hz)*Math.min(1,dt*3)};stage.focusX=best.x;stage.focusZ=best.z;}
  const w=f.wet>.25?1:0;if(w!==wet){wet=w;const c=w?rain:sky;stage.scene.background=c;stage.scene.fog=new Fog(c,w?260:420,w?700:1000);}
 }
 const stage=new Stage({container:setup.container,shots,camera:setup.camera,tier:setup.tier,giveUp:setup.giveUp,adapt:setup.adapt,frame:update,onTier:setup.onTier,onFail:setup.onFail});
 stage.scene.add(world);stage.start();
 return {
  setCamera(mode:string){stage.rig.setMode(mode);stage.rig.jump();},
  stats(){return {...stage.stats(),cars:cars.size};},
  dispose(){for(const l of labels.values())l.remove();labels.clear();stage.dispose();},
 };
}
