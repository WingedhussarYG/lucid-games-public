'use client';
// Backlog DV-01 / DV-02 / DV-03 (baseball): succession by position, the weekly 12-hour development plan of each player
// with last week's growth split into training, games and ageing, and the limited special programmes.
import {useState} from 'react';
import {GitBranch,Dumbbell,FlaskConical} from 'lucide-react';
import type {Game,Team} from '@/lib/game';
import {money,overall,isPitcher} from '@/lib/rules';
import {clubSuccession,GAP_LABEL,ACTION_LABEL,PATH_LABEL} from '@/lib/succession';
import {planFor,setDevPlan,keysOf,ABILITY_LABEL,ABILITY_KIND,KIND_LABEL,WEEKLY_HOURS,PROGRAMS,programCost,programCapacity,programChance,activePrograms,startProgram,cancelProgram,PROGRAM_STATUS} from '@/lib/player-development';
import type {ProgramKind} from '@/lib/club-desk';
import {Panel,EmptyState} from './game-ui';
import type {Mutate} from './roster-center';
import './club-desk.css';

const sign=(n:number)=>(n>0?'+':n<0?'−':'')+Math.abs(n).toFixed(2);
export function SuccessionPanel({g,team}:{g:Game;team:Team}){
 const plans=clubSuccession(g,team.id),name=(id:string)=>g.players.find(p=>p.id===id)?.name||id;
 return <Panel title="포지션별 후계 계획" aside={<GitBranch size={18}/>}>
  <div className="desk-scroll"><table className="desk-table"><thead><tr><th>포지션</th><th>주전</th><th>이번 시즌 공백</th><th>다음 시즌 공백</th><th>내부 후보 · 준비 기간</th><th>권장</th></tr></thead><tbody>
   {plans.map(r=><tr key={r.role} className={r.severity===2?'desk-warn':''}><th scope="row">{r.label||r.role}</th><td>{r.starters.map(name).join(', ')||'—'}</td>
    <td>{r.gaps.filter(x=>x.when==='now').map(x=><span key={x.reason} className="desk-tag">{GAP_LABEL[x.reason]}</span>)}{!r.gaps.some(x=>x.when==='now')&&'—'}</td>
    <td>{r.gaps.filter(x=>x.when==='next').map(x=><span key={x.reason} className="desk-tag">{GAP_LABEL[x.reason]}</span>)}{!r.gaps.some(x=>x.when==='next')&&'—'}</td>
    <td>{r.successors.map(s=><span key={s.id} className="block">{name(s.id)} <small className="muted">{s.now}/{s.potential} · {s.age}세 · {s.readyIn===0?PATH_LABEL.ready:<>{s.readyIn}년 · {PATH_LABEL[s.path]}</>}</small></span>)}{!r.successors.length&&<span className="muted">3년 안에 준비될 내부 후보 없음</span>}</td>
    <td>{r.actions.map(a=><span key={a} className="desk-tag">{ACTION_LABEL[a]}</span>)}</td></tr>)}
  </tbody></table></div>
  <p className="hint p-5">공백은 계약 만료(시즌은 2월 말에 끝남), 전성기 이후 하락, 4주 이상 부상, 선수 수 부족으로 판단합니다. 준비 기간은 평균 성장 속도로 낸 추정이며 실제 성장은 훈련·출전·나이에 따라 달라집니다.</p>
 </Panel>;
}
export function DevelopmentPlanPanel({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 const players=g.players.filter(p=>p.team===team.id).sort((a,b)=>overall(b)-overall(a)),[id,setId]=useState(players[0]?.id||''),p=players.find(p=>p.id===id)||players[0];
 const control=g.career.mode!=='owner'&&g.career.clubJob===team.id&&!g.match;
 const base=p?planFor(g,p,team):{hours:{},recovery:2},[draft,setDraft]=useState<{id:string;hours:Record<string,number>;recovery:number}|null>(null);
 const plan=draft&&draft.id===p?.id?draft:{id:p?.id||'',...base};
 const total=Object.values(plan.hours).reduce((a,b)=>a+b,0)+plan.recovery,own=!!(p&&g.desk?.dev?.plans[p.id]),last=g.desk?.dev?.last||{};
 if(!p)return null;
 const set=(k:string,v:number)=>setDraft({...plan,hours:{...plan.hours,[k]:Math.max(0,Math.min(WEEKLY_HOURS,v))}});
 return <Panel title="주간 육성 계획 · 12시간" className="mt-5" aside={<Dumbbell size={18}/>}><div className="p-5 desk-dev">
  <label>선수<select value={p.id} onChange={e=>{setId(e.target.value);setDraft(null);}}>{players.slice(0,60).map(x=><option key={x.id} value={x.id}>{x.name} · {x.pos} · {x.age}세</option>)}</select></label>
  <div className="desk-hours">{keysOf(p).map(k=><label key={k}><span>{ABILITY_LABEL[k]} <small className="muted">{KIND_LABEL[ABILITY_KIND[k]]} · {Math.round(p[k])}/{Math.round(p.potential)}</small></span><input type="number" min={0} max={WEEKLY_HOURS} step={.5} value={plan.hours[k]||0} disabled={!control} onChange={e=>set(k,Number(e.target.value))}/></label>)}
   <label><span>회복</span><input type="number" min={0} max={WEEKLY_HOURS} step={.5} value={plan.recovery} disabled={!control} onChange={e=>setDraft({...plan,recovery:Math.max(0,Math.min(WEEKLY_HOURS,Number(e.target.value)))})}/></label></div>
  <p className={total>WEEKLY_HOURS?'desk-warn-text':'hint'}>합계 {total.toFixed(1)} / {WEEKLY_HOURS}시간{own?' · 직접 정한 계획':' · 개인 훈련 방향·팀 훈련에서 정한 기본 계획'}</p>
  <div className="flex flex-wrap gap-2"><button type="button" className="desk-btn primary" disabled={!control||total>WEEKLY_HOURS} onClick={()=>{mutate(s=>setDevPlan(s,p.id,{hours:plan.hours,recovery:plan.recovery}),'육성 계획을 저장했습니다.');setDraft(null);}}>계획 저장</button>{own&&<button type="button" className="desk-btn" disabled={!control} onClick={()=>{mutate(s=>setDevPlan(s,p.id,null),'기본 계획으로 되돌렸습니다.');setDraft(null);}}>기본 계획으로</button>}</div>
  <p className="hint">훈련한 능력만 자랍니다. 파워·주력·구위·체력은 일찍 정점에 이르고 먼저 떨어지며, 컨택·수비·제구는 그다음, 선구안이 가장 늦습니다. 출전은 선구안을 조금 키우고, 전성기가 지나면 훈련과 관계없이 떨어집니다(훈련은 하락을 늦춥니다). 훈련 시간이 많으면 피로가 쌓이고 회복 시간은 피로를 덜어 줍니다. 컴퓨터 구단도 같은 규칙을 씁니다. 매주 일요일에 반영됩니다.</p>
  <h3>지난주 변화</h3>
  <div className="desk-scroll"><table className="desk-table"><thead><tr><th>선수</th><th>훈련</th><th>출전</th><th>노화</th><th>훈련 시간 · 회복</th></tr></thead><tbody>
   {players.filter(x=>last[x.id]).slice(0,30).map(x=>{const l=last[x.id];return <tr key={x.id}><td>{x.name}<small className="block muted">{x.pos} · {x.age}세</small></td><td>{sign(l.training)}</td><td>{sign(l.match)}</td><td className={l.ageing<0?'neg':''}>{sign(l.ageing)}</td><td>{l.hours} · {l.recovery}</td></tr>;})}
  </tbody></table></div>
  {!players.some(x=>last[x.id])&&<EmptyState>첫 주가 지나면 능력 변화가 원인별로 표시됩니다.</EmptyState>}
 </div></Panel>;
}
const KINDS=Object.keys(PROGRAMS) as ProgramKind[];
export function ProgramPanel({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 const players=g.players.filter(p=>p.team===team.id).sort((a,b)=>b.potential-overall(b)-(a.potential-overall(a))),[id,setId]=useState(players[0]?.id||''),[kind,setKind]=useState<ProgramKind>('swing');
 const p=players.find(p=>p.id===id)||players[0],control=g.career.mode!=='owner'&&g.career.clubJob===team.id&&!g.match;
 const active=activePrograms(g,team.id),cap=programCapacity(team),fits=KINDS.filter(k=>p&&PROGRAMS[k].pitcher===isPitcher(p)),k=p&&fits.includes(kind)?kind:fits[0];
 const recent=(g.desk?.programs||[]).filter(x=>g.players.find(q=>q.id===x.player)?.team===team.id).slice(-8).reverse();
 const chance=p&&k?programChance(g,p,k):0;
 return <Panel title="특별 육성 프로그램" className="mt-5" aside={<FlaskConical size={18}/>}><div className="p-5 desk-dev">
  <p className="hint">동시에 {cap}개까지(훈련 시설에 따라 늘어남) · 진행 중 {active.length}개. 비용은 시작할 때 내고, 프로그램 시간만큼 주간 훈련 시간이 줄어듭니다. 결과는 성공·부분 성공·변화 없음 가운데 하나이며 중단하면 비용을 돌려받지 못합니다.</p>
  {p&&k&&<div className="desk-filters">
   <label>선수<select value={p.id} onChange={e=>setId(e.target.value)}>{players.slice(0,60).map(x=><option key={x.id} value={x.id}>{x.name} · {x.pos} · {x.age}세</option>)}</select></label>
   <label>프로그램<select value={k} onChange={e=>setKind(e.target.value as ProgramKind)}>{fits.map(x=><option key={x} value={x}>{PROGRAMS[x].label}</option>)}</select></label>
  </div>}
  {p&&k&&<div className="detail-grid"><span>기간<b>{PROGRAMS[k].weeks}주</b></span><span>주당 시간<b>{PROGRAMS[k].hours}시간</b></span><span>비용<b>{money(programCost(team,k))}</b></span><span>성공 가능성(코치진 추정)<b>{Math.max(5,Math.round(chance*100-10))}–{Math.min(95,Math.round(chance*100+10))}%</b></span></div>}
  {p&&k&&<p className="hint">{PROGRAMS[k].note} 대상 능력: {PROGRAMS[k].keys.map(x=>ABILITY_LABEL[x]).join(', ')}</p>}
  <button type="button" className="desk-btn primary" disabled={!control||!p||!k||active.length>=cap} onClick={()=>mutate(s=>startProgram(s,p!.id,k!),'특별 육성 프로그램을 시작했습니다.')}>프로그램 시작</button>
  {recent.length?<div className="desk-scroll mt-4"><table className="desk-table"><thead><tr><th>선수</th><th>프로그램</th><th>진행</th><th>상태</th><th>최근 보고</th><th></th></tr></thead><tbody>
   {recent.map(x=><tr key={x.id}><td>{g.players.find(q=>q.id===x.player)?.name||x.player}</td><td>{PROGRAMS[x.kind].label}</td><td>{x.done}/{x.weeks}주</td><td>{PROGRAM_STATUS[x.status]}{x.result&&<small className="block muted">{Object.entries(x.result).map(([a,v])=>`${ABILITY_LABEL[a]} ${sign(v)}`).join(' · ')}</small>}</td><td>{x.reports.at(-1)?.text||'—'}</td>
    <td>{x.status==='active'&&<button type="button" className="desk-btn" disabled={!control} onClick={()=>mutate(s=>cancelProgram(s,x.id),'프로그램을 중단했습니다.')}>중단</button>}</td></tr>)}
  </tbody></table></div>:<EmptyState>운영한 프로그램이 없습니다.</EmptyState>}
 </div></Panel>;
}
export function DevelopmentDesk({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 if(team.league==='NAT')return null;
 return <section className="club-desk mt-6"><SuccessionPanel g={g} team={team}/><DevelopmentPlanPanel g={g} team={team} mutate={mutate}/><ProgramPanel g={g} team={team} mutate={mutate}/></section>;
}
