// Parent-company support coupons, receiving side (support-coupon-spec v1). The shared helper
// (parent-support-client.ts, copied unchanged) checks the feed and records receipts; this file applies the money to the
// club: capital = the owner's equity contribution, sponsor = a yearly group sponsorship, facility = a building fund.
// Sports Empire's save is only read (env.PARENT_SUPPORT); the receipts in this save are what Sports Empire reads back.
import {z} from 'zod';
import type {Game,Team} from './football-types';
import {EDITION} from './edition';
import {ensureGameOffice,officePort} from './office-adapter';
import {officeEntry} from './club-office';
import {recordCash} from './accounting';
import {news} from './football-common';
import {claimBlock,claimCoupon,declineCoupon,ensureParentSupport,visibleCoupons,weeksLeft,type ClubContext,type SupportCoupon,type SupportFeed,type SupportReceipt,type DividendReceipt} from './parent-support-client';

export const GAME_ID='gridiron-manager';
export type FacilityKey=keyof Team['facilities'];
export const FACILITY_KEYS:FacilityKey[]=['training','medical','scouting','stadium'];
export type SponsorDeal={id:string;team:string;company:string;total:number;years:number;paidYears:number;paid:number;lastYear:number;payments:number[]};
export type ParentSupport={version:1;receipts:SupportReceipt[];sponsors?:SponsorDeal[];funds?:Partial<Record<FacilityKey,number>>;dividends?:DividendReceipt[]};
const money=z.number().finite().min(0).max(1e13);
export const parentSupportSchema=z.object({version:z.literal(1),
 receipts:z.array(z.object({id:z.string().max(120),status:z.enum(['claimed','declined']),week:z.number().finite().optional(),amount:money.optional(),purpose:z.enum(['capital','sponsor','facility']).optional()})).max(400).default([]),
 sponsors:z.array(z.object({id:z.string().max(120),team:z.string().max(150),company:z.string().max(120),total:money,years:z.number().int().min(1).max(5),paidYears:z.number().int().min(0).max(5),paid:money,lastYear:z.number().int(),payments:z.array(money).max(5)})).max(100).optional(),
 funds:z.record(z.enum(['training','medical','scouting','stadium']),money).optional(),
 dividends:z.array(z.object({id:z.string().max(120).regex(/^dv-(pub|prv)-/),kind:z.literal('dividend'),season:z.number().int(),amount:z.number().finite().min(0).max(1e15),currency:z.string().max(5),edition:z.enum(['public','private']),game:z.string().max(60),mode:z.enum(['player','sandbox']),clubId:z.string().max(200),day:z.string().max(20).optional()})).max(60).optional()}).optional();

/** The open save as the helper sees it. Only an owner career holds the club's equity; a manager career sees nothing. */
export const contextOf=(g:Game,slot:number):ClubContext=>({edition:EDITION,game:GAME_ID,mode:g.career.sandbox?'sandbox':'player',slot,clubId:g.teamId,owned:g.career.mode==='owner',facilityKeys:FACILITY_KEYS});
/** Receipts plus this game's own records (sponsor instalments, facility funds), migrated for older saves. */
export function supportState(g:Game):ParentSupport{
 const old=g.parentSupport,keep={sponsors:old?.sponsors,funds:old?.funds};const ps=ensureParentSupport(g as {parentSupport?:unknown}) as ParentSupport;
 if(keep.sponsors&&!ps.sponsors)ps.sponsors=keep.sponsors;if(keep.funds&&!ps.funds)ps.funds=keep.funds;return ps;
}
export type CouponView=SupportCoupon&{weeksLeft:number;blocked:''|'unknown-facility'};
export function couponList(feed:SupportFeed|null,g:Game,slot:number):CouponView[]{
 const ctx=contextOf(g,slot);return feed?visibleCoupons(feed,ctx,supportState(g)).slice(0,20).map(c=>({...c,weeksLeft:weeksLeft(c,feed),blocked:claimBlock(c,ctx)})):[];
}
/** Apply one decision against a freshly read feed. Throws (and changes nothing) when the coupon is no longer offered,
 *  so a repeated or stale claim never pays twice. */
export function decideCoupon(g:Game,feed:SupportFeed,slot:number,id:string,decision:'claim'|'decline'):SupportReceipt{
 const ctx=contextOf(g,slot),ps=supportState(g),c=visibleCoupons(feed,ctx,ps).find(c=>c.id===id);
 if(!c)throw Error('이 지원 약정은 더 이상 이행받을 수 없습니다. 목록을 새로 고치세요.');
 const t=g.teams.find(t=>t.id===g.teamId)!,week=feed.issuer.week,company=feed.issuer.company||'모기업';
 if(decision==='decline'){const r=declineCoupon(ps,c,ctx,{week});news(g,`${t.name}: 모기업 지원 제안을 사양했습니다.`);return r;}
 if(claimBlock(c,ctx))throw Error('이 구단에 없는 시설용 지원입니다. 거절만 할 수 있습니다.');
 const effect=claimCoupon(ps,c,ctx,{week,feed}),o=ensureGameOffice(g),p=officePort(g);
 if(effect.kind==='capital'){o.capitalBasis=(o.capitalBasis??p.balance)+effect.amount;officeEntry(o,p,effect.amount,'capital','모기업 지원 약정 · 구단주 출자');}
 else if(effect.kind==='facility'){const key=effect.facilityKey as FacilityKey,funds=ps.funds??={};funds[key]=(funds[key]||0)+effect.amount;}
 else{const deals=ps.sponsors??=[];deals.push({id:c.id,team:t.id,company,total:effect.amount,years:effect.years,paidYears:1,paid:effect.payments[0],lastYear:g.year,payments:effect.payments});officeEntry(o,p,effect.payments[0],'sponsor',`계열사 스폰서 계약 1년차 · ${company}`);}
 news(g,`${t.name}: 모기업 지원 약정 이행분을 받았습니다 (${effect.kind==='capital'?'구단주 출자':effect.kind==='sponsor'?'계열사 스폰서 계약':'시설 투자 지원'}).`);
 return ps.receipts[ps.receipts.length-1];
}
/** Pay the next instalment of every group sponsorship once per new season. */
export function settleSponsorSeason(g:Game){
 const s=g.parentSupport;if(!s?.sponsors?.length)return;
 for(const d of s.sponsors){if(d.paidYears>=d.years||d.lastYear>=g.year)continue;const t=g.teams.find(t=>t.id===d.team);if(!t)continue;
  const amount=d.payments[d.paidYears]??0;d.paidYears++;d.paid+=amount;d.lastYear=g.year;if(!amount)continue;
  t.budget+=amount;recordCash(g,amount,'sponsor',`계열사 스폰서 계약 ${d.paidYears}년차 · ${d.company}`,true,t.id);}
 s.sponsors=s.sponsors.filter(d=>d.paidYears<d.years||d.lastYear>=g.year-1).slice(-100);
}
/** Facility upgrades draw on the parent company's building fund before the club's own cash. */
export function useFacilityFund(g:Game,key:FacilityKey,cost:number){const f=g.parentSupport?.funds;if(!f||!f[key])return 0;const used=Math.min(cost,f[key]!);f[key]=f[key]!-used;if(!f[key])delete f[key];return used;}
/** A save written by another window must never drop receipts (they are the only proof Sports Empire reads). */
export function keepReceipts(prior:Game,next:Game){
 const old=prior.parentSupport?.receipts;if(!old?.length)return;const s=supportState(next),have=new Set(s.receipts.map(r=>r.id));
 for(const r of old)if(!have.has(r.id))s.receipts.push(r);
}
