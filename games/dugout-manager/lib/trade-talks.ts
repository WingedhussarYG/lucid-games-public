import {evaluate as check43,record as log43,type Rule} from './mandate';
import {evaluate,record as recordDecision} from './mandate';
import {healthAvailable} from './health-adapter';
// Backlog MK-02 beyond free agents (baseball): trades and contract extensions are negotiated in stages on the shared
// offer ledger instead of being settled on the spot. A trade proposal goes to the other club ('club' stage), which
// answers within three days with accept, a counter (more cash) or a rejection with a reason; an extension goes to the
// player ('player' stage), who accepts, counters with the salary he wants or refuses. An agreed deal must be signed
// within seven days. While a proposal is open its cash (trade cash, or the agent fee of an extension) is reserved, so
// other spending sees only what is left; one open proposal per player, and a player already in an open package cannot
// be offered in a second one. A rival AI bid for the same player can beat the proposal ('rival-better'), and if the
// player moves elsewhere first the proposal closes ('signed-elsewhere'). Prices come from MK-04 (player-market-value).
// MK-03: signing records the cash the deal was expected to move and what the club balance actually moved.
import type {Game,Player,Team} from './baseball-types';
import {money,addDays} from './rules';
import {canParticipate} from './contracts';
import {rivalOffers} from './ai-market';
import {tradePlayers,tradeOpen,extendContract,signAgreedOffer} from './market';
import {freeBudget,faCost} from './fa-offers';
import {submitOffer,reviseOffer,respondOffer,withdrawOffer,completeOffer,closeTarget,evaluateBid,isOpen,type Offer,type OfferBook,type OfferReason} from './offer-ledger';
import {askingPrice,valueToClub,extensionAsk} from './player-market-value';
import {desk,trimDesk,type TradePackage} from './club-desk';

export const TALK_KIND={trade:1,extension:2} as const;
export const talkKind=(o:Offer)=>o.seller==='FA'?'fa':o.terms.extra?.k===TALK_KIND.trade?'trade':o.terms.extra?.k===TALK_KIND.extension?'extension':'fa';
/** Reason texts for trades and extensions (the shared labels talk about weekly wages and transfer windows). */
export const TALK_REASON:Partial<Record<OfferReason,string>>={'below-ask':'상대 구단이 매긴 가치에 못 미칩니다.','wage-low':'선수가 원하는 연봉에 못 미칩니다.','rival-better':'다른 구단이 더 좋은 조건을 제시했습니다.','no-rounds':'협상 횟수를 모두 썼습니다.','squad-thin':'상대 구단의 해당 포지션 선수가 부족해집니다.','window-closed':'트레이드 마감일이 지났습니다.','signed-elsewhere':'선수가 다른 구단으로 옮겼습니다.','budget':'예약 후 남은 예산이 부족합니다.','player-unwilling':'선수가 구단을 신뢰하지 않아 재계약을 원하지 않습니다.','target-gone':'선수 소속이 바뀌어 제안이 무효가 되었습니다.','deadline':'기한이 지났습니다.','user':'직접 철회했습니다.','rules':'등록·재정 규정을 충족하지 못합니다.'};
export const talkReason=(r?:OfferReason)=>r?TALK_REASON[r]||'':'';
const myClub=(g:Game):Team=>{if(g.match)throw Error('경기가 끝난 뒤 협상하세요.');const t=g.career.clubJob?g.teams.find(t=>t.id===g.career.clubJob):undefined;if(!t||t.league==='NAT')throw Error('클럽에 부임한 후 협상하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독·스카우트진의 영입 업무입니다.');return t;};
export const packageOf=(g:Game,o:Offer):TradePackage|undefined=>g.desk?.deals?.[o.id];
export const clubTalks=(g:Game,team=g.career.clubJob||'')=>(g.offerBook?.offers||[]).filter(o=>o.club===team&&o.seller!=='FA').sort((a,b)=>b.created.localeCompare(a.created)||b.id.localeCompare(a.id));
const busyPlayers=(g:Game,club:string)=>{const s=new Set<string>();for(const o of clubTalks(g,club).filter(isOpen)){const d=packageOf(g,o);if(d)[...d.in,...d.out].forEach(id=>s.add(id));else s.add(o.target);}return s;};
const name=(g:Game,id:string)=>g.players.find(p=>p.id===id)?.name||id;

/** What the other club makes of a package (MK-04 prices from its side). */
export function tradeQuote(g:Game,seller:string,out:string[],inc:string[],cash:number){
 const give=g.players.filter(p=>out.includes(p.id)),get=g.players.filter(p=>inc.includes(p.id));
 const value=give.reduce((a,p)=>a+valueToClub(g,seller,p),0)+cash,ask=get.reduce((a,p)=>a+askingPrice(g,p).ask,0);
 const rival=Math.max(0,...inc.flatMap(id=>rivalOffers(g,id)).map(o=>o.score));
 return {value,ask,rival,gap:Math.max(0,ask-value)};
}
function validRoster(g:Game,team:string,out:Player[],inc:Player[]){const ps=g.players.filter(p=>p.team===team&&!out.some(q=>q.id===p.id)).concat(inc);return ps.length>=26&&ps.filter(p=>p.pos==='SP'||p.pos==='RP').length>=12&&ps.some(p=>p.pos==='C')&&ps.filter(p=>!['SP','RP'].includes(p.pos)).length>=12;}
function checkPackage(g:Game,club:Team,target:string,out:string[],inc:string[],cash:number,except?:string){
 const other=g.teams.find(t=>t.id===target);
 if(!other||other.id===club.id||other.league!==club.league)throw Error('동일 리그의 다른 구단과 트레이드할 수 있습니다. 해외 진출은 포스팅 또는 FA로 진행하세요.');
 if(!tradeOpen(g,club.league as never))throw Error('트레이드 마감일이 지났습니다. 11월부터 다시 협상할 수 있습니다.');
 if(out.length<1||inc.length<1||out.length>3||inc.length>3||new Set(out).size!==out.length||new Set(inc).size!==inc.length)throw Error('각 구단에서 1~3명의 선수를 선택하세요.');
 if(!Number.isFinite(cash)||cash<0)throw Error('지급할 현금을 확인하세요.');
 const give=g.players.filter(p=>out.includes(p.id)&&p.team===club.id),get=g.players.filter(p=>inc.includes(p.id)&&p.team===target);
 if(give.length!==out.length||get.length!==inc.length)throw Error('선수 소속이 변경되었습니다. 다시 선택하세요.');
 if([...give,...get].some(p=>p.injuryUntil>g.day))throw Error('메디컬을 통과하지 못한 부상 선수가 포함되어 있습니다.');
 const busy=busyPlayers(g,club.id);if(except){const d=g.desk?.deals?.[except];if(d)[...d.in,...d.out].forEach(id=>busy.delete(id));}
 if([...out,...inc].some(id=>busy.has(id)))throw Error('이미 진행 중인 다른 제안에 포함된 선수가 있습니다.');
 if(!g.career.sandbox&&cash>freeBudget(g,club,except))throw Error(`예약 후 남은 예산이 부족합니다. 사용 가능 ${money(Math.max(0,freeBudget(g,club,except)))}`);
 return {other,give,get};
}
/** Send a trade proposal. Registration rules are tried on a copy first, so a deal that can never be registered is
 * refused now rather than after the other club agrees. */
export function proposeTrade(g:Game,target:string,out:string[],inc:string[],cash=0):Game{
 const club=myClub(g);checkPackage(g,club,target,out,inc,cash);
 {const copy=structuredClone(g);tradePlayers(copy,target,out,inc,cash,true);}
 const r=submitOffer(g.offerBook,{club:club.id,target:inc[0],seller:target,day:g.day,stages:['club'],terms:{fee:cash,wage:0,years:0,bonus:0,extra:{k:TALK_KIND.trade}},reserve:{budget:0,cash:g.career.sandbox?0:cash}});
 g.offerBook=r.book;const d=desk(g);d.deals={...d.deals,[r.offer.id]:{out:[...out],in:[...inc],cash}};
 g.news.unshift({date:g.day,text:`트레이드 제안 · ${g.teams.find(t=>t.id===target)!.short} · 3일 안에 답변`});return g;
}
/** Answer a counter (or improve a pending proposal) with more cash; one round each, capped by the ledger. */
export function reviseTrade(g:Game,offerId:string,cash:number):Game{
 const club=myClub(g),o=g.offerBook?.offers.find(o=>o.id===offerId&&o.club===club.id&&talkKind(o)==='trade'),d=o&&packageOf(g,o);if(!o||!d)throw Error('제안을 찾을 수 없습니다.');
 checkPackage(g,club,o.seller,d.out,d.in,cash,o.id);
 g.offerBook=reviseOffer(g.offerBook,o.id,g.day,{...o.terms,fee:cash},{budget:0,cash:g.career.sandbox?0:cash}).book;desk(g).deals![o.id]={...d,cash};return g;
}
export function withdrawTalk(g:Game,offerId:string):Game{const club=myClub(g);if(!g.offerBook?.offers.some(o=>o.id===offerId&&o.club===club.id&&o.seller!=='FA'))throw Error('제안을 찾을 수 없습니다.');g.offerBook=withdrawOffer(g.offerBook,offerId,g.day).book;return g;}
function recordCheck(g:Game,id:string,label:string,expected:number,before:number,salary:number){const club=g.teams.find(t=>t.id===g.career.clubJob);if(!club)return;const d=desk(g);d.checks=[...(d.checks||[]),{id,day:g.day,label,expected:Math.round(expected),actual:Math.round(before-club.budget),salary:Math.round(salary)}];trimDesk(d);}
/** Sign an agreed trade: the reservation is released and the exchange made in the same update. */
export function signTrade(g:Game,offerId:string):Game{
 const pending=structuredClone(g);
 finishTrade42(pending,offerId);
 return Object.assign(g,pending);
}
function finishTrade42(g:Game,offerId:string):Game{
 const club=myClub(g),o=g.offerBook?.offers.find(o=>o.id===offerId&&o.club===club.id&&talkKind(o)==='trade'),d=o&&packageOf(g,o);
 if(!o||!d||o.status!=='agreed')throw Error('합의된 제안만 계약할 수 있습니다.');
 const before=club.budget,salary=g.players.filter(p=>d.in.includes(p.id)).reduce((a,p)=>a+p.salary,0)-g.players.filter(p=>d.out.includes(p.id)).reduce((a,p)=>a+p.salary,0);
 g.offerBook=completeOffer(g.offerBook,o.id,g.day).book;
 for(const id of d.in.slice(1))g.offerBook=closeTarget(g.offerBook,id,g.day,'signed-elsewhere',o.id);
 tradePlayers(g,o.seller,d.out,d.in,d.cash,true);
 recordCheck(g,o.id,`트레이드 · ${d.in.map(id=>name(g,id)).join(', ')}`,g.career.sandbox?0:d.cash,before,salary);return g;
}
/** MK-03: signing an agreed free-agent offer through the desk records the forecast-vs-actual line. */
export function signFreeAgentDeal(g:Game,offerId:string):Game{
 const club=myClub(g),o=g.offerBook?.offers.find(o=>o.id===offerId&&o.club===club.id);if(!o)throw Error('합의된 제안만 계약할 수 있습니다.');
 const before=club.budget;signAgreedOffer(g,offerId);recordCheck(g,o.id,`FA 계약 · ${name(g,o.target)}`,g.career.sandbox?0:faCost(o.terms.wage,o.terms.years),before,o.terms.wage);return g;
}
const extensionFee=(salary:number,years:number)=>salary*years*.04;
/** Offer an extension to one of the club's players. The agent fee is reserved until he answers. */
export function offerExtension(g:Game,id:string,salary:number,years:number):Game{
 const club=myClub(g),p=g.players.find(p=>p.id===id&&p.team===club.id);
 if(!p||!canParticipate(p))throw Error('재계약할 수 있는 선수가 아닙니다.');
 if(!Number.isInteger(years)||years<1||years>8||!Number.isFinite(salary)||salary<45000)throw Error('연봉과 1~8년 계약 기간을 확인하세요.');
 if(busyPlayers(g,club.id).has(id))throw Error('이미 이 선수에게 진행 중인 제안이 있습니다.');
 const fee=extensionFee(salary,years);if(!g.career.sandbox&&fee>freeBudget(g,club))throw Error(`예약 후 남은 예산이 부족합니다. 사용 가능 ${money(Math.max(0,freeBudget(g,club)))}`);
 g.offerBook=submitOffer(g.offerBook,{club:club.id,target:id,seller:club.id,day:g.day,stages:['player'],terms:{fee:0,wage:salary,years,bonus:0,extra:{k:TALK_KIND.extension}},reserve:{budget:0,cash:g.career.sandbox?0:fee}}).book;return g;
}
export function reviseExtension(g:Game,offerId:string,salary:number,years:number):Game{
 const club=myClub(g),o=g.offerBook?.offers.find(o=>o.id===offerId&&o.club===club.id&&talkKind(o)==='extension');if(!o)throw Error('제안을 찾을 수 없습니다.');
 if(!Number.isInteger(years)||years<1||years>8||!Number.isFinite(salary)||salary<45000)throw Error('연봉과 1~8년 계약 기간을 확인하세요.');
 const fee=extensionFee(salary,years);if(!g.career.sandbox&&fee>freeBudget(g,club,o.id))throw Error(`예약 후 남은 예산이 부족합니다. 사용 가능 ${money(Math.max(0,freeBudget(g,club,o.id)))}`);
 g.offerBook=reviseOffer(g.offerBook,o.id,g.day,{...o.terms,wage:salary,years},{budget:0,cash:g.career.sandbox?0:fee}).book;return g;
}
export function signExtension(g:Game,offerId:string):Game{
 const club=myClub(g),o=g.offerBook?.offers.find(o=>o.id===offerId&&o.club===club.id&&talkKind(o)==='extension');if(!o||o.status!=='agreed')throw Error('합의된 제안만 계약할 수 있습니다.');
 const before=club.budget;g.offerBook=completeOffer(g.offerBook,o.id,g.day).book;extendContract(g,o.target,o.terms.wage,o.terms.years,true);
 recordCheck(g,o.id,`재계약 · ${name(g,o.target)}`,g.career.sandbox?0:extensionFee(o.terms.wage,o.terms.years),before,o.terms.wage);
 g.news.unshift({date:g.day,text:`재계약 · ${name(g,o.target)} · ${o.terms.years}년, 연봉 ${money(o.terms.wage)}`});return g;
}
/** Daily: proposals whose players moved close, due answers are given (other club or player), using MK-04 prices. */
export function processTalks(g:Game):Game{
 const book0=g.offerBook;if(!book0?.offers.some(o=>o.seller!=='FA'&&isOpen(o)))return g;
 let book:OfferBook=book0;const club=g.career.clubJob;
 const say=(o:Offer,text:string)=>{if(o.club===club)g.news.unshift({date:g.day,text});};
 for(const o of book.offers.filter(o=>o.seller!=='FA'&&isOpen(o))){
  const kind=talkKind(o);
  if(kind==='trade'){const d=packageOf(g,o);const lost=!d||d.in.some(id=>g.players.find(p=>p.id===id)?.team!==o.seller),gone=!d||d.out.some(id=>g.players.find(p=>p.id===id)?.team!==o.club);
   const shut=!tradeOpen(g,(g.teams.find(t=>t.id===o.club)?.league||'GLB') as never);
   if(lost||gone||shut){const reason:OfferReason=shut?'window-closed':lost?'signed-elsewhere':'target-gone';book=closeTarget(book,o.target,g.day,reason,undefined,undefined);say(o,`트레이드 제안 종료 · ${talkReason(reason)}`);continue;}}
  if(kind==='extension'&&g.players.find(p=>p.id===o.target)?.team!==o.club){book=closeTarget(book,o.target,g.day,'target-gone');say(o,`재계약 제안 종료 · ${name(g,o.target)}`);}
 }
 g.offerBook=book;
 for(const o of (g.offerBook.offers||[]).filter(o=>o.seller!=='FA'&&o.status==='pending'&&o.deadline<=g.day)){
  const kind=talkKind(o);
  if(kind==='trade'){const d=packageOf(g,o)!,q=tradeQuote(g,o.seller,d.out,d.in,d.cash);
   const give=g.players.filter(p=>d.out.includes(p.id)),get=g.players.filter(p=>d.in.includes(p.id));
   const blocked:OfferReason|undefined=!validRoster(g,o.seller,get,give)?'squad-thin':undefined;
   const rivalBid=d.in.flatMap(id=>rivalOffers(g,id)).sort((a,b)=>b.score-a.score)[0];
   const v=evaluateBid({value:q.value,ask:q.ask,round:o.round,reason:'below-ask',blocked,rival:rivalBid?{value:rivalBid.score*q.ask/Math.max(1,askingPrice(g,g.players.find(p=>p.id===rivalBid.target)!).ask),club:rivalBid.buyer}:undefined});
   g.offerBook=respondOffer(g.offerBook,o.id,g.day,v.type==='accept'?{type:'accept'}:v.type==='counter'?{type:'counter',terms:{...o.terms,fee:Math.ceil((d.cash+v.ask-q.value)/10000)*10000},reason:v.reason}:{type:'reject',reason:v.reason,rival:v.rival}).book;
   const short=g.teams.find(t=>t.id===o.seller)?.short||o.seller;
   say(o,v.type==='accept'?`트레이드 합의 · ${short} · 7일 안에 서명하세요`:v.type==='counter'?`트레이드 역제안 · ${short} · 현금 ${money(Math.ceil((d.cash+v.ask-q.value)/10000)*10000)} 요구`:`트레이드 거절 · ${short} · ${talkReason(v.reason)}`);
  }else{const p=g.players.find(p=>p.id===o.target);if(!p)continue;
   const ask=extensionAsk(g,p,o.terms.years),mood=g.desk?.mood?.[p.id]||0;
   const asked=[...o.history].reverse().find(h=>h.event==='countered')?.terms?.wage;
   const v=mood<=-2?{type:'reject' as const,reason:'player-unwilling' as OfferReason}:asked!==undefined&&o.terms.wage>=asked?{type:'accept' as const}:evaluateBid({value:o.terms.wage,ask,round:o.round,reason:'wage-low'});
   g.offerBook=respondOffer(g.offerBook,o.id,g.day,v.type==='accept'?{type:'accept'}:v.type==='counter'?{type:'counter',terms:{...o.terms,wage:v.ask},reason:v.reason}:{type:'reject',reason:v.reason}).book;
   say(o,v.type==='accept'?`재계약 합의 · ${p.name} · 7일 안에 서명하세요`:v.type==='counter'?`재계약 역제안 · ${p.name} · 연봉 ${money(v.ask)} 요구`:`재계약 거절 · ${p.name} · ${talkReason(v.reason)}`);
  }
 }
 // forget the packages of proposals the ledger no longer keeps
 const d=g.desk;if(d?.deals){const keep=new Set((g.offerBook?.offers||[]).map(o=>o.id));for(const k of Object.keys(d.deals))if(!keep.has(k))delete d.deals[k];}
 g.news=g.news.slice(0,300);return g;
}
export const tradeDeadlineSoon=(g:Game,o:Offer)=>!!o.deadline&&o.deadline<=addDays(g.day,2);

// Only a manager can opt in. Read every outstanding reservation again after each signature.
export function runMandates(g:Game):Game{
 if(!g.delegation?.rules||g.career?.mode!=='manager')return g;
 const club=g.career.clubJob;if(!club)return g;
 review43(g);
 const current=()=>(g.offerBook?.offers||[]).filter(o=>o.club===club&&['pending','countered','agreed'].includes(o.status));
 for(const item of current()){
  const o=current().find(v=>v.id===item.id&&v.target===item.target&&v.status==='agreed');
  if(!o||o.target.startsWith('staff:'))continue;
  const move=talkKind(o)==='trade',task=move?'move':talkKind(o)==='extension'&&g.delegation.rules.renew?'renew':'sign';
  if(!g.delegation?.rules?.[task])continue;
  const p=g.players.find(p=>p.id===o.target);if(!p)continue;
  const other=current().filter(y=>y!==o).reduce((a,y)=>a+y.reserve.cash,0);
  const due=o.reserve.cash,cash=g.teams.find(t=>t.id===club)?.budget??-1,years=o.terms.years,wage=o.terms.wage;
  const x={id:o.id,date:g.day,until:o.expires||o.deadline,person:p.name,cash,due,other,wage,old:p.salary,years,total:due+wage*Math.max(0,years-(talkKind(o)==='fa'?1:0)),eligible:healthAvailable(g,p)&&!(p.injuryUntil>g.day)&&(!move||!!packageOf(g,o)?.in.every(id=>g.players.some(y=>y.id===id&&y.team===o.seller&&!(y.injuryUntil>g.day)&&healthAvailable(g,y))))};
  const decision=evaluate(g.delegation,task,x);
  if(decision!=='auto'){recordDecision(g.delegation,task,x,decision);continue;}
  try{const copy=structuredClone(g);
    if(move)signTrade(copy,o.id);else if(talkKind(o)==='fa')signFreeAgentDeal(copy,o.id);else signExtension(copy,o.id);
    Object.assign(g,copy);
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
 if(g.career.clubJob!==club)return [];
 const end=new Date(Date.UTC(g.year+1,2,0)).toISOString().slice(0,10);
 for(const p of g.players){
  if(p.team!==club||p.contractEnd>g.year||p.internationalOnly||p.contract?.status==='restricted'||!(p.level==='active'||p.level==='IL'||p.forty)||!soon(end,120)||p.injuryUntil>g.day)continue;
  const wage=extensionAsk(g,p,years),fee=extensionFee(wage,years);
  add(p,end,wage,years,fee,budget,fee+wage*years,()=>offerExtension(g,p.id,wage,years),'sent');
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

