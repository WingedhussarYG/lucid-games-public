'use client';
// Backlog DV-01: role succession — who starts, what goes missing this season and next, internal successors and the
// path to readiness, suggested actions. Read-only; the actions live on the transfer, contract and training screens.
import {GitBranch} from 'lucide-react';
import type {Game} from '@/lib/game';
import {clubSuccession,GAP_LABEL,ACTION_LABEL,PATH_LABEL} from '@/lib/succession';
import './scout-panel.css';
export function SuccessionPanel({g}:{g:Game}){
 if(g.career?.clubJob===null)return null;
 const plans=clubSuccession(g),name=(id:string)=>g.players.find(p=>p.id===id)?.short||g.players.find(p=>p.id===id)?.name||id;
 return <section className="panel career-section succession" aria-label="후계·육성 계획">
  <h2><GitBranch size={17}/> 후계·육성 계획</h2>
  <p className="muted">현재 전술의 역할별 주전과 이번 시즌·다음 시즌 공백, 내부 대체 후보입니다. 준비 기간은 현재 능력과 잠재력, 나이로 추정한 값입니다.</p>
  <div className="succession-grid">{plans.map(r=><div key={r.role} className={'succession-role sev-'+r.severity}>
   <h4><span>{r.label||r.role}</span><small className="muted">{`주전 ${r.starters.length}명`}</small></h4>
   <p><span>주전</span> · {r.starters.map(name).join(', ')||'—'}</p>
   {r.gaps.length?<ul>{r.gaps.map((x,i)=><li key={i}><b>{x.when==='now'?'이번 시즌':'다음 시즌'}</b> · <span>{GAP_LABEL[x.reason]}</span>{x.players.length?<> · {x.players.map(name).join(', ')}</>:null}</li>)}</ul>:<p className="muted">예상 공백 없음</p>}
   {r.successors.length?<ul>{r.successors.map(s=><li key={s.id}>{name(s.id)} · <span>{`${s.age}세 · ${s.now}/${s.potential}`}</span> · <span>{PATH_LABEL[s.path]}</span>{s.readyIn>0&&<> · <span>{s.readyIn<1?`약 ${Math.max(1,Math.round(s.readyIn*12))}개월`:`약 ${s.readyIn}년`}</span></>}</li>)}</ul>:<p className="muted">내부 대체 후보 없음</p>}
   {!!r.actions.length&&<div className="succession-tags">{r.actions.map(a=><span key={a}>{ACTION_LABEL[a]}</span>)}</div>}
  </div>)}</div>
 </section>;
}
