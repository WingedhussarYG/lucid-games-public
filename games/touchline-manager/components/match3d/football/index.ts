// Football on the match3d core: a staged picture of what the minute-by-minute simulation reports.
// The simulation is only read (ball zone, player in possession, the minute's events); nothing here feeds back
// into it, so a match plays out identically whether it is watched in 2D, in 3D or not at all.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Stage,FigureSet,buildVenue,P,blend,newPose,motion,type Shot,type ShotMaker,type FigureLook} from '../core';
import {BoxGeometry,CanvasTexture,CircleGeometry,Color,CylinderGeometry,DoubleSide,Group,Mesh,MeshBasicMaterial,MeshLambertMaterial,PlaneGeometry,RepeatWrapping,RingGeometry,SRGBColorSpace,SphereGeometry} from '../core/three';

/** One settled strip per side (see lib/kit-colours): shirt, sleeves, shorts, socks and shirt-number colour. */
export type FootballKit={shirt:string;sleeves?:string;shorts:string;socks:string;number:string};
export type FootballEvent={kind:string;side?:'h'|'a';saved?:boolean;red?:boolean};
/** What the game hands over each frame. Figures 0–10 are the home side, 11–21 the away side (0 and 11 keep goal). */
export type FootballFrame={
 /** Changes when another match (or a replay of this one) starts. */
 key:string;
 minute:number;finished:boolean;half:boolean;running:boolean;speed:number;
 /** Ball zone and figure in possession, as the simulation gives them (pitch percentages). */
 ballX:number;ballY:number;owner:number;
 score:[number,number];
 /** Where each figure wants to stand: x, y pairs in pitch percentages, from the same function as the 2D view. */
 targets:Float32Array;
 /** Events of the current minute. */
 events:FootballEvent[];
 ids:string[];numbers:(string|number)[];names:string[];
};
export type FootballSetup={
 lang?:string;container:HTMLElement;camera:string;tier?:number;giveUp?:boolean;adapt?:boolean;
 home:FootballKit;away:FootballKit;
 /** The end the viewer's own team defends, for the behind-the-goal camera: -1 = home end, 1 = away end. */
 ownEnd:number;
 read:()=>FootballFrame|null;
 onTier?:(tier:number)=>void;onFail?:(reason:'slow'|'context')=>void;
};
export type FootballView={setCamera(mode:string):void;stats():Record<string,unknown>;dispose():void};
export const FOOTBALL_CAMERAS=['broadcast','tactical','goal'] as const;

const LENGTH=105,WIDTH=68,HALF=LENGTH/2,R=.17,GOAL=3.66,BAR=2.44;
const X=(p:number)=>(p-50)*LENGTH/100,Z=(p:number)=>(p-50)*WIDTH/100;
const clamp=(v:number,a:number,b:number)=>v<a?a:v>b?b:v;
const mix=(a:number,b:number,t:number)=>a+(b-a)*t;
const hash=(n:number)=>{let x=(n|0)*0x45d9f3b;x=(x^(x>>>16))*0x45d9f3b;x^=x>>>16;return x>>>0;};
const text=(s:string)=>{let n=0;for(let i=0;i<s.length;i++)n=(n*31+s.charCodeAt(i))|0;return hash(n);};
const SKIN=['#f0c8a8','#e0ac86','#c68e68','#9c6a48','#6e4a32'],HAIR=['#1b1714','#2f221a','#5a3d28','#8a6a3c','#3a3a3e','#c8a45c'];

function paintPitch(g:CanvasRenderingContext2D){
 const l=LENGTH/2,w=WIDTH/2;
 g.strokeRect(-l,-w,LENGTH,WIDTH);g.beginPath();g.moveTo(0,-w);g.lineTo(0,w);g.stroke();
 g.beginPath();g.arc(0,0,9.15,0,Math.PI*2);g.stroke();g.beginPath();g.arc(0,0,.25,0,Math.PI*2);g.fill();
 for(const s of [-1,1]){
  g.strokeRect(s>0?l-16.5:-l,-20.16,16.5,40.32);g.strokeRect(s>0?l-5.5:-l,-9.16,5.5,18.32);
  g.beginPath();g.arc(s*(l-11),0,.22,0,Math.PI*2);g.fill();
  g.beginPath();const a=Math.acos(5.5/9.15);g.arc(s*(l-11),0,9.15,s>0?Math.PI-a:-a,s>0?Math.PI+a:a);g.stroke();
  for(const t of [-1,1]){g.beginPath();const cx=s*l,cy=t*w,start=s>0?(t>0?Math.PI:Math.PI/2):(t>0?-Math.PI/2:0);g.arc(cx,cy,1,start,start+Math.PI/2);g.stroke();}
 }
}
function netTexture(){const c=document.createElement('canvas');c.width=c.height=32;const g=c.getContext('2d')!;g.strokeStyle='rgba(255,255,255,.75)';g.lineWidth=2;g.strokeRect(0,0,32,32);const t=new CanvasTexture(c);t.wrapS=t.wrapT=RepeatWrapping;return t;}
function ballTexture(){const c=document.createElement('canvas');c.width=64;c.height=32;const g=c.getContext('2d')!;g.fillStyle='#f6f6f2';g.fillRect(0,0,64,32);g.fillStyle='#22252b';for(let i=0;i<8;i++){g.beginPath();g.arc(4+i*8,i%2?10:22,3.2,0,Math.PI*2);g.fill();}const t=new CanvasTexture(c);t.colorSpace=SRGBColorSpace;return t;}
const luminance=(c:any)=>.299*c.r+.587*c.g+.114*c.b;
function kits(home:FootballKit,away:FootballKit){
 const c=(css:string|undefined,fallback:string)=>{const k=new Color(fallback);try{if(css)k.set(css);}catch{}return k;};
 const far=(a:any,b:any)=>Math.hypot(a.r-b.r,a.g-b.g,a.b-b.b);
 const css=(k:any)=>'#'+k.getHexString();
 const make=(shirt:any,second:any)=>{const shorts=far(shirt,second)>.25?second:shirt.clone().multiplyScalar(.55);return {shirt:css(shirt),shorts:css(shorts),socks:css(shirt),numberColour:luminance(shirt.clone().convertLinearToSRGB())>.55?'#14171c':'#ffffff'};};
 // the two outfield strips arrive already settled (clash rule in lib/kit-colours); goalkeepers and officials are
 // picked here so that they stand apart from both strips and from each other
 const strip=(k:FootballKit,fallback:string)=>{const shirt=css(c(k.shirt,fallback));return {shirt,sleeves:css(c(k.sleeves||shirt,shirt)),shorts:css(c(k.shorts,shirt)),socks:css(c(k.socks,shirt)),numberColour:css(c(k.number,'#ffffff'))};};
 const homeKit=strip(home,'#b5343c'),awayKit=strip(away,'#2c5fa8');
 const h1=c(homeKit.shirt,'#b5343c'),shirt=c(awayKit.shirt,'#2c5fa8');
 const pick=(options:string[],avoid:any[]=[])=>options.map(o=>c(o,o)).sort((p,q)=>Math.min(far(q,h1),far(q,shirt),...avoid.map(a=>far(q,a)))-Math.min(far(p,h1),far(p,shirt),...avoid.map(a=>far(p,a))))[0];
 const k1=pick(['#e7c62e','#36c98a','#f08a24','#8d5bd6']),k2=pick(['#f08a24','#8d5bd6','#36c98a','#e7c62e'].filter(o=>'#'+c(o,o).getHexString()!==css(k1)),[k1]);
 const official=pick(['#15181d','#3fd0d8','#f2e04a'],[k1,k2]);
 return {home:homeKit,away:awayKit,keeperHome:make(k1,k1.clone().multiplyScalar(.6)),keeperAway:make(k2,k2.clone().multiplyScalar(.6)),official:make(official,c('#15181d','#15181d'))};
}

type Act={kind:'kick'|'slide'|'fall'|'dive'|'cheer'|'knee'|'despair'|'armUp'|'armRun';t:number;dur:number;dir:number;delay:number};
type Over={x:number;z:number;speed:number};
type Sequence={update(dt:number):boolean;goal?:boolean};

export function createFootballMatch3D(setup:FootballSetup):FootballView{
 const N=25,REF=22,KIT=kits(setup.home,setup.away);
 const venue=buildVenue({lang:setup.lang,length:LENGTH,width:WIDTH,margin:6,bands:14,paint:paintPitch,crowd:[KIT.home.shirt,KIT.away.shirt]});
 const figures=new FigureSet(N);
 // goals, corner flags, ball, possession ring, card
 const props=new Group(),white=new MeshLambertMaterial({color:'#f4f4f4'}),net=new MeshBasicMaterial({map:netTexture(),transparent:true,opacity:.55,side:DoubleSide,depthWrite:false});
 for(const s of [-1,1]){
  const post=(z:number)=>{const m=new Mesh(new CylinderGeometry(.07,.07,BAR,8),white);m.position.set(s*HALF,BAR/2,z);props.add(m);};post(-GOAL);post(GOAL);
  const bar=new Mesh(new CylinderGeometry(.07,.07,GOAL*2,8),white);bar.rotation.x=Math.PI/2;bar.position.set(s*HALF,BAR,0);props.add(bar);
  const panel=(w:number,h:number,repeatX:number,repeatY:number)=>{const g=new PlaneGeometry(w,h),uv=g.attributes.uv;for(let i=0;i<uv.count;i++)uv.setXY(i,uv.getX(i)*repeatX,uv.getY(i)*repeatY);return new Mesh(g,net);};
  const back=panel(GOAL*2,BAR,24,8);back.rotation.y=Math.PI/2;back.position.set(s*(HALF+2),BAR/2,0);props.add(back);
  const top=panel(2,GOAL*2,7,24);top.rotation.x=-Math.PI/2;top.position.set(s*(HALF+1),BAR,0);props.add(top);
  for(const t of [-1,1]){const side=panel(2,BAR,7,8);side.position.set(s*(HALF+1),BAR/2,t*GOAL);props.add(side);
   const flag=new Mesh(new CylinderGeometry(.03,.03,1.5,5),white);flag.position.set(s*HALF,.75,t*WIDTH/2);props.add(flag);
   const cloth=new Mesh(new BoxGeometry(.4,.28,.02),new MeshBasicMaterial({color:'#e8c33a'}));cloth.position.set(s*HALF-s*.2,1.36,t*WIDTH/2);props.add(cloth);}
 }
 const ball=new Mesh(new SphereGeometry(R,12,9),new MeshLambertMaterial({map:ballTexture()}));props.add(ball);
 const disc=new CircleGeometry(.24,10);disc.rotateX(-Math.PI/2);const ballShadow=new Mesh(disc,new MeshBasicMaterial({color:0,transparent:true,opacity:.3,depthWrite:false}));props.add(ballShadow);
 const ringShape=new RingGeometry(.62,.8,20);ringShape.rotateX(-Math.PI/2);const ring=new Mesh(ringShape,new MeshBasicMaterial({color:'#ffe66b',transparent:true,opacity:.85,depthWrite:false}));ring.position.y=.04;props.add(ring);
 const card=new Mesh(new BoxGeometry(.16,.22,.02),new MeshBasicMaterial({color:'#f5d21c'}));card.visible=false;props.add(card);
 // name of the player on the ball, drawn by the page over the canvas
 const label=document.createElement('div');label.className='match3d-label';label.setAttribute('translate','no');setup.container.appendChild(label);

 // ---- state ----
 const x=figures.x,z=figures.z,yaw=figures.yaw,vx=new Float32Array(N),vz=new Float32Array(N),phase=new Float32Array(N);
 const acts:(Act|null)[]=Array(N).fill(null),over:(Over|null)[]=Array(N).fill(null),tx=new Float32Array(N),tz=new Float32Array(N);
 const base=newPose(),extra=newPose();
 let key='',minute=-1,owner=0,ids:string[]=[],numbers:(string|number)[]=[],queue:Sequence[]=[],sequence:Sequence|null=null,finishedAt=-1,cheerLevel=0;
 let bx=0,by=R,bz=0,spin=0,scoredSide=0;
 let flight:{fx:number;fz:number;t:number;dur:number;height:number}|null=null;
 let frame:FootballFrame|null=null,now=0,k=1,pace=1;
 const dirOf=(i:number)=>i<11?1:-1,keeperOf=(side:number)=>side>0?11:0;

 const look=(i:number):FigureLook=>{const h=text(ids[i]||'p'+i),keeper=i%11===0,kit=keeper?(i<11?KIT.keeperHome:KIT.keeperAway):(i<11?KIT.home:KIT.away);return {...kit,skin:SKIN[h%SKIN.length],hair:HAIR[(h>>>4)%HAIR.length],number:numbers[i]};};
 for(const i of [22,23,24]){figures.setLook(i,{...KIT.official,skin:SKIN[(i*3)%SKIN.length],hair:HAIR[i%HAIR.length],number:''});}
 const act=(i:number,kind:Act['kind'],dur:number,dir=1,delay=0)=>{acts[i]={kind,t:0,dur:Math.max(.12,dur),dir,delay};};

 function snap(f:FootballFrame){
  for(let i=0;i<22;i++){x[i]=X(f.targets[i*2]);z[i]=Z(f.targets[i*2+1]);vx[i]=vz[i]=0;yaw[i]=i<11?Math.PI/2:-Math.PI/2;acts[i]=null;}
  x[REF]=-6;z[REF]=6;x[23]=20;z[23]=-WIDTH/2-1.4;x[24]=-20;z[24]=WIDTH/2+1.4;for(const i of [22,23,24]){vx[i]=vz[i]=0;acts[i]=null;}
  owner=clamp(f.owner|0,0,21);bx=X(f.ballX);bz=Z(f.ballY);by=R;flight=null;queue=[];sequence=null;card.visible=false;cheerLevel=0;stage.rig.clearHighlight();stage.rig.jump();
 }
 function pass(to:number){const tick=1/Math.max(1,frame?.speed||4),dist=Math.hypot(x[to]-bx,z[to]-bz);flight={fx:bx,fz:bz,t:0,dur:clamp(dist/26,.12,Math.max(.16,tick*.75)),height:dist>22?dist*.11:dist>12?.5:0};}

 // ---- staged sequences ----
 function shot(side:number,shooter:number,outcome:'goal'|'saved'|'wide',seed:number):Sequence{
  const goalX=side*HALF,keeper=keeperOf(side),h=hash(seed),sign=h&1?1:-1;
  const spotX=goalX-side*(12+h%11),spotZ=clamp(z[shooter],-14,14);
  const over_=outcome==='wide'&&(h>>>3)%3===0;
  const aimZ=outcome==='goal'?sign*(.9+(h>>>5)%24/10):outcome==='saved'?sign*(.5+(h>>>5)%20/10):over_?sign*((h>>>5)%20/10):sign*(4.5+(h>>>5)%25/10);
  const aimY=outcome==='wide'&&over_?3.1+(h>>>9)%10/10:.35+(h>>>9)%(outcome==='goal'?17:12)/10;
  const corner=outcome==='saved'&&(h>>>12)%3===0;
  const runUp=Math.max(.2,.55*k),fly=Math.max(.2,.5*k),after=Math.max(.2,.4*k),kickTime=Math.max(.22,.42*k);
  let t=0,released=false,sx=0,sz=0,dived=false,done=false;
  stage.rig.highlight((fx,fz,out)=>shotView(out,side,spotZ>=0?1:-1),runUp+fly+after+.25);
  return {goal:outcome==='goal',update(dt){
   t+=dt;
   over[keeper]={x:goalX-side*.9,z:released?(outcome==='goal'?aimZ*.4:outcome==='saved'?aimZ:aimZ*.3):spotZ*.08,speed:released?9:6};
   if(t<runUp){over[shooter]={x:spotX,z:spotZ,speed:16};bx=mix(bx,x[shooter]+side*.6,Math.min(1,dt*16));bz=mix(bz,z[shooter],Math.min(1,dt*16));by=R;if(t>runUp-kickTime*.5&&acts[shooter]?.kind!=='kick')act(shooter,'kick',kickTime);return false;}
   if(!released){released=true;sx=bx;sz=bz;yaw[shooter]=Math.atan2(goalX-x[shooter],aimZ-z[shooter]);if(acts[shooter]?.kind!=='kick')act(shooter,'kick',kickTime);acts[shooter]!.t=Math.max(acts[shooter]!.t,kickTime*.5);}
   over[shooter]={x:x[shooter],z:z[shooter],speed:1};
   const u=(t-runUp)/fly;
   if(!dived&&u>.15){dived=true;const left=Math.cos(yaw[keeper])*0+(-Math.sin(yaw[keeper]))*(aimZ-z[keeper]);act(keeper,'dive',fly+after,left>0?-1:1);if(outcome!=='goal'&&!over_)void 0;}
   if(u<1){bx=mix(sx,goalX,u);bz=mix(sz,aimZ,u);by=mix(R,aimY,u)+1.1*u*(1-u);return false;}
   const w=clamp((t-runUp-fly)/after,0,1);
   if(outcome==='goal'){bx=goalX+side*1.5*w;bz=aimZ;by=mix(aimY,R,w);}
   else if(outcome==='saved'){if(corner){bx=goalX+side*2.2*w;bz=aimZ+sign*5*w;by=mix(aimY,R,w)+.8*w*(1-w);}else{bx=mix(goalX,x[keeper],w);bz=mix(aimZ,z[keeper],w);by=mix(aimY,.5,w);}}
   else{bx=goalX+side*5*w;bz=aimZ+sign*w;by=Math.max(R,mix(aimY,R,w));}
   if(w<1||done)return false;done=true;
   if(outcome==='goal'){scoredSide=side;queue.unshift(celebrate(side,shooter,h));}
   else{act(shooter,'despair',Math.max(.5,1.1*k));if(corner)queue.unshift(cornerKick(side,sign,h));else if(outcome==='wide'){bx=goalX-side*5.5;bz=sign*-3;by=R;}}
   return true;
  }};
 }
 function celebrate(side:number,scorer:number,h:number):Sequence{
  const total=clamp(2.8*k,.7,2.8),zs=Math.abs(z[scorer])<8?1:Math.sign(z[scorer]),cx=side*43,cz=zs*30,first=side>0?0:11,keeper=keeperOf(side);
  const mates=Array.from({length:10},(_,j)=>first+1+j).filter(i=>i!==scorer).sort((a,b)=>Math.hypot(x[a]-x[scorer],z[a]-z[scorer])-Math.hypot(x[b]-x[scorer],z[b]-z[scorer]));
  const losers=Array.from({length:10},(_,j)=>(side>0?11:0)+1+j).sort((a,b)=>Math.abs(x[a]-side*HALF)-Math.abs(x[b]-side*HALF)).slice(0,3);
  let t=0;cheerLevel=1;
  act(scorer,'armRun',total*.6);act(keeper,'fall',Math.max(.5,total*.5));losers.forEach((i,j)=>act(i,'despair',Math.max(.5,total*.7),1,j*.12));
  stage.rig.highlight((fx,fz,out)=>{out.x=mix(x[scorer],cx,.5)+side*6;out.y=4.2;out.z=cz+zs*8;out.lookX=x[scorer];out.lookY=1.2;out.lookZ=z[scorer];out.fov=30;return out;},total+.2);
  return {goal:true,update(dt){
   t+=dt;const u=t/total;cheerLevel=1-.5*u;
   bx=side*(HALF+1.5);by=R;
   over[scorer]={x:cx,z:cz,speed:9.5};
   if(u>.6&&acts[scorer]?.kind!=='knee'&&acts[scorer]?.kind!=='cheer')act(scorer,h&2?'knee':'cheer',total*.4+.3);
   mates.forEach((i,j)=>{if(j<5){const a=j*1.26+1;over[i]={x:x[scorer]+Math.cos(a)*1.7-side*1.2,z:z[scorer]+Math.sin(a)*1.7,speed:10.5};if(Math.hypot(x[i]-x[scorer],z[i]-z[scorer])<3.4&&!acts[i])act(i,'cheer',total-t+.2,j);}else if(!acts[i]&&u<.5)act(i,'cheer',total*.5,j);});
   if(u<1)return false;
   bx=0;bz=0;by=R;scoredSide=0;return true;
  }};
 }
 function cornerKick(side:number,zs:number,h:number):Sequence{
  const total=clamp(2*k,.8,2),kx=side*(HALF-.4),kz=zs*(WIDTH/2-.4),first=side>0?0:11,other=side>0?11:0;
  const attackers=Array.from({length:10},(_,j)=>first+1+j),taker=[...attackers].sort((a,b)=>Math.hypot(x[a]-kx,z[a]-kz)-Math.hypot(x[b]-kx,z[b]-kz))[0];
  const inBox=attackers.filter(i=>i!==taker).sort((a,b)=>Math.abs(x[a]-side*HALF)-Math.abs(x[b]-side*HALF)).slice(0,5);
  const markers=Array.from({length:10},(_,j)=>other+1+j).sort((a,b)=>Math.abs(x[a]-side*HALF)-Math.abs(x[b]-side*HALF)).slice(0,6);
  const landX=side*(HALF-7-(h>>>4)%4),landZ=-zs*((h>>>7)%5-1);
  let t=0,kicked=false;
  stage.rig.highlight((fx,fz,out)=>shotView(out,side,zs),total+.2);
  return {update(dt){
   t+=dt;const set=total*.6,fly=total*.3;
   over[taker]={x:kx+side*.5,z:kz+zs*.5,speed:14};
   inBox.forEach((i,j)=>{over[i]={x:side*(HALF-6-j%3*3.2),z:(j-2)*3.1,speed:9};});
   markers.forEach((i,j)=>{over[i]={x:side*(HALF-4.5-j%3*3.2),z:(j-2.5)*2.7+.8,speed:9};});
   over[keeperOf(side)]={x:side*(HALF-.9),z:-zs*.6,speed:6};
   if(t<set){bx=kx;bz=kz;by=R;if(t>set-.2*total&&acts[taker]?.kind!=='kick')act(taker,'kick',.4*total);return false;}
   if(!kicked){kicked=true;yaw[taker]=Math.atan2(landX-kx,landZ-kz);}
   const u=clamp((t-set)/fly,0,1);bx=mix(kx,landX,u);bz=mix(kz,landZ,u);by=R+1.6+7*u*(1-u)-1.6*(1-u);
   return t>=set+fly;
  }};
 }
 function booking(side:number,red:boolean):Sequence{
  const total=clamp(1.9*k,.7,1.9),first=side>0?0:11,other=side>0?11:0;
  const offender=Array.from({length:10},(_,j)=>first+1+j).sort((a,b)=>Math.hypot(x[a]-bx,z[a]-bz)-Math.hypot(x[b]-bx,z[b]-bz))[0];
  const victim=Array.from({length:10},(_,j)=>other+1+j).sort((a,b)=>Math.hypot(x[a]-x[offender],z[a]-z[offender])-Math.hypot(x[b]-x[offender],z[b]-z[offender]))[0];
  let t=0,fell=false,shown=false;const px=x[victim],pz=z[victim];
  act(offender,'slide',total*.55,1,total*.08);(card.material as any).color.set(red?'#d8262c':'#f5d21c');
  return {update(dt){
   t+=dt;const u=t/total;
   over[offender]=u<.4?{x:px,z:pz,speed:11}:{x:x[offender],z:z[offender],speed:1};
   over[victim]={x:px,z:pz,speed:3};
   over[REF]={x:px+1.6,z:pz+1.8,speed:10};
   if(!fell&&u>.28){fell=true;act(victim,'fall',total*.62);}
   if(!shown&&u>.55){shown=true;act(REF,'armUp',total*.45+.1);yaw[REF]=Math.atan2(x[offender]-x[REF],z[offender]-z[REF]);}
   card.visible=shown&&u<.97;
   bx=mix(bx,px+.6,Math.min(1,dt*8));bz=mix(bz,pz+.4,Math.min(1,dt*8));by=R;
   if(u<1)return false;card.visible=false;return true;
  }};
 }
 function shotView(out:Shot,side:number,zs:number){out.x=side*31;out.y=7.5;out.z=zs*25;out.lookX=side*(HALF-5);out.lookY=1.1;out.lookZ=0;out.fov=31;return out;}

 // ---- cameras ----
 const shots:Record<string,ShotMaker>={
  broadcast:(fx,fz,o)=>{o.x=fx*.5;o.y=24;o.z=61;o.lookX=fx*.84;o.lookY=0;o.lookZ=fz*.3-3;o.fov=26;return o;},
  tactical:(fx,fz,o)=>{o.x=fx*.12;o.y=104;o.z=46;o.lookX=fx*.12;o.lookY=0;o.lookZ=3;o.fov=36;return o;},
  goal:(fx,fz,o)=>{const e=setup.ownEnd<0?-1:1;o.x=e*(HALF+19);o.y=14;o.z=fz*.2;o.lookX=fx*.5+e*14;o.lookY=0;o.lookZ=fz*.55;o.fov=38;return o;},
 };

 function onTick(f:FootballFrame,previousOwner:number){
  const seed=f.minute*131+f.score[0]*17+f.score[1]*29+text(f.key)%997;
  for(const e of f.events){
   const side=e.side==='a'?-1:1;
   if(e.kind==='goal')queue.push(shot(side,owner,'goal',seed));
   else if(e.kind==='shot')queue.push(shot(side,owner,e.saved?'saved':'wide',seed+7));
   else if(e.kind==='card')queue.push(booking(side,!!e.red));
  }
  // at high speed the backlog is cut to what matters most
  if(queue.length>2){const goals=queue.filter(s=>s.goal);queue=goals.length?goals.slice(-2):queue.slice(-1);}
  if(!sequence&&!queue.length&&owner!==previousOwner){
   const same=(owner<11)===(previousOwner<11);
   if(same)act(previousOwner,'kick',clamp(.36*k,.16,.36)),acts[previousOwner]!.t=acts[previousOwner]!.dur*.35;
   else if(hash(seed)%3===0&&owner%11!==0)act(owner,'slide',clamp(.9*k,.3,.9));
   pass(owner);
  }
 }

 function update(dt:number,time:number){
  now=time;const f=frame=setup.read();
  if(!f){figures.commit();return;}
  venue.setScore(f.score[0],f.score[1],f.minute);
  if(ids.length!==22||f.ids.some((id,i)=>id!==ids[i])||f.numbers.some((n,i)=>n!==numbers[i])){
   const fresh=f.key!==key||ids.length!==22,old=ids;ids=[...f.ids];numbers=[...f.numbers];
   for(let i=0;i<22;i++){figures.setLook(i,look(i));figures.show(i,!!ids[i]);
    // a substitute comes on from the touchline by the halfway line
    if(!fresh&&old[i]!==ids[i]){x[i]=i<11?-5:5;z[i]=WIDTH/2+1.2;vx[i]=vz[i]=0;acts[i]=null;}}
  }
  k=clamp(1/Math.sqrt(f.speed||4),.25,1);pace=Math.min(3,Math.sqrt(f.speed||4));
  if(f.key!==key){key=f.key;minute=f.minute;finishedAt=-1;snap(f);}
  else if(f.minute!==minute){const jump=f.minute-minute,previous=owner;minute=f.minute;owner=clamp(f.owner|0,0,21);if(jump<0||jump>3)snap(f);else onTick(f,previous);}
  if(f.finished&&finishedAt<0){finishedAt=time;const winner=f.score[0]===f.score[1]?-1:f.score[0]>f.score[1]?0:11;if(winner>=0&&!sequence&&!queue.length)for(let j=0;j<11;j++)act(winner+j,'cheer',4.5,j,j*.07);if(winner>=0)cheerLevel=.8;}
  // targets from the shared placement, then whatever the running sequence overrides
  for(let i=0;i<22;i++){tx[i]=X(f.targets[i*2]);tz[i]=Z(f.targets[i*2+1]);over[i]=null;}
  over[REF]=null;
  if(!sequence&&queue.length)sequence=queue.shift()!;
  const staged=!!sequence;
  if(sequence&&sequence.update(dt)){sequence=null;if(!queue.length){pass(owner);stage.rig.clearHighlight();}}
  // officials
  tx[REF]=clamp(bx-6,-HALF+4,HALF-4);tz[REF]=clamp(bz+(bz>0?-8:8),-WIDTH/2+3,WIDTH/2-3);
  tx[23]=clamp(bx,0,HALF);tz[23]=-WIDTH/2-1.4;tx[24]=clamp(bx,-HALF,0);tz[24]=WIDTH/2+1.4;
  const live=f.running&&!f.finished&&!f.half;
  for(let i=0;i<N;i++){
   const o=over[i],gx=o?o.x:tx[i],gz=o?o.z:tz[i],dx=gx-x[i],dz=gz-z[i],len=Math.hypot(dx,dz);
   const top=o?o.speed*Math.max(1,pace*.8):(i===owner?9.5:i>=22?7:8)*pace,want=!live&&!o&&!staged&&i<22?0:Math.min(3,top/(len||1));
   vx[i]+=(dx*want-vx[i])*Math.min(1,dt*7);vz[i]+=(dz*want-vz[i])*Math.min(1,dt*7);x[i]+=vx[i]*dt;z[i]+=vz[i]*dt;
   const speed=Math.hypot(vx[i],vz[i]),a=acts[i];
   // face the way of travel, or the ball when standing
   if(!a||a.kind==='armRun'||a.kind==='cheer'){const face=speed>.7?Math.atan2(vx[i],vz[i]):i===23?0:i===24?Math.PI:Math.atan2(bx-x[i],bz-z[i]);let turn=face-yaw[i];turn-=Math.round(turn/(Math.PI*2))*Math.PI*2;yaw[i]+=turn*Math.min(1,dt*10);}
   const amount=clamp(speed/8.5,0,1);phase[i]+=dt*(4.5+amount*7.5);
   const pose=figures.poses[i];motion.locomotion(base,phase[i],amount,time+i);
   if(i%11===0&&i<22&&speed<1.2&&Math.abs(bx-x[i])<34)blend(base,base,motion.ready(extra,time+i),.75);
   if(a){
    if(a.delay>0){a.delay-=dt;pose.set(base);continue;}
    a.t+=dt;const u=a.t/a.dur;
    if(u>=1){acts[i]=null;pose.set(base);continue;}
    const w=motion.smooth(u/.14)*(1-motion.smooth((u-.86)/.14));
    if(a.kind==='armRun'){pose.set(base);pose[P.shR]=mix(base[P.shR],2.9,w);pose[P.elR]=mix(base[P.elR],.1,w);continue;}
    if(a.kind==='kick')motion.kick(extra,u);else if(a.kind==='slide')motion.slide(extra,u);else if(a.kind==='fall')motion.fall(extra,u);else if(a.kind==='dive')motion.dive(extra,u,a.dir);
    else if(a.kind==='cheer')motion.cheer(extra,time,a.dir);else if(a.kind==='knee')motion.kneeSlide(extra,u);else if(a.kind==='despair')motion.despair(extra,u);else motion.armUp(extra,u);
    blend(pose,base,extra,a.kind==='kick'?w*.9:w);
   }else pose.set(base);
  }
  // ball: scripted by a sequence, in the air between two players, or at the feet of the player in possession
  if(!staged){
   const fxo=x[owner]+Math.sin(yaw[owner])*.62,fzo=z[owner]+Math.cos(yaw[owner])*.62;
   if(flight){flight.t+=dt;const u=Math.min(1,flight.t/flight.dur);bx=mix(flight.fx,fxo,u);bz=mix(flight.fz,fzo,u);by=R+flight.height*4*u*(1-u);if(u>=1)flight=null;}
   else{const pull=Math.min(1,dt*14);spin+=Math.hypot(fxo-bx,fzo-bz)*pull/R;bx+=(fxo-bx)*pull;bz+=(fzo-bz)*pull;by=R;}
  }
  spin+=dt*(staged||flight?9:0);
  ball.position.set(bx,by,bz);ball.rotation.set(spin,0,spin*.37);ballShadow.position.set(bx,.035,bz);ballShadow.scale.setScalar(clamp(1-by*.08,.5,1));
  ring.visible=!staged&&live;ring.position.x=x[owner];ring.position.z=z[owner];
  cheerLevel=Math.max(0,cheerLevel-dt*.12);venue.cheer(cheerLevel,time);
  figures.commit();
  if(card.visible){card.position.set(figures.hand[REF*3],figures.hand[REF*3+1]+.1,figures.hand[REF*3+2]);card.rotation.y=yaw[REF];}
  // the camera follows the ball, a little ahead of it
  stage.focusX+=(clamp(bx,-HALF,HALF)-stage.focusX)*Math.min(1,dt*4);stage.focusZ+=(clamp(bz,-WIDTH/2,WIDTH/2)-stage.focusZ)*Math.min(1,dt*4);
  const name=live&&!staged?f.names[owner]:'';
  if(name){const p=stage.project(x[owner],2.75,z[owner]);if(p){label.textContent=(numbers[owner]?numbers[owner]+' ':'')+name;label.style.transform=`translate(-50%,-100%) translate(${p.x.toFixed(1)}px,${p.y.toFixed(1)}px)`;label.style.opacity='1';}else label.style.opacity='0';}else label.style.opacity='0';
 }

 const applyTier=(tier:number)=>{figures.setShadows(tier<2);ballShadow.visible=tier<2;venue.setCrowd(tier<2);};
 const stage=new Stage({container:setup.container,shots,camera:setup.camera,tier:setup.tier,giveUp:setup.giveUp,adapt:setup.adapt,frame:update,onTier:tier=>{applyTier(tier);setup.onTier?.(tier);},onFail:setup.onFail});
 stage.scene.add(venue.object,figures.object,props);applyTier(stage.tier);figures.size.fill(setup.camera==='tactical'?2.1:1.3);stage.start();
 return {
  setCamera:mode=>{stage.rig.setMode(mode);figures.size.fill(mode==='tactical'?2.1:1.3);},
  stats:()=>({...stage.stats(),minute,sequence:!!sequence,queued:queue.length,camera:stage.rig.getMode(),ball:[+bx.toFixed(2),+by.toFixed(2),+bz.toFixed(2)],scoredSide}),
  dispose(){label.remove();stage.dispose();},
 };
}
