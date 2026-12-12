'use client';
// Backlog CM-08: finish the main decisions on the work item itself — cover today's line-up while keeping the plan,
// renew an expiring contract, answer/sign/withdraw an offer, set match-preparation training — without leaving home.
import type {Game} from '@/lib/game';
import type {WorkItem} from '@/lib/work-items';
import {keepPlanCoverToday,planView} from '@/lib/lineup-plan';
import {renewContract} from '@/lib/transfers';
import {myOffers} from '@/lib/transfer-offers';
import {OfferCard} from './transfer-deal';
import './scout-panel.css';
type Act=(fn:(g:Game)=>Game,success?:string)=>void;
const days=(a:string,b:string)=>Math.round((Date.parse(b)-Date.parse(a))/86400000);
export function WorkDirect({g,x,act,disabled}:{g:Game;x:WorkItem;act:Act;disabled?:boolean}){
 const off=disabled||!!g.match;
 if(x.kind==='lineup')return <div className="work-actions"><button type="button" className="primary" disabled={off} onClick={()=>act(keepPlanCoverToday,'오늘 선발만 대체했습니다. 원래 계획은 보존됩니다.')}>계획 유지 · 오늘만 대체</button></div>;
 if(x.kind==='lineup-plan')return <ul className="work-sublist">{planView(g).map(e=><li key={e.slot}><span>{e.plannedName} → {e.subName}</span><small className="muted">{e.reasonText} · {e.day}</small></li>)}</ul>;
 if(x.kind==='contract'){
  const list=(g.finance?.contracts||[]).filter(c=>c.club===g.teamId&&!c.loan&&c.end>=g.day&&days(g.day,c.end)<=90).sort((a,b)=>a.end.localeCompare(b.end)).slice(0,6);
  return <ul className="work-sublist">{list.map(c=>{const p=g.players.find(p=>p.id===c.player);return p?<li key={c.id}><span>{p.name} · <small className="muted">{c.end}</small></span><button type="button" className="secondary" disabled={off} onClick={()=>act(y=>renewContract(y,p.id),'3년 재계약했습니다.')}>3년 재계약</button></li>:null;})}</ul>;
 }
 if(x.kind==='offer'){const list=myOffers(g).filter(o=>o.status==='countered'||o.status==='agreed'||o.status==='pending').slice(0,4);return <div className="offer-list">{list.map(o=><OfferCard key={o.id} g={g} o={o} act={act} compact/>)}</div>;}
 if(x.kind==='prep'&&g.training!=='경기 준비')return <div className="work-actions"><button type="button" className="secondary" disabled={off} onClick={()=>act(y=>({...y,training:'경기 준비'}),'팀 훈련을 경기 준비로 바꿨습니다.')}>팀 훈련을 경기 준비로</button></div>;
 return null;
}
