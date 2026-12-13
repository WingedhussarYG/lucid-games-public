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
 se?:{linkId:string;closedWeek?:number;reason?:'declined'|'expired'|'cancelled'|'unlinked'|'crisis'|'unverified';late?:boolean;conflict?:boolean;hold?:'unlinked'|'expired';heldAt?:string}};
export type CouponBook={version:1;seq:number;list:Coupon[]};
export type Receipt={amount?:number;purpose?:string;id:string;status:'claimed'|'declined'};
type Book=(label:string,amount:number)=>void;
export function ensureCoupons(s:State):CouponBook{const b=s.coupons??={version:1,seq:0,list:[]};b.list??=[];b.seq??=0;return b;}
const hash=(t:string)=>{let n=2166136261;for(const c of t)n=Math.imul(n^c.charCodeAt(0),16777619);return (n>>>0).toString(36);};
export const seasonKey=(week:number)=>'S'+supportSeason(week);
export const facilityChoices=(l:Link)=>{const own=Object.keys(l.snapshot.facilities||{}).slice(0,12);return own.length?own:COUPON_RULES.facilityKeys;};
// Why a coupon cannot be issued to this club now ('' when it can), and the largest amount allowed.
export function couponQuote(s:State,l:Link){
 const st=supportStatus(s),key=seasonKey(s.week),book=s.coupons,rec=s.support?.links?.[l.id],max=Math.max(0,Math.min(supportCap(l),st.pool));
 const why=distressStage(s)?'재무 위기 단계에서는 지원 약정 체결이 정지됩니다.':l.status?'연결을 다시 확인한 뒤 체결할 수 있습니다.':!st.eligible?'체결 조건(2시즌 연속 흑자·현금 6개월분 보유)을 충족하지 못했습니다.':book?.list.some(c=>c.se?.linkId===l.id&&c.seasonKey===key)?'이 구단과는 이번 시즌 지원 약정을 이미 체결했습니다.':rec?.season===st.season?'이번 시즌 내부 지원을 이미 지급했습니다.':max<COUPON_RULES.minAmount?'이번 시즌 지원 재원이 부족합니다.':'';
 return {why,max,season:st.season,key};
}
export function issueCoupon(s:State,a:{id?:unknown;purpose?:unknown;amount?:unknown;years?:unknown;facilityKey?:unknown},book:Book){
 const l=s.links.find(x=>x.id===a.id);if(!l)throw Error('연결된 구단을 선택하세요.');
 const purpose=a.purpose as CouponPurpose;if(!['capital','sponsor','facility'].includes(purpose))throw Error('지원 용도를 선택하세요.');
 const q=couponQuote(s,l);if(q.why)throw Error(q.why);
 const amount=a.amount===undefined?q.max:Number(a.amount);if(!Number.isSafeInteger(amount)||amount<COUPON_RULES.minAmount||amount>q.max)throw Error('약정 금액은 $100K 이상, 구단별 상한과 지원 재원 이하의 정수여야 합니다.');
 const b=ensureCoupons(s),seq=++b.seq;
 const c:Coupon={id:`sc-${EDITION==='public'?'pub':'prv'}-${String(s.runId||'legacy').slice(0,8)}-${q.season}-${seq.toString(36)}-${hash(l.id+':'+s.week+':'+s.seed+':'+seq)}`,seasonKey:q.key,edition:EDITION,mode:l.snapshot.sandbox?'sandbox':'player',game:l.game,slot:l.snapshot.slot,clubId:l.snapshot.teamId,clubName:l.snapshot.name,amount,currency:l.snapshot.currency||'USD',purpose,issuedWeek:s.week,expiresWeek:s.week+COUPON_RULES.expiryWeeks,status:'pending',se:{linkId:l.id}};
 if(purpose==='sponsor'){const years=Number(a.years??3);if(!COUPON_RULES.sponsorYears.includes(years))throw Error('스폰서 계약 기간은 2~5년입니다.');c.years=years;}
 if(purpose==='facility'){const keys=facilityChoices(l),key=String(a.facilityKey??keys[0]);if(!keys.includes(key))throw Error('지원할 시설을 선택하세요.');c.facilityKey=key;}
 book(l.snapshot.name+' 지원 약정 체결 · 약정 대기금 이체',-amount);
 // One support per club per season: the internal payment (plan A) is skipped for this club this season.
 const rec=ensureSupport(s).links[l.id]??={paid:0,value:0,returned:0};rec.season=q.season;
 b.list.unshift(c);trim(b);s.reports.unshift({week:s.week,text:`${c.clubName} 지원 약정 체결 · ${c.currency} ${amount.toLocaleString('en-US')} · W${c.expiresWeek}까지 이행 수령 가능`});
 return c;
}
const trim=(b:CouponBook)=>{const open=b.list.filter(c=>c.status==='pending'),closed=b.list.filter(c=>c.status!=='pending');b.list=[...open,...closed.slice(0,COUPON_RULES.keep)].sort((x,y)=>y.issuedWeek-x.issuedWeek);};
function refund(s:State,c:Coupon,status:CouponStatus,reason:NonNullable<Coupon['se']>['reason'],book:Book,label:string){
 c.status=status;(c.se??={linkId:''}).reason=reason;c.se.closedWeek=s.week;book(c.clubName+' 지원 약정 · '+label+' · 약정 대기금 환불',c.amount);
 s.reports.unshift({week:s.week,text:`${c.clubName} 지원 약정 · ${label} · ${c.currency} ${c.amount.toLocaleString('en-US')} 환불`});
}
export function cancelCoupon(s:State,id:unknown,book:Book){const c=s.coupons?.list.find(x=>x.id===id);if(!c||c.status!=='pending')throw Error('취소할 수 있는 대기 중 지원 약정이 아닙니다.');if(c.se?.hold)throw Error('확인 필요 상태의 지원 약정은 ‘확인 없이 환불’로만 정리할 수 있습니다.');refund(s,c,'refunded','cancelled',book,'체결 취소');}
// The player's own call on a commitment in 'check needed': refund it without proof. If the club's game did receive it,
// the late-receipt rule in reconcileCoupons takes the amount from group cash again once that receipt is seen.
export function releaseCoupon(s:State,id:unknown,book:Book){const c=s.coupons?.list.find(x=>x.id===id);if(!c||!couponHeld(c))throw Error('확인 필요 상태의 지원 약정이 아닙니다.');const why=c.se!.hold;unhold(c);refund(s,c,why==='expired'?'expired':'refunded','unverified',book,'확인 없이 환불');}
function claim(s:State,c:Coupon,l:Link|undefined){
 c.status='claimed';(c.se??={linkId:''}).closedWeek=s.week;const p=ensureSupport(s);
 if(l){const r=p.links[l.id]??={paid:0,value:0,returned:0},value=Math.round(c.amount*supportEfficiency(l,r.paid));r.paid+=c.amount;r.value+=value;p.history.unshift({week:s.week,link:l.id,name:c.clubName,amount:c.amount,value});p.history=p.history.slice(0,SUPPORT_RULES.history);}
 s.reports.unshift({week:s.week,text:`${c.clubName} 지원 약정 이행 수령 확인 · ${c.currency} ${c.amount.toLocaleString('en-US')} (구단 게임이 자기 세이브에 반영)`});
}
// The link a commitment was concluded with, if it still points at the same club save.
const sameClub=(c:Coupon,l?:Link)=>!!l&&l.game===c.game&&l.snapshot.teamId===c.clubId&&l.snapshot.slot===c.slot&&(l.snapshot.sandbox?'sandbox':'player')===c.mode;
// A link whose snapshot is read from the club's current save on this device (and is not flagged as missing or changed).
// Only such a link can show that a club has not received a commitment; a file snapshot may be older than the receipt.
const liveLink=(c:Coupon,l?:Link)=>sameClub(c,l)&&(l!.origin??'online')==='device'&&!l!.status;
// When the snapshot's contents were read from the club's save: a device link reads the current save when it syncs; a
// file (or an older online link) is as recent as the club save it was made from.
const readAt=(l:Link)=>Date.parse(((l.origin??'online')==='device'?l.syncedAt:l.snapshot.savedAt)||'');
// 'Check needed': Sports Empire cannot see the club's current save (the career was unlinked, or it is linked from a
// file that may be older than the club's receipt), so the money is not refunded on the spot. It stays in committed funds
// and is no longer offered to the club until a snapshot read after this moment shows a receipt (claimed / declined) or
// none (refund). Refunding without that check could pay the same money twice: once in the club game, once back here.
function hold(s:State,c:Coupon,why:'unlinked'|'expired',now:string){
 const se=c.se??={linkId:''};se.hold=why;se.heldAt=now;
 s.reports.unshift({week:s.week,text:`${c.clubName} 지원 약정 · 확인 필요 · ${why==='unlinked'?'연결 해제':'약정 만료'} · ${c.currency} ${c.amount.toLocaleString('en-US')} 약정 대기금에 보류`});
}
const unhold=(c:Coupon)=>{if(c.se){delete c.se.hold;delete c.se.heldAt;}};
export const couponHeld=(c:Coupon)=>c.status==='pending'&&!!c.se?.hold;
// Receipts the club's game wrote into its own save, as read into the link snapshot. Run before every command and after
// every sync or (re)link of careers.
export function reconcileCoupons(s:State,book:Book,now=new Date().toISOString()){
 const b=s.coupons;if(!b?.list.length)return false;let changed=false;
 for(const c of b.list){
  const l=s.links.find(x=>x.id===c.se?.linkId),same=sameClub(c,l);
  const receipts:Receipt[]=same?(l!.snapshot.supportReceipts||[]).filter(x=>x.id===c.id):[];
  const r=receipts[0];
  if(c.edition!==EDITION||receipts.some(v=>!['declined','claimed'].includes(v.status)||v.status!==r.status||(v.amount!==undefined&&v.amount!==c.amount)||(v.purpose!==undefined&&v.purpose!==c.purpose))){
   if(c.status==='pending'&&!c.se?.conflict){hold(s,c,'unlinked',now);c.se!.conflict=true;changed=true;}
   continue;
  }
  if(c.status==='pending'){
   if(r?.status==='claimed'){unhold(c);claim(s,c,l);changed=true;}
   else if(r?.status==='declined'){unhold(c);refund(s,c,'declined','declined',book,'약정 거절');changed=true;}
   else if(c.se?.hold){
    // a snapshot read after the hold, with no receipt: the club never received it (it was no longer offered after the hold)
    const held=Date.parse(c.se.heldAt||'');if(!c.se.conflict&&same&&Number.isFinite(held)&&readAt(l!)>held){const why=c.se.hold;unhold(c);refund(s,c,why==='expired'?'expired':'refunded',why,book,why==='expired'?'약정 만료':'연결 해제');changed=true;}
   }
   else if(!l){hold(s,c,'unlinked',now);changed=true;}
  }else if(c.status!=='claimed'&&r?.status==='claimed'&&!c.se?.late){
   // The club's game accepted a coupon this group had already taken back (it read an older copy): honour it once.
   (c.se??={linkId:''}).late=true;book(c.clubName+' 지원 약정 지연 이행 정산',-c.amount);claim(s,c,l);changed=true;
  }
 }
 return changed;
}
// Weekly: expiry after 52 weeks, and creditors recall waiting coupons once a workout starts (commitments in 'check
// needed' included: the late-receipt rule settles one the club did receive). At expiry a commitment is refunded at once
// only when its club is linked from this device's current save; otherwise it waits in 'check needed'.
export function settleCoupons(s:State,book:Book,now=new Date().toISOString()){
 const b=s.coupons;if(!b?.list.length)return;const recall=distressStage(s)>=2;
 for(const c of b.list){if(c.status!=='pending')continue;
  if(recall){unhold(c);refund(s,c,'refunded','crisis',book,'채권단 회수');}
  else if(s.week>=c.expiresWeek&&!c.se?.hold){if(liveLink(c,s.links.find(x=>x.id===c.se?.linkId)))refund(s,c,'expired','expired',book,'약정 만료');else hold(s,c,'expired',now);}
 }
 trim(b);
}
// What a club game is handed (read-only): this group's coupons for that game and mode, pending ones only (not those in
// 'check needed': a club must not receive money Sports Empire may be about to refund).
export function couponFeed(s:State,game?:string,mode?:'player'|'sandbox'){
 return {format:COUPON_FORMAT,version:COUPON_VERSION,edition:EDITION,issuer:{runId:s.runId||'legacy',company:s.name,week:s.week},
  coupons:(s.coupons?.list||[]).filter(c=>c.status==='pending'&&!c.se?.hold&&c.edition===EDITION&&(!game||c.game===game)&&(!mode||c.mode===mode)).map(({se:_se,...c})=>c)};
}
// Receipts as a club game stores them in its own state: parentSupport.receipts = [{id,status,...}]. Anything else is ignored.
export function readReceipts(raw:unknown):Receipt[]|undefined{
 const list=(raw as {receipts?:unknown})?.receipts;if(!Array.isArray(list))return;const out:Receipt[]=[];
 for(const r of list.slice(-60)){const x=r as {amount?:number;purpose?:string;id?:unknown;status?:unknown};if(typeof x?.id==='string'&&x.id.length<=120&&/^sc-(pub|prv)-/.test(x.id)&&(x.status==='claimed'||x.status==='declined'))out.push({id:x.id,status:x.status,...(x.amount!==undefined?{amount:x.amount}:{}),...(x.purpose!==undefined?{purpose:x.purpose}:{})});}
 return out.length?out:undefined;
}


// Parent dividends (spec section 9). A club game pays them at its own season settlement, out of its own cash, and keeps a
// receipt in its save (parentSupport.dividends). Sports Empire reads the receipts with the linked career and credits each one
// once, by id: the ids already credited are kept here, so a rescan, a reopened save or a relink never credits it again.
export const DIVIDEND_RULES={keepIds:3000,history:60};
export type Dividend={id:string;kind:'dividend';season:number;amount:number;currency:string;edition:'public'|'private';game:string;mode:'player'|'sandbox';clubId:string};
export type DividendBook={blocked?:string[];version:1;seen:string[];total:number;byLink?:Record<string,number>;history:{receiptId?:string;week:number;link:string;name:string;season:number;amount:number;currency:string}[]};
export function readDividends(raw:unknown):Dividend[]|undefined{
 const list=(raw as {dividends?:unknown})?.dividends;if(!Array.isArray(list))return;const out:Dividend[]=[],tag=EDITION==='public'?'pub':'prv';
 for(const r of list.slice(-60)){const x=r as Record<string,unknown>;
  if(typeof x?.id!=='string'||x.id.length>120||!x.id.startsWith(`dv-${tag}-`)||x.kind!=='dividend'||x.edition!==EDITION)continue;
  if(!Number.isInteger(x.season)||typeof x.amount!=='number'||!Number.isSafeInteger(x.amount)||x.amount<=0||x.amount>1e15)continue;
  if(typeof x.game!=='string'||typeof x.clubId!=='string'||!['player','sandbox'].includes(x.mode as string)||typeof x.currency!=='string')continue;
  out.push({id:x.id,kind:'dividend',season:x.season as number,amount:x.amount,currency:x.currency==='EUR'?'EUR':'USD',edition:EDITION,game:x.game.slice(0,40),mode:x.mode as 'player'|'sandbox',clubId:x.clubId.slice(0,160)});}
 return out.length?out:undefined;
}
export function ensureDividends(s:State):DividendBook{const d=s.dividends??={version:1,seen:[],total:0,history:[]};d.seen??=[];d.history??=[];d.total??=0;return d;}
// Credits the receipts of every linked career that this group has not credited yet. Only a receipt of the linked club itself
// (same game, club, and player mode) counts; sandbox careers never pay one.
export function creditDividends(s:State,book:Book){
 let changed=false;const seen=new Set(s.dividends?.seen||[]);
 // A restored id ledger may be incomplete even when the later journal survived.
 for(const row of s.dividends?.history||[]){
  if(!row.receiptId||seen.has(row.receiptId))continue;
  seen.add(row.receiptId);ensureDividends(s).seen.push(row.receiptId);changed=true;
 }
 // Reject all conflicting claims before applying any one of them, regardless of link order.
 const signatures=new Map<string,string>(),blocked=new Set(s.dividends?.blocked||[]);
 for(const l of s.links)for(const d of l.snapshot.supportDividends||[]){
  if(d.edition!==EDITION||d.game!==l.game||d.clubId!==l.snapshot.teamId||d.mode!=='player'||l.snapshot.sandbox)continue;
  const signature=JSON.stringify([d.game,d.clubId,d.season,d.amount,d.currency]);
  if(signatures.has(d.id)&&signatures.get(d.id)!==signature&&!blocked.has(d.id)){
   blocked.add(d.id);ensureDividends(s).blocked=[...blocked];changed=true;
   s.reports.unshift({week:s.week,text:l.snapshot.name+' · '+d.id+' · ⚠'});
  }
  signatures.set(d.id,signature);
 }
 for(const l of s.links){const list=l.snapshot.supportDividends;if(!list?.length)continue;const mode=l.snapshot.sandbox?'sandbox':'player';
  for(const d of list){if(blocked.has(d.id)||!Number.isSafeInteger(d.amount)||d.amount<=0||seen.has(d.id)||d.game!==l.game||d.clubId!==l.snapshot.teamId||d.mode!==mode||d.mode!=='player'||d.edition!==EDITION)continue;
   const b=ensureDividends(s);seen.add(d.id);b.seen.push(d.id);b.total+=d.amount;(b.byLink??={})[l.id]=(b.byLink[l.id]||0)+d.amount;changed=true;
   book(`${l.snapshot.name} 모기업 배당 · ${d.season} 시즌`,d.amount);
   b.history.unshift({receiptId:d.id,week:s.week,link:l.id,name:l.snapshot.name,season:d.season,amount:d.amount,currency:d.currency});
   s.reports.unshift({week:s.week,text:`${l.snapshot.name} 모기업 배당 수령 · ${d.season} 시즌 · ${d.currency} ${d.amount.toLocaleString('en-US')}`});}}
 if(changed){const b=s.dividends!;b.history=b.history.slice(0,DIVIDEND_RULES.history);}
 return changed;
}
// Plan A, now through commitments: once a season, when the group meets the support conditions, a capital commitment is
// concluded with each linked club whose support setting is 'auto' (one per club per season, the season pool split evenly and
// capped per club). It then runs like any commitment: the club's owner accepts or declines it, or it expires.
export function autoCommitments(s:State,book:Book){
 if(!s.links.length)return 0;const st=supportStatus(s);if(!st.eligible||st.pool<COUPON_RULES.minAmount)return 0;
 const due=s.links.filter(l=>s.support?.links?.[l.id]?.policy!=='off'&&!couponQuote(s,l).why);if(!due.length)return 0;
 const share=st.pool/due.length;let n=0,total=0;
 for(const l of due){const q=couponQuote(s,l);if(q.why)continue;const amount=Math.floor(Math.min(share,q.max));if(amount<COUPON_RULES.minAmount)continue;
  issueCoupon(s,{id:l.id,purpose:'capital',amount},book);n++;total+=amount;}
 if(n)s.reports.unshift({week:s.week,text:`자동 지원 약정 · 시즌 ${st.season} · 연동 구단 ${n}곳 · $${(total/1e6).toFixed(2)}M`});
 return total;
}
// 2026-12-12: the visible name changed from '쿠폰' to '지원 약정'. Saved reports and ledger lines written before that are
// rewritten once to the new wording so they read (and translate) like new ones. Keys and ids are untouched.
const LEGACY_LABEL:Record<string,string>={'발행 취소':'체결 취소','수령 거절':'약정 거절','기한 만료':'약정 만료','연결 해제':'연결 해제','채권단 회수':'채권단 회수'};
const LEGACY_WORDING:[RegExp,(m:string[])=>string][]=[
 [/^(.*) 지원 쿠폰 발행 · 지원 대기금 이체$/,m=>m[1]+' 지원 약정 체결 · 약정 대기금 이체'],
 [/^(.*) 지원 쿠폰 지연 수령 정산$/,m=>m[1]+' 지원 약정 지연 이행 정산'],
 [/^(.*) 지원 쿠폰 수령 확인 · (.*)$/,m=>m[1]+' 지원 약정 이행 수령 확인 · '+m[2]],
 [/^(.*) 지원 쿠폰 발행 · (.*)까지 수령 가능$/,m=>m[1]+' 지원 약정 체결 · '+m[2]+'까지 이행 수령 가능'],
 [/^(.*) 지원 쿠폰 (발행 취소|수령 거절|기한 만료|연결 해제|채권단 회수) · (.*)$/,m=>m[1]+' 지원 약정 · '+LEGACY_LABEL[m[2]]+' · '+m[3].replace('지원 대기금 환불','약정 대기금 환불')],
];
const rewordCoupon=(t:string)=>{if(!t.includes('지원 쿠폰'))return t;for(const [re,fn] of LEGACY_WORDING){const m=re.exec(t);if(m)return fn(m);}return t.split('지원 쿠폰').join('지원 약정');};
export function migrateCouponWording(s:State){
 if(!s.coupons?.list.length)return;
 for(const r of s.reports||[])if(typeof r?.text==='string')r.text=rewordCoupon(r.text);
 for(const l of s.ledger||[])if(typeof l?.label==='string')l.label=rewordCoupon(l.label);
}
