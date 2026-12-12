'use client';
// Backlog MK-02 / MK-04 / UX-01 (baseball): the negotiation desk. Every open trade and extension with its stage, the
// other side's answer and reason, the deadline and what happens if it lapses, the reserved cash, and the action that
// settles it (sign, meet the counter, withdraw). The price card explains an asking price factor by factor.
import {Handshake} from 'lucide-react';
import type {Game,Player} from '@/lib/game';
import {money} from '@/lib/rules';
import {STATUS_LABEL,isOpen,reserved,freeBudget} from '@/lib/fa-offers';
import {clubTalks,talkKind,packageOf,talkReason,signTrade,reviseTrade,withdrawTalk,signExtension,reviseExtension} from '@/lib/trade-talks';
import {askingPrice,GROUP_LABEL,groupOf} from '@/lib/player-market-value';
import {hidden,priceText} from '@/lib/scouting';
import {planSummary} from '@/lib/ai-plans';
import type {Offer} from '@/lib/offer-ledger';
import {Panel,EmptyState} from './game-ui';
import type {Mutate} from './roster-center';
import './club-desk.css';

const FACTOR_NOTE:Record<string,string>={contract:'남은 계약이 짧을수록 낮아집니다.',option:'계약 뒤에도 FA 자격 전까지 구단이 보유권을 가집니다.',age:'전성기를 지난 만큼 낮아집니다.','seller-need':'판매 구단에서 주전이거나 선수층이 얇으면 높아집니다.','buyer-need':'영입 구단에 필요한 자리일수록 높아집니다.','sell-on':'재판매 배분 부담','buyback':'재매입 권리',clause:'바이아웃 조항'};
/** MK-04 price card: the asking price and why. In report mode the hidden price is not shown. */
export function PriceCard({g,p}:{g:Game;p:Player}){
 if(hidden(g,p))return <div className="desk-price"><strong>{p.name}</strong><span className="muted">추정 가치 {priceText(g,p)}</span><small className="muted">관찰 보고서 기준 범위입니다. 실제 요구액은 제안을 보내면 상대 구단의 답으로 알 수 있습니다.</small></div>;
 const v=askingPrice(g,p);
 return <div className="desk-price"><strong>{p.name}</strong><span>요구액 <b>{money(v.ask)}</b> · 기본 가치 {money(v.base)}</span>
  <ul>{v.factors.map(f=><li key={f.key}><span>{f.label}</span><b>×{f.factor.toFixed(2)}</b><small className="muted">{FACTOR_NOTE[f.key]||''}</small></li>)}</ul>
  <small className="muted">남은 계약 {v.years.toFixed(1)}년 · 보유권 {v.control}년 · {GROUP_LABEL[groupOf(p.pos)]}</small></div>;
}
/** AI-01: what the other club is planning (goal, needs, money) — the same plan its own market moves follow. */
export function TargetPlan({g,team}:{g:Game;team:string}){
 const s=planSummary(g,team);if(!s)return null;
 return <div className="desk-plan"><b>상대 구단 계획</b> · {s.goal} · 트레이드 현금 여력 {s.budget} · 연봉 여유 {s.wageRoom}/년
  <ul>{s.needs.map((n,i)=><li key={i}>{GROUP_LABEL[n.role]} · {n.why} · {n.when===0?'이번 시즌':n.when===1?'다음 시즌':'2시즌 뒤'}</li>)}</ul>
  <small className="muted">{s.made} 수립 · 반 시즌마다 다시 세웁니다. 상대 구단은 계획에 맞는 선수를 더 높게 평가합니다.</small></div>;
}
const who=(g:Game,id:string)=>g.players.find(p=>p.id===id)?.name||id;
function Terms({g,o}:{g:Game;o:Offer}){
 if(talkKind(o)==='trade'){const d=packageOf(g,o);return <span>{(d?.out||[]).map(id=>who(g,id)).join(', ')} → {(d?.in||[]).map(id=>who(g,id)).join(', ')}{d?.cash?<small className="block muted">현금 {money(d.cash)}</small>:null}</span>;}
 return <span>{who(g,o.target)} · {money(o.terms.wage)} × {o.terms.years}년</span>;
}
export function TalkActions({g,o,mutate,owner}:{g:Game;o:Offer;mutate:Mutate;owner?:boolean}){
 const kind=talkKind(o),off=owner||!!g.match;
 return <div className="flex flex-wrap gap-2">
  {o.status==='agreed'&&<button type="button" className="desk-btn primary" disabled={off} onClick={()=>mutate(s=>kind==='trade'?signTrade(s,o.id):signExtension(s,o.id),'계약을 체결했습니다.')}>서명</button>}
  {o.status==='countered'&&o.counter&&<button type="button" className="desk-btn primary" disabled={off} onClick={()=>mutate(s=>kind==='trade'?reviseTrade(s,o.id,o.counter!.fee):reviseExtension(s,o.id,o.counter!.wage,o.terms.years),'제안 조건을 수정했습니다.')}>{kind==='trade'?'요구 현금으로 수정':'요구 연봉으로 수정'}</button>}
  {isOpen(o)&&<button type="button" className="desk-btn" disabled={off} onClick={()=>mutate(s=>withdrawTalk(s,o.id),'제안을 철회했습니다.')}>철회</button>}
 </div>;
}
export function TradeTalks({g,mutate}:{g:Game;mutate:Mutate}){
 const club=g.teams.find(t=>t.id===g.career.clubJob),owner=g.career.mode==='owner';if(!club)return null;
 const talks=clubTalks(g).slice(0,24);
 return <Panel title="트레이드 · 재계약 협상" className="club-desk" aside={<span className="hint"><Handshake size={14}/> 예약 {money(reserved(g))} · 사용 가능 {g.career.sandbox?'∞':money(Math.max(0,freeBudget(g,club)))}</span>}>
  <div className="desk-scroll"><table className="desk-table"><thead><tr><th>종류</th><th>상대</th><th>조건</th><th>상태</th><th>기한</th><th></th></tr></thead><tbody>
   {talks.map(o=><tr key={o.id} data-talk={o.status}><td>{talkKind(o)==='trade'?'트레이드':'재계약'}</td><td>{talkKind(o)==='trade'?g.teams.find(t=>t.id===o.seller)?.name||o.seller:who(g,o.target)}</td><td><Terms g={g} o={o}/></td>
    <td>{STATUS_LABEL[o.status]}{o.reason&&<small className="block muted">{talkReason(o.reason)}</small>}{o.status==='countered'&&o.counter&&<small className="block gold">{talkKind(o)==='trade'?<>요구 현금 {money(o.counter.fee)}</>:<>요구 연봉 {money(o.counter.wage)}</>}</small>}</td>
    <td>{isOpen(o)?o.deadline:'—'}<small className="block muted">{o.status==='agreed'?'기한 안에 서명하지 않으면 합의가 만료되고 예약이 풀립니다.':o.status==='countered'?'기한 안에 수정하지 않으면 만료됩니다.':o.status==='pending'?'상대의 답변을 기다립니다.':''}</small></td>
    <td><TalkActions g={g} o={o} mutate={mutate} owner={owner}/></td></tr>)}
  </tbody></table></div>
  {!talks.length&&<EmptyState>진행 중인 협상이 없습니다.</EmptyState>}
  <p className="hint p-5">상대 구단은 3일 안에 수락·역제안·거절로 답하고, 합의한 계약은 7일 안에 서명해야 합니다. 협상은 세 번까지입니다. 제안이 열려 있는 동안 트레이드 현금과 재계약 에이전트 수수료(보장액의 4%)가 예산에서 예약됩니다. 같은 선수를 두 제안에 넣을 수 없고, 다른 구단이 먼저 데려가면 제안은 닫힙니다.</p>
 </Panel>;
}
