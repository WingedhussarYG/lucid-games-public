// Parent-company support coupons, Pit Manager side (spec: support-coupon-spec.md; shared helper: parent-support-client.ts).
// The receipts live in the game root `parentSupport`; Sports Empire reads only {id,status} from them. The sponsor
// instalments still to come and the money earmarked for facilities are kept next to them (game-specific fields).
import type {Facility,Game} from './types';
import {FACILITIES} from './data';
import {claimCoupon,declineCoupon,ensureParentSupport,visibleCoupons,type ClubContext,type ParentSupport,type SupportCoupon,type SupportEdition,type SupportFeed} from './parent-support-client';
export const EDITION:SupportEdition='public';
export const GAME_ID='pit-manager';
export type PitSupport=ParentSupport&{/** Group sponsor deals: instalments for the coming seasons. */sponsors?:{id:string;company:string;remaining:number[]}[];/** Facility coupons: money that only pays for building work on that facility. */facilityFunds?:Partial<Record<Facility,number>>};
type Credit=(amount:number,label:string,equity:boolean)=>void;
export function supportContext(g:Game,slot:number):ClubContext{return {edition:EDITION,game:GAME_ID,mode:g.career.sandbox?'sandbox':'player',slot,clubId:g.teamId,owned:g.career.mode==='owner'&&!g.boardTrust?.job,facilityKeys:Object.keys(FACILITIES)};}
export function pitSupport(g:Game):PitSupport{return ensureParentSupport(g as {parentSupport?:unknown}) as PitSupport;}
export function supportList(g:Game,slot:number,feed:SupportFeed|null){return visibleCoupons(feed,supportContext(g,slot),(g as {parentSupport?:ParentSupport}).parentSupport);}
/** Claim or decline one coupon that the runtime's feed still lists for this save. `credit` adds money to the club (owner's equity or income). */
export function settleSupport(g:Game,slot:number,feed:SupportFeed|null,id:string,action:'claim'|'decline',credit:Credit,news:(text:string)=>void){
 const coupon=supportList(g,slot,feed).find(c=>c.id===id);if(!coupon)throw Error('이 지원 약정은 더 이상 이행받을 수 없습니다. 목록을 새로 고치세요.');
 const ctx=supportContext(g,slot),ps=pitSupport(g),week=feed?.issuer.week,company=feed?.issuer.company||'모기업';
 if(action==='decline'){declineCoupon(ps,coupon,ctx,{week});news(`${company} 지원 ${amountText(coupon)}을 사양했습니다.`);return coupon;}
 const effect=claimCoupon(ps,coupon,ctx,{week,feed:feed??undefined});
 if(effect.kind==='capital'){credit(effect.amount,'모기업 지원 출자',true);news(`${company} 출자 ${amountText(coupon)}이 운영 자본에 들어왔습니다.`);}
 else if(effect.kind==='sponsor'){const [first,...rest]=effect.payments;credit(first,'모기업 계열사 스폰서',false);if(rest.length)(ps.sponsors??=[]).push({id:coupon.id,company,remaining:rest});news(`${company} 계열사 스폰서 ${effect.years}년 계약 · 올해 ${first.toLocaleString('en-US')} ${coupon.currency}`);}
 else{const key=effect.facilityKey as Facility,funds=ps.facilityFunds??={};funds[key]=(funds[key]??0)+effect.amount;news(`${company} 시설 지원 ${amountText(coupon)} · ${FACILITIES[key]} 공사 예산에 적립했습니다.`);}
 return coupon;
}
const amountText=(c:SupportCoupon)=>`${c.amount.toLocaleString('en-US')} ${c.currency}`;
/** New season: the next instalment of every group sponsor deal. */
export function supportSeason(g:Game,credit:Credit){const ps=(g as {parentSupport?:PitSupport}).parentSupport;if(!ps?.sponsors?.length)return;for(const s of ps.sponsors){const pay=s.remaining.shift();if(pay)credit(pay,'모기업 계열사 스폰서',false);}ps.sponsors=ps.sponsors.filter(s=>s.remaining.length);}
/** Building work on a facility first uses the money a facility coupon earmarked for it. Returns the amount used. */
export function useFacilityFund(g:Game,facility:Facility,cost:number){const funds=(g as {parentSupport?:PitSupport}).parentSupport?.facilityFunds;const have=funds?.[facility]??0,used=Math.min(have,cost);if(funds&&used>0){funds[facility]=have-used;if(!funds[facility])delete funds[facility];}return used;}
export const facilityFund=(g:Game,facility:Facility)=>(g as {parentSupport?:PitSupport}).parentSupport?.facilityFunds?.[facility]??0;
