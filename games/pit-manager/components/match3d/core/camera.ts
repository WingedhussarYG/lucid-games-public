// Camera work: named shots that follow a focus point, short highlight cuts, and touch/mouse control
// (drag = turn, pinch or wheel = zoom, two-finger twist = turn, double tap = reset).
/* eslint-disable @typescript-eslint/no-explicit-any */
import {PerspectiveCamera,Vector3} from './three';

export type Shot={x:number;y:number;z:number;lookX:number;lookY:number;lookZ:number;fov:number};
/** A shot is computed every frame from what the camera should watch (metres, ground plane). */
export type ShotMaker=(focusX:number,focusZ:number,out:Shot)=>Shot;
const blank=():Shot=>({x:0,y:40,z:60,lookX:0,lookY:0,lookZ:0,fov:35});

export class CameraRig{
 readonly camera=new PerspectiveCamera(35,16/9,.5,600);
 private shots:Record<string,ShotMaker>;private mode:string;
 private now=blank();private want=blank();private cut:{make:ShotMaker;until:number;ease:number}|null=null;
 private turn=0;private tilt=0;private zoom=1;private time=0;private snap=true;
 private pointers=new Map<number,{x:number;y:number}>();private pinch=0;private twist=0;private lastTap=0;
 private element:HTMLElement|null=null;private off:(()=>void)[]=[];private v=new Vector3();
 constructor(shots:Record<string,ShotMaker>,mode:string){this.shots=shots;this.mode=shots[mode]?mode:Object.keys(shots)[0];}
 setMode(mode:string){if(this.shots[mode]&&mode!==this.mode){this.mode=mode;this.reset();this.cut=null;}}
 getMode(){return this.mode;}
 /** The viewer's own adjustment: turn and tilt in radians, zoom factor; and whether a highlight shot is showing. */
 view(){return {turn:this.turn,tilt:this.tilt,zoom:this.zoom,highlight:!!this.cut};}
 reset(){this.turn=0;this.tilt=0;this.zoom=1;}
 /** Temporarily replaces the current shot, e.g. for a goal. */
 highlight(make:ShotMaker,seconds:number){this.cut={make,until:this.time+seconds,ease:.35};}
 clearHighlight(){this.cut=null;}
 jump(){this.snap=true;}
 update(dt:number,focusX:number,focusZ:number,aspect:number){
  this.time+=dt;if(this.cut&&this.time>this.cut.until)this.cut=null;
  (this.cut?this.cut.make:this.shots[this.mode])(focusX,focusZ,this.want);
  const k=this.snap?1:1-Math.exp(-dt*(this.cut?5:3.2)),a=this.now,b=this.want;this.snap=false;
  a.x+=(b.x-a.x)*k;a.y+=(b.y-a.y)*k;a.z+=(b.z-a.z)*k;a.lookX+=(b.lookX-a.lookX)*k;a.lookY+=(b.lookY-a.lookY)*k;a.lookZ+=(b.lookZ-a.lookZ)*k;a.fov+=(b.fov-a.fov)*k;
  // the viewer's own turn / tilt / zoom, applied around the point being watched
  let dx=a.x-a.lookX,dy=a.y-a.lookY,dz=a.z-a.lookZ;
  const cos=Math.cos(this.turn),sin=Math.sin(this.turn),rx=dx*cos-dz*sin,rz=dx*sin+dz*cos;dx=rx;dz=rz;
  const flat=Math.hypot(dx,dz)||1,distance=Math.hypot(flat,dy),angle=Math.max(this.mode==='tv'&&!this.tilt?.008:.12,Math.min(1.5,Math.atan2(dy,flat)+this.tilt)),reach=distance/this.zoom;
  dy=Math.sin(angle)*reach;const f=Math.cos(angle)*reach/flat;dx*=f;dz*=f;
  const camera=this.camera;camera.position.set(a.lookX+dx,a.lookY+dy,a.lookZ+dz);camera.lookAt(this.v.set(a.lookX,a.lookY,a.lookZ));
  // keep the horizontal view on narrow (portrait) screens by widening the vertical angle
  const fov=aspect<1.5?2*Math.atan(Math.tan(a.fov*Math.PI/360)*1.5/aspect)*180/Math.PI:a.fov;
  if(Math.abs(camera.fov-fov)>.01||Math.abs(camera.aspect-aspect)>.001){camera.fov=Math.min(100,fov);camera.aspect=aspect;camera.updateProjectionMatrix();}
 }
 /** Listens on the canvas. Vertical one-finger swipes are left to the page so it can still scroll. */
 attach(element:HTMLElement){
  this.detach();this.element=element;element.style.touchAction='pan-y';
  const on=(target:EventTarget,type:string,fn:(e:any)=>void,options?:AddEventListenerOptions)=>{target.addEventListener(type,fn,options);this.off.push(()=>target.removeEventListener(type,fn,options));};
  const gesture=()=>{const [a,b]=[...this.pointers.values()];return {distance:Math.hypot(a.x-b.x,a.y-b.y),angle:Math.atan2(b.y-a.y,b.x-a.x)};};
  on(element,'pointerdown',e=>{this.pointers.set(e.pointerId,{x:e.clientX,y:e.clientY});try{element.setPointerCapture(e.pointerId);}catch{}
   if(this.pointers.size===2){const s=gesture();this.pinch=s.distance;this.twist=s.angle;}
   if(this.pointers.size===1){const t=performance.now();if(t-this.lastTap<300){this.reset();this.lastTap=0;}else this.lastTap=t;}});
  on(element,'pointermove',e=>{const p=this.pointers.get(e.pointerId);if(!p)return;const dx=e.clientX-p.x,dy=e.clientY-p.y;p.x=e.clientX;p.y=e.clientY;
   if(Math.abs(dx)+Math.abs(dy)>3)this.lastTap=0;
   if(this.pointers.size===1){this.turn=Math.max(-1.4,Math.min(1.4,this.turn+dx*.006));if(e.pointerType!=='touch')this.tilt=Math.max(-.5,Math.min(.6,this.tilt+dy*.004));}
   else if(this.pointers.size===2){const s=gesture();if(this.pinch>0)this.zoom=Math.max(.6,Math.min(3,this.zoom*s.distance/this.pinch));let turn=s.angle-this.twist;if(turn>Math.PI)turn-=Math.PI*2;if(turn<-Math.PI)turn+=Math.PI*2;this.turn=Math.max(-1.4,Math.min(1.4,this.turn+turn));this.pinch=s.distance;this.twist=s.angle;}});
  const up=(e:any)=>{this.pointers.delete(e.pointerId);this.pinch=0;};
  on(element,'pointerup',up);on(element,'pointercancel',up);on(element,'lostpointercapture',up);
  on(element,'wheel',e=>{e.preventDefault();this.zoom=Math.max(.6,Math.min(3,this.zoom*Math.exp(-e.deltaY*.0012)));},{passive:false});
  // two fingers on the canvas are a zoom or a twist, never a page scroll
  on(element,'touchmove',e=>{if(e.touches.length>1)e.preventDefault();},{passive:false});
  on(element,'dblclick',()=>this.reset());
 }
 detach(){this.off.forEach(fn=>fn());this.off=[];this.pointers.clear();this.element=null;}
}
