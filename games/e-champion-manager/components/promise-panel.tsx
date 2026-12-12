'use client';
// Backlog HR-01: playing-time and role promises — target share, period, appearances measured from real line-ups,
// exceptions (injury, registration, national call-up), grace period, broken promises and renegotiation, with the record.
import {Target} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {PROMISE_RULE,PROMISE_STATUS,EXCUSE_LABEL,shareOf,dayOf,renegotiatePromise,type PromiseKind,type PromiseEvent} from '@/lib/role-promises';
import {dateLabel} from '@/lib/engine';
import {Choice} from './game-ui';
import './work-home.css';
import './season-panels.css';

type Props={game:GameState;change:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean};
const pct=(n:number)=>Math.round(n*100)+'%';
const EVENT_LABEL:Record<PromiseEvent['k'],string>={made:'약속',warning:'경고',recovered:'회복',broken:'불이행',renegotiated:'재협상',kept:'이행',ended:'종료',exception:'예외'};
const when=(abs:number)=>dateLabel(dayOf(abs));
export function PromisePanel({game:s,change,disabled}:Props){
 const list=(s.promises?.list||[]).slice(0,12);if(!list.length)return null;
 return <section className="panel season-panel" aria-label="출전·역할 약속" data-promises={list.length}>
  <div className="panel-title"><h3><Target size={17}/> 출전·역할 약속</h3></div>
  <p className="work-note">계약 때 한 약속은 실제 선발 기록으로 측정합니다. 부상·등록 대기·대표팀 차출로 뛰지 못한 경기는 집계에서 뺍니다. 28일마다 점검해 목표에 못 미치면 21일 유예 뒤 불이행이 됩니다.</p>
  {list.map(p=>{const rule=PROMISE_RULE[p.kind],ex=Object.entries(p.excused).filter(([,n])=>n>0);
   return <div key={p.id} className="offer-row" data-promise-status={p.status}>
    <div className="offer-main"><strong><span translate="no">{p.handle}</span> · <span>{rule.label}</span> · <span>{PROMISE_STATUS[p.status]}</span></strong>
     <span>{`출전 ${p.played}/${p.chances}경기 (${pct(shareOf(p))}) · 목표 ${pct(rule.share)} · 기간 ${when(p.start)} ~ ${when(p.until)}`}</span>
     {ex.length>0&&<span><span>집계 제외</span>{ex.map(([k,n])=><span key={k}> · <span>{EXCUSE_LABEL[k as keyof typeof EXCUSE_LABEL]}</span> <span>{`${n}경기`}</span></span>)}</span>}
     {p.graceUntil!==undefined&&p.status==='grace'&&<span className="offer-reason">{`유예 종료 ${when(p.graceUntil)}`}</span>}
     {p.renegotiated>0&&<span>{`재협상 ${p.renegotiated}회`}</span>}
     <ul className="season-log">{p.log.slice(-4).map((e,i)=><li key={i}><b>{EVENT_LABEL[e.k]}</b> · <span>{dateLabel({year:e.y,day:e.d})}</span> · <span>{e.note}</span></li>)}</ul></div>
    <div className="work-actions">{(p.status==='grace'||p.status==='broken')&&s.mode==='manager'&&<>
     {p.kind!=='prospect'&&<button type="button" className="secondary" disabled={disabled} onClick={()=>change(t=>renegotiatePromise(t,p.id,'lower'),'약속을 낮춰 재협상했습니다.')}>약속 낮추기</button>}
     <button type="button" disabled={disabled} onClick={()=>change(t=>renegotiatePromise(t,p.id,'extend'),'보너스를 주고 약속 기간을 연장했습니다.')}>보너스 주고 60일 연장</button></>}</div>
   </div>;})}
 </section>;
}
/** Promise choice in the contract dialog: the player asks for less money in return. */
export function PromiseChoice({value,onChange}:{value:string;onChange:(v:string)=>void}){
 return <label className="promise-choice">출전 약속<Choice label="출전 약속" value={value} onChange={onChange} options={[{value:'none',label:'약속 없음'},...(Object.keys(PROMISE_RULE) as PromiseKind[]).map(k=>({value:k,label:`${PROMISE_RULE[k].label} · 출전 ${pct(PROMISE_RULE[k].share)}`}))]}/>
  {value!=='none'&&value in PROMISE_RULE&&<small>{`요구 연봉이 ${pct(PROMISE_RULE[value as PromiseKind].wageCut)} 낮아집니다. 150일 동안 실제 출전으로 측정하며, 지키지 못하면 사기가 떨어지고 재협상을 요구합니다.`}</small>}</label>;
}
