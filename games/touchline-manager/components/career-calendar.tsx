'use client';
import type {Game} from '@/lib/game';
import type {MatchCommand} from '@/lib/match-clock';
import {upcomingCareer,advanceCareerDays} from '@/lib/career-calendar';
export function CareerCalendar({g,run,act,busy=false}:{g:Game;run:(cmd:MatchCommand)=>void;act:(fn:(g:Game)=>Game,success?:string)=>void;busy?:boolean}){
 const fixtures=upcomingCareer(g),locked=busy||!!g.match||!!g.career?.national?.match;
 return <section className="panel shared-calendar"><div className="panel-head"><h2>클럽 · 국가대표 통합 일정</h2></div><p>직접 지휘할 팀을 선택하세요. 선택한 경기 날짜까지 다른 팀의 일정은 수석코치가 자동 진행하며, 결과와 선수 컨디션을 함께 반영합니다.</p><div className="shared-fixtures">{fixtures.map(f=><div key={f.scope}><span className={'scope-label '+f.scope}>{f.scope==='club'?'클럽':'국가대표'}</span><div><b>{f.label}</b><small>{f.date}{fixtures.length===2&&fixtures[0].date===fixtures[1].date?' · 일정 중복':''}</small></div><button className="secondary" disabled={locked} onClick={()=>run({scope:f.scope,action:'start'})}>직접 지휘</button></div>)}</div></section>;
}
