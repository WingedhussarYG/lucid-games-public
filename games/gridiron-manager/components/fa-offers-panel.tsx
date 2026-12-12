'use client';
// Backlog MK-01/MK-02: free-agent offers. Each offer shows its state, terms, deadline and the player's answer; open offers
// reserve cash (bonus) and cap room until they close. Signing happens only from an agreed offer.
import {useState} from 'react';
import {Handshake} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {available,myOffers,reviseFaOffer,signFaOffer,withdrawFaOffer,isOpen,STATUS_LABEL,REASON_LABEL,type Offer} from '@/lib/fa-offers';
import type {Act} from './roster-center';
import './fa-offers.css';

function TermsForm({o,act,disabled}:{o:Offer;act:Act;disabled:boolean}){
 const base=o.counter||o.terms,[wage,setWage]=useState(String(Math.round(base.wage/1e4)/100)),[years,setYears]=useState(String(base.years)),[bonus,setBonus]=useState(String(Math.round(base.bonus/1e4)/100)),[promise,setPromise]=useState(String(base.extra?.promise||0));
 return <form className="fa-form" onSubmit={e=>{e.preventDefault();act(d=>reviseFaOffer(d,o.id,{fee:0,wage:Math.round(Number(wage)*1e6),years:Number(years),bonus:Math.round(Number(bonus)*1e6),...(Number(promise)?{extra:{promise:Number(promise)}}:{})}),'조건을 바꿔 다시 제안했습니다.');}}>
  <label><span>연봉($M)</span><input type="number" min={0.9} step={0.05} value={wage} onChange={e=>setWage(e.target.value)} disabled={disabled}/></label>
  <label><span>기간(년)</span><select value={years} onChange={e=>setYears(e.target.value)} disabled={disabled}>{[1,2,3,4].map(n=><option key={n} value={n}>{n}</option>)}</select></label>
  <label><span>계약금($M)</span><input type="number" min={0} step={0.05} value={bonus} onChange={e=>setBonus(e.target.value)} disabled={disabled}/></label>
  <label><span>역할 약속</span><select value={promise} onChange={e=>setPromise(e.target.value)} disabled={disabled}><option value="0">없음</option><option value="1">로테이션 출전 약속</option><option value="2">주전 약속</option></select></label>
  <button type="submit" disabled={disabled}>다시 제안</button>
 </form>;
}
export function FaOffersPanel({g,act,disabled}:{g:Game;act:Act;disabled:boolean}){
 const offers=myOffers(g),a=available(g),[showClosed,setShowClosed]=useState(false);
 if(!offers.length)return null;
 const shown=offers.filter(o=>showClosed||isOpen(o)),name=(id:string)=>g.players.find(p=>p.id===id);
 return <section className="panel fa-offers" aria-label="자유계약 협상">
  <div className="fa-head"><h3><Handshake size={17}/> 자유계약 협상</h3><span className="muted small">예약 중 계약금 {money(a.reserved.cash)} · 연봉 상한 {money(a.reserved.budget)}</span></div>
  <p className="fa-note">제안은 선수 측이 기한(3일)에 답합니다. 진행 중인 제안은 계약금과 연봉 상한 공간을 묶어 두고, 거절·철회·만료되면 바로 풀립니다. 합의되면 7일 안에 서명하세요. 협상은 3차례까지입니다. 역할 약속을 넣으면 선수가 조건을 더 높게 평가하지만, 서명 뒤 출전 기록으로 이행 여부를 따집니다.</p>
  <ul className="fa-list">{shown.map(o=>{const p=name(o.target),t=o.terms;return <li key={o.id} className={'fa-'+o.status}>
   <div className="fa-main"><strong>{p?.name||o.target}</strong>{p&&<span className="position-tag">{p.pos}</span>}<span className={'fa-status fa-status-'+o.status}>{STATUS_LABEL[o.status]}</span><span className="muted small">{o.round}차</span></div>
   <div className="fa-terms small"><span>연봉 {money(t.wage)}</span><span>{t.years}년</span><span>계약금 {money(t.bonus)}</span>{!!t.extra?.promise&&<span>{t.extra.promise===2?'주전 약속':'로테이션 출전 약속'}</span>}{isOpen(o)&&<span>기한 {o.deadline}</span>}</div>
   {o.counter&&o.status==='countered'&&<p className="small fa-counter"><span>선수 측 요구</span> <b>{money(o.counter.wage)}</b> · <span>{o.counter.years}년</span> · <span>계약금 {money(o.counter.bonus)}</span></p>}
   {o.reason&&!isOpen(o)&&<p className="small muted">{REASON_LABEL[o.reason]}</p>}
   {isOpen(o)&&<div className="fa-actions">
    {o.status==='agreed'&&<button type="button" className="fa-primary" disabled={disabled} onClick={()=>act(d=>signFaOffer(d,o.id),'계약서에 서명했습니다.')}>서명</button>}
    {o.status==='countered'&&o.counter&&<button type="button" className="fa-primary" disabled={disabled} onClick={()=>act(d=>reviseFaOffer(d,o.id,o.counter!),'요구 조건으로 다시 제안했습니다.')}>요구 조건으로 다시 제안</button>}
    <button type="button" disabled={disabled} onClick={()=>act(d=>withdrawFaOffer(d,o.id),'제안을 철회했습니다.')}>철회</button>
   </div>}
   {(o.status==='countered'||o.status==='pending')&&<TermsForm o={o} act={act} disabled={disabled}/>}
  </li>;})}</ul>
  {offers.some(o=>!isOpen(o))&&<button type="button" className="fa-more" onClick={()=>setShowClosed(!showClosed)}>{showClosed?'끝난 협상 숨기기':'끝난 협상 보기'}</button>}
  <p className="fa-note">가용 계약금 {money(Number.isFinite(a.cash)?a.cash:0)} · 가용 상한 공간 {money(Number.isFinite(a.budget)?a.budget:0)} (진행 중 제안 예약을 뺀 금액)</p>
 </section>;
}
