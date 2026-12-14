// Backlog MK-01 (offer states and reserved budget) and MK-02 (staged negotiation and competing offers), e-Champion.
// A manager's transfer, loan or renewal is an offer first. While it waits for an answer its fee is reserved: the cash
// does not move, but the reserved fee (and the wage rise) can not be promised to a second offer. On the answer day the
// offer is accepted (the contract is signed through engine.transfer with the usual registration rules) or rejected
// with a reason; the reservation is released either way, and when the user withdraws it or the season ends.
// Negotiation has at most three rounds per player and season: a rejected wage offer names what the player asks, a
// rival club's interest is shown (not its terms), and a player who signs elsewhere closes every open offer for him.
import {evaluate as check43,record as log43,type Rule} from './mandate';
import type {GameState,Player} from './types';
import {transfer,ownPlayers,log} from './engine';
import {officeOverview} from './board-adapter';
import {financialCrisis,jobSearch} from './board-trust';
import {contractCost} from './market-value';
export {contractCost};
import {aiQuote,settleSigning} from './ai-plans';
import {CLUBS,nameOf} from './catalog';
import {makePromise,promiseWageCut,PROMISE_RULE,type PromiseKind} from './role-promises';

export type OfferKind='transfer'|'loan'|'renew';
export type OfferStatus='pending'|'accepted'|'rejected'|'withdrawn'|'expired';
export type Offer={buyer?:string;id:string;player:string;handle:string;from:string;kind:OfferKind;salary:number;years:number;fee:number;wage:number;made:number;respondBy:number;year:number;round:number;status:OfferStatus;reason?:string;ask?:number;closed?:number;seen?:boolean;rival?:string;/** HR-01 playing-time promise made with the offer. */promise?:PromiseKind};
export type OfferBook={v:1;list:Offer[]};
export const MAX_ROUNDS=3,MAX_PENDING=5;
export const OFFER_STATUS:Record<OfferStatus,string>={pending:'답변 대기',accepted:'수락 · 계약 완료',rejected:'거절됨',withdrawn:'철회됨',expired:'만료'};
export const OFFER_KIND:Record<OfferKind,string>={transfer:'이적',loan:'임대',renew:'재계약'};
const usd=(n:number)=>'$'+Math.round(n).toLocaleString('en-US');
const hash=(text:string)=>{let h=2166136261;for(let i=0;i<text.length;i++){h^=text.charCodeAt(i);h=Math.imul(h,16777619);}return (h>>>0)/4294967296;};
export function offerBook(s:GameState):OfferBook{return s.offers&&s.offers.v===1&&Array.isArray(s.offers.list)?s.offers:(s.offers={v:1,list:[]});}
const list=(s:GameState)=>(s.offers?.list||[]).filter(o=>!o.buyer||o.buyer===s.club);
export const pendingOffers=(s:GameState)=>list(s).filter(o=>o.status==='pending');
/** Answers of the last two weeks the user has not marked as read. */
export const answeredOffers=(s:GameState)=>list(s).filter(o=>(o.status==='accepted'||o.status==='rejected')&&!o.seen&&o.year===s.year&&(o.closed??0)>=s.day-14);
export function reserved(s:GameState){const p=pendingOffers(s);return {fee:p.reduce((a,o)=>a+o.fee,0),wage:p.reduce((a,o)=>a+o.wage,0),count:p.length};}
/** Transfer budget and cash left for a new offer once the open offers are reserved. */
export function offerRoom(s:GameState){const r=reserved(s),o=officeOverview(s);return {cash:s.cash-r.fee,budget:o.available-r.fee,wageRoom:o.wageLimit-o.payroll-r.wage,reserved:r};}
/** What the player asks per season. Renewals and moves are priced from his current wage and form; free agents take
 * their last wage. Never below the league's floor of 80% of the current wage. */
export function wageDemand(s:GameState,p:Player,kind:OfferKind){const base=Math.max(30000,p.salary);const lift=kind==='renew'?1+Math.max(0,p.rating-72)*.012+(p.morale<60?.05:0):kind==='loan'?1:p.team?1.1+Math.max(0,p.rating-80)*.01:1;return Math.round(base*lift/1000)*1000;}
const rounds=(s:GameState,id:string)=>list(s).filter(o=>o.player===id&&o.year===s.year&&o.status!=='withdrawn').length;
/** A rival club interested in the same player: AI clubs with room in their budget and a weaker player in his role. */
function rivalFor(s:GameState,p:Player,kind:OfferKind,salary:number){
 if(kind==='renew'||p.rating<74)return;const pick=hash(s.id+':rival:'+p.id+':'+s.year);if(pick>.4)return;
 const rivals=CLUBS.filter(c=>c.id!==s.club&&c.id!==p.team&&!c.guest&&aiQuote(s,p,c.id,Math.max(salary,wageDemand(s,p,kind)),kind)&&s.players.filter(q=>q.team===c.id&&q.role===p.role).every(q=>q.rating<p.rating-2));
 return rivals.length?rivals[Math.floor(hash(s.id+':club:'+p.id)*rivals.length)].id:undefined;}
export function makeOffer(s:GameState,id:string,kind:OfferKind,salary:number,years:number,promise?:PromiseKind){
 if(promise!==undefined&&!(promise in PROMISE_RULE))throw Error('출전 약속을 확인하세요.');
 if(jobSearch(s))throw Error('새 팀에 부임하기 전에는 구단 업무를 볼 수 없습니다.');
 if(s.mode!=='manager')throw Error('선수 계약은 감독과 스카우트가 담당합니다.');
 if(financialCrisis(s)&&kind!=='renew')throw Error('재정 위기 단계에서는 신규 영입과 임대가 동결됩니다. 이사회 신뢰를 회복하세요.');
 const p=s.players.find(x=>x.id===id);if(!p)throw Error('선수를 찾지 못했습니다.');
 if(!Number.isInteger(years)||years<1||years>4)throw Error('계약은 1~4시즌으로 설정하세요.');
 if(!Number.isFinite(salary)||salary>50000000)throw Error('연봉 범위를 확인하세요.');
 if(salary<Math.max(30000,Math.round(p.salary*.8)))throw Error('선수의 최소 요구 연봉을 충족하지 못했습니다.');
 if(kind==='renew'&&p.team!==s.club)throw Error('내 구단 선수만 재계약할 수 있습니다.');
 if(kind!=='renew'&&p.team===s.club)throw Error('이미 우리 구단 선수입니다.');
 if(kind==='loan'&&!p.team)throw Error('자유계약 선수는 임대할 수 없습니다.');
 if(p.loan&&kind!=='renew')throw Error('임대 중인 선수는 원소속 구단과 협상할 수 없습니다.');
 if(pendingOffers(s).some(o=>o.player===id))throw Error('이 선수에게 보낸 제안이 아직 답변을 기다리고 있습니다.');
 if(pendingOffers(s).length>=MAX_PENDING)throw Error(`답변 대기 중인 제안은 ${MAX_PENDING}건까지입니다.`);
 const round=rounds(s,id)+1;if(round>MAX_ROUNDS)throw Error(`이번 시즌 이 선수와의 협상은 ${MAX_ROUNDS}차례까지입니다.`);
 const fee=contractCost(s,p,kind,salary),wage=Math.max(0,salary-(p.team===s.club?p.salary:0)),room=offerRoom(s);
 if(!s.sandbox){
  if(room.cash<fee)throw Error(`계약 예산이 부족합니다. 예약된 금액 ${usd(room.reserved.fee)}을 빼면 ${usd(Math.max(0,room.cash))}입니다.`);
  if(room.budget<fee)throw Error('배정된 영입 예산이 부족합니다. 인사·사업실에서 예산 확충을 요청하세요.');
  if(room.wageRoom<wage)throw Error('급여 예산이 부족합니다. 구단주에게 확충을 요청하세요.');
 }
 const book=offerBook(s),day=s.day,o:Offer={buyer:s.club,id:`${s.year}-${day}-${p.id}-${round}`,player:p.id,handle:p.handle,from:kind==='renew'?s.club:p.team,kind,salary:Math.round(salary),years,fee,wage,made:day,respondBy:Math.min(365,day+(kind==='renew'?1:p.team?3:2)),year:s.year,round,status:'pending',rival:rivalFor(s,p,kind,salary),...(promise?{promise}:{})};
 book.list=[o,...book.list].slice(0,60);
 log(s,`${p.handle} ${OFFER_KIND[kind]} 제안 · 답변 기한 ${o.respondBy-day}일`);
 return o;
}
function close(s:GameState,o:Offer,status:OfferStatus,reason?:string){o.status=status;o.closed=s.day;if(reason)o.reason=reason;}
export function withdrawOffer(s:GameState,id:string){const o=pendingOffers(s).find(x=>x.id===id);if(!o)throw Error('철회할 제안을 찾지 못했습니다.');close(s,o,'withdrawn','감독이 철회');o.seen=true;log(s,`${o.handle} 제안 철회 · 예약 해제`);}
export function markOffersSeen(s:GameState){for(const o of answeredOffers(s))o.seen=true;}
/** The answer of one offer on its answer day. Deterministic for the save (no reroll by reloading). */
import {evaluate,record as recordDecision} from './mandate';
import {healthAvailable} from './health-adapter';
export function approveOffer(s:GameState,id:string){
 const o=pendingOffers(s).find(v=>v.id===id);
 if(!o||s.day<o.respondBy||s.mode!=='manager'||s.year!==o.year)return;
 answer(s,o,true);
}
function answer(s:GameState,o:Offer,approved=false){
 const p=s.players.find(x=>x.id===o.player);
 if(!p){close(s,o,'rejected','선수 정보가 없습니다.');return;}
 if(o.kind==='renew'?p.team!==s.club:p.team!==o.from){close(s,o,'rejected',p.team===s.club?'이미 우리 구단과 계약했습니다.':`${p.team?nameOf(p.team):'자유계약'} 상태로 바뀌어 협상이 끝났습니다.`);return;}
 if(p.loan){close(s,o,'rejected','임대 중인 선수는 원소속 구단과 협상할 수 없습니다.');return;}
 if(o.kind!=='renew'&&p.team&&s.players.filter(q=>q.team===p.team&&q.role===p.role&&q.id!==p.id).length===0){close(s,o,'rejected','상대 구단이 포지션 대체 선수가 없어 거절했습니다.');return;}
 // HR-01: a promise of playing time is worth part of the wage to the player
 const demand=Math.round(wageDemand(s,p,o.kind)*(1-promiseWageCut(o.promise))/1000)*1000;
 if(o.rival&&o.kind!=='renew'){const rivalWage=Math.round(wageDemand(s,p,o.kind)*(1+hash(o.id+':bid')*.15)/1000)*1000;
  if(o.salary<rivalWage&&settleSigning(s,p,o.rival,rivalWage,o.kind,o.id)){const rival=o.rival;
   // the rival signs him: every other open offer for this player closes with the same reason

   for(const x of pendingOffers(s).filter(x=>x.player===p.id))close(s,x,'rejected',`경쟁 구단 ${nameOf(rival)}의 조건을 선택했습니다.`);
   log(s,`${p.handle} ${nameOf(rival)} 이적 · 경쟁 제안`);return;}}
 if(o.salary<demand){close(s,o,'rejected',`연봉 조건 거절 · 요구 연봉 ${usd(demand)}`);o.ask=demand;return;}
 const d=s.delegation,task=o.kind==='renew'&&d?.rules?.renew?'renew':o.kind==='renew'||!o.from?'sign':'move';
 const x={id:o.id,date:String(s.day).padStart(3,'0'),until:String(Math.min(365,o.respondBy+7)).padStart(3,'0'),person:p.handle,cash:s.cash,due:o.fee,other:reserved(s).fee-o.fee,wage:o.salary,old:p.salary,years:o.years,total:o.fee+o.salary*o.years,eligible:s.mode==='manager'&&p.injuredUntil<=s.day&&healthAvailable(s,p)};
 if(d?.rules?.[task]){
  if(x.date>x.until){close(s,o,'expired');return;}
  const vote=evaluate(d,task,x);
  if(!approved&&vote!=='auto'){recordDecision(d,task,x,vote);return;}
 }
 // accepted: release the reservation and sign through the same rules as before (budget, registration window)
 close(s,o,'accepted');
 try{transfer(s,o.player,o.kind,o.salary,o.years,false,o.fee);if(o.promise)makePromise(s,p,o.promise);if(!approved&&d?.rules?.[task])recordDecision(d,task,x,'auto');}
 catch(e){o.status='rejected';o.reason=(e as Error).message;delete o.ask;}
}
/** Daily step (engine.dayEconomy): answer the offers whose day has come; close offers for players who moved. */
export function marketDay(s:GameState){
 review43(s);
 if(!s.offers)return;
 for(const o of s.offers.list)if(o.status==='pending'&&o.buyer&&o.buyer!==s.club)close(s,o,'expired','시즌이 끝나 제안이 만료되었습니다.');
 for(const o of pendingOffers(s)){if(o.status!=='pending')continue;if(o.year!==s.year){close(s,o,'expired','시즌이 끝나 제안이 만료되었습니다.');continue;}if(s.day>=o.respondBy)answer(s,o);}
}
/** Season close: every open offer expires and its reservation is released. */
export function expireOffers(s:GameState){for(const o of pendingOffers(s))close(s,o,'expired','시즌이 끝나 제안이 만료되었습니다.');if(s.offers)s.offers.list=s.offers.list.slice(0,60);}
/** Players of our club the open offers would add (for the squad count). */
export const incoming=(s:GameState)=>pendingOffers(s).filter(o=>o.kind!=='renew').map(o=>o.player);
export {ownPlayers};


type Candidate43={x:Parameters<typeof check43>[2];execute:()=>unknown;result:string};
function pool43(g:GameState,r:Rule):Candidate43[]{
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
 if(jobSearch(g))return [];
 for(const p of ownPlayers(g)){
  if(!p.contractEnd||p.loan||p.injuredUntil>g.day||!soon(p.contractEnd))continue;
  const wage=wageDemand(g,p,'renew');
  add(p,p.contractEnd,wage,years,0,g.cash,wage*years,()=>makeOffer(g,p.id,'renew',wage,years),'sent');
 }
 return plans.sort((a,b)=>a.x.until.localeCompare(b.x.until)||a.x.total-b.x.total);
}
export function pending43(value:unknown){
 const g=value as GameState,r=g.delegation?.rules?.renew;
 return r?.mode==='approve'?pool43(g,r).slice(0,12).map(p=>p.x):[];
}
export function review43(g:GameState,response?:{id:string;allow:boolean}){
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

