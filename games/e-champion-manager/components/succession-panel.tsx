'use client';
// Backlog DV-01: role succession — who starts, what goes missing this season and next, bench successors and the path
// to readiness, suggested actions. Read-only; the actions live on the market, contract and tactics screens.
import {GitBranch} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {clubSuccession,GAP_LABEL,ACTION_LABEL,PATH_LABEL} from '@/lib/succession';
import './work-home.css';
export function SuccessionPanel({game:s}:{game:GameState}){
 const plans=clubSuccession(s),name=(id:string)=>s.players.find(p=>p.id===id)?.handle||id;
 return <section className="panel succession" aria-label="후계·육성 계획">
  <div className="panel-title"><h3><GitBranch size={17}/> 후계·육성 계획</h3></div>
  <p className="work-note">포지션별 주전과 이번 시즌·다음 시즌 공백, 내부 대체 후보입니다. 준비 기간은 현재 능력과 성장 여지, 나이로 추정한 값입니다.</p>
  <div className="succession-grid">{plans.map(r=><div key={r.role} className={'succession-role sev-'+r.severity} data-succession={r.role} data-severity={r.severity}>
   <h4><span>{r.label||r.role}</span></h4>
   <p><span>주전</span> · <span translate="no">{r.starters.map(name).join(', ')||'—'}</span></p>
   {r.gaps.length?<ul>{r.gaps.map((x,i)=><li key={i}><b>{x.when==='now'?'이번 시즌':'다음 시즌'}</b> · <span>{GAP_LABEL[x.reason]}</span>{x.players.length?<> · <span translate="no">{x.players.map(name).join(', ')}</span></>:null}</li>)}</ul>:<p className="work-note">예상 공백 없음</p>}
   {r.successors.length?<ul>{r.successors.map(c=><li key={c.id}><span translate="no">{name(c.id)}</span>{r.ages[c.id]!==undefined&&<> · <span>{`${r.ages[c.id]}세`}</span></>} · <span>{`능력 ${c.now}/${c.potential}`}</span> · <span>{PATH_LABEL[c.path]}</span>{c.readyIn>0&&<> · <span>{c.readyIn<=1?`약 ${Math.max(1,Math.round(c.readyIn*12))}개월`:`약 ${c.readyIn}년`}</span></>}</li>)}</ul>:<p className="work-note">내부 대체 후보 없음</p>}
   {!!r.actions.length&&<div className="succession-tags">{r.actions.map(a=><span key={a} className="tag">{ACTION_LABEL[a]}</span>)}</div>}
  </div>)}</div>
 </section>;
}
