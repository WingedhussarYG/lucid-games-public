'use client';
import {Mandates} from './mandates';
// Backlog CM-04/CM-05: the work home. What needs the user now, grouped by kind, with deadline, owner, impact and a
// button that opens the screen where it is done; below it the delegation scope that decides when auto-progress stops.
import {useState} from 'react';
import {ListChecks,AlertTriangle,Settings2} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import type {View} from '@/lib/career-navigation';
import {workItems,groupedMessages,delegation,setDelegation,STOP_LABEL,type Delegation} from '@/lib/work-items';
import './work-home.css';
import {WorkDirect} from './work-direct';

type Filter='all'|'required'|'team'|'money';
const TEAM=new Set(['lineup','lineup-plan','injury','readiness','prep']),MONEY=new Set(['cash','cash-floor','payment','sponsor','contract','window','offer']);
const FILTERS:[Filter,string][]=[['all','전체'],['required','필수'],['team','팀 운영'],['money','재정·계약']];
export function WorkHome({g,go,act,disabled}:{g:Game;go:(v:View)=>void;act:(fn:(g:Game)=>Game,success?:string)=>void;disabled?:boolean}){
 const [filter,setFilter]=useState<Filter>('all'),[open,setOpen]=useState(false),[floor,setFloor]=useState('');
 const items=workItems(g),shown=items.filter(x=>filter==='all'||(filter==='required'?x.required:filter==='team'?TEAM.has(x.kind):MONEY.has(x.kind)));
 const d=delegation(g),messages=groupedMessages(g,5),required=items.filter(x=>x.required).length;
 const toggle=(k:keyof Delegation['stopOn'])=>act(x=>setDelegation(x,{[k]:!d.stopOn[k]}),'위임 범위를 저장했습니다.');
 return <section className="panel work-home" aria-label="할 일">
  <div className="panel-head"><h2><ListChecks size={17}/> 할 일</h2><span className="muted">{required?<span className="work-required-count">필수 {required}건</span>:<span>필수 항목 없음</span>}</span></div>
  <div className="work-filters" role="group" aria-label="할 일 분류">{FILTERS.map(([id,label])=><button key={id} type="button" className={filter===id?'active':''} aria-pressed={filter===id} onClick={()=>setFilter(id)}>{label}</button>)}</div>
  {shown.length?<ul className="work-list">{shown.map(x=><li key={x.id} className={x.required?'required':''}>
   <div className="work-main">{x.required&&<AlertTriangle size={14} aria-label="필수"/>}<strong>{x.title}</strong>{x.count>1&&<span className="work-count">×{x.count}</span>}<span className="work-detail">{x.detail}</span></div>
   <div className="work-meta"><span><span>담당</span> <b>{x.assignee}</b></span>{x.due&&<span><span>기한</span> <b>{x.due}</b></span>}</div>
   <p className="work-impact">{x.impact}</p>
   <WorkDirect g={g} x={x} act={act} disabled={disabled}/>
   <div><button type="button" className="secondary" onClick={()=>go(x.action.view)}>{x.action.label}</button></div>
  </li>)}</ul>:<p className="work-empty">지금 처리할 일이 없습니다.</p>}
  {!!messages.length&&<div className="work-messages"><h3>최근 소식</h3><ul>{messages.map(m=><li key={m.title}><span className="work-day">{m.day}</span><span>{m.title}</span>{m.count>1&&<span className="work-count">×{m.count}</span>}</li>)}</ul></div>}
  <div className="work-delegation">
   <button type="button" className="work-toggle" aria-expanded={open} onClick={()=>setOpen(!open)}><Settings2 size={14}/> 자동 진행 위임 범위</button>
   {open&&<div className="work-delegation-body">
    <p className="work-note">자동 진행 중 새 필수 항목(이사회 신임 투표·최후통첩, 적자, 최소 잔고 미만)이 생기면 항상 멈춥니다. 선발 명단은 위임 중에 코치진이 정합니다. 아래 항목에서도 멈출지 고르세요.</p>
    {(Object.keys(STOP_LABEL) as (keyof Delegation['stopOn'])[]).map(k=><label key={k} className="work-check"><input type="checkbox" checked={d.stopOn[k]} disabled={disabled} onChange={()=>toggle(k)}/><span>{STOP_LABEL[k]}</span></label>)}
    {g.career?.mode==='manager'&&<Mandates d={d} host={g} resolve={response=>act(x=>setDelegation(x,{response}))} disabled={disabled} save={rules=>act(x=>setDelegation(x,{rules}))}/>}
   <form className="work-floor" onSubmit={e=>{e.preventDefault();const v=Math.max(0,Math.round(Number(floor)||0));act(x=>setDelegation(x,{cashFloor:v}),'위임 범위를 저장했습니다.');setFloor('');}}>
     <label><span>최소 잔고</span><input type="number" min={0} step={100000} inputMode="numeric" value={floor} placeholder={String(d.cashFloor)} onChange={e=>setFloor(e.target.value)} disabled={disabled}/></label>
     <button type="submit" className="secondary" disabled={disabled}>저장</button>
     <span className="muted">{d.cashFloor>0?<span>현재 {money(d.cashFloor)} 아래로 내려가면 멈춤</span>:<span>사용 안 함</span>}</span>
    </form>
   </div>}
  </div>
 </section>;
}
