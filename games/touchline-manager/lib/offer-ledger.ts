// Backlog MK-01 (offer states + reserved budget) and MK-02 (staged negotiation, competing offers) — shared by the five
// club games. Pure functions, no imports: copy this file to <game>/lib/offer-ledger.ts and keep the sport's own
// contract rules (fees, caps, rights, registration) in the game adapter.
//
// Model
// - An offer is one club's attempt to sign one target. It moves through stages (for football: 'club' = transfer fee
//   agreed with the selling club, then 'player' = personal terms). A sport with no fee uses only ['player'].
// - Open statuses: 'pending' (waiting for the other side's answer by `deadline`), 'countered' (the other side answered
//   with terms; the bidder may revise once per round), 'agreed' (every stage agreed; the bidder must complete by `expires`).
// - Closed statuses: 'completed', 'rejected', 'withdrawn', 'expired'. A closed offer reserves nothing.
// - While open, an offer reserves `reserve.budget` (transfer budget) and `reserve.cash` (cash due at signing).
//   reservedTotals() is the only source of the reserved amount; the game subtracts it from the available budget.
// - One open offer per (club, target). Rounds are capped (`maxRounds`), so negotiation can never be an endless click loop.
// - Competing offers: when one club completes, every other open offer for the same target is closed as 'rejected'
//   with reason 'signed-elsewhere'. evaluateBid() lets a rival's better terms win a decision with reason 'rival-better'.
// - Everything is deterministic given the inputs (no Math.random). Day strings are ISO dates (YYYY-MM-DD).

export type OfferStatus='pending'|'countered'|'agreed'|'completed'|'rejected'|'withdrawn'|'expired';
export type OfferTerms={fee:number;wage:number;years:number;bonus:number;extra?:Record<string,number>};
export type OfferReason='below-ask'|'wage-low'|'rival-better'|'no-rounds'|'squad-thin'|'window-closed'|'signed-elsewhere'|'budget'|'player-unwilling'|'target-gone'|'deadline'|'user'|'rules';
export type OfferEvent={day:string;stage:string;event:'submitted'|'revised'|'accepted'|'countered'|'rejected'|'agreed'|'completed'|'withdrawn'|'expired';terms?:OfferTerms;reason?:OfferReason;note?:string};
export type Offer={
 id:string;target:string;seller:string;club:string;created:string;
 stages:string[];stage:string;round:number;status:OfferStatus;
 /** answer due (pending) or revise-by (countered) */
 deadline:string;
 /** set when status becomes 'agreed': complete before this day or the offer expires */
 expires?:string;
 terms:OfferTerms;counter?:OfferTerms;reserve:{budget:number;cash:number};
 reason?:OfferReason;rival?:string;history:OfferEvent[];
};
export type OfferBook={v:1;seq:number;offers:Offer[]};
export type OfferRules={responseDays:number;reviseDays:number;completeDays:number;maxRounds:number;keepClosed:number};
export const DEFAULT_OFFER_RULES:OfferRules={responseDays:3,reviseDays:5,completeDays:7,maxRounds:3,keepClosed:60};

export const OPEN:ReadonlySet<OfferStatus>=new Set(['pending','countered','agreed']);
export const isOpen=(o:Offer)=>OPEN.has(o.status);
export const emptyBook=():OfferBook=>({v:1,seq:0,offers:[]});
export const addDays=(day:string,n:number)=>new Date(Date.parse(day+'T12:00:00Z')+n*86400000).toISOString().slice(0,10);
const clone=(b:OfferBook|undefined):OfferBook=>b?{v:1,seq:b.seq,offers:b.offers.map(o=>({...o,history:[...o.history]}))}:emptyBook();
const finite=(t:OfferTerms)=>[t.fee,t.wage,t.years,t.bonus,...Object.values(t.extra||{})].every(n=>Number.isFinite(n)&&n>=0&&n<=1e13);

/** Korean source strings; translations are in offer-ledger.locales.json. */
export const STATUS_LABEL:Record<OfferStatus,string>={pending:'답변 대기',countered:'역제안 받음',agreed:'합의 · 서명 대기',completed:'계약 완료',rejected:'거절됨',withdrawn:'철회함',expired:'기한 만료'};
export const REASON_LABEL:Record<OfferReason,string>={
 'below-ask':'제안 금액이 구단의 요구에 못 미칩니다.','wage-low':'선수가 원하는 주급에 못 미칩니다.','rival-better':'다른 구단이 더 좋은 조건을 제시했습니다.',
 'no-rounds':'협상 횟수를 모두 썼습니다.','squad-thin':'판매 구단의 해당 포지션 선수가 부족합니다.','window-closed':'이적 시장이 닫혔습니다.',
 'signed-elsewhere':'선수가 다른 구단과 계약했습니다.','budget':'예약 후 남은 예산이 부족합니다.','player-unwilling':'선수가 이적을 원하지 않습니다.',
 'target-gone':'대상 선수가 더 이상 협상 대상이 아닙니다.','deadline':'응답 기한이 지났습니다.','user':'직접 철회했습니다.','rules':'등록·재정 규정을 충족하지 못합니다.'};

/** Sum of reservations of the club's open offers. Closed offers never count. */
export function reservedTotals(book:OfferBook|undefined,club:string,except?:string){
 let budget=0,cash=0;for(const o of book?.offers||[])if(o.club===club&&o.id!==except&&isOpen(o)){budget+=o.reserve.budget;cash+=o.reserve.cash;}
 return {budget,cash};
}
export const openOffers=(book:OfferBook|undefined,filter:{club?:string;target?:string}={})=>(book?.offers||[]).filter(o=>isOpen(o)&&(!filter.club||o.club===filter.club)&&(!filter.target||o.target===filter.target));
export const offerFor=(book:OfferBook|undefined,club:string,target:string)=>openOffers(book,{club,target})[0];

export type SubmitInput={club:string;target:string;seller:string;day:string;terms:OfferTerms;reserve:{budget:number;cash:number};stages:string[];
 /** available budget/cash BEFORE this offer (game value minus reservedTotals) */
 available?:{budget:number;cash:number}};
/** Create a pending offer. Throws on a duplicate open offer, bad numbers, or a reservation the club cannot cover. */
export function submitOffer(b:OfferBook|undefined,input:SubmitInput,rules:OfferRules=DEFAULT_OFFER_RULES):{book:OfferBook;offer:Offer}{
 if(!input.stages.length)throw Error('stages required');
 if(!finite(input.terms)||!(input.reserve.budget>=0)||!(input.reserve.cash>=0))throw Error('계약 조건을 확인하세요.');
 if(offerFor(b,input.club,input.target))throw Error('이미 이 선수에게 진행 중인 제안이 있습니다.');
 if(input.available&&(input.reserve.budget>input.available.budget||input.reserve.cash>input.available.cash))throw Error(REASON_LABEL.budget);
 const book=clone(b);book.seq++;
 const offer:Offer={id:`of-${input.club}-${book.seq}`,target:input.target,seller:input.seller,club:input.club,created:input.day,stages:[...input.stages],stage:input.stages[0],round:1,status:'pending',
  deadline:addDays(input.day,rules.responseDays),terms:{...input.terms},reserve:{...input.reserve},history:[{day:input.day,stage:input.stages[0],event:'submitted',terms:{...input.terms}}]};
 book.offers.push(offer);return {book,offer};
}
function edit(b:OfferBook|undefined,id:string,fn:(o:Offer)=>void){const book=clone(b),o=book.offers.find(x=>x.id===id);if(!o)throw Error('제안을 찾을 수 없습니다.');fn(o);return {book,offer:o};}

/** The bidder answers a counter (or improves a pending offer) with new terms: a new round, capped by maxRounds. */
export function reviseOffer(b:OfferBook|undefined,id:string,day:string,terms:OfferTerms,reserve:{budget:number;cash:number},available?:{budget:number;cash:number},rules:OfferRules=DEFAULT_OFFER_RULES){
 return edit(b,id,o=>{
  if(o.status==='countered'&&o.deadline<day)throw Error(STATUS_LABEL.expired);
  if(o.status!=='countered'&&o.status!=='pending')throw Error('지금은 조건을 바꿀 수 없습니다.');
  if(o.round>=rules.maxRounds)throw Error(REASON_LABEL['no-rounds']);
  if(!finite(terms))throw Error('계약 조건을 확인하세요.');
  if(available&&(reserve.budget>available.budget||reserve.cash>available.cash))throw Error(REASON_LABEL.budget);
  o.round++;o.status='pending';o.terms={...terms};o.counter=undefined;o.reserve={...reserve};o.deadline=addDays(day,rules.responseDays);
  o.history.push({day,stage:o.stage,event:'revised',terms:{...terms}});
 });
}
export type Decision={type:'accept'}|{type:'counter';terms:OfferTerms;reason?:OfferReason}|{type:'reject';reason:OfferReason;rival?:string};
/** The other side's answer to the current stage. Accepting the last stage makes the offer 'agreed'. */
export function respondOffer(b:OfferBook|undefined,id:string,day:string,d:Decision,rules:OfferRules=DEFAULT_OFFER_RULES){
 return edit(b,id,o=>{
  if(o.status!=='pending')throw Error('답변을 기다리는 제안이 아닙니다.');
  if(d.type==='accept'){
   o.history.push({day,stage:o.stage,event:'accepted',terms:{...o.terms}});
   const next=o.stages[o.stages.indexOf(o.stage)+1];
   if(next){o.stage=next;o.round=1;o.deadline=addDays(day,rules.responseDays);}
   else{o.status='agreed';o.expires=addDays(day,rules.completeDays);o.deadline=o.expires;o.history.push({day,stage:o.stage,event:'agreed'});}
  }else if(d.type==='counter'){
   // A counter after the last round is a rejection: no endless loop.
   if(o.round>=rules.maxRounds){o.status='rejected';o.reason='no-rounds';o.history.push({day,stage:o.stage,event:'rejected',reason:'no-rounds'});return;}
   o.status='countered';o.counter={...d.terms};o.reason=d.reason;o.deadline=addDays(day,rules.reviseDays);o.history.push({day,stage:o.stage,event:'countered',terms:{...d.terms},reason:d.reason});
  }else{o.status='rejected';o.reason=d.reason;o.rival=d.rival;o.history.push({day,stage:o.stage,event:'rejected',reason:d.reason,note:d.rival});}
 });
}
export function withdrawOffer(b:OfferBook|undefined,id:string,day:string){return edit(b,id,o=>{if(!isOpen(o))throw Error('이미 끝난 제안입니다.');o.status='withdrawn';o.reason='user';o.history.push({day,stage:o.stage,event:'withdrawn',reason:'user'});});}
/** Mark an agreed offer completed (the caller performs the actual signing in the same state update). Other open
 * offers for the same target from other clubs close as 'signed-elsewhere'. */
export function completeOffer(b:OfferBook|undefined,id:string,day:string){
 const r=edit(b,id,o=>{if(o.status!=='agreed')throw Error('합의된 제안만 계약할 수 있습니다.');if(day>(o.expires||o.deadline))throw Error(STATUS_LABEL.expired);o.status='completed';o.history.push({day,stage:o.stage,event:'completed'});});
 return {...r,book:closeTarget(r.book,r.offer.target,day,'signed-elsewhere',r.offer.id)};
}
/** Close every open offer for a target (signed by someone, retired, left the game...). */
export function closeTarget(b:OfferBook|undefined,target:string,day:string,reason:OfferReason,except?:string,rival?:string):OfferBook{
 const book=clone(b);for(const o of book.offers)if(o.target===target&&o.id!==except&&isOpen(o)){o.status='rejected';o.reason=reason;o.rival=rival;o.history.push({day,stage:o.stage,event:'rejected',reason,note:rival});}return book;
}
/** Expire open offers whose deadline passed (pending: the other side never answered; countered: the bidder never
 * revised; agreed: never completed). Returns the expired ids. Old closed offers beyond `keepClosed` are dropped. */
export function expireOffers(b:OfferBook|undefined,day:string,rules:OfferRules=DEFAULT_OFFER_RULES):{book:OfferBook;expired:Offer[]}{
 const book=clone(b),expired:Offer[]=[];
 for(const o of book.offers)if(isOpen(o)&&o.status!=='pending'&&day>o.deadline){o.status='expired';o.reason='deadline';o.history.push({day,stage:o.stage,event:'expired',reason:'deadline'});expired.push(o);}
 const closed=book.offers.filter(o=>!isOpen(o));
 if(closed.length>rules.keepClosed){const drop=new Set(closed.sort((a,c)=>(a.history.at(-1)?.day||'').localeCompare(c.history.at(-1)?.day||'')).slice(0,closed.length-rules.keepClosed).map(o=>o.id));book.offers=book.offers.filter(o=>!drop.has(o.id));}
 return {book,expired};
}
/** Offers whose answer is due on or before `day` (the game decides each with its own rules, then calls respondOffer). */
export const dueOffers=(b:OfferBook|undefined,day:string)=>(b?.offers||[]).filter(o=>o.status==='pending'&&o.deadline<=day);

/** Generic decision helper for one stage. `value` = what the bid is worth to the side answering (the game prices
 * options, instalments...), `ask` = what that side wants, `floor` = the lowest it would ever take (ask*0.85 by default).
 * `rival` = the best competing bid's value for the same stage (already filtered to clubs that can actually sign).
 * Deterministic: the same inputs give the same answer. The game turns a 'counter' ask into its own terms. */
export type Verdict={type:'accept'}|{type:'counter';ask:number;reason:OfferReason}|{type:'reject';reason:OfferReason;rival?:string};
export function evaluateBid(i:{value:number;ask:number;floor?:number;rival?:{value:number;club:string};round:number;maxRounds?:number;reason?:OfferReason;blocked?:OfferReason}):Verdict{
 const maxRounds=i.maxRounds??DEFAULT_OFFER_RULES.maxRounds,floor=i.floor??i.ask*.85,reason=i.reason||'below-ask';
 if(i.blocked)return {type:'reject',reason:i.blocked};
 if(i.rival&&i.rival.value>i.value*1.02&&i.rival.value>=floor)return {type:'reject',reason:'rival-better',rival:i.rival.club};
 if(i.value>=i.ask)return {type:'accept'};
 if(i.value<floor*.75)return {type:'reject',reason};
 if(i.round>=maxRounds)return i.value>=floor?{type:'accept'}:{type:'reject',reason:'no-rounds'};
 // Meet in the middle, a little closer to the ask each round.
 const share=.5+.15*(i.round-1);return {type:'counter',ask:Math.ceil(i.value+(i.ask-i.value)*Math.min(.9,share)),reason};
}
