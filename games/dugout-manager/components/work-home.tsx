'use client';
import {Mandates} from './mandates';
// Backlog CM-04/CM-05/CM-08: the work home. What needs the user now, grouped by kind, with deadline, owner, impact and
// a button that opens the screen where it is done (the line-up repair and the best sponsor offer can be settled right
// here); below it the delegation scope that decides when auto-progress stops.
import {useState} from 'react';
import {ListChecks,AlertTriangle,Settings2} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/rules';
import {autoSelectLineup} from '@/lib/roster';
import {officeAction} from '@/lib/office-adapter';
import {signFreeAgentDeal,signTrade,signExtension,reviseTrade,reviseExtension,talkKind} from '@/lib/trade-talks';
import {WorkDirect} from './work-direct';
import {workItems,groupedNews,delegation,setDelegation,STOP_LABEL,type Delegation,type WorkItem} from '@/lib/work-items';
import type {Mutate} from './roster-center';
import './work-home.css';
import './club-desk.css';

type Filter='all'|'required'|'team'|'money';
const TEAM=new Set(['lineup','injury','draft','redistribution','offer','promise','succession']),MONEY=new Set(['cash','cash-floor','sponsor','contract','window','tax','fa-offer','talk']);
const FILTERS:[Filter,string][]=[['all','전체'],['required','필수'],['team','팀 운영'],['money','재정·계약']];
export function WorkHome({g,go,mutate,disabled}:{g:Game;go:(page:string)=>void;mutate:Mutate;disabled?:boolean}){
 const [filter,setFilter]=useState<Filter>('all'),[open,setOpen]=useState(false),[floor,setFloor]=useState('');
 const items=workItems(g),shown=items.filter(x=>filter==='all'||(filter==='required'?x.required:filter==='team'?TEAM.has(x.kind):MONEY.has(x.kind)));
 const d=delegation(g),news=groupedNews(g,5),required=items.filter(x=>x.required).length,club=g.career.clubJob;
 const toggle=(k:keyof Delegation['stopOn'])=>mutate(x=>setDelegation(x,{[k]:!d.stopOn[k]}),'위임 범위를 저장했습니다.');
 const quick=(x:WorkItem)=>x.quick==='lineup'&&club?<button type="button" className="work-quick" disabled={disabled} onClick={()=>mutate(s=>autoSelectLineup(s,club),'라인업을 자동으로 정리했습니다.')}>자동 정리</button>:x.quick==='sign'&&x.target?<button type="button" className="work-quick" disabled={disabled} onClick={()=>mutate(s=>signFreeAgentDeal(s,x.target!),'계약을 체결했습니다.')}>서명</button>:x.quick==='sign-talk'&&x.target?<button type="button" className="work-quick" disabled={disabled} onClick={()=>mutate(s=>{const o=s.offerBook?.offers.find(o=>o.id===x.target);return o&&talkKind(o)==='trade'?signTrade(s,x.target!):signExtension(s,x.target!);},'계약을 체결했습니다.')}>서명</button>:x.quick==='meet-counter'&&x.target?<button type="button" className="work-quick" disabled={disabled} onClick={()=>mutate(s=>{const o=s.offerBook?.offers.find(o=>o.id===x.target)!;return talkKind(o)==='trade'?reviseTrade(s,o.id,o.counter!.fee):reviseExtension(s,o.id,o.counter!.wage,o.terms.years);},'제안 조건을 수정했습니다.')}>요구 조건 수락</button>:x.quick==='sponsor'&&x.target?<button type="button" className="work-quick" disabled={disabled} onClick={()=>mutate(s=>officeAction(s,{type:'sponsor',id:x.target!}),'최고액 스폰서 제안을 수락했습니다.')}>최고액 제안 수락</button>:null;
 return <section className="work-home" aria-label="할 일">
  <div className="work-head"><h2><ListChecks size={17}/> 할 일</h2><span className="work-sub">{required?<span className="work-required-count">필수 {required}건</span>:<span>필수 항목 없음</span>}</span></div>
  <div className="work-filters" role="group" aria-label="할 일 분류">{FILTERS.map(([id,label])=><button key={id} type="button" className={filter===id?'active':''} aria-pressed={filter===id} onClick={()=>setFilter(id)}>{label}</button>)}</div>
  {shown.length?<ul className="work-list">{shown.map(x=><li key={x.id} className={x.required?'required':''}>
   <div className="work-main">{x.required&&<AlertTriangle size={14} aria-label="필수"/>}<strong>{x.title}</strong>{x.count>1&&<span className="work-count">×{x.count}</span>}<span className="work-detail">{x.detail}</span></div>
   <div className="work-meta"><span><span>담당</span> <b>{x.assignee}</b></span>{x.due&&<span><span>기한</span> <b>{x.due}</b></span>}</div>
   <p className="work-impact">{x.impact}</p>{x.uncertainty&&<p className="work-uncertain">{x.uncertainty}</p>}<WorkDirect g={g} x={x} mutate={mutate} disabled={disabled}/>
   <div className="work-actions">{quick(x)}<button type="button" onClick={()=>go(x.action.view)}>{x.action.label}</button></div>
  </li>)}</ul>:<p className="work-empty">지금 처리할 일이 없습니다.</p>}
  {!!news.length&&<div className="work-messages"><h3>최근 소식</h3><ul>{news.map(m=><li key={m.text}><span className="work-day">{m.date}</span><span>{m.text}</span>{m.count>1&&<span className="work-count">×{m.count}</span>}</li>)}</ul></div>}
  <div className="work-delegation">
   <button type="button" className="work-toggle" aria-expanded={open} onClick={()=>setOpen(!open)}><Settings2 size={14}/> 자동 진행 위임 범위</button>
   {open&&<div className="work-delegation-body">
    <p className="work-note">자동 진행 중 새 필수 항목(이사회 신임 투표·최후통첩, 적자, 최소 잔고 미만)이 생기면 항상 멈춥니다. 라인업과 드래프트 지명은 위임 중에 코치진·스카우트가 정합니다. 아래 항목에서도 멈출지 고르세요.</p>
    {(Object.keys(STOP_LABEL) as (keyof Delegation['stopOn'])[]).map(k=><label key={k} className="work-check"><input type="checkbox" checked={d.stopOn[k]} disabled={disabled} onChange={()=>toggle(k)}/><span>{STOP_LABEL[k]}</span></label>)}
    {g.career?.mode==='manager'&&<Mandates d={d} host={g} resolve={response=>mutate(x=>setDelegation(x,{response}))} disabled={disabled} save={rules=>mutate(x=>setDelegation(x,{rules}))}/>}
   <form className="work-floor" onSubmit={e=>{e.preventDefault();const v=Math.max(0,Math.round(Number(floor)||0));mutate(x=>setDelegation(x,{cashFloor:v}),'위임 범위를 저장했습니다.');setFloor('');}}>
     <label><span>최소 잔고</span><input type="number" min={0} step={100000} inputMode="numeric" value={floor} placeholder={String(d.cashFloor)} onChange={e=>setFloor(e.target.value)} disabled={disabled}/></label>
     <button type="submit" disabled={disabled}>저장</button>
     <span className="work-sub">{d.cashFloor>0?<span>현재 {money(d.cashFloor)} 아래로 내려가면 멈춤</span>:<span>사용 안 함</span>}</span>
    </form>
   </div>}
  </div>
 </section>;
}
