// Backlog MK-02 (rest): staged trade negotiation for AGL trades on the shared offer ledger (offer-ledger.ts).
// Football trades are club-to-club (no personal terms), so a talk has one stage, 'club', negotiated in up to three
// rounds: the user proposes a package (a player and/or a pick), the other club answers on the deadline (3 days) with
// accept, a counter (the value it wants) or a rejection with a reason. An agreed talk must be completed within 7 days;
// completion runs the normal trade (cap, roster limits, dead cap, window) at the agreed price.
// - Reservation: while a talk is open it holds the cap room the trade would use (incoming salary minus outgoing), so
//   free-agent offers and other talks cannot spend it twice; the same player or pick cannot be in two open talks.
// - Competing offers: computer clubs' bids for the same player (management.offers) compete; a clearly better rival bid
//   wins ('rival-better') and that club's trade goes through. A player traded elsewhere closes the talk ('signed-elsewhere').
// - Prices come from MK-04 (trade-value.ts): the same function prices AI bids.
import {z} from 'zod';
import type {Game,Player} from './football-types';
import {news,teamOf} from './football-common';
import {capBreakdown} from './football-cap';
import {competingOffers,executeTrade,tradeFeasible,tradingOpen,valuePick} from './football-transactions';
import {packageValue,tradePrice} from './trade-value';
import {DEFAULT_OFFER_RULES,closeTarget,completeOffer,dueOffers,evaluateBid,expireOffers,isOpen,openOffers,reservedTotals,respondOffer,reviseOffer,submitOffer,withdrawOffer,type Offer,type OfferBook} from './offer-ledger';
import {offerBookSchema} from './fa-offers';
export {STATUS_LABEL,REASON_LABEL,isOpen,type Offer} from './offer-ledger';

export type Package={give:string|null;pick:string|null};
export type TradeTalks={v:1;book:OfferBook;pkg:Record<string,Package>};
export const tradeTalksSchema=z.object({v:z.literal(1),book:offerBookSchema,pkg:z.record(z.object({give:z.string().max(150).nullable(),pick:z.string().max(150).nullable()}))});
const STAGES=['club'];
const talks=(g:Game):TradeTalks=>g.tradeTalks||{v:1,book:{v:1,seq:0,offers:[]},pkg:{}};
const save=(g:Game,book:OfferBook,pkg=talks(g).pkg)=>{const live=new Set(book.offers.map(o=>o.id));g.tradeTalks={v:1,book,pkg:Object.fromEntries(Object.entries(pkg).filter(([id])=>live.has(id)))};};
const userClub=(g:Game)=>{if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(g.career.mode==='owner')throw Error('구단 운영 모드에서는 선수 영입을 감독과 스카우트진에 맡기세요.');if(!g.career.job||g.career.job!==g.teamId)throw Error('먼저 팀에 부임하세요.');const t=teamOf(g);if(t.league!=='AGL')throw Error('현재 다른 AGL 구단 소속 선수를 선택하세요.');return t;};
/** Cap room the trade would use (never negative) — the reservation of an open talk. */
const capNeed=(target:Player,give?:Player)=>Math.max(0,target.salary-(give?.salary||0));
/** Cap room left after this club's open free-agent offers and trade talks. */
export function capRoom(g:Game,except?:string){
 if(g.career.sandbox)return Infinity;
 const fa=reservedTotals(g.faOffers,g.teamId).budget,tr=reservedTotals(talks(g).book,g.teamId,except).budget,cap=capBreakdown(g,g.teamId);
 return Math.max(0,cap.limit-cap.total-fa-tr);
}
const committed=(g:Game,except?:string)=>{const used=new Set<string>();for(const o of openOffers(talks(g).book,{club:g.teamId}))if(o.id!==except){const k=talks(g).pkg[o.id];if(k?.give)used.add(k.give);if(k?.pick)used.add(k.pick);}return used;};
function resolve(g:Game,targetId:string,pkg:Package,except?:string){
 const target=g.players.find(p=>p.id===targetId);
 if(!target||target.team===g.teamId||!g.teams.some(t=>t.id===target.team&&t.league==='AGL'))throw Error('현재 다른 AGL 구단 소속 선수를 선택하세요.');
 const give=pkg.give?g.players.find(p=>p.id===pkg.give&&p.team===g.teamId):undefined,pick=pkg.pick?g.picks.find(p=>p.id===pkg.pick&&p.owner===g.teamId&&!p.player&&p.year>=Number(g.day.slice(0,4))):undefined;
 if(pkg.give&&!give||pkg.pick&&!pick)throw Error('보유 선수와 사용 가능한 지명권만 제안하세요.');
 if(!give&&!pick)throw Error('선수나 지명권을 제안하세요.');
 const used=committed(g,except);if(give&&used.has(give.id)||pick&&used.has(pick.id))throw Error('다른 진행 중인 트레이드 협상에 이미 넣은 선수·지명권입니다.');
 return {target,give,pick,value:packageValue(g,target.team,give,pick?.round,valuePick)};
}
const termsOf=(target:Player,value:number)=>({fee:value,wage:target.salary,years:target.contractEnd,bonus:0});
/** Propose a package for a player of another AGL club. Nothing moves until the user completes an agreed talk. */
export function submitTrade(g:Game,targetId:string,pkg:Package):Game{
 userClub(g);if(!tradingOpen(g))throw Error('현재는 AGL 트레이드 기간이 아닙니다.');
 const r=resolve(g,targetId,pkg),need=capNeed(r.target,r.give);
 if(need>capRoom(g))throw Error('예약 후 남은 연봉 상한 공간이 부족합니다.');
 const res=submitOffer(talks(g).book,{club:g.teamId,target:r.target.id,seller:r.target.team,day:g.day,terms:termsOf(r.target,r.value),reserve:{budget:need,cash:0},stages:STAGES});
 save(g,res.book,{...talks(g).pkg,[res.offer.id]:{give:pkg.give,pick:pkg.pick}});return g;
}
/** Answer a counter (or improve a pending proposal) with a new package: a new round, at most three. */
export function reviseTrade(g:Game,id:string,pkg:Package):Game{
 userClub(g);const o=talks(g).book.offers.find(x=>x.id===id);if(!o)throw Error('제안을 찾을 수 없습니다.');
 const r=resolve(g,o.target,pkg,id),need=capNeed(r.target,r.give);if(need>capRoom(g,id))throw Error('예약 후 남은 연봉 상한 공간이 부족합니다.');
 const res=reviseOffer(talks(g).book,id,g.day,termsOf(r.target,r.value),{budget:need,cash:0});save(g,res.book,{...talks(g).pkg,[id]:{give:pkg.give,pick:pkg.pick}});return g;
}
export function withdrawTrade(g:Game,id:string):Game{userClub(g);save(g,withdrawOffer(talks(g).book,id,g.day).book);return g;}
/** Complete an agreed talk: the trade itself (cap, roster, window checks) and the ledger close in one update. */
export function completeTrade(g:Game,id:string):Game{
 userClub(g);const o=talks(g).book.offers.find(x=>x.id===id),k=talks(g).pkg[id];if(!o||o.status!=='agreed'||!k)throw Error('합의된 제안만 계약할 수 있습니다.');
 executeTrade(g,g.teamId,o.target,k.give,k.pick,false,true);
 let book=completeOffer(talks(g).book,id,g.day).book;
 // The players and picks that left can no longer be in other talks.
 for(const x of openOffers(book,{club:g.teamId})){const q=talks(g).pkg[x.id];if(q&&(q.give&&q.give===k.give||q.pick&&q.pick===k.pick))book=closeTarget(book,x.target,g.day,'rules');}
 save(g,book);return g;
}
/** The other club's answer, by the same rules for every bidder: MK-04 price, a better rival bid, roster and cap rules. */
function answer(g:Game,o:Offer):{type:'accept'}|{type:'counter';ask:number}|{type:'reject';reason:import('./offer-ledger').OfferReason;rival?:string}{
 const k=talks(g).pkg[o.id],target=g.players.find(p=>p.id===o.target);
 const give=k?.give?g.players.find(p=>p.id===k.give&&p.team===g.teamId):undefined,pick=k?.pick?g.picks.find(p=>p.id===k.pick&&p.owner===g.teamId&&!p.player):undefined;
 if(!target||target.team!==o.seller)return {type:'reject',reason:'target-gone'};
 if(k?.give&&!give||k?.pick&&!pick)return {type:'reject',reason:'rules'};
 if(!tradeFeasible(g,g.teamId,target,give,g.career.sandbox))return {type:'reject',reason:'rules'};
 // A club does not give up its only starter-calibre player at a position without a player back at that position.
 const mates=g.players.filter(p=>p.team===target.team&&p.pos===target.pos&&p.id!==target.id&&p.status!=='IR');
 if(!mates.length&&give?.pos!==target.pos)return {type:'reject',reason:'squad-thin'};
 const value=packageValue(g,target.team,give,pick?.round,valuePick),price=tradePrice(g,target),best=competingOffers(g,target.id).filter(x=>x.buyer!==g.teamId)[0];
 const v=evaluateBid({value,ask:price.ask,floor:price.floor,round:o.round,rival:best?{value:best.value,club:best.buyer}:undefined,reason:'below-ask'});
 return v.type==='counter'?{type:'counter',ask:v.ask}:v;
}
/** Daily: close talks whose player is gone, answer due talks, close everything when the window shuts, expire the rest. */
export function processTradeTalks(g:Game){
 if(!g.tradeTalks?.book.offers.length)return;
 let book=talks(g).book;
 if(!tradingOpen(g)){for(const o of openOffers(book))book=closeTarget(book,o.target,g.day,'window-closed');save(g,book);return;}
 for(const o of openOffers(book)){const p=g.players.find(x=>x.id===o.target);if(!p||p.team!==o.seller)book=closeTarget(book,o.target,g.day,p&&p.team!==o.seller?'signed-elsewhere':'target-gone',undefined,p?.team);}
 save(g,book);
 for(const o of dueOffers(talks(g).book,g.day)){
  const p=g.players.find(x=>x.id===o.target)!,v=answer(g,o),seller=teamOf(g,o.seller).short;
  if(v.type==='reject'&&v.reason==='rival-better'&&v.rival){
   const bid=competingOffers(g,o.target).find(x=>x.buyer===v.rival);
   save(g,respondOffer(talks(g).book,o.id,g.day,{type:'reject',reason:'rival-better',rival:v.rival}).book);
   if(bid)try{executeTrade(g,bid.buyer,bid.player,bid.givePlayer,bid.givePick,true);save(g,closeTarget(talks(g).book,o.target,g.day,'signed-elsewhere',undefined,bid.buyer));}catch{/* The rival's package no longer clears the rules; the talk stays rejected. */}
   news(g,`${seller}: ${p?.name} 트레이드 협상 결렬 · 다른 구단의 조건을 택했습니다.`);continue;
  }
  if(v.type==='counter'){save(g,respondOffer(talks(g).book,o.id,g.day,{type:'counter',terms:{...o.terms,fee:v.ask},reason:'below-ask'}).book);news(g,`${seller}: ${p?.name} 트레이드 역제안 · 요구 가치 ${v.ask}점`);continue;}
  save(g,respondOffer(talks(g).book,o.id,g.day,v.type==='accept'?{type:'accept'}:{type:'reject',reason:v.reason}).book);
  news(g,v.type==='accept'?`${seller}: ${p?.name} 트레이드 합의 · ${DEFAULT_OFFER_RULES.completeDays}일 안에 확정하세요.`:`${seller}: ${p?.name} 트레이드 제안 거절`);
 }
 save(g,expireOffers(talks(g).book,g.day).book);
}
export const myTalks=(g:Game)=>talks(g).book.offers.filter(o=>o.club===g.teamId).slice().sort((a,b)=>Number(isOpen(b))-Number(isOpen(a))||b.created.localeCompare(a.created));
export const packageOf=(g:Game,id:string)=>talks(g).pkg[id];
export const talkFor=(g:Game,player:string)=>openOffers(talks(g).book,{club:g.teamId,target:player})[0];
/** A club answered one of the user's talks today (stops "to the next event", like free-agent answers). */
export const tradeAnsweredToday=(g:Game)=>myTalks(g).some(o=>(o.status==='countered'||o.status==='agreed')&&o.history.at(-1)?.day===g.day);
export const reservedCap=(g:Game)=>reservedTotals(talks(g).book,g.teamId).budget;
