'use client';
// Backlog DV-02 (weekly training hours, growth by source) and DV-03 (special development programmes).
import {useState} from 'react';
import {Dumbbell,FlaskConical} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {ABILITIES,ABILITY_LABEL,WEEKLY_HOURS,PROGRAM_WEEKS,PROGRAM_HOURS,devState,setPlan,growthReport,programSlots,programCost,programChance,startProgram,cancelProgram,type Ability,type TeamPlan} from '@/lib/development';
import type {Act} from './roster-center';
import './club-systems.css';
const fmt=(n:number)=>(n>0?'+':'')+n.toFixed(1);
export function DevelopmentPanel({g,act}:{g:Game;act:Act}){
 const d=devState(g),[plan,setLocal]=useState<TeamPlan>(d.plan),total=ABILITIES.reduce((a,k)=>a+plan[k],0)+plan.recovery,over=total>WEEKLY_HOURS,locked=!!g.match||g.career.job!==g.teamId;
 const rows=growthReport(g).slice(0,12),next=d.week?new Date(Date.parse(d.week+'T12:00:00Z')+7*86400000).toISOString().slice(0,10):g.day;
 return <section className="panel cs-panel" aria-label="주간 훈련 계획">
  <div className="cs-head"><h3><Dumbbell size={17}/> 주간 훈련 계획</h3><span className={over?'cs-warn small':'muted small'}>{`합계 ${total}/${WEEKLY_HOURS}시간 · 다음 반영 ${next}`}</span></div>
  <p className="cs-note">일주일에 쓸 수 있는 시간은 12시간입니다(회복 포함). 시간을 준 능력만 자라고, 나이·잠재력 여유·피로에 따라 성장 폭이 다릅니다. 경기 출전은 전술 이해를 조금 올리고 피로를 쌓습니다. 전성기가 지나면 훈련과 관계없이 신체 능력부터 떨어집니다. 회복 시간이 적으면 체력이 떨어져 부상 위험이 커집니다. 다른 구단도 같은 규칙으로 기본 계획(능력별 2.5시간·회복 2시간)을 씁니다.</p>
  <form className="cs-form" onSubmit={e=>{e.preventDefault();act(x=>setPlan(x,plan),'훈련 계획을 저장했습니다.');}}>
   {[...ABILITIES,'recovery' as const].map(k=><label key={k}><span>{k==='recovery'?'회복':ABILITY_LABEL[k as Ability]}</span><input type="number" min={0} max={WEEKLY_HOURS} step={0.5} value={plan[k]} disabled={locked} onChange={e=>setLocal({...plan,[k]:Math.max(0,Number(e.target.value)||0)})}/></label>)}
   <button type="submit" disabled={locked||over}>저장</button>
  </form>
  {over&&<p className="cs-warn small">{`주간 훈련 시간은 최대 ${WEEKLY_HOURS}시간입니다.`}</p>}
  <p className="cs-note">개별 ‘기술’ 훈련일은 그 주의 기술 시간을 1시간씩(최대 4시간) 더하고, 그만큼 회복 시간에서 뺍니다.</p>
  <h4 className="cs-sub">이번 시즌 능력 변화(종합 능력 기준)</h4>
  {rows.some(r=>r.src.some(x=>x!==0))?<div className="cs-table-wrap"><table className="cs-table"><thead><tr><th scope="col">선수</th><th scope="col">훈련</th><th scope="col">실전</th><th scope="col">노화</th><th scope="col">합계</th></tr></thead>
   <tbody>{rows.map(({p,src})=><tr key={p.id}><th scope="row">{p.name} <small className="muted">{`${p.pos} · ${p.age}세`}</small></th><td>{fmt(src[0])}</td><td>{fmt(src[1])}</td><td>{fmt(src[2])}</td><td><b>{fmt(src[0]+src[1]+src[2])}</b></td></tr>)}</tbody></table></div>:<p className="muted small">첫 주간 훈련이 끝나면 변화가 기록됩니다.</p>}
  <Programs g={g} act={act} locked={locked}/>
 </section>;
}
function Programs({g,act,locked}:{g:Game;act:Act;locked:boolean}){
 const d=devState(g),active=d.programs.filter(x=>x.status==='active'),slots=programSlots(g),mine=g.players.filter(p=>p.team===g.teamId&&!active.some(x=>x.player===p.id)).sort((a,b)=>a.age-b.age||b.potential-a.potential);
 const [pid,setPid]=useState(mine[0]?.id||''),[ability,setAbility]=useState<Ability>('speed'),p=g.players.find(x=>x.id===pid),chance=p?programChance(g,p):0;
 const name=(id:string)=>g.players.find(x=>x.id===id)?.name||id;
 return <div className="cs-programs">
  <h4 className="cs-sub"><FlaskConical size={15} className="inline"/> <span>특별 육성 프로그램</span> <small className="muted">{`정원 ${active.length}/${slots}명`}</small></h4>
  <p className="cs-note">{`한 능력에 ${PROGRAM_WEEKS}주 동안 매주 ${PROGRAM_HOURS}시간을 더 씁니다. 그 시간은 다른 능력 훈련에서 빠지고(기회비용), 매주 체력이 조금 떨어집니다. 비용 ${money(programCost(g))}은 시작할 때 냅니다. 끝나면 능력이 오르거나 뚜렷한 변화가 없을 수 있습니다. 정원은 훈련 시설 단계에 따라 늘어납니다.`}</p>
  <form className="cs-form" onSubmit={e=>{e.preventDefault();act(x=>startProgram(x,pid,ability),'특별 육성 프로그램을 시작했습니다.');}}>
   <label><span>선수</span><select value={pid} onChange={e=>setPid(e.target.value)} disabled={locked}>{mine.map(x=><option key={x.id} value={x.id}>{`${x.name} · ${x.pos} · ${x.age}세`}</option>)}</select></label>
   <label><span>능력</span><select value={ability} onChange={e=>setAbility(e.target.value as Ability)} disabled={locked}>{ABILITIES.map(k=><option key={k} value={k}>{ABILITY_LABEL[k]}</option>)}</select></label>
   <button type="submit" disabled={locked||active.length>=slots||!p}>시작</button>
  </form>
  {p&&<p className="small muted">{`예상 성공 가능성 약 ${Math.round(chance*10)*10}% (나이·잠재력 여유·코치·훈련 시설 기준 추정)`}</p>}
  {!!d.programs.length&&<ul className="cs-list">{[...d.programs].reverse().slice(0,8).map(x=><li key={x.id} className={'cs-'+(x.status==='active'?'pending':x.status==='success'?'agreed':'expired')}>
   <div className="cs-main"><strong>{name(x.player)}</strong><span>{ABILITY_LABEL[x.ability]}</span><span className="cs-status">{x.status==='active'?`${x.done}/${x.weeks}주 진행`:x.status==='success'?`성공 +${x.gain}`:x.status==='nochange'?'변화 없음':'중단'}</span></div>
   <ul className="cs-log small">{x.log.slice(-3).map((l,i)=><li key={i}><span className="muted">{l.day}</span> {l.note}</li>)}</ul>
   {x.status==='active'&&<div className="cs-actions"><button type="button" disabled={locked} onClick={()=>act(y=>cancelProgram(y,x.id),'프로그램을 중단했습니다.')}>중단</button></div>}
  </li>)}</ul>}
 </div>;
}
