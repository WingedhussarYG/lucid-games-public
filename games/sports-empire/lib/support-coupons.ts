// Parent-company support coupons (plan B), issuing side. Sports Empire records a coupon in its own save; the club's own
// game later reads it (read-only), asks its player, pays the money into its own save and records the coupon id. Sports
// Empire then reads that receipt from the linked career and closes the coupon. Neither game ever writes the other's save.
// Format and channel: scratch/shared-sports/support-coupon-spec.md (kept next to the games' shared notes).
import type {State,Link} from './empire-game';
import {EDITION} from './edition';
import {SUPPORT_RULES,ensureSupport,supportStatus,supportCap,supportEfficiency,supportSeason} from './parent-support';
import {distressStage} from './empire-finance';
export const COUPON_FORMAT='lucid-support-coupons',COUPON_VERSION=1;
export const COUPON_RULES={expiryWeeks:52,minAmount:100000,sponsorYears:[2,3,4,5],facilityKeys:['stadium','training','youth'],keep:80};
export type CouponPurpose='capital'|'sponsor'|'facility';
export type CouponStatus='pending'|'claimed'|'declined'|'expired'|'refunded';
// The fields the club games read are exactly these. `se` is Sports Empire's own bookkeeping and is not part of the contract.
export type Coupon={id:string;seasonKey:string;edition:'public'|'private';mode:'player'|'sandbox';game:string;slot:number;clubId:string;clubName:string;amount:number;currency:string;purpose:CouponPurpose;issuedWeek:number;expiresWeek:number;status:CouponStatus;years?:number;facilityKey?:string;
 se?:{linkId:string;closedWeek?:number;reason?:'declined'|'expired'|'cancelled'|'unlinked'|'crisis';late?:boolean}};
export type CouponBook={version:1;seq:number;list:Coupon[]};
export type Receipt={id:string;status:'claimed'|'declined'};
type Book=(label:string,amount:number)=>void;
export function ensureCoupons(s:State):CouponBook{const b=s.coupons??={version:1,seq:0,list:[]};b.list??=[];b.seq??=0;return b;}
const hash=(t:string)=>{let n=2166136261;for(const c of t)n=Math.imul(n^c.charCodeAt(0),16777619);return (n>>>0).toString(36);};
export const seasonKey=(week:number)=>'S'+supportSeason(week);
export const facilityChoices=(l:Link)=>{const own=Object.keys(l.snapshot.facilities||{}).slice(0,12);return own.length?own:COUPON_RULES.facilityKeys;};
// Why a coupon cannot be issued to this club now ('' when it can), and the largest amount allowed.
export function couponQuote(s:State,l:Link){
 const st=supportStatus(s),key=seasonKey(s.week),book=s.coupons,rec=s.support?.links?.[l.id],max=Math.max(0,Math.min(supportCap(l),st.pool));
 const why=distressStage(s)?'재무 위기 단계에서는 쿠폰 발행이 정지됩니다.':l.status?'연결을 다시 확인한 뒤 발행할 수 있습니다.':!st.eligible?'발행 조건(2시즌 연속 흑자·현금 6개월분 보유)을 충족하지 못했습니다.':book?.list.some(c=>c.se?.linkId===l.id&&c.seasonKey===key)?'이 구단에는 이번 시즌 쿠폰을 이미 발행했습니다.':rec?.season===st.season?'이번 시즌 내부 지원을 이미 지급했습니다.':max<COUPON_RULES.minAmount?'이번 시즌 지원 재원이 부족합니다.':'';
 return {why,max,season:st.season,key};
}
export function issueCoupon(s:State,a:{id?:unknown;purpose?:unknown;amount?:unknown;years?:unknown;facilityKey?:unknown},book:Book){
 const l=s.links.find(x=>x.id===a.id);if(!l)throw Error('연결된 구단을 선택하세요.');
 const purpose=a.purpose as CouponPurpose;if(!['capital','sponsor','facility'].includes(purpose))throw Error('지원 용도를 선택하세요.');
 const q=couponQuote(s,l);if(q.why)throw Error(q.why);
 const amount=a.amount===undefined?q.max:Number(a.amount);if(!Number.isSafeInteger(amount)||amount<COUPON_RULES.minAmount||amount>q.max)throw Error('발행 금액은 $100K 이상, 구단별 상한과 지원 재원 이하의 정수여야 합니다.');
 const b=ensureCoupons(s),seq=++b.seq;
 const c:Coupon={id:`sc-${EDITION==='public'?'pub':'prv'}-${String(s.runId||'legacy').slice(0,8)}-${q.season}-${seq.toString(36)}-${hash(l.id+':'+s.week+':'+s.seed+':'+seq)}`,seasonKey:q.key,edition:EDITION,mode:l.snapshot.sandbox?'sandbox':'player',game:l.game,slot:l.snapshot.slot,clubId:l.snapshot.teamId,clubName:l.snapshot.name,amount,currency:l.snapshot.currency||'USD',purpose,issuedWeek:s.week,expiresWeek:s.week+COUPON_RULES.expiryWeeks,status:'pending',se:{linkId:l.id}};
 if(purpose==='sponsor'){const years=Number(a.years??3);if(!COUPON_RULES.sponsorYears.includes(years))throw Error('스폰서 계약 기간은 2~5년입니다.');c.years=years;}
 if(purpose==='facility'){const keys=facilityChoices(l),key=String(a.facilityKey??keys[0]);if(!keys.includes(key))throw Error('지원할 시설을 선택하세요.');c.facilityKey=key;}
 book(l.snapshot.name+' 지원 쿠폰 발행 · 지원 대기금 이체',-amount);
 // One support per club per season: the internal payment (plan A) is skipped for this club this season.
 const rec=ensureSupport(s).links[l.id]??={paid:0,value:0,returned:0};rec.season=q.season;
 b.list.unshift(c);trim(b);s.reports.unshift({week:s.week,text:`${c.clubName} 지원 쿠폰 발행 · ${c.currency} ${amount.toLocaleString('en-US')} · W${c.expiresWeek}까지 수령 가능`});
 return c;
}
const trim=(b:CouponBook)=>{const open=b.list.filter(c=>c.status==='pending'),closed=b.list.filter(c=>c.status!=='pending');b.list=[...open,...closed.slice(0,COUPON_RULES.keep)].sort((x,y)=>y.issuedWeek-x.issuedWeek);};
function refund(s:State,c:Coupon,status:CouponStatus,reason:NonNullable<Coupon['se']>['reason'],book:Book,label:string){
 c.status=status;(c.se??={linkId:''}).reason=reason;c.se.closedWeek=s.week;book(c.clubName+' 지원 쿠폰 '+label+' · 지원 대기금 환불',c.amount);
 s.reports.unshift({week:s.week,text:`${c.clubName} 지원 쿠폰 ${label} · ${c.currency} ${c.amount.toLocaleString('en-US')} 환불`});
}
export function cancelCoupon(s:State,id:unknown,book:Book){const c=s.coupons?.list.find(x=>x.id===id);if(!c||c.status!=='pending')throw Error('회수할 수 있는 대기 중 쿠폰이 아닙니다.');refund(s,c,'refunded','cancelled',book,'발행 취소');}
function claim(s:State,c:Coupon,l:Link|undefined){
 c.status='claimed';(c.se??={linkId:''}).closedWeek=s.week;const p=ensureSupport(s);
 if(l){const r=p.links[l.id]??={paid:0,value:0,returned:0},value=Math.round(c.amount*supportEfficiency(l,r.paid));r.paid+=c.amount;r.value+=value;p.history.unshift({week:s.week,link:l.id,name:c.clubName,amount:c.amount,value});p.history=p.history.slice(0,SUPPORT_RULES.history);}
 s.reports.unshift({week:s.week,text:`${c.clubName} 지원 쿠폰 수령 확인 · ${c.currency} ${c.amount.toLocaleString('en-US')} (구단 게임이 자기 세이브에 반영)`});
}
// Receipts the club's game wrote into its own save, as read into the link snapshot. Run before every command.
export function reconcileCoupons(s:State,book:Book){
 const b=s.coupons;if(!b?.list.length)return false;let changed=false;
 for(const c of b.list){
  const l=s.links.find(x=>x.id===c.se?.linkId),same=!!l&&l.game===c.game&&l.snapshot.teamId===c.clubId&&l.snapshot.slot===c.slot&&(l.snapshot.sandbox?'sandbox':'player')===c.mode;
  const r=same?(l!.snapshot.supportReceipts||[]).find(x=>x.id===c.id):undefined;
  if(c.status==='pending'){
   if(r?.status==='claimed'){claim(s,c,l);changed=true;}
   else if(r?.status==='declined'){refund(s,c,'declined','declined',book,'수령 거절');changed=true;}
   else if(!l){refund(s,c,'refunded','unlinked',book,'연결 해제');changed=true;}
  }else if(c.status!=='claimed'&&r?.status==='claimed'&&!c.se?.late){
   // The club's game accepted a coupon this group had already taken back (it read an older copy): honour it once.
   (c.se??={linkId:''}).late=true;book(c.clubName+' 지원 쿠폰 지연 수령 정산',-c.amount);claim(s,c,l);changed=true;
  }
 }
 return changed;
}
// Weekly: expiry after 52 weeks, and creditors recall waiting coupons once a workout starts.
export function settleCoupons(s:State,book:Book){
 const b=s.coupons;if(!b?.list.length)return;const recall=distressStage(s)>=2;
 for(const c of b.list){if(c.status!=='pending')continue;if(recall)refund(s,c,'refunded','crisis',book,'채권단 회수');else if(s.week>=c.expiresWeek)refund(s,c,'expired','expired',book,'기한 만료');}
 trim(b);
}
// What a club game is handed (read-only): this group's coupons for that game and mode, pending ones only.
export function couponFeed(s:State,game?:string,mode?:'player'|'sandbox'){
 return {format:COUPON_FORMAT,version:COUPON_VERSION,edition:EDITION,issuer:{runId:s.runId||'legacy',company:s.name,week:s.week},
  coupons:(s.coupons?.list||[]).filter(c=>c.status==='pending'&&c.edition===EDITION&&(!game||c.game===game)&&(!mode||c.mode===mode)).map(({se:_se,...c})=>c)};
}
// Receipts as a club game stores them in its own state: parentSupport.receipts = [{id,status,...}]. Anything else is ignored.
export function readReceipts(raw:unknown):Receipt[]|undefined{
 const list=(raw as {receipts?:unknown})?.receipts;if(!Array.isArray(list))return;const out:Receipt[]=[];
 for(const r of list.slice(-60)){const x=r as {id?:unknown;status?:unknown};if(typeof x?.id==='string'&&x.id.length<=120&&/^sc-(pub|prv)-/.test(x.id)&&(x.status==='claimed'||x.status==='declined'))out.push({id:x.id,status:x.status});}
 return out.length?out:undefined;
}
