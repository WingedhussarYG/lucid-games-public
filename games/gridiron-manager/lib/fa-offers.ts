// Backlog MK-01 (offer states and reserved budget) and MK-02 (staged negotiation, competing offers) for AGL free agents,
// on the shared offer ledger (lib/offer-ledger.ts, copied from scratch/shared-sports). Football has no transfer fee, so an
// offer has one stage, 'player' (personal terms). While an offer is open it reserves its signing bonus in cash and its
// first-year cap charge in cap room; nothing is spent until the user signs an agreed offer.
// The player answers on the deadline: accept, counter with the salary he wants, or sign with a computer club whose
// interest is better (the computer club signs under the same cap and cash rules as the user).
import {z} from 'zod';
import type {Game,Player} from './football-types';
import {hash,money,news,teamOf} from './football-common';
import {capBreakdown,capLimit,startContract} from './football-cap';
import {ensureRosterRoom,signFreeAgent} from './football-career';
const hasRoom=(g:Game,t:Game['teams'][number])=>{try{ensureRosterRoom(g,t);return true;}catch{return false;}};
import {recordCash} from './accounting';
import {addPromise,promiseValue} from './promises';
import {DEFAULT_OFFER_RULES,closeTarget,completeOffer,dueOffers,evaluateBid,expireOffers,isOpen,offerFor,openOffers,reservedTotals,respondOffer,reviseOffer,submitOffer,withdrawOffer,type Offer,type OfferBook,type OfferTerms} from './offer-ledger';
export {STATUS_LABEL,isOpen,type Offer} from './offer-ledger';
import {REASON_LABEL as SHARED_REASONS} from './offer-ledger';
/** Football pays a yearly salary, not a weekly wage. */
export const REASON_LABEL={...SHARED_REASONS,'wage-low':'선수가 원하는 연봉에 못 미칩니다.'};

const terms=z.object({fee:z.number().finite().min(0),wage:z.number().finite().min(0),years:z.number().finite().min(0),bonus:z.number().finite().min(0),extra:z.record(z.number().finite().min(0).max(1e13)).optional()});
const event=z.object({day:z.string().max(10),stage:z.string().max(20),event:z.string().max(20),terms:terms.optional(),reason:z.string().max(40).optional(),note:z.string().max(150).optional()});
export const offerBookSchema=z.object({v:z.literal(1),seq:z.number().int().min(0),offers:z.array(z.object({id:z.string().max(200),target:z.string().max(150),seller:z.string().max(150),club:z.string().max(150),created:z.string().max(10),stages:z.array(z.string().max(20)).max(4),stage:z.string().max(20),round:z.number().int().min(0).max(20),status:z.enum(['pending','countered','agreed','completed','rejected','withdrawn','expired']),deadline:z.string().max(10),expires:z.string().max(10).optional(),terms,counter:terms.optional(),reserve:z.object({budget:z.number().finite().min(0),cash:z.number().finite().min(0)}),reason:z.string().max(40).optional(),rival:z.string().max(150).optional(),history:z.array(event).max(40)})).max(300)});

export const MIN_SALARY=900000;
const STAGES=['player'];
/** What the player asks: his salary (the league minimum at least) and the standard 30% signing bonus over two years. */
export function askTerms(p:Player):OfferTerms{const wage=Math.max(MIN_SALARY,p.salary);return {fee:0,wage,years:2,bonus:Math.round(wage*.3)};}
/** Yearly worth of a deal to the player: salary plus the bonus spread over the years. */
// HR-01: a role promise in the terms (extra.promise 1 = rotation, 2 = starter) is worth something to the player.
const worth=(t:OfferTerms)=>(t.wage+t.bonus/Math.max(1,t.years))*(1+promiseValue(t.extra?.promise));
/** Cap charge in the first league year: salary plus the prorated bonus. */
const capCharge=(t:OfferTerms)=>t.wage+t.bonus/Math.max(1,t.years);
const reserveOf=(t:OfferTerms)=>({budget:Math.round(capCharge(t)),cash:Math.round(t.bonus)});
/** Cash and cap room left after the club's open offers. */
export function available(g:Game,club=g.teamId,except?:string){
 // Open trade talks (trade-talks.ts) hold cap room too; both books are subtracted so nothing is promised twice.
 const t=teamOf(g,club),r=reservedTotals(g.faOffers,club,except),cap=capBreakdown(g,club),trades=reservedTotals(g.tradeTalks?.book,club).budget;
 return g.career.sandbox&&club===g.teamId?{budget:Infinity,cash:Infinity,reserved:r}:{budget:Math.max(0,cap.limit-cap.total-r.budget-trades),cash:Math.max(0,t.budget-r.cash),reserved:r};
}
function checkTerms(t:OfferTerms){if(!Number.isSafeInteger(t.wage)||!Number.isSafeInteger(t.bonus)||!Number.isInteger(t.years)||t.years<1||t.years>4)throw Error('계약 기간은 1~4년입니다.');if(t.wage<MIN_SALARY)throw Error('연봉은 리그 최저 연봉 이상이어야 합니다.');if(t.bonus<0||t.bonus>t.wage*t.years)throw Error('계약금을 확인하세요.');}
function userClub(g:Game){if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(g.career.mode==='owner')throw Error('구단 운영 모드에서는 선수 영입을 감독과 스카우트진에 맡기세요.');if(!g.career.job||g.career.job!==g.teamId)throw Error('먼저 팀에 부임하세요.');const t=teamOf(g);if(t.league!=='AGL')throw Error('AGL 자유계약 선수만 선택하세요.');return t;}
export function submitFaOffer(g:Game,playerId:string,t?:OfferTerms):Game{
 const team=userClub(g),p=g.players.find(x=>x.id===playerId);if(!p||p.team!=='FA')throw Error('AGL 자유계약 선수만 선택하세요.');
 const offer={...(t||askTerms(p)),fee:0};checkTerms(offer);
 g.faOffers=submitOffer(g.faOffers,{club:team.id,target:p.id,seller:'FA',day:g.day,terms:offer,reserve:reserveOf(offer),stages:STAGES,available:available(g)}).book;
 return g;
}
export function reviseFaOffer(g:Game,id:string,t:OfferTerms):Game{userClub(g);const original=g.faOffers?.offers.find(x=>x.id===id&&x.club===g.teamId);
 if(!original||!g.players.some(x=>x.id===original.target&&x.team==='FA'))throw Error('제안을 찾을 수 없습니다.');
 const offer={...t,fee:0};checkTerms(offer);g.faOffers=reviseOffer(g.faOffers,id,g.day,offer,reserveOf(offer),available(g,g.teamId,id)).book;return g;}
export function withdrawFaOffer(g:Game,id:string):Game{userClub(g);if(!g.faOffers?.offers.some(x=>x.id===id&&x.club===g.teamId))throw Error('제안을 찾을 수 없습니다.');g.faOffers=withdrawOffer(g.faOffers,id,g.day).book;return g;}
/** Sign an agreed offer: the reservation is released and the bonus is paid in the same update. */
export function signFaOffer(g:Game,id:string):Game{
 userClub(g);const o=(g.faOffers?.offers||[]).find(x=>x.id===id);if(!o||o.club!==g.teamId||o.status!=='agreed')throw Error('합의된 제안만 계약할 수 있습니다.');
 const completed=completeOffer(g.faOffers,id,g.day).book;
 // A failed signing throws before anything changes, and the caller discards the draft: the offer stays agreed.
 signFreeAgent(g,o.target,o.terms.years,{salary:o.terms.wage,bonus:o.terms.bonus});
 const promised=o.terms.extra?.promise,signed=g.players.find(p=>p.id===o.target);if(signed&&promised)addPromise(g,signed,promised===2?'starter':'rotation','fa');
 g.faOffers=completed;return g;
}
/** Computer clubs at the same cap and cash rules: the best one that needs the position and can afford the ask. */
function rivalFor(g:Game,p:Player,o:Offer){
 const ask=askTerms(p),seed=hash(p.id+o.created+o.round);
 // Interest grows with quality; a fringe player rarely draws a competing bid.
 if(seed%100>=Math.max(0,Math.min(75,(p.rating-55)*3)))return;
 const clubs=g.teams.filter(t=>t.league==='AGL'&&t.id!==g.teamId).map(t=>{const own=g.players.filter(x=>x.team===t.id&&x.pos===p.pos&&x.status==='active');const best=Math.max(0,...own.map(x=>x.rating));
  const room=capLimit(g,t.id)-capBreakdown(g,t.id).total-reservedTotals(g.faOffers,t.id).budget;return {t,need:p.rating-best,room};})
  .filter(c=>c.need>0&&c.room>=capCharge(ask)&&c.t.budget>=ask.bonus&&hasRoom(g,c.t)).sort((a,b)=>b.need-a.need||a.t.id.localeCompare(b.t.id));
 const c=clubs[0];if(!c)return;return {club:c.t.id,value:worth(ask)*(1+(seed>>>8)%10/100)};
}
function aiSign(g:Game,club:string,p:Player){const t=teamOf(g,club),ask=askTerms(p);t.budget-=ask.bonus;recordCash(g,-ask.bonus,'signing',p.name,true,club);p.team=club;p.salary=ask.wage;p.status='active';startContract(g,p,ask.years,ask.bonus);p.guarantee=ask.wage*.5;news(g,`${t.short}: ${p.name} FA 계약 · ${ask.years}년 (다른 구단과의 경쟁)`);}
/** Daily: answer due offers, close offers whose player is gone, expire the rest. Called from the calendar. */
export function processFaOffers(g:Game){
 if(!g.faOffers?.offers.length)return;
 for(const o of openOffers(g.faOffers)){const p=g.players.find(x=>x.id===o.target);if(!p||p.team!=='FA')g.faOffers=closeTarget(g.faOffers,o.target,g.day,p&&p.team!=='FA'?'signed-elsewhere':'target-gone',undefined,p?.team);}
 for(const o of dueOffers(g.faOffers,g.day)){
  const p=g.players.find(x=>x.id===o.target)!,ask=askTerms(p),rival=rivalFor(g,p,o);
  const v=evaluateBid({value:worth(o.terms),ask:worth(ask),round:o.round,rival,reason:'wage-low'});
  if(v.type==='reject'&&v.reason==='rival-better'&&rival){g.faOffers=respondOffer(g.faOffers,o.id,g.day,{type:'reject',reason:'rival-better',rival:rival.club}).book;aiSign(g,rival.club,p);g.faOffers=closeTarget(g.faOffers,p.id,g.day,'signed-elsewhere',undefined,rival.club);news(g,`${p.name} 측이 다른 구단의 조건을 택했습니다.`);continue;}
  if(v.type==='counter'){const extra=v.ask-worth(o.terms),counter={...o.terms,wage:Math.round(o.terms.wage+extra)};g.faOffers=respondOffer(g.faOffers,o.id,g.day,{type:'counter',terms:counter,reason:v.reason}).book;news(g,`${p.name} 측 역제안 · 연봉 ${money(counter.wage)} 요구`);continue;}
  g.faOffers=respondOffer(g.faOffers,o.id,g.day,v.type==='accept'?{type:'accept'}:{type:'reject',reason:v.reason}).book;
  news(g,v.type==='accept'?`${p.name} 측이 제안을 받아들였습니다. ${DEFAULT_OFFER_RULES.completeDays}일 안에 서명하세요.`:`${p.name} 측이 제안을 거절했습니다.`);
 }
 g.faOffers=expireOffers(g.faOffers,g.day).book;
}
export const myOffers=(g:Game)=>(g.faOffers?.offers||[]).filter(o=>o.club===g.teamId).slice().sort((a,b)=>Number(isOpen(b))-Number(isOpen(a))||b.created.localeCompare(a.created));
export const openOfferFor=(g:Game,player:string)=>offerFor(g.faOffers,g.teamId,player);
/** A free agent answered one of the user's offers today: "to the next event" stops here so the answer is not missed. */
export const answeredToday=(g:Game)=>myOffers(g).some(o=>(o.status==='countered'||o.status==='agreed')&&o.history.at(-1)?.day===g.day);
