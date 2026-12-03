import {refitOf} from './economy-progress.ts';
import {shipRepairQuote} from './ship-service.ts';
import {serviceCost} from './nations.ts';
import {accountHomePort} from './account-home.ts';
import {shipPartBonuses,fleetEquipmentBonus,admiralGearBonus} from './equipment.ts';
import {z} from 'zod';
import {nationBonus,admiralLevel} from './nations.ts';
import {hullById,legacyHull,shipComplement,type Hull} from './ships.ts';
import {oceanRoute} from './sea-route.ts';
import {ports,sailors,admiralAt,portId} from './world.ts';
import {commandAdmiral,aboardPeople,fleetLeader} from './personnel.ts';
import {syncFleetLocations} from './fleet-availability.ts';
import type {Game} from './game.ts';
export const MAX_FLEETS=5,MAX_FLEET_SHIPS=10,MAX_ACCOUNT_SHIPS=50;
export const dispatchRegions=[
 {id:'atlantic',name:'서유럽 연안',port:'리스본',rate:1,description:'연안 교역과 상선 호위'},
 {id:'mediterranean',name:'지중해 무역권',port:'베네치아',rate:1.15,description:'공예품 운송과 항로 순찰'},
 {id:'north-europe',name:'북유럽·북해',port:'베르겐',rate:1.25,description:'북해 어장 보급과 목재 수송'},
 {id:'america',name:'카리브해',port:'아바나',rate:1.95,description:'군도 교역과 개척지 보급'},
 {id:'north-america-east',name:'북미 동부',port:'보스턴',rate:1.9,description:'대서양 어장 조사와 모피 수송'},
 {id:'north-america-west',name:'북미 서부',port:'샌프란시스코',rate:2.3,description:'태평양 연안 탐사와 항만 보급'},
 {id:'west-africa',name:'서아프리카',port:'다카르',rate:1.4,description:'해안 교역과 호송선 경비'},
 {id:'africa',name:'남아프리카·희망봉',port:'케이프타운',rate:1.7,description:'대양 중계 무역과 보급 거점 조사'},
 {id:'east-africa',name:'동아프리카',port:'몸바사',rate:1.85,description:'스와힐리 해안 교역과 계절풍 항로 탐사'},
 {id:'indian',name:'인도양 무역권',port:'고아',rate:2,description:'향신료 무역과 상선 호위'},
 {id:'southeast-asia',name:'동남아시아',port:'말라카',rate:2.2,description:'향료 군도 무역과 해협 순찰'},
 {id:'asia',name:'동아시아 해역',port:'나가사키',rate:2.35,description:'비단·도자기 교역과 항만 협력'},
 {id:'north-japan',name:'일본 북방',port:'하코다테',rate:2.45,description:'북방 어장과 해안 조사'},
 {id:'south-america-east',name:'남미 동부',port:'리우데자네이루',rate:1.9,description:'대서양 연안 산물 운송'},
 {id:'south-america-west',name:'남미 서부',port:'발파라이소',rate:2.35,description:'태평양 연안 항로 탐사와 장거리 호송'},
 {id:'australia',name:'호주 연안',port:'시드니',rate:2.5,description:'남방 연안 측량과 정착지 보급'},
 {id:'pacific',name:'남태평양 군도',port:'파페에테',rate:2.65,description:'군도 탐사와 장거리 교역'},
] as const;
const shipId=z.string().max(80).refine(id=>id==='legacy'||!!hullById(id));
export const dispatchSchema=z.object({rewardBaseGold:z.number().int().nonnegative().optional(),rewardBaseXp:z.number().int().nonnegative().optional(),rewardDurationMs:z.number().positive().optional(),rewardCutMs:z.number().nonnegative().default(0),rewardVersion:z.literal(2).optional(),expediteBaseGold:z.number().int().nonnegative().optional(),region:z.string(),homeVersion:z.literal(1).optional(),homeNation:z.string().max(30).optional(),returnPort:z.number().int().min(0).max(ports.length-1).optional(),workSeconds:z.number().nonnegative().optional(),originPort:z.number().int().min(0).max(ports.length-1).default(0),durationMs:z.number().positive().optional(),startedAt:z.number().nonnegative(),readyAt:z.number().nonnegative(),gold:z.number().int().nonnegative(),xp:z.number().int().nonnegative(),fee:z.number().int().nonnegative(),days:z.number().int().positive()});
export const fleetSchema=z.object({id:z.string().regex(/^fleet-[1-5]$/),name:z.string().trim().min(1).max(24),ships:z.array(shipId).max(MAX_FLEET_SHIPS),flagship:shipId.nullable(),port:z.number().int().min(0).max(ports.length-1).nullable().default(null),lastDispatchRegion:z.string().nullable().default(null),dispatch:dispatchSchema.nullable().default(null)});
export type Fleet=z.infer<typeof fleetSchema>;
export function vessel(s:Pick<Game,'level'> & Partial<Pick<Game,'shipNames'|'shipParts'>>,id:string):Hull{const hull=id==='legacy'?legacyHull(s.level):hullById(id)!;if(!hull)return hull;const bonus=shipPartBonuses(s,id);return {...hull,name:s.shipNames?.[id]??hull.name,power:hull.power+bonus.power,speed:Math.round(hull.speed*(1+bonus.speed)),provisions:Math.min(100,Math.ceil(hull.provisions*(1+bonus.provisions)))};}
export const allShipIds=(s:Pick<Game,'ownedHulls'> & {legacyRetired?:boolean})=>[...(s.legacyRetired?[]:['legacy']),...s.ownedHulls];
export function orderedFleetShipIds(f:Pick<Fleet,'ships'|'flagship'>){const index=f.flagship?f.ships.indexOf(f.flagship):-1;return index>0?[f.ships[index],...f.ships.slice(0,index),...f.ships.slice(index+1)]:[...f.ships];}
export function fleetOrderedShipIds(s:Game){const assigned=s.fleets.flatMap(orderedFleetShipIds);return [...assigned,...allShipIds(s).filter(id=>!assigned.includes(id))];}
export function activeFleet(s:Game){return s.fleets.find(f=>f.id===s.activeFleet)!;}
export function fleetOfShip(s:Game,id:string){return s.fleets.find(f=>f.ships.includes(id));}
export function fleetShips(s:Game,f=activeFleet(s)){return f.ships.map(id=>vessel(s,id)).filter(Boolean);}
export function hullHP(s:Game,id:string){return id===s.flagship?s.hp:s.shipHP[id]??vessel(s,id).hp;}
export const fleetHas=(s:Game,f:Fleet,effect:number)=>s.crew.some(i=>sailors[i]?.effect===effect&&f.ships.includes(s.crewPosts[i]??s.flagship));
export const fleetRepairCost=(s:Game,f:Fleet)=>f.ships.reduce((n,id)=>n+shipRepairQuote(s,id),0);
export function shipCombatPower(s:Game,id:string,f=activeFleet(s)){
 const h=vessel(s,id),leader=fleetLeader(s,f.id),condition=.35+.65*Math.min(1,Math.max(0,hullHP(s,id)/h.hp)),crew=Math.min(1,Math.max(0,(s.shipCrew[id]??shipComplement(h))/shipComplement(h)));
 const gear=[...new Set(aboardPeople(s,[id]))].filter(ref=>ref.startsWith('admiral-')).reduce((n,ref)=>n+admiralGearBonus(s,Number(ref.split('-')[1])).power*(ref===leader?1:.5),0);
 return (h.power*4+h.hp*.4+h.speed*.03+gear*4)*condition*crew;
}
export function fleetPower(s:Game,f=activeFleet(s)){
 if(f.ships.length>10)throw Error('함대는 최대 10척까지 편성할 수 있습니다.');
 const raw=[...new Set(f.ships)].reduce((sum,id)=>sum+shipCombatPower(s,id,f),0);
 const officers=[...new Set(s.crew)].filter(i=>f.ships.includes(s.crewPosts[i]??s.flagship));
 const admiral=commandAdmiral(s,f.id),gunnery=(fleetHas(s,f,2)?12:0)+(admiral?.gunnery??0)+(f.id===s.activeFleet&&s.morale>=90?5:0);
 // Modifiers to the same fleet combat attribute add before one multiplication.
 const modifier=Math.min(.24,officers.length*.025)+Math.min(.32,officers.filter(i=>sailors[i]?.elite).length*.08)+nationBonus(s).combat+(admiral?(admiralLevel(s,admiral.index)-1)*.006:0);
 return raw>0?Math.max(0,Math.round((raw+gunnery*4)*(1+modifier)*refitOf(s,f.id,f.ships).power)):0;
}
export function fleetCargo(s:Game,f=activeFleet(s)){return Math.floor(fleetShips(s,f).reduce((n,h)=>n+h.cargo,0)/Math.max(1,f.ships.length)*refitOf(s,f.id,f.ships).cargo);}
export function baseFleetSpeed(s:Game,f=activeFleet(s)){return Math.min(...fleetShips(s,f).map(h=>h.speed))*refitOf(s,f.id,f.ships).speed;}
export function nextShipId(s:Game,design:string){if(!s.ownedHulls.includes(design))return design;let n=2;while(s.ownedHulls.includes(`${design}~${n}`))n++;return `${design}~${n}`;}
export const DISPATCH_REWARD_MULTIPLIER=10;
export const DISPATCH_WORK_SECONDS=1800,DISPATCH_KM_PER_HOUR=10000;
const durationCache=new Map<string,{seconds:number;distance:number;roundTripKm:number;workSeconds:number}>();
export function dispatchDuration(s:Pick<Game,'nationality'>,regionId:string){
 const region=dispatchRegions.find(r=>r.id===regionId);if(!region)throw Error('파견 지역을 선택하세요.');
 const from=accountHomePort(s),key=`${from.id}:${regionId}`,cached=durationCache.get(key);if(cached)return cached;
 const to=ports[portId(region.port)],distance=oceanRoute([from.lon,from.lat],[to.lon,to.lat]).km,roundTripKm=distance*2;
 // Equal pacing for every nationality: 30 minutes on site plus round-trip
 // sailing at 10,000 game kilometres per real hour, rounded up to 5 minutes.
 const seconds=Math.ceil((DISPATCH_WORK_SECONDS+roundTripKm/DISPATCH_KM_PER_HOUR*3600)/300)*300;
 const result={seconds,distance,roundTripKm,workSeconds:DISPATCH_WORK_SECONDS};durationCache.set(key,result);return result;
}
export function dispatchProgress(d:z.infer<typeof dispatchSchema>,now:number){
 const fraction=now>=d.readyAt?1:Math.min(1,Math.max(0,(now-d.startedAt)/Math.max(1,d.readyAt-d.startedAt))),original=d.durationMs??Math.max(1,d.readyAt-d.startedAt),work=Math.min(1,(d.workSeconds??original/1000*.2)*1000/original),leg=(1-work)/2;
 if(fraction>=1)return {fraction,stage:'returned' as const,legFraction:1};
 if(leg>0&&fraction<leg)return {fraction,stage:'outbound' as const,legFraction:fraction/leg};
 if(fraction<1-leg)return {fraction,stage:'activity' as const,legFraction:1};
 return {fraction,stage:'returning' as const,legFraction:leg>0?(fraction-(1-leg))/leg:1};
}
export function expeditionQuote(s:Game,f:Fleet,regionId:string){
 const region=dispatchRegions.find(r=>r.id===regionId);if(!region)throw Error('파견 지역을 선택하세요.');
 const {seconds,distance,roundTripKm,workSeconds}=dispatchDuration(s,regionId),power=fleetPower(s,f),cargo=fleetCargo(s,f),baseFee=Math.round(150+f.ships.length*50+distance/100),reward=(baseFee+Math.round((power*.6+cargo*1.4+150)*region.rate))*DISPATCH_REWARD_MULTIPLIER,fee=serviceCost(s,Math.max(baseFee,Math.ceil(reward*.12)),accountHomePort(s).id);
 return {region:region.id,homePort:accountHomePort(s).id,homeNation:s.nationality,roundTripKm,workSeconds,seconds,days:Math.ceil(seconds/10),fee,rewardVersion:2 as const,expediteBaseGold:baseFee+Math.round((power*.6+cargo*1.4+150)*region.rate),gold:(baseFee+Math.round((power*.6+cargo*1.4+150)*region.rate))*DISPATCH_REWARD_MULTIPLIER,xp:Math.round((35+f.ships.length*15)*region.rate)*DISPATCH_REWARD_MULTIPLIER};
}
export function dispatchExpediteQuote(d:z.infer<typeof dispatchSchema>,now:number,mode:'half'|'finish',s?:Game){
 const remaining=Math.max(0,d.readyAt-now),savedMs=mode==='finish'?remaining:Math.ceil(remaining/2),duration=d.durationMs??Math.max(1,d.readyAt-d.startedAt);
 const base=savedMs?Math.max(50,Math.ceil((d.expediteBaseGold??(d.rewardVersion===2?d.gold/DISPATCH_REWARD_MULTIPLIER:d.gold))*2*savedMs/duration)):0;const rewardDuration=d.rewardDurationMs??Math.max(1,d.readyAt-d.startedAt),cut=Math.min(rewardDuration,(d.rewardCutMs||0)+savedMs),ratio=Math.max(0,1-cut/rewardDuration);return {savedMs,cost:s?serviceCost(s,base):base,gold:Math.floor((d.rewardBaseGold??d.gold)*ratio),xp:Math.floor((d.rewardBaseXp??d.xp)*ratio),rewardDuration,cut};
}
// Legacy saves had a single unlimited collection. Keep every vessel, split in stable groups of ten.
export function migrateFleets(v:Record<string,any>){
 const ids=[...(v.legacyRetired?[]:['legacy']),...(Array.isArray(v.ownedHulls)?v.ownedHulls:[])],flagship=v.flagship??'legacy',ordered=[flagship,...ids.filter(id=>id!==flagship)];
 const fleets=v.fleets??Array.from({length:Math.max(1,Math.ceil(ordered.length/MAX_FLEET_SHIPS))},(_,i)=>({id:`fleet-${i+1}`,name:`청해 제${i+1}함대`,ships:ordered.slice(i*10,i*10+10),flagship:ordered[i*10]??null,port:v.port??0,dispatch:null}));
 const hp=Object.fromEntries(ids.map(id=>[id,id===flagship?v.hp??100:id==='legacy'?legacyHull(v.level??1).hp:hullById(id)?.hp??100]));
 for(const f of fleets){if(Array.isArray(f.ships))f.ships=orderedFleetShipIds(f);if(f.dispatch){if(f.dispatch.rewardVersion!==2){f.dispatch.expediteBaseGold=f.dispatch.gold;f.dispatch.gold*=DISPATCH_REWARD_MULTIPLIER;f.dispatch.xp*=DISPATCH_REWARD_MULTIPLIER;f.dispatch.rewardVersion=2;}if(f.dispatch.homeVersion!==1){const home=accountHomePort(v);f.dispatch.originPort=home.id;f.dispatch.returnPort=home.id;f.dispatch.homeNation=v.nationality??'독립';f.dispatch.homeVersion=1;}f.dispatch.returnPort??=f.dispatch.originPort;f.dispatch.durationMs??=Math.max(1,f.dispatch.readyAt-f.dispatch.startedAt);}f.lastDispatchRegion??=f.dispatch?.region??null;}
 return syncFleetLocations({...v,port:v.port??0,fleets,activeFleet:v.activeFleet??'fleet-1',shipPorts:{...Object.fromEntries(ids.map(id=>[id,v.port??0])),...v.shipPorts},shipHP:{...hp,...v.shipHP},crewPosts:{...Object.fromEntries((v.crew??[]).map((id:number)=>[id,flagship])),...v.crewPosts}});
}
