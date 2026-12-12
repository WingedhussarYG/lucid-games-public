// Parent-company support coupons, receiving side (spec: support-coupon-spec.md; shared checks in parent-support-client.ts).
// Sports Empire issues a coupon; the owner of this club accepts or declines it here. The receipt and the money land in
// this save in the same write. Booking: capital is the owner's equity (cash book 'capital'), a sponsor deal is season
// income ('sponsor'), facility money is held for one facility and booked as equity when that facility is built.
import type {Game,Team} from './baseball-types';
import {recordCash} from './accounting';
import {EDITION} from './support-edition';
import {SUPPORT_GAME,FACILITY_KEYS,paySponsors,type FacilityKey,type SponsorDeal,type ParentSupportState} from './support-ledger';
import {ensureParentSupport,claimCoupon,declineCoupon,visibleCoupons,claimBlock,SupportError,type ClubContext,type SupportCoupon,type SupportFeed,type SupportReceipt} from './parent-support-client';

/** The open save as the coupon contract sees it. Only an owner career that runs its club can receive anything. */
export function supportContext(g:Game,slot:number):ClubContext{
 return {edition:EDITION,game:SUPPORT_GAME,mode:g.career?.sandbox?'sandbox':'player',slot,clubId:g.teamId,owned:g.career?.mode==='owner'&&g.career.clubJob===g.teamId,facilityKeys:FACILITY_KEYS};
}
/** Keeps sponsor deals and facility money when the shared helper has to rebuild a damaged receipt list. */
export function supportState(g:Game):ParentSupportState{
 const old=g.parentSupport as ParentSupportState|undefined,ps=ensureParentSupport(g as {parentSupport?:unknown}) as ParentSupportState;
 if(old&&ps!==old){if(old.sponsors)ps.sponsors=old.sponsors;if(old.funds)ps.funds=old.funds;}
 return ps;
}
export const pendingCoupons=(g:Game,slot:number,feed:SupportFeed|null)=>visibleCoupons(feed,supportContext(g,slot),g.parentSupport);
const club=(g:Game):Team=>{const t=g.teams.find(t=>t.id===g.teamId);if(!t)throw Error('구단 정보를 찾지 못했습니다.');return t;};
const fail=(e:unknown):never=>{if(e instanceof SupportError)throw Error(e.code==='duplicate'?'이미 처리한 지원 약정입니다.':e.code==='unknown-facility'?'이 게임에 없는 시설이라 수령할 수 없습니다. 거절하면 모기업에 반환됩니다.':e.code==='not-claimable'?'만료된 지원 약정입니다.':'이 커리어에서 받을 수 없는 지원 약정입니다.');throw e;};
/**
 * Accept one coupon. `feed` must be read again just before this call; the coupon is applied only while it is still
 * listed there for this save, so a coupon is never applied twice (the receipt list also refuses a repeated id).
 */
export function acceptSupport(g:Game,slot:number,coupon:SupportCoupon,feed:SupportFeed){
 if(g.match)throw Error('진행 중인 경기를 먼저 마치세요.');
 const ctx=supportContext(g,slot),ps=supportState(g);
 if(!visibleCoupons(feed,ctx,ps).some(c=>c.id===coupon.id))throw Error('이 지원은 더 이상 수령할 수 없습니다. 목록을 새로 고칩니다.');
 let effect;try{effect=claimCoupon(ps,coupon,ctx,{week:feed.issuer.week,feed});}catch(e){return fail(e);}
 const t=club(g),company=feed.issuer.company.slice(0,120),sandbox=!!g.career?.sandbox;
 if(effect.kind==='capital'){if(!sandbox)t.budget+=effect.amount;recordCash(g,effect.amount,'capital','모기업 지원 출자',true);}
 else if(effect.kind==='sponsor'){const deal:SponsorDeal={id:coupon.id,company,payments:effect.payments,paid:0,start:g.year};(ps.sponsors??=[]).push(deal);paySponsors(g);}
 else{const key=effect.facilityKey as FacilityKey,funds=ps.funds??={};funds[key]=(funds[key]||0)+effect.amount;}
 g.news.unshift({date:g.day,text:`모기업 지원 수령 · ${company}`});g.news=g.news.slice(0,80);
 return g;
}
export function declineSupport(g:Game,slot:number,coupon:SupportCoupon,feed:SupportFeed){
 const ctx=supportContext(g,slot),ps=supportState(g);
 if(!visibleCoupons(feed,ctx,ps).some(c=>c.id===coupon.id))throw Error('이 지원은 더 이상 수령할 수 없습니다. 목록을 새로 고칩니다.');
 try{declineCoupon(ps,coupon,ctx,{week:feed.issuer.week});}catch(e){return fail(e);}
 return g;
}
export const receiptOf=(g:Game,id:string):SupportReceipt|undefined=>(g.parentSupport as ParentSupportState|undefined)?.receipts.find(r=>r.id===id);
export {claimBlock};
export {SUPPORT_GAME,FACILITY_KEYS,parentSupportSchema,paySponsors,facilityFund,drawFacilityFund,sponsorSchedule,type FacilityKey,type SponsorDeal,type ParentSupportState} from './support-ledger';
