import type {Game} from './game.ts';
import {raidBoss,raidBosses,raidWeek,raidResetAt,rotatingRaid,rotatingRaids} from './raid-data.ts';
import {ports,portId} from './world.ts';
import {activeFleet,vessel,hullHP} from './fleets.ts';
import {crewCount,complement,storeDividend} from './economy.ts';
import {equipmentById,fleetEquipmentBonus} from './equipment.ts';
import {changeReputation,nationBonus} from './nations.ts';
import {products} from './commodities.ts';
import {knowsPort} from './port-knowledge.ts';
import {RAID_MIN_DURATION_MS,RAID_OPENING_MS,RAID_CLOSING_MS,RAID_RESET_GUARD_MS} from './raid-timeline.ts';
import {matchesRaidEntry,type RaidEntry} from './raid-entry.ts';
export const experimentBusy=(s:Game)=>!!(s.raid||s.siege);
export function activeRaids(s:Game,now:number){return s.sandbox?raidBosses:rotatingRaids(s.seed,raidWeek(now));}
export const scheduledRaid=(s:Game,now:number)=>rotatingRaid(s.seed,raidWeek(now));
export function raidQuote(s:Game,id:string,damage:number){const b=raidBoss(id)!;const scale=1+Math.min(2,Math.floor(Math.sqrt(s.xp/250))/50),quantity=damage>0?Math.max(1,Math.floor(damage/1200))*b.multiplier:0;return {gold:Math.floor(damage*350*scale*b.multiplier),quantity,good:products.find(x=>x.name===b.loot)!.id};}
export function startRaid(s:Game,id:string,rng:()=>number,now:number,entry?:RaidEntry){
 const b=raidBoss(id);if(!b||ports[s.port].name!==b.portName||!knowsPort(s,s.port)||!activeRaids(s,now).includes(b))throw Error('이번 주 출현한 강적의 연계 항구에서만 도전할 수 있습니다.');
 if(!s.sandbox&&s.raidAttempts>=3)throw Error('이번 주 강적 도전 3회를 모두 사용했습니다. 월요일 정산 후 다시 도전하세요.');
 if(s.voyage||s.battle||s.exploration||experimentBusy(s))throw Error('진행 중인 항해·교전·탐사를 마치세요.');if(raidResetAt(now)-now<RAID_RESET_GUARD_MS)throw Error('주간 정산까지 90초 미만입니다. 정산 후 도전하세요.');
 if(!matchesRaidEntry(s,id,entry))throw Error('도전 정보가 변경되었습니다. 원하는 강적을 다시 선택하고 전투 입장을 눌러 주세요.');
 const f=activeFleet(s),initial=f.ships.map(id=>({id,name:vessel(s,id).name,hp:hullHP(s,id),crew:crewCount(s,id),maxHP:vessel(s,id).hp,maxCrew:complement(s,id)}));if(!initial.some(x=>x.crew>0))throw Error('선원을 먼저 충원하세요.');
 const ships=structuredClone(initial),frames:NonNullable<Game['raid']>['frames']=[];let total=0;
 for(let round=1;round<=24&&ships.some(x=>x.hp>0&&x.crew>0);round++){
  for(const x of ships){if(!x.hp||!x.crew)continue;const parts=s.shipParts[x.id]??{},quality=Object.values(parts).reduce((n,id)=>n+Math.min(10,equipmentById(id)?.tier??0),0)/30;
   const hit=Math.ceil((210+round*34)*(b.id==='eltha'?1.55:1)*(1-quality*.35));x.hp=Math.max(0,x.hp-hit);x.crew=Math.max(0,x.crew-Math.ceil(x.maxCrew*(.12+round*.025)*(b.id==='eltha'?1.3:1)));if(!x.hp||!x.crew){x.hp=0;x.crew=0;}
  }
  const damage=Math.floor(ships.reduce((n,x)=>x.hp>0&&x.crew>0?n+(vessel(s,x.id).power+fleetEquipmentBonus(s).power/ships.length)*8*(x.crew/x.maxCrew)*(.9+rng()*.2):n,0)*(1+nationBonus(s).combat));total+=damage;frames.push({at:now+round*3000,damage,total,ships:structuredClone(ships)});
 }
 const duration=Math.max(RAID_MIN_DURATION_MS,RAID_OPENING_MS+frames.length*3000+RAID_CLOSING_MS),combatTime=duration-RAID_OPENING_MS-RAID_CLOSING_MS;
 frames.forEach((frame,i)=>{frame.at=now+RAID_OPENING_MS+Math.round(combatTime*(i+1)/frames.length);});
 // Keep only the first three reward entries. Extra sandbox battles neither
 // grow the weekly ledger nor contribute damage to the payout.
 const rewardEligible=s.raidAttempts<3;
 if(rewardEligible)s.raidAttempts++;
 s.raid={id:`raid-${now}-${s.raidAttempts}-${crypto.randomUUID()}`,bossId:b.id,week:s.raidWeek,rewardEligible,port:s.port,fleetId:f.id,startedAt:now,endsAt:now+duration,initial,frames};s.lastRaid=null;
 if(rewardEligible)s.raidEntries.push({id:s.raid.id,bossId:b.id,week:s.raidWeek,attempt:s.raidAttempts,startedAt:now,finishedAt:null,damage:0});
 if(b.id==='eltha')changeReputation(s,'집행 전단',100,'강적 토벌 협력');
 return `${b.captain} · ${b.name} ${rewardEligible?`주간 보상 도전 ${s.raidAttempts}/3`:'추가 도전 · 주간 보상 제외'}. 실제 함선과 선원은 손상되지 않습니다.`;
}
function completeRaid(s:Game,run:NonNullable<Game['raid']>,finishedAt:number){
  const last=run.frames.at(-1)!;
  if(run.rewardEligible)s.raidDamage[run.bossId]=(s.raidDamage[run.bossId]||0)+last.total;
  s.lastRaid={id:run.id,bossId:run.bossId,week:run.week,rewardEligible:run.rewardEligible,damage:last.total,finishedAt,rounds:run.frames.length,ships:last.ships};
  const entry=s.raidEntries.find(e=>e.id===run.id);if(entry){entry.finishedAt=finishedAt;entry.damage=last.total;}
  s.raid=null;s.log=[`${raidBoss(run.bossId)!.name} 토벌 도전 종료 · 피해 ${last.total.toLocaleString()} · ${run.rewardEligible?'주간 보상 집계':'추가 도전 · 주간 보상 제외'} · 함대 원상 복귀.`,...s.log].slice(0,40);
}
export function finishRaid(s:Game,id:string|undefined,now:number){
 if(!s.raid&&id&&s.lastRaid?.id===id)return;
 if(!id||!s.raid||s.raid.id!==id)throw Error('종료할 강적 전투가 변경되었습니다. 현재 전투를 확인하세요.');
 // Settle the saved finale at the real current time; never advance unrelated
 // voyages, construction or weekly clocks to the original animation deadline.
 completeRaid(s,s.raid,now);
}
export function refreshRaids(s:Game,now:number){
 const run=s.raid;
 // Preserve an encounter already running when this version is deployed.
 // Recording it is not a new entry and never consumes an extra attempt.
 if(run&&run.rewardEligible&&!s.raidEntries.some(e=>e.id===run.id)&&s.raidAttempts>0&&s.raidEntries.length<3)s.raidEntries.push({id:run.id,bossId:run.bossId,week:run.week,attempt:s.raidAttempts,startedAt:run.startedAt,finishedAt:null,damage:0});
 if(run&&now>=run.endsAt)completeRaid(s,run,run.endsAt);
 const week=raidWeek(now);if(s.raidWeek===week||s.raid)return;
 if(s.raidWeek>=0){let gold=0,damage=0;const items:{good:number;quantity:number}[]=[];for(const [id,value]of Object.entries(s.raidDamage)){const q=raidQuote(s,id,value);gold+=q.gold;damage+=value;if(q.quantity){storeDividend(s,q.good,portId(raidBoss(id)!.portName),q.quantity);items.push({good:q.good,quantity:q.quantity});}}
  if(damage>0){s.gold=Math.min(9e12,s.gold+gold);s.raidSettlements=[{week:s.raidWeek,gold,damage,items},...s.raidSettlements].slice(0,12);s.log=[`주간 강적 포상 정산 · ${gold.toLocaleString()} D · 고유 전리품 ${items.reduce((n,x)=>n+x.quantity,0)}개 공동 창고 지급.`,...s.log].slice(0,40);}
 }
 s.raidWeek=week;s.raidAttempts=0;s.raidDamage={};s.raidEntries=[];
}
