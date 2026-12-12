'use client';
// GP-06: this season's upgrade against next season's research for the chosen area, with the schedule of work in progress.
import type {Component,Game} from '@/lib/types';
import {money} from '@/lib/common';
import {COMPONENTS} from '@/lib/data';
import {researchComparison} from '@/lib/research-plan';
import type {DevelopmentOption} from '@/lib/development-options';
import {Panel} from './pit-ui';
export function ResearchPlan({g,area,variant}:{g:Game;area:Component;variant:DevelopmentOption}){
 const c=researchComparison(g,area,variant),[u,r]=c.columns;
 const rows:[string,(x:typeof u)=>React.ReactNode][]=[
  ['투자액',x=>money(x.cost)],['개발 기간',x=>`${x.days}일`],['완료 예정일',x=>x.done],
  ['시즌 마지막 그랑프리 전 완료',x=>x.beforeSeasonEnd?'예':'아니요 · 시즌 교체 때 사라짐'],
  ['효과 적용',x=>x.effectOn==='current'?`현재 차량 · 남은 ${x.racesAfter}라운드`:'다음 시즌 차량'],
  ['예상 향상',x=>`+${x.gain.toFixed(1)}`],['다음 시즌 차량 예상치',x=>`${x.nextCarValue} (기준 ${c.nextCarBase})`],
  ['발주 후 사용 가능 자금',x=><span className={x.budgetAfter<0?'text-amber-300':''}>{money(x.budgetAfter)}</span>],
  ['발주 후 비용 상한 여유',x=><span className={x.capAfter<0?'text-amber-300':''}>{money(x.capAfter)}</span>],
  ['슬롯',x=>x.duplicate?'같은 개발 진행 중':x.slotFree?'빈 슬롯 있음':'슬롯 없음']];
 return <Panel><h3 className="panel-title">현재 시즌과 차기 연구 비교 · {COMPONENTS[area]}</h3>
  <p className="small muted mt-1 mb-3">같은 견적으로 계산합니다. 업그레이드는 완료 뒤 남은 경기에만, 연구는 다음 시즌 차량(현재 성능의 96% + 연구 성과)에 반영됩니다. 여름 휴지기(8월 3–16일)에는 차량 개발이 멈추고, 시즌 마지막 그랑프리({c.lastRace})까지 끝나지 않은 차량 개발은 시즌 교체 때 사라집니다. 예상 향상은 견적 기준이며 실제 경기 결과를 보장하지 않습니다.{c.reserved?` 진행 중인 계약 제안 예약 ${money(c.reserved)}을 뺀 자금입니다.`:''}</p>
  <div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>항목</th><th>현재 차량 업그레이드</th><th>차기 시즌 연구</th></tr></thead><tbody>{rows.map(([label,f])=><tr key={label}><th scope="row">{label}</th><td>{f(u)}</td><td>{f(r)}</td></tr>)}</tbody></table></div>
  {c.schedule.length>0&&<><h4 className="font-bold mt-4 mb-2">진행 중인 차량 개발 일정</h4>{c.schedule.map(s=><p key={s.id} className={'small '+(s.lost?'text-amber-300':'')}>{s.name} · 완료 {s.done}{s.lost?' · 시즌 안에 끝나지 않음':''}</p>)}</>}
 </Panel>;
}
