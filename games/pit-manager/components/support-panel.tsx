'use client';
// Parent-company support coupons for an owner career. Hidden when the runtime has no channel to Sports Empire or nothing is waiting.
import {useCallback,useEffect,useState} from 'react';
import {Button} from '@/components/ui/button';
import {toast} from 'sonner';
import type {Careers} from '@/lib/use-careers';
import {FACILITIES} from '@/lib/data';
import {sponsorPayments,type SupportCoupon} from '@/lib/parent-support-client';
import {Panel} from './pit-ui';
type Row=SupportCoupon&{weeksLeft:number;block:string};
const PURPOSE={capital:'구단주 출자',sponsor:'계열사 스폰서 계약',facility:'시설 투자 지원'} as const;
const fmt=(n:number,c:string)=>`${n.toLocaleString('en-US')} ${c}`;
export function SupportCoupons({c}:{c:Careers}){
 const slot=c.active?.slot,revision=c.active?.revision,[rows,setRows]=useState<Row[]>([]),[company,setCompany]=useState(''),[working,setWorking]=useState(false);
 const refresh=useCallback(async()=>{if(!slot){setRows([]);return;}try{const r=await fetch(`/api/support?slot=${slot}`,{cache:'no-store',credentials:'same-origin',headers:{'x-pit-save':'1'}});const body=await r.json() as {available?:boolean;issuer?:{company?:string};coupons?:Row[]};if(!r.ok||!body?.available){setRows([]);return;}setCompany(String(body.issuer?.company||''));setRows(Array.isArray(body.coupons)?body.coupons:[]);}catch{setRows([]);}},[slot]);
 useEffect(()=>{void refresh();},[refresh,revision]);
 useEffect(()=>{const again=()=>void refresh();window.addEventListener('lgp:support-changed',again);window.addEventListener('focus',again);return()=>{window.removeEventListener('lgp:support-changed',again);window.removeEventListener('focus',again);};},[refresh]);
 const settle=async(id:string,action:'claim'|'decline')=>{if(!slot||!revision||working||c.busy)return;setWorking(true);try{const r=await fetch('/api/support',{method:'POST',cache:'no-store',credentials:'same-origin',headers:{'content-type':'application/json','x-pit-save':'1','if-match':revision},body:JSON.stringify({slot,id,action})});const body=await r.json().catch(()=>({})) as {error?:string};if(!r.ok)throw Error(body?.error||'요청을 처리하지 못했습니다.');toast.success(action==='claim'?'약정 이행분을 수령했습니다.':'약정을 거절했습니다. 모기업에 반환됩니다.');await c.load(slot);}catch(e){toast.error((e as Error).message);}finally{setWorking(false);void refresh();}};
 if(!rows.length)return null;
 return <Panel><h3 className="panel-title">모기업 지원 약정</h3>{company&&<p className="small muted mb-3">발행 그룹: {company}</p>}<div className="stack">{rows.map(row=><div key={row.id} className="news-item"><div className="row justify-between"><b>{PURPOSE[row.purpose]}</b><b className="mono text-primary">{fmt(row.amount,row.currency)}</b></div>
  {row.purpose==='sponsor'&&row.years&&<p className="small mt-1">{row.years}년 분할 · 시즌당 {fmt(sponsorPayments(row.amount,row.years)[0],row.currency)}</p>}
  {row.purpose==='facility'&&<p className="small mt-1">대상 시설: {FACILITIES[row.facilityKey as keyof typeof FACILITIES]??row.facilityKey}</p>}
  <p className="small muted mt-1">약정 만료까지 {row.weeksLeft}주 · 만료되면 모기업에 반환됩니다.</p>
  {row.block&&<p className="small text-amber-300 mt-1">이 게임에 없는 시설이라 수령할 수 없습니다. 거절하면 모기업에 반환됩니다.</p>}
  <div className="row mt-3"><Button size="sm" disabled={working||c.busy||!!row.block} onClick={()=>void settle(row.id,'claim')}>약정 이행 수령</Button><Button size="sm" variant="outline" disabled={working||c.busy} onClick={()=>void settle(row.id,'decline')}>약정 거절</Button></div></div>)}</div><p className="small muted mt-3">이행받은 약정은 되돌릴 수 없습니다. 출자는 운영 자본에 바로 더해지고, 스폰서 계약은 시즌마다 나눠 들어오며, 시설 지원은 해당 시설 공사비로만 씁니다.</p></Panel>;
}
