// Parent-company support coupons (scratch spec support-coupon-spec.md, plan B), the club side of Touchline Manager.
// The shared helper (lib/parent-support-client.ts, copied unchanged from the platform) checks the feed and writes the
// receipts; this file books the money in this game: capital as the owner's contribution (equity, not operating
// income), sponsor coupons as a yearly affiliate sponsorship, facility coupons as a fund that only pays that build.
import {z} from 'zod';
import type {Game} from './game';
import {notify,money} from './game';
import {recordCash} from './accounting';
import {financialEntry} from './financial-fairplay';
import {EDITION} from './support-edition';
import {readFeed,visibleCoupons,claimCoupon as recordClaim,declineCoupon as recordDecline,ensureParentSupport,claimBlock as helperBlock,sponsorPayments,SupportError,
 type SupportFeed,type SupportCoupon,type ClubContext,type SupportReceipt,type DividendReceipt} from './parent-support-client';

export const GAME_ID='touchline-manager';
export type Coupon=SupportCoupon;
export type SponsorDeal={id:string;company:string;total:number;years:number;paidYears:number;paid:number;nextDay:string};
export type ParentSupport={version:1;receipts:SupportReceipt[];sponsors?:SponsorDeal[];facilityFunds?:Record<string,number>;dividends?:DividendReceipt[]};
/** Facility keys of an owner career (lib/career-types.ts FacilityKind); the spec's generic 'youth' is the academy here. */
export const FACILITY_KEYS=['stadium','training','academy','medical','scouting','youth'] as const;
const facilityOf=(key?:string)=>key==='youth'?'academy':key;
const MAX_KEEP=200;
const cash=z.number().finite().min(0).max(1e15),day=z.string().regex(/^\d{4}-\d{2}-\d{2}$/),cid=z.string().max(120).regex(/^sc-(pub|prv)-/);
export const parentSupportSchema=z.object({version:z.literal(1),
 receipts:z.array(z.object({id:cid,status:z.enum(['claimed','declined']),week:z.number().int().optional(),amount:cash.optional(),purpose:z.enum(['capital','sponsor','facility']).optional()})).max(MAX_KEEP),
 sponsors:z.array(z.object({id:cid,company:z.string().max(200),total:cash,years:z.number().int().min(2).max(5),paidYears:z.number().int().min(0).max(5),paid:cash,nextDay:day})).max(MAX_KEEP).optional(),
 facilityFunds:z.record(z.string().max(40),cash).optional(),
 dividends:z.array(z.object({id:z.string().max(120).regex(/^dv-(pub|prv)-/),kind:z.literal('dividend'),season:z.number().int(),amount:z.number().finite().min(0).max(1e15),currency:z.string().max(5),edition:z.enum(['public','private']),game:z.string().max(60),mode:z.enum(['player','sandbox']),clubId:z.string().max(200),day:z.string().max(20).optional()})).max(60).optional()});

/** Old saves have no support state: an empty receipt list (spec §7.5). Never mutates the save. */
export function supportState(g:Game):ParentSupport{const holder={parentSupport:g.parentSupport?structuredClone(g.parentSupport):undefined};return ensureParentSupport(holder) as ParentSupport;}
const ownerClub=(g:Game)=>g.career?.mode==='owner'&&!!g.career.owner&&g.career.clubJob!==null&&!!g.teamId;
/** The open save as the helper sees it. mode: a sandbox career reads Sports Empire's sandbox (spec §5.1). */
export function clubContext(g:Game,slot:number):ClubContext{return {edition:EDITION,game:GAME_ID,mode:g.career?.sandbox?'sandbox':'player',slot,clubId:g.teamId,owned:ownerClub(g),facilityKeys:FACILITY_KEYS};}
/** Coupons this save may show; anything out of shape, for another edition/slot/club/mode, settled or expired is left out silently. */
export function usableCoupons(raw:unknown,g:Game,slot:number):{coupons:Coupon[];feed:SupportFeed|null}{
 const feed=readFeed(raw);if(!feed||!ownerClub(g))return {coupons:[],feed:null};
 return {coupons:visibleCoupons(feed,clubContext(g,slot),supportState(g)),feed};
}
export const weeksLeftOf=(c:Coupon,feed:SupportFeed|null)=>Math.max(0,c.expiresWeek-(feed?.issuer.week??c.issuedWeek));
export const sponsorInstalments=sponsorPayments;
const MESSAGE:Record<string,string>={duplicate:'이미 처리한 지원 약정입니다.',invalid:'이 구단과 체결된 지원 약정이 아닙니다.','not-claimable':'이행 수령 기한이 지난 지원 약정입니다.','unknown-facility':'이 게임에 없는 시설이라 약정 이행을 수령할 수 없습니다. 약정을 거절하면 모기업에 반환됩니다.'};
const korean=(e:unknown)=>e instanceof SupportError?Error(MESSAGE[e.code]||e.message):e;
/** Why a coupon can only be declined right now, or '' when it can be claimed. */
export function claimBlock(g:Game,c:Coupon,slot:number){
 if(helperBlock(c,clubContext(g,slot)))return MESSAGE['unknown-facility'];
 if(g.match||g.career?.national?.match)return '진행 중인 경기를 먼저 마치세요.';
 return '';
}
function ownerLog(g:Game,line:string):Game{const c=g.career!,o=c.owner!;return notify({...g,career:{...c,owner:{...o,log:[{day:g.day,text:line},...o.log].slice(0,60)}}},'모기업 지원 약정',line);}
/** Money in as the owner's contribution: equity, kept out of distributable profit, a contribution for fair play. */
function contribute(g:Game,amount:number,label:string):Game{
 if(g.office)g={...g,office:{...g.office,capitalBasis:(g.office.capitalBasis??g.balance)+amount}};
 recordCash(g,amount,'capital',label,false);
 return {...financialEntry(g,'contributions',amount),balance:g.career?.sandbox?g.balance:g.balance+amount};
}
function payInstalment(g:Game,amount:number,company:string):Game{
 recordCash(g,amount,'sponsor',`계열사 스폰서 (${company})`,false);
 return {...financialEntry(g,'revenue',amount),balance:g.career?.sandbox?g.balance:g.balance+amount};
}
const addYear=(d:string)=>new Date(Date.parse(d)+365*86400000).toISOString().slice(0,10);
/**
 * Claim one coupon. Receipt, money and the owner's record change together in the returned save, so one save writes
 * all of them. Throws, changing nothing, for a coupon that is not claimable (duplicate, other save, expired, unknown facility).
 * Pass the feed just read again from the channel: a coupon that is no longer in it is refused.
 */
export function claimCoupon(g:Game,c:Coupon,slot:number,feed?:SupportFeed|null):Game{
 const ctx=clubContext(g,slot),ps=supportState(g);
 if(!ctx.owned)throw Error(MESSAGE.invalid);
 if(feed&&!visibleCoupons(feed,ctx,ps).some(x=>x.id===c.id))throw Error(ps.receipts.some(r=>r.id===c.id)?MESSAGE.duplicate:MESSAGE['not-claimable']);
 if(g.match||g.career?.national?.match)throw Error('진행 중인 경기를 먼저 마치세요.');
 let effect;try{effect=recordClaim(ps,c,ctx,feed?{week:feed.issuer.week,feed}:{});}catch(e){throw korean(e);}
 const from=(feed?.issuer.company||'모기업').slice(0,200);let out:Game={...g,parentSupport:ps};
 if(effect.kind==='capital')out=contribute(out,effect.amount,'모기업 지원 출자');
 else if(effect.kind==='sponsor'){out=payInstalment(out,effect.payments[0],from);out={...out,parentSupport:{...ps,sponsors:[...(ps.sponsors||[]),{id:c.id,company:from,total:effect.amount,years:effect.years,paidYears:1,paid:effect.payments[0],nextDay:addYear(g.day)}].slice(-MAX_KEEP)}};}
 else{const key=facilityOf(effect.facilityKey)!;out={...out,parentSupport:{...ps,facilityFunds:{...(ps.facilityFunds||{}),[key]:(ps.facilityFunds?.[key]||0)+effect.amount}}};}
 const owner=out.career!.owner!;if(effect.kind!=='sponsor')out={...out,career:{...out.career!,owner:{...owner,invested:owner.invested+effect.amount}}};
 const line=effect.kind==='capital'?`${from}의 지원 약정 이행 ${money(effect.amount)}을 구단주 출자로 받았습니다.`:effect.kind==='sponsor'?`${from}와 ${effect.years}년 계열사 스폰서 계약을 맺었습니다. 총 ${money(effect.amount)}, 첫해 ${money(effect.payments[0])}.`
  :`${from}의 시설 투자 지원 약정 이행 ${money(effect.amount)}을 받았습니다. 해당 시설 공사비로만 쓰입니다.`;
 return ownerLog(out,line);
}
export function declineCoupon(g:Game,c:Coupon,slot:number,feed?:SupportFeed|null):Game{
 const ps=supportState(g);try{recordDecline(ps,c,clubContext(g,slot),feed?{week:feed.issuer.week}:{});}catch(e){throw korean(e);}
 return {...g,parentSupport:ps};
}
/** Daily: pays each affiliate sponsor's yearly instalment on its anniversary (the instalments add up to the coupon amount). */
export function settleSupport(g:Game):Game{
 const s=g.parentSupport;if(!s?.sponsors?.some(d=>d.paidYears<d.years&&d.nextDay<=g.day))return g;
 let out=g;const sponsors=s.sponsors.map(d=>({...d}));
 for(const d of sponsors)while(d.paidYears<d.years&&d.nextDay<=g.day){const amount=sponsorPayments(d.total,d.years)[d.paidYears];out=payInstalment(out,amount,d.company);d.paidYears++;d.paid+=amount;d.nextDay=addYear(d.nextDay);}
 return {...out,parentSupport:{...s,sponsors}};
}
/** Facility build: the earmarked support for that facility pays first (booked as the owner's contribution when it is used). */
export function useFacilityFund(g:Game,key:string,cost:number):Game{
 const fund=g.parentSupport?.facilityFunds?.[key]||0;if(fund<=0||cost<=0)return g;
 const use=Math.min(fund,cost),s=g.parentSupport!,funds={...(s.facilityFunds||{})};funds[key]=fund-use;if(!funds[key])delete funds[key];
 return {...contribute(g,use,'모기업 시설 투자 지원 사용'),parentSupport:{...s,facilityFunds:funds}};
}
/** Sponsor money still to come up to `until` (contracted, so committed income in the outlook). */
export function sponsorCommitted(g:Game,until:string){let n=0;for(const d of g.parentSupport?.sponsors||[]){let day=d.nextDay;for(let y=d.paidYears;y<d.years;y++){if(day>until)break;n+=sponsorPayments(d.total,d.years)[y];day=addYear(day);}}return n;}
export const facilityFunds=(g:Game)=>g.parentSupport?.facilityFunds||{};
