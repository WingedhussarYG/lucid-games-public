import {evaluate as check43,record as log43,type Rule} from './mandate';
import {evaluate,record as recordDecision} from './mandate';
import {healthAvailable} from './health-adapter';
// Backlog MK-01 (offer states + reserved budget), MK-02 (staged negotiation, competing offers), MK-04 (price from
// contract, rights and team need) and AI-01 (multi-year plans of computer-run teams) for Pit Manager, on the shared
// offer-ledger / player-valuation / club-plan modules.
// - A driver contract is no longer signed on the spot. The offer is submitted, reserves the cash due at signing
//   (contract release payment, signing bonus, agent fee, release of the displaced driver) and is answered on a later day:
//   first by the driver's current team when the contract still runs into the start season (stage 'team': release
//   payment), then by the driver (stage 'driver': salary, role, seat promise). Each answer is accept / counter / reject
//   with a reason. Rounds are capped; an agreed offer must be signed within 7 days or it expires.
// - Every team (user and AI) answers and is answered by the same functions; AI teams make offers from their plan through
//   the same submit/sign path and the same budget and roster checks. When one team signs a driver every other open offer
//   for him closes as 'signed-elsewhere'.
// - Owner-mode staff appointments are offers too (stage 'person'): reserved fee + first month, answered the next day.
// - The F1 rules of the game stay: elite licence, two race seats and the reserve seat, driver salaries outside the cost
//   cap, signing bonus and agent fee, release payment to the old team.
import {submitOffer,respondOffer,reviseOffer,withdrawOffer,completeOffer,expireOffers,dueOffers,closeTarget,reservedTotals,evaluateBid,offerFor,openOffers,isOpen,
 REASON_LABEL,STATUS_LABEL,DEFAULT_OFFER_RULES,type Offer,type OfferTerms,type OfferRules,type Decision} from './offer-ledger';
import {valuePlayer,roleNeed,FACTOR_LABEL,type Valuation} from './player-valuation';
import {makePlan,planFit,planStale,GOAL_LABEL,WHY_LABEL,type ClubPlan,type PlanClub} from './club-plan';
import type {Driver,Game,Team} from './types';
import {clamp,driverOf,idleOnly,money,news,teamOf,teamRanking} from './common';
import {currentAbility,generateDriver} from './driver-development';
import {selectionHealthy} from './injury-status';
import {checkMarket,checkWages,recordMarket} from './board-room';
import {recordRaceSeat} from './player-event-facts';
import {staffCatalog} from './club-office';
import {officeAction} from './office-adapter';
import {spend,receive,ensureRosters} from './game';
import {driverKnown,aiObserve,estimatedPace} from './driver-scouting';
import {startPromise} from './role-promises';
export {REASON_LABEL,STATUS_LABEL,FACTOR_LABEL,GOAL_LABEL,WHY_LABEL,isOpen,reservedTotals};
export type {Offer};

export const OFFER_RULES:OfferRules={...DEFAULT_OFFER_RULES};
const STAFF_RULES:OfferRules={...DEFAULT_OFFER_RULES,responseDays:1};
export const STAGE_LABEL:Record<string,string>={team:'현 소속 팀과 계약 해지 협상',driver:'드라이버와 개인 조건 협상',person:'후보자 답변'};
export const PEAK:[number,number]=[24,32];
export type DriverDeal={salary:number;years:number;start:'now'|'next';role:'race'|'reserve';fee:number;bonus:number;promise:number};
const termsOf=(g:Game,d:DriverDeal):OfferTerms=>({fee:Math.round(d.fee),wage:Math.round(d.salary),years:d.years,bonus:Math.round(d.bonus),extra:{next:d.start==='next'?1:0,reserve:d.role==='reserve'?1:0,promise:d.promise||0,season:g.year}});
export const dealOf=(t:OfferTerms):DriverDeal=>({salary:t.wage,years:t.years,fee:t.fee,bonus:t.bonus,start:t.extra?.next?'next':'now',role:t.extra?.reserve?'reserve':'race',promise:t.extra?.promise||0});
const round10k=(n:number)=>Math.ceil(n/10000)*10000;
export const signingBonus=(salary:number)=>Math.max(200000,salary*.1);
export const agentFee=(salary:number)=>salary*.05;
const eligible=(g:Game,team:string)=>g.drivers.filter(d=>d.team===team&&!d.retiredYear&&d.superLicence&&d.age>=18);
/** Seasons of the current contract that overlap the new one (0: free, own driver, or contract ends before the start). */
export function overlapYears(g:Game,d:Driver,club:string,start:'now'|'next'){return d.team&&d.team!==club?Math.max(0,d.contractEnd-g.year+(start==='now'?1:0)):0;}
const needsTeamStage=(g:Game,d:Driver,club:string,start:'now'|'next')=>overlapYears(g,d,club,start)>0;
/** Public market scale of a driver (4 seasons of control); `pace` lets a screen price from a report estimate. */
export const marketBase=(d:Driver,pace=d.pace)=>Math.max(d.salary,(pace-55)*150000,100000)*1.8;
/** MK-04: release price asked by the current team, from the contract still to run, age and how much the team needs him. */
export function driverValuation(g:Game,d:Driver,buyer:string,start:'now'|'next',pace=d.pace):Valuation{
 const years=overlapYears(g,d,buyer,start),seller=d.team&&d.team!==buyer?d.team:undefined;
 const pool=seller?eligible(g,seller).sort((a,b)=>currentAbility(b)-currentAbility(a)):[],rank=pool.findIndex(x=>x.id===d.id);
 const sellerNeed=seller?roleNeed({count:pool.length,target:3,rank:rank<0?undefined:rank,starters:2,leavingSoon:pool.filter(x=>x.contractEnd<=g.year&&x.id!==d.id).length}):0;
 const mine=eligible(g,buyer),buyerNeed=roleNeed({count:mine.length,target:3,leavingSoon:mine.filter(x=>x.contractEnd<=g.year&&x.nextContract?.team!==buyer).length});
 return valuePlayer({base:marketBase(d,pace),age:d.age,peak:PEAK,yearsLeft:years,sellerNeed,buyerNeed,free:years<=0});
}
/** Salary the driver asks of `club` for a role. `pace` lets a screen show the estimate from a report. */
export function salaryAsk(g:Game,d:Driver,club:string,role:'race'|'reserve',start:'now'|'next',pace=d.pace){
 const t=teamOf(g,club);let a=Math.max(d.salary*.9,(pace-55)*150000,100000);
 if(d.team&&d.team!==club)a*=1.12;if(role==='reserve'&&d.role==='race')a*=1.35;a*=1+clamp((pace-t.reputation)*.01,0,.3);if(start==='next')a*=.97;
 return round10k(a);
}
/** What a salary offer is worth to the driver: salary, a share of the bonus per year, and a race-seat promise. */
export const wageValue=(x:DriverDeal)=>x.salary+x.bonus/Math.max(1,x.years)*.5+(x.promise>0&&x.role==='race'?x.salary*.05:0);
function displaced(g:Game,t:Team,d:Driver,x:DriverDeal){if(x.start!=='now')return undefined;if(x.role==='reserve')return g.drivers.find(y=>y.id===t.reserve&&y.id!==d.id);return t.drivers.includes(d.id)?undefined:g.drivers.find(y=>y.id===t.drivers[1]);}
/** Cash due at signing: release payment, bonus, agent fee and the compensation for a displaced driver. */
export function cashDue(g:Game,club:string,d:Driver,x:DriverDeal){const t=teamOf(g,club),out=displaced(g,t,d,x);return Math.round(x.fee+x.bonus+agentFee(x.salary)+(out?out.salary*.3:0));}
export function fundsOf(g:Game,club=g.teamId,except?:string){const t=teamOf(g,club),r=reservedTotals(g.offers,club,except);return {budget:t.budget,reserved:r.cash,available:t.budget-r.cash};}
/** Rules an offer can be checked against before anyone answers (also re-checked at signing). */
function checkDeal(g:Game,club:string,d:Driver,x:DriverDeal){
 if(d.retiredYear)throw Error('은퇴한 드라이버는 영입할 수 없습니다.');if(!d.superLicence)throw Error('엘리트 라이선스가 없는 드라이버입니다.');
 if(!Number.isFinite(x.salary)||x.salary<100000||x.salary>150e6||!Number.isInteger(x.years)||x.years<1||x.years>5)throw Error('연봉과 계약 기간을 확인하세요.');
 if(!Number.isFinite(x.fee)||x.fee<0||!Number.isFinite(x.bonus)||x.bonus<0||!Number.isInteger(x.promise)||x.promise<0||x.promise>24)throw Error('계약 조건을 확인하세요.');
 if(x.promise&&x.role!=='race')throw Error('출전 약속은 정규 드라이버 계약에만 넣을 수 있습니다.');
 if(x.start==='next'&&d.nextContract&&d.nextContract.team!==club)throw Error('다른 팀과 다음 시즌 계약을 체결했습니다.');
 if(x.start==='next'&&g.drivers.filter(y=>y.nextContract?.team===club&&y.nextContract.role===x.role&&y.id!==d.id).length>=(x.role==='race'?2:1))throw Error('해당 역할의 다음 시즌 계약이 모두 채워졌습니다.');
}
/** MK-01: submit. Reserves the cash due at signing; throws if the reservation does not fit what is left. */
export function submitDriverOffer(g:Game,club:string,driverId:string,x:DriverDeal):Offer{
 const d=driverOf(g,driverId),t=teamOf(g,club),user=club===g.teamId,sandbox=user&&g.career.sandbox;
 if(user)idleOnly(g);checkDeal(g,club,d,x);
 const due=cashDue(g,club,d,x);
 if(user){const out=displaced(g,t,d,x),payroll=g.drivers.filter(y=>y.team===t.id).reduce((n,y)=>n+y.salary,0);checkWages(g.office?.board,payroll,x.salary-(d.team===t.id?d.salary:0)-(out?.salary||0),g.career.sandbox);const held=fundsOf(g,club);checkMarket(g.office?.board,held.budget,due+held.reserved,g.career.sandbox);}
 const f=fundsOf(g,club),stages=needsTeamStage(g,d,club,x.start)?['team','driver']:['driver'];
 const {book,offer}=submitOffer(g.offers,{club,target:d.id,seller:d.team??'FREE',day:g.day,terms:termsOf(g,x),reserve:{budget:0,cash:sandbox?0:due},stages,available:sandbox?undefined:{budget:Number.MAX_SAFE_INTEGER,cash:f.available}},OFFER_RULES);
 g.offers=book;
 if(user)news(g,`${d.name} · 계약 제안 제출 · ${STAGE_LABEL[offer.stage]} · 답변 ${offer.deadline}까지 · 예약 ${money(offer.reserve.cash)}`);
 return offer;
}
/** MK-02: answer the counter (take the asked terms) or send changed terms. A new round, still capped. */
export function reviseDriverOffer(g:Game,id:string,x?:DriverDeal){
 const o=g.offers?.offers.find(y=>y.id===id);if(!o)throw Error('제안을 찾을 수 없습니다.');
 const d=g.drivers.find(y=>y.id===o.target);if(!d)throw Error(REASON_LABEL['target-gone']);
 const user=o.club===g.teamId,sandbox=user&&g.career.sandbox;if(user)idleOnly(g);
 const deal=x||dealOf(o.counter||o.terms);checkDeal(g,o.club,d,deal);
 const due=cashDue(g,o.club,d,deal),f=fundsOf(g,o.club,o.id);
 g.offers=reviseOffer(g.offers,id,g.day,termsOf(g,deal),{budget:0,cash:sandbox?0:due},sandbox?undefined:{budget:Number.MAX_SAFE_INTEGER,cash:f.available},OFFER_RULES).book;
 if(user)news(g,`${d.name} · 조건을 바꿔 다시 제안했습니다 · 예약 ${money(sandbox?0:due)}`);
}
export function withdrawDriverOffer(g:Game,id:string){const o=g.offers?.offers.find(y=>y.id===id);if(!o||o.club!==g.teamId)throw Error('제안을 찾을 수 없습니다.');const r=withdrawOffer(g.offers,id,g.day);g.offers=r.book;news(g,`${nameOf(g,o.target)} · 제안 철회 · 예약 해제 ${money(o.reserve.cash)}`);}
const nameOf=(g:Game,target:string)=>target.startsWith('staff:')?staffCatalog('racing').find(p=>p.id===target.slice(6))?.name||target:g.drivers.find(d=>d.id===target)?.name||target;
/** Sign an agreed offer: the contract with exactly the agreed terms; the reservation ends in the same update. */
export function signDriverOffer(g:Game,id:string){
 const o=g.offers?.offers.find(y=>y.id===id);if(!o||o.status!=='agreed')throw Error('합의된 제안만 계약할 수 있습니다.');
 if(g.day>(o.expires||o.deadline))throw Error(STATUS_LABEL.expired);
 if(o.club===g.teamId)idleOnly(g);
 const d=driverOf(g,o.target),x=dealOf(o.terms),t=teamOf(g,o.club);checkDeal(g,o.club,d,x);
 if((d.team??'FREE')!==o.seller)throw Error(STATUS_LABEL.expired);
 const before=t.budget;executeContract(g,t,d,x);
 const r=completeOffer(g.offers,id,g.day),paid=Math.max(0,before-t.budget);
 const done=r.book.offers.find(y=>y.id===id)!;done.history[done.history.length-1].note=`paid:${Math.round(paid)}`;g.offers=r.book;
 if(x.promise>0)startPromise(g,t.id,d.id,x.promise,x.start==='next'?g.year+1:g.year,x.start==='next'?0:g.round);
 return paid;
}
/** The contract itself (user and AI): money first (it may throw), then seats. */
function executeContract(g:Game,t:Team,d:Driver,x:DriverDeal){
 const user=t.id===g.teamId,sandbox=user&&g.career.sandbox,out=displaced(g,t,d,x),agent=agentFee(x.salary);
 if(!sandbox){const total=x.fee+x.bonus+agent+(out?out.salary*.3:0);if(t.budget<total)throw Error('계약금과 계약 해지 합의금을 지불할 예산이 부족합니다.');}
 if(user)recordMarket(g.office?.board,x.fee+x.bonus+agent+(out?out.salary*.3:0));
 spend(g,t,sandbox?0:x.bonus,d.name,false,'signing');spend(g,t,sandbox?0:agent,d.name,false,'agents');spend(g,t,sandbox?0:x.fee,d.name,false,'playerPurchases');
 const mine=user||d.team===g.teamId;
 if(x.start==='next'){
  if(d.team&&d.team!==t.id&&x.fee>0)receive(g,teamOf(g,d.team),x.fee,'차기 시즌 드라이버 계약 해지 합의금');
  d.nextContract={team:t.id,start:g.year+1,end:g.year+x.years,salary:x.salary,role:x.role};
  if(mine)news(g,`${d.name} 다음 시즌 ${t.short} ${x.role==='race'?'정규':'리저브'} 계약 합의 · ${x.years}년`);return;
 }
 if(d.team&&d.team!==t.id){const old=teamOf(g,d.team);if(x.fee>0)receive(g,old,x.fee,'드라이버 계약 해지 합의금');const seat=old.drivers.indexOf(d.id);
  if(seat>=0){const replacement=g.drivers.find(y=>y.team===old.id&&y.role==='reserve'&&!y.retiredYear&&y.id!==d.id)??generateDriver(g);if(!g.drivers.includes(replacement))g.drivers.push(replacement);recordRaceSeat(g,old,replacement);replacement.team=old.id;replacement.role='race';old.drivers[seat]=replacement.id;if(old.reserve===replacement.id)old.reserve='';}
  else if(old.reserve===d.id)old.reserve='';}
 if(x.role==='reserve'){if(out){spend(g,t,sandbox?0:out.salary*.3,'리저브 계약 종료 합의',false);out.team=null;out.role='free';}t.reserve=d.id;d.role='reserve';}
 else{if(!t.drivers.includes(d.id)){const released=out??driverOf(g,t.drivers[1]);spend(g,t,sandbox?0:released.salary*.3,'기존 정규 계약 종료 합의',false);released.team=null;released.role='free';t.drivers[1]=d.id;}recordRaceSeat(g,t,d);d.role='race';}
 d.team=t.id;d.salary=x.salary;d.contractEnd=g.year+x.years-1;d.nextContract=null;ensureRosters(g);
 if(mine)news(g,`${d.name} ${t.short} ${x.years}년 계약 체결 · 연봉 ${money(x.salary)}`);
}
/** Answer of the current team (stage 'team') or the driver (stage 'driver') for one due offer. Same inputs, same answer. */
export function answerOffer(g:Game,o:Offer):Decision{
 if(o.target.startsWith('staff:'))return staffAnswer(g,o);
 const d=g.drivers.find(y=>y.id===o.target);
 if(!d||d.retiredYear)return {type:'reject',reason:'target-gone'};
 if((d.team??'FREE')!==o.seller)return {type:'reject',reason:'signed-elsewhere'};
 const x=dealOf(o.terms);if(x.start==='next'&&d.nextContract&&d.nextContract.team!==o.club)return {type:'reject',reason:'signed-elsewhere'};
 if(o.club===g.teamId&&g.career.sandbox)return {type:'accept'};
 try{checkDeal(g,o.club,d,x);}catch{return {type:'reject',reason:'rules'};}
 const rivals=openOffers(g.offers,{target:d.id}).filter(y=>y.club!==o.club&&y.id!==o.id);
 // A side that countered stands by its own counter: meeting it is accepted (unless a rival now bids clearly more).
 const lastCounter=[...o.history].reverse().find(h=>h.event==='countered'&&h.stage===o.stage)?.terms;
 if(o.stage==='team'){
  const v=driverValuation(g,d,o.club,x.start),best=rivals.map(y=>({value:y.terms.fee,club:y.club})).sort((a,b)=>b.value-a.value)[0];
  if(lastCounter&&x.fee>=lastCounter.fee&&!(best&&best.value>x.fee*1.02))return {type:'accept'};
  const r=evaluateBid({value:x.fee,ask:v.ask,floor:v.floor,rival:best,round:o.round,maxRounds:OFFER_RULES.maxRounds});
  return r.type==='counter'?{type:'counter',terms:{...o.terms,fee:round10k(r.ask)},reason:r.reason}:r;
 }
 const ask=salaryAsk(g,d,o.club,x.role,x.start),value=wageValue(x),t=teamOf(g,o.club);
 const blocked=d.team!==o.club&&d.pace-t.reputation>30&&value<ask*1.25?'player-unwilling' as const:undefined;
 const best=rivals.filter(y=>y.stage==='driver'||y.status==='agreed').map(y=>({value:wageValue(dealOf(y.terms)),club:y.club})).sort((a,b)=>b.value-a.value)[0];
 if(lastCounter&&!blocked&&value>=wageValue(dealOf(lastCounter))&&!(best&&best.value>value*1.02))return {type:'accept'};
 const r=evaluateBid({value,ask,floor:ask*.92,rival:best,round:o.round,maxRounds:OFFER_RULES.maxRounds,reason:'wage-low',blocked});
 return r.type==='counter'?{type:'counter',terms:{...o.terms,wage:round10k(x.salary+(r.ask-value))},reason:r.reason}:r;
}
function staffAnswer(g:Game,o:Offer):Decision{const p=staffCatalog('racing').find(y=>y.id===o.target.slice(6));if(!p||g.office?.staff.some(s=>s.id===p.id||s.name===p.name))return {type:'reject',reason:'target-gone'};if(o.club===g.teamId&&g.career.sandbox)return {type:'accept'};return p.rating>teamOf(g,o.club).reputation+30?{type:'reject',reason:'player-unwilling'}:{type:'accept'};}
/** Owner-mode appointment as an offer: reserves the signing fee and the first month, answered the next day. */
export function submitStaffOffer(g:Game,id:string){
 const p=staffCatalog('racing').find(y=>y.id===id);if(!p)throw Error('채용 후보를 다시 선택하세요.');if(g.office?.staff.some(s=>s.id===id||s.name===p.name))throw Error('이미 채용된 인물입니다.');
 const sandbox=g.career.sandbox,fee=Math.round(p.salary*.25),due=Math.round(fee+p.salary/12),f=fundsOf(g);
 const {book,offer}=submitOffer(g.offers,{club:g.teamId,target:'staff:'+id,seller:'FREE',day:g.day,terms:{fee:0,wage:p.salary,years:1,bonus:fee},reserve:{budget:0,cash:sandbox?0:due},stages:['person'],available:sandbox?undefined:{budget:Number.MAX_SAFE_INTEGER,cash:f.available}},STAFF_RULES);
 g.offers=book;news(g,`${p.name} · 채용 제안 제출 · 답변 ${offer.deadline}까지 · 예약 ${money(offer.reserve.cash)}`);
}
function completeStaff(g:Game,o:Offer){
 try{const t=teamOf(g),before=t.budget;officeAction(g,{type:'hire',id:o.target.slice(6)});const r=completeOffer(g.offers,o.id,g.day);const done=r.book.offers.find(y=>y.id===o.id)!;done.history[done.history.length-1].note=`paid:${Math.round(Math.max(0,before-t.budget))}`;g.offers=r.book;news(g,`${nameOf(g,o.target)} · 채용 완료`);}
 catch(e){g.offers=closeTarget(g.offers,o.target,g.day,'rules');news(g,`${nameOf(g,o.target)} · 채용 불발 · ${(e as Error).message}`);}
}
/** Daily: close offers whose target moved, answer due offers, let AI teams follow up, expire stale offers. */
export function marketDay(g:Game){
 review43(g);
 if(!g.offers?.offers.length)return;const mine=(o:Offer)=>o.club===g.teamId;
 for(const o of openOffers(g.offers)){if(o.target.startsWith('staff:'))continue;const d=g.drivers.find(y=>y.id===o.target),x=dealOf(o.terms);
  const gone=!d||!!d.retiredYear,moved=!!d&&((d.team??'FREE')!==o.seller||(x.start==='next'&&!!d.nextContract&&d.nextContract.team!==o.club));
  if(gone||moved){const reason=gone?'target-gone' as const:'signed-elsewhere' as const;const before=openOffers(g.offers,{target:o.target}).filter(y=>mine(y));g.offers=closeTarget(g.offers,o.target,g.day,reason,undefined,d?.nextContract?.team??d?.team??undefined);for(const y of before)news(g,`${nameOf(g,y.target)} · ${REASON_LABEL[reason]} · 예약 해제`);}}
 for(const o of dueOffers(g.offers,g.day)){const a=answerOffer(g,o),before=o.stage;g.offers=respondOffer(g.offers,o.id,g.day,a,o.target.startsWith('staff:')?STAFF_RULES:OFFER_RULES).book;const now=g.offers.offers.find(y=>y.id===o.id)!;
  if(!mine(o))continue;const n=nameOf(g,o.target);
  if(now.status==='agreed')news(g,o.target.startsWith('staff:')?`${n} · 채용 수락`:`${n} · 모든 조건 합의 · ${now.expires}까지 계약 서명`);
  else if(now.status==='countered')news(g,`${n} · ${before==='team'?'현 소속 팀':'드라이버'} 역제안 · ${now.counter?money(before==='team'?now.counter.fee:now.counter.wage):''}`);
  else if(now.status==='rejected')news(g,`${n} · 거절 · ${REASON_LABEL[now.reason!]}`);
  else news(g,`${n} · 현 소속 팀 합의 · 드라이버 답변 ${now.deadline}까지`);}
 for(const o of openOffers(g.offers)){if(mine(o)){if(o.status==='agreed'&&o.target.startsWith('staff:'))completeStaff(g,o);continue;}aiFollowUp(g,o);}
 runMandates(g);
 const ex=expireOffers(g.offers,g.day,OFFER_RULES);g.offers=ex.book;for(const o of ex.expired)if(mine(o))news(g,`${nameOf(g,o.target)} · ${STATUS_LABEL.expired} · 예약 해제`);
}
/** Season change: offers belong to the season they were made in; every open one closes (reservation released). */
export function closeSeasonOffers(g:Game){for(const o of openOffers(g.offers)){const r=closeTarget(g.offers,o.target,g.day,'window-closed');if(o.club===g.teamId)news(g,`${nameOf(g,o.target)} · ${REASON_LABEL['window-closed']} · 예약 해제`);g.offers=r;}g.offers=g.offers?expireOffers(g.offers,g.day,OFFER_RULES).book:g.offers;}

// ---------- AI-01: computer-run teams ----------
function goalOf(g:Game,t:Team):PlanClub['goal']{const rank=teamRanking(g).findIndex(x=>x.id===t.id)+1,last=g.career.history.find(h=>h.year===g.year-1);void last;if(t.budget<25e6)return 'survive';return rank<=2?'title':rank<=5?'contend':rank<=8?'mid':t.reputation<70?'develop':'survive';}
export function planClub(g:Game,t:Team):PlanClub{
 const own=g.drivers.filter(d=>(d.team===t.id&&!d.retiredYear)||d.nextContract?.team===t.id);
 const players=own.map(d=>({id:d.id,role:(d.nextContract?.team===t.id?d.nextContract.role:d.role)==='reserve'?'reserve':'race',age:d.age,ability:currentAbility(d),potential:d.potential,wage:(d.nextContract?.team===t.id?d.nextContract.salary:d.salary)/52,contractEnd:`${d.nextContract?.team===t.id?d.nextContract.end:d.contractEnd}-12-31`,peakEnd:PEAK[1],value:marketBase(d)}));
 const race=players.filter(p=>p.role==='race'),level=race.length?race.reduce((a,p)=>a+p.ability,0)/race.length:60;
 return {id:t.id,level,cash:fundsOf(g,t.id).available,income:(100+t.reputation)*1e6*1.3/52,wages:players.reduce((a,p)=>a+p.wage,0),goal:goalOf(g,t),roles:{race:2,reserve:1},players};
}
export const aiPlan=(g:Game,id:string)=>g.aiPlans?.[id];
/** Weekly (Mondays) for every computer-run team: refresh the plan once a season, renew who the plan keeps, then look for
 * a race driver for next season when a seat opens or the plan asks for quality. One open offer per team at a time. */
export function aiMarketWeek(g:Game){
 const month=Number(g.day.slice(5,7));if(month<6)return;g.aiPlans??={};
 for(const t of g.teams){if(t.id===g.teamId)continue;
  const old=g.aiPlans[t.id];if(planStale(old,g.day)||old!.made.slice(0,4)!==String(g.year))g.aiPlans[t.id]=makePlan(planClub(g,t),g.day,g.year,3);const plan=g.aiPlans[t.id];
  if(openOffers(g.offers,{club:t.id}).length)continue;
  const next=g.drivers.filter(d=>!d.retiredYear&&((d.team===t.id&&d.contractEnd>=g.year+1&&!d.nextContract)||d.nextContract?.team===t.id));
  const seats=(role:'race'|'reserve')=>next.filter(d=>(d.nextContract?.team===t.id?d.nextContract.role:d.role)===role).length;
  // 1. renewals the plan wants (drivers whose contract ends this season)
  const renew=plan.renew.map(id=>g.drivers.find(d=>d.id===id)).find(d=>d&&d.team===t.id&&d.contractEnd<=g.year&&!d.nextContract&&!d.retiredYear&&d.superLicence);
  if(renew&&seats(renew.role==='reserve'?'reserve':'race')<(renew.role==='reserve'?1:2)){const role=renew.role==='reserve'?'reserve':'race',salary=salaryAsk(g,renew,t.id,role,'next');try{submitDriverOffer(g,t.id,renew.id,{salary,years:renew.age>=31?1:2,start:'next',role,fee:0,bonus:signingBonus(salary),promise:0});continue;}catch{/* does not fit: look elsewhere */}}
  if(month<7)continue;
  const free=2-seats('race'),weakest=Math.min(...next.filter(d=>(d.nextContract?.team===t.id?d.nextContract.role:d.role)==='race').map(currentAbility),99);
  if(free<=0&&!plan.needs.some(n=>n.role==='race'&&n.why==='quality'))continue;
  // AI scouting with the same observation function: two public-profile candidates a week (results, salary scale)
  const pool=g.drivers.filter(d=>!d.retiredYear&&d.superLicence&&d.age>=18&&d.team!==t.id&&!d.nextContract&&selectionHealthy(g,d));
  for(const d of [...pool].sort((a,b)=>b.career.points-a.career.points||b.salary-a.salary).filter(d=>!driverKnown(g,t.id,d).current).slice(0,2))aiObserve(g,t.id,d);
  let best:{d:Driver;deal:DriverDeal;score:number}|undefined;
  for(const d of pool){const k=driverKnown(g,t.id,d);if(k.current===undefined)continue;const pace=estimatedPace(k,d);
   if(free<=0&&k.current<weakest+3)continue;
   const salary=salaryAsk(g,d,t.id,'race','next',pace),fee=overlapYears(g,d,t.id,'next')>0?driverValuation(g,d,t.id,'next',pace).ask:0;
   const score=planFit(plan,{role:'race',age:d.age,ability:k.current,potential:k.potential??k.current,wage:salary/52,fee});
   if(score>(best?.score??-Infinity))best={d,deal:{salary,years:d.age<=26?3:2,start:'next',role:'race',fee,bonus:signingBonus(salary),promise:0},score};}
  if(best)try{submitDriverOffer(g,t.id,best.d.id,best.deal);}catch{/* the reservation does not fit this week */}
 }
}
/** AI follow-up on its own offers: sign what is agreed, accept a counter that fits the plan, otherwise withdraw. */
function aiFollowUp(g:Game,o:Offer){
 if(o.target.startsWith('staff:'))return;
 try{
  if(o.status==='agreed'){signDriverOffer(g,o.id);return;}
  if(o.status==='countered'&&o.counter){const plan=g.aiPlans?.[o.club],x=dealOf(o.counter);
   if(!plan||x.fee>plan.transferBudget||x.salary/52>Math.max(plan.wageRoom,1)*1.2)throw Error('plan');reviseDriverOffer(g,o.id,x);}
 }catch{if(isOpen(g.offers!.offers.find(y=>y.id===o.id)!))g.offers=withdrawOffer(g.offers,o.id,g.day).book;}
}
/** MK-04 + SC-02 for the offer screen: the user's estimate of both asks from what is known about the driver. */
export function offerPreview(g:Game,d:Driver,x:DriverDeal){
 const k=driverKnown(g,g.teamId,d),pace=estimatedPace(k,d),spread=k.source==='none'?6:0,lowPace=(k.attrs?.pace?.[0]??pace)-spread,highPace=(k.attrs?.pace?.[1]??pace)+spread;
 const v=driverValuation(g,d,g.teamId,x.start,pace),teamStage=needsTeamStage(g,d,g.teamId,x.start);
 const salary:[number,number]=[salaryAsk(g,d,g.teamId,x.role,x.start,lowPace),salaryAsk(g,d,g.teamId,x.role,x.start,highPace)];
 const fee:[number,number]|undefined=teamStage?[driverValuation(g,d,g.teamId,x.start,lowPace).ask,driverValuation(g,d,g.teamId,x.start,highPace).ask]:undefined;
 return {known:k,estimate:k.source!=='true',teamStage,valuation:v,fee,salary,due:cashDue(g,g.teamId,d,x),funds:fundsOf(g),offer:offerFor(g.offers,g.teamId,d.id)};
}
export const myOffers=(g:Game)=>(g.offers?.offers||[]).filter(o=>o.club===g.teamId).sort((a,b)=>Number(isOpen(b))-Number(isOpen(a))||b.created.localeCompare(a.created));
export {nameOf as offerTargetName};

// Only a manager can opt in. Read every outstanding reservation again after each signature.
export function runMandates(g:Game):Game{
 if(!g.delegation?.rules||g.career?.mode!=='manager')return g;
 const club=g.teamId;if(!club)return g;
 const current=()=>(g.offers?.offers||[]).filter(o=>o.club===club&&['pending','countered','agreed'].includes(o.status));
 for(const item of current()){
  const o=current().find(v=>v.id===item.id&&v.target===item.target&&v.status==='agreed');
  if(!o||o.target.startsWith('staff:'))continue;
  const move=o.seller!=='FREE'&&o.seller!==club,task=move?'move':o.seller===club&&g.delegation.rules.renew?'renew':'sign';
  if(!g.delegation?.rules?.[task])continue;
  const p=g.drivers.find(p=>p.id===o.target);if(!p)continue;
  const other=current().filter(y=>y!==o).reduce((a,y)=>a+y.reserve.cash,0);
  const due=cashDue(g,club,p,dealOf(o.terms)),cash=g.teams.find(t=>t.id===club)?.budget??-1,years=o.terms.years,wage=o.terms.wage;
  const x={id:o.id,date:g.day,until:o.expires||o.deadline,person:p.name,cash,due,other,wage,old:p.salary,years,total:due+wage*years,eligible:healthAvailable(g,p)&&(p.team??'FREE')===o.seller};
  const decision=evaluate(g.delegation,task,x);
  if(decision!=='auto'){recordDecision(g.delegation,task,x,decision);continue;}
  try{signDriverOffer(g,o.id);
   recordDecision(g.delegation!,task,x,'auto');
  }catch{recordDecision(g.delegation!,task,x,'rules');}
 }
 return g;
}


type Candidate43={x:Parameters<typeof check43>[2];execute:()=>unknown;result:string};
function pool43(g:Game,r:Rule):Candidate43[]{
 const a=g as any,club:string=a.teamId||a.club,date:string=typeof a.day==='number'?new Date(Date.UTC(a.year,0,1+a.day)).toISOString().slice(0,10):a.day;
 if((a.career?.mode??a.mode)!=='manager'||!club||a.match||a.weekend&&a.weekend.stage!=='complete')return [];
 const budget=a.teams?.find((x:any)=>x.id===club)?.budget??-1;
 const held:any[]=[...(a.offers?.offers||[]),...(a.offerBook?.offers||[]),...(a.faOffers?.offers||[]),...(a.tradeTalks?.book?.offers||[]),...(a.offers?.list||[])].filter(o=>(o.club||o.buyer||club)===club&&['pending','countered','agreed'].includes(o.status));
 const other=held.reduce((n,o)=>n+(o.reserve?.cash??o.fee??0),0),plans:Candidate43[]=[];
 const years=Math.max(1,Math.min(r.years||2,r.agent==='director'?1:2));
 const soon=(end:string,days=90)=>end>=date&&Date.parse(end)-Date.parse(date)<=days*86400000;
 function add(p:any,until:string,wage:number,years:number,due:number,cash:number,total:number,execute:()=>unknown,result:string){
  if(held.some(o=>(o.target||o.player)===p.id)||!healthAvailable(g,p))return;
  const id=['renew',club,p.id,until,wage,years,r.agent].join(':');
  if(a.delegation.decisions?.some((v:any)=>v.id===id&&(v.reason==='declined'||v.reason==='sent')))return;
  plans.push({x:{id,date,until,person:p.handle||p.name,wage,years,due,cash,total,other,old:p.wage??p.salary,eligible:true},execute,result});
 }
 const end=g.year+'-12-31';
 for(const p of g.drivers){
  if(p.team!==club||p.role==='free'||p.nextContract||p.retiredYear||p.contractEnd!==g.year||!soon(end,150))continue;
  const wage=salaryAsk(g,p,club,p.role,'next'),x:DriverDeal={role:p.role,start:'next',salary:wage,years,fee:0,bonus:0,promise:0};
  const fee=cashDue(g,club,p,x);
  add(p,end,wage,years,fee,budget,fee+wage*years,()=>submitDriverOffer(g,club,p.id,x),'sent');
 }
 return plans.sort((a,b)=>a.x.until.localeCompare(b.x.until)||a.x.total-b.x.total);
}
export function pending43(value:unknown){
 const g=value as Game,r=g.delegation?.rules?.renew;
 return r?.mode==='approve'?pool43(g,r).slice(0,12).map(p=>p.x):[];
}
export function review43(g:Game,response?:{id:string;allow:boolean}){
 const d=g.delegation,r=d?.rules?.renew;
 if(!r||!d||r.mode==='manual'||(response?r.mode!=='approve':r.mode!=='auto'))return;
 for(const {x,execute,result} of pool43(g,r)){
  if(response&&response.id!==x.id)continue;
  const reason=check43(d,'renew',x);
  if(response&&!response.allow){log43(d,'renew',x,'declined');return}
  if(reason!=='auto'&&!(response&&reason==='approve'&&x.cash-x.due-x.other>=d.cashFloor)){
   log43(d,'renew',x,reason==='approve'?'funds':reason);continue;
  }
  try{execute();log43(g.delegation!,'renew',x,result);return}
  catch{log43(d,'renew',x,'rules')}
 }
}

