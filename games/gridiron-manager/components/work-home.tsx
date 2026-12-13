'use client';
import {Mandates} from './mandates';
// Backlog CM-04/CM-05/CM-08: the work home. What needs the user now, grouped by kind, with deadline, owner, impact,
// a button that opens the screen where it is done and, where the rule is simple, a button that does it here. A table
// view sorts by deadline or owner for comparison. Below it, the delegation scope that decides when auto-progress stops.
import {useState} from 'react';
import {ListChecks,AlertTriangle,Settings2,LayoutGrid,Table2} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {workItems,groupedNews,delegation,setDelegation,applyWorkFix,STOP_LABEL,type Delegation,type WorkItem} from '@/lib/work-items';
import type {Act} from './roster-center';
import './work-home.css';

type Filter='all'|'required'|'team'|'money';
type Sort='due'|'assignee';
const TEAM=new Set(['match','depth','injury','draft','job','promise']),MONEY=new Set(['trade','offer','cash','cash-floor','cap','contract','window','portal','sponsor']);
const FILTERS:[Filter,string][]=[['all','전체'],['required','필수'],['team','팀 운영'],['money','재정·계약']];
function Actions({x,go,act,disabled}:{x:WorkItem;go:(tab:string)=>void;act:Act;disabled?:boolean}){
 return <div className="work-actions">{x.fix&&<button type="button" className="work-fix" disabled={disabled} onClick={()=>act(d=>applyWorkFix(d,x.fix!.id),'뎁스 차트를 출전 가능한 선수로 정리했습니다.')}>{x.fix.label}</button>}<button type="button" onClick={()=>go(x.action.view)}>{x.action.label}</button></div>;
}
export function WorkHome({g,go,act,disabled}:{g:Game;go:(tab:string)=>void;act:Act;disabled?:boolean}){
 const [filter,setFilter]=useState<Filter>('all'),[table,setTable]=useState(false),[sort,setSort]=useState<Sort>('due'),[open,setOpen]=useState(false),[floor,setFloor]=useState('');
 const items=workItems(g),shown=items.filter(x=>filter==='all'||(filter==='required'?x.required:filter==='team'?TEAM.has(x.kind):MONEY.has(x.kind)));
 const rows=sort==='due'?shown:[...shown].sort((a,b)=>a.assignee.localeCompare(b.assignee,'ko')||(a.due||'9999').localeCompare(b.due||'9999'));
 const d=delegation(g),news=groupedNews(g,5),required=items.filter(x=>x.required).length;
 const toggle=(k:keyof Delegation['stopOn'])=>act(x=>setDelegation(x,{[k]:!d.stopOn[k]}),'위임 범위를 저장했습니다.');
 return <section className="panel work-home" aria-label="할 일">
  <div className="work-head"><h2><ListChecks size={18}/> 할 일</h2><span className="small">{required?<span className="work-required-count">필수 {required}건</span>:<span className="muted">필수 항목 없음</span>}</span></div>
  <div className="work-toolbar" role="group" aria-label="할 일 분류">{FILTERS.map(([id,label])=><button key={id} type="button" className={filter===id?'active':''} aria-pressed={filter===id} onClick={()=>setFilter(id)}>{label}</button>)}<span className="work-spacer"/>
   <button type="button" aria-pressed={!table} className={!table?'active':''} onClick={()=>setTable(false)}><LayoutGrid size={13} className="inline"/> <span>카드</span></button><button type="button" aria-pressed={table} className={table?'active':''} onClick={()=>setTable(true)}><Table2 size={13} className="inline"/> <span>표</span></button></div>
  {!shown.length?<p className="work-empty">지금 처리할 일이 없습니다.</p>:table?<div className="work-table-wrap"><table className="work-table"><thead><tr><th scope="col">항목</th><th scope="col">내용</th><th scope="col" aria-sort={sort==='assignee'?'ascending':'none'}><button type="button" onClick={()=>setSort('assignee')}>담당</button></th><th scope="col" aria-sort={sort==='due'?'ascending':'none'}><button type="button" onClick={()=>setSort('due')}>기한</button></th><th scope="col">영향</th><th scope="col">행동</th></tr></thead>
   <tbody>{rows.map(x=><tr key={x.id} className={x.required?'required':''}><th scope="row">{x.required&&<AlertTriangle size={13} className="inline" aria-label="필수"/>} {x.title}{x.count>1&&<span className="work-count">×{x.count}</span>}</th><td>{x.detail}</td><td>{x.assignee}</td><td>{x.due||'—'}</td><td>{x.impact}</td><td><Actions x={x} go={go} act={act} disabled={disabled}/></td></tr>)}</tbody></table></div>
  :<ul className="work-list">{rows.map(x=><li key={x.id} className={x.required?'required':''}>
   <div className="work-main">{x.required&&<AlertTriangle size={14} aria-label="필수"/>}<strong>{x.title}</strong>{x.count>1&&<span className="work-count">×{x.count}</span>}<span className="work-detail">{x.detail}</span></div>
   <div className="work-meta"><span><span>담당</span> <b>{x.assignee}</b></span>{x.due&&<span><span>기한</span> <b>{x.due}</b></span>}</div>
   <p className="work-impact">{x.impact}</p>
   <Actions x={x} go={go} act={act} disabled={disabled}/>
  </li>)}</ul>}
  {!!news.length&&<div className="work-news"><h3>최근 소식</h3><ul>{news.map(m=><li key={m.text}><span className="work-day">{m.date}</span><span>{m.text}</span>{m.count>1&&<span className="work-count">×{m.count}</span>}</li>)}</ul></div>}
  <div className="work-delegation">
   <button type="button" className="work-toggle" aria-expanded={open} onClick={()=>setOpen(!open)}><Settings2 size={14}/> 자동 진행 위임 범위</button>
   {open&&<div className="work-delegation-body">
    <p className="work-note">자동 진행 중 새 필수 항목(FA 협상 답변, 트레이드 협상 답변, 이사회 신임 투표·최후통첩, 운영 자본 적자, 최소 잔고 미만)이 생기면 항상 멈춥니다. 경기 지휘·뎁스 차트·드래프트 지명은 위임 중에 코치진과 스카우트진이 맡습니다. 아래 항목에서도 멈출지 고르세요.</p>
    {(Object.keys(STOP_LABEL) as (keyof Delegation['stopOn'])[]).map(k=><label key={k} className="work-check"><input type="checkbox" checked={d.stopOn[k]} disabled={disabled} onChange={()=>toggle(k)}/><span>{STOP_LABEL[k]}</span></label>)}
    {g.career?.mode==='manager'&&<Mandates d={d} host={g} resolve={response=>act(x=>setDelegation(x,{response}))} disabled={disabled} save={rules=>act(x=>setDelegation(x,{rules}))}/>}
   <form className="work-floor" onSubmit={e=>{e.preventDefault();const v=Math.max(0,Math.round(Number(floor)||0));act(x=>setDelegation(x,{cashFloor:v}),'위임 범위를 저장했습니다.');setFloor('');}}>
     <label><span>최소 잔고</span><input type="number" min={0} step={1000000} inputMode="numeric" value={floor} placeholder={String(d.cashFloor)} onChange={e=>setFloor(e.target.value)} disabled={disabled}/></label>
     <button type="submit" disabled={disabled}>저장</button>
     <span className="muted small">{d.cashFloor>0?<span>현재 {money(d.cashFloor)} 아래로 내려가면 멈춤</span>:<span>사용 안 함</span>}</span>
    </form>
   </div>}
  </div>
 </section>;
}
