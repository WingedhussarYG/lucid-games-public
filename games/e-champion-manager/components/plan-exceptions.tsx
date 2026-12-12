'use client';
// Backlog CM-06: the manager's planned five against today's five, with the reason for each stand-in. The plan is not
// changed by an exception; the planned player returns by himself when he can play again.
import {CalendarClock} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {lineupExceptions} from '@/lib/lineup-plan';
import {RestRule} from './work-home';
import './work-home.css';

export function PlanExceptions({game:s,change,disabled}:{game:GameState;change:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean}){
 if(s.mode!=='manager')return null;
 const ex=lineupExceptions(s);
 return <section className="panel plan-exceptions" aria-label="선발 계획과 오늘의 예외" data-plan-exceptions={ex.length}>
  <div className="panel-title"><h3><CalendarClock size={17}/> 선발 계획과 오늘의 예외</h3><span className="tag">{ex.length?`예외 ${ex.length}건`:'계획대로 출전'}</span></div>
  <p className="work-note">위 선발 명단이 장기 계획입니다. 부상·등록 대기·휴식 기준 때문에 오늘 뛸 수 없는 선수만 그날 하루 대신 출전하고, 계획은 그대로 남습니다.</p>
  {ex.length>0&&<ul>{ex.map(x=><li key={x.role}><b>{x.role}</b><span>계획 <b translate="no">{x.planned?.handle||'—'}</b> → 오늘 <b translate="no">{x.actual?.handle||'—'}</b></span><span>{x.reason}</span>{x.until&&<span>{x.until}부터 복귀</span>}</li>)}</ul>}
  <RestRule game={s} change={change} disabled={disabled}/>
 </section>;
}
