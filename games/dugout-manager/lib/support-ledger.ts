// Parent-company support money already in the save: the stored shape, sponsor installments and facility funds.
// Kept apart from parent-support.ts so the season and facility code never loads the coupon helper (the private fork's
// node test loader runs TypeScript in strip-only mode, which the shared helper's class syntax does not allow).
import {z} from 'zod';
import type {Game} from './baseball-types';
import {recordCash} from './accounting';
import type {ParentSupport} from './parent-support-client';

export const SUPPORT_GAME='dugout-manager';
export const FACILITY_KEYS=['stadium','training','medical','scouting'] as const;
export type FacilityKey=typeof FACILITY_KEYS[number];
export type SponsorDeal={id:string;company:string;payments:number[];paid:number;start:number};
export type ParentSupportState=ParentSupport&{sponsors?:SponsorDeal[];funds?:Partial<Record<FacilityKey,number>>};
const n=z.number().finite(),int=n.int().min(0);
export const parentSupportSchema=z.object({version:z.literal(1),
 receipts:z.array(z.object({id:z.string().min(1).max(120),status:z.enum(['claimed','declined']),week:int.optional(),amount:n.min(0).optional(),purpose:z.enum(['capital','sponsor','facility']).optional()})).max(200),
 sponsors:z.array(z.object({id:z.string().max(120),company:z.string().max(120),payments:z.array(int).min(1).max(5),paid:int.max(5),start:int})).max(30).optional(),
 funds:z.object({stadium:n.min(0).optional(),training:n.min(0).optional(),medical:n.min(0).optional(),scouting:n.min(0).optional()}).optional(),
 dividends:z.array(z.object({id:z.string().max(120).regex(/^dv-(pub|prv)-/),kind:z.literal('dividend'),season:z.number().int(),amount:z.number().finite().min(0).max(1e15),currency:z.string().max(5),edition:z.enum(['public','private']),game:z.string().max(60),mode:z.enum(['player','sandbox']),clubId:z.string().max(200),day:z.string().max(20).optional()})).max(60).optional()});

/** Sponsor installments due by this season (first season on acceptance, then one per new season). */
export function paySponsors(g:Game){
 const ps=g.parentSupport as ParentSupportState|undefined;if(!ps?.sponsors?.length)return;const t=g.teams.find(t=>t.id===g.teamId);if(!t)return;
 for(const d of ps.sponsors)while(d.paid<d.payments.length&&d.start+d.paid<=g.year){const amount=d.payments[d.paid++];if(!g.career?.sandbox)t.budget+=amount;recordCash(g,amount,'sponsor','계열사 스폰서 계약',true);}
 ps.sponsors=ps.sponsors.filter(d=>d.paid<d.payments.length).concat(ps.sponsors.filter(d=>d.paid>=d.payments.length).slice(-10));
}
/** Remaining facility money for one facility; used before the club's own cash when that facility is expanded. */
export const facilityFund=(g:Game,key:string)=>Math.max(0,(g.parentSupport as ParentSupportState|undefined)?.funds?.[key as FacilityKey]||0);
export function drawFacilityFund(g:Game,key:string,price:number){
 const ps=g.parentSupport as ParentSupportState|undefined,have=facilityFund(g,key),used=Math.min(have,price);
 if(!used||!ps?.funds)return 0;ps.funds[key as FacilityKey]=have-used;recordCash(g,used,'capital','모기업 시설 출자',true);return used;
}
/** Remaining sponsor money already contracted (confirmed income for the finance outlook). */
export const sponsorSchedule=(g:Game)=>((g.parentSupport as ParentSupportState|undefined)?.sponsors||[]).flatMap(d=>d.payments.slice(d.paid).map((amount,i)=>({year:d.start+d.paid+i,amount,company:d.company})));
