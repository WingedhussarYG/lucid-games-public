import {terrainContains,type SeaMap} from './naval';
import {hullDimensions} from './ship-geometry';
import type {Sim,Unit} from './engine';
export const PHYSICS_VERSION=2 as const;
export function hasHullPhysics(version:unknown):version is 1|2{return version===1||version===2;}
type Point={x:number;y:number};
type Pose=Point&{angle:number};
const dot=(a:Point,b:Point)=>a.x*b.x+a.y*b.y;
const sub=(a:Point,b:Point)=>({x:a.x-b.x,y:a.y-b.y});
const clamp=(x:number,a=0,b=1)=>Math.max(a,Math.min(b,x));
export function capsule(u:Unit,pose:Pose=u){const d=hullDimensions(u.ship),r=d.width/2+1.5,half=Math.max(0,d.length/2-r),x=Math.cos(pose.angle)*half,y=Math.sin(pose.angle)*half;return {a:{x:pose.x-x,y:pose.y-y},b:{x:pose.x+x,y:pose.y+y},r};}
function closest(a:Point,b:Point,c:Point,d:Point){
 const u=sub(b,a),v=sub(d,c),w=sub(a,c),uu=dot(u,u),vv=dot(v,v),uv=dot(u,v),uw=dot(u,w),vw=dot(v,w),den=uu*vv-uv*uv;
 let s=den>1e-9?clamp((uv*vw-uw*vv)/den):0,t=vv>1e-9?(uv*s+vw)/vv:0;
 if(t<0){t=0;s=uu>1e-9?clamp(-uw/uu):0;}else if(t>1){t=1;s=uu>1e-9?clamp((uv-uw)/uu):0;}
 return [{x:a.x+s*u.x,y:a.y+s*u.y},{x:c.x+t*v.x,y:c.y+t*v.y}];
}
export function hullContact(a:Unit,b:Unit){
 const ca=capsule(a),cb=capsule(b),[p,q]=closest(ca.a,ca.b,cb.a,cb.b),dx=q.x-p.x,dy=q.y-p.y,d=Math.hypot(dx,dy),depth=ca.r+cb.r-d;
 if(depth<=0)return null;
 let nx=dx,ny=dy,n=d;
 if(n<1e-7){nx=b.x-a.x;ny=b.y-a.y;n=Math.hypot(nx,ny);if(n<1e-7){nx=-Math.sin(a.angle);ny=Math.cos(a.angle);n=1;}}
 return {nx:nx/n,ny:ny/n,depth,x:(p.x+q.x)/2,y:(p.y+q.y)/2};
}
export function hullInWater(map:SeaMap,u:Unit,pose:Pose=u){
 const c=capsule(u,pose),n=Math.ceil(Math.hypot(c.b.x-c.a.x,c.b.y-c.a.y)/14);
 for(let i=0;i<=n;i++){const f=n?i/n:0,x=c.a.x+(c.b.x-c.a.x)*f,y=c.a.y+(c.b.y-c.a.y)*f;if(x<c.r||x>2400-c.r||y<c.r||y>1600-c.r||terrainContains(map,x,y,c.r+1))return false;}
 return true;
}
function moveAvailable(s:Sim,u:Unit,dx:number,dy:number){
 if(hullInWater(s.map,u,{x:u.x+dx,y:u.y+dy,angle:u.angle}))return 1;
 let low=0,high=1;for(let i=0;i<8;i++){const f=(low+high)/2;if(hullInWater(s.map,u,{x:u.x+dx*f,y:u.y+dy*f,angle:u.angle}))low=f;else high=f;}return low;
}
export function resolveHullContacts(s:Sim,effects=true){
 const alive=s.units.filter(u=>u.hp>0),hit=new Set<string>();
 for(let pass=0;pass<18;pass++){
  let changed=false;
  for(let i=0;i<alive.length;i++)for(let j=i+1;j<alive.length;j++){
   const a=alive[i],b=alive[j],da=hullDimensions(a.ship),db=hullDimensions(b.ship);
   if(Math.hypot(a.x-b.x,a.y-b.y)>(da.length+db.length)/2+4)continue;
   const c=hullContact(a,b);if(!c||c.depth<.005)continue;changed=true;
   const invA=1/(da.length*da.width),invB=1/(db.length*db.width),share=invA/(invA+invB),distance=c.depth+.02;
   let ma=distance*share,mb=distance-ma;
   ma*=moveAvailable(s,a,-c.nx*ma,-c.ny*ma);mb*=moveAvailable(s,b,c.nx*mb,c.ny*mb);
   // Transfer blocked displacement to the other hull, never through a coast or map edge.
   if(ma+mb<distance-.001){const rest=distance-ma-mb,extraA=rest*moveAvailable(s,a,-c.nx*(ma+rest),-c.ny*(ma+rest));ma+=extraA;const extraB=Math.max(0,distance-ma-mb);mb+=extraB*moveAvailable(s,b,c.nx*(mb+extraB),c.ny*(mb+extraB));}
   if(hullInWater(s.map,a,{x:a.x-c.nx*ma,y:a.y-c.ny*ma,angle:a.angle})){a.x-=c.nx*ma;a.y-=c.ny*ma;}
   if(hullInWater(s.map,b,{x:b.x+c.nx*mb,y:b.y+c.ny*mb,angle:b.angle})){b.x+=c.nx*mb;b.y+=c.ny*mb;}
   const ax=Math.cos(a.angle)*c.nx+Math.sin(a.angle)*c.ny,bx=Math.cos(b.angle)*c.nx+Math.sin(b.angle)*c.ny,closing=a.speed*ax-b.speed*bx;
   if(closing>0){const impulse=closing*1.04/(invA+invB);a.speed-=impulse*invA*ax;b.speed+=impulse*invB*bx;}
   const key=`${a.id}:${b.id}`;
   if(effects&&closing>3&&!hit.has(key)&&!s.effects.some(f=>f.kind==='collision'&&Math.hypot(f.x-c.x,f.y-c.y)<25&&f.age<.3)){s.effects.push({x:c.x,y:c.y,age:0,kind:'collision',size:Math.min(20,7+closing*.12)});hit.add(key);}
  }
  if(!changed)break;
 }
}
// Swept poses, including rotation, prevent fast ships crossing between 100 ms ticks.
function integrateHullsV1(s:Sim,before:Pose[]){
 const alive=s.units.filter(u=>u.hp>0),moves=alive.map(u=>({u,dx:u.x-before[u.id].x,dy:u.y-before[u.id].y,da:u.angle-before[u.id].angle}));
 let steps=1;for(const m of moves)steps=Math.max(steps,Math.ceil((Math.hypot(m.dx,m.dy)+Math.abs(m.da)*hullDimensions(m.u.ship).length/2)/2));
 for(const {u} of moves)Object.assign(u,before[u.id]);
 for(let k=0;k<steps;k++){
  for(const m of moves){const u=m.u,next={x:u.x+m.dx/steps,y:u.y+m.dy/steps,angle:u.angle+m.da/steps};if(hullInWater(s.map,u,next))Object.assign(u,next);else{const rotation={x:u.x,y:u.y,angle:next.angle};if(hullInWater(s.map,u,rotation))u.angle=next.angle;u.speed*=.45;}}
  resolveHullContacts(s);
 }
 // A crowded shore can be overconstrained. Retain the last non-overlapping fleet pose.
 if(alive.some((u,i)=>!hullInWater(s.map,u)||alive.slice(i+1).some(v=>(hullContact(u,v)?.depth??0)>.08)))for(const {u} of moves){Object.assign(u,before[u.id]);u.speed*=.4;}
 s.sightTick=-1;
}
// Version 2 rolls back only the connected, unsatisfied contact group. An unrelated
// ship must keep moving even if two hulls are wedged against a distant shore.
export function integrateHulls(s:Sim,before:Pose[]){
 if(s.config.physicsVersion!==2)return integrateHullsV1(s,before);
 const alive=s.units.filter(u=>u.hp>0),moves=alive.map(u=>({u,dx:u.x-before[u.id].x,dy:u.y-before[u.id].y,da:u.angle-before[u.id].angle}));
 let steps=1;for(const m of moves)steps=Math.max(steps,Math.ceil((Math.hypot(m.dx,m.dy)+Math.abs(m.da)*hullDimensions(m.u.ship).length/2)/2));
 for(const {u} of moves)Object.assign(u,before[u.id]);
 for(let k=0;k<steps;k++){
  const safe=s.units.map(u=>({x:u.x,y:u.y,angle:u.angle}));
  for(const m of moves){const u=m.u,next={x:u.x+m.dx/steps,y:u.y+m.dy/steps,angle:u.angle+m.da/steps};
   if(hullInWater(s.map,u,next))Object.assign(u,next);
   else{const rotation={x:u.x,y:u.y,angle:next.angle};if(hullInWater(s.map,u,rotation))u.angle=next.angle;u.speed*=.45;m.dx=0;m.dy=0;}
  }
  resolveHullContacts(s);
  const blocked=new Set<number>();
  for(let pass=0;pass<alive.length;pass++){
   const count=blocked.size;
   for(let i=0;i<alive.length;i++){
    const u=alive[i];if(!hullInWater(s.map,u))blocked.add(u.id);
    for(let j=i+1;j<alive.length;j++)if((hullContact(u,alive[j])?.depth??0)>.08){blocked.add(u.id);blocked.add(alive[j].id);}
   }
   if(blocked.size===count)break;
   for(const m of moves)if(blocked.has(m.u.id)){Object.assign(m.u,safe[m.u.id]);m.dx=m.dy=m.da=0;m.u.speed*=.4;}
  }
 }
 s.sightTick=-1;
}
export function avoidTraffic(s:Sim,u:Unit,throttle:number,turn:number){
 const own=hullDimensions(u.ship),hx=Math.cos(u.angle),hy=Math.sin(u.angle);
 for(const other of s.units){if(other===u||other.hp<=0)continue;const dx=other.x-u.x,dy=other.y-u.y,forward=dx*hx+dy*hy,side=-dx*hy+dy*hx,d=hullDimensions(other.ship),ahead=(own.length+d.length)*.55+Math.max(0,u.speed)*.9;
  if(forward<=0||forward>ahead||Math.abs(side)>(own.width+d.width)*.7+12)continue;
  const facing=hx*Math.cos(other.angle)+hy*Math.sin(other.angle);
  turn=facing<-.25?1:Math.abs(side)<2?1:side>0?-1:1;
  throttle=Math.min(throttle,forward<(own.length+d.length)*.55?.16:.48);
 }
 return {throttle,turn};
}
