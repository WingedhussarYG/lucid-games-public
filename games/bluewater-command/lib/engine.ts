import {navigateFleet,type NavigationState} from './navigation';
import {hasHullPhysics,integrateHulls,avoidTraffic,hullInWater} from './ship-collision';
import {hasWeapon,primaryWeapon,weaponRange,WEAPON_NAMES,type WeaponId} from './systems';
import {battleMap,capturePoints,terrainContains,type Ship,type SeaMap} from './naval';
export const WORLD={w:2400,h:1600}; export const DT=.1; export const MAX_TICKS=3000;
export type Input={t:number;throttle:number;turn:number;x:number;y:number;fire:boolean;weapon:WeaponId;ammo:'AP'|'HE';ability:0|1|2|3|4;auto:boolean;autopilot:boolean;autoMask:number;focus:number;retreat?:boolean};
export type CampaignBattle={id:string;zone:string;mission:'decisive'|'landing'|'convoy';missionTeam?:0|1;late?:Record<number,number>};
export type BattleConfig={officerIds?:string[];engineVersion?:2;commandVersion?:2;physicsVersion?:1|2;terrainVersion?:2;id:string;seed:number;mapId:string;difficulty:number;era:string;ships:Ship[];aa:number;shipAa?:number[];startedAt:number;sandbox:boolean;mode?:'raid'|'pvp'|'campaign';startHp?:number[];campaign?:CampaignBattle;allyCount?:number;bossId?:string;raidWeek?:number;viewUnit?:number};
export type Unit={id:number;ship:Ship;team:0|1;x:number;y:number;angle:number;speed:number;hp:number;cooldowns:number[];boost:number;boostCd:number;burnOwner:number;burn:number;smoke:number;sub:number;repair:number;repairs:number;abilityCd:number;deadAt:number;path:{x:number;y:number}[];target:number;damage:number;kills:number;aa:number;commandFocus?:number;commandRange?:number;nav?:NavigationState};
export type Projectile={id:number;x:number;y:number;fromX:number;fromY:number;tx:number;ty:number;angle:number;team:number;owner:number;damage:number;weapon:WeaponId;kind:'shell'|'torpedo'|'plane'|'missile';ammo:'AP'|'HE';life:number;total:number;target:number;speed:number};
export type Fx={x:number;y:number;age:number;kind:'hit'|'splash'|'sink'|'muzzle'|'collision';size:number};
export type Zone={x:number;y:number;owner:number;progress:number;capture:number};
export type KillEvent={id:number;tick:number;attacker:{id:number;name:string;team:0|1;classId:Ship['classId']};victim:{id:number;name:string;team:0|1;classId:Ship['classId']};weapon:string};
export type Sim={config:BattleConfig;tick:number;rng:number;map:SeaMap;units:Unit[];shots:Projectile[];effects:Fx[];zones:Zone[];score:[number,number];result:null|'victory'|'defeat'|'draw';shotId:number;log:KillEvent[];grid:boolean[];sightTick:number;sight:Map<number,boolean>;retreatAt?:number;landing?:number;foeRetreatAt?:number;admirals?:number[];signals?:{tick:number;kind:'focus'|'withdraw'|'reinforce';team:0|1;name?:string;count?:number}[]};
const clamp=(x:number,a:number,b:number)=>Math.max(a,Math.min(b,x));
const dist=(a:{x:number;y:number},b:{x:number;y:number})=>Math.hypot(a.x-b.x,a.y-b.y);
const angleDiff=(a:number,b:number)=>Math.atan2(Math.sin(a-b),Math.cos(a-b));
function rand(s:Sim){s.rng=(Math.imul(s.rng,1664525)+1013904223)>>>0;return s.rng/4294967296;}
export const onLand=terrainContains;
export function clearLine(s:Sim,a:{x:number;y:number},b:{x:number;y:number}){const n=Math.ceil(dist(a,b)/35);for(let i=1;i<n;i++)if(onLand(s.map,a.x+(b.x-a.x)*i/n,a.y+(b.y-a.y)*i/n,10))return false;return true;}
export function visible(s:Sim,u:Unit,team=0){if(u.team===team)return true;if(s.sightTick!==s.tick){s.sightTick=s.tick;s.sight.clear();}const key=team*20+u.id;if(s.sight.has(key))return s.sight.get(key)!;const seen=s.units.some(a=>a.hp>0&&a.team===team&&dist(a,u)<(u.sub>0?180:u.smoke>0?190:780*(a.ship.gear?.detection||1))&&clearLine(s,a,u));s.sight.set(key,seen);return seen;}
const GX=40,GY=27,CELL=60;
function pathTo(s:Sim,u:Unit,target:{x:number;y:number}){const sx=clamp(Math.floor(u.x/CELL),0,GX-1),sy=clamp(Math.floor(u.y/CELL),0,GY-1),ex=clamp(Math.floor(target.x/CELL),0,GX-1),ey=clamp(Math.floor(target.y/CELL),0,GY-1);const start=sy*GX+sx,end=ey*GX+ex;if(start===end)return [target];const prev=new Int16Array(GX*GY).fill(-1),queue=[start];prev[start]=start;let head=0;while(head<queue.length){const q=queue[head++];if(q===end)break;const x=q%GX,y=Math.floor(q/GX);for(const [dx,dy] of [[1,0],[-1,0],[0,1],[0,-1],[1,1],[-1,-1],[1,-1],[-1,1]]){const nx=x+dx,ny=y+dy,n=ny*GX+nx;if(nx<0||nx>=GX||ny<0||ny>=GY||prev[n]!==-1||s.grid[n]||s.grid[y*GX+nx]||s.grid[ny*GX+x])continue;prev[n]=q;queue.push(n);}}
 if(prev[end]===-1)return [];let q=end;const path=[];while(q!==start){path.push({x:(q%GX+.5)*CELL,y:(Math.floor(q/GX)+.5)*CELL});q=prev[q];}return path.reverse();}
export function createSim(config:BattleConfig):Sim{const map=battleMap(config.mapId,config.terrainVersion);const s:Sim={config,tick:0,rng:config.seed,map,units:[],shots:[],effects:[],zones:capturePoints(map).map(z=>({...z,owner:-1,progress:0,capture:-1})),score:[300,300],result:null,shotId:0,log:[],grid:[],sightTick:-1,sight:new Map()};
 for(let y=0;y<GY;y++)for(let x=0;x<GX;x++)s.grid.push(onLand(map,(x+.5)*CELL,(y+.5)*CELL,35));
 const allies=config.allyCount??10;
 config.ships.forEach((ship,i)=>{const team=i<allies?0:1;const count=team?config.ships.length-allies:allies,k=team?i-allies:i;s.units.push({id:i,ship,team,x:team?2220:180,y:!config.allyCount?140+k*142:count===1?800:140+k*1280/(count-1),angle:team?Math.PI:0,speed:0,hp:config.campaign?.late?.[i]?0:config.startHp?Math.max(1,Math.round(ship.hp*(config.startHp[i]??1))):ship.hp,cooldowns:[1+(k%3)*.5,1,5,5,2],boost:0,boostCd:0,burnOwner:-1,burn:0,smoke:0,sub:0,repair:0,repairs:3,abilityCd:0,deadAt:0,path:[],target:-1,damage:0,kills:0,aa:config.shipAa?.[i]??(i===0?config.aa:0)});});if(hasHullPhysics(config.physicsVersion)){for(const u of s.units){if(hullInWater(s.map,u))continue;const origin={x:u.x,y:u.y};let found=false;for(let r=8;r<=200&&!found;r+=8)for(let a=0;a<16;a++){const pose={x:origin.x+Math.cos(a*Math.PI/8)*r,y:origin.y+Math.sin(a*Math.PI/8)*r,angle:u.angle};if(hullInWater(s.map,u,pose)){Object.assign(u,pose);found=true;break;}}}}return s;}
function damage(s:Sim,target:Unit,amount:number,owner:number,fire=false,weapon='주포',effect=true){
 if(target.hp<=0)return;const shooter=s.units[owner];if(!shooter)return;
 const immortal=s.config.mode==='raid'&&target.team===1;
 const actual=immortal?Math.max(0,amount):Math.min(target.hp,Math.max(0,amount));if(!immortal)target.hp-=actual;shooter.damage+=actual;
 if(fire){target.burn=8;target.burnOwner=owner;}
 if(effect)s.effects.push({x:target.x,y:target.y,age:0,kind:'hit',size:18});
 if(target.hp<=0){target.deadAt=s.tick;shooter.kills++;s.score[shooter.team]+=55;s.score[target.team]=Math.max(0,s.score[target.team]-35);
 const identify=(u:Unit)=>({id:u.id,name:u.ship.name,team:u.team,classId:u.ship.classId});
 s.log.unshift({id:s.tick*20+target.id,tick:s.tick,attacker:identify(shooter),victim:identify(target),weapon});s.log=s.log.slice(0,8);
 s.effects.push({x:target.x,y:target.y,age:0,kind:'sink',size:48});}
}
export function shoot(s:Sim,u:Unit,tx:number,ty:number,weapon:WeaponId,ammo:'AP'|'HE',skill=1){
 if(!hasWeapon(u.ship,weapon)||u.cooldowns[weapon]>0||u.hp<=0)return;
 const kind:Projectile['kind']=weapon===4?'plane':weapon===3?'missile':weapon===2?'torpedo':'shell';
 if(u.sub>0&&kind==='shell')return;
 const distance=Math.hypot(tx-u.x,ty-u.y),range=weaponRange(u.ship,weapon);
 if(distance>range||(kind==='shell'&&!clearLine(s,u,{x:tx,y:ty})))return;
 u.cooldowns[weapon]=weapon===0?u.ship.reload:weapon===1?2.6:weapon===2?(u.ship.classId==='SS'?12:19):weapon===3?16:u.ship.reload;
 const target=s.units.filter(t=>t.team!==u.team&&t.hp>0&&visible(s,t,u.team)).sort((a,b)=>Math.hypot(a.x-tx,a.y-ty)-Math.hypot(b.x-tx,b.y-ty))[0];
 const bearing=Math.atan2(ty-u.y,tx-u.x),broadside=Math.abs(Math.sin(bearing-u.angle));
 const count=weapon===1?2:kind==='missile'?2:3;
 const gear=u.ship.gear;
 const factor=weapon===0?(.6+.4*broadside)*(gear?.mainDamage||1):weapon===1?(u.ship.classId==='BB'?.32:.2)*(gear?.secondaryDamage||1):weapon===2?1.9*(gear?.torpedoDamage||1):weapon===3?1.6:1.15*(gear?.aircraftDamage||1);
 for(let n=0;n<count;n++){
 const spread=kind==='shell'?((weapon===1?12:18)+distance*.03)/skill:kind==='torpedo'?0:16;
 const ax=tx+(rand(s)-.5)*spread*2,ay=ty+(rand(s)-.5)*spread*2;
 const a=Math.atan2(ay-u.y,ax-u.x)+(kind==='torpedo'?(n-1)*.09:0),sp=kind==='torpedo'?115:kind==='plane'?165:kind==='missile'?255:weapon===1?520:440;
 const travel=Math.max(.1,Math.hypot(ax-u.x,ay-u.y)/sp);
 s.shots.push({id:s.shotId++,x:u.x,y:u.y,fromX:u.x,fromY:u.y,tx:ax,ty:ay,angle:a,team:u.team,owner:u.id,damage:u.ship.damage*factor/count,weapon,kind,ammo:weapon===1?'HE':ammo,life:kind==='torpedo'?range/sp:kind==='shell'?travel:travel*1.8,total:travel,target:target?.id??-1,speed:sp});
 }
 s.effects.push({x:u.x+Math.cos(bearing)*24,y:u.y+Math.sin(bearing)*24,age:0,kind:'muzzle',size:weapon===1?8:14});
}
function ability(s:Sim,u:Unit,n:number){if(n===4&&u.boostCd<=0){u.boost=12;u.boostCd=48;}if(n===1&&u.repairs>0&&u.repair<=0&&u.hp<u.ship.hp){u.repairs--;u.repair=10;u.burn=0;}if(n===2&&u.abilityCd<=0){u.smoke=18;u.abilityCd=55;}if(n===3&&u.abilityCd<=0){if(u.ship.classId==='SS')u.sub=25;else u.smoke=s.config.era==='modern'?12:0;u.abilityCd=45;}}
function move(s:Sim,u:Unit,throttle:number,turn:number,autopilot=false){const handling=u.ship.classId==='BB'||u.ship.classId==='CV'?.34:.63;u.angle+=turn*handling*DT;const desired=u.ship.speed*throttle*(u.boost>0?1.35+(u.ship.gear?.boost||1)-1:1);u.speed+=(desired-u.speed)*DT*(autopilot&&(desired*u.speed<0||Math.abs(desired)<Math.abs(u.speed))?1.8:.45);const nx=u.x+Math.cos(u.angle)*u.speed*DT,ny=u.y+Math.sin(u.angle)*u.speed*DT;if(s.config.physicsVersion===2){u.x=nx;u.y=ny;return;}if(nx>28&&nx<WORLD.w-28&&ny>28&&ny<WORLD.h-28&&!onLand(s.map,nx,ny,18)){u.x=nx;u.y=ny;}else{u.speed*=.3;if(u.id!==0)u.angle+=DT*1.5;}}
function acquire(s:Sim,u:Unit,focus=-1){
 const enemies=s.units.filter(t=>t.hp>0&&t.team!==u.team&&visible(s,t,u.team));
 if(s.config.mode==='campaign'&&s.config.campaign?.missionTeam===1-u.team&&focus<0){const prize=enemies.filter(isTransport).sort((a,b)=>dist(a,u)-dist(b,u))[0];if(prize&&dist(prize,u)<u.ship.range*1.1)return prize;}
 const called=s.admirals?.[u.team]??-1;if(focus<0&&called>=0){const t=s.units[called];if(t.hp>0&&enemies.includes(t)&&dist(t,u)<=u.ship.range)return t;}
 return enemies.find(t=>t.id===focus)||enemies.sort((a,b)=>(dist(a,u)+(s.config.difficulty>=4?a.hp/a.ship.hp*150:0))-(dist(b,u)+(s.config.difficulty>=4?b.hp/b.ship.hp*150:0)))[0];
}
export const RETREAT_TICKS=150,CONVOY_TICKS=2100,LANDING_SECONDS=30,LANDING_WAIT=500;
export const isTransport=(u:{ship:Ship})=>u.ship.id.startsWith('transport-');
const fighting=(s:Sim,team:number)=>s.units.filter(u=>u.team===team&&u.hp>0&&!isTransport(u));
const weight=(u:Unit)=>Math.sqrt(u.hp*Math.max(1,u.ship.damage));
const signal=(s:Sim,kind:'focus'|'withdraw'|'reinforce',team:0|1,extra:{name?:string;count?:number}={})=>{s.signals=[{tick:s.tick,kind,team,...extra},...(s.signals||[])].slice(0,6);};
/** Fleet-level command in campaign battles. Both admirals concentrate fire, call in
 * reserves, and the enemy breaks off a lost action to save its remaining ships. */
function commandFleets(s:Sim){
 const battle=s.config.campaign;if(!battle)return;
 for(const team of [0,1] as const){
  const due=s.units.filter(u=>u.team===team&&battle.late?.[u.id]===s.tick);
  if(due.length){due.forEach(u=>{u.hp=Math.max(1,Math.round(u.ship.hp*(s.config.startHp?.[u.id]??1)));});signal(s,'reinforce',team,{count:due.length});}
 }
 if(s.tick%60)return;
 s.admirals=[0,1].map(team=>{
  const own=fighting(s,team),seen=s.units.filter(t=>t.team!==team&&t.hp>0&&visible(s,t,team as 0|1));
  const best=seen.map(t=>({t,score:own.filter(u=>dist(u,t)<=u.ship.range).length*(1.6-t.hp/t.ship.hp)*(isTransport(t)?1.4:1)})).sort((a,b)=>b.score-a.score||a.t.id-b.t.id)[0];
  if(!best||best.score<1)return -1;
  if(team===1&&s.admirals?.[1]!==best.t.id&&best.t.id===0)signal(s,'focus',1,{name:best.t.ship.name});
  return best.t.id;
 });
 if(s.foeRetreatAt===undefined&&s.tick>=600&&battle.missionTeam!==1&&!Object.entries(battle.late||{}).some(([id,at])=>s.units[+id].team===1&&at>s.tick)){
  const mine=fighting(s,0).reduce((n,u)=>n+weight(u),0),foe=fighting(s,1);
  if(foe.length&&foe.length<=4&&foe.reduce((n,u)=>n+weight(u),0)<mine*.3){s.foeRetreatAt=s.tick;signal(s,'withdraw',1,{count:foe.length});}
 }
}
/** Fixed sailing orders in a campaign battle: withdrawal, convoy stations and landing beaches. */
function sailingOrder(s:Sim,u:Unit){
 if(s.config.mode!=='campaign')return;
 if(s.retreatAt!==undefined&&u.team===0)return {x:70,y:u.y};
 if(s.foeRetreatAt!==undefined&&u.team===1)return {x:WORLD.w-70,y:u.y};
 if(!isTransport(u))return;
 const index=s.units.filter(v=>v.team===u.team&&isTransport(v)).indexOf(u);
 if(s.config.campaign?.mission==='landing'){if(s.tick<LANDING_WAIT)return {x:u.team?2220:180,y:500+index*300};const z=s.zones[1];return {x:z.x+(index-1)*70*(u.team?-1:1),y:z.y+(index-1)*90};}
 return {x:u.team?2080:320,y:Math.floor(s.tick/900)%2?1150-index*150:450+index*150};
}
function navigate(s:Sim,u:Unit,target?:Unit){
 const order=sailingOrder(s,u);if(order){const control=navigateFleet(s,u,undefined,order);move(s,u,control.throttle,control.turn,true);return;}
 if(s.config.physicsVersion===2){const control=navigateFleet(s,u,target);move(s,u,control.throttle,control.turn,true);return;}
 let goal:{x:number;y:number}=s.zones[(u.id+Math.floor(s.tick/850))%3];
 if(target&&dist(target,u)<u.ship.range*.82)goal={x:clamp(target.x+Math.cos(target.angle+Math.PI/2)*220,60,2340),y:clamp(target.y+Math.sin(target.angle+Math.PI/2)*220,60,1540)};
 if(u.ship.classId==='CV'&&target&&dist(target,u)<620)goal={x:clamp(u.x+(u.x-target.x)*.4,60,2340),y:clamp(u.y+(u.y-target.y)*.4,60,1540)};
 if(onLand(s.map,goal.x,goal.y,35))goal=s.zones[u.id%3];
 if(s.tick%35===u.id%35||!u.path.length){u.path=clearLine(s,u,goal)?[goal]:pathTo(s,u,goal);}
 if(u.path.length){if(dist(u,u.path[0])<55)u.path.shift();const point=u.path[0]||goal;const a=Math.atan2(point.y-u.y,point.x-u.x),d=angleDiff(a,u.angle);const throttle=Math.abs(d)>1.2?.35:dist(u,goal)<90?.2:.85,turn=clamp(d*2,-1,1),nav=s.config.physicsVersion===1?avoidTraffic(s,u,throttle,turn):{throttle,turn};move(s,u,nav.throttle,nav.turn);}
 else move(s,u,.25,1);
}
function fireAt(s:Sim,u:Unit,t:Unit,w:WeaponId,ammo:'AP'|'HE',skill=1){
 const speed=w===2?115:w===3?255:w===4?165:w===1?520:440,eta=dist(t,u)/speed,lead=w>=3?0:.35+skill*.55;
 shoot(s,u,t.x+Math.cos(t.angle)*t.speed*eta*lead,t.y+Math.sin(t.angle)*t.speed*eta*lead,w,ammo,skill);
}
export function step(s:Sim,input:Input,controls?:Record<number,Input>){if(s.result)return;s.tick++;const diff=s.config.difficulty;if(input.retreat&&s.config.mode==='campaign'&&s.retreatAt===undefined&&s.units[0].hp>0)s.retreatAt=s.tick;if(s.config.mode==='campaign')commandFleets(s);const physics=hasHullPhysics(s.config.physicsVersion),before=physics?s.units.map(u=>({x:u.x,y:u.y,angle:u.angle})):[],firstShot=s.shotId;
 for(const u of s.units){if(u.hp<=0)continue;
 u.cooldowns=u.cooldowns.map(c=>Math.max(0,c-DT));u.boost=Math.max(0,u.boost-DT);u.boostCd=Math.max(0,u.boostCd-DT);u.smoke=Math.max(0,u.smoke-DT);u.sub=Math.max(0,u.sub-DT);u.abilityCd=Math.max(0,u.abilityCd-DT);
 if(u.burn>0){u.burn-=DT;damage(s,u,u.ship.hp*.0015*DT,u.burnOwner,false,'화재',false);if(u.hp<=0)continue;}
 if(u.repair>0){u.repair-=DT;u.hp=Math.min(u.ship.hp,u.hp+u.ship.hp*.019*DT);}
 const command=controls?controls[u.id]:u.id===0?input:undefined;
 const selected=command&&s.config.commandVersion===2?s.units[command.focus]:undefined;
 const priority=selected&&selected.hp>0&&selected.team!==u.team?selected:undefined;
 const focusId=priority?.id??-1;
 const selectedRange=priority&&command?weaponRange(u.ship,command.weapon):undefined;
 if(command&&s.config.commandVersion===2&&(u.commandFocus!==focusId||u.commandRange!==selectedRange)){
  // A deliberate selection invalidates the former pursuit/hold/recovery route.
  u.commandFocus=focusId;u.commandRange=selectedRange;u.path=[];u.nav=undefined;
 }
 const target=priority?(visible(s,priority,u.team)?priority:undefined):acquire(s,u,command?.focus??-1);u.target=priority?.id??target?.id??-1;
 if(command){const input=command;
 if(input.ability)ability(s,u,input.ability);
 if(input.autopilot||s.retreatAt!==undefined)navigate(s,u,target);else move(s,u,input.throttle,input.turn);
 const focus=s.units[input.focus],locked=focus&&focus.hp>0&&focus.team!==u.team&&visible(s,focus,u.team)?focus:null;
 if(input.fire){if(locked)fireAt(s,u,locked,input.weapon,input.ammo);else shoot(s,u,input.x,input.y,input.weapon,input.ammo);}
 const mask=(input.auto?31:input.autoMask)|(s.config.commandVersion===2&&input.autopilot&&locked?(1<<input.weapon):0);
 for(let w=0;w<5;w++)if(mask&(1<<w)){
 const t=locked||(priority?undefined:s.units.filter(t=>t.hp>0&&t.team!==u.team&&visible(s,t,u.team)&&dist(t,u)<=weaponRange(u.ship,w as WeaponId)).sort((a,b)=>dist(a,u)-dist(b,u))[0]);
 if(t)fireAt(s,u,t,w as WeaponId,input.ammo);
 }
 }else{
 const skill=s.config.mode==='pvp'?1:u.team===1?.52+diff*.16:.9;navigate(s,u,target);
 if(target&&u.ship.damage>0){for(let w=0;w<5;w++)if(hasWeapon(u.ship,w as WeaponId))fireAt(s,u,target,w as WeaponId,rand(s)<.5?'AP':'HE',skill);
 if(u.ship.classId==='SS'&&u.abilityCd<=0&&dist(u,target)<450)ability(s,u,3);}
 if(u.hp<u.ship.hp*.55)ability(s,u,1);if(u.hp<u.ship.hp*.3&&u.abilityCd<=0)ability(s,u,2);
 }
 // Automatic short-range depth charges give escorts a counter to submerged submarines.
 if(['DD','CA','FF'].includes(u.ship.classId)&&s.tick%40===u.id%40){const sub=s.units.find(t=>t.team!==u.team&&t.hp>0&&t.sub>0&&dist(t,u)<190);if(sub)damage(s,sub,u.ship.damage*.7,u.id,false,'폭뢰');}
 }
 if(physics){const proposed=s.units.map(u=>({x:u.x,y:u.y}));integrateHulls(s,before);for(const p of s.shots)if(p.id>=firstShot){const u=s.units[p.owner],dx=u.x-proposed[u.id].x,dy=u.y-proposed[u.id].y;p.x+=dx;p.y+=dy;p.fromX+=dx;p.fromY+=dy;}}
 for(const p of s.shots){p.life-=DT;if(p.kind==='shell'){const f=clamp(1-p.life/p.total,0,1);p.x=p.fromX+(p.tx-p.fromX)*f;p.y=p.fromY+(p.ty-p.fromY)*f;if(p.life<=0){const hit=s.units.find(u=>u.team!==p.team&&u.hp>0&&u.sub<=0&&dist(u,{x:p.tx,y:p.ty})<32);if(hit)damage(s,hit,p.damage*(p.ammo==='HE'?.72:1-hit.ship.armor/140),p.owner,p.ammo==='HE'&&rand(s)<(p.weapon===1?.08:.28),WEAPON_NAMES[p.weapon]);else s.effects.push({x:p.tx,y:p.ty,age:0,kind:'splash',size:13});}}
 else{const target=s.units[p.target];if(p.kind==='plane'||p.kind==='missile'){if(target&&target.hp>0)p.angle+=clamp(angleDiff(Math.atan2(target.y-p.y,target.x-p.x),p.angle),-.08,.08);const escort=s.units.find(u=>u.team!==p.team&&u.hp>0&&dist(u,p)<185);if(escort&&rand(s)<DT*(p.kind==='plane'?.25:.1)*(1+escort.aa*.2)){p.life=-1;s.effects.push({x:p.x,y:p.y,age:0,kind:'hit',size:10});continue;}}p.x+=Math.cos(p.angle)*p.speed*DT;p.y+=Math.sin(p.angle)*p.speed*DT;if(p.kind==='torpedo'&&onLand(s.map,p.x,p.y)){p.life=-1;continue;}const hit=s.units.find(u=>u.team!==p.team&&u.hp>0&&(p.kind==='torpedo'||u.sub<=0)&&dist(u,p)<25);if(hit){damage(s,hit,p.damage*(p.kind==='missile'&&hit.smoke>0?.3:1),p.owner,false,WEAPON_NAMES[p.weapon]);p.life=-1;}}
 }
 s.shots=s.shots.filter(p=>p.life>0);s.effects=s.effects.filter(e=>(e.age+=DT)<(e.kind==='sink'?4:1.1));
 if(s.config.mode==='raid'){
 // Escalating pressure prevents an immortal boss from being kited indefinitely.
 if(s.tick%40===0)for(const u of s.units.filter(u=>u.team===0&&u.hp>0)){const boss=s.units[s.config.allyCount??5];damage(s,u,(2200+s.tick*6)*(1+Math.max(0,20-u.ship.tier)*.08)*(s.config.bossId==='serpent'?1.08:1),boss.id,false,s.config.bossId==='serpent'?'해룡의 격랑':'집중 제압 사격');}
 if(!s.units.some(u=>u.team===0&&u.hp>0)||s.tick>=MAX_TICKS)s.result='defeat';return;
 }
 for(const z of s.zones){const near=s.units.filter(u=>u.hp>0&&u.sub<=0&&dist(u,z)<145);const a=near.some(u=>u.team===0),b=near.some(u=>u.team===1);if(a!==b){const team=a?0:1;if(z.capture!==team){z.capture=team;z.progress=0;}if(z.owner!==team){z.progress+=DT;if(z.progress>=10){z.owner=team;z.progress=0;}}}else if(!a&&!b)z.progress=Math.max(0,z.progress-DT*.4);if(z.owner!==-1)s.score[z.owner as 0|1]+=DT*1.15;}
 if(s.retreatAt!==undefined&&s.tick-s.retreatAt>=RETREAT_TICKS){s.result='defeat';return;}
 if(s.foeRetreatAt!==undefined&&s.tick-s.foeRetreatAt>=RETREAT_TICKS&&s.units.some(u=>u.team===0&&u.hp>0)){s.result='victory';return;}
 const mission=s.config.mode==='campaign'?s.config.campaign:undefined;
 if(mission?.missionTeam!==undefined&&mission.mission!=='decisive'){missionResult(s,mission.mission,mission.missionTeam);return;}
 const alive=[s.units.filter(u=>u.team===0&&u.hp>0).length,s.units.filter(u=>u.team===1&&u.hp>0).length];if(!alive[1]||s.score[0]>=1000)s.result='victory';else if(!alive[0]||s.score[1]>=1000)s.result='defeat';else if(s.tick>=MAX_TICKS){if(Math.abs(s.score[0]-s.score[1])<1)s.result=alive[0]===alive[1]?'draw':alive[0]>alive[1]?'victory':'defeat';else s.result=s.score[0]>s.score[1]?'victory':'defeat';}
}
/** Convoy: keep most transports afloat until the relief arrives. Landing: hold them off the middle beach. */
function missionResult(s:Sim,mission:'landing'|'convoy',team:0|1){
 const transports=s.units.filter(u=>u.team===team&&isTransport(u)),afloat=transports.filter(u=>u.hp>0),raiders=s.units.some(u=>u.team!==team&&u.hp>0);
 const end=(winner:number)=>{s.result=winner===0?'victory':'defeat';};
 if(mission==='landing'){
  const beach=s.zones[1];if(afloat.some(u=>dist(u,beach)<190))s.landing=(s.landing||0)+DT;
  if(!raiders||(s.landing||0)>=LANDING_SECONDS)return end(team);
  if(!afloat.length||s.tick>=MAX_TICKS)return end(1-team);return;
 }
 if(!raiders)return end(team);
 if(afloat.length*2<transports.length)return end(1-team);
 if(s.tick>=CONVOY_TICKS)end(team);
}
export const neutralInput=():Input=>({t:0,throttle:0,turn:0,x:1200,y:800,fire:false,weapon:0,ammo:'AP',ability:0,auto:false,autopilot:false,autoMask:2,focus:-1});
export function replay(config:BattleConfig,events:Input[],ticks:number){const s=createSim(config);let idx=0,input=neutralInput();for(let i=0;i<ticks&&!s.result;i++){while(idx<events.length&&events[idx].t<=i)input=events[idx++];step(s,input);input={...input,ability:0};}return s;}
