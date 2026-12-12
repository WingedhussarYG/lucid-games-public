// Esports arena on the match3d core: a simple 3D map view of what the 15-second match model reports
// (champion positions, deaths, towers, cores). It only reads the battle; nothing here feeds back into the
// simulation, so a set plays out the same whether it is watched in 2D, in 3D or not at all.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {Stage,FigureSet,buildVenue,newPose,motion,type ShotMaker,type FigureLook} from '../core';
import {BoxGeometry,CylinderGeometry,Group,Mesh,MeshBasicMaterial,MeshLambertMaterial,RingGeometry} from '../core/three';

export type ArenaPoint=[number,number];
/** One champion as the 2D view draws it: map percentages (0–100), side 0 = blue, 1 = red. */
export type EsportsUnit={id:string;label:string;side:number;x:number;y:number;hp:number;dead:boolean};
export type EsportsFrame={
 /** Changes when another set starts. */
 key:string;
 units:EsportsUnit[];
 /** Towers destroyed BY each side (blue's count removes red towers). */
 towers:[number,number];
 /** Core health of each side, 0–100. */
 core:[number,number];
 running:boolean;
};
export type EsportsSetup={
 container:HTMLElement;camera:string;tier?:number;giveUp?:boolean;adapt?:boolean;
 /** Ground colours of the arena and its two objective pits (map percentages). */
 palette:{surface:string;lane:string;river:string};
 pits:[ArenaPoint,ArenaPoint];
 bases:[ArenaPoint,ArenaPoint];
 /** Side the viewer follows with the 'team' camera. */
 own:number;
 read:()=>EsportsFrame|null;
 onTier?:(tier:number)=>void;onFail?:(reason:'slow'|'context')=>void;
};
export type EsportsView={setCamera(mode:string):void;stats():Record<string,unknown>;dispose():void};
export const ESPORTS_CAMERAS=['overview','team','low'] as const;

const SIZE=100,X=(p:number)=>p-50,Z=(p:number)=>p-50;
const TEAM=['#3f7fd6','#d6493f'],SKIN=['#f0c8a8','#e0ac86','#c68e68','#9c6a48','#6e4a32'],HAIR=['#1b1714','#2f221a','#5a3d28','#8a6a3c','#3a3a3e'];
const hash=(s:string)=>{let n=2166136261;for(let i=0;i<s.length;i++){n^=s.charCodeAt(i);n=Math.imul(n,16777619);}return n>>>0;};
const lerp=(a:ArenaPoint,b:ArenaPoint,t:number):ArenaPoint=>[a[0]+(b[0]-a[0])*t,a[1]+(b[1]-a[1])*t];

/** The three lanes from a base to the other: top runs along the upper and right edges' corner, bottom the lower-left one. */
function lanes(bases:[ArenaPoint,ArenaPoint]):ArenaPoint[][]{
 const [blue,red]=bases,topCorner:ArenaPoint=[red[0]+(blue[0]-red[0])*.95,red[1]],botCorner:ArenaPoint=[red[0],blue[1]];
 return [[red,topCorner,blue],[red,blue],[red,botCorner,blue]];
}
function along(path:ArenaPoint[],t:number):ArenaPoint{
 const len=(a:ArenaPoint,b:ArenaPoint)=>Math.hypot(b[0]-a[0],b[1]-a[1]);const total=path.slice(1).reduce((n,p,i)=>n+len(path[i],p),0);let d=t*total;
 for(let i=1;i<path.length;i++){const l=len(path[i-1],path[i]);if(d<=l)return lerp(path[i-1],path[i],l?d/l:0);d-=l;}return path[path.length-1];
}

export function createEsportsMatch3D(setup:EsportsSetup):EsportsView{
 const paths=lanes(setup.bases);
 const venue=buildVenue({length:SIZE,width:SIZE,margin:4,bands:0,stands:false,colours:{surface:setup.palette.surface,band:setup.palette.surface,surround:'#20262b'},paint:g=>{
  g.lineCap='round';g.lineJoin='round';
  // river across the middle, square to the line between the bases, then the three lanes on top of it
  const [blue,red]=setup.bases,dx=blue[0]-red[0],dy=blue[1]-red[1],dl=Math.hypot(dx,dy)||1,px=-dy/dl*62,py=dx/dl*62;
  g.strokeStyle=setup.palette.river;g.lineWidth=9;g.beginPath();g.moveTo(X(50-px),Z(50-py));g.lineTo(X(50+px),Z(50+py));g.stroke();
  g.strokeStyle=setup.palette.lane;g.lineWidth=5;for(const path of paths){g.beginPath();path.forEach(([x,y],i)=>i?g.lineTo(X(x),Z(y)):g.moveTo(X(x),Z(y)));g.stroke();}
  for(const [i,[x,y]] of setup.bases.entries()){g.fillStyle=TEAM[i];g.globalAlpha=.55;g.beginPath();g.arc(X(x),Z(y),9,0,Math.PI*2);g.fill();g.globalAlpha=1;}
  g.fillStyle='rgba(20,24,30,.55)';for(const [x,y] of setup.pits){g.beginPath();g.arc(X(x),Z(y),4.5,0,Math.PI*2);g.fill();}
 }});
 // towers: three per lane per side, outer first; cores at the bases
 const props=new Group(),towerGeo=new CylinderGeometry(.9,1.3,4.2,8),teamMat=TEAM.map(c=>new MeshLambertMaterial({color:c})),stone=new MeshLambertMaterial({color:'#c9c4b8'});
 const towers:any[][]=[[],[]];
 for(const side of [0,1])for(let tier=0;tier<3;tier++)for(let lane=0;lane<3;lane++){
  // outer tier first (lost first), each side's towers in its own half: 40%, 27% and 14% of the lane from its base
  const d=.4-tier*.13,t=side===0?1-d:d,[x,y]=along(paths[lane],t);
  const tower=new Group(),body=new Mesh(towerGeo,stone);body.position.y=2.1;const cap=new Mesh(new BoxGeometry(1.6,.7,1.6),teamMat[side]);cap.position.y=4.5;tower.add(body,cap);tower.position.set(X(x),0,Z(y));props.add(tower);towers[side].push(tower);
 }
 const cores=[0,1].map(side=>{const m=new Mesh(new BoxGeometry(3.6,1,3.6),teamMat[side]);const [x,y]=setup.bases[side];m.position.set(X(x),0,Z(y));props.add(m);return m;});
 const ringGeo=new RingGeometry(2.6,3.2,24);ringGeo.rotateX(-Math.PI/2);
 for(const [x,y] of setup.pits){const ring=new Mesh(ringGeo,new MeshBasicMaterial({color:'#e8c96a',transparent:true,opacity:.7,depthWrite:false}));ring.position.set(X(x),.05,Z(y));props.add(ring);}
 const figures=new FigureSet(10,3.2);
 const labels=Array.from({length:10},()=>{const l=document.createElement('div');l.className='match3d-label';l.setAttribute('translate','no');setup.container.appendChild(l);return l;});
 const x=figures.x,z=figures.z,yaw=figures.yaw,phase=new Float32Array(10),speed=new Float32Array(10),pose=newPose();
 let key='',ids:string[]=[],last:EsportsFrame|null=null;

 function setLooks(f:EsportsFrame){ids=f.units.map(u=>u.id);f.units.slice(0,10).forEach((u,i)=>{const h=hash(u.id);const look:FigureLook={shirt:TEAM[u.side],shorts:'#22272e',socks:TEAM[u.side],skin:SKIN[h%SKIN.length],hair:HAIR[(h>>>4)%HAIR.length],number:''};figures.setLook(i,look);x[i]=X(u.x);z[i]=Z(u.y);});}
 function update(dt:number,time:number){
  const f=setup.read();if(!f){figures.commit();return;}last=f;
  if(f.key!==key||f.units.length!==ids.length||f.units.some((u,i)=>u.id!==ids[i])){key=f.key;setLooks(f);stage.rig.jump();}
  let cx=0,cz=0,n=0,ox=0,oz=0,on=0;
  for(let i=0;i<10;i++){const u=f.units[i];if(!u){figures.show(i,false);labels[i].style.opacity='0';continue;}
   figures.show(i,!u.dead);
   const tx=X(u.x),tz=Z(u.y),dx=tx-x[i],dz=tz-z[i],dist=Math.hypot(dx,dz);
   if(u.dead||dist>30){x[i]=tx;z[i]=tz;speed[i]=0;}
   else{const step=Math.min(dist,dt*Math.max(4,dist*2.2));if(dist>.05){x[i]+=dx/dist*step;z[i]+=dz/dist*step;yaw[i]=Math.atan2(dx,dz);}speed[i]+=((dist>.3?Math.min(1,dist/6):0)-speed[i])*Math.min(1,dt*6);}
   phase[i]+=dt*(4+speed[i]*7);figures.poses[i].set(motion.locomotion(pose,phase[i],speed[i],time+i));
   if(!u.dead){cx+=x[i];cz+=z[i];n++;if(u.side===setup.own){ox+=x[i];oz+=z[i];on++;}}
  }
  figures.commit();
  for(const side of [0,1]){const lost=Math.max(0,Math.min(9,f.towers[1-side]));towers[side].forEach((t:any,i:number)=>{t.visible=i>=lost;});const c=cores[side],h=.4+Math.max(0,f.core[side])/100*3.6;c.scale.y=h;c.position.y=h/2;}
  const mode=stage.rig.getMode(),fx=mode==='team'&&on?ox/on:n?cx/n:0,fz=mode==='team'&&on?oz/on:n?cz/n:0;
  stage.focusX+=(fx-stage.focusX)*Math.min(1,dt*2.5);stage.focusZ+=(fz-stage.focusZ)*Math.min(1,dt*2.5);
  for(let i=0;i<10;i++){const u=f.units[i],l=labels[i];if(!u||u.dead){l.style.opacity='0';continue;}const p=stage.project(x[i],7.2,z[i]);if(!p){l.style.opacity='0';continue;}if(l.textContent!==u.label)l.textContent=u.label;l.style.transform=`translate(-50%,-100%) translate(${p.x.toFixed(1)}px,${p.y.toFixed(1)}px)`;l.style.opacity='1';l.dataset.side=String(u.side);}
 }
 const shots:Record<string,ShotMaker>={
  overview:(_fx,_fz,o)=>{o.x=0;o.y=112;o.z=58;o.lookX=0;o.lookY=0;o.lookZ=2;o.fov=40;return o;},
  team:(fx,fz,o)=>{o.x=fx+22;o.y=46;o.z=fz+42;o.lookX=fx;o.lookY=0;o.lookZ=fz;o.fov=38;return o;},
  low:(fx,fz,o)=>{o.x=fx*.6+34;o.y=24;o.z=fz*.6+56;o.lookX=fx*.8;o.lookY=0;o.lookZ=fz*.8;o.fov=34;return o;},
 };
 const applyTier=(tier:number)=>figures.setShadows(tier<2);
 const stage=new Stage({container:setup.container,shots,camera:setup.camera,background:'#16202a',tier:setup.tier,giveUp:setup.giveUp,adapt:setup.adapt,frame:update,onTier:tier=>{applyTier(tier);setup.onTier?.(tier);},onFail:setup.onFail});
 stage.scene.fog=null;stage.scene.add(venue.object,props,figures.object);applyTier(stage.tier);stage.start();
 return {
  setCamera:mode=>stage.rig.setMode(mode),
  stats:()=>({...stage.stats(),camera:stage.rig.getMode(),units:last?.units.filter(u=>!u.dead).length??0,towers:towers.map(t=>t.filter((m:any)=>m.visible).length)}),
  dispose(){labels.forEach(l=>l.remove());stage.dispose();},
 };
}
