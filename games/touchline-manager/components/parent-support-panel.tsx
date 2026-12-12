'use client';
// Parent-company support coupons for the open owner save. Hidden entirely when the runtime has no channel
// (standalone package, mobile, old launcher), when no coupon is pending, or for manager careers.
import {useCallback,useEffect,useState} from 'react';
import {Building2} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {usableCoupons,claimCoupon,declineCoupon,claimBlock,weeksLeftOf,sponsorInstalments,type Coupon} from '@/lib/parent-support';
import {FACILITIES} from '@/lib/career';
import type {SupportFeed} from '@/lib/parent-support-client';
import './parent-support.css';

const PURPOSE:Record<Coupon['purpose'],string>={capital:'구단주 출자',sponsor:'계열사 스폰서 계약',facility:'시설 투자 지원'};
async function readFeed(g:Game,slot:number):Promise<unknown>{
 const q=new URLSearchParams({slot:String(slot),club:g.teamId,mode:g.career?.sandbox?'sandbox':'player'});
 try{const r=await fetch('/api/parent-support?'+q,{cache:'no-store',credentials:'same-origin'});if(!r.ok)return null;const body=await r.json() as {feed?:unknown};return body?.feed??null;}catch{return null;}
}
export function ParentSupportPanel({g,slot,act,save,disabled}:{g:Game;slot?:number;act:(fn:(g:Game)=>Game,success?:string)=>void;save?:()=>Promise<unknown>;disabled?:boolean}){
 const [feed,setFeed]=useState<unknown>(null),[busy,setBusy]=useState(false);
 const owner=g.career?.mode==='owner',club=g.teamId,sandbox=!!g.career?.sandbox;
 const refresh=useCallback(()=>{if(!slot||!owner)return;void readFeed(g,slot).then(setFeed);},[slot,owner,club,sandbox]);// eslint-disable-line react-hooks/exhaustive-deps
 useEffect(()=>{refresh();const changed=()=>refresh();window.addEventListener('lgp:support-changed',changed);return()=>window.removeEventListener('lgp:support-changed',changed);},[refresh]);
 if(!slot||!owner)return null;
 const {coupons,feed:checked}=usableCoupons(feed,g,slot);
 if(!coupons.length)return null;
 async function decide(c:Coupon,accept:boolean){
  if(busy||!slot)return;setBusy(true);
  try{
   // read the channel again: a coupon cancelled or expired in Sports Empire meanwhile is not claimed
   const fresh=usableCoupons(await readFeed(g,slot),g,slot).feed;
   act(x=>accept?claimCoupon(x,c,slot,fresh as SupportFeed|null):declineCoupon(x,c,slot,fresh as SupportFeed|null),accept?'지원 약정 이행을 수령했습니다.':'지원 약정을 거절했습니다. 모기업에 반환됩니다.');
   await save?.().catch(()=>{});setFeed(fresh);
  }finally{setBusy(false);}
 }
 return <section className="panel parent-support" aria-label="모기업 지원 약정">
  <div className="panel-head"><h2><Building2 size={17}/> 모기업 지원 약정</h2>{checked?.issuer.company&&<span className="muted"><span>약정 체결 그룹</span> · {checked.issuer.company}</span>}</div>
  <p className="support-note">이행 수령한 지원 약정은 되돌릴 수 없습니다. 약정이 만료되면 모기업에 반환됩니다. 자본 출자와 시설 투자 지원은 구단주 출자로 기록되며 배당 가능한 이익에 포함되지 않습니다.</p>
  <ul className="support-list">{coupons.map(c=>{const block=claimBlock(g,c,slot),facility=c.purpose==='facility'?FACILITIES.find(f=>f.id===(c.facilityKey==='youth'?'academy':c.facilityKey)):undefined;
   return <li key={c.id}><div className="support-main"><b>{PURPOSE[c.purpose]}</b><strong>{money(c.amount)}</strong></div>
    <p className="support-detail">{c.purpose==='sponsor'&&c.years?`${c.years}년 분할 · 시즌당 ${money(sponsorInstalments(c.amount,c.years)[0])}`:c.purpose==='facility'?(facility?`대상 시설 · ${facility.name}`:''):'즉시 구단 잔고에 더해집니다.'} · <span>{`약정 만료까지 ${weeksLeftOf(c,checked)}주`}</span></p>
    {block&&<p className="support-block">{block}</p>}
    <div className="support-actions"><button className="primary" disabled={disabled||busy||!!block} onClick={()=>void decide(c,true)}>약정 이행 수령</button><button className="secondary" disabled={disabled||busy} onClick={()=>void decide(c,false)}>약정 거절</button></div></li>;})}</ul>
 </section>;
}
