import {renewContract as extend43} from './transfers';
import {contractWage as wage43} from './football-career-market';
import {evaluate as check43,record as log43,type Rule} from './mandate';
import {evaluate,record as recordDecision} from './mandate';
import {healthAvailable} from './health-adapter';
// Backlog MK-01 / MK-02 (football adapter of the shared offer-ledger).
// A user offer is no longer signed on the spot: it is submitted, reserves its guaranteed budget and cash, and is
// answered on a later day — first by the selling club (fee, stage 'club'), then by the player (wage, stage 'player').
// Free agents skip the club stage. Each answer is accept / counter (with the asked amount) / reject (with a reason).
// Rival clubs' bids for the same player (ai-market rivalBids) compete: a clearly better rival bid wins the player.
// Once both stages agree the user signs within 7 days; signing runs negotiateTransfer with the agreed deal, so the
// money taken is exactly the previewed quote and the reservation is released in the same state update.
// The delegated/owner path (career.ts) still signs directly but sees the same reservations through availableFunds().
import {submitOffer,respondOffer,reviseOffer,withdrawOffer,completeOffer,expireOffers,dueOffers,closeTarget,reservedTotals,evaluateBid,offerFor,isOpen,
 REASON_LABEL,STATUS_LABEL,DEFAULT_OFFER_RULES,type Offer,type OfferBook,type OfferTerms} from './offer-ledger';
import {negotiateTransfer,quoteDeal,type Deal} from './transfers';
import {rivalBids} from './ai-market';
import {contractWage} from './football-career-market';
import {askingPrice} from './market-value';
import {windowOpen} from './competition-rules';
import {money,notify,myTeam,type Game,type Player} from './game';
export {REASON_LABEL,STATUS_LABEL,reservedTotals,isOpen};
export type {Offer,OfferBook};

const managing=(g:Game)=>g.career?.mode!=='owner'&&g.career?.clubJob!==null;
const termsOf=(d:Deal):OfferTerms=>({fee:d.fee,wage:d.wage,years:d.years,bonus:d.signing,extra:{months:d.months,upfront:d.upfront,agentRate:d.agentRate,appearance:d.appearance,appearanceTarget:d.appearanceTarget,goal:d.goal,goalTarget:d.goalTarget,sellOn:d.sellOn,loanMonths:d.loanMonths,purchase:d.purchase,loan:d.kind==='loan'?1:0,extension:d.extension?1:0,obligation:d.obligation?1:0}});
export const dealOf=(t:OfferTerms):Deal=>{const x=t.extra||{};return {kind:x.loan?'loan':'permanent',fee:t.fee,wage:t.wage,years:t.years,signing:t.bonus,months:x.months||0,upfront:x.upfront??50,agentRate:x.agentRate??5,appearance:x.appearance||0,appearanceTarget:x.appearanceTarget||30,goal:x.goal||0,goalTarget:x.goalTarget||20,sellOn:x.sellOn||0,loanMonths:x.loanMonths||12,purchase:x.purchase||0,extension:!!x.extension,obligation:!!x.obligation};};
const reserveOf=(p:Player,d:Deal)=>{const q=quoteDeal(p,d);return {budget:q.guaranteed,cash:q.cash};};
/** Budget and cash left after every open offer's reservation (sandbox: unlimited). */
export function availableFunds(g:Game,except?:string){const r=reservedTotals(g.offers,g.teamId,except);return {budget:g.budget-r.budget,cash:g.balance-r.cash,reserved:r};}
/** Throws the same errors negotiateTransfer would for rules the offer can already be checked against (window, numbers,
 * squad size, registration/fair play/recruitment, budget after reservations); the selling club's and the player's
 * acceptance is NOT checked here — that is what the answers decide. */
function precheck(g:Game,pid:string,d:Deal,except?:string){negotiateTransfer(g,pid,d,{agreed:true,offerId:except});}

export function makeOffer(g:Game,pid:string,d:Deal):Game{
 if(!managing(g))throw Error('선수 계약은 프로팀 감독이 진행합니다.');
 const p=g.players.find(x=>x.id===pid);if(!p||p.teamId===g.teamId)throw Error('다른 구단 선수를 선택하세요.');
 precheck(g,pid,d);
 const r=reserveOf(p,d),sandbox=!!g.career?.sandbox,a=availableFunds(g);
 const {book,offer}=submitOffer(g.offers,{club:g.teamId,target:pid,seller:p.teamId,day:g.day,terms:termsOf(d),reserve:sandbox?{budget:0,cash:0}:r,stages:p.teamId==='FREE'?['player']:['club','player'],available:sandbox?undefined:{budget:a.budget,cash:a.cash}});
 return notify({...g,offers:book},'영입 제안 제출',`${p.name} · ${offer.stages[0]==='club'?'판매 구단':'선수'} 답변 ${offer.deadline}까지 · 예약 ${money(offer.reserve.budget)}`);
}
/** Accept the other side's counter (or send changed terms): the next round, still capped. */
export function improveOffer(g:Game,id:string,d?:Deal):Game{
 const o=g.offers?.offers.find(x=>x.id===id&&x.club===g.teamId);if(!o)throw Error('제안을 찾을 수 없습니다.');
 const p=g.players.find(x=>x.id===o.target);if(!p||p.teamId!==o.seller)throw Error(REASON_LABEL['target-gone']);
 let deal=d||dealOf(o.terms);
 if(!d&&o.counter){deal=o.stage==='club'?{...deal,fee:o.counter.fee}:{...deal,wage:o.counter.wage};}
 precheck(g,p.id,deal,o.id);
 const a=availableFunds(g,o.id),sandbox=!!g.career?.sandbox;
 const {book}=reviseOffer(g.offers,id,g.day,termsOf(deal),sandbox?{budget:0,cash:0}:reserveOf(p,deal),sandbox?undefined:{budget:a.budget,cash:a.cash});
 return {...g,offers:book};
}
export function cancelOffer(g:Game,id:string):Game{if(!g.offers?.offers.some(x=>x.id===id&&x.club===g.teamId))throw Error('제안을 찾을 수 없습니다.');const {book,offer}=withdrawOffer(g.offers,id,g.day);return notify({...g,offers:book},'영입 제안 철회',`${g.players.find(p=>p.id===offer.target)?.name||''} · 예약 해제 ${money(offer.reserve.budget)}`);}
/** Sign an agreed offer: the real contract with exactly the agreed terms; the reservation ends in the same update. */
export function signOffer(g:Game,id:string):Game{
 const o=g.offers?.offers.find(x=>x.id===id&&x.club===g.teamId);if(!o||o.status!=='agreed')throw Error('합의된 제안만 계약할 수 있습니다.');
 if(!g.players.some(p=>p.id===o.target&&p.teamId===o.seller))throw Error(REASON_LABEL['target-gone']);
 const completed=completeOffer(g.offers,id,g.day).book;
 const signed=negotiateTransfer(g,o.target,dealOf(o.terms),{agreed:true,offerId:o.id});
 return {...signed,offers:completed};
}

/** Answer of the selling club (stage 'club') or the player (stage 'player') for one due offer. Same inputs, same answer. */
export function answer(g:Game,o:Offer){
 const p=g.players.find(x=>x.id===o.target);
 if(!p||p.teamId!==o.seller)return {type:'reject' as const,reason:'signed-elsewhere' as const};
 const d=dealOf(o.terms),bids=rivalBids(g,p);
 if(o.stage==='club'){
  if(p.teamId!=='FREE'&&!windowOpen(g.day,myTeam(g).league))return {type:'reject' as const,reason:'window-closed' as const};
  if(g.players.filter(x=>x.teamId===p.teamId).length<=16)return {type:'reject' as const,reason:'squad-thin' as const};
  const price=askingPrice(g,p,g.teamId),q=quoteDeal(p,d),value=d.kind==='loan'?d.fee:q.evaluated,ask=d.kind==='loan'?Math.ceil(price.ask*.12):price.ask;
  const best=d.kind==='loan'?undefined:[...bids].sort((a,b)=>b.fee-a.fee)[0];
  const v=evaluateBid({value,ask,rival:best?{value:best.fee,club:best.team.id}:undefined,round:o.round});
  return v.type==='counter'?{type:'counter' as const,terms:{...o.terms,fee:Math.ceil(d.fee+(v.ask-value))},reason:v.reason}:v;
 }
 const want=contractWage(p),best=[...bids].sort((a,b)=>b.wage-a.wage)[0];
 const v=evaluateBid({value:d.wage,ask:want,floor:want*.92,rival:best?{value:best.wage,club:best.team.id}:undefined,round:o.round,reason:'wage-low'});
 return v.type==='counter'?{type:'counter' as const,terms:{...o.terms,wage:v.ask},reason:v.reason}:v;
}
/** Daily: answer due offers, close offers whose player moved, expire stale ones; one notice per change. */
import {replies} from './club-preparation';
export function settleOffers(g:Game):Game{
 g=replies(g);review43(g);
 if(!g.offers?.offers.some(isOpen))return g;
 let book=g.offers;const notes:string[]=[];
 const name=(o:Offer)=>g.players.find(p=>p.id===o.target)?.name||o.target;
 for(const o of book.offers.filter(x=>isOpen(x)&&x.club===g.teamId)){const p=g.players.find(x=>x.id===o.target);if(!p||p.teamId!==o.seller){book=closeTarget(book,o.target,g.day,p?'signed-elsewhere':'target-gone',undefined,p?.teamId);notes.push(`${name(o)} · ${REASON_LABEL[p?'signed-elsewhere':'target-gone']}`);}}
 for(const o of dueOffers(book,g.day)){
  const a=answer(g,o),before=o.stage;
  book=respondOffer(book,o.id,g.day,a).book;const now=book.offers.find(x=>x.id===o.id)!;
  notes.push(now.status==='agreed'?`${name(o)} · 모든 조건 합의 · ${now.expires}까지 계약 서명`:now.status==='countered'?`${name(o)} · ${before==='club'?'판매 구단':'선수'} 역제안 · ${now.counter?(before==='club'?money(now.counter.fee):money(now.counter.wage)):''}`:now.status==='rejected'?`${name(o)} · 거절 · ${REASON_LABEL[now.reason!]}`:`${name(o)} · 판매 구단 합의 · 선수 답변 ${now.deadline}까지`);
 }
 const ex=expireOffers(book,g.day,DEFAULT_OFFER_RULES);book=ex.book;for(const o of ex.expired)notes.push(`${name(o)} · ${STATUS_LABEL.expired} · 예약 해제`);
 const out={...g,offers:book};return runMandates(notes.length?notify(out,'영입 제안 소식',notes.join(' / ')):out);
}
export const myOffers=(g:Game)=>(g.offers?.offers||[]).filter(o=>o.club===g.teamId);
export const openOfferFor=(g:Game,pid:string)=>offerFor(g.offers,g.teamId,pid);

// Only a manager can opt in. Read every outstanding reservation again after each signature.
export function runMandates(g:Game):Game{
 if(!g.delegation?.rules||g.career?.mode!=='manager')return g;
 const club=g.teamId;if(!club)return g;
 const current=()=>(g.offers?.offers||[]).filter(o=>o.club===club&&['pending','countered','agreed'].includes(o.status));
 for(const item of current()){
  const o=current().find(v=>v.id===item.id&&v.target===item.target&&v.status==='agreed');
  if(!o||o.target.startsWith('staff:'))continue;
  const move=o.seller!=='FREE'||!!o.terms.extra?.loan,task=move?'move':'sign';
  if(!g.delegation?.rules?.[task])continue;
  const p=g.players.find(p=>p.id===o.target);if(!p)continue;
  const other=current().filter(y=>y!==o).reduce((a,y)=>a+y.reserve.cash,0);
  const due=o.reserve.cash,cash=g.balance,years=o.terms.years,wage=o.terms.wage;
  const x={id:o.id,date:g.day,until:o.expires||o.deadline,person:p.name,cash,due,other,wage,old:p.wage,years,total:Math.max(o.reserve.budget,due)+wage*52*years,eligible:healthAvailable(g,p)&&!p.injury&&p.teamId===o.seller};
  const decision=evaluate(g.delegation,task,x);
  if(decision!=='auto'){recordDecision(g.delegation,task,x,decision);continue;}
  try{g=signOffer(structuredClone(g),o.id);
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
 if(g.career.clubJob!==club) return [];
 const due=new Map((g.finance?.contracts||[]).filter(c=>c.club===club&&!c.loan).map(c=>[c.player,c.end]));
 for(const p of g.players){const end=due.get(p.id);
  if(p.teamId!==club||!end||!soon(end)||p.injury)continue;
  const wage=wage43(p),fee=p.wage*8+Math.ceil(wage*52*.05);
  add(p,end,wage,3,fee,g.balance,fee+wage*156,()=>Object.assign(g,extend43(structuredClone(g),p.id)),'auto');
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

