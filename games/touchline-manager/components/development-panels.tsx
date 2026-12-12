'use client';
// DV-03 special development programmes and HR-01 playing-time promises (training screen).
import {useState} from 'react';
import {type Game,money} from '@/lib/game';
import {PROGRAMMES,PROGRAMME_SLOTS,OUTCOME_LABEL,NOTE_LABEL,enrolProgramme,cancelProgramme,programmeView,programmeOdds,type ProgrammeKind} from '@/lib/development-programmes';
import {PROMISE_KIND_LABEL,PROMISE_STATE_LABEL,PROMISE_EVENT_LABEL,makePromise,renegotiatePromise,promisesView,promiseShare,type PromiseKind} from '@/lib/playing-promises';
import {CareerPick} from './career-setup';
import {Progress} from './ui/progress';
import './growth-panel.css';
type Act=(fn:(g:Game)=>Game,success?:string)=>void;
const oddsLabel=(v:number)=>v>=.6?'높음':v>=.4?'보통':'낮음';
export function ProgrammePanel({g,act}:{g:Game;act:Act}){
 const v=programmeView(g),busy=new Set(v.active.map(x=>x.player)),locked=!!g.match||!!g.career?.national?.match;
 const squad=g.players.filter(p=>p.teamId===g.teamId&&!p.injury&&!busy.has(p.id)).sort((a,b)=>a.age-b.age);
 const [pid,setPid]=useState(''),[kind,setKind]=useState<ProgrammeKind>('finishing');
 const p=squad.find(x=>x.id===pid)||squad[0],kinds=(Object.keys(PROGRAMMES) as ProgrammeKind[]).filter(k=>p?.pos==='GK'?k==='keeping'||k==='athletic':k!=='keeping');
 const k=kinds.includes(kind)?kind:kinds[0],def=k?PROGRAMMES[k]:undefined;
 const name=(id:string)=>g.players.find(x=>x.id===id)?.name||id;
 return <section className="panel growth-panel" aria-label="특별 육성 프로그램">
  <div className="panel-head"><h2>특별 육성 프로그램</h2><span className="muted">정원 {v.active.length}/{PROGRAMME_SLOTS}</span></div>
  <p className="readiness-note">정원이 정해진 집중 과정입니다. 매주 비용을 내고 선수의 주간 훈련 시간 일부를 씁니다. 매주 진행 보고가 오며, 끝나면 성공·일부 향상·변화 없음 가운데 하나로 끝납니다. 부상으로 빠진 주가 많을수록 결과가 나빠집니다.</p>
  {p&&def&&<div className="programme-form"><CareerPick label="프로그램 선수" value={p.id} onChange={setPid} options={squad.map(x=>({value:x.id,label:`${x.name} · ${x.pos} · ${x.age}세`}))}/><CareerPick label="프로그램 종류" value={k!} onChange={x=>setKind(x as ProgrammeKind)} options={kinds.map(x=>({value:x,label:PROGRAMMES[x].label}))}/>
   <small>{`${def.weeks}주 · 주당 ${money(def.weekly)} · 주당 훈련 ${def.hours}시간 · 성공 가능성 ${oddsLabel(programmeOdds(p))}`}</small>
   <button className="primary" disabled={locked||v.free<=0} onClick={()=>act(x=>enrolProgramme(x,p.id,k!),'특별 육성 프로그램에 등록했습니다.')}>등록</button></div>}
  {v.active.length>0&&<ul className="programme-list">{v.active.map(x=>{const d=PROGRAMMES[x.kind],last=x.reports.at(-1);return <li key={x.id}><b>{name(x.player)}</b><span>{d.label}</span><Progress value={x.reports.length/d.weeks*100}/><small>{`${x.reports.length}/${d.weeks}주 · 참여 ${x.done}주 · 결석 ${x.missed}주`}</small>{last&&<small>{NOTE_LABEL[last.note]}</small>}<button className="text-link" disabled={locked} onClick={()=>act(y=>cancelProgramme(y,x.id),'프로그램을 중단했습니다. 낸 비용은 돌려받지 못합니다.')}>중단</button></li>;})}</ul>}
  {v.history.length>0&&<><h3>지난 프로그램</h3><ul className="programme-list">{v.history.slice(0,6).map(x=><li key={x.id}><b>{name(x.player)}</b><span>{PROGRAMMES[x.kind].label}</span><span>{OUTCOME_LABEL[x.outcome||'none']}</span><small>{`참여 ${x.done}/${PROGRAMMES[x.kind].weeks}주 · 비용 ${money(x.paid)}`}</small></li>)}</ul></>}
 </section>;
}
export function PromisePanel({g,act}:{g:Game;act:Act}){
 const list=promisesView(g),locked=!!g.match||!!g.career?.national?.match;
 const open=new Set(list.filter(x=>x.state==='active'||x.state==='grace').map(x=>x.player));
 const squad=g.players.filter(p=>p.teamId===g.teamId&&!open.has(p.id)).sort((a,b)=>b.rating-a.rating);
 const [pid,setPid]=useState(''),[kind,setKind]=useState<PromiseKind>('starts'),[target,setTarget]=useState('50'),[weeks,setWeeks]=useState('16');
 const p=squad.find(x=>x.id===pid)||squad[0],name=(id:string)=>g.players.find(x=>x.id===id)?.name||id;
 return <section className="panel growth-panel" aria-label="출전 약속">
  <div className="panel-head"><h2>출전 약속</h2><span className="muted">{list.filter(x=>x.state==='active'||x.state==='grace').length}건 진행 중</span></div>
  <p className="readiness-note">구단 경기 가운데 선발(또는 출전) 비율을 약속합니다. 부상·국가대표 차출로 빠진 경기는 예외로 빼고 셉니다. 기간 중간에 크게 뒤처지면 4주 유예가 시작되고, 한 번만 재협상할 수 있습니다. 기간이 끝나면 측정한 비율로 이행·불이행이 정해지고 사기에 반영됩니다.</p>
  {p&&<div className="programme-form"><CareerPick label="약속 선수" value={p.id} onChange={setPid} options={squad.map(x=>({value:x.id,label:`${x.name} · ${x.pos}`}))}/><CareerPick label="약속 종류" value={kind} onChange={x=>setKind(x as PromiseKind)} options={(['starts','apps'] as PromiseKind[]).map(x=>({value:x,label:PROMISE_KIND_LABEL[x]}))}/><CareerPick label="약속 비율" value={target} onChange={setTarget} options={['30','50','70'].map(x=>({value:x,label:x+'%'}))}/><CareerPick label="약속 기간" value={weeks} onChange={setWeeks} options={['8','16','24'].map(x=>({value:x,label:x+'주'}))}/>
   <button className="primary" disabled={locked} onClick={()=>act(x=>makePromise(x,p.id,kind,Number(target),Number(weeks)),'출전 약속을 했습니다.')}>약속하기</button></div>}
  {list.length>0&&<ul className="programme-list">{[...list].reverse().slice(0,10).map(x=>{const share=promiseShare(x),openNow=x.state==='active'||x.state==='grace';return <li key={x.id}><b>{name(x.player)}</b><span>{PROMISE_KIND_LABEL[x.kind]}</span><span>{PROMISE_STATE_LABEL[x.state]}</span><Progress value={Math.min(100,share/Math.max(1,x.target)*100)}/>
   <small>{`${share}% / 약속 ${x.target}% · ${x.matches}경기 · 예외 ${x.excused}경기 · ${x.to}까지`}</small>
   <small className="promise-log">{x.log.slice(-3).map((l,i)=><span key={i}>{l.day} {PROMISE_EVENT_LABEL[l.event]}</span>)}</small>
   {openNow&&x.renegotiated<1&&<button className="text-link" disabled={locked} onClick={()=>act(y=>renegotiatePromise(y,x.id,Math.max(20,x.target-20),4),'약속을 재협상했습니다.')}>재협상(−20%p · +4주)</button>}</li>;})}</ul>}
 </section>;
}
