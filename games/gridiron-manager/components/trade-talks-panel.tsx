'use client';
// Backlog MK-02 (trade talks) and MK-04 (price explanation). Each talk shows the package, the value offered against
// what the other club asked, its deadline and the next step; open talks hold cap room until they close.
import {useState} from 'react';
import {ArrowLeftRight} from 'lucide-react';
import type {Game,Player} from '@/lib/game';
import {money,teamOf} from '@/lib/game';
import {myTalks,packageOf,reviseTrade,withdrawTrade,completeTrade,capRoom,reservedCap,isOpen,STATUS_LABEL,REASON_LABEL,type Offer} from '@/lib/trade-talks';
import {DEFAULT_OFFER_RULES} from '@/lib/offer-ledger';
import {tradePrice} from '@/lib/trade-value';
import {hiddenFor,priceText} from '@/lib/scouting';
import type {Act} from './roster-center';
import './club-systems.css';

function pickLabel(g:Game,id:string|null){const p=id?g.picks.find(x=>x.id===id):undefined;return p?`${p.year} ${p.round}라운드 (${teamOf(g,p.original).short})`:'';}
function Revise({g,o,act,disabled}:{g:Game;o:Offer;act:Act;disabled:boolean}){
 const k=packageOf(g,o.id),[give,setGive]=useState(k?.give||'none'),[pick,setPick]=useState(k?.pick||'none');
 const mine=g.players.filter(p=>p.team===g.teamId).sort((a,b)=>a.pos.localeCompare(b.pos)||b.rating-a.rating),picks=g.picks.filter(p=>p.owner===g.teamId&&!p.player).sort((a,b)=>a.year-b.year||a.round-b.round);
 return <form className="cs-form" onSubmit={e=>{e.preventDefault();act(d=>reviseTrade(d,o.id,{give:give==='none'?null:give,pick:pick==='none'?null:pick}),'조건을 바꿔 다시 제안했습니다.');}}>
  <label><span>제안할 선수</span><select value={give} onChange={e=>setGive(e.target.value)} disabled={disabled}><option value="none">선수 제외</option>{mine.map(p=><option key={p.id} value={p.id}>{p.name+' · '+p.pos}</option>)}</select></label>
  <label><span>함께 제안할 지명권</span><select value={pick} onChange={e=>setPick(e.target.value)} disabled={disabled}><option value="none">지명권 제외</option>{picks.map(p=><option key={p.id} value={p.id}>{pickLabel(g,p.id)}</option>)}</select></label>
  <button type="submit" disabled={disabled}>다시 제안</button>
 </form>;
}
export function TradeTalksPanel({g,act,disabled}:{g:Game;act:Act;disabled:boolean}){
 const talks=myTalks(g),[showClosed,setShowClosed]=useState(false);
 if(!talks.length)return null;
 const shown=talks.filter(o=>showClosed||isOpen(o)),player=(id:string)=>g.players.find(p=>p.id===id),room=capRoom(g);
 return <section className="panel cs-panel" aria-label="트레이드 협상">
  <div className="cs-head"><h3><ArrowLeftRight size={17}/> 트레이드 협상</h3><span className="muted small">{`예약 중 연봉 상한 ${money(reservedCap(g))} · 남은 상한 공간 ${Number.isFinite(room)?money(room):'무제한'}`}</span></div>
  <p className="cs-note">{`상대 구단은 기한(${DEFAULT_OFFER_RULES.responseDays}일)에 수락·역제안·거절로 답합니다. 합의되면 ${DEFAULT_OFFER_RULES.completeDays}일 안에 확정해야 하고, 협상은 ${DEFAULT_OFFER_RULES.maxRounds}차례까지입니다. 진행 중인 협상은 연봉 상한 공간과 제안한 선수·지명권을 묶어 둡니다.`}</p>
  <ul className="cs-list">{shown.map(o=>{const p=player(o.target),k=packageOf(g,o.id),give=k?.give?player(k.give):undefined;return <li key={o.id} className={'cs-'+o.status}>
   <div className="cs-main"><strong>{p?.name||o.target}</strong>{p&&<span className="position-tag">{p.pos}</span>}<span className="muted small">{teamOf(g,o.seller).short}</span><span className={'cs-status cs-status-'+o.status}>{STATUS_LABEL[o.status]}</span><span className="muted small">{`${o.round}차`}</span></div>
   <div className="cs-terms small"><span>{`제안: ${[give?`${give.name} (${give.pos})`:'',pickLabel(g,k?.pick||null)].filter(Boolean).join(' + ')||'—'}`}</span><span>{`제안 가치 ${o.terms.fee}점`}</span>{isOpen(o)&&<span>{`기한 ${o.deadline}`}</span>}<span>{`묶인 상한 ${money(o.reserve.budget)}`}</span></div>
   {o.status==='countered'&&o.counter&&<p className="small cs-counter">{`상대 구단 요구 가치 ${o.counter.fee}점 · 현재 제안보다 ${o.counter.fee-o.terms.fee}점 더 필요합니다.`}</p>}
   {o.status==='agreed'&&<p className="small cs-next">{`합의 · ${o.deadline}까지 확정하면 트레이드가 성사됩니다. 확정 때 연봉 상한과 등록 정원을 다시 확인합니다.`}</p>}
   {o.reason&&!isOpen(o)&&<p className="small muted">{REASON_LABEL[o.reason]}{o.rival?` · ${teamOf(g,o.rival).short}`:''}</p>}
   {isOpen(o)&&<div className="cs-actions">
    {o.status==='agreed'&&<button type="button" className="cs-primary" disabled={disabled} onClick={()=>act(d=>completeTrade(d,o.id),'트레이드를 확정했습니다.')}>트레이드 확정</button>}
    <button type="button" disabled={disabled} onClick={()=>act(d=>withdrawTrade(d,o.id),'제안을 철회했습니다.')}>철회</button>
   </div>}
   {(o.status==='countered'||o.status==='pending')&&o.round<DEFAULT_OFFER_RULES.maxRounds&&<Revise g={g} o={o} act={act} disabled={disabled}/>}
  </li>;})}</ul>
  {talks.some(o=>!isOpen(o))&&<button type="button" className="cs-more" onClick={()=>setShowClosed(!showClosed)}>{showClosed?'끝난 협상 숨기기':'끝난 협상 보기'}</button>}
 </section>;
}
/** MK-04: why this player costs what he costs (exact factors only with full information). */
export function PriceNote({g,p}:{g:Game;p:Player}){
 if(hiddenFor(g,p))return <p className="cs-note">{`요구 가치(관찰 기준 추정) ${priceText(g,p)} · 계약 기간·연봉·구단 필요도를 반영합니다.`}</p>;
 const v=tradePrice(g,p,g.teamId);
 return <div className="cs-price"><p className="small">{`상대 구단 요구 가치 ${v.ask}점 · 하한 ${v.floor}점 · 우리 구단 적정 상한 ${v.buyerMax}점`}</p>
  <ul className="cs-factors">{v.factors.map((f,i)=><li key={i}><span>{f.label}</span><b>{`×${f.factor.toFixed(2)}`}</b></li>)}</ul>
  <p className="cs-note">{`남은 계약 약 ${v.years.toFixed(1)}년. 계약이 짧을수록, 연봉이 시장가보다 높을수록 값이 내려갑니다. 판매 구단의 주전·얇은 포지션이면 더 요구합니다.`}</p></div>;
}
