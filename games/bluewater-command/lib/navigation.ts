import type {Sim,Unit} from './engine';
import {terrainContains,type SeaMap} from './naval';
import {hullDimensions} from './ship-geometry';
import {hullContact,hullInWater} from './ship-collision';

type Point={x:number;y:number};
type Control={throttle:number;turn:number};
// All decisions that survive a tick are plain JSON: PvP persistence and reward
// replay run exactly the same navigator as a local battle.
export type NavigationState={
 goal:Point;planned:number;sample:Point;sampleTick:number;stalled:number;
 recoveryUntil:number;recoveries:number;recoveryGoal?:Point;search:number;searchTick:number;
 contact?:Point&{id:number;tick:number};control:Control;controlTick:number;
 mode:'pursuit'|'search'|'recover'|'hold';
};
const CELL=40,NX=60,NY=40,N=NX*NY;
const clamp=(v:number,a:number,b:number)=>Math.max(a,Math.min(b,v));
const distance=(a:Point,b:Point)=>Math.hypot(a.x-b.x,a.y-b.y);
const angleDiff=(a:number,b:number)=>Math.atan2(Math.sin(a-b),Math.cos(a-b));
const point=(i:number)=>({x:(i%NX+.5)*CELL,y:(Math.floor(i/NX)+.5)*CELL});
const water=(map:SeaMap,p:Point,r:number)=>p.x>=r&&p.x<=2400-r&&p.y>=r&&p.y<=1600-r&&!terrainContains(map,p.x,p.y,r);
type Grid={blocked:Uint8Array;cost:Uint8Array};
// Geometry-only cache; missing/cache eviction cannot change simulation results.
const grids=new Map<string,Grid>();
function gridFor(map:SeaMap,r:number){
 const key=JSON.stringify([map.islands,r]);let grid=grids.get(key);if(grid)return grid;
 const blocked=new Uint8Array(N),cost=new Uint8Array(N);
 for(let i=0;i<N;i++){const p=point(i);blocked[i]=water(map,p,r)?0:1;cost[i]=water(map,p,r+35)?0:2;}
 grid={blocked,cost};if(grids.size>=48)grids.delete(grids.keys().next().value!);grids.set(key,grid);return grid;
}
function lineWater(map:SeaMap,a:Point,b:Point,r:number){
 const count=Math.max(1,Math.ceil(distance(a,b)/20));
 for(let i=1;i<=count;i++)if(!water(map,{x:a.x+(b.x-a.x)*i/count,y:a.y+(b.y-a.y)*i/count},r))return false;
 return true;
}
function escapeLine(s:Sim,u:Unit,b:Point){
 // A spawn or manual manoeuvre can leave less than a turning circle at the
 // coast. Permit a hull-width escape corridor, then use the full-size grid.
 return lineWater(s.map,u,b,hullDimensions(u.ship).width/2+4);
}
function trafficFor(s:Sim,u:Unit){return s.units.filter(v=>v.id!==u.id&&v.hp>0&&distance(u,v)<700&&Math.abs(v.speed)<10);}
function trafficRadius(u:Unit,v:Unit){return (hullDimensions(u.ship).length+hullDimensions(v.ship).length)/2+12;}
function trafficClear(u:Unit,a:Point,b:Point,traffic:Unit[]){
 const dx=b.x-a.x,dy=b.y-a.y,length=dx*dx+dy*dy;
 return traffic.every(v=>{
  const t=length?clamp(((v.x-a.x)*dx+(v.y-a.y)*dy)/length,0,1):0;
  // A ship already inside a conservative planning circle may leave it.
  if(t<.02&&distance(b,v)>distance(a,v))return true;
  return distance(v,{x:a.x+dx*t,y:a.y+dy*t})>=trafficRadius(u,v);
 });
}
class Heap{
 values:{id:number;score:number}[]=[];
 push(id:number,score:number){const a=this.values;let i=a.length;a.push({id,score});while(i>0){const p=(i-1)>>1;if(a[p].score<=score)break;a[i]=a[p];i=p;}a[i]={id,score};}
 pop(){const a=this.values,first=a[0],last=a.pop()!;if(a.length){let i=0;while(i*2+1<a.length){let c=i*2+1;if(c+1<a.length&&a[c+1].score<a[c].score)c++;if(a[c].score>=last.score)break;a[i]=a[c];i=c;}a[i]=last;}return first.id;}
}

/** A* with room for the entire hull to turn, coastline costs and traffic costs.
 * The closest *reachable* goal replaces goals on land or across a closed gap. */
export function planRoute(s:Sim,u:Unit,goal:Point):Point[]{
 const r=Math.ceil((hullDimensions(u.ship).length/2+9)/5)*5,grid=gridFor(s.map,r),traffic=trafficFor(s,u);
 const clear=(a:Point,b:Point)=>lineWater(s.map,a,b,r)&&trafficClear(u,a,b,traffic);
 if(water(s.map,u,r)&&clear(u,goal))return [{...goal}];
 const blocked=grid.blocked.slice();
 for(let i=0;i<N;i++)if(!blocked[i]){const p=point(i);if(traffic.some(v=>distance(p,v)<trafficRadius(u,v)&&distance(p,v)<distance(u,v)-4))blocked[i]=1;}
 // Snap an obstructed destination before A*. Otherwise a goal inside an island
 // would exhaust every water cell on every replan just to find its shoreline.
 let destination=goal;
 if(!water(s.map,goal,r)||traffic.some(v=>distance(goal,v)<trafficRadius(u,v))){
  let nearest=Infinity;for(let i=0;i<N;i++)if(!blocked[i]){const p=point(i),d=distance(p,goal);if(d<nearest){nearest=d;destination=p;}}
 }
 let start=-1,startDistance=Infinity;
 for(let i=0;i<N;i++)if(!blocked[i]){const d=distance(point(i),u);if(d<startDistance&&escapeLine(s,u,point(i))&&trafficClear(u,u,point(i),traffic)){start=i;startDistance=d;}}
 if(start<0)return [];
 const prev=new Int16Array(N).fill(-1),cost=new Float64Array(N).fill(Infinity),closed=new Uint8Array(N),open=new Heap();
 cost[start]=0;prev[start]=start;open.push(start,0);let best=start,bestDistance=distance(point(start),destination);
 while(open.values.length){
  const at=open.pop();if(closed[at])continue;closed[at]=1;const p=point(at),d=distance(p,destination);
  if(d<bestDistance){best=at;bestDistance=d;}if(d<CELL*.8&&clear(p,destination)){best=at;break;}
  const x=at%NX,y=Math.floor(at/NX);
  for(const [dx,dy] of [[1,0],[-1,0],[0,1],[0,-1],[1,1],[-1,-1],[1,-1],[-1,1]]){
   const nx=x+dx,ny=y+dy,n=ny*NX+nx;
   if(nx<0||nx>=NX||ny<0||ny>=NY||closed[n]||blocked[n]||blocked[y*NX+nx]||blocked[ny*NX+x])continue;
   const q=point(n),crowd=traffic.reduce((sum,v)=>sum+Math.max(0,1-distance(q,v)/(r+hullDimensions(v.ship).length/2+35))*2,0);
   const next=cost[at]+Math.hypot(dx,dy)*(1+grid.cost[n]*.35+crowd);
   if(next>=cost[n])continue;cost[n]=next;prev[n]=at;open.push(n,next+distance(q,destination)/CELL);
  }
 }
 const route:Point[]=[];let at=best;while(at!==start){route.push(point(at));at=prev[at];}route.push(point(start));route.reverse();
 if(clear(point(best),destination))route.push({...destination});
 // Greedy smoothing is still hull-clear; a visibility ray is never a sea route.
 const smooth:Point[]=[];let anchor:Point=u,index=0;
 while(index<route.length){let end=index;for(let j=index;j<route.length;j++){if(clear(anchor,route[j]))end=j;else if(j>index)break;}smooth.push(route[end]);anchor=route[end];index=end+1;}
 return smooth;
}

function state(s:Sim,u:Unit){return u.nav??={goal:{x:u.x,y:u.y},planned:-1000,sample:{x:u.x,y:u.y},sampleTick:s.tick,stalled:0,recoveryUntil:0,recoveries:0,search:0,searchTick:s.tick,control:{throttle:0,turn:0},controlTick:-100,mode:'search'};}
function objective(s:Sim,u:Unit,target:Unit|undefined,nav:NavigationState):Point{
 const slot=((u.id*7)%11-5),radius=hullDimensions(u.ship).length/2+12;
 if(target){
  nav.contact={id:target.id,x:target.x,y:target.y,tick:s.tick};nav.mode='pursuit';
  // A teammate's sighting does not imply this ship has a firing lane. Route
  // around intervening land instead of parking at range on the wrong shore.
  if(!lineWater(s.map,u,target,10))return {x:target.x,y:target.y};
  const bearing=Math.atan2(u.y-target.y,u.x-target.x)+slot*.065;
  const range=u.commandRange?Math.max(100,Math.min(u.commandRange*.72,900)):clamp(u.ship.range*(u.ship.classId==='CV'?.76:.58)+slot*9,190,u.ship.classId==='CV'?900:540);
  return {x:clamp(target.x+Math.cos(bearing)*range,radius,2400-radius),y:clamp(target.y+Math.sin(bearing)*range,radius,1600-radius)};
 }
 if(nav.contact&&s.units[nav.contact.id]?.hp>0&&s.tick-nav.contact.tick<600&&distance(u,nav.contact)>100){nav.mode='pursuit';return {x:nav.contact.x,y:nav.contact.y};}
 nav.contact=undefined;nav.mode='search';
 const zone=s.zones[(u.id+nav.search)%s.zones.length];
 // Sweep enemy approaches and both flanks after the opening capture approach.
 // These are chart coordinates, never the position of an unspotted enemy.
 const enemyX=u.team===0?2100:300,lanes=[300,800,1300];
 const goals=[{x:zone.x+slot*12,y:zone.y+slot*14},{x:enemyX,y:lanes[u.id%3]},
  {x:enemyX,y:lanes[(u.id+1)%3]},{x:1200,y:u.id%2?300:1300},{x:enemyX,y:lanes[(u.id+2)%3]}];
 const goal=goals[nav.search%goals.length];
 const reachedRoute=u.path.length===1&&distance(u,u.path[0])<60&&distance(nav.goal,goal)<110;
 if(distance(u,goal)<90||reachedRoute||s.tick-nav.searchTick>450||(nav.search===0&&zone.owner===u.team)){
  nav.search++;nav.searchTick=s.tick;return goals[nav.search%goals.length];
 }
 return goal;
}

function handling(u:Unit){return u.ship.classId==='BB'||u.ship.classId==='CV'?.34:.63;}
function maxSpeed(u:Unit){return u.ship.speed*(u.boost>0?1.35+(u.ship.gear?.boost||1)-1:1);}
function recoveryPoint(s:Sim,u:Unit,goal:Point){
 const reverse={x:u.x-Math.cos(u.angle)*110,y:u.y-Math.sin(u.angle)*110},r=hullDimensions(u.ship).width/2+5;
 let best:Point=reverse,score=Infinity;
 for(let i=0;i<16;i++){
  const a=u.angle+Math.PI+i*Math.PI/8,p={x:u.x+Math.cos(a)*110,y:u.y+Math.sin(a)*110};
  if(!water(s.map,p,r)||!escapeLine(s,u,p))continue;
  const risk=s.units.filter(v=>v.id!==u.id&&v.hp>0&&distance(v,p)<(hullDimensions(v.ship).length+hullDimensions(u.ship).length)/2+15).length*180;
  const cost=distance(p,reverse)+distance(p,goal)*.1+risk;if(cost<score){score=cost;best=p;}
 }
 return best;
}

/** Sample attainable rudder/throttle commands, including stopping and reversing.
 * Predict full hulls, braking inertia and nearby traffic before a collision. */
function steer(s:Sim,u:Unit,point:Point,preferred:Control,nav:NavigationState):Control{
 const own=hullDimensions(u.ship),near=s.units.filter(v=>v.id!==u.id&&v.hp>0&&distance(u,v)<own.length/2+hullDimensions(v.ship).length/2+Math.abs(u.speed)*4+Math.abs(v.speed)*4+100);
 const desiredAngle=Math.atan2(point.y-u.y,point.x-u.x),recovering=nav.recoveryUntil>s.tick;
 const candidates:Control[]=[];
 for(const turn of [...new Set([preferred.turn,0,.3,-.3,.6,-.6,1,-1])])for(const throttle of [...new Set([preferred.throttle,.38,0,...(recovering?[-.48]:[])])])candidates.push({turn,throttle});
 let best:Control={throttle:0,turn:0},bestScore=Infinity;
 for(const control of candidates){
  let x=u.x,y=u.y,angle=u.angle,speed=u.speed,penalty=0;
  for(let k=1;k<=10;k++){
   const dt=.3,t=k*dt,desired=maxSpeed(u)*control.throttle;
   angle+=control.turn*handling(u)*dt;
   speed+=(desired-speed)*dt*(desired*speed<0||Math.abs(desired)<Math.abs(speed)?1.8:.45);
   x+=Math.cos(angle)*speed*dt;y+=Math.sin(angle)*speed*dt;
   const pose={x,y,angle};
   if(!hullInWater(s.map,u,pose)){penalty+=10000/(t+.1);break;}
   for(const other of near){
    const otherPose={...other,x:other.x+Math.cos(other.angle)*other.speed*t,y:other.y+Math.sin(other.angle)*other.speed*t};
    if(distance(pose,otherPose)>(own.length+hullDimensions(other.ship).length)/2+25)continue;
    const contact=hullContact({...u,...pose},otherPose);
    if(contact)penalty+=1800/(t+.4)+contact.depth*25;
    else{
     // A modest bow/stern buffer discourages tailgating without closing a strait.
     const gap=distance(pose,otherPose)-(own.width+hullDimensions(other.ship).width)/2;
     if(gap<30)penalty+=(30-gap)*.6;
    }
   }
  }
  const progress=distance({x,y},point)-distance(u,point),alignment=Math.abs(angleDiff(desiredAngle,angle+(control.throttle<0?Math.PI:0)));
  // Stable starboard preference breaks symmetric head-on encounters. Retain a
  // selected passing turn instead of switching side every simulation tick.
  const switching=Math.abs(control.turn-nav.control.turn)*2;
  const score=penalty+progress+alignment*25+switching+(control.turn<0?1.5:0)+(control.throttle<0&&!recovering?20:0);
  if(score<bestScore){bestScore=score;best=control;}
 }
 return best;
}

/** `ordered` replaces the tactical objective: transports and withdrawing ships sail to a fixed point. */
export function navigateFleet(s:Sim,u:Unit,target?:Unit,ordered?:Point):Control{
 const nav=state(s,u),wasHolding=nav.mode==='hold',goal=ordered??objective(s,u,target,nav),radius=Math.ceil((hullDimensions(u.ship).length/2+9)/5)*5;
 const firingPosition=target&&distance(u,target)<(u.commandRange||u.ship.range)*.9&&lineWater(s.map,u,target,10);
 if(firingPosition&&distance(u,goal)<100&&nav.recoveryUntil<=s.tick){
  nav.mode='hold';nav.goal=goal;u.path=[goal];nav.planned=s.tick;
  // A safe firing station needs neither continuous A* nor rudder oscillation.
  // Moving traffic still runs the avoidance controller and may prompt a yield.
  const approaching=s.units.some(v=>v.id!==u.id&&v.hp>0&&Math.abs(v.speed)>5&&distance(u,v)<trafficRadius(u,v)+Math.abs(v.speed)*3+40);
  if(!approaching){nav.control={throttle:0,turn:0};nav.controlTick=s.tick;return nav.control;}
 }
 if(s.tick-nav.sampleTick>=25){
  const moved=distance(u,nav.sample);
  nav.stalled=!wasHolding&&distance(u,nav.goal)>45&&moved<16?nav.stalled+25:0;
  nav.sample={x:u.x,y:u.y};nav.sampleTick=s.tick;
  if(nav.stalled>=50){nav.recoveries++;nav.recoveryUntil=s.tick+Math.min(60,30+nav.recoveries*10);nav.recoveryGoal=recoveryPoint(s,u,goal);nav.planned=-1000;nav.stalled=0;}
 }
 if(nav.recoveryUntil>s.tick&&nav.recoveryGoal&&distance(u,nav.recoveryGoal)<30){nav.recoveryUntil=s.tick;nav.planned=-1000;}
 if(s.tick-nav.planned>=35||distance(goal,nav.goal)>110||!u.path.length){
  u.path=planRoute(s,u,goal);nav.goal=goal;nav.planned=s.tick;
 }
 const traffic=trafficFor(s,u);
 while(u.path.length>1&&(distance(u,u.path[0])<35||(lineWater(s.map,u,u.path[1],radius)&&trafficClear(u,u,u.path[1],traffic))))u.path.shift();
 const waypoint=nav.recoveryUntil>s.tick&&nav.recoveryGoal?nav.recoveryGoal:u.path[0]??goal,d=distance(u,waypoint),a=Math.atan2(waypoint.y-u.y,waypoint.x-u.x),turn=clamp(angleDiff(a,u.angle)*1.8,-1,1);
 let throttle=Math.abs(angleDiff(a,u.angle))>1.1?0:Math.abs(angleDiff(a,u.angle))>.55?.38:.9;
 if(u.path.length<=1)throttle=Math.min(throttle,clamp((d-22)/120,0,.9));
 if(u.path.length<=1&&(d<45||(d<100&&firingPosition))){throttle=0;nav.mode='hold';}
 if(nav.recoveryUntil>s.tick)nav.mode='recover';
 if(s.tick-nav.controlTick>=3||nav.mode==='recover'){
  nav.control=steer(s,u,waypoint,{throttle,turn},nav);nav.controlTick=s.tick;
 }
 return nav.control;
}
