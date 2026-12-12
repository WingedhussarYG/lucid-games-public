'use client';
// CM-06 line-up plan and today's exceptions, DV-01 seat succession, DV-02 weekly training plan, DV-03 special
// programmes and HR-01 race-start promises: each panel says what happens next, by when, what it changes and how sure it is.
import {useState} from 'react';
import {localiseText,useLanguage} from './language-provider';
import {Button} from '@/components/ui/button';import {Input} from '@/components/ui/input';
import type {Game} from '@/lib/types';
import {money,teamOf} from '@/lib/common';
import {currentAbility,DRIVER_SKILLS} from '@/lib/driver-development';
import {userPlan,trainingHours,seatSuccession,PROGRAMMES,PROGRAMME_STATUS,PROGRAMME_SLOTS,PROGRAMME_WEEKS,PROGRAMME_HOURS,programmeChance,runningProgrammes,activeProgramme,WEEKLY_HOURS,GAP_LABEL,ACTION_LABEL,PATH_LABEL,SKILL_KIND,KIND_LABEL,type ProgrammeKind} from '@/lib/driver-growth';
import {promisesOf,owed,roundsLeft,PROMISE_STATUS} from '@/lib/role-promises';
import {EXCEPTION_LABEL} from '@/lib/lineup-plan';
import {SKILL_LABEL} from '@/lib/driver-scouting';
import {Panel,Pick,type Act} from './pit-ui';
const nameOf=(g:Game,id:string)=>g.drivers.find(d=>d.id===id)?.name||'—';

export function LineupPlanPanel({g}:{g:Game}){const p=g.lineupPlan;if(!p||g.career.mode==='owner')return null;
 return <Panel><div className="row justify-between"><h3 className="panel-title">선발 계획</h3><span className="small muted">{p.set} 설정</span></div>
  <p className="small mt-2">계획: 1호차 {nameOf(g,p.drivers[0])} · 2호차 {nameOf(g,p.drivers[1])}</p>
  {p.exceptions.length?<><p className="small text-amber-300 mt-2">오늘만 바뀐 선발</p>{p.exceptions.map(e=><p key={e.driver} className="small">{e.seat+1}호차 {nameOf(g,e.driver)} → {nameOf(g,e.replacement)} · 이유: {EXCEPTION_LABEL[e.reason]} · {e.day}부터</p>)}<p className="small muted mt-2">원래 선발 계획은 보존됩니다. 빠진 선수가 다시 뛸 수 있으면 다음 주말 전에 자동으로 돌아갑니다.</p></>:<p className="small muted mt-2">계획대로 출전합니다. 직접 배치를 바꾸면 그 배치가 새 계획이 됩니다.</p>}
 </Panel>;}

export function TrainingPlanPanel({g,act,busy,locked}:{g:Game;act:Act;busy:boolean;locked:boolean}){
 const base=userPlan(g),[hours,setHours]=useState<Record<string,string>>(Object.fromEntries(DRIVER_SKILLS.map(k=>[k,String(base.hours[k]??0)]))),[recovery,setRecovery]=useState(String(base.recovery));
 const total=DRIVER_SKILLS.reduce((a,k)=>a+(Number(hours[k])||0),0)+(Number(recovery)||0),over=total>WEEKLY_HOURS;
 return <Panel><div className="row justify-between mb-3"><h3 className="panel-title">주간 훈련 계획</h3><span className={'small '+(over?'text-amber-300':'muted')}>합계 {total} / {WEEKLY_HOURS}시간</span></div>
  <p className="small muted mb-3">훈련한 능력만 자랍니다. 나이가 능력별 전성기(신체 23–30세, 기술 25–33세, 정신 27–36세)를 지나면 훈련과 관계없이 조금씩 떨어지고, 결승 출전은 안정성 경험을 쌓습니다. 회복 시간은 매일 체력을 회복시키고 훈련 시간은 체력을 씁니다. 다른 팀도 같은 규칙으로 훈련합니다(약한 두 능력 우선).</p>
  <div className="grid3">{DRIVER_SKILLS.map(k=><label key={k} className="small muted">{SKILL_LABEL[k]} · {KIND_LABEL[SKILL_KIND[k]]}<Input type="number" min={0} max={8} step={0.5} value={hours[k]} disabled={busy||locked} onChange={e=>setHours({...hours,[k]:e.target.value})}/></label>)}<label className="small muted">회복<Input type="number" min={0} max={WEEKLY_HOURS} step={0.5} value={recovery} disabled={busy||locked} onChange={e=>setRecovery(e.target.value)}/></label></div>
  <div className="row mt-3 flex-wrap"><Button size="sm" disabled={busy||locked||over} onClick={()=>act({type:'trainingPlan',plan:{hours:Object.fromEntries(DRIVER_SKILLS.map(k=>[k,Number(hours[k])||0])),recovery:Number(recovery)||0}},'주간 훈련 계획을 저장했습니다.')}>계획 저장</Button>
   {(['recovery','simulator','racecraft'] as const).map(f=><Button key={f} size="sm" variant="outline" disabled={busy||locked} onClick={()=>act({type:'training',focus:f},'주간 훈련 계획을 저장했습니다.')}>{f==='recovery'?'회복 중심':f==='simulator'?'시뮬레이터 중심':'실전 기술 중심'}</Button>)}</div>
  <p className="small muted mt-2">현재 저장된 계획: 훈련 {trainingHours(base)}시간 · 회복 {base.recovery}시간. 변화는 매주 월요일에 반영됩니다.</p>
 </Panel>;}

export function ProgrammePanel({g,act,busy,locked}:{g:Game;act:Act;busy:boolean;locked:boolean}){
 useLanguage();
 const t=teamOf(g),own=g.drivers.filter(d=>d.team===t.id&&!d.retiredYear),[driver,setDriver]=useState(own[0]?.id||''),[kind,setKind]=useState<ProgrammeKind>('wet');
 const d=own.find(x=>x.id===driver),running=runningProgrammes(g),list=(g.training.programmes||[]).slice(0,6),info=PROGRAMMES[kind];
 return <Panel><div className="row justify-between mb-3"><h3 className="panel-title">특별 육성 프로그램</h3><span className="small muted">정원 {running.length}/{PROGRAMME_SLOTS} · {PROGRAMME_WEEKS}주 · 주간 {PROGRAMME_HOURS}시간</span></div>
  <div className="grid2"><Pick label="드라이버" value={driver} options={own.map(x=>({value:x.id,label:`${x.name} · ${x.age}세 · ${currentAbility(x)}/${x.potential}`}))} onChange={setDriver} disabled={busy||locked}/><Pick label="과정" value={kind} options={Object.entries(PROGRAMMES).map(([value,p])=>({value,label:`${p.label} · ${money(p.cost)}`}))} onChange={v=>setKind(v as ProgrammeKind)} disabled={busy||locked}/></div>
  {d&&<p className="small mt-3">대상 능력 {localiseText(SKILL_LABEL[info.skill])} {d[info.skill].toFixed(1)} · 성공 가능성 약 {Math.round(programmeChance(d)*100)}% · 기회비용: 참가 기간 동안 이 드라이버의 일반 훈련 시간이 {PROGRAMME_HOURS}시간 줄어듭니다. 결과는 성공·소폭 향상·변화 없음 중 하나이며 비용은 환급되지 않습니다.</p>}
  <Button className="mt-3" size="sm" disabled={busy||locked||!d||running.length>=PROGRAMME_SLOTS||!!(d&&activeProgramme(g,d.id))} onClick={()=>act({type:'programme',driver,kind},'프로그램을 시작했습니다.')}>프로그램 시작 · {money(info.cost)}</Button>
  {list.length>0&&<div className="stack mt-4">{list.map(p=><div key={p.id} className="news-item"><div className="row justify-between"><b>{nameOf(g,p.driver)} · {PROGRAMMES[p.kind].label}</b><span className="small">{PROGRAMME_STATUS[p.status]}{p.gain?` +${p.gain}`:''}</span></div><p className="small muted">{p.done}/{p.weeks}주 · {p.reports.at(-1)?.text}</p>{p.status==='running'&&<Button size="sm" variant="outline" disabled={busy} onClick={()=>act({type:'programmeCancel',id:p.id},'프로그램을 중단했습니다.')}>중단</Button>}<details className="small"><summary className="muted">진행 보고</summary>{p.reports.map((r,i)=><p key={i} className="muted">{r.day} · {r.text}</p>)}</details></div>)}</div>}
 </Panel>;}

export function PromisePanel({g,act,busy,locked}:{g:Game;act:Act;busy:boolean;locked:boolean}){const list=promisesOf(g).slice(0,6),[target,setTarget]=useState('3');if(!list.length)return null;
 return <Panel><h3 className="panel-title mb-3">출전 약속</h3><p className="small muted mb-3">계약 때 약속한 결승 출전 횟수입니다. 부상 등 팀이 정하지 않은 결장은 예외로 빼고, 지키기 어려워지면 한 번 2라운드 유예한 뒤 불이행으로 기록합니다.</p>
  <div className="stack">{list.map(p=><div key={p.id} className="news-item"><div className="row justify-between"><b>{nameOf(g,p.driver)}</b><span className={'small '+(p.status==='broken'?'text-amber-300':'muted')}>{PROMISE_STATUS[p.status]}</span></div>
   <p className="small">{p.season} 시즌 {p.fromRound+1}라운드부터 {p.window}라운드 · 출전 {p.starts}/{owed(p)}회 · 예외 {p.excused} · 미출전 {p.missed} · 남은 라운드 {roundsLeft(p)}{p.grace?' · 유예 사용':''}</p>
   {(p.status==='broken'||p.status==='active')&&<div className="row mt-2"><Input className="w-20" type="number" min={1} max={12} value={target} onChange={e=>setTarget(e.target.value)} aria-label="새 약속 횟수"/><Button size="sm" variant="outline" disabled={busy||locked} onClick={()=>act({type:'promiseRenegotiate',id:p.id,target:Number(target)},'출전 약속을 재협상했습니다.')}>재협상</Button></div>}
   <details className="small"><summary className="muted">이행 기록</summary>{p.log.map((l,i)=><p key={i} className="muted">{l.day} · {l.text}</p>)}</details></div>)}</div></Panel>;}

export function SuccessionPanel({g}:{g:Game}){const s=seatSuccession(g);
 return <Panel><h3 className="panel-title mb-2">후계·육성 계획</h3><p className="small muted mb-3">정규 좌석의 이번 시즌·다음 시즌 공백과 내부 대체 후보입니다. 준비 기간은 현재 능력·잠재력·나이로 추정한 값입니다.</p>
  <p className="small">주전: {s.starters.map(id=>nameOf(g,id)).join(' · ')} · 다음 시즌 정규 계약 {s.nextSeason.contracted.length}/2{s.nextSeason.open?` · 빈 좌석 ${s.nextSeason.open}`:''}</p>
  {s.gaps.length?s.gaps.map((x,i)=><p key={i} className={'small '+(x.when==='now'?'text-amber-300':'')}>{x.when==='now'?'이번 시즌':'다음 시즌'} · {GAP_LABEL[x.reason]}{x.players.length?` · ${x.players.map(id=>nameOf(g,id)).join(', ')}`:''}</p>):<p className="small muted">예상 공백 없음</p>}
  <p className="small mt-2">내부 후보: {s.successors.length?s.successors.map(x=>`${nameOf(g,x.id)} (${x.now}/${x.potential} · ${x.readyIn===0?PATH_LABEL.ready:`약 ${x.readyIn}년 · ${PATH_LABEL[x.path]}`})`).join(' / '):'내부 대체 후보 없음'}</p>
  {s.actions.length>0&&<p className="small mt-2">권장: {s.actions.map(a=>ACTION_LABEL[a]).join(' · ')}{s.actions.includes('develop')?' (특별 육성 프로그램·주간 훈련)':''}{s.actions.includes('recruit')?' (계약 제안 장부)':''}</p>}
 </Panel>;}
