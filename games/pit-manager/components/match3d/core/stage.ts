// The frame: renderer, lights, the draw loop, quality steps and clean-up. A sport adds its venue, figures and
// a per-frame callback; everything else (pausing when hidden, resizing, reducing load on slow devices) is handled here.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Color,DirectionalLight,Fog,HemisphereLight,Scene,Vector3,WebGLRenderer} from './three';
import {CameraRig,type ShotMaker} from './camera';
import {PerfMonitor} from './perf';

export const TIERS=3;
export type StageOptions={
 container:HTMLElement;
 shots:Record<string,ShotMaker>;camera:string;
 background?:string;
 /** Quality step to start at (0 best … 2 lowest), e.g. the one a previous match ended on. */
 tier?:number;
 /** false disables the extra pixel budget reduction. */
 giveUp?:boolean;
 /** false also keeps the quality step fixed. */
 adapt?:boolean;
 /** Called once per drawn frame, before drawing. `dt` is capped at 50 ms. */
 frame:(dt:number,time:number)=>void;
 /** Detail changed: 0 best, 2 lowest. The sport switches its own extras (crowd, shadows) here. */
 onTier?:(tier:number)=>void;
 /** Permanent failure only. The slow reason is retained for API compatibility. */
 onFail?:(reason:'slow'|'context')=>void;
};

export class Stage{
 readonly scene=new Scene();readonly rig:CameraRig;readonly renderer:any;readonly canvas:HTMLCanvasElement;
 /** What the camera follows, in metres on the ground. */
 focusX=0;focusZ=0;
 readonly perf:PerfMonitor;
 private o:StageOptions;private raf=0;private last=0;private time=0;private hidden=false;private offscreen=false;private dead=false;
 private resizer:ResizeObserver|null=null;private watcher:IntersectionObserver|null=null;private width=0;private height=0;private v=new Vector3();
 private dirty=true;private reduced=false;private suspended=false;private recovering=0;
 private lastStill=0;private still:HTMLCanvasElement|null=null;private cover:HTMLImageElement|null=null;
 private drawn=0;private started=false;
 constructor(options:StageOptions){
  this.o=options;const box=options.container;
  // throws when WebGL is unavailable; the caller falls back to its 2D view
  this.renderer=new WebGLRenderer({antialias:!options.tier&&(window.devicePixelRatio||1)<2,alpha:false,powerPreference:'default'});
  this.canvas=this.renderer.domElement;this.canvas.style.cssText='display:block;width:100%;height:100%;outline:none';
  box.appendChild(this.canvas);
  const sky=new Color(options.background||'#9fc4e0');this.scene.background=sky;this.scene.fog=new Fog(sky,170,420);
  this.scene.add(new HemisphereLight(0xffffff,0x4b6a4b,2.1));const sun=new DirectionalLight(0xfff4e0,1.5);sun.position.set(-40,90,60);this.scene.add(sun);
  this.rig=new CameraRig(options.shots,options.camera);this.rig.attach(this.canvas);
  this.perf=new PerfMonitor({tiers:TIERS,adapt:options.adapt!==false,onTier:tier=>{this.applyTier(tier);options.onTier?.(tier);},onFail:()=>{if(options.giveUp!==false){this.reduced=true;this.dirty=true;}}},options.tier||0);
  this.applyTier(this.perf.tier);
  this.canvas.addEventListener('webglcontextlost',this.lost);
  this.canvas.addEventListener('webglcontextrestored',this.restored);
  document.addEventListener('visibilitychange',this.visibility);
  if(typeof ResizeObserver!=='undefined'){this.resizer=new ResizeObserver(()=>{this.dirty=true;});this.resizer.observe(box);}
  if(typeof IntersectionObserver!=='undefined'){this.watcher=new IntersectionObserver(entries=>{this.offscreen=!entries[entries.length-1].isIntersecting;this.wake();});this.watcher.observe(box);}
  this.hidden=document.hidden;
 }
 get tier(){return this.perf.tier;}
 /** Begins drawing; call once everything has been added to the scene. */
 start(){if(this.started||this.dead)return;this.started=true;if(!this.hidden)this.draw(0);this.wake();}
 /** Frames drawn so far and the last measured rate, for tests and diagnostics. */
 stats(){const info=this.renderer.info.render;return {frames:this.drawn,fps:this.perf.fps,tier:this.perf.tier,calls:info.calls,triangles:info.triangles,pixelRatio:this.renderer.getPixelRatio(),running:!!this.raf,view:this.rig.view(),cameraPosition:this.rig.camera.position.toArray().map((n:number)=>Math.round(n*10)/10).join(',')};}
 /** Screen position (CSS pixels inside the container) of a point in the world; null when behind the camera. */
 project(x:number,y:number,z:number){const p=this.v.set(x,y,z).project(this.rig.camera);return p.z>1?null:{x:(p.x*.5+.5)*this.width,y:(-p.y*.5+.5)*this.height};}
 private applyTier(_tier:number){this.dirty=true;}
 // Changing a WebGL canvas size clears it, even when assigning the old value.
 // Consume all observer notifications in a single resize immediately before rendering.
 private resize(){
  const box=this.o.container,w=box.clientWidth,h=box.clientHeight;
  if(!w||!h)return false;
  const tier=this.tier,budget=this.reduced?260000:tier===2?480000:tier===1?900000:1800000;
  const ratio=Math.min(window.devicePixelRatio||1,this.reduced?.55:tier===2?.78:tier===1?1.15:1.8,Math.sqrt(budget/(w*h)));
  if(w!==this.width||h!==this.height||Math.abs(this.renderer.getPixelRatio()-ratio)>.001){
   this.renderer.setDrawingBufferSize(w,h,ratio);this.width=w;this.height=h;
  }
  this.dirty=false;return true;
 }
 private visibility=()=>{this.hidden=document.hidden;this.dirty=true;this.wake();};
 // Keep one small unencoded still for device resets. No per-frame allocation or serialization.
 private remember(){
  if(this.time-this.lastStill<2&&this.still)return;
  this.lastStill=this.time;
  const thumb=this.still??document.createElement('canvas');
  try{
   if(!this.still){thumb.width=320;thumb.height=Math.max(1,Math.min(480,Math.round(320*this.height/this.width)));}
   const ctx=thumb.getContext('2d',{alpha:false});if(!ctx)return;
   ctx.drawImage(this.canvas,0,0,thumb.width,thumb.height);this.still=thumb;
  }catch{this.still=null;}
 }
 private lost=(e:Event)=>{
  e.preventDefault();if(this.dead||this.suspended)return;
  this.suspended=true;this.stop();
  if(this.still)try{
   const image=new Image();image.alt='';image.style.cssText='position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:1';
   image.src=this.still.toDataURL('image/jpeg',.83);this.o.container.appendChild(image);this.cover=image;
  }catch{}
  this.recovering=window.setTimeout(()=>{if(this.suspended&&!this.dead)this.fail('context');},15000);
 };
 private restored=()=>{
  if(this.dead||!this.suspended||!this.started)return;
  window.clearTimeout(this.recovering);this.suspended=false;
  this.dirty=true;this.last=0;this.lastStill=-2;this.wake();
 };
 private fail(reason:'slow'|'context'){if(this.dead)return;const report=this.o.onFail;this.started=false;this.stop();report?.(reason);}
 private wake(){const run=this.started&&!this.suspended&&!this.hidden&&!this.offscreen&&!this.dead;if(run&&!this.raf){this.last=0;this.perf.resume();this.raf=requestAnimationFrame(this.loop);}else if(!run)this.stop();}
 private stop(){if(this.raf)cancelAnimationFrame(this.raf);this.raf=0;}
 private loop=(now:number)=>{this.raf=0;if(this.dead||this.suspended||this.hidden||this.offscreen)return;const real=this.last?(now-this.last)/1000:.016;this.last=now;this.raf=requestAnimationFrame(this.loop);this.perf.frame(real);this.draw(Math.min(.05,real));};
 private draw(dt:number){if(this.dead||this.suspended||(this.dirty&&!this.resize()))return;this.time+=dt;this.o.frame(dt,this.time);this.rig.update(dt,this.focusX,this.focusZ,this.width/Math.max(1,this.height));this.renderer.render(this.scene,this.rig.camera);this.drawn++;this.cover?.remove();this.cover=null;this.remember();}
 /** Stops drawing and frees every GPU resource; the stage cannot be used afterwards. */
 dispose(){
  if(this.dead)return;this.stop();this.dead=true;
  window.clearTimeout(this.recovering);this.cover?.remove();this.cover=null;this.still=null;
  this.canvas.removeEventListener('webglcontextrestored',this.restored);
  this.canvas.removeEventListener('webglcontextlost',this.lost);document.removeEventListener('visibilitychange',this.visibility);
  this.resizer?.disconnect();this.watcher?.disconnect();this.rig.detach();
  this.scene.traverse((node:any)=>{if(node.isInstancedMesh)node.dispose?.();node.geometry?.dispose?.();const m=node.material;for(const one of Array.isArray(m)?m:m?[m]:[]){for(const key of Object.keys(one)){const value=one[key];if(value&&value.isTexture)value.dispose();}one.dispose?.();}});
  this.scene.clear();this.renderer.dispose();try{this.renderer.forceContextLoss();}catch{}
  this.canvas.remove();
 }
}
