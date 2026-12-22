import {CAMPAIGN_SHIPS,battleShip,campaignShip,shipCost,type CampaignShip} from './campaign-ships';
import {fleetNation,scenarioDef,zoneDef,type LandDef,type NationDef,type ScenarioDef,type ScenarioId,type Side} from './campaign-data';
import {TERRAIN_VERSION,type Ship} from './naval';
import {PHYSICS_VERSION} from './ship-collision';
import type {BattleConfig} from './engine';
// Turn-based World War campaign. Pure functions over JSON state: orders → clashes → landings → upkeep.
// Sea control is stored from side A's point of view (+100 A … -100 B).
export type MissionType='decisive'|'landing'|'convoy';
export type CShip={hp:number;repair:number;fleet:string};
export type CFleet={id:string;name:string;nation:string;zone:string;order:string|null;ships:string[]};
export type CNation={points:number;joined:boolean;lost:number;sunk:number;aid:string[];landed:number;anger:number};
/** One side's current offensive. Every navy on that side weighs it when it picks a sea. */
export type WarPlan={side:Side;zone:string;by:string;until:number;since:number;reason:'offensive'|'revenge'|'recover'|'defend'|'request'};
export type TurnReport={turn:number;moves:{nation:string;from:string;to:string;ships:number}[];battles:{zone:string;winner:Side|null;aNations:string[];bNations:string[];lost:number;mine:boolean;manual:boolean}[];lands:{id:string;from:string;to:string}[];swing:Record<string,number>;raids:{nation:string;zone:string;loss:number}[]};
export type ClashOutcome={winner:Side|null;manual:boolean;retreat?:Side;lost:string[];crippled:string[];control:number};
export type Clash={id:string;zone:string;mission:MissionType;missionSide?:Side;a:string[];b:string[];aNations:string[];bNations:string[];mine:boolean;joint?:boolean;op?:string;aLate?:string[];bLate?:string[];outcome?:ClashOutcome};
export type CEvent={turn:number;kind:'battle'|'land'|'ship'|'war'|'info';text:string;good?:boolean};
export type Campaign={version:1;id:string;scenario:ScenarioId;nation:string;difficulty:number;startTurn:number;startedAt:number;rng:number;turn:number;phase:'orders'|'clash'|'battle'|'over';zones:Record<string,{control:number;hold:number}>;lands:Record<string,{controller:string;aid?:string}>;landing:Record<string,string>;nations:Record<string,CNation>;fleets:CFleet[];ships:Record<string,CShip>;gone:string[];convoy:{zone:string;side:Side}|null;clashes:Clash[];battle:{clashId:string;battleId:string}|null;applied:string[];log:CEvent[];plans:WarPlan[];report:TurnReport|null;quiet:number;result?:{outcome:'victory'|'defeat'|'draw';reason:string;turn:number};battles:number;wins:number};
export type CampaignRecord={id:string;scenario:ScenarioId;nation:string;difficulty:number;outcome:'victory'|'defeat'|'draw'|'abandoned';turns:number;battles:number;wins:number;at:number};
export type CampaignSlot={current:Campaign|null;records:CampaignRecord[]};
export type CampaignState={normal:CampaignSlot;sandbox:CampaignSlot};
export type UnitResult={id:string;hp:number};
export const FLEET_LIMIT=6,BATTLE_LIMIT=10,MAX_FLEETS=4,LAND_CONTROL=60,LAND_HOLD=2,REPAIR_TURNS=3,TRANSPORTS=3;
const CLASS_NEED:Record<MissionType,string[]>={decisive:['BB','CV','CA'],landing:['BB','CA','DD'],convoy:['DD','CA','SS']};
export const missionClasses=(m:MissionType)=>CLASS_NEED[m];
function demand(ok:unknown,message:string):asserts ok{if(!ok)throw new Error(message);}
const clamp=(v:number,a:number,b:number)=>Math.max(a,Math.min(b,v));
function rand(c:Campaign){c.rng=(Math.imul(c.rng,1664525)+1013904223)>>>0;return c.rng/4294967296;}
export const defOf=(c:Campaign)=>scenarioDef(c.scenario);
export const nationDef=(c:{scenario:string},id:string)=>scenarioDef(c.scenario).nations.find(n=>n.id===id);
/** Neutral or unlisted owners stand with the Allies, except the two Axis partners. */
export const sideOf=(c:{scenario:string},nation:string):Side=>nationDef(c,nation)?.side??(['DE','IT','JP','TR'].includes(nation)?'B':'A');
export const other=(s:Side):Side=>s==='A'?'B':'A';
const sign=(s:Side)=>s==='A'?1:-1;
export const controlFor=(c:Campaign,zone:string,side:Side)=>c.zones[zone].control*sign(side);
export const mySide=(c:Campaign)=>sideOf(c,c.nation);
export function turnDate(s:ScenarioDef,turn:number){const m=s.month-1+(turn-1)*2;return {year:s.year+Math.floor(m/12),month:m%12+1};}
const stamp=(s:ScenarioDef,turn:number)=>{const d=turnDate(s,turn);return d.year*100+d.month;};
export const zoneOpen=(c:{scenario:string;turn:number},zone:string)=>(scenarioDef(c.scenario).opens?.[zone]??1)<=c.turn;
export const readyDate=(s:ScenarioDef,ship:CampaignShip)=>Math.max(ship.ready,s.year*100+s.month>=191401&&stamp(s,s.turns)>=194112?s.refit?.[ship.english]??0:0);
export const shipStrength=(id:string,hp=1)=>{const s=campaignShip(id);return STRENGTH[s.classId]*(1+(s.tier-1)*.075)**EXP.tier*Math.max(0,hp)**EXP.hp;};
// Fitted to full engine battles; see scripts/check-campaign.cjs for the comparison.
export const STRENGTH:Record<string,number>={BB:1.5,CA:1,DD:.66,CV:1.42,SS:.62,FF:.5};
export const EXP={tier:1.45,hp:.88,odds:4.3};
const fleetShips=(c:Campaign,f:CFleet)=>f.ships.filter(id=>c.ships[id]&&c.ships[id].repair===0);
const fleetPower=(c:Campaign,f:CFleet)=>fleetShips(c,f).reduce((n,id)=>n+shipStrength(id,c.ships[id].hp),0);
const active=(c:Campaign,f:CFleet)=>c.nations[f.nation]?.joined&&fleetShips(c,f).length>0;
const event=(c:Campaign,kind:CEvent['kind'],text:string,good?:boolean)=>{c.log.unshift({turn:c.turn,kind,text,...(good===undefined?{}:{good})});c.log=c.log.slice(0,80);};
const lead=(c:Campaign,side:Side)=>side===mySide(c)?c.nation:defOf(c).nations.find(n=>n.side===side&&c.nations[n.id]?.joined)?.id??defOf(c).nations.find(n=>n.side===side)!.id;

export function createCampaign(scenario:string,nation:string,difficulty:number,seed:number,now:number,id:string):Campaign{
 const s=scenarioDef(scenario),player=s.nations.find(n=>n.id===nation&&n.playable);demand(player,'시나리오에서 고를 수 있는 국가를 선택하십시오.');
 demand(Number.isInteger(difficulty)&&difficulty>=1&&difficulty<=5,'난이도를 확인하십시오.');
 const start=player.starts??1;
 const c:Campaign={version:1,id,scenario:s.id,nation,difficulty,startTurn:start,startedAt:now,rng:seed>>>0,turn:start,phase:'orders',zones:Object.fromEntries(s.zones.map(z=>[z,{control:s.control[z]??0,hold:0}])),lands:Object.fromEntries(s.lands.map(l=>[l.id,{controller:l.controller}])),landing:{},nations:{},fleets:[],ships:{},gone:[],convoy:null,clashes:[],battle:null,applied:[],log:[],plans:[],report:null,quiet:0,battles:0,wins:0};
 // A late entrant begins on its historical date with the map as it stood then.
 for(const p of s.past)if(p.turn<start){if(p.land)c.lands[p.land[0]].controller=p.land[1];for(const [z,v] of p.control||[])c.zones[z].control=v;}
 for(const z of Object.values(c.zones))z.hold=Math.abs(z.control)>=LAND_CONTROL?LAND_HOLD:0;
 for(const n of s.nations){
  const joins=n.id===nation?start:n.joins;if(joins>s.turns)continue;
  c.nations[n.id]={points:0,joined:false,lost:0,sunk:0,aid:[],landed:0,anger:0};
  if(joins<=start)join(c,n,true);
 }
 rollConvoy(c);makePlans(c);planTurn(c);
 event(c,'info',`${player.name} 해군이 ${s.name}에 참전합니다. 추천 배치를 채워 두었습니다.`);
 return c;
}
function join(c:Campaign,n:NationDef,initial=false){
 const s=defOf(c),state=c.nations[n.id];state.joined=true;state.points=8+(n.id===c.nation?4:0);
 const taken=new Set(Object.keys(c.ships));
 n.fleets.forEach((f,i)=>{
  const fleet:CFleet={id:`${n.id}-${i+1}`,name:f.name,nation:n.id,zone:f.zone,order:null,ships:[]};
  for(const key of f.ships.split(' ')){const name=key.replace(/_/g,' '),ship=CAMPAIGN_SHIPS.find(x=>x.nation===fleetNation(n.id)&&x.english===name);
   if(!ship)throw new Error(`Unknown campaign ship ${n.id} ${name}`);
   if(taken.has(ship.id)||c.gone.includes(ship.id))continue;taken.add(ship.id);
   // Ships not yet in service on a late or early start join when they are commissioned.
   if(readyDate(s,ship)>stamp(s,c.turn))continue;
   c.ships[ship.id]={hp:1,repair:0,fleet:fleet.id};fleet.ships.push(ship.id);
  }
  c.fleets.push(fleet);
 });
 // After the opening date, older war years have already added some ships to the fleets.
 const extra=Math.floor(Math.max(0,c.turn-(n.joins>s.turns?c.turn:n.joins))/6);
 for(let i=0;i<extra;i++){const pool=recruitable(c,n.id);const f=c.fleets.find(f=>f.nation===n.id&&f.ships.length<FLEET_LIMIT);if(!pool.length||!f)break;const ship=pool[0];c.ships[ship.id]={hp:1,repair:0,fleet:f.id};f.ships.push(ship.id);}
 if(!initial)event(c,'war',`${n.name} 참전`,n.side===mySide(c));
}
/** Named ships still fitting out when the war began join their fleet on their historical date. */
function commission(c:Campaign){
 const s=defOf(c),now=stamp(s,c.turn),before=stamp(s,c.turn-1);
 for(const n of s.nations)if(c.nations[n.id]?.joined)n.fleets.forEach((def,i)=>{const f=c.fleets.find(f=>f.id===`${n.id}-${i+1}`);if(!f)return;
  for(const key of def.ships.split(' ')){const ship=CAMPAIGN_SHIPS.find(x=>x.nation===fleetNation(n.id)&&x.english===key.replace(/_/g,' '))!,date=readyDate(s,ship);
   if(date<=before||date>now||c.ships[ship.id]||c.gone.includes(ship.id)||assigned(c,f).length>=FLEET_LIMIT)continue;
   c.ships[ship.id]={hp:1,repair:1,fleet:f.id};if(n.id===c.nation)event(c,'ship',`${ship.name} 취역 · ${f.name}`,true);}});
}
/** Ships this navy can commission now: its own list plus those of liberated allies that field a navy. */
export function recruitable(c:Campaign,nation:string){
 const s=defOf(c),now=stamp(s,c.turn),lists=new Set([fleetNation(nation),...(c.nations[nation]?.aid||[]).filter(id=>nationDef(c,id)).map(fleetNation)]);
 const free=nationDef(c,nation)?.free;if(free&&nation!=='KR')lists.add('GB');
 return CAMPAIGN_SHIPS.filter(x=>lists.has(x.nation)&&readyDate(s,x)<=now&&!c.ships[x.id]&&!c.gone.includes(x.id)&&(x.nation===fleetNation(nation)||!free||['DD','CA','SS'].includes(x.classId))).filter(x=>x.ready>(s.year-28)*100).sort((a,b)=>b.tier-a.tier||a.id.localeCompare(b.id));
}
export function campaignIncome(c:Campaign,nation:string){
 const def=nationDef(c,nation);if(!def||!c.nations[nation]?.joined)return 0;
 let total=def.income;
 for(const l of defOf(c).lands){const state=c.lands[l.id],owner=state.aid??state.controller;
  // A power that has not entered the war yet keeps its own income; countries without a navy support their side's leader.
  if(c.nations[owner]&&!c.nations[owner].joined)continue;
  const payee=c.nations[owner]?owner:lead(c,sideOf(c,state.controller));
  if(payee===nation&&!(l.core&&controlFor(c,l.zone,sideOf(c,nation))<=-LAND_CONTROL))total+=l.income;}
 return total;
}
/** Submarines in enemy supply waters cut points unless escorts are present. */
export function raidLoss(c:Campaign,nation:string){
 const side=sideOf(c,nation);let loss=0;
 for(const z of defOf(c).zones){
  if(!defOf(c).lands.some(l=>l.zone===z&&(c.lands[l.id].aid??c.lands[l.id].controller)===nation))continue;
  const subs=c.fleets.filter(f=>f.zone===z&&sideOf(c,f.nation)!==side&&active(c,f)).flatMap(f=>fleetShips(c,f)).filter(id=>campaignShip(id).classId==='SS').length;
  const escorts=c.fleets.filter(f=>f.zone===z&&sideOf(c,f.nation)===side&&active(c,f)).flatMap(f=>fleetShips(c,f)).filter(id=>campaignShip(id).classId==='DD').length;
  loss+=Math.max(0,subs-escorts);
 }
 return Math.min(loss,3);
}
export const friendlyPort=(c:Campaign,f:CFleet)=>controlFor(c,f.zone,sideOf(c,f.nation))>=0;
export function canLand(c:Campaign,nation:string,land:LandDef){
 const side=sideOf(c,nation),z=c.zones[land.zone];
 return !land.core&&zoneOpen(c,land.zone)&&sideOf(c,c.lands[land.id].controller)!==side&&controlFor(c,land.zone,side)>=LAND_CONTROL&&z.hold>=LAND_HOLD&&c.fleets.some(f=>f.zone===land.zone&&sideOf(c,f.nation)===side&&active(c,f));
}
export const landCost=(c:Campaign,l:LandDef)=>l.cost;

// ---------- orders ----------
export function orderFleet(c:Campaign,fleetId:string,target:string|null){
 demand(c.phase==='orders','지금은 함대를 옮길 수 없습니다.');
 const f=c.fleets.find(f=>f.id===fleetId&&f.nation===c.nation);demand(f,'내 함대를 선택하십시오.');
 if(target===null||target===f.zone){f.order=null;return;}
 if(target==='repair'){demand(friendlyPort(c,f),'제해권이 우리 쪽인 해역에서만 정비할 수 있습니다.');f.order='repair';return;}
 demand(c.zones[target]&&zoneDef(f.zone).links.includes(target)||c.zones[target]&&zoneDef(target).links.includes(f.zone),'이어진 이웃 해역으로만 이동할 수 있습니다.');
 demand(zoneOpen(c,target),'아직 전쟁이 닿지 않은 해역입니다.');demand(fleetShips(c,f).length,'출항할 수 있는 함선이 없습니다.');f.order=target;
}
export const neighbours=(c:{scenario:string;turn:number},zone:string)=>scenarioDef(c.scenario).zones.filter(z=>(zoneDef(zone).links.includes(z)||zoneDef(z).links.includes(zone))&&zoneOpen(c,z));
export function recruitShip(c:Campaign,shipId:string,fleetId:string,nation=c.nation){
 demand(c.phase==='orders'||nation!==c.nation,'지금은 증원할 수 없습니다.');
 const ship=recruitable(c,nation).find(x=>x.id===shipId);demand(ship,'증원할 수 없는 함선입니다.');
 const f=c.fleets.find(f=>f.id===fleetId&&f.nation===nation);demand(f,'함대를 선택하십시오.');
 demand(assigned(c,f).length<FLEET_LIMIT,'함대 정원 6척이 찼습니다.');
 const cost=shipCost(ship);demand(c.nations[nation].points>=cost,'지원점이 부족합니다.');
 c.nations[nation].points-=cost;c.ships[ship.id]={hp:1,repair:1,fleet:f.id};
}
/** Afloat and in dock: both hold a berth, so a repaired ship can always return. */
export const assigned=(c:Campaign,f:CFleet)=>Object.keys(c.ships).filter(id=>c.ships[id].fleet===f.id);
export function transferShip(c:Campaign,shipId:string,fleetId:string){
 demand(c.phase==='orders','지금은 편성을 바꿀 수 없습니다.');
 const ship=c.ships[shipId],from=c.fleets.find(f=>f.id===ship?.fleet&&f.nation===c.nation),to=c.fleets.find(f=>f.id===fleetId&&f.nation===c.nation);
 demand(ship&&from&&to,'내 함대의 함선을 선택하십시오.');demand(from.zone===to.zone||ship.repair>0,'같은 해역에 있는 함대끼리만 함선을 옮길 수 있습니다.');demand(assigned(c,to).length<FLEET_LIMIT,'함대 정원 6척이 찼습니다.');
 from.ships=from.ships.filter(id=>id!==shipId);ship.fleet=to.id;if(ship.repair===0)to.ships.push(shipId);if(!from.ships.length)from.order=null;
}
export function setFlagship(c:Campaign,shipId:string){
 demand(c.phase==='orders'||c.phase==='clash','지금은 기함을 바꿀 수 없습니다.');
 const f=c.fleets.find(f=>f.nation===c.nation&&f.ships.includes(shipId));demand(f,'출항할 수 있는 내 함선을 고르십시오.');
 f.ships=[shipId,...f.ships.filter(id=>id!==shipId)];
 for(const clash of c.clashes)for(const key of ['a','b'] as const)if(clash[key].includes(shipId))clash[key]=[shipId,...clash[key].filter(id=>id!==shipId)];
}
export const repairPrice=(c:Campaign,id:string)=>Math.max(1,Math.ceil(shipCost(campaignShip(id))*(c.ships[id].repair>0?.5:(1-c.ships[id].hp)*.6)));
export function rushRepair(c:Campaign,shipId:string,nation=c.nation){
 const ship=c.ships[shipId],f=c.fleets.find(f=>f.id===ship?.fleet&&f.nation===nation);demand(ship&&f,'내 함선을 선택하십시오.');
 demand(ship.repair>1||(ship.repair===0&&ship.hp<1),'긴급 수리가 필요하지 않습니다.');
 demand(ship.repair>0||friendlyPort(c,f),'제해권이 우리 쪽인 해역에서만 수리할 수 있습니다.');
 const cost=repairPrice(c,shipId);demand(c.nations[nation].points>=cost,'지원점이 부족합니다.');c.nations[nation].points-=cost;
 if(ship.repair>0)ship.repair=1;else ship.hp=1;
}
export function orderLanding(c:Campaign,landId:string,nation=c.nation){
 demand(c.phase==='orders'||nation!==c.nation,'지금은 상륙을 명령할 수 없습니다.');
 const land=defOf(c).lands.find(l=>l.id===landId);demand(land,'상륙 지점을 확인하십시오.');
 if(c.landing[landId]===nation){delete c.landing[landId];c.nations[nation].points+=landCost(c,land);return;}
 demand(!c.landing[landId],'이미 상륙 작전이 준비된 곳입니다.');demand(canLand(c,nation,land),'제해권 +60 이상을 2턴 지키고 함대가 머물러 있어야 상륙할 수 있습니다.');
 demand(c.nations[nation].points>=landCost(c,land),'지원점이 부족합니다.');c.nations[nation].points-=landCost(c,land);c.landing[landId]=nation;
}

// ---------- staff plan: used for computer navies and for the player's suggested orders ----------
function presence(c:Campaign,zone:string,side:Side){return c.fleets.filter(f=>f.zone===zone&&sideOf(c,f.nation)===side&&active(c,f)).reduce((n,f)=>n+fleetPower(c,f),0);}
function zoneValue(c:Campaign,zone:string,nation:string){
 const s=defOf(c),side=sideOf(c,nation),def=nationDef(c,nation)!,control=controlFor(c,zone,side);let v=2;
 for(const l of s.lands.filter(l=>l.zone===zone)){const enemy=sideOf(c,c.lands[l.id].controller)!==side;v+=l.core?(enemy?1:1.5):l.income*(enemy?1.5:.8);}
 for(const goal of [def.goal,s.sideGoal[side]]){
  if(goal.control?.some(([z,n])=>z===zone&&control<n))v+=4;
  if(goal.lands?.some(id=>s.lands.find(l=>l.id===id)?.zone===zone&&sideOf(c,c.lands[id].controller)!==side))v+=6;
  if(goal.hold?.zones.includes(zone))v+=Math.abs(control)<50?3:1;
 }
 if(control>=90)v*=.25;else if(control>=LAND_CONTROL)v*=.6;
 if(c.convoy?.zone===zone)v+=2;
 return v;
}
const distanceTo=(c:Campaign,from:string,to:string)=>{let reach=new Set([from]),steps=0;while(!reach.has(to)&&steps<6){const next=new Set(reach);for(const z of reach)for(const n of neighbours(c,z))next.add(n);if(next.size===reach.size)return 9;reach=next;steps++;}return reach.has(to)?steps:9;};
/** Navies keep to the seas they could supply. Only the player may send a fleet further. */
const FAR_SEAS=['korea','japan','aleutian','central','hawaii','philippine','solomon','malacca'];
export function sails(c:{scenario:string},nation:string,zone:string){
 if(['DE','IT','FR','FF','SU','PL','NO','RU','TR'].includes(nation))return !FAR_SEAS.includes(zone);
 if(['JP','CW','KR'].includes(nation))return zoneDef(zone).theatre==='pacific';
 return true;
}
/** Admirals plan each front apart, so a crisis in the North Sea does not empty the Mediterranean. */
const front=(zone:string)=>zone==='wmed'||zone==='emed'?'mediterranean':zoneDef(zone).theatre;
/** The joint operation of one side on the front that contains this sea. */
export const planAt=(c:Pick<Campaign,'plans'>,side:Side,zone:string)=>c.plans.find(p=>p.side===side&&front(p.zone)===front(zone));
const REASON:Record<WarPlan['reason'],string>={offensive:'공세',revenge:'보복 공세',recover:'탈환 작전',defend:'방어 작전',request:'공동 작전'};
export const planName=(p:WarPlan)=>REASON[p.reason];
/** Each side keeps one joint operation. It answers what the other side just did: losses
 * invite revenge, lost lands a counter-landing, and a breakthrough a combined defence. */
function makePlans(c:Campaign){
 const s=defOf(c);
 const theatres=[...new Set(s.zones.filter(z=>zoneOpen(c,z)).map(front))].filter(t=>s.zones.filter(z=>zoneOpen(c,z)&&front(z)===t).length>1);
 for(const side of ['A','B'] as const)for(const theatre of theatres){
  const plan=c.plans.find(p=>p.side===side&&front(p.zone)===theatre),foe=other(side);
  if(plan&&plan.until>=c.turn&&zoneOpen(c,plan.zone)&&!(plan.reason!=='defend'&&controlFor(c,plan.zone,side)>=90))continue;
  const navies=s.nations.filter(n=>n.side===side&&c.nations[n.id]?.joined),fleets=c.fleets.filter(f=>sideOf(c,f.nation)===side&&active(c,f));c.plans=c.plans.filter(p=>p!==plan);if(!fleets.length)continue;
  const total=fleets.reduce((n,f)=>n+fleetPower(c,f),0),player=side!==mySide(c)?c.nation:null,anger=navies.reduce((n,x)=>n+c.nations[x.id].anger,0);
  let best:{score:number;plan:WarPlan}|null=null;
  for(const z of s.zones.filter(z=>zoneOpen(c,z)&&front(z)===theatre)){
   const near=fleets.filter(f=>sails(c,f.nation,z)&&distanceTo(c,f.zone,z)<=2);if(!near.length)continue;
   const control=controlFor(c,z,side),enemy=presence(c,z,foe),power=near.reduce((n,f)=>n+fleetPower(c,f),0);
   const taken=s.lands.some(l=>l.zone===z&&sideOf(c,l.owner)===side&&sideOf(c,c.lands[l.id].controller)===foe);
   const playerHere=!!player&&(c.fleets.some(f=>f.nation===player&&f.zone===z)||s.lands.some(l=>l.zone===z&&(c.lands[l.id].aid??c.lands[l.id].controller)===player));
   const core=s.lands.some(l=>l.zone===z&&l.core&&sideOf(c,l.controller)===side);
   const reason:WarPlan['reason']=core&&(enemy>0||control<20)?'defend':playerHere&&anger>=2?'revenge':taken?'recover':'offensive';
   let score=Math.max(...navies.map(n=>zoneValue(c,z,n.id)))+(taken?3:0)+(playerHere?1.5+Math.min(4,anger):0)+(reason==='defend'?6:0)-Math.max(0,enemy-power)*2+rand(c)*3;
   if(control>=70&&reason!=='defend')score*=.35;if(power<total*.25)score-=2;
   const by=near.sort((a,b)=>fleetPower(c,b)-fleetPower(c,a))[0].nation;
   if(!best||score>best.score)best={score,plan:{side,zone:z,by,since:c.turn,until:c.turn+2,reason}};
  }
  if(!best)continue;c.plans.push(best.plan);const zone=zoneDef(best.plan.zone).name,who=nationDef(c,best.plan.by)!.name;
  if(best.plan.reason==='revenge')for(const n of navies)c.nations[n.id].anger=0;
  event(c,'war',side===mySide(c)?`아군 ${REASON[best.plan.reason]} 준비 · ${who} 주도 · ${zone}`:`첩보 · ${who}의 ${REASON[best.plan.reason]} 징후 · ${zone}`,side===mySide(c));
 }
}
export const RALLY_COST=3;
/** The player may ask the alliance to gather in one sea for the next three turns. */
export function rallyAllies(c:Campaign,zone:string){
 demand(c.phase==='orders','지금은 공동 작전을 제안할 수 없습니다.');demand(c.zones[zone]&&zoneOpen(c,zone),'작전 해역을 확인하십시오.');
 const side=mySide(c),current=planAt(c,side,zone);demand(!(current?.reason==='request'&&current.since===c.turn),'이번 턴에는 이미 공동 작전을 제안했습니다.');
 demand(defOf(c).nations.some(n=>n.id!==c.nation&&n.side===side&&c.nations[n.id]?.joined&&c.fleets.some(f=>f.nation===n.id&&active(c,f))),'함께할 동맹 함대가 없습니다.');
 demand(c.nations[c.nation].points>=RALLY_COST,'지원점이 부족합니다.');c.nations[c.nation].points-=RALLY_COST;
 c.plans=[...c.plans.filter(p=>p!==current),{side,zone,by:c.nation,since:c.turn,until:c.turn+2,reason:'request'}];event(c,'war',`동맹에 공동 작전 제안 · ${zoneDef(zone).name}`,true);
}
function planFleet(c:Campaign,f:CFleet,committed:Record<string,number>){
 if(!active(c,f)){f.order=null;return;}
 const side=sideOf(c,f.nation),foe=other(side),power=fleetPower(c,f),ships=fleetShips(c,f),health=ships.reduce((n,id)=>n+c.ships[id].hp,0)/ships.length;
 if((health<.55||ships.length<=1)&&friendlyPort(c,f)&&!presence(c,f.zone,foe)){f.order='repair';return;}
 let best=f.zone,bestScore=-Infinity;
 for(const z of [f.zone,...neighbours(c,f.zone).filter(z=>sails(c,f.nation,z))]){
  const enemy=presence(c,z,foe),near=neighbours(c,z).reduce((n,x)=>n+presence(c,x,foe),0)*.3,friends=committed[z]||0,allies=f.nation===c.nation?c.fleets.filter(k=>k.nation!==f.nation&&k.zone===z&&sideOf(c,k.nation)===side&&active(c,k)).reduce((n,k)=>n+fleetPower(c,k),0)*.7:0,ratio=(power+friends+allies)/Math.max(.1,enemy);
  let score=zoneValue(c,z,f.nation)*(1-Math.min(.75,friends/(power*3)));
  if(enemy)score+=ratio>1.35?5:ratio>.95?2:ratio>.7?-3:-10;else if(near>power+friends)score-=2;
  if(health<.6&&enemy)score-=6;if(z===f.zone)score+=.4;
  // Enemy admirals look for the player's fleet, and look harder the longer it has stayed out of action.
  const player=c.fleets.some(k=>k.nation===c.nation&&k.zone===z&&active(c,k));
  if(side!==mySide(c)&&player&&ratio>.75)score+=1.5+Math.min(6,c.quiet*2.5);
  // A small fleet kept in the rear is advised to close with the nearest front.
  if(f.nation===c.nation&&c.quiet>1){const front=Math.min(...defOf(c).zones.filter(x=>zoneOpen(c,x)&&presence(c,x,foe)>0).map(x=>distanceTo(c,z,x)),4);score+=(4-front)*Math.min(3,c.quiet*.8);}
  if(f.nation===c.nation&&enemy&&ratio>.8)score+=1.5+Math.min(4,c.quiet*1.5);
  const plan=planAt(c,side,z);if(plan&&sails(c,f.nation,plan.zone)){const d=distanceTo(c,z,plan.zone);// Once enough ships are on their way, the next fleet looks for another front.
   const enough=plan.reason!=='request'&&(committed[plan.zone]||0)>Math.max(power,presence(c,plan.zone,foe))*1.5?.35:1;score+=(d===0?(plan.reason==='request'?9:6):d===1?3:d===2?1:0)*enough;if(d===0&&enemy&&ratio>.6)score+=3;}
  // Look one step further so a rear fleet keeps sailing towards the front.
  score+=Math.max(0,...neighbours(c,z).map(x=>sails(c,f.nation,x)?zoneValue(c,x,f.nation):0))*.35+rand(c)*1.6;
  if(score>bestScore){bestScore=score;best=z;}
 }
 f.order=best===f.zone?null:best;committed[best]=(committed[best]||0)+power;
}
function staffSpend(c:Campaign,nation:string){
 const state=c.nations[nation],s=defOf(c),side=sideOf(c,nation);
 const goals=[nationDef(c,nation)!.goal,s.sideGoal[side]].flatMap(g=>g.lands||[]);
 for(const l of [...s.lands].sort((a,b)=>Number(goals.includes(b.id))-Number(goals.includes(a.id))||b.income-a.income))if(canLand(c,nation,l)&&!c.landing[l.id]){if(state.points>=landCost(c,l))orderLanding(c,l.id,nation);else return;}
 const saving=s.lands.some(l=>!l.core&&sideOf(c,c.lands[l.id].controller)!==side&&controlFor(c,l.zone,side)>=40&&c.fleets.some(f=>f.nation===nation&&f.zone===l.zone))?8:0;
 for(let i=0;i<4;i++){
  const pool=recruitable(c,nation),fleet=c.fleets.filter(f=>f.nation===nation&&assigned(c,f).length<FLEET_LIMIT&&controlFor(c,f.zone,side)>-40).sort((a,b)=>assigned(c,a).length-assigned(c,b).length)[0];
  if(!fleet)break;const budget=state.points-saving,have=assigned(c,fleet).map(id=>campaignShip(id).classId);
  const pick=pool.filter(x=>shipCost(x)<=budget).sort((a,b)=>value(b)-value(a))[0];
  function value(x:CampaignShip){return shipStrength(x.id)/Math.sqrt(shipCost(x))-(have.filter(k=>k===x.classId).length)*.35;}
  if(!pick)break;recruitShip(c,pick.id,fleet.id,nation);
 }
}
/** Spends the player nation's points as the staff would; used by balance checks. */
export const staffTurn=(c:Campaign)=>staffSpend(c,c.nation);
function planTurn(c:Campaign){
 // The player's suggestion uses the same staff logic; it can be changed freely before ending the turn.
 const committed:Record<string,number>={};for(const f of c.fleets.filter(f=>f.nation===c.nation))planFleet(c,f,committed);
}
export function suggestOrders(c:Campaign){demand(c.phase==='orders','지금은 배치를 바꿀 수 없습니다.');planTurn(c);}
function planComputer(c:Campaign){
 for(const side of ['A','B'] as const){
  const committed:Record<string,number>={};if(side===mySide(c))for(const f of c.fleets.filter(f=>f.nation===c.nation&&active(c,f))){committed[f.zone]=(committed[f.zone]||0)+fleetPower(c,f);}
  for(const n of defOf(c).nations.filter(n=>n.side===side&&n.id!==c.nation&&c.nations[n.id]?.joined)){
   staffSpend(c,n.id);for(const f of c.fleets.filter(f=>f.nation===n.id))planFleet(c,f,committed);
  }
 }
}
function rollConvoy(c:Campaign){
 c.convoy=null;const s=defOf(c),zones=s.zones.filter(z=>zoneOpen(c,z)&&Math.abs(c.zones[z].control)<90);if(!zones.length||rand(c)<.4)return;
 const zone=zones[Math.floor(rand(c)*zones.length)],control=c.zones[zone].control;c.convoy={zone,side:control===0?(rand(c)<.5?'A':'B'):control>0?'A':'B'};
}

/** Minefields and coastal guns: control of a sea beside an enemy homeland shifts more slowly. */
export const HOME_DEFENCE=.6;
export const homeWaters=(c:{scenario:string},zone:string,side:Side)=>scenarioDef(c.scenario).lands.some(l=>l.zone===zone&&l.core&&sideOf(c,l.controller)===side);

// ---------- turn resolution ----------
/** Moves every fleet at once and lists the clashes. The player may then command one of them. */
export function endOrders(c:Campaign){
 demand(c.phase==='orders','이미 이번 턴의 명령을 내렸습니다.');planComputer(c);
 const before=new Map(c.fleets.map(f=>[f.id,f.zone]));
 for(const f of c.fleets)if(f.order&&f.order!=='repair'&&active(c,f))f.zone=f.order;
 // Opposing fleets that swap places meet halfway: the stronger one is pushed on, the weaker held back.
 for(const f of c.fleets)for(const g of c.fleets)if(f.zone!==before.get(f.id)&&g.zone!==before.get(g.id)&&sideOf(c,f.nation)==='A'&&sideOf(c,g.nation)==='B'&&f.zone===before.get(g.id)&&g.zone===before.get(f.id)&&active(c,f)&&active(c,g)){if(fleetPower(c,f)>=fleetPower(c,g))g.zone=before.get(g.id)!;else f.zone=before.get(f.id)!;}
 c.report={turn:c.turn,moves:c.fleets.filter(f=>before.get(f.id)!==f.zone).map(f=>({nation:f.nation,from:before.get(f.id)!,to:f.zone,ships:fleetShips(c,f).length})),battles:[],lands:[],swing:Object.fromEntries(Object.entries(c.zones).map(([z,v])=>[z,v.control])),raids:[]};
 c.clashes=[];
 for(const zone of defOf(c).zones){
  const a=c.fleets.filter(f=>f.zone===zone&&active(c,f)&&sideOf(c,f.nation)==='A'),b=c.fleets.filter(f=>f.zone===zone&&active(c,f)&&sideOf(c,f.nation)==='B');if(!a.length||!b.length)continue;
  const lander=defOf(c).lands.find(l=>l.zone===zone&&c.landing[l.id]),mission:MissionType=lander?'landing':c.convoy?.zone===zone?'convoy':'decisive';
  const missionSide=lander?sideOf(c,c.landing[lander.id]):mission==='convoy'?c.convoy!.side:undefined,limit=mission==='decisive'?BATTLE_LIMIT:BATTLE_LIMIT-TRANSPORTS;
  const op=defOf(c).ops.find(o=>o.zone===zone&&o.from<=c.turn&&c.turn<=o.to);
  c.clashes.push({id:`${c.turn}-${zone}`,zone,mission,missionSide,a:line(c,a,limit),b:line(c,b,limit),aNations:[...new Set(a.map(f=>f.nation))],bNations:[...new Set(b.map(f=>f.nation))],mine:[...a,...b].some(f=>f.nation===c.nation),op:op?.id});
 }
 // Allies fighting in the next sea may hand their battle to the player's staff.
 const near=new Set(c.fleets.filter(f=>f.nation===c.nation&&active(c,f)).flatMap(f=>neighbours(c,f.zone)));
 for(const x of c.clashes)if(!x.mine&&near.has(x.zone))x.joint=true;
 for(const x of c.clashes)if(commandable(x))callReserves(c,x);
 c.phase='clash';if(!c.clashes.some(commandable))finishTurn(c);
}
export const commandable=(x:Clash)=>x.mine||!!x.joint;
/** Free fleets in the next sea, or ships beyond the first line, may join a battle under way. */
function callReserves(c:Campaign,x:Clash){
 const busy=new Set(c.clashes.flatMap(k=>[...k.a,...k.b,...(k.aLate||[]),...(k.bLate||[])])),fighting=new Set(c.clashes.map(k=>k.zone)),near=new Set([x.zone,...neighbours(c,x.zone).filter(z=>!fighting.has(z))]);
 for(const side of ['A','B'] as const){
  const key=side==='A'?'a':'b',room=(x.mission==='decisive'?BATTLE_LIMIT:BATTLE_LIMIT-TRANSPORTS)-x[key].length;
  const ready=c.fleets.filter(f=>near.has(f.zone)&&sideOf(c,f.nation)===side&&active(c,f)&&f.nation!==c.nation&&(f.zone===x.zone||rand(c)<.55)).flatMap(f=>fleetShips(c,f)).filter(id=>!busy.has(id)).slice(0,Math.min(3,Math.max(0,room)));
  if(ready.length){x[side==='A'?'aLate':'bLate']=ready;ready.forEach(id=>busy.add(id));}
 }
}
/** Battle line: the player's flagship first, then the player's ships, then allies by strength. */
function line(c:Campaign,fleets:CFleet[],limit:number){
 const own=fleets.filter(f=>f.nation===c.nation),mine=own.flatMap(f=>fleetShips(c,f)),rest=fleets.filter(f=>f.nation!==c.nation).flatMap(f=>fleetShips(c,f)).sort((x,y)=>shipStrength(y,c.ships[y].hp)-shipStrength(x,c.ships[x].hp));
 return [...mine,...rest].slice(0,limit);
}
export const myLine=(c:Campaign,x:Clash)=>mySide(c)==='A'?x.a:x.b;
export const foeLine=(c:Campaign,x:Clash)=>mySide(c)==='A'?x.b:x.a;
export const myReserve=(c:Campaign,x:Clash)=>(mySide(c)==='A'?x.aLate:x.bLate)||[];
export const foeReserve=(c:Campaign,x:Clash)=>(mySide(c)==='A'?x.bLate:x.aLate)||[];
function odds(c:Campaign,x:Clash){
 const sum=(ids:string[])=>ids.reduce((n,id)=>n+shipStrength(id,c.ships[id].hp),0);let a=sum(x.a)+sum(x.aLate||[])*.7,b=sum(x.b)+sum(x.bLate||[])*.7;
 const count=(ids:string[],classes:string[])=>ids.length?ids.filter(id=>classes.includes(campaignShip(id).classId)).length/ids.length:0;
 if(x.mission!=='decisive'){a*=1+(count(x.a,CLASS_NEED[x.mission])-.5)*.3;b*=1+(count(x.b,CLASS_NEED[x.mission])-.5)*.3;}
 return {a,b,p:1/(1+Math.pow(Math.max(.01,b)/Math.max(.01,a),EXP.odds))};
}
/** Chance (0–1) that the player's side wins if the staff fights this clash. */
export const winChance=(c:Campaign,x:Clash)=>{const {p}=odds(c,x);return mySide(c)==='A'?p:1-p;};
/** Expected share of ships knocked out, as measured in engine battles. */
export function lossShares(ratio:number){const r=Math.max(1,ratio);return {winner:clamp(.62/r**1.5,.08,.62),loser:clamp(.8+.12*(r-1),.8,1)};}
function autoResolve(c:Campaign,x:Clash){
 const {a,b,p}=odds(c,x),winner:Side=rand(c)<p?'A':'B',ratio=winner==='A'?a/b:b/a,share=lossShares(ratio);
 const units=(ids:string[],won:boolean):UnitResult[]=>{const down=Math.min(ids.length,Math.round(ids.length*clamp((won?share.winner:share.loser*.8)+(rand(c)-.5)*.2,0,1)));const order=[...ids].sort((i,j)=>c.ships[i].hp-c.ships[j].hp+(rand(c)-.5)*1.2),sunk=new Set(order.slice(0,down));return ids.map(id=>({id,hp:sunk.has(id)?0:clamp(c.ships[id].hp*(.55+rand(c)*.4),.1,1)}));};
 applyOutcome(c,x,winner,[...units([...x.a,...(x.aLate||[])],winner==='A'),...units([...x.b,...(x.bLate||[])],winner==='B')],false);
}
export function applyOutcome(c:Campaign,x:Clash,winner:Side|null,units:UnitResult[],manual:boolean,retreat?:Side){
 if(x.outcome)return;
 const lost:string[]=[],crippled:string[]=[];
 for(const side of ['A','B'] as const){
  const ids=side==='A'?[...x.a,...(x.aLate||[])]:[...x.b,...(x.bLate||[])],down:string[]=[];
  for(const u of units)if(ids.includes(u.id)&&c.ships[u.id]){if(u.hp<=0)down.push(u.id);else c.ships[u.id].hp=clamp(u.hp,.05,1);}
  // 30% of the winner's and 60% of the loser's disabled ships sink; the rest limp home.
  const sink=Math.round(down.length*(winner===side?.3:.6));for(let i=down.length-1;i>0;i--){const j=Math.floor(rand(c)*(i+1));[down[i],down[j]]=[down[j],down[i]];}
  down.forEach((id,i)=>{
   const f=c.fleets.find(f=>f.ships.includes(id));if(f){f.ships=f.ships.filter(k=>k!==id);if(!f.ships.length)f.order=null;}
   const nation=f?.nation??c.nation;
   if(i<sink){delete c.ships[id];c.gone.push(id);lost.push(id);if(c.nations[nation])c.nations[nation].lost++;const foe=lead(c,other(side));if(c.nations[foe])c.nations[foe].sunk++;}
   else{c.ships[id].hp=.6;c.ships[id].repair=REPAIR_TURNS+1;crippled.push(id);}
  });
 }
 let change=winner===null?0:retreat?20:manual?40:20;if(x.op&&winner)change=Math.round(change*1.5);if(winner&&homeWaters(c,x.zone,other(winner)))change=Math.round(change*HOME_DEFENCE);
 if(winner)c.zones[x.zone].control=clamp(c.zones[x.zone].control+sign(winner)*change,-100,100);
 x.outcome={winner,manual,...(retreat?{retreat}:{}),lost,crippled,control:change};
 if(x.mission==='convoy'&&winner){const n=lead(c,winner);c.nations[n].points+=winner===x.missionSide?4:3;}
 if(x.mission==='landing'&&winner&&winner!==x.missionSide)for(const l of defOf(c).lands)if(l.zone===x.zone&&c.landing[l.id]){delete c.landing[l.id];event(c,'land',`${l.name} 상륙 실패`,winner===mySide(c));}
 if(winner){
  // The beaten fleets fall back to the nearest friendly sea.
  for(const f of c.fleets)if(f.zone===x.zone&&sideOf(c,f.nation)===other(winner)){const side=other(winner),homes=neighbours(c,x.zone).filter(z=>controlFor(c,z,side)>-LAND_CONTROL&&!presence(c,z,winner)).sort((p,q)=>controlFor(c,q,side)-controlFor(c,p,side));if(homes[0])f.zone=homes[0];f.order=null;}
 }
 const zone=zoneDef(x.zone).name,mine=winner===mySide(c);
 const ours=x.mine||manual;if(ours){c.battles++;if(mine)c.wins++;}
 // A side beaten by the player's fleet looks for revenge; so does one that loses capital ships.
 if(winner&&mine&&ours)for(const n of x[winner==='A'?'bNations':'aNations'])if(c.nations[n])c.nations[n].anger+=1+(lost.some(id=>['BB','CV'].includes(campaignShip(id).classId))?1:0);
 c.report?.battles.push({zone:x.zone,winner,aNations:x.aNations,bNations:x.bNations,lost:lost.length,mine:ours,manual});
 event(c,'battle',winner===null?`${zone} 해전 무승부 · 침몰 ${lost.length}척`:`${zone} 해전 ${mine?'승리':'패배'} · 침몰 ${lost.length}척`,winner===null?undefined:mine);
}
export function resolveRest(c:Campaign){demand(c.phase==='clash','결산할 해전이 없습니다.');for(const x of c.clashes)if(!x.outcome)autoResolve(c,x);finishTurn(c);}
function finishTurn(c:Campaign){
 const s=defOf(c);for(const x of c.clashes)if(!x.outcome)autoResolve(c,x);
 const fought=new Set(c.clashes.map(x=>x.zone));
 for(const zone of s.zones){
  if(!zoneOpen(c,zone))continue;const a=presence(c,zone,'A')>0,b=presence(c,zone,'B')>0,z=c.zones[zone];
  if(!fought.has(zone)&&a!==b){{const gain=Math.round(10*(homeWaters(c,zone,a?'B':'A')?HOME_DEFENCE:1));z.control=clamp(z.control+(a?gain:-gain),-100,100);}if(c.convoy?.zone===zone){const side:Side=a?'A':'B';c.nations[lead(c,side)].points+=side===c.convoy.side?2:3;}}
  const held=z.control>=LAND_CONTROL?1:z.control<=-LAND_CONTROL?-1:0;z.hold=held?z.hold+1:0;
 }
 for(const [id,nation] of Object.entries(c.landing)){
  const l=s.lands.find(l=>l.id===id)!,side=sideOf(c,nation);delete c.landing[id];
  if(controlFor(c,l.zone,side)<30||!presence(c,l.zone,side)){event(c,'land',`${l.name} 상륙 실패`,side!==mySide(c));continue;}
  const free=sideOf(c,l.owner)===side,state=c.lands[id],from=state.controller;c.report?.lands.push({id,from,to:free?l.owner:nation});if(side===mySide(c))for(const n of s.nations)if(n.side!==side&&c.nations[n.id])c.nations[n.id].anger+=nation===c.nation?1.5:0;state.controller=free?l.owner:nation;delete state.aid;c.nations[nation].landed++;
  if(free&&l.owner!==nation){state.aid=nation;if(!c.nations[nation].aid.includes(l.owner)&&nationDef(c,l.owner))c.nations[nation].aid.push(l.owner);c.nations[nation].points+=4;}
  event(c,'land',free?`${l.name} 해방`:`${l.name} 점령`,side===mySide(c));
 }
 raidCoasts(c,fought);
 // Sailing with the alliance's joint operation earns support from its partners.
 for(const joint of c.plans)if(joint.side===mySide(c)&&joint.reason!=='request'&&joint.by!==c.nation&&c.fleets.some(f=>f.nation===c.nation&&f.zone===joint.zone&&active(c,f))){c.nations[c.nation].points+=3;event(c,'war',`공동 작전 참가 · ${nationDef(c,joint.by)!.name}의 지원점 +3`,true);}
 if(c.report)for(const z of s.zones)c.report.swing[z]=c.zones[z].control-(c.report.swing[z]??0);
 for(const n of Object.keys(c.nations))if(c.nations[n].joined){const bonus=n===c.nation?1:sideOf(c,n)===mySide(c)?1:1+(c.difficulty-3)*.12;c.nations[n].points=Math.min(60,Math.round(c.nations[n].points+Math.max(1,campaignIncome(c,n)-raidLoss(c,n))*bonus));}
 for(const f of c.fleets){
  const rest=f.order==='repair'&&friendlyPort(c,f)&&!fought.has(f.zone);
  for(const id of f.ships)c.ships[id].hp=clamp(c.ships[id].hp+(rest?.5:friendlyPort(c,f)&&!fought.has(f.zone)?.2:0),0,1);
  f.order=null;
 }
 for(const [id,ship] of Object.entries(c.ships))if(ship.repair>0&&--ship.repair===0){const f=c.fleets.find(f=>f.id===ship.fleet)!;ship.hp=1;
  // An empty squadron re-forms at the nearest safe port.
  if(!f.ships.length&&controlFor(c,f.zone,sideOf(c,f.nation))<0){const side=sideOf(c,f.nation),home=nationDef(c,f.nation)!.home;f.zone=controlFor(c,home,side)>=0&&zoneOpen(c,home)?home:[...s.zones].filter(z=>zoneOpen(c,z)).sort((p,q)=>controlFor(c,q,side)-controlFor(c,p,side))[0];}
  f.ships.push(id);}
 c.quiet=c.clashes.some(x=>x.mine||x.outcome?.manual)?0:c.quiet+1;c.battle=null;judge(c);
 if(c.phase==='over')return;
 c.turn++;c.phase='orders';
 for(const n of s.nations)if(c.nations[n.id]&&!c.nations[n.id].joined&&n.joins<=c.turn)join(c,n);
 commission(c);
 rollConvoy(c);makePlans(c);planTurn(c);
}
/** A fleet that holds an enemy coast unopposed bombards its ports and takes supplies. */
function raidCoasts(c:Campaign,fought:Set<string>){
 for(const zone of defOf(c).zones){
  if(!zoneOpen(c,zone)||fought.has(zone))continue;const a=presence(c,zone,'A'),b=presence(c,zone,'B');if(!!a===!!b)continue;const side:Side=a?'A':'B';
  const raider=c.fleets.filter(f=>f.zone===zone&&active(c,f)).sort((x,y)=>fleetPower(c,y)-fleetPower(c,x))[0].nation,hit=new Set<string>();
  for(const l of defOf(c).lands){const owner=c.lands[l.id].aid??c.lands[l.id].controller;if(l.zone!==zone||sideOf(c,owner)===side)continue;const payer=c.nations[owner]?.joined?owner:null;if(!payer||hit.has(payer))continue;hit.add(payer);
   const loss=Math.min(2,c.nations[payer].points);if(!loss)continue;c.nations[payer].points-=loss;c.nations[raider].points+=1;c.report?.raids.push({nation:raider,zone,loss});
   if(payer===c.nation||raider===c.nation)event(c,'info',payer===c.nation?`${nationDef(c,raider)!.name} 함대가 ${l.name} 포격 · 지원점 −${loss}`:`우리 함대가 ${l.name} 포격 · 적 지원점 −${loss}`,raider===c.nation);
  }
 }
}
export function goalMet(c:Campaign,goal:Goal,side:Side){
 if(goal.lands?.some(id=>sideOf(c,c.lands[id].controller)!==side))return false;
 if(goal.control?.some(([z,n])=>controlFor(c,z,side)<n))return false;
 return !goal.hold||goal.hold.zones.filter(z=>controlFor(c,z,side)>0).length>=goal.hold.count;
}
type Goal=NationDef['goal'];
function judge(c:Campaign){
 const s=defOf(c),me=nationDef(c,c.nation)!,side=me.side,last=c.turn>=s.turns,end=(outcome:'victory'|'defeat'|'draw',reason:string)=>{c.result={outcome,reason,turn:c.turn};c.phase='over';c.landing={};};
 const early=(g:Goal)=>!g.hold&&(g.lands||g.control);
 if((early(me.goal)||last)&&goalMet(c,me.goal,side))return end('victory','승리 조건을 달성했습니다.');
 const foe=s.sideGoal[other(side)];
 if((early(foe)||last)&&goalMet(c,foe,other(side)))return end('defeat','상대 진영이 먼저 전쟁 목표를 이뤘습니다.');
 if(last)return end(goalMet(c,s.sideGoal[side],side)?'draw':'defeat',goalMet(c,s.sideGoal[side],side)?'진영은 목표를 이뤘지만 우리나라의 조건은 채우지 못했습니다.':'기한 안에 승리 조건을 채우지 못했습니다.');
 if(!Object.keys(c.ships).some(id=>c.fleets.some(f=>f.nation===c.nation&&f.id===c.ships[id].fleet))&&!recruitable(c,c.nation).some(x=>shipCost(x)<=c.nations[c.nation].points+campaignIncome(c,c.nation)*2))end('defeat','함대를 모두 잃었습니다.');
}

// ---------- battle bridge ----------
const TRANSPORT=(i:number,base:Ship,nation:string):Ship=>({...base,id:`transport-${i}`,name:'수송선',english:'Transport',nation,tier:4,classId:'FF',era:'historical',hp:20000,speed:27,damage:0,range:300,reload:9,armor:5,kind:'독자 가상 설계',note:undefined});
export function campaignBattle(c:Campaign,clashId:string,catalog:Ship[],seed:number,battleId:string,now:number,sandbox:boolean):BattleConfig{
 demand(c.phase==='clash','지금 지휘할 해전이 없습니다.');const x=c.clashes.find(x=>x.id===clashId&&commandable(x)&&!x.outcome);demand(x,'직접 지휘할 해전을 선택하십시오.');
 const mine=myLine(c,x),foe=foeLine(c,x),missionTeam=x.missionSide?x.missionSide===mySide(c)?0:1:undefined,base=catalog.find(s=>s.id==='historical-CA-4')!;
 const build=(ids:string[],team:0|1)=>{const ships=ids.map(id=>battleShip(id,catalog)),hp=ids.map(id=>c.ships[id].hp);if(missionTeam===team)for(let i=0;i<TRANSPORTS;i++){ships.push(TRANSPORT(i,base,ships[0].nation));hp.push(1);}return {ships,hp};};
 const mineLate=myReserve(c,x),foeLate=foeReserve(c,x),own=build([...mine,...mineLate],0),enemy=build([...foe,...foeLate],1),late:Record<number,number>={};
 mineLate.forEach((_,i)=>{late[mine.length+i]=420+Math.floor(rand(c)*240);});foeLate.forEach((_,i)=>{late[own.ships.length+foe.length+i]=420+Math.floor(rand(c)*240);});c.phase='battle';c.battle={clashId,battleId};
 return {engineVersion:2,commandVersion:2,physicsVersion:PHYSICS_VERSION,terrainVersion:TERRAIN_VERSION,id:battleId,seed,mapId:zoneDef(x.zone).map,difficulty:c.difficulty,era:'historical',ships:[...own.ships,...enemy.ships],startHp:[...own.hp,...enemy.hp],aa:0,startedAt:now,sandbox,mode:'campaign',allyCount:own.ships.length,campaign:{id:c.id,zone:zoneDef(x.zone).name,mission:x.mission,missionTeam,...(Object.keys(late).length?{late}:{})}};
}
/** Records a finished battle once. Late, repeated or foreign results are ignored. */
export function settleCampaignBattle(c:Campaign|null|undefined,battleId:string,campaignId:string,result:'victory'|'defeat'|'draw',units:UnitResult[],retreated=false){
 if(!c||c.id!==campaignId||c.phase!=='battle'||c.battle?.battleId!==battleId||c.applied.includes(battleId))return false;
 const x=c.clashes.find(x=>x.id===c.battle!.clashId)!;c.applied=[...c.applied,battleId].slice(-60);
 const side=mySide(c),winner=result==='draw'?null:result==='victory'?side:other(side);
 applyOutcome(c,x,winner,units.filter(u=>!u.id.startsWith('transport-')),true,retreated?side:undefined);
 c.phase='clash';c.battle=null;finishTurn(c);return true;
}

// ---------- save slots, restart and reset ----------
export const freshSlot=():CampaignSlot=>({current:null,records:[]});
export function campaignSlot(s:{campaigns?:CampaignState;sandbox:boolean}){s.campaigns??={normal:freshSlot(),sandbox:freshSlot()};s.campaigns.normal??=freshSlot();s.campaigns.sandbox??=freshSlot();return s.campaigns[s.sandbox?'sandbox':'normal'];}
export function recordCampaign(slot:CampaignSlot,now:number){
 const c=slot.current;if(!c||slot.records.some(r=>r.id===c.id))return;
 slot.records=[{id:c.id,scenario:c.scenario,nation:c.nation,difficulty:c.difficulty,outcome:c.result?.outcome??'abandoned' as const,turns:c.turn-c.startTurn+(c.phase==='over'?1:0),battles:c.battles,wins:c.wins,at:now},...slot.records].slice(0,20);
}
export type CampaignView=Omit<Campaign,'fleets'|'ships'|'rng'|'plans'>&{plans:WarPlan[];strength:Record<string,number>;fleets:CFleet[];ships:Record<string,CShip>;sightings:{zone:string;nations:string[];count:number}[]};
/** Enemy fleets are reported only near our forces, as an approximate count. */
export function campaignView(c:Campaign|null):CampaignView|null{
 if(!c)return null;const side=mySide(c),{rng:_rng,...rest}=c,seen=new Set(c.fleets.filter(f=>sideOf(c,f.nation)===side&&active(c,f)).flatMap(f=>[f.zone,...neighbours(c,f.zone)]));
 const sightings=defOf(c).zones.filter(z=>seen.has(z)).map(zone=>{const fleets=c.fleets.filter(f=>f.zone===zone&&sideOf(c,f.nation)!==side&&active(c,f));return {zone,nations:[...new Set(fleets.map(f=>f.nation))],count:fleets.reduce((n,f)=>n+fleetShips(c,f).length,0)};}).filter(x=>x.count);
 const visible=new Set([...c.fleets.filter(f=>sideOf(c,f.nation)===side).flatMap(f=>assigned(c,f)),...c.clashes.flatMap(x=>[...x.a,...x.b,...(x.aLate||[]),...(x.bLate||[])])]);
 const report=c.report&&{...c.report,moves:c.report.moves.filter(m=>sideOf(c,m.nation)===side||seen.has(m.from)||seen.has(m.to))};
 const strength=Object.fromEntries(Object.keys(c.nations).map(n=>[n,c.fleets.filter(f=>f.nation===n).reduce((k,f)=>k+assigned(c,f).length,0)]));
 return {...rest,report,strength,fleets:c.fleets.filter(f=>sideOf(c,f.nation)===side).map(f=>f.nation===c.nation?f:{...f,order:null}),ships:Object.fromEntries(Object.entries(c.ships).filter(([id])=>visible.has(id))),sightings};
}
