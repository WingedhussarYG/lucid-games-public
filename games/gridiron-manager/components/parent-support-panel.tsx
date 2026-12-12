'use client';
// Parent-company support (Sports Empire coupons). Shown only for an owner career when the runtime can read Sports
// Empire's save and there is something to decide or an active deal; otherwise nothing is rendered.
import {useCallback,useEffect,useState} from 'react';
import {Button} from '@/components/ui/button';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import type {CouponView} from '@/lib/parent-support';
import {Panel} from './game-ui';
type Feed={available:boolean;issuer?:{company:string;week:number};coupons:CouponView[]}|null;
const FACILITY:Record<string,string>={training:'훈련 시설',medical:'의료 시설',scouting:'스카우트 시설',stadium:'경기장'};
const PURPOSE:Record<string,string>={capital:'구단주 출자',sponsor:'계열사 스폰서 계약',facility:'시설 투자 지원'};
export function ParentSupportPanel({g,busy,load,decide}:{g:Game;busy:boolean;load:()=>Promise<Feed>;decide:(id:string,decision:'claim'|'decline')=>Promise<void>}){
 const [feed,setFeed]=useState<Feed>(null),[working,setWorking]=useState('');
 const owner=g.career.mode==='owner',slotKey=`${g.teamId}:${g.parentSupport?.receipts.length??0}`;
 const refresh=useCallback(()=>{if(!owner){setFeed(null);return;}void load().then(setFeed);},[owner,load]);
 useEffect(()=>{refresh();},[refresh,slotKey]);
 // the website tells the game frame when Sports Empire saved; the desktop window refreshes on focus (no polling)
 useEffect(()=>{const again=()=>refresh();const seen=()=>{if(document.visibilityState==='visible')refresh();};window.addEventListener('lgp:support-changed',again);window.addEventListener('focus',again);document.addEventListener('visibilitychange',seen);return()=>{window.removeEventListener('lgp:support-changed',again);window.removeEventListener('focus',again);document.removeEventListener('visibilitychange',seen);};},[refresh]);
 if(!owner)return null;
 const deals=(g.parentSupport?.sponsors??[]).filter(d=>d.team===g.teamId&&d.paidYears<d.years),funds=Object.entries(g.parentSupport?.funds??{}).filter(([,v])=>v&&v>0);
 const coupons=feed?.available?feed.coupons:[];
 if(!coupons.length&&!deals.length&&!funds.length)return null;
 const act=async(id:string,decision:'claim'|'decline')=>{setWorking(id);try{await decide(id,decision);}catch{/* the caller shows the error */}finally{setWorking('');refresh();}};
 return <div className="parent-support" data-parent-support={coupons.length}><Panel>
  <span className="eyebrow">PARENT COMPANY</span><h3 className="section-title mt-2">모기업 지원 약정</h3>
  {coupons.length>0&&<p className="small muted mb-3">약정 체결 그룹: {feed?.issuer?.company||'모기업'} · 약정 이행을 수령하면 그 즉시 구단 장부에 반영되고, 약정을 거절하면 모기업이 약정 대기금을 돌려받습니다. 이행 수령한 지원 약정은 되돌릴 수 없습니다.</p>}
  <div className="stack">{coupons.map(c=><div key={c.id} className="news-item" data-coupon={c.id}>
   <div className="row justify-between flex-wrap gap-2"><strong className="scorefont text-xl">{money(c.amount)}</strong><span className="small text-primary">{PURPOSE[c.purpose]}</span></div>
   <p className="small muted mt-1">{c.purpose==='sponsor'?<span>{c.years}년 분할 · 시즌당 {money(Math.floor(c.amount/(c.years||1)))} · 첫 해분은 수령 즉시 입금</span>:c.purpose==='facility'?<span>{FACILITY[c.facilityKey||'']||c.facilityKey} 공사에만 쓰는 적립금</span>:<span>구단 운영 자본에 바로 더해집니다.</span>} · <span>약정 만료까지 {c.weeksLeft}주</span></p>
   {c.blocked&&<p className="small mt-1" role="note">이 구단에 없는 시설용 지원입니다. 거절만 할 수 있습니다.</p>}
   <div className="row mt-2"><Button size="sm" disabled={busy||!!working||!!c.blocked} onClick={()=>void act(c.id,'claim')}>약정 이행 수령</Button><Button size="sm" variant="outline" disabled={busy||!!working} onClick={()=>void act(c.id,'decline')}>약정 거절</Button>{working===c.id&&<span role="status" className="small text-primary">처리 중…</span>}</div>
  </div>)}</div>
  {(deals.length>0||funds.length>0)&&<div className="mt-4 small">{deals.map(d=><p key={d.id}>계열사 스폰서 계약 · {d.company}: {d.paidYears}/{d.years}년 지급 · 다음 시즌 {money(d.payments[d.paidYears]??0)}</p>)}{funds.map(([k,v])=><p key={k}>시설 공사 적립금 · {FACILITY[k]||k}: {money(v!)}</p>)}</div>}
 </Panel></div>;
}
