'use client';
// Parent-company support coupons (owner careers). The panel exists only when the runtime offers the coupon channel
// (env.PARENT_SUPPORT behind /api/parent-support); without it nothing is drawn and nothing is reported.
import {useEffect,useState} from 'react';
import {toast} from 'sonner';
import {Button} from '@/components/ui/button';
import type {Game} from '@/lib/game';
import {money} from '@/lib/rules';
import {readFeed,weeksLeft,type SupportCoupon,type SupportFeed} from '@/lib/parent-support-client';
import {acceptSupport,declineSupport,pendingCoupons,supportContext,claimBlock,sponsorSchedule,FACILITY_KEYS,facilityFund,type ParentSupportState} from '@/lib/parent-support';
import type {Mutate} from './roster-center';
import {Panel} from './game-ui';

const PURPOSE:Record<string,string>={capital:'구단주 출자',sponsor:'계열사 스폰서 계약',facility:'시설 투자 지원'};
const FACILITY:Record<string,string>={stadium:'홈구장 확충',training:'육성 시설',medical:'의료 · 재활 센터',scouting:'스카우트 네트워크',youth:'유소년 시설'};
async function fetchFeed():Promise<SupportFeed|null>{
 try{const r=await fetch('/api/parent-support',{cache:'no-store'});if(!r.ok)return null;const body=await r.json() as {feed?:unknown};return readFeed(body.feed);}catch{return null;}
}
export function ParentSupportPanel({g,slot,mutate,save}:{g:Game;slot:number;mutate:Mutate;save:()=>Promise<void>}){
 const [feed,setFeed]=useState<SupportFeed|null>(null),[working,setWorking]=useState('');
 useEffect(()=>{let live=true;const load=()=>void fetchFeed().then(next=>{if(live)setFeed(next);});load();window.addEventListener('lgp:support-changed',load);return()=>{live=false;window.removeEventListener('lgp:support-changed',load);};},[]);
 const ctx=supportContext(g,slot);
 if(!feed||!slot||!ctx.owned)return null;
 const list=pendingCoupons(g,slot,feed),ps=g.parentSupport as ParentSupportState|undefined,deals=sponsorSchedule(g),funds=FACILITY_KEYS.filter(k=>facilityFund(g,k)>0);
 const act=async(c:SupportCoupon,accept:boolean)=>{
  if(working)return;setWorking(c.id);
  try{
   // the feed is read again so a coupon cancelled or expired in Sports Empire meanwhile is not applied
   const fresh=await fetchFeed();if(!fresh){setFeed(null);return;}setFeed(fresh);
   if(!pendingCoupons(g,slot,fresh).some(x=>x.id===c.id)){toast.error('이 지원 약정은 더 이상 이행 수령할 수 없습니다. 목록을 새로 고칩니다.');return;}
   mutate(x=>accept?acceptSupport(x,slot,c,fresh):declineSupport(x,slot,c,fresh),accept?'지원 약정 이행을 수령했습니다.':'지원 약정을 거절했습니다. 모기업에 반환됩니다.');
   await save().catch(()=>undefined);
  }finally{setWorking('');}
 };
 return <Panel title="모기업 지원 약정" className="mb-5 parent-support" aside={<span className="muted">약정 체결 그룹 · {feed.issuer.company}</span>}>
  <div className="p-5 space-y-4" data-parent-support={list.length}>
   {!list.length&&<p className="hint">대기 중인 지원 약정이 없습니다.</p>}
   {list.map(c=>{const blocked=claimBlock(c,ctx);return <div key={c.id} className="info-strip parent-coupon" data-coupon={c.id}>
    <div><strong>{PURPOSE[c.purpose]}</strong> · <b>{money(c.amount)}</b></div>
    <small className="block">약정 만료까지 {weeksLeft(c,feed)}주 · 약정이 만료되면 모기업에 반환됩니다.</small>
    {c.purpose==='sponsor'&&<small className="block">{c.years}년 분할 · 시즌당 {money(Math.floor(c.amount/(c.years||1)))}</small>}
    {c.purpose==='facility'&&<small className="block">대상 시설 · {FACILITY[c.facilityKey||'']||c.facilityKey}</small>}
    {blocked&&<p className="hint">이 게임에 없는 시설이라 약정 이행을 수령할 수 없습니다. 약정을 거절하면 모기업에 반환됩니다.</p>}
    <div className="flex gap-2 mt-2"><Button size="sm" disabled={!!blocked||!!working||!!g.match} onClick={()=>void act(c,true)}>약정 이행 수령</Button><Button size="sm" variant="outline" disabled={!!working} onClick={()=>void act(c,false)}>약정 거절</Button></div>
   </div>;})}
   {list.length>0&&<p className="hint">이행 수령한 지원 약정은 되돌릴 수 없습니다. 구단주 출자는 즉시 구단 운영 자금에 더해지고, 스폰서 계약은 시즌마다 나누어 들어오며, 시설 지원은 해당 시설 확충에만 쓰입니다.</p>}
   {deals.length>0&&<div><b>계열사 스폰서 계약</b><ul className="hint">{deals.map((d,i)=><li key={i}>{d.year} · {money(d.amount)}</li>)}</ul></div>}
   {funds.length>0&&<div><b>시설 투자 지원</b><ul className="hint">{funds.map(k=><li key={k}>{FACILITY[k]} · {money(facilityFund(g,k))}</li>)}</ul></div>}
   {!!ps?.receipts.length&&<p className="hint">처리한 지원 약정 {ps.receipts.length}건</p>}
  </div>
 </Panel>;
}
