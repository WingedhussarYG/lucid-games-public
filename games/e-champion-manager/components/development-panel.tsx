'use client';
// Backlog DV-02 (weekly training hours, growth split into training, matches and ageing) and DV-03 (special
// development programmes with limited seats, a cost in hours and money, weekly progress and an uncertain outcome).
import {useState} from 'react';
import {TrendingUp} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {TRAINING_WEEKS,WEEKLY_HOURS,SKILLS,SKILL_LABEL,SKILL_KIND,KIND_LABEL,PROGRAMS,PROGRAM_STATUS,programSeats,activePrograms,programChance,startProgram,cancelProgram,devAge,stageOf,potentialOf,type ProgramKind} from '@/lib/player-growth';
import {dateLabel} from '@/lib/engine';
import {Choice,usd} from './game-ui';
import './work-home.css';
import './season-panels.css';

type Props={game:GameState;change:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean};
const sign=(n:number)=>(n>0?'+':'')+n.toFixed(1);
export function DevelopmentPanel({game:s,change,disabled}:Props){
 const own=s.players.filter(p=>p.team===s.club).sort((a,b)=>b.rating-a.rating);
 const plan=TRAINING_WEEKS[s.tactics.training]||TRAINING_WEEKS.balanced,used=Object.values(plan.hours).reduce((a,b)=>a+b,0)+plan.recovery;
 const report=s.development?.report?.year===s.year&&Object.keys(s.development.report.rows).length?s.development.report:s.development?.last;
 const progs=(s.development?.programs||[]).slice(0,8),seats=programSeats(s),active=activePrograms(s);
 const free=own.filter(p=>!active.some(x=>x.player===p.id)&&p.injuredUntil<=s.day&&!(p.loan&&p.loan.owner!==s.club));
 const [pid,setPid]=useState(''),[kind,setKind]=useState<ProgramKind>('mechanics');
 const target=free.find(p=>p.id===pid)||free[0],def=PROGRAMS[kind as ProgramKind];
 return <section className="panel season-panel" aria-label="성장·훈련 시간" data-development={own.length}>
  <div className="panel-title"><h3><TrendingUp size={17}/> 성장·훈련 시간</h3><span className="tag">{`주간 ${used.toFixed(1)} / ${WEEKLY_HOURS}시간`}</span></div>
  <p className="work-note">한 주 훈련 시간은 회복을 포함해 12시간입니다. 훈련한 능력만 자라고, 나이·성장 여지·피로가 효과를 바꿉니다. 실전은 운영·시야 경험을 주고, 전성기가 지나면 피지컬부터 떨어집니다. AI 구단도 같은 규칙으로 성장합니다.</p>
  <table className="season-table"><thead><tr><th>능력</th><th>종류</th><th>시간</th></tr></thead><tbody>
   {SKILLS.map(k=><tr key={k}><td>{SKILL_LABEL[k]}</td><td>{KIND_LABEL[SKILL_KIND[k]]}</td><td>{(plan.hours[k]||0).toFixed(1)}</td></tr>)}
   <tr><td>회복</td><td>—</td><td>{plan.recovery.toFixed(1)}</td></tr></tbody></table>
  <h4>{report&&report.year!==s.year?'지난 시즌 성장 내역':'이번 시즌 성장 내역'}</h4>
  <table className="season-table"><thead><tr><th>선수</th><th>성장 단계</th><th>능력 / 잠재</th><th>훈련</th><th>실전</th><th>노화</th></tr></thead><tbody>
   {own.map(p=>{const r=report?.rows[p.id];return <tr key={p.id} data-growth-player={p.id}><td translate="no">{p.handle}</td><td>{stageOf(devAge(s,p))}</td><td>{`${Math.round(p.rating)} / ${Math.round(potentialOf(p,s))}`}</td><td>{r?sign(r[0]):'—'}</td><td>{r?sign(r[1]):'—'}</td><td>{r?sign(r[2]):'—'}</td></tr>;})}
  </tbody></table>
  <h4>특별 육성 프로그램</h4>
  <p className="work-note">{`동시에 ${seats}명까지 배정할 수 있습니다(아카데미 3·5단계에서 1명씩 추가). 프로그램은 선수의 주간 훈련 시간 중 4시간을 가져가 일반 훈련이 줄어듭니다. 끝나면 효과가 확인되거나 추가 효과 없이 끝날 수 있습니다.`}</p>
  {s.mode==='manager'&&<div className="season-form">
   <Choice label="선수" value={target?.id||'none'} onChange={setPid} disabled={disabled||!free.length} options={free.length?free.map(p=>({value:p.id,label:p.handle})):[{value:'none',label:'배정 가능한 선수 없음'}]}/>
   <Choice label="프로그램" value={kind} onChange={v=>setKind(v as ProgramKind)} disabled={disabled} options={(Object.keys(PROGRAMS) as ProgramKind[]).map(k=>({value:k,label:PROGRAMS[k].label}))}/>
   <span>{`${def.weeks}주 · 주 ${def.hours}시간`}</span><span>{usd(def.cost)}</span>{target&&<span>{`성공 가능성 약 ${Math.round(programChance(s,target,kind)*100)}%`}</span>}
   <button type="button" disabled={disabled||!target||active.length>=seats} data-program-start onClick={()=>target&&change(t=>{startProgram(t,target.id,kind);},'육성 프로그램을 시작했습니다.')}>배정</button>
  </div>}
  {progs.length?progs.map(x=><div key={x.id} className="offer-row" data-program-status={x.status}>
   <div className="offer-main"><strong><span translate="no">{x.handle}</span> · <span>{PROGRAMS[x.kind].label}</span> · <span>{PROGRAM_STATUS[x.status]}</span></strong>
    <span>{`진행 ${x.done}/${x.weeks}주 · 대상 능력 변화 ${sign(x.status==='active'?(x.notes[x.notes.length-1]||0):x.gain)} · 시작 ${dateLabel({year:x.year,day:x.day})}`}</span>
    <span>{`성공 가능성 ${Math.round(x.chance*100)}% · 비용 ${usd(x.cost)}`}</span></div>
   <div className="work-actions">{x.status==='active'&&s.mode==='manager'&&<button type="button" className="secondary" disabled={disabled} onClick={()=>change(t=>cancelProgram(t,x.id),'프로그램을 중단했습니다.')}>중단</button>}</div>
  </div>):<p className="work-note">진행한 프로그램이 없습니다.</p>}
 </section>;
}
