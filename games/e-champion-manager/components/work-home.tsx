'use client';
import {Numbers} from './office43';
import {assignNumber} from '../lib/squad-number';
import {approveOffer,pendingOffers} from '../lib/market-offers';
import {Mandates} from './mandates';
// Backlog CM-04/05/08: the work home. What needs the user now, grouped by kind, with deadline, owner, impact and a
// button that either finishes it here (line-up, read answers) or opens the screen where it is done; below it the
// delegation scope that decides when auto-progress stops, and the match-day rest rule (CM-06).
import {useState} from 'react';
import {ListChecks,AlertTriangle,Settings2} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {workItems,groupedNews,delegationOf,setDelegation,STOP_LABEL,WORK_GROUP,type WorkItem,type WorkGroup} from '@/lib/work-items';
import type {Delegation} from '@/lib/delegation';
import {REST_LEVELS} from '@/lib/delegation';
import {markOffersSeen} from '@/lib/market-offers';
import {selectHealthyLineup,dateLabel} from '@/lib/engine';
import {usd} from './game-ui';
import './work-home.css';

type Filter='all'|'required'|WorkGroup;
const FILTERS:[Filter,string][]=[['all','전체'],['required','필수'],['team','팀 운영'],['money','재정·계약'],['people','인사·이사회']];
type Props={game:GameState;go:(page:string)=>void;change:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean};
export function WorkHome({game:s,go,change,disabled}:Props){
 const [filter,setFilter]=useState<Filter>('all'),[floor,setFloor]=useState('');
 const items=workItems(s),shown=items.filter(x=>filter==='all'||(filter==='required'?x.required:WORK_GROUP[x.kind]===filter));
 const d=delegationOf(s),news=groupedNews(s,5),required=items.filter(x=>x.required).length;
 const toggle=(k:keyof Delegation['stopOn'])=>change(x=>setDelegation(x,{[k]:!d.stopOn[k]}),'위임 범위를 저장했습니다.');
 // direct completion where the work can be finished on this screen
 const direct=(x:WorkItem)=>x.kind==='lineup'?<button type="button" disabled={disabled} onClick={()=>change(t=>{selectHealthyLineup(t)},'선발을 자동 구성했습니다.')}>최적 선발로 정리</button>
  :x.kind==='offer-answer'?<button type="button" disabled={disabled} onClick={()=>change(markOffersSeen,'답변을 확인했습니다.')}>확인 완료</button>:null;
 return <section className="panel work-home" aria-label="할 일">
  <div className="panel-title"><h3><ListChecks size={17}/> 할 일</h3>{required?<span className="tag work-required-count">필수 {required}건</span>:<span className="tag">필수 항목 없음</span>}</div>
  <div className="work-filters" role="group" aria-label="할 일 분류">{FILTERS.map(([id,label])=><button key={id} type="button" className={filter===id?'active':''} aria-pressed={filter===id} onClick={()=>setFilter(id)}>{label}</button>)}</div>
  {shown.length?<ul className="work-list">{shown.map(x=><li key={x.id} className={x.required?'required':''} data-work={x.kind}>
   <div className="work-main">{x.required&&<AlertTriangle size={14} aria-label="필수"/>}<strong>{x.title}</strong>{x.count>1&&<span className="work-count">×{x.count}</span>}</div>
   <p className="work-detail">{x.detail}</p>
   <div className="work-meta"><span><span>담당</span> <b>{x.assignee}</b></span>{x.due&&<span><span>기한</span> <b>{x.due}</b></span>}</div>
   <p className="work-impact">{x.impact}</p>
   <div className="work-actions">{direct(x)}<button type="button" className="secondary" onClick={()=>go(x.action.view)}>{x.action.label}</button></div>
  </li>)}</ul>:<p className="work-empty">지금 처리할 일이 없습니다.</p>}
  {!!news.length&&<div className="work-news"><h4>최근 소식</h4><ul>{news.map(n=><li key={n.text}><span className="work-day">{dateLabel({year:s.year,day:n.day}).slice(5)}</span><span>{n.text}</span>{n.count>1&&<span className="work-count">×{n.count}</span>}</li>)}</ul></div>}
     <Numbers g={s} locked={disabled} save={(id,n)=>change(x=>assignNumber(x,id,n))}/>
  <details className="work-delegation"><summary><Settings2 size={15}/> 자동 진행 위임 범위</summary>
   <p className="work-note">필수 항목이 새로 생기면 자동 진행은 항상 멈춥니다. 아래에서 고른 조건이 새로 생겨도 멈춥니다.</p>
   <div className="work-toggles">{(Object.keys(STOP_LABEL) as (keyof Delegation['stopOn'])[]).filter(k=>k!=='match'||s.mode==='manager').map(k=><label key={k}><input type="checkbox" checked={d.stopOn[k]} disabled={disabled} onChange={()=>toggle(k)}/> <span>{STOP_LABEL[k]}</span></label>)}</div>

   {s.mode==='manager'&&<Mandates d={d} host={s} resolve={response=>change(x=>setDelegation(x,{response}))} disabled={disabled} save={rules=>change(x=>setDelegation(x,{rules}))}/>}
    {pendingOffers(s).filter(o=>s.day>=o.respondBy).map(o=><button key={o.id} type="button" disabled={disabled} onClick={()=>change(x=>approveOffer(x,o.id))}>{o.handle} · {o.salary.toLocaleString()} × {o.years} · {o.fee.toLocaleString()} · ✓</button>)}
   {!s.sandbox&&<form className="work-floor" onSubmit={e=>{e.preventDefault();const n=Number(floor);change(x=>setDelegation(x,{cashFloor:Number.isFinite(n)?n:-1}),'최소 잔액을 저장했습니다.');setFloor('');}}><label htmlFor="work-floor">최소 잔액(이 아래로 내려가면 멈춤)</label><input id="work-floor" type="number" min="0" step="10000" placeholder={d.cashFloor?usd(d.cashFloor):'설정 안 함'} value={floor} onChange={e=>setFloor(e.target.value)}/><button type="submit" disabled={disabled||floor===''}>저장</button>{d.cashFloor>0&&<button type="button" className="secondary" disabled={disabled} onClick={()=>change(x=>setDelegation(x,{cashFloor:0}),'최소 잔액 조건을 껐습니다.')}>끄기</button>}</form>}
   {s.mode==='manager'&&<RestRule game={s} change={change} disabled={disabled}/>}
  </details>
 </section>;
}
/** CM-06: match-day rest rule. Shown here and on the tactics screen. */
export function RestRule({game:s,change,disabled}:{game:GameState;change:Props['change'];disabled?:boolean}){
 const d=delegationOf(s);
 return <div className="work-rest"><label htmlFor={'rest-'+s.slot}>경기일 휴식 기준</label><select id={'rest-'+s.slot} value={String(d.rest)} disabled={disabled} onChange={e=>change(x=>setDelegation(x,{rest:Number(e.target.value)}),'휴식 기준을 저장했습니다.')}>{REST_LEVELS.map(n=><option key={n} value={String(n)}>{n?`컨디션 ${n}% 미만이면 휴식`:'휴식 규칙 사용 안 함'}</option>)}</select><small>선발 계획은 바꾸지 않습니다. 같은 포지션에 기준 이상인 선수가 있을 때만 그날 하루 대신 출전합니다.</small></div>;
}
