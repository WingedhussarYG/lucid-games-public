'use client';
// Backlog DV-01 (succession by position, contract extension) and HR-01 (role promises: make, follow, renegotiate).
import {useState} from 'react';
import {GitBranch,Handshake} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {clubSuccession,extensionTerms,extendContract,canExtend,GAP_LABEL,ACTION_LABEL,PATH_LABEL} from '@/lib/succession';
import {promisesOf,promiseProgress,promiseDirect,renegotiate,activePromise,promiseTrust,PROMISE_LABEL,PROMISE_STATUS,RULE,type PromiseKind} from '@/lib/promises';
import type {Act} from './roster-center';
import './club-systems.css';
export function SuccessionPanel({g,act}:{g:Game;act:Act}){
 if(g.career.job!==g.teamId)return null;
 const plans=clubSuccession(g),name=(id:string)=>g.players.find(p=>p.id===id)?.name||id,agl=g.teams.find(t=>t.id===g.teamId)?.league==='AGL';
 return <section className="panel cs-panel" aria-label="후계·육성 계획">
  <div className="cs-head"><h3><GitBranch size={17}/> 후계·육성 계획</h3></div>
  <p className="cs-note">{agl?'포지션별 주전과 이번 시즌·다음 시즌 공백(계약 만료는 3월 11일 새 리그연도), 내부 대체 후보입니다. 준비 기간은 현재·잠재 능력과 나이로 추정한 값이며 실제 성장과 다를 수 있습니다.':'포지션별 주전과 이번 시즌·다음 시즌 공백(출전 자격 종료·드래프트 조기 진출 예상), 내부 대체 후보입니다. 준비 기간은 추정값입니다.'}</p>
  <div className="cs-grid">{plans.map(r=><div key={r.role} className={'cs-role sev-'+r.severity}>
   <h4><span>{r.label||r.role}</span><small className="muted">{`주전 ${r.starters.length}명`}</small></h4>
   <p className="small"><span>주전</span> · {r.starters.map(name).join(', ')||'—'}</p>
   {r.gaps.length?<ul>{r.gaps.map((x,i)=><li key={i}><b>{x.when==='now'?'이번 시즌':'다음 시즌'}</b> · <span>{GAP_LABEL[x.reason]}</span>{x.players.length?<> · {x.players.map(name).join(', ')}</>:null}</li>)}</ul>:<p className="muted small">예상 공백 없음</p>}
   {r.successors.length?<ul>{r.successors.map(s=><li key={s.id}>{name(s.id)} · <span>{`${s.age}세 · ${s.now}/${s.potential}`}</span> · <span>{PATH_LABEL[s.path]}</span>{s.readyIn>0&&<> · <span>{s.readyIn<1?`약 ${Math.max(1,Math.round(s.readyIn*12))}개월`:`약 ${s.readyIn}년`}</span></>}</li>)}</ul>:<p className="muted small">내부 대체 후보 없음</p>}
   {!!r.actions.length&&<div className="cs-tags">{r.actions.map(a=><span key={a}>{ACTION_LABEL[a]}</span>)}</div>}
  </div>)}</div>
  {agl&&<Extensions g={g} act={act}/>}
  <Promises g={g} act={act}/>
 </section>;
}
function Extensions({g,act}:{g:Game;act:Act}){
 const list=g.players.filter(p=>canExtend(g,p)).sort((a,b)=>b.rating-a.rating),[pid,setPid]=useState(list[0]?.id||''),[years,setYears]=useState(2),[promise,setPromise]=useState<''|PromiseKind>('');
 const p=g.players.find(x=>x.id===pid),x=p?extensionTerms(g,p,years,promise||undefined):undefined,locked=!!g.match||g.career.mode==='owner';
 if(!list.length)return <p className="muted small">계약 만료가 1년 이내인 선수가 없습니다.</p>;
 return <div className="cs-programs"><h4 className="cs-sub"><Handshake size={15} className="inline"/> <span>계약 연장</span></h4>
  <form className="cs-form" onSubmit={e=>{e.preventDefault();act(d=>extendContract(d,pid,years,promise||undefined),'계약을 연장했습니다.');}}>
   <label><span>선수</span><select value={pid} onChange={e=>setPid(e.target.value)} disabled={locked}>{list.map(q=><option key={q.id} value={q.id}>{`${q.name} · ${q.pos} · ${q.contractEnd}`}</option>)}</select></label>
   <label><span>연장(년)</span><select value={years} onChange={e=>setYears(Number(e.target.value))} disabled={locked}>{[1,2,3,4].map(n=><option key={n} value={n}>{n}</option>)}</select></label>
   <label><span>역할 약속</span><select value={promise} onChange={e=>setPromise(e.target.value as ''|PromiseKind)} disabled={locked}><option value="">없음</option><option value="rotation">{PROMISE_LABEL.rotation}</option><option value="starter">{PROMISE_LABEL.starter}</option></select></label>
   <button type="submit" disabled={locked||!p}>연장</button>
  </form>
  {p&&x&&<p className="small">{`요구 연봉 ${money(x.salary)} · 계약금 ${money(x.bonus)} · ${x.contractEnd} 시즌까지`}{promiseTrust(g,p.id)<0?<span className="cs-warn">{' · 지난 약속 불이행으로 20% 더 요구합니다.'}</span>:null}</p>}
  <p className="cs-note">시장 연봉(능력 기준) 아래로는 깎지 않습니다. 역할 약속을 하면 요구 연봉이 조금 내려가지만, 기간 안에 지키지 못하면 불이행으로 기록됩니다. 다른 구단도 같은 조건으로 연장합니다.</p>
 </div>;
}
function Promises({g,act}:{g:Game;act:Act}){
 const list=promisesOf(g),mine=g.players.filter(p=>p.team===g.teamId&&!activePromise(g,p.id)).sort((a,b)=>a.pos.localeCompare(b.pos)||b.rating-a.rating),[pid,setPid]=useState(mine[0]?.id||''),[kind,setKind]=useState<PromiseKind>('rotation'),locked=!!g.match||g.career.mode==='owner';
 const name=(id:string)=>g.players.find(p=>p.id===id)?.name||id;
 return <div className="cs-programs" aria-label="출전·역할 약속"><h4 className="cs-sub"><span>출전·역할 약속</span></h4>
  <p className="cs-note">{`주전 약속: 약속한 경기 중 ${Math.round(RULE.starter.share*100)}% 이상에서 ${RULE.starter.snaps}스냅 이상. 로테이션 약속: ${Math.round(RULE.rotation.share*100)}% 이상에서 ${RULE.rotation.snaps}스냅 이상. 부상으로 빠진 경기는 예외로 기록합니다. 기간이 끝났을 때 목표에 조금 못 미치면 3경기 유예, 재협상은 한 번(역할 낮추기 또는 4경기 연장)입니다. 불이행하면 다음 계약에서 20% 더 요구합니다.`}</p>
  <form className="cs-form" onSubmit={e=>{e.preventDefault();act(d=>promiseDirect(d,pid,kind),'약속을 기록했습니다.');}}>
   <label><span>선수</span><select value={pid} onChange={e=>setPid(e.target.value)} disabled={locked}>{mine.map(p=><option key={p.id} value={p.id}>{`${p.name} · ${p.pos}`}</option>)}</select></label>
   <label><span>약속</span><select value={kind} onChange={e=>setKind(e.target.value as PromiseKind)} disabled={locked}><option value="rotation">{PROMISE_LABEL.rotation}</option><option value="starter">{PROMISE_LABEL.starter}</option></select></label>
   <button type="submit" disabled={locked||!pid}>약속하기</button>
  </form>
  {list.length?<ul className="cs-list">{list.map(x=>{const pr=promiseProgress(x),open=x.status==='active'||x.status==='grace';return <li key={x.id} className={'cs-'+(x.status==='kept'?'agreed':x.status==='broken'?'rejected':open?(pr.atRisk?'countered':'pending'):'expired')}>
   <div className="cs-main"><strong>{name(x.player)}</strong><span>{PROMISE_LABEL[x.kind]}</span><span className="cs-status">{PROMISE_STATUS[x.status]}</span></div>
   <p className="small">{`충족 ${x.met}/${pr.played}경기 · 예외 ${x.excused}경기 · 남은 경기 ${Math.max(0,pr.left)}`}{open&&(pr.atRisk?<span className="cs-warn">{' · 남은 경기를 모두 뛰어도 목표에 못 미칩니다.'}</span>:<span>{` · 앞으로 ${pr.need}경기 더 충족하면 이행`}</span>)}</p>
   <ul className="cs-log small">{x.log.slice(-3).map((l,i)=><li key={i}><span className="muted">{l.day}</span> {l.note}</li>)}</ul>
   {open&&!x.renegotiated&&<div className="cs-actions">{x.kind==='starter'&&<button type="button" disabled={locked} onClick={()=>act(d=>renegotiate(d,x.id,'lower'),'약속을 재협상했습니다.')}>로테이션으로 낮추기</button>}<button type="button" disabled={locked} onClick={()=>act(d=>renegotiate(d,x.id,'extend'),'약속을 재협상했습니다.')}>기간 4경기 연장</button></div>}
  </li>;})}</ul>:<p className="muted small">기록된 약속이 없습니다.</p>}
 </div>;
}

