'use client';
// Parent-company support coupons offered to this owner career. The panel only appears when the runtime provides the
// Sports Empire channel and there is something to show; otherwise it renders nothing (no error).
import {useCallback,useEffect,useState} from 'react';
import {Button} from '@/components/ui/button';
import {toast} from 'sonner';
import type {GameState} from '@/lib/types';
import type {SupportCoupon,SupportFeed} from '@/lib/parent-support-client';
import {weeksLeft} from '@/lib/parent-support-client';
import {supportOffers,acceptSupport,refuseSupport,facilityFund,SUPPORT_FACILITIES} from '@/lib/parent-support';

const PURPOSE:Record<SupportCoupon['purpose'],string>={capital:'구단주 출자',sponsor:'계열사 스폰서 계약',facility:'시설 투자 지원'};
const FACILITY:Record<string,string>={training:'팀 훈련실',analysis:'전력 분석실',academy:'아카데미',wellness:'회복 센터'};
const money=(n:number,currency='USD')=>{try{return new Intl.NumberFormat('en-US',{style:'currency',currency,maximumFractionDigits:0}).format(n);}catch{return n.toLocaleString('en-US')+' '+currency;}};
async function readFeed():Promise<SupportFeed|null>{try{const r=await fetch('/api/parent-support',{cache:'no-store'});if(!r.ok)return null;const body=await r.json() as {feed?:SupportFeed|null}|null;return body?.feed||null;}catch{return null;}}

export function SupportCoupons({game,onChange,disabled}:{game:GameState;onChange:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean}){
 const [feed,setFeed]=useState<SupportFeed|null>(null),[busy,setBusy]=useState(false);
 const owner=game.mode==='owner';
 const refresh=useCallback(async()=>{if(!owner){setFeed(null);return null;}const f=await readFeed();setFeed(f);return f;},[owner]);
 useEffect(()=>{void refresh();const again=()=>void refresh();window.addEventListener('lgp:support-changed',again);return()=>window.removeEventListener('lgp:support-changed',again);},[refresh,game.slot,game.club]);
 const offers=supportOffers(game,feed),deals=(game.supportDeals||[]).filter(d=>d.paid<d.payments.length),funds=SUPPORT_FACILITIES.filter(k=>facilityFund(game,k)>0);
 if(!owner||(!offers.length&&!deals.length&&!funds.length))return null;
 // the feed is read again right before the answer, so a coupon withdrawn or expired meanwhile is not accepted
 async function answer(coupon:SupportCoupon,accept:boolean){
  if(busy)return;setBusy(true);
  try{const fresh=await readFeed();if(!fresh){toast.error('이 지원 약정은 더 이상 이행 수령할 수 없습니다. 목록을 새로 고치세요.');setFeed(null);return;}setFeed(fresh);
   const c=fresh.coupons.find(x=>x.id===coupon.id);if(!c){toast.error('이 지원 약정은 더 이상 이행 수령할 수 없습니다. 목록을 새로 고치세요.');return;}
   onChange(s=>{if(accept)acceptSupport(s,c,fresh);else refuseSupport(s,c,fresh);},accept?'지원 약정 이행을 수령했습니다.':'지원 약정을 거절했습니다. 모기업에 반환됩니다.');}
  finally{setBusy(false);}
 }
 return <section className="panel support-coupons" data-support-coupons={offers.length} style={{display:'grid',gap:10}}>
  <h3>모기업 지원 약정</h3>
  {offers.length>0&&feed&&<p className="muted"><span>약정 체결 그룹</span>: <span translate="no">{feed.issuer.company}</span> · <span>이행 수령한 지원 약정은 되돌릴 수 없습니다.</span> <span>약정이 만료되면 모기업에 반환됩니다.</span></p>}
  {offers.map(({coupon:c,blocked})=><div key={c.id} className="support-coupon" data-coupon={c.id} style={{display:'flex',flexWrap:'wrap',gap:'6px 14px',alignItems:'center',borderTop:'1px solid rgba(127,127,127,.25)',paddingTop:8}}>
   <div style={{flex:'1 1 240px'}}><strong>{PURPOSE[c.purpose]}</strong> <b translate="no">{money(c.amount,c.currency)}</b>
    <p className="muted" style={{margin:'2px 0 0'}}>{feed&&<span>약정 만료까지 {weeksLeft(c,feed)}주</span>}{c.purpose==='sponsor'&&c.years&&<> · <span>{c.years}년 분할 · 시즌당 {money(Math.floor(c.amount/c.years),c.currency)}</span></>}{c.purpose==='facility'&&<> · <span>대상 시설</span>: <span>{FACILITY[c.facilityKey||'']||c.facilityKey}</span></>}</p>
    {blocked&&<p className="muted" style={{margin:'2px 0 0'}}>이 게임에 없는 시설이라 약정 이행을 수령할 수 없습니다. 약정을 거절하면 모기업에 반환됩니다.</p>}</div>
   <div className="button-row" style={{display:'flex',gap:8}}><Button disabled={disabled||busy||!!blocked} onClick={()=>void answer(c,true)}>약정 이행 수령</Button><Button variant="outline" disabled={disabled||busy} onClick={()=>void answer(c,false)}>약정 거절</Button></div>
  </div>)}
  {deals.map(d=><p key={d.id} className="muted" style={{margin:0}}><span translate="no">{d.company}</span> · <span>계열사 스폰서 계약 {d.paid}/{d.payments.length}회 지급</span> · <span>다음 시즌 {money(d.payments[d.paid])}</span></p>)}
  {funds.map(k=><p key={k} className="muted" style={{margin:0}}><span>{FACILITY[k]} 시설 지원금 {money(facilityFund(game,k))}</span> · <span>시설 확장 때 먼저 사용됩니다.</span></p>)}
 </section>;
}
