'use client';
import {Mandates} from './mandates';
// Backlog CM-04/CM-05/CM-08: the work home. What needs the user now (grouped, with deadline, owner and impact) as a
// table that can be filtered and sorted; the main decisions are done right here (confirm, enter the weekend, repair,
// automatic line-up, next season) and the rest open the screen where they are done. Below: the delegation scope.
import {useState} from 'react';
import {ListChecks,AlertTriangle,Settings2} from 'lucide-react';
import type {Game} from '@/lib/types';
import {money} from '@/lib/common';
import {workItems,groupedNews,delegationOf,STOP_LABEL,type Delegation,type WorkItem,type WorkView} from '@/lib/work-items';
import {Button} from '@/components/ui/button';
import {Panel,type Act} from './pit-ui';
import './work-home.css';

type Filter='all'|'required'|'race'|'money'|'development';
const RACE=new Set(['weekend','confirm','season','next-gp','lineup','injury']),MONEY=new Set(['cash','cash-floor','cap','sponsor','partnership','contract','board']),DEV=new Set(['research','car','cap']);
const FILTERS:[Filter,string][]=[['all','전체'],['required','필수'],['race','레이스·드라이버'],['money','재정·계약'],['development','개발·차량']];
type Sort='due'|'owner';
/** Commands that finish an item in place; anything else opens its screen. */
function quick(x:WorkItem,g:Game):{cmd:Record<string,unknown>&{type:string};label:string;done:string}|null{
 if(x.kind==='confirm')return {cmd:{type:'confirm'},label:'결과 확정',done:'레이스 결과를 확정했습니다.'};
 if(x.kind==='next-gp')return {cmd:{type:'nextWeekend'},label:'주말 입장',done:'그랑프리 주말에 입장했습니다.'};
 if(x.kind==='season')return {cmd:{type:'newSeason'},label:'새 시즌 시작',done:'새 시즌을 시작했습니다.'};
 if(x.kind==='car')return {cmd:{type:'repair'},label:'지금 정비',done:'두 차량을 정비했습니다.'};
 if(x.kind==='lineup'&&g.career.mode==='manager')return {cmd:{type:'autoLineup'},label:'자동 배치',done:'출전 가능한 드라이버로 배치했습니다.'};
 return null;
}
export function WorkHome({g,act,busy,go}:{g:Game;act:Act;busy:boolean;go:(view:WorkView)=>void}){
 const [filter,setFilter]=useState<Filter>('all'),[sort,setSort]=useState<Sort>('due'),[open,setOpen]=useState(false),[floor,setFloor]=useState('');
 const items=workItems(g),required=items.filter(x=>x.required).length;
 const shown=items.filter(x=>filter==='all'||(filter==='required'?x.required:filter==='race'?RACE.has(x.kind):filter==='money'?MONEY.has(x.kind):DEV.has(x.kind)));
 if(sort==='owner')shown.sort((a,b)=>a.assignee.localeCompare(b.assignee)||Number(b.required)-Number(a.required));
 const d=delegationOf(g),news=groupedNews(g,5);
 const save=(patch:Partial<Delegation['stopOn']>&{response?:unknown;rules?:Delegation['rules'];cashFloor?:number})=>act({type:'delegation',value:patch},'위임 범위를 저장했습니다.');
 return <Panel className="work-home"><section aria-label="할 일">
  <div className="row justify-between"><h3 className="panel-title work-title"><ListChecks size={17}/> 할 일</h3><span className="small">{required?<span className="work-required-count">필수 {required}건</span>:<span className="muted">필수 항목 없음</span>}</span></div>
  <div className="work-tools"><div className="work-filters" role="group" aria-label="할 일 분류">{FILTERS.map(([id,label])=><button key={id} type="button" className={filter===id?'active':''} aria-pressed={filter===id} onClick={()=>setFilter(id)}>{label}</button>)}</div>
   <label className="work-sort small"><span>정렬</span><select value={sort} onChange={e=>setSort(e.target.value as Sort)}><option value="due">필수·기한 순</option><option value="owner">담당자 순</option></select></label></div>
  {shown.length?<table className="work-table"><thead><tr><th scope="col">업무</th><th scope="col">담당</th><th scope="col">기한</th><th scope="col">영향</th><th scope="col"><span className="sr-only">행동</span></th></tr></thead><tbody>{shown.map(x=>{const q=quick(x,g);return <tr key={x.id} className={x.required?'required':''}>
   <td><div className="work-main">{x.required&&<AlertTriangle size={14} aria-label="필수"/>}<strong>{x.title}</strong>{x.count>1&&<span className="work-count">×{x.count}</span>}</div><span className="work-detail">{x.detail}</span></td>
   <td><span className="work-label">담당</span>{x.assignee}</td><td className="mono"><span className="work-label">기한</span>{x.due??'—'}</td><td className="work-impact"><span className="work-label">영향</span>{x.impact}</td>
   <td className="work-actions">{q&&<Button size="sm" disabled={busy} onClick={()=>act(q.cmd,q.done)}>{q.label}</Button>}<Button size="sm" variant="outline" onClick={()=>go(x.action.view)}>{x.action.label}</Button></td>
  </tr>;})}</tbody></table>:<p className="work-empty small muted">지금 처리할 일이 없습니다.</p>}
  {!!news.length&&<div className="work-messages"><h4>최근 소식</h4><ul>{news.map(m=><li key={m.text}><span className="work-day mono">{m.day}</span><span>{m.text}</span>{m.count>1&&<span className="work-count">×{m.count}</span>}</li>)}</ul></div>}
  <div className="work-delegation">
   <button type="button" className="work-toggle" aria-expanded={open} onClick={()=>setOpen(!open)}><Settings2 size={14}/> 자동 진행 위임 범위</button>
   {open&&<div className="work-delegation-body">
    <p className="small muted">자동 진행 중 새 필수 항목(이사회 신임 투표·최후통첩, 적자, 최소 잔고 미만, 출전할 수 없는 레이스 드라이버)이 생기면 항상 멈춥니다. 그랑프리 주말 진행·결과 확정·새 시즌은 위임받은 감독·지원진이 처리합니다. 아래 항목에서도 멈출지 고르세요.</p>
    {(Object.keys(STOP_LABEL) as (keyof Delegation['stopOn'])[]).map(k=><label key={k} className="work-check"><input type="checkbox" checked={d.stopOn[k]} disabled={busy} onChange={()=>save({[k]:!d.stopOn[k]})}/><span>{STOP_LABEL[k]}</span></label>)}
    {g.career?.mode==='manager'&&<Mandates d={d} host={g} resolve={response=>save({response})} disabled={busy} save={rules=>save({rules})}/>}
   <form className="work-floor" onSubmit={e=>{e.preventDefault();save({cashFloor:Math.max(0,Math.round(Number(floor)||0))});setFloor('');}}>
     <label><span>최소 잔고</span><input type="number" min={0} step={1000000} inputMode="numeric" value={floor} placeholder={String(d.cashFloor)} onChange={e=>setFloor(e.target.value)} disabled={busy}/></label>
     <Button type="submit" size="sm" variant="outline" disabled={busy}>저장</Button>
     <span className="small muted">{d.cashFloor>0?<span>현재 {money(d.cashFloor)} 아래로 내려가면 멈춤</span>:<span>사용 안 함</span>}</span>
    </form>
   </div>}
  </div>
 </section></Panel>;
}
