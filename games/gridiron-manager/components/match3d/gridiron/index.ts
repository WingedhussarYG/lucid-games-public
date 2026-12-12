// American football on the match3d core: a staged picture of the play the simulation has already decided.
// Positions come from the same placement function as the 2D field (components/play-placement.ts); nothing here
// feeds back into the simulation, so a match plays out identically in 2D, in 3D or unwatched.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Stage,FigureSet,buildVenue,motion,P,newPose,type Shot,type ShotMaker} from '../core';
import {BoxGeometry,CircleGeometry,CylinderGeometry,Group,Mesh,MeshBasicMaterial,MeshLambertMaterial,PlaneGeometry,SphereGeometry} from '../core/three';

/** One settled uniform per side (lib/kit-colours): helmet, jersey, pants, socks, numbers, and the club colour for the end zone. */
export type GridironUniform={helmet:string;jersey:string;pants:string;socks:string;number:string;team:string};
/** One frame of the play. Figures 0–10 are the offence, 11–21 the defence; x/y are field yards as drawn (0–120, 0–53.3). */
export type GridironFrame={
 /** Changes when another match (or a restart of this one) begins. */
 key:string;seq:number;
 points:Float32Array;ball:[number,number,number];
 /** true when the home side has the ball. */
 homeBall:boolean;attackRight:boolean;los:number;firstDown:number;live:boolean;finished:boolean;touchdown:boolean;
 carrier:number;ids:string[];numbers:(string|number)[];names:string[];
};
export type GridironSetup={lang?:string;container:HTMLElement;camera:string;tier?:number;giveUp?:boolean;adapt?:boolean;home:GridironUniform;away:GridironUniform;read:()=>GridironFrame|null;onTier?:(tier:number)=>void;onFail?:(reason:'slow'|'context')=>void};
export type GridironView={setCamera(mode:string):void;stats():Record<string,unknown>;dispose():void};
export const GRIDIRON_CAMERAS=['broadcast','tactical','endzone'] as const;

const YD=.9144,L=120*YD,W=53.33*YD,HALF=L/2;
const X=(x:number)=>(x-60)*YD,Z=(y:number)=>(y-26.665)*YD;
const clamp=(v:number,a:number,b:number)=>v<a?a:v>b?b:v;
const hash=(s:string)=>{let n=0;for(let i=0;i<s.length;i++)n=(n*31+s.charCodeAt(i))|0;return n>>>0;};
const SKIN=['#f0c8a8','#e0ac86','#c68e68','#9c6a48','#6e4a32'];

function paintField(home:string,away:string){return (g:CanvasRenderingContext2D)=>{
 const l=L/2,w=W/2,ez=10*YD;
 g.save();g.globalAlpha=.55;g.fillStyle=home;g.fillRect(-l,-w,ez,W);g.fillStyle=away;g.fillRect(l-ez,-w,ez,W);g.restore();
 g.strokeRect(-l,-w,L,W);
 for(let yd=10;yd<=110;yd+=5){const x=X(yd);g.lineWidth=yd%10===0?.16:.11;g.beginPath();g.moveTo(x,-w);g.lineTo(x,w);g.stroke();}
 g.lineWidth=.1;for(let yd=11;yd<110;yd++){if(yd%5===0)continue;const x=X(yd);for(const z of [-w+.3,-3.1,3.1,w-.3]){g.beginPath();g.moveTo(x,z-.3);g.lineTo(x,z+.3);g.stroke();}}
 g.font='bold 1.8px sans-serif';g.textAlign='center';g.textBaseline='middle';
 for(let yd=20;yd<=100;yd+=10){const n=String(Math.min(yd-10,110-yd));for(const [z,r] of [[w-11,0],[-w+11,Math.PI]] as const){g.save();g.translate(X(yd),z);g.rotate(r);g.fillText(n,0,0);g.restore();}}
};}

export function createGridironMatch3D(setup:GridironSetup):GridironView{
 const N=22,home=setup.home,away=setup.away;
 const venue=buildVenue({lang:setup.lang,length:L,width:W,margin:5,bands:12,colours:{surface:'#2f7d3a',band:'#35873f',surround:'#2a6c33'},paint:paintField(home.team,away.team),crowd:[home.team,away.team]});
 const figures=new FigureSet(N,1.25,'gridiron'),props=new Group();
 // goal posts at both end lines
 const yellow=new MeshLambertMaterial({color:'#f2cf3a'});
 for(const s of [-1,1]){const base=new Mesh(new CylinderGeometry(.12,.12,3.05,8),yellow);base.position.set(s*HALF,1.52,0);props.add(base);
  const bar=new Mesh(new CylinderGeometry(.08,.08,5.64,8),yellow);bar.rotation.x=Math.PI/2;bar.position.set(s*HALF,3.05,0);props.add(bar);
  for(const t of [-1,1]){const up=new Mesh(new CylinderGeometry(.06,.06,6,8),yellow);up.position.set(s*HALF,6.05,t*2.82);props.add(up);}}
 // line of scrimmage and line to gain
 const lineGeo=new PlaneGeometry(.28,W);lineGeo.rotateX(-Math.PI/2);
 const scrimmage=new Mesh(lineGeo,new MeshBasicMaterial({color:'#4aa8ff',transparent:true,opacity:.85,depthWrite:false})),gain=new Mesh(lineGeo,new MeshBasicMaterial({color:'#f8d269',transparent:true,opacity:.85,depthWrite:false}));
 scrimmage.position.y=gain.position.y=.03;props.add(scrimmage,gain);
 const ball=new Mesh(new SphereGeometry(.15,10,8),new MeshLambertMaterial({color:'#7a4422'}));ball.scale.set(1.9,1,1);props.add(ball);
 const disc=new CircleGeometry(.2,10);disc.rotateX(-Math.PI/2);const ballShadow=new Mesh(disc,new MeshBasicMaterial({color:0,transparent:true,opacity:.3,depthWrite:false}));props.add(ballShadow);
 const marker=new Mesh(new BoxGeometry(.3,1.6,.3),new MeshBasicMaterial({color:'#ff8a3a'}));marker.position.y=.8;props.add(marker);
 const label=document.createElement('div');label.className='match3d-label';label.setAttribute('translate','no');setup.container.appendChild(label);

 const x=figures.x,z=figures.z,yaw=figures.yaw,phase=new Float32Array(N),speed=new Float32Array(N),base=newPose();
 let key='',seq=-1,ids:string[]=[],numbers:(string|number)[]=[],homeBall=true,dir=1,cheer=0,bx=0,by=.2,bz=0;
 const kit=(i:number)=>{const offenseHome=homeBall,mine=i<11?offenseHome:!offenseHome,k=mine?home:away;return k;};
 // the helmet is drawn on the head
 const look=(i:number)=>{const k=kit(i),h=hash(ids[i]||'p'+i);return {shirt:k.jersey,sleeves:k.jersey,shorts:k.pants,socks:k.socks,skin:SKIN[h%SKIN.length],hair:k.helmet,number:numbers[i],numberColour:k.number};};
 function snap(f:GridironFrame){for(let i=0;i<N;i++){x[i]=X(f.points[i*2]);z[i]=Z(f.points[i*2+1]);speed[i]=0;yaw[i]=(i<11?dir:-dir)*Math.PI/2;}stage.rig.jump();}
 // cameras follow the ball; the end-zone shot sits behind the offence
 const shots:Record<string,ShotMaker>={
  broadcast:(fx,fz,o:Shot)=>{o.x=fx;o.y=26;o.z=fz*.3+50;o.lookX=fx;o.lookY=0;o.lookZ=fz*.5;o.fov=34;return o;},
  tactical:(fx,fz,o:Shot)=>{o.x=fx;o.y=82;o.z=fz+16;o.lookX=fx;o.lookY=0;o.lookZ=fz;o.fov=42;return o;},
  endzone:(fx,fz,o:Shot)=>{o.x=fx-dir*30;o.y=12;o.z=fz*.4;o.lookX=fx+dir*12;o.lookY=0;o.lookZ=fz*.6;o.fov=46;return o;},
 };
 function update(dt:number,time:number){
  const f=setup.read();if(!f){figures.commit();return;}
  const sideChange=f.homeBall!==homeBall;homeBall=f.homeBall;
  dir=f.attackRight?1:-1;
  if(f.key!==key||ids.length!==N||sideChange||f.ids.some((id,i)=>id!==ids[i])||f.numbers.some((n,i)=>n!==numbers[i])){ids=[...f.ids];numbers=[...f.numbers];for(let i=0;i<N;i++){figures.setLook(i,look(i));figures.show(i,!!ids[i]);}}
  if(f.key!==key||Math.abs(f.seq-seq)>1&&seq>=0){key=f.key;seq=f.seq;snap(f);}
  else if(f.seq!==seq)seq=f.seq;
  const follow=Math.min(1,dt*14);
  for(let i=0;i<N;i++){
   const tx=X(f.points[i*2]),tz=Z(f.points[i*2+1]),dx=(tx-x[i])*follow,dz=(tz-z[i])*follow;x[i]+=dx;z[i]+=dz;
   const v=Math.hypot(dx,dz)/Math.max(.001,dt);speed[i]+=(v-speed[i])*Math.min(1,dt*8);
   const face=speed[i]>.8?Math.atan2(dx,dz):(i<11?dir:-dir)*Math.PI/2;let turn=face-yaw[i];turn-=Math.round(turn/(Math.PI*2))*Math.PI*2;yaw[i]+=turn*Math.min(1,dt*9);
   const amount=clamp(speed[i]/8,0,1);phase[i]+=dt*(4.5+amount*7.5);const pose=figures.poses[i];motion.locomotion(base,phase[i],amount,time+i);
   // linemen in a stance before the snap
   if(amount<.05&&(i<5||i>=11&&i<15)){base[P.lean]=.5;base[P.hipL]=base[P.hipR]=.7;base[P.kneeL]=base[P.kneeR]=.9;base[P.y]=-.12;}
   if(f.touchdown&&i<11&&amount<.3)motion.cheer(base,time,i);
   pose.set(base);
  }
  const tbx=X(f.ball[0]),tbz=Z(f.ball[1]),tby=.2+f.ball[2]*YD*.6;bx+=(tbx-bx)*follow;bz+=(tbz-bz)*follow;by+=(tby-by)*follow;
  ball.position.set(bx,by,bz);ball.rotation.z=by>.5?Math.sin(time*6)*.4:0;ballShadow.position.set(bx,.035,bz);ballShadow.scale.setScalar(clamp(1-by*.06,.4,1));
  scrimmage.position.x=X(f.los);gain.position.x=X(f.firstDown);gain.visible=!f.finished;marker.position.set(X(f.firstDown),.8,W/2+1.2);
  if(f.touchdown)cheer=1;cheer=Math.max(0,cheer-dt*.25);venue.cheer(cheer,time);
  figures.commit();
  stage.focusX+=(clamp(bx,-HALF,HALF)-stage.focusX)*Math.min(1,dt*3);stage.focusZ+=(clamp(bz,-W/2,W/2)-stage.focusZ)*Math.min(1,dt*3);
  const c=f.carrier,name=f.live&&c>=0?f.names[c]:'';
  if(name){const p=stage.project(x[c],2.7,z[c]);if(p){label.textContent=(numbers[c]?numbers[c]+' ':'')+name;label.style.transform=`translate(-50%,-100%) translate(${p.x.toFixed(1)}px,${p.y.toFixed(1)}px)`;label.style.opacity='1';}else label.style.opacity='0';}else label.style.opacity='0';
 }
 const applyTier=(tier:number)=>{figures.setShadows(tier<2);ballShadow.visible=tier<2;venue.setCrowd(tier<2);};
 const stage=new Stage({container:setup.container,shots,camera:setup.camera,tier:setup.tier,giveUp:setup.giveUp,adapt:setup.adapt,frame:update,onTier:tier=>{applyTier(tier);setup.onTier?.(tier);},onFail:setup.onFail});
 stage.scene.add(venue.object,figures.object,props);applyTier(stage.tier);figures.size.fill(setup.camera==='tactical'?2:1.25);stage.start();
 return {
  setCamera:mode=>{stage.rig.setMode(mode);figures.size.fill(mode==='tactical'?2:1.25);},
  stats:()=>({...stage.stats(),seq,camera:stage.rig.getMode(),ball:[+bx.toFixed(2),+by.toFixed(2),+bz.toFixed(2)]}),
  dispose(){label.remove();stage.dispose();},
 };
}
