import {strategyOf} from './grand-strategy-state.ts';
import {strategyHostile,strategyRisk,strategyPrivateerProtection,strategicController} from './grand-strategy-effects.ts';
import {incomingAttack,attackBlockedUntil} from './attack-protection.ts';
import {activePorts} from './world.ts';
import {z} from 'zod';
import {ports} from './world.ts';
import {activeFleet,fleetPower} from './fleets.ts';
import {accountLevel} from './economy.ts';
import {consumePrivateer} from './royal-rewards.ts';
import {averageAdmiralLevel,competitors,diplomaticNationIds,portNation,controllingNation,tierFor,changeReputation,protectionRemaining,refreshDiplomacy,type Nation} from './nations.ts';
import {positionOnRoute,geoKm,portAnchorage,oceanRoute} from './sea-route.ts';
import {voyageMotion} from './wind.ts';
import {startBattle,enemyPowerForShips} from './naval-combat.ts';
import {hash} from './national-investment.ts';
import {trafficRegion,trafficTemplate,type TrafficKind} from './fleet-templates.ts';
import type {Game} from './game.ts';

export const AMBUSH_COOLDOWN=300000;
export const ambushSchema=z.object({strategicNation:z.string().max(60).optional(),nation:z.enum(diplomaticNationIds).optional(),trigger:z.number().int().min(1),handled:z.boolean().default(false),seed:z.number().int().nonnegative()});
export function ambushProbability(s:Game){const hostile=competitors.filter(n=>tierFor(s,n)<=3||strategyHostile(s,n));if(hostile.length)return hostile.some(n=>tierFor(s,n)<=1)?.20:.10;return Math.min(.35,strategyRisk(s,s.voyage?.to??s.port)+.18/(1+fleetPower(s,activeFleet(s))/600+(accountLevel(s)-1)*.06+(averageAdmiralLevel(s)-1)*.05));}
export function planAmbush(s:Game,days:number,rng:()=>number,now:number){const hostile=competitors.filter(n=>tierFor(s,n)<=3||strategyHostile(s,n)),severe=hostile.filter(n=>tierFor(s,n)<=1),pool=severe.length?severe:hostile;if(seaPosition(s,now)[1]<-60||s.lastAmbushAt&&now<s.lastAmbushAt+AMBUSH_COOLDOWN||rng()>=ambushProbability(s))return null;const seed=Math.floor(rng()*2147483646);const strategicNation=strategicController(s,s.voyage?.to??s.port);return {...(strategicNation&&strategyHostile(s,strategicNation)?{strategicNation}:{}),trigger:Math.max(1,Math.floor(days*(.2+rng()*.5))),handled:false,seed,...(pool.length?{nation:pool[seed%pool.length]}:{})};}
export function seaPosition(s:Game,now:number):[number,number]{return s.voyage?positionOnRoute(s.voyage.points,voyageMotion(s.voyage,now).fraction):portAnchorage(s.port);}
export function territorialWaters(point:[number,number],s?:Game){let nearest=300,nation:Nation='독립';for(const p of activePorts){const n=s&&strategyOf(s)?controllingNation(s,p.id):portNation(p.id,s);if(n==='독립'||n==='해적'||n==='집행 전단')continue;const d=geoKm(point,[p.lon,p.lat]);if(d<nearest){nearest=d;nation=n;}}return nation;}
export const TRAFFIC_REFRESH_MS=90000;
export type Contact={strategicNation?:string;id:string;fleetKey:string;name:string;nation:Nation;index:number;power:number;distance:number;point:[number,number];hostile:boolean;ships:string[];reward:number;kind:TrafficKind;region:string;templateId:string};
const harborNeighbors=new Map<number,number[]>();
function nearestHarbor(point:[number,number]){return activePorts.reduce((best,p)=>geoKm(point,[p.lon,p.lat])<geoKm(point,[best.lon,best.lat])?p:best,activePorts[0]);}
function coastPoint(port:number,identity:number,epoch:number):[number,number]{
 let neighbors=harborNeighbors.get(port);
 if(!neighbors){const origin=portAnchorage(port);neighbors=activePorts.filter(p=>p.id!==port&&geoKm(origin,portAnchorage(p.id))>15).sort((a,b)=>geoKm(origin,portAnchorage(a.id))-geoKm(origin,portAnchorage(b.id))).slice(0,3).map(p=>p.id);harborNeighbors.set(port,neighbors);}
 const route=oceanRoute(portAnchorage(port),portAnchorage(neighbors[identity%neighbors.length])),distance=25+hash(identity+epoch)%200;
 return positionOnRoute(route.points,Math.min(.85,distance/Math.max(1,route.km)));
}
function contactAt(s:Game,now:number,slot:number,coastal=false):Contact {
 const point=seaPosition(s,now),port=s.voyage?nearestHarbor(point).id:s.port,epoch=Math.floor(now/TRAFFIC_REFRESH_MS),region=trafficRegion(port),v=s.voyage,km=v?voyageMotion(v,now).fraction*v.km:0,cell=Math.floor(km/180);
 const identity=(hash(s.seed+port*1009+epoch*131+cell*79)+slot*11)%64,kind:TrafficKind=coastal?'pirate':(['patrol','pirate','merchant','pirate','explorer','patrol'] as const)[slot];
 // Fixed regional formations rotate through all five strengths every 90 seconds.
 // Player XP, admirals, fleet size, equipment and power never affect this selection.
 const index=(hash(s.seed+port*1009+cell*79)+epoch+slot)%5,template=trafficTemplate(region,kind,index,identity);
 const local=territorialWaters(portAnchorage(port),s),strategicNation=strategyOf(s)?(kind==='patrol'?strategicController(s,port):kind==='pirate'?'해적':undefined):undefined,nation:Nation=kind==='pirate'?'해적':kind==='patrol'&&strategicNation?(strategyOf(s)?.nations.find(n=>n.id===strategicNation)?.legacy??'독립') as Nation:kind==='patrol'&&local!=='독립'?local:template.nation;
 const fleetKey=`traffic:${port}:${kind}:${identity}`,id=`${fleetKey}:${coastal?'coast':'radar'}:${epoch}:${cell}`;
 const position=v?positionOnRoute(v.points,Math.max(0,Math.min(1,(cell*180+(slot-2)*75+(identity%30))/Math.max(1,v.km)))):coastPoint(port,identity,epoch);
 return {id,fleetKey,strategicNation,name:strategicNation&&nation==='독립'?`${strategicNation} · ${template.name}`:template.name,nation,index,power:enemyPowerForShips(template.ships),distance:Math.round(geoKm(point,position)),point:position,hostile:strategyHostile(s,strategicNation??nation)||nation==='해적'||nation!=='독립'&&tierFor(s,nation)<=3,ships:[...template.ships],reward:template.reward,kind,region:template.regionName,templateId:template.id};
}
export function nearbyFleets(s:Game,now:number):Contact[]{if(seaPosition(s,now)[1]<-60)return [];return Array.from({length:6},(_,i)=>contactAt(s,now,i)).filter(c=>c.distance<=550&&!s.defeatedContacts.includes(c.id));}
export function coastalContracts(s:Game,now:number):Contact[]{return s.voyage||seaPosition(s,now)[1]<-60?[]:Array.from({length:4},(_,i)=>contactAt(s,now,i,true)).filter(c=>!s.defeatedContacts.includes(c.id));}
export function beginEncounter(s:Game,c:Contact,rng:()=>number,now:number,forced=false){
 if(!forced&&s.protectionEnabled)throw Error('공격 거부권을 해제해야 다른 함대를 공격할 수 있습니다.');
 if(s.battle)throw Error('이미 교전 중입니다.');
 if(forced){const gate=incomingAttack(s,c.fleetKey??c.id,now);if(!gate.allowed){if(gate.reason==='refused'){s.lastAmbushAt=now;s.log=[`${s.day}일 · ${c.name} 공격 거부 · 오늘 ${protectionRemaining(s,now)}회 남음. 이 함대는 10분간 다시 공격할 수 없습니다.`,...s.log].slice(0,40);}return false;}s.lastAmbushAt=now;}
 const b=startBattle(s,c.index,rng,now,forced,c.ships?{name:c.name,ships:c.ships,reward:c.reward,nation:c.nation}:undefined);b.enemyNation=c.nation;b.strategicEnemyNation=c.strategicNation;b.enemyName=c.name;b.watersNation=territorialWaters(seaPosition(s,now),s);b.forced=forced;
 const protectedAttack=!forced&&(strategyPrivateerProtection(s,c.strategicNation??c.nation)||consumePrivateer(s,now,'reputation',c.nation));b.reputationProtected=protectedAttack;
 if(!forced&&!protectedAttack&&c.nation!=='해적')changeReputation(s,c.nation,-3500,'국가 함대 선제 공격',true);
 if(!forced&&!protectedAttack&&c.nation==='해적'&&s.nationality!=='해적')changeReputation(s,'해적',-300,'해적 함대 공격');
 s.battle=b;s.lastBattle=null;s.defeatedContacts=[c.id,...s.defeatedContacts].slice(0,60);
 if(s.voyage){const v=s.voyage,part=Math.min(1,Math.max(0,(now-v.startedAt)/10000-v.processed));v.partKm=(v.partKm||0)+(v.stepKm||0)*Math.max(0,part-(v.partAt||0));v.partAt=part;v.pausedAt=now;}
 s.log=[`${s.day}일 · ${c.name}${forced?'의 기습!':'와 교전 시작.'} 항해는 교전 동안 일시 정지됩니다.`,...s.log].slice(0,40);return true;
}
export function triggerAmbush(s:Game,at:number){
 const v=s.voyage,plan=v?.ambush;if(!v||!plan||plan.handled||v.processed<plan.trigger)return false;
 plan.handled=true;if(s.lastAmbushAt&&at<s.lastAmbushAt+AMBUSH_COOLDOWN)return false;
 if(seaPosition(s,at)[1]<-60)return false;
 const contacts=nearbyFleets(s,at).filter(c=>c.hostile&&attackBlockedUntil(s,c.fleetKey??c.id)<=at);let c=plan.strategicNation?contacts.find(c=>c.strategicNation===plan.strategicNation):plan.nation?contacts.find(c=>c.nation===plan.nation):contacts[plan.seed%Math.max(1,contacts.length)];
 if(plan.strategicNation&&!c){const escort=contactAt(s,at,0),id=`strategic-hostile:${plan.strategicNation}:${s.activeFleet}:${Math.floor(v.startedAt/AMBUSH_COOLDOWN)}`;c={...escort,id,fleetKey:id,strategicNation:plan.strategicNation,nation:(strategyOf(s)?.nations.find(n=>n.id===plan.strategicNation)?.legacy??'독립') as Nation,name:`${plan.strategicNation} 추격 함대`,hostile:true,kind:'patrol',point:seaPosition(s,at),distance:0};}
 if(plan.nation&&!c){const escort=contactAt(s,at,0),id=`hostile:${plan.nation}:${s.activeFleet}:${Math.floor(v.startedAt/AMBUSH_COOLDOWN)}`;c={...escort,id,fleetKey:id,nation:plan.nation,name:`${plan.nation} 추격 함대`,hostile:true,kind:'patrol',point:seaPosition(s,at),distance:0};}if(!c)return false;
 let seed=plan.seed;const rng=()=>{seed=hash(seed+1);return seed/4294967296;};return beginEncounter(s,c,rng,at,true);
}
