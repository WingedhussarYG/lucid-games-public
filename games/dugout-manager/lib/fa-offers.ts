import {expireClaims,feeFor} from './fa-rights';
// Backlog MK-01 (offer states + reserved budget) and the free-agent part of MK-02 (staged answer, counter, competing
// signings) for Dugout, on the shared offer ledger (scratch/shared-sports/offer-ledger.ts, copied as lib/offer-ledger.ts).
// A free-agent contract is no longer signed on the spot: the club sends an offer, the player answers within three days
// (accept, counter with the salary he wants, or reject with a reason), and an agreed offer must be signed within seven
// days. While an offer is open its first-year cost (salary + agent fee) is reserved: other spending sees only the
// budget left after reservations, and closing the offer (signed, rejected, withdrawn, expired) releases it.
// Trades and postings keep their own immediate flow; they only respect the reservation.
import {z} from 'zod';
import type {Game,Player,Team} from './baseball-types';
import type {ContractKind} from './contract-types';
import {money} from './rules';
import {configureSignedContract} from './contracts';
import {submitOffer,reviseOffer,respondOffer,withdrawOffer,closeTarget,expireOffers,dueOffers,evaluateBid,reservedTotals,openOffers,offerFor,STATUS_LABEL,type Offer,type OfferBook,type OfferReason} from './offer-ledger';
export {STATUS_LABEL,isOpen,type Offer} from './offer-ledger';

export const FA_KINDS:ContractKind[]=['major','minor','standard','development'];
/** The salary a free agent asks for (the old minimum for an immediate signing). */
export const faAsk=(p:Player)=>Math.max(45000,Math.round(p.salary*.9));
/** First-year cash of a contract: salary plus the 4% agent fee on the guarantee. */
export const faCost=(salary:number,years:number)=>salary+salary*years*.04;
/** Reason texts for the baseball market (the shared labels talk about weekly wages and transfer windows). */
export const FA_REASON:Partial<Record<OfferReason,string>>={'wage-low':'선수가 원하는 연봉에 못 미칩니다.','signed-elsewhere':'선수가 다른 구단과 계약했습니다.','target-gone':'선수가 더 이상 자유계약 선수가 아닙니다.','no-rounds':'협상 횟수를 모두 썼습니다.','deadline':'기한이 지났습니다.','user':'직접 철회했습니다.','budget':'예약 후 남은 예산이 부족합니다.','rules':'등록·재정 규정을 충족하지 못합니다.'};
export const reasonText=(r?:OfferReason)=>r?FA_REASON[r]||'':'';
const n=z.number().finite().min(0).max(1e13),s=z.string().max(140);
const terms=z.object({fee:n,wage:n,years:n,bonus:n,extra:z.record(z.string().max(20),n).optional()});
const reason=z.enum(['below-ask','wage-low','rival-better','no-rounds','squad-thin','window-closed','signed-elsewhere','budget','player-unwilling','target-gone','deadline','user','rules']);
export const offerBookSchema=z.object({v:z.literal(1),seq:z.number().int().min(0),offers:z.array(z.object({id:s,target:s,seller:s,club:s,created:s,stages:z.array(s).max(4),stage:s,round:z.number().int().min(0).max(20),status:z.enum(['pending','countered','agreed','completed','rejected','withdrawn','expired']),deadline:s,expires:s.optional(),terms,counter:terms.optional(),reserve:z.object({budget:n,cash:n}),reason:reason.optional(),rival:s.optional(),history:z.array(z.object({day:s,stage:s,event:z.enum(['submitted','revised','accepted','countered','rejected','agreed','completed','withdrawn','expired']),terms:terms.optional(),reason:reason.optional(),note:s.optional()})).max(30)})).max(120)});

const userClub=(g:Game):Team=>{if(g.match)throw Error('경기가 끝난 뒤 협상하세요.');const t=g.career.clubJob?g.teams.find(t=>t.id===g.career.clubJob):undefined;if(!t||t.league==='NAT')throw Error('클럽에 부임한 후 협상하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독·스카우트진의 영입 업무입니다.');return t;};
/** Money the club can still commit: the balance minus open offer reservations (except `except`). Sandbox: unlimited. */
export function freeBudget(g:Game,t:Team,except?:string){return g.career.sandbox?Number.MAX_SAFE_INTEGER:t.budget-reservedTotals(g.offerBook,t.id,except).cash;}
export const reserved=(g:Game,team=g.career.clubJob||'')=>reservedTotals(g.offerBook,team).cash;
export const clubOffers=(g:Game,team=g.career.clubJob||'')=>(g.offerBook?.offers||[]).filter(o=>o.club===team&&o.seller==='FA').sort((a,b)=>b.created.localeCompare(a.created)||b.id.localeCompare(a.id));
export const openFor=(g:Game,player:string)=>g.career.clubJob?offerFor(g.offerBook,g.career.clubJob,player):undefined;
export const offerKind=(o:Offer):ContractKind=>FA_KINDS[o.terms.extra?.kind??0]||'major';
function checkTerms(t:Team,salary:number,years:number,kind:ContractKind){
 if(!Number.isInteger(years)||years<1||years>8||!Number.isFinite(salary)||salary<45000)throw Error('연봉과 1~8년 계약 기간을 확인하세요.');
 if(!(t.league==='GLB'?['major','minor']:['standard','development']).includes(kind))throw Error('계약 유형을 확인하세요.');
 if(kind==='major'&&salary<780000)throw Error('GLB 메이저 계약 최저 연봉은 $780,000입니다.');
}
export function offerFreeAgent(g:Game,id:string,salary:number,years:number,kind?:ContractKind):Game{
 const t=userClub(g),p=g.players.find(p=>p.id===id&&p.team==='FA');if(!p)throw Error('현재 자유계약 선수가 아닙니다.');
 const chosen=kind||(t.league==='GLB'?'major':'standard');checkTerms(t,salary,years,chosen);
 // registration rules (roster space, signing freezes, league contract types) are checked now, on a copy, so the user
 // does not negotiate a contract that could never be registered
 {const copy=structuredClone(g),ct=copy.teams.find(x=>x.id===t.id)!,cp=copy.players.find(x=>x.id===p.id)!;configureSignedContract(copy,cp,ct,chosen);}
 const cost=faCost(salary,years)+feeFor(g,id,t),free=freeBudget(g,t);if(cost>free)throw Error(`예약 후 남은 예산이 부족합니다. 사용 가능 ${money(Math.max(0,free))}`);
 const r=submitOffer(g.offerBook,{club:t.id,target:p.id,seller:'FA',day:g.day,stages:['player'],terms:{fee:0,wage:salary,years,bonus:0,extra:{kind:FA_KINDS.indexOf(chosen)}},reserve:{budget:0,cash:g.career.sandbox?0:cost}});
 g.offerBook=r.book;return g;
}
/** New terms for a pending or countered offer (one round each, capped by the ledger). */
export function reviseFreeAgent(g:Game,offerId:string,salary:number,years:number):Game{
 const t=userClub(g),o=g.offerBook?.offers.find(o=>o.id===offerId&&o.club===t.id);if(!o)throw Error('제안을 찾을 수 없습니다.');
 checkTerms(t,salary,years,offerKind(o));const cost=faCost(salary,years)+feeFor(g,o.target,t),free=freeBudget(g,t,o.id);if(!g.career.sandbox&&cost>free)throw Error(`예약 후 남은 예산이 부족합니다. 사용 가능 ${money(Math.max(0,free))}`);
 g.offerBook=reviseOffer(g.offerBook,o.id,g.day,{...o.terms,wage:salary,years},{budget:0,cash:g.career.sandbox?0:cost}).book;return g;
}
export function withdrawFreeAgent(g:Game,offerId:string):Game{const t=userClub(g);if(!g.offerBook?.offers.some(o=>o.id===offerId&&o.club===t.id))throw Error('제안을 찾을 수 없습니다.');g.offerBook=withdrawOffer(g.offerBook,offerId,g.day).book;return g;}
/** Daily: offers for players who are no longer free agents close, due answers are given, overdue offers expire. */
export function processFreeAgentOffers(g:Game){
 expireClaims(g);
 if(!g.offerBook?.offers.length)return g;let book:OfferBook=g.offerBook;const club=g.career.clubJob;
 for(const o of openOffers(book).filter(o=>o.seller==='FA')){const p=g.players.find(p=>p.id===o.target);if(!p||p.team!=='FA'){book=closeTarget(book,o.target,g.day,p&&p.team!=='FA'?'signed-elsewhere':'target-gone',undefined,p?.team);
  if(o.club===club)g.news.unshift({date:g.day,text:`FA 제안 종료 · ${p?.name||o.target} · ${reasonText(p&&p.team!=='FA'?'signed-elsewhere':'target-gone')}`});}}
 for(const o of dueOffers(book,g.day).filter(o=>o.seller==='FA')){const p=g.players.find(p=>p.id===o.target);if(!p)continue;const ask=faAsk(p);
  // meeting the salary the player asked for in his last counter settles it
  const asked=[...o.history].reverse().find(h=>h.event==='countered')?.terms?.wage;
  const v=asked!==undefined&&o.terms.wage>=asked?{type:'accept' as const}:evaluateBid({value:o.terms.wage,ask,round:o.round,reason:'wage-low'});
  book=respondOffer(book,o.id,g.day,v.type==='accept'?{type:'accept'}:v.type==='counter'?{type:'counter',terms:{...o.terms,wage:v.ask},reason:v.reason}:{type:'reject',reason:v.reason,rival:v.rival}).book;
  if(o.club===club)g.news.unshift({date:g.day,text:v.type==='accept'?`FA 제안 합의 · ${p.name} · 7일 안에 서명하세요`:v.type==='counter'?`FA 역제안 · ${p.name} · 연봉 ${money(v.ask)} 요구`:`FA 제안 거절 · ${p.name} · ${reasonText(v.reason)}`});}
 const e=expireOffers(book,g.day);book=e.book;for(const o of e.expired)if(o.club===club)g.news.unshift({date:g.day,text:`${o.seller==='FA'?'FA 제안 만료':'협상 기한 만료'} · ${g.players.find(p=>p.id===o.target)?.name||o.target}`});
 g.offerBook=book;g.news=g.news.slice(0,300);return g;
}
