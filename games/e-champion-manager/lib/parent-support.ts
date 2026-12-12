// Parent-company support coupons, e-Champion side (spec: support-coupon-spec.md; shared helper: parent-support-client.ts).
// Sports Empire issues a coupon for this owner career; the owner accepts or declines it here. The receipt goes into
// state.parentSupport in the same save as the money, so a coupon is never accepted twice and Sports Empire can read
// the outcome. Nothing here writes Sports Empire's save.
import {ensureParentSupport,claimCoupon,declineCoupon,visibleCoupons,claimBlock,type ClubContext,type SupportCoupon,type SupportFeed,type SupportEffect} from './parent-support-client';
import {SUPPORT_EDITION} from './support-edition';
import {postMoney,ensureFinance} from './finance';
import {capitalBasis} from './empire-state';
import type {GameState} from './types';

export const SUPPORT_GAME='e-champion-manager';
/** Facility keys this game understands (the keys of state.facilities, as Sports Empire sees them in the snapshot). */
export const SUPPORT_FACILITIES=['training','analysis','academy','wellness'] as const;
export type SupportDeal={id:string;company:string;payments:number[];paid:number;startYear:number};
export function supportContext(s:GameState):ClubContext{return {edition:SUPPORT_EDITION,game:SUPPORT_GAME,mode:s.sandbox?'sandbox':'player',slot:s.slot,clubId:s.club,owned:s.mode==='owner',facilityKeys:SUPPORT_FACILITIES};}
/** Coupons to show for this save (none for manager careers, other slots, clubs, modes or editions, or ones already answered). */
export function supportOffers(s:GameState,feed:SupportFeed|null){if(!feed)return [];return visibleCoupons(feed,supportContext(s),s.parentSupport&&typeof s.parentSupport==='object'?ensureParentSupport({parentSupport:clone(s.parentSupport)}):undefined).map(c=>({coupon:c,blocked:claimBlock(c,supportContext(s))}));}
const clone=<T,>(x:T):T=>JSON.parse(JSON.stringify(x));
const week=(s:GameState)=>Math.floor(s.day/7)+1;
function apply(s:GameState,effect:SupportEffect,company:string,id:string){
 ensureFinance(s);const who=company||'모기업';
 if(effect.kind==='capital'){
  // owner's equity: the money raises the capital basis too, so it is never paid back out as a dividend
  s.empireCapitalBasis=capitalBasis(s)+effect.amount;postMoney(s,effect.amount,who+' 구단주 출자','support');
 }else if(effect.kind==='sponsor'){
  const deal:SupportDeal={id,company:who,payments:effect.payments,paid:1,startYear:s.year};
  s.supportDeals=[...(s.supportDeals||[]),deal].slice(-20);postMoney(s,effect.payments[0],who+' 계열사 스폰서 (1/'+effect.payments.length+')','sponsor');
 }else{
  const funds=s.supportFunds||(s.supportFunds={});funds[effect.facilityKey]=(funds[effect.facilityKey]||0)+effect.amount;
 }
}
/** Accept a coupon: the feed is the one just read again from the runtime, so an expired or withdrawn coupon fails. */
export function acceptSupport(s:GameState,coupon:SupportCoupon,feed:SupportFeed){
 if(!supportOffers(s,feed).some(o=>o.coupon.id===coupon.id))throw Error('이 지원 약정은 더 이상 이행 수령할 수 없습니다. 목록을 새로 고치세요.');
 const ps=ensureParentSupport(s as {parentSupport?:unknown});
 const effect=claimCoupon(ps,coupon,supportContext(s),{week:week(s),feed});
 apply(s,effect,feed.issuer.company,coupon.id);
 s.news.unshift({day:s.day,text:(feed.issuer.company||'모기업')+' 지원 약정 이행 수령'});s.news=s.news.slice(0,100);
 return effect;
}
export function refuseSupport(s:GameState,coupon:SupportCoupon,feed:SupportFeed){
 if(!supportOffers(s,feed).some(o=>o.coupon.id===coupon.id))throw Error('이 지원 약정은 더 이상 이행 수령할 수 없습니다. 목록을 새로 고치세요.');
 declineCoupon(ensureParentSupport(s as {parentSupport?:unknown}),coupon,supportContext(s),{week:week(s)});
}
/** New season: each group sponsor deal pays its next instalment (the first one was paid when it was accepted). */
export function paySupportDeals(s:GameState){
 for(const d of s.supportDeals||[]){if(d.paid>=d.payments.length)continue;const amount=d.payments[d.paid];d.paid++;postMoney(s,amount,d.company+' 계열사 스폰서 ('+d.paid+'/'+d.payments.length+')','sponsor');}
 if(s.supportDeals)s.supportDeals=s.supportDeals.filter(d=>d.paid<d.payments.length||d.startYear+d.payments.length>=s.year-1);
}
/** Facility build: the earmarked support money is used first, the club pays the rest. */
export function facilityFund(s:GameState,key:string){return Math.max(0,Math.floor(s.supportFunds?.[key]||0));}
export function useFacilityFund(s:GameState,key:string,cost:number){const use=Math.min(cost,facilityFund(s,key));if(use>0){s.supportFunds![key]-=use;postMoney(s,use,'모기업 시설 지원금 사용','support');}return use;}
/** Server side of owner equity: capital coupons claimed in `next` but not in `old` that the feed (read again on the
 * server) still offers to `old` with the same amount. The careers route adds this to the stored capital basis. */
export function newCapitalClaims(old:GameState,next:GameState,feed:SupportFeed|null){
 const before=new Set((old.parentSupport?.receipts||[]).map(r=>r.id)),fresh=(ensureParentSupport({parentSupport:clone(next.parentSupport)}).receipts).filter(r=>r.status==='claimed'&&r.purpose==='capital'&&!before.has(r.id));
 if(!fresh.length||!feed||old.club!==next.club||old.slot!==next.slot)return 0;
 const open=supportOffers(old,feed);let sum=0;
 for(const r of fresh){const o=open.find(x=>x.coupon.id===r.id&&!x.blocked&&x.coupon.purpose==='capital');if(o&&r.amount===o.coupon.amount)sum+=o.coupon.amount;}
 return sum;
}
/** Only worth reading the feed on save when the save claims a coupon the stored one has not. */
export function claimsNewCapital(old:GameState,next:GameState){const before=new Set((old.parentSupport?.receipts||[]).map(r=>r.id));return (next.parentSupport?.receipts||[]).some(r=>r&&r.status==='claimed'&&r.purpose==='capital'&&!before.has(r.id));}
