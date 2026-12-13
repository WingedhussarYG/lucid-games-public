// Baseball on the match3d core: a staged picture of what the pitch-by-pitch engine reports. The engine is only read
// (the animation of the last pitch: kind, fielder, runners' paths); nothing here feeds back into it, so a game plays
// out identically whether it is watched in 2D, in 3D or not at all.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Stage,FigureSet,buildVenue,P,blend,newPose,motion,type Shot,type ShotMaker,type FigureLook} from '../core';
import {BoxGeometry,CircleGeometry,CylinderGeometry,Group,Mesh,MeshBasicMaterial,MeshLambertMaterial,SphereGeometry} from '../core/three';

export type BaseballPath={id:string;from:number;to:number;out?:boolean};
/** What the game hands over each frame. */
export type BaseballFrame={
 /** Changes when another game (or a replay) starts. */
 key:string;
 /** Pitch number; a new value starts the next staged pitch. */
 stamp:number;
 /** Seconds one pitch is staged for at the current speed. */
 duration:number;
 kind:string;field:number;bottom:boolean;score?:[number,number];inning?:number;fieldIds?:string[];numbers?:Map<string,number>;
 /** Runners on 1st-3rd when the pitch began, and the paths they (and the batter, from 0) ran. */
 startBases:(string|null)[];paths:BaseballPath[];
 /** Runners now, and the batter due up, for the time between pitches. */
 bases:(string|null)[];batter:string;nextBatter:string;finished:boolean;
};
/** One settled uniform per side: cap and batting helmet, jersey, pants, undershirt sleeves, socks, lettering. */
export type BaseballUniform={cap:string;helmet:string;jersey:string;pants:string;sleeves:string;socks:string;number:string};
export type BaseballSetup={
 lang?:string;container:HTMLElement;camera:string;tier?:number;giveUp?:boolean;adapt?:boolean;
 home:BaseballUniform;away:BaseballUniform;
 read:()=>BaseballFrame|null;
 onTier?:(tier:number)=>void;onFail?:(reason:'slow'|'context')=>void;
};
export type BaseballView={setCamera(mode:string):void;stats():Record<string,unknown>;dispose():void};
export const BASEBALL_CAMERAS=['broadcast','center','overhead'] as const;

// metres; home plate at (HX,0), +x towards centre field, +z towards first base
const HX=-55,BASE=27.43,D=BASE/Math.SQRT2,MOUND=18.44,LENGTH=140,WIDTH=152;
const fence=(a:number)=>100+22*Math.cos(2*a);
const clamp=(v:number,a:number,b:number)=>v<a?a:v>b?b:v;
const mix=(a:number,b:number,t:number)=>a+(b-a)*clamp(t,0,1);
const hash=(s:string)=>{let n=0;for(let i=0;i<s.length;i++)n=(n*31+s.charCodeAt(i))|0;n=Math.imul(n^(n>>>16),0x45d9f3b);return (n^(n>>>16))>>>0;};
const SKIN=['#f0c8a8','#e0ac86','#c68e68','#9c6a48','#6e4a32'],HAIR=['#1b1714','#2f221a','#5a3d28','#8a6a3c','#3a3a3e'];
const BASES:[number,number][]=[[HX,0],[HX+D,D],[HX+2*D,0],[HX+D,-D],[HX,0]];
// fielders in the engine's order: P, C, 1B, 2B, 3B, SS, LF, CF, RF
const SPOTS:[number,number][]=[[HX+MOUND,0],[HX-1.3,0],[HX+D+4,D-3],[HX+2*D+3,8],[HX+D+4,-D+3],[HX+2*D+3,-8],[HX+74,-44],[HX+92,0],[HX+74,44]];
const polar=(a:number,r:number):[number,number]=>[HX+Math.cos(a)*r,Math.sin(a)*r];

function paintField(g:CanvasRenderingContext2D){
 const wedge=(r:number)=>{g.beginPath();g.moveTo(HX,0);g.arc(HX,0,r,-Math.PI/4,Math.PI/4);g.closePath();};
 // beyond the fence
 g.fillStyle='#2b5a33';g.fillRect(-LENGTH/2,-WIDTH/2,LENGTH,WIDTH);
 g.fillStyle='#3f8f3c';g.beginPath();g.moveTo(HX,0);for(let i=0;i<=40;i++){const a=-Math.PI/4+i*Math.PI/80,r=fence(a)+6;g.lineTo(HX+Math.cos(a)*r,Math.sin(a)*r);}g.closePath();g.fill();
 // foul ground near the plate
 g.beginPath();g.arc(HX,0,26,Math.PI*.55,Math.PI*1.45);g.lineTo(HX,0);g.closePath();g.fill();
 // warning track
 g.fillStyle='#9c7650';g.beginPath();for(let i=0;i<=40;i++){const a=-Math.PI/4+i*Math.PI/80,r=fence(a);g.lineTo(HX+Math.cos(a)*r,Math.sin(a)*r);}for(let i=40;i>=0;i--){const a=-Math.PI/4+i*Math.PI/80,r=fence(a)-5;g.lineTo(HX+Math.cos(a)*r,Math.sin(a)*r);}g.closePath();g.fill();
 // infield dirt, grass square, mound, plate area
 g.fillStyle='#b9875a';g.save();wedge(200);g.clip();g.beginPath();g.arc(HX+MOUND,0,29,0,Math.PI*2);g.fill();g.restore();
 g.fillStyle='#48993f';g.beginPath();g.moveTo(HX+1.8,0);g.lineTo(HX+D,D-1.8);g.lineTo(HX+2*D-1.8,0);g.lineTo(HX+D,-D+1.8);g.closePath();g.fill();
 g.fillStyle='#b9875a';for(const [x,z] of BASES.slice(1,4)){g.beginPath();g.arc(x,z,2.8,0,Math.PI*2);g.fill();}
 g.beginPath();g.arc(HX+MOUND,0,2.75,0,Math.PI*2);g.fill();g.beginPath();g.arc(HX,0,3.96,0,Math.PI*2);g.fill();
 // Turf contrast, batter boxes, chalk and the pitching rubber.
 g.save();g.globalAlpha=.07;g.fillStyle='#e2f4de';g.beginPath();g.arc(HX,0,25,0,Math.PI*2);g.clip();
 for(let x=-20;x<30;x+=5)g.fillRect(HX+x,-25,2.5,50);
 g.restore();g.strokeStyle='#fff9f0';g.lineWidth=.068;
 for(const side of [-1,1])g.strokeRect(HX-.92,side*.87-.5,1.84,1);
 // lines, bases, plate
 g.strokeStyle='rgba(255,255,255,.92)';g.lineWidth=.12;
 for(const s of [-1,1]){g.beginPath();g.moveTo(HX,0);const r=fence(s*Math.PI/4);g.lineTo(HX+Math.cos(Math.PI/4)*r,s*Math.sin(Math.PI/4)*r);g.stroke();}
 g.strokeRect(HX-1.5,.55,1.8,1.2);g.strokeRect(HX-1.5,-1.75,1.8,1.2);
 g.fillStyle='#f4f4f0';for(const [x,z] of BASES.slice(1,4)){g.save();g.translate(x,z);g.rotate(Math.PI/4);g.fillRect(-.19,-.19,.38,.38);g.restore();}
 g.beginPath();g.moveTo(HX-.22,-.22);g.lineTo(HX,-.22);g.lineTo(HX+.22,0);g.lineTo(HX,.22);g.lineTo(HX-.22,.22);g.closePath();g.fill();
 g.fillRect(HX+MOUND-.08,-.3,.16,.6);
}
// the two uniforms arrive settled (home whites, visitors' road or alternate top: lib/kit-colours); fielders wear the
// cap, the batter and runners the batting helmet, both drawn on the head
function uniforms(home:BaseballUniform,away:BaseballUniform){
 const make=(u:BaseballUniform)=>({shirt:u.jersey,sleeves:u.sleeves,shorts:u.pants,socks:u.socks,numberColour:u.number,cap:u.cap,helmet:u.helmet});
 return {home:make(home),away:make(away),umpire:{shirt:'#1d2430',sleeves:'#1d2430',shorts:'#7a7f87',socks:'#1d2430',numberColour:'#1d2430',cap:'#1d2430',helmet:'#1d2430'}};
}

// poses not in the shared set
function stance(o:any,time:number){o.fill(0);o[P.y]=-.06;o[P.hipL]=o[P.hipR]=.32;o[P.kneeL]=o[P.kneeR]=.55;o[P.lean]=.2;o[P.sideL]=o[P.sideR]=.18;o[P.twist]=-.64;o[P.shL]=1.24;o[P.shR]=.87;o[P.armL]=-.8;o[P.armR]=-.36;o[P.elL]=1.14;o[P.elR]=1.77;o[P.spine]=Math.sin(time*2)*.02;return o;}
function swing(o:any,u:number,bunt:boolean){stance(o,0);if(bunt){o[P.twist]=0;o[P.shL]=o[P.shR]=1.35;o[P.elL]=o[P.elR]=.5;o[P.kneeL]=o[P.kneeR]=.8;return o;}const s=motion.smooth(u);o[P.twist]=mix(-.6,1.25,s);o[P.shL]=mix(1.1,1.5,s);o[P.shR]=mix(1.1,1.4,s);o[P.elL]=mix(1.5,.2,s);o[P.elR]=mix(1.5,.4,s);o[P.hipL]=mix(.32,.6,s);o[P.kneeR]=mix(.55,.9,s);return o;}
function delivery(o:any,u:number){o.fill(0);const lift=motion.envelope(u/.55,.5,.5),drive=motion.smooth((u-.45)/.25);o[P.hipL]=1.25*lift;o[P.kneeL]=1.5*lift;o[P.twist]=mix(-.7*lift,.6,drive);o[P.shR]=mix(-1.2*lift,2.4,drive)-.6*motion.smooth((u-.75)/.25);o[P.armR]=.5;o[P.elR]=mix(1.2,.3,drive);o[P.shL]=.6*lift-.3*drive;o[P.armL]=.4;o[P.lean]=.26*drive;o[P.spine]=.49*drive;o[P.hipL]+=.84*drive;o[P.kneeL]+=.53*drive;
 o[P.hipR]=-.86*drive;o[P.kneeR]=.72*drive;o[P.elL]=.9*lift+.16*drive;o[P.y]=-.135*drive;return o;}
function crouch(o:any,time:number){o.fill(0);o[P.y]=-.548;o[P.hipL]=o[P.hipR]=1.8;o[P.kneeL]=o[P.kneeR]=2.48;o[P.sideL]=o[P.sideR]=.73;o[P.lean]=.27;o[P.shL]=.9;o[P.elL]=.6;o[P.shR]=.3;o[P.spine]=Math.sin(time*1.5)*.02;return o;}
function throwing(o:any,u:number){o.fill(0);const s=motion.smooth(u);o[P.shR]=mix(-1.4,2.2,s);o[P.armR]=.4;o[P.elR]=mix(1.3,.2,s);o[P.twist]=mix(-.5,.5,s);o[P.hipL]=.4*(1-s);o[P.lean]=.25*s;return o;}
function catching(o:any,high:boolean){o.fill(0);o[P.shL]=high?2.7:1.2;o[P.shR]=high?2.5:1.0;o[P.elL]=o[P.elR]=.3;o[P.kneeL]=o[P.kneeR]=high?.1:.7;o[P.hipL]=o[P.hipR]=high?0:.5;o[P.y]=high?.05:-.12;o[P.lean]=high?-.05:.3;return o;}

const CONTACT=new Set(['single','double','triple','homer','ground','fly','doubleplay','sacrifice','error','foul']);
const GROUND=new Set(['ground','doubleplay','sacrifice']);
/** Where the ball goes and who fields it, from the engine's fielder number (the same rule as the 2D diamond). */
function play(kind:string,field:number){
 const ground=GROUND.has(kind),fielder=clamp(ground?field%4+2:field%3+6,2,8),spot=SPOTS[fielder],angle=Math.atan2(spot[1],spot[0]-HX);
 let target:[number,number]=[spot[0],spot[1]],height=2,carry=false;
 if(kind==='homer'){const a=clamp((field-5)*.16,-.68,.68);target=polar(a,fence(a)+14);height=30;}
 else if(kind==='fly'){target=[spot[0]-4,spot[1]];height=26;}
 else if(kind==='foul'){target=polar((field%2?1:-1)*(Math.PI/4+.35),45);height=14;}
 else if(ground){target=[spot[0]-3,spot[1]*.9];height=.35;}
 else if(kind==='single'){target=polar(angle,52);height=4;carry=true;}
 else if(kind==='double'){const a=angle+(field%2?.22:-.22);target=polar(clamp(a,-.72,.72),fence(a)-8);height=7;carry=true;}
 else if(kind==='triple'){const a=angle>0?.7:-.7;target=polar(a,fence(a)-5);height=6;carry=true;}
 else if(kind==='error'){target=[spot[0]-2,spot[1]];height=.4;}
 return {fielder,target,height,ground,carry};
}
function basePoint(from:number,to:number,u:number):[number,number]{
 const legs=Math.max(1,to-from),t=clamp(u,0,1)*legs,leg=Math.min(legs-1,Math.floor(t)),a=BASES[Math.min(4,from+leg)],b=BASES[Math.min(4,from+leg+1)],k=t-leg;
 return [mix(a[0],b[0],k),mix(a[1],b[1],k)];
}

import {signs} from '../core/terrace';
export function createBaseballMatch3D(setup:BaseballSetup):BaseballView{
 const venue=buildVenue({lang:setup.lang,length:LENGTH,width:WIDTH,margin:6,paint:paintField,colours:{surface:'#3f8f3c',band:'#48993f',surround:'#2b5a33'},crowd:[setup.home.sleeves,setup.away.sleeves]},setup.tier&&setup.tier>1?0:1);
 const props=new Group();
 // outfield wall
 const wall=new MeshLambertMaterial({color:'#1f3d2a'});
 for(let i=0;i<24;i++){const a0=-Math.PI/4+i*Math.PI/48,a1=a0+Math.PI/48,[x0,z0]=polar(a0,fence(a0)),[x1,z1]=polar(a1,fence(a1)),m=new Mesh(new BoxGeometry(Math.hypot(x1-x0,z1-z0)+.05,3,.4),wall);m.position.set((x0+x1)/2,1.5,(z0+z1)/2);m.rotation.y=-Math.atan2(z1-z0,x1-x0);props.add(m);}
 // mound bump and backstop
 const mound=new Mesh(new CylinderGeometry(2.6,2.9,.25,16),new MeshLambertMaterial({color:'#b9875a'}));mound.position.set(HX+MOUND,.12,0);props.add(mound);
 const backstop=new Mesh(new BoxGeometry(.4,1.55,38),new MeshLambertMaterial({color:'#173730'}));backstop.position.set(HX-20.6,.75,0);props.add(backstop);
 const sponsor=signs(setup.lang);sponsor.run(HX-20.35,19,HX-20.35,-19,.13,1.26,3.8);
 for(let i=0;i<24;i++){
  const u=-Math.PI/4+i*Math.PI/48,v=u+Math.PI/48;
  const [x,z]=polar(u,fence(u)-.29),[X,Z]=polar(v,fence(v)-.29);
  sponsor.run(X,Z,x,z,.52,1.95,9);
 }
 const ribbons=sponsor.build();props.add(ribbons);
 const rubber=new Mesh(new BoxGeometry(.18,.04,.68),new MeshBasicMaterial({color:'#fffdf4'}));
 rubber.position.set(HX+MOUND,.26,0);props.add(rubber);
 const ball=new Mesh(new SphereGeometry(.087,10,8),new MeshBasicMaterial({color:'#f6f6f2'}));props.add(ball);
 const ballShadow=new Mesh(new CircleGeometry(.22,10),new MeshBasicMaterial({color:0x000000,transparent:true,opacity:.3,depthWrite:false}));ballShadow.rotation.x=-Math.PI/2;props.add(ballShadow);
 const bat=new Mesh(new CylinderGeometry(.045,.019,1.04,8),new MeshLambertMaterial({color:'#c79a5b'}));bat.geometry.translate(0,.43,0);props.add(bat);
 const kit=uniforms(setup.home,setup.away);
 // 0-8 fielders, 9 batter, 10-12 runners on 1st-3rd, 13 plate umpire
 const N=14,BATTER=9,UMP=13,figures=new FigureSet(N,1.2,'baseball');
 const x=figures.x,z=figures.z,yaw=figures.yaw,phase=new Float32Array(N),pose=newPose(),extra=newPose();
 let stamp=-1,started=0,clock=0,key='',bx=HX+MOUND,by=1.8,bz=0,lastIds='';
 type Dress=Omit<FigureLook,'skin'|'hair'>&{cap:string;helmet:string};
 const look=(id:string,{cap,helmet,...k}:Dress,batting=false):FigureLook=>{const h=hash(id||'x');return {...k,skin:SKIN[h%SKIN.length],hair:(batting?helmet:cap)||HAIR[(h>>>4)%HAIR.length]};};
 const dress=(f:BaseballFrame,ids:string[])=>{
  const fielding=f.bottom?kit.away:kit.home,batting=f.bottom?kit.home:kit.away,sig=(f.bottom?'b':'t')+ids.join()+'|'+(f.fieldIds||[]).join();if(sig===lastIds)return;lastIds=sig;
  for(let i=0;i<9;i++){const id=f.fieldIds?.[i]||'f'+i;figures.setLook(i,{...look(id,fielding),number:f.numbers?.get(id)});}for(let i=9;i<13;i++)figures.setLook(i,{...look(ids[i-9]||'r'+i,batting,true),number:f.numbers?.get(ids[i-9])});figures.setLook(UMP,look('ump',kit.umpire));
 };
 // Broadcast cuts refer to the play phase, not distance from home.
 let shot='pitch',lensX=0,lensZ=0,air=0;
 const shots:Record<string,ShotMaker>={
  broadcast:(fx,fz,o:Shot)=>{
   if(shot==='pitch')return Object.assign(o,{x:HX+95,y:11.9,z:-10.1,lookX:HX+6,lookY:1.91,lookZ:-.32,fov:4.9});
   if(shot==='field'){
    const sign=lensZ>0?1:-1,reach=Math.hypot(lensX-HX+9,lensZ-sign*18);
    return Object.assign(o,{x:HX-9,y:10,z:sign*18,lookX:lensX,lookZ:lensZ,lookY:1.12,fov:clamp(650/reach,6,24)});
   }
   // High home follows the ball and opens just enough to keep its landing area in frame.
   return Object.assign(o,{x:HX-17,y:26,z:0,lookX:fx,lookY:air,lookZ:fz,
     fov:shot==='relay'?25:clamp(39-(fx-HX)*.195,17,40)});
  },
  center:(_fx,_fz,o:Shot)=>Object.assign(o,{x:HX+96,y:13,z:-5,lookX:HX+7,lookY:1.5,lookZ:0,fov:7.5}),
  overhead:(fx,fz,o:Shot)=>{o.x=HX+20;o.y=125;o.z=1;o.lookX=HX+42;o.lookY=0;o.lookZ=0;o.fov=50;return o;},
 };
 function stand(i:number,tx:number,tz:number,dt:number,face:number|null,limit=8){
  const dx=tx-x[i],dz=tz-z[i],d=Math.hypot(dx,dz),step=Math.min(d,limit*dt);if(d>.01){x[i]+=dx/d*step;z[i]+=dz/d*step;}
  const speed=dt>0?step/dt:0,want=speed>.6?Math.atan2(dx,dz):face??yaw[i];let turn=want-yaw[i];turn-=Math.round(turn/(Math.PI*2))*Math.PI*2;yaw[i]+=turn*Math.min(1,dt*10);
  phase[i]+=dt*(4.5+speed);return clamp(speed/8,0,1);
 }
 const towardsHome=(i:number)=>Math.atan2(HX-x[i],0-z[i]);
 function update(dt:number,time:number){
  const f=setup.read();if(!f){figures.commit();return;}
  if(f.score)venue.setScore(f.score[0],f.score[1],f.inning||1);
  if(f.key!==key){key=f.key;stamp=-1;for(let i=0;i<9;i++){x[i]=SPOTS[i][0];z[i]=SPOTS[i][1];}}
  if(f.stamp!==stamp){stamp=f.stamp;started=time;}
  clock=time;const u=f.stamp&&f.kind!=='ready'?clamp((clock-started)/Math.max(.2,f.duration),0,1):1;
  const active=u<1&&f.kind!=='ready'&&!f.finished,kind=active?f.kind:'idle',contact=CONTACT.has(kind);
  // during a pitch the runners of the moment it began; between pitches the runners now
  const runners=active?f.startBases:f.bases,batterId=active?f.batter:f.nextBatter;
  dress(f,[batterId,...runners.map(r=>r||'')]);
  const pl=contact?play(kind,f.field):null,flyT=(u-.22)/.38,fielder=pl?.fielder??-1;
  // ---- ball
  if(!active){bx=HX+MOUND-.4;by=1.4;bz=.3;}
  else if(u<.22){const t=clamp((u-.135)/.085,0,1);bx=mix(HX+MOUND-1.15,HX+.3,t);bz=mix(.36,0,t);by=mix(2.17,.86,t)+Math.sin(t*Math.PI)*.28;}
  else if(pl){
   if(u<.6){bx=mix(HX,pl.target[0],flyT);bz=mix(0,pl.target[1],flyT);by=pl.ground?.2+Math.abs(Math.sin(flyT*Math.PI*3))*(1-flyT)*.8:.8+Math.sin(flyT*Math.PI)*pl.height;}
   else if(kind==='homer'||kind==='foul'){bx=pl.target[0];bz=pl.target[1];by=.3;}
   else{const t=clamp((u-.72)/.24,0,1),to=pl.ground?BASES[1]:BASES[2];bx=mix(pl.target[0],to[0],t);bz=mix(pl.target[1],to[1],t);by=(pl.ground||pl.carry?mix(.45,1.5,(u-.6)/.12):1.5)+Math.sin(t*Math.PI)*2;}
  }
  else if(kind==='steal'||kind==='caught'){const t=clamp((u-.25)/.45,0,1);bx=mix(HX,BASES[2][0],t);bz=0;by=1.6+Math.sin(t*Math.PI)*2;}
  else{const t=(u-.22)/.78;bx=mix(HX-.6,HX+MOUND-1,motion.smooth(t));bz=0;by=1.2+Math.sin(clamp(t,0,1)*Math.PI)*3;}
  ball.position.set(bx,by,bz);ballShadow.position.set(bx,.04,bz);ballShadow.scale.setScalar(clamp(1-by*.05,.35,1));
  // ---- fielders
  for(let i=0;i<9;i++){
   const p=figures.poses[i];let tx=SPOTS[i][0],tz=SPOTS[i][1];
   if(active&&i===fielder&&u>=.22&&kind!=='homer'&&kind!=='foul'){tx=pl!.target[0];tz=pl!.target[1];}
   // Time-compress the approach with the replay, including at high playback speeds.
   const fields=active&&i===fielder&&u>=.22&&kind!=='homer'&&kind!=='foul';
   if(fields){
    const start=SPOTS[i],run=motion.smooth(clamp(flyT,0,1));
    x[i]=mix(start[0],tx,run);z[i]=mix(start[1],tz,run);
   }
   let amount=stand(i,tx,tz,dt,i===1?Math.PI/2:towardsHome(i),9);
   if(fields&&u<.58){yaw[i]=Math.atan2(tx-x[i],tz-z[i]);amount=.89;phase[i]+=dt*12;}
   if(i===0&&active&&u<.22){delivery(p,Math.min(1,u/.2));p[P.y]+=.21;continue;}
   if(i===1&&(!active||u<.25||!contact)){crouch(p,time);if(active&&u>.2&&u<.3){catching(extra,false);blend(p,p,extra,.4);}continue;}
   motion.locomotion(pose,phase[i],amount,time+i);
   if(amount<.15)blend(pose,pose,motion.ready(extra,time+i),i===0?.3:.6);
   if(active&&i===fielder&&u>.52&&u<.68)blend(pose,pose,catching(extra,!pl!.ground&&!pl!.carry),.8);
   if(active&&i===fielder&&fields&&u>=.65&&u<.8)blend(pose,pose,throwing(extra,(u-.65)/.15),.8);
   p.set(pose);if(!i)p[P.y]+=.21;
  }
  // ---- batter and runners
  const paths=active?f.paths:[];
  const on=(id:string|null)=>paths.find(q=>q.id===id);
  {const i=BATTER,me=on(f.batter),p=figures.poses[i];
   if(active&&me&&u>.3){const [tx,tz]=basePoint(me.from,me.to,(u-.3)/.62*(me.out?.85:1));const amount=stand(i,tx,tz,dt,null,30);motion.locomotion(pose,phase[i],Math.max(amount,.7),time);p.set(pose);figures.show(i,!(me.out&&u>.95));}
   else{x[i]=HX;z[i]=-1.1;yaw[i]=.55;figures.show(i,!f.finished&&!(active&&me&&me.to===4&&u>.95));const swingNow=active&&(contact||kind==='strike'&&f.stamp%2===1);if(swingNow&&u>.17)swing(p,clamp((u-.17)/.1,0,1),kind==='sacrifice');else stance(p,time);}
  }
  for(let b=0;b<3;b++){const i=10+b,id=runners[b],p=figures.poses[i];if(!id){figures.show(i,false);continue;}
   const me=on(id),[sx,sz]=BASES[b+1];
   if(me){const steal=kind==='steal'||kind==='caught',t=steal?u/.8:(u-.25)/.65,[tx,tz]=basePoint(me.from,me.to,t*(me.out?.85:1));const amount=stand(i,tx,tz,dt,null,30);motion.locomotion(pose,phase[i],Math.max(amount,t>0&&t<1?.75:0),time);p.set(pose);figures.show(i,!(u>.95&&(me.out||me.to===4)));}
   else{const lead=b<2?1.6:1.2,ax=sx+(BASES[b+2][0]-sx)/BASE*lead,az=sz+(BASES[b+2][1]-sz)/BASE*lead;stand(i,ax,az,1,towardsHome(i),30);x[i]=ax;z[i]=az;motion.ready(pose,time+b);p.set(pose);figures.show(i,true);}
  }
  {const i=UMP;x[i]=HX-2.6;z[i]=.08;yaw[i]=Math.PI/2;crouch(figures.poses[i],time);figures.poses[i][P.y]=-.25;figures.poses[i][P.kneeL]=figures.poses[i][P.kneeR]=1.2;figures.poses[i][P.hipL]=figures.poses[i][P.hipR]=.9;}
  figures.commit();
  if(active&&u<.135){
   const k=clamp((u-.117)/.018,0,1);
   ball.position.set(mix(figures.hand[0],bx,k),mix(figures.hand[1],by,k),mix(figures.hand[2],bz,k));
   ballShadow.position.set(ball.position.x,.04,ball.position.z);
  }
  // bat in the batter's hands
  const h=BATTER*3;bat.position.set(figures.hand[h],figures.hand[h+1],figures.hand[h+2]);const sw=figures.poses[BATTER][P.twist];bat.rotation.set(.19,yaw[BATTER]+sw+Math.PI/2,-.95-sw*.82,'YXZ');bat.visible=figures.x[BATTER]===HX&&!f.finished;
  venue.cheer(kind==='homer'&&u>.4?1:contact&&u>.4?.35:0,time);
  const steal=kind==='steal'||kind==='caught',retrievable=pl&&kind!=='homer'&&kind!=='foul';
  shot=active&&u>.22&&pl ? (retrievable&&u>=.55&&u<.735?'field':retrievable&&u>=.735?'relay':'flight')
    :active&&steal&&u>.25?'relay':'pitch';
  lensX=pl?x[fielder]:bx;lensZ=pl?z[fielder]:bz;
  const lead=pl&&shot==='flight'?Math.min(.15,Math.max(0,.6-u)):0;
  stage.focusX=pl?mix(bx,pl.target[0],lead):bx;stage.focusZ=pl?mix(bz,pl.target[1],lead):bz;
  air=Math.max(1,by*.79);
  if(stage.rig.getMode()==='broadcast')stage.rig.jump();
  ball.scale.setScalar(shot==='flight'?1.7:shot==='relay'?1.35:1);
 }
 const applyTier=(tier:number)=>{figures.setShadows(tier<2);ballShadow.visible=tier<2;venue.setCrowd(tier<2);};
 const stage=new Stage({container:setup.container,shots,camera:setup.camera,tier:setup.tier,giveUp:setup.giveUp,adapt:setup.adapt,background:'#9fc4e0',frame:update,onTier:tier=>{applyTier(tier);setup.onTier?.(tier);},onFail:setup.onFail});
 stage.scene.add(venue.object,figures.object,props);applyTier(stage.tier);stage.focusX=HX+MOUND*.5;stage.start();
 return {
  setCamera:mode=>{stage.rig.setMode(mode);stage.rig.jump();},
  stats:()=>({...stage.stats(),stamp,shot,camera:stage.rig.getMode(),ball:[+bx.toFixed(2),+by.toFixed(2),+bz.toFixed(2)]}),
  dispose(){stage.dispose();},
 };
}
