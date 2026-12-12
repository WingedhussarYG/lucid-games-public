'use client';
// Backlog AI-01: the league rivals' multi-year plans as the market sees them — goal, the roles they will replace this
// season and the next two, the money they can spend and their recent moves.
import {Building2} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {rivalPlans,GOAL_LABEL,WHY_LABEL,MOVE_LABEL} from '@/lib/ai-plans';
import {clone} from '@/lib/engine';
import {nameOf} from '@/lib/catalog';
import {ROLE_NAMES} from '@/lib/heroes';
import {usd} from './game-ui';
import './work-home.css';
import './season-panels.css';

const WHEN=['이번 시즌','다음 시즌','2시즌 뒤'];
export function AiPlansPanel({game}:{game:GameState}){
 const s=clone(game),rows=rivalPlans(s);if(!rows.length)return null;
 return <section className="panel season-panel" aria-label="경쟁 구단 계획" data-ai-plans={rows.length}>
  <div className="panel-title"><h3><Building2 size={17}/> 경쟁 구단 계획</h3></div>
  <p className="work-note">AI 구단은 목표·나이·계약·재정으로 3시즌 계획을 세우고 등록 기간에 같은 계약 규칙으로 영입·재계약·방출합니다. 숨은 능력 보너스는 없습니다.</p>
  <div className="succession-grid">{rows.map(r=><div key={r.club} className="succession-role" data-ai-plan={r.club}>
   <h4><span>{nameOf(r.club)}</span></h4>
   <p><span>{GOAL_LABEL[r.plan.goal]}</span> · <span>{`목표 수준 ${Math.round(r.plan.targetLevel)}`}</span></p>
   <p><span>{`이적 예산 ${usd(r.plan.transferBudget)}`}</span> · <span>{`잔액 ${usd(r.cash)}`}</span></p>
   {r.plan.needs.length?<ul>{r.plan.needs.slice(0,3).map((n,i)=><li key={i}><b>{WHEN[n.when]}</b> · <span>{ROLE_NAMES[n.role as keyof typeof ROLE_NAMES]||n.role}</span> · <span>{WHY_LABEL[n.why]}</span></li>)}</ul>:<p className="work-note">보강 계획 없음</p>}
   {r.moves.map((m,i)=><p key={i} className="work-note"><span>{MOVE_LABEL[m.kind]}</span> · <span translate="no">{m.handle}</span>{m.fee>0&&<> · <span>{usd(m.fee)}</span></>}</p>)}
  </div>)}</div>
 </section>;
}
