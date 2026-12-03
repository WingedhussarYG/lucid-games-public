import {strategyOf,strategyRoles} from './grand-strategy-state.ts';
import {strategicController,strategyAffiliation} from './grand-strategy-effects.ts';
import {recordStrategyAssault} from './grand-strategy.ts';
import {privateerBonus,consumePrivateer} from './royal-rewards.ts';
import type {Game} from './game.ts';
import {ports,portId,activePorts,admiralAt,isProtectedAssaultPort,protectedAssaultReason} from './world.ts';
import {citySize} from './port-culture.ts';
import {portNation,changeReputation,nationBonus,type Nation} from './nations.ts';
import {nationalCapitals} from './court-data.ts';
import {courtRank} from './courts.ts';
import {activeFleet,vessel,hullHP,fleetPower,shipCombatPower} from './fleets.ts';
import {crewCount,complement,dividendCycle,storeDividend,damageBasis,damageLoss,recordLoss} from './economy.ts';
import {equipmentById,fleetEquipmentBonus,equipmentChanceSnapshot,shipPartBonuses} from './equipment.ts';
import {marketGoods,products} from './commodities.ts';
import {investmentBoard,hash} from './national-investment.ts';
import {knowsPort} from './port-knowledge.ts';
import {occupationAt,occupationEntryBlock} from './occupation-control.ts';
import {geoKm,portAnchorage} from './sea-route.ts';
import {seaPosition} from './encounters.ts';
import {revealPort} from './fog.ts';
import {openOverseasPort} from './national-routes.ts';
import {nextWeeklyReset,weekNumber} from './weekly-reset.ts';
import {requisitionStatus,consumeRequisition,migrateConquestEconomy} from './requisition.ts';
import {hullById,minimumCrew} from './ships.ts';
import {calculateCombatChance,powerProbability} from './combat-bonuses.ts';
import {fleetLockReason} from './fleet-availability.ts';
const DAY=86400000,HOUR=3600000;
export function coastalDefense(s:Game,port:number,now:number){const nation=portNation(port,s,now),rows=investmentBoard(s,port,now).rows;let own=0,foreign=0;for(const r of rows){if(r.nation===nation)own+=r.player+r.ai;else foreign+=r.player+r.ai;}const independent=s.nationalInvestments[port]?.['독립']||0;foreign+=independent;const defense=Math.min(.05,own/2e10),sabotage=Math.min(.05,foreign/2e10);return {nation,own,foreign,defense,sabotage,change:sabotage-defense};}
export function invasionTargetReason(s:Game,port:number,now:number){
 if(isProtectedAssaultPort(port))return protectedAssaultReason;
 const p=ports[port],o=occupationAt(s,port,now);const g=strategyOf(s);if(g){const t=g.territories[port];if(!t)return '국가 대전략 영토를 선택하세요.';if(strategicController(s,port)===strategyAffiliation(s))return '자국 통제 영토는 공격할 수 없습니다.';return '';}if(!p||p.retired||!knowsPort(s,port))return '항해도에 기록된 항구를 선택하세요.';if(port===308)return '집행 전단 기지는 공격할 수 없습니다.';if(o?.rebellionAt)return '';if(o)return '이미 점령한 항구입니다.';if(s.nationality==='독립')return '선단 국적을 먼저 선택하세요.';const nation=portNation(port);if(nation==='독립')return '중립 자유항은 공격할 수 없습니다.';if(nation===s.nationality)return '자국 영지는 공격할 수 없습니다.';if(citySize(p)===3)return '중심도시는 점령할 수 없습니다.';if(s.occupations.length>=3)return '동시에 점령할 수 있는 항구는 3곳입니다.';return occupationEntryBlock(s,port,now);}
// Calibration fleet: ten tier-20 Twelfth Dock hulls, normal tier-10 cannon/sail/victory
// figurehead, full hull/crew, admiral 0 level 1, no other officers/gear/national effects.
export function assaultReference(){
 const h=hullById('harbor-twelfth-dock')!,parts=shipPartBonuses({shipParts:{reference:{cannon:'cannon-10',sail:'square-10',figurehead:'victory-10'}}},'reference');
 const shipPower=(h.power+parts.power)*4+h.hp*.4+Math.round(h.speed*(1+parts.speed))*.03;
 return {shipPower,power:Math.round(shipPower*10+(admiralAt(0)?.gunnery??0)*4)};
}
export function invasionQuote(s:Game,port:number,command:boolean,now:number){
 const f=activeFleet(s),reference=assaultReference(),equipment=fleetEquipmentBonus(s,f.id),ships=[...new Set(f.ships)].map(id=>{
  const h=vessel(s,id),parts=s.shipParts[id]??{},cannon=equipmentById(parts.cannon??'')?.tier??0,sail=equipmentById(parts.sail??'')?.tier??0,figurehead=equipmentById(parts.figurehead??'')?.tier??0;
  const hp=hullHP(s,id),crew=crewCount(s,id),maxCrew=complement(s,id),hpRatio=Math.min(1,hp/h.hp),crewRatio=Math.min(1,crew/maxCrew),power=shipCombatPower(s,id,f);
  return {id,name:h.name,tier:h.tier,cannon,sail,figurehead,hp,maxHP:h.hp,crew,maxCrew,hpRatio,crewRatio,power,readiness:power/reference.shipPower};
 });
 const quality=ships.reduce((n,h)=>n+h.readiness,0)/10,defense=coastalDefense(s,port,now),base=[.7,.5,.2,0][citySize(ports[port])],attackPower=fleetPower(s,f);
 // The published 70/50/20 reference already includes +10pp normal parts.
 // Investment modifies the calibrated defense, never a second equipment path.
 const calibratedBase=base-.1+defense.change,defensePower=base>0?reference.power*((1-calibratedBase)/calibratedBase)**(1/1.2):Infinity;
 const baseChance=base>0?powerProbability(attackPower,defensePower):0;
 const standbyFleets=[...new Map(s.fleets.map(other=>[other.id,other])).values()].filter(other=>other.id!==f.id&&other.ships.length>0&&other.ships.length<=10&&!fleetLockReason(s,other)&&other.ships.every(id=>hullHP(s,id)>=30&&crewCount(s,id)>=minimumCrew(vessel(s,id)))).slice(0,4);
 const standbyNames=standbyFleets.map(other=>other.name),standbyIds=standbyFleets.map(other=>other.id);
 const national=nationBonus(s).assault,nationalDefense=nationBonus({nationality:defense.nation,xp:0}).assaultDefense;
 const requisition=requisitionStatus(s,port,now),validCommand=command&&(strategyOf(s)?strategyRoles.indexOf(s.grandStrategy!.commission.role)>=3:courtRank(s)>=5),cost=validCommand?requisition.cost:0;
 const core={version:3 as const,...calculateCombatChance({kind:'assault',base:baseChance,parts:equipment.partsAssault,admirals:equipment.admiralAssault,nationalAttack:national,nationalDefense,standbyCount:standbyNames.length,command:validCommand})};
 const protectedPort=isProtectedAssaultPort(port);
 const permitBonus=protectedPort?0:privateerBonus(s,core.chance,now,validCommand,portNation(port));
 const odds={...core,privateer:permitBonus,chance:protectedPort?0:core.chance+permitBonus};
 const withoutCommand=calculateCombatChance({kind:'assault',base:baseChance,parts:equipment.partsAssault,admirals:equipment.admiralAssault,nationalAttack:national,nationalDefense,standbyCount:standbyNames.length}).chance;
 const blocked=invasionTargetReason(s,port,now),commandGain=validCommand&&!protectedPort?odds.chance-withoutCommand-privateerBonus(s,withoutCommand,now,false,portNation(port)):0;
 return {base,quality,ships,defense,bonus:odds.order,national,nationalDefense,standby:odds.standby,standbyNames,standbyIds,commandGain,requisition,baseChance,unclamped:odds.unclamped,cost,equipment,attackPower,defensePower,reference,odds,privateerBonus:blocked?0:permitBonus,blocked,chance:blocked?0:odds.chance};
}
export function invasionReason(s:Game,port:number,now:number){const target=invasionTargetReason(s,port,now);if(target)return target;if(s.battle||s.raid||s.siege||s.exploration)return '진행 중인 교전·탐사를 마치세요.';if(geoKm(seaPosition(s,now),portAnchorage(port))>400)return '항구 인근 400 km 안으로 항해한 뒤 해안 공격을 시작하세요.';if(!activeFleet(s).ships.length||activeFleet(s).ships.some(id=>crewCount(s,id)<minimumCrew(vessel(s,id))||hullHP(s,id)<30))return '모든 함선의 내구도와 선원을 정비하세요.';return '';}
function endOccupation(s:Game,port:number,at:number){s.occupations=s.occupations.filter(o=>o.port!==port);s.occupationCooldowns[port]=at+DAY;s.log=[`${ports[port].name} 점령 종료 · 24시간 동안 침공 피해 수습으로 입항 불가.`,...s.log].slice(0,40);}
export function occupationLoot(s:Game,port:number){const ids=marketGoods(ports[port]),good=[...ids].sort((a,b)=>Number(products[b].specialty)-Number(products[a].specialty)||products[b].value-products[a].value)[0],scale=1+Math.min(2,Math.sqrt(s.xp/250)/50),size=citySize(ports[port])+1;return {good,gold:Math.round(size*1200000*scale),quantity:8*size};}
export function startSiege(s:Game,port:number,command:boolean,rng:()=>number,now:number){const reason=invasionReason(s,port,now);if(reason)throw Error(reason);const q=invasionQuote(s,port,command,now);if(command)consumeRequisition(s,port,now);const o=occupationAt(s,port,now);if(q.privateerBonus>0)consumePrivateer(s,now,'combat',portNation(port));const reputationProtected=!o?.rebellionAt&&consumePrivateer(s,now,'reputation',portNation(port));s.siege={id:`siege-${now}-${port}`,port,fleetId:s.activeFleet,nation:strategyOf(s)?strategyAffiliation(s):s.nationality,startedAt:now,endsAt:now+24000,chance:q.chance,reputationProtected,equipmentBonus:equipmentChanceSnapshot(q.equipment,'assault'),odds:q.odds,supportCount:q.standbyNames.length,supportFleetIds:q.standbyIds,commandCost:q.cost,roll:rng(),command,rebellion:!!o?.rebellionAt,ships:[...activeFleet(s).ships]};if(s.voyage)s.voyage.pausedAt=now;s.lastSiege=null;return `${ports[port].name} ${o?.rebellionAt?'반란 진압':'해안 공격'} 시작 · 성공 확률 ${(q.chance*100).toFixed(1)}%${command?` · 인근 자국 함대 징발 ${q.cost.toLocaleString()} D`:''}.`;}
export function refreshOccupations(s:Game,now:number){
 migrateConquestEconomy(s,now);
 const siege=s.siege;
 if(siege&&isProtectedAssaultPort(siege.port)){
  if(s.voyage?.pausedAt!==undefined){
   s.voyage.startedAt+=Math.max(0,Math.min(now,siege.endsAt)-s.voyage.pausedAt);
   delete s.voyage.pausedAt;
  }
  s.siege=null;
  s.log=['중심도시 보호 규칙에 따라 진행 중인 해안 공격이 취소되었습니다.',...s.log].slice(0,40);
 }
 if(s.voyage?.coastalApproach&&isProtectedAssaultPort(s.voyage.to))s.voyage.coastalApproach=false;
 s.occupations=s.occupations.filter(o=>!isProtectedAssaultPort(o.port));
 for(const id of Object.keys(s.occupationCooldowns))if(isProtectedAssaultPort(Number(id)))delete s.occupationCooldowns[id];
 const b=s.siege;if(b&&now>=b.endsAt){const o=occupationAt(s,b.port,b.endsAt),success=b.roll<b.chance&&(!b.rebellion||!!o?.rebellionAt&&b.endsAt<=o.rebellionAt+HOUR),loot=occupationLoot(s,b.port),beforeDamage=damageBasis(s,b.ships);let gold=0,quantity=0;
  for(const id of b.ships){s.shipHP[id]=Math.max(1,hullHP(s,id)-Math.ceil(vessel(s,id).hp*(success?.08:.2)));s.shipCrew[id]=Math.max(0,crewCount(s,id)-Math.ceil(complement(s,id)*(success?.02:.06)));}s.hp=s.shipHP[s.flagship];
  const insurancePayout=recordLoss(s,b.rebellion?'반란 진압':success?'항구 공격 성공':'항구 공격 실패',damageLoss(s,beforeDamage),b.endsAt,'siege');
  if(strategyOf(s)){gold=recordStrategyAssault(s,b.port,success);}
  else if(success&&b.rebellion){o!.rebellionAt=null;o!.nextRebellionAt=b.endsAt+HOUR;}
  else if(success){const originalNation=portNation(b.port);s.occupations.push({port:b.port,nation:b.nation,originalNation,capturedAt:b.endsAt,expiresAt:nextWeeklyReset(b.endsAt),lastDividendDay:dividendCycle(b.endsAt)-1,nextRebellionAt:b.endsAt+HOUR,rebellionAt:null});
   if(!s.invasionHostilities.includes(originalNation))s.invasionHostilities.push(originalNation);if(!b.reputationProtected)changeReputation(s,originalNation,-20000,'항구 침공·영지 점령',true);
   const rewardWeek=weekNumber(b.endsAt);
   if(s.occupationRewardWeeks[b.port]!==rewardWeek){
    s.occupationRewardWeeks[b.port]=rewardWeek;
    gold=loot.gold;quantity=loot.quantity;s.gold=Math.min(9e12,s.gold+gold);storeDividend(s,loot.good,b.port,quantity);
    const home=portId(nationalCapitals[b.nation]),homeLoot=occupationLoot(s,home);s.occupationRewards=s.occupationRewards.filter(r=>!r.claimed);s.occupationRewards.push({port:b.port,nation:b.nation,gold:loot.gold,good:homeLoot.good,quantity:loot.quantity,part:'cannon-10',gear:'rapier-10',claimed:false});
   }
   openOverseasPort(s,b.port);
  }else if(b.rebellion&&o)endOccupation(s,b.port,b.endsAt);
  s.lastSiege={port:b.port,success,rebellion:b.rebellion,chance:b.chance,finishedAt:b.endsAt,gold,quantity,insurancePayout,reputationProtected:b.reputationProtected,equipmentBonus:b.equipmentBonus,odds:b.odds,supportCount:b.supportCount??0};s.siege=null;
  if(s.voyage?.pausedAt!==undefined){s.voyage.startedAt+=b.endsAt-s.voyage.pausedAt;delete s.voyage.pausedAt;if(success&&s.voyage.to===b.port){s.voyage.coastalApproach=false;}}
  if(success&&!s.voyage&&s.port===b.port)revealPort(s,b.port);
  s.log=[strategyOf(s)?`해안 작전 정산 · ${gold} D. 군사 통제와 영유권은 국가 대전략에서 확인하세요.`:`${ports[b.port].name} ${b.rebellion?'반란 진압':'해안 공격'} ${success?'성공':'실패'}${gold?` · 노획 ${gold.toLocaleString()} D · 특산품 ${quantity}개 · 자국 왕궁에서 추가 포상 수령`:''}.`,...s.log].slice(0,40);
 }
 for(const o of [...s.occupations]){const rebellionDeadline=o.rebellionAt?o.rebellionAt+HOUR:Infinity,deadline=Math.min(o.expiresAt,rebellionDeadline);if(now>=deadline)endOccupation(s,o.port,deadline);}
 for(const [id,until]of Object.entries(s.occupationCooldowns))if(now>=until)delete s.occupationCooldowns[id];
}
// Only called by authenticated online API requests. No offline hourly replay.
export function observeOccupationPresence(s:Game,now:number){for(const o of s.occupations){if(now>=o.expiresAt||o.rebellionAt||now<o.nextRebellionAt||s.siege?.port===o.port)continue;o.nextRebellionAt=now+HOUR;if(hash(s.seed+o.port*7919+Math.floor(now/HOUR)*3571)%100<5){o.rebellionAt=now;s.log=[`${ports[o.port].name} 반란 발생! 1시간 이내 해안 재공격으로 진압하세요. 시설 이용이 중단됩니다.`,...s.log].slice(0,40);}}}
export function claimOccupationDividend(s:Game,port:number,now:number){const o=occupationAt(s,port,now),day=dividendCycle(now);if(!o||o.rebellionAt)throw Error('안정적으로 점령 중인 항구만 배당을 받을 수 있습니다.');if(o.lastDividendDay>=day)throw Error('점령 배당은 한국 시간 하루 한 번 수령할 수 있습니다.');const q=occupationLoot(s,port),gold=Math.floor(q.gold*.2),quantity=Math.max(1,Math.floor(q.quantity/4));o.lastDividendDay=day;s.gold=Math.min(9e12,s.gold+gold);storeDividend(s,q.good,port,quantity);return `${ports[port].name} 점령 배당 · ${gold.toLocaleString()} D · 특산품 ${quantity}개 공동 창고 지급.`;}
export function claimOccupationRoyal(s:Game){if(ports[s.port].name!==nationalCapitals[s.nationality])throw Error('자국 중심도시 왕궁에서 수령하세요.');const rewards=s.occupationRewards.filter(r=>!r.claimed&&r.nation===s.nationality);if(!rewards.length)throw Error('수령할 점령 포상이 없습니다.');for(const r of rewards){if((s.partLocker[r.part]||0)+rewards.filter(x=>x.part===r.part).length>99||(s.gearLocker[r.gear]||0)+rewards.filter(x=>x.gear===r.gear).length>99)throw Error('국보 장비 보관함에 여유 공간을 만드세요.');}let gold=0;for(const r of rewards){r.claimed=true;gold+=r.gold;storeDividend(s,r.good,s.port,r.quantity);s.partLocker[r.part]=(s.partLocker[r.part]||0)+1;s.gearLocker[r.gear]=(s.gearLocker[r.gear]||0)+1;}s.gold=Math.min(9e12,s.gold+gold);return `점령 왕실 포상 · ${gold.toLocaleString()} D · 자국 특산품 · 국보 함포·지휘관의 검 각 ${rewards.length}개.`;}
