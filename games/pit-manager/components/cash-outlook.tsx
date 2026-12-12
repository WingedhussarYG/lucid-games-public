'use client';
// Backlog CM-07 / MK-03: cash outlook for the finance view. Each line is tagged 확정/조건부/가정/추정 so the user can
// see which numbers are signed and which are guesses; offers and unsigned deals are not in it.
import {LineChart} from 'lucide-react';
import type {Game} from '@/lib/types';
import {money} from '@/lib/common';
import {Panel} from './pit-ui';
import {cashOutlook,contractBurden,lastMonthCheck,offerReconciliation,KIND_LABEL,type OutlookKind} from '@/lib/cash-outlook';
import {offerTargetName} from '@/lib/driver-market';
import './cash-outlook.css';

const NOTE:Record<OutlookKind,string>={confirmed:'계약·일정으로 정해진 금액',conditional:'목표를 채우거나 계약이 서명돼야 지급',reserved:'진행 중인 계약 제안이 서명 때 가져갈 금액 · 확정 잔고와 따로 표시',assumed:'아직 시작하지 않은 시즌의 비용을 현재 인원으로 가정',estimated:'최근 장부 평균으로 추정'};
export function CashOutlook({g}:{g:Game}){
 const o=cashOutlook(g),burden=contractBurden(g),check=lastMonthCheck(g),signed=offerReconciliation(g);
 return <Panel className="cash-outlook"><section aria-label="현금 전망">
  <div className="row justify-between"><h3 className="panel-title outlook-title"><LineChart size={17}/> 현금 전망 · 12개월</h3><span className="small muted">{o.months[0]} → {o.months[11]}</span></div>
  {o.sandbox&&<p className="outlook-note">샌드박스 커리어는 잔고가 바뀌지 않습니다. 전망은 참고용입니다.</p>}
  <dl className="outlook-tiles">
   <div><dt>현재 운영 자본</dt><dd>{money(o.balance)}</dd></div>
   <div><dt>12개월 뒤 · 확정 항목만</dt><dd>{money(o.confirmedEnd[11])}</dd></div>
   {o.reservedEnd&&<div><dt>제안 예약 반영 잔고</dt><dd>{money(o.reservedEnd[11])}</dd></div>}
   {o.projectedEnd&&o.lowest!==null&&<><div><dt>12개월 뒤 · 추정 포함</dt><dd>{money(o.projectedEnd[11])}</dd></div>
   <div className={o.lowest<0?'warn':''}><dt>가장 낮은 월말 잔고(추정 포함)</dt><dd>{money(o.lowest)}</dd></div></>}
  </dl>
  <ul className="outlook-legend">{(Object.keys(KIND_LABEL) as OutlookKind[]).map(k=><li key={k}><span className={'kind kind-'+k}>{KIND_LABEL[k]}</span> <span>{NOTE[k]}</span></li>)}</ul>
  {!o.estimatedMonths&&<p className="outlook-note">아직 마감된 장부 월이 없어 기타 수입·비용을 추정할 수 없습니다. 추정을 포함한 잔고는 한 달이 지나 장부가 마감되면 보여 줍니다.</p>}
  <div className="outlook-scroll"><table className="outlook-table"><thead><tr><th>항목</th><th>구분</th>{o.months.map(m=><th key={m}>{m.slice(2)}</th>)}<th>합계</th></tr></thead>
   <tbody>{o.lines.map(l=><tr key={l.id}><th scope="row">{l.label}</th><td><span className={'kind kind-'+l.kind}>{KIND_LABEL[l.kind]}</span></td>{l.months.map((v,i)=><td key={i} className={v<0?'neg':''}>{v?money(v):'—'}</td>)}<td className={l.total<0?'neg':''}>{money(l.total)}</td></tr>)}
    <tr className="outlook-sum"><th scope="row">월말 잔고 · 확정만</th><td/>{o.confirmedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>
    {o.reservedEnd&&<tr className="outlook-sum"><th scope="row">월말 잔고 · 확정 + 예약</th><td/>{o.reservedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>}
    {o.projectedEnd&&<tr className="outlook-sum"><th scope="row">월말 잔고 · 추정 포함</th><td/>{o.projectedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>}
   </tbody></table></div>
  <h3>3시즌 계약 부담</h3>
  <div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>시즌</th><th>계약 드라이버</th><th>드라이버 급여(확정)</th><th>진행 중 제안 급여(조건부)</th><th>직원 급여(가정)</th><th>연구진·공장(가정)</th><th>제휴 운영비(확정)</th><th>모기업 스폰서 분할금(확정)</th></tr></thead>
   <tbody>{burden.map(b=><tr key={b.season}><th scope="row">{b.season}</th><td>{b.drivers}</td><td>{money(b.driverWages)}</td><td>{b.conditionalWages?money(b.conditionalWages):'—'}</td><td>{b.staff?money(b.staff):'—'}</td><td>{money(b.research)}</td><td>{b.partnerships?money(b.partnerships):'—'}</td><td>{b.parentIncome?money(b.parentIncome):'—'}</td></tr>)}</tbody></table></div>
  <p className="outlook-note">드라이버 급여는 매주 월요일, 스폰서 수입과 직원 급여는 매달 1일에 정산됩니다. 다음 시즌 드라이버는 계약 또는 합의된 차기 계약이 있는 경우만 셉니다. 연구진·공장 비용은 비용 상한에 닿으면 멈춥니다.</p>
  {signed.length>0&&<><h3>계약 서명 대사</h3><div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>계약</th><th>서명일</th><th>예약액(예고)</th><th>실제 지급</th><th>차이</th></tr></thead><tbody>{signed.map(r=><tr key={r.id}><th scope="row">{offerTargetName(g,r.target)}</th><td>{r.day}</td><td>{money(r.expected)}</td><td>{money(r.actual)}</td><td className={Math.abs(r.actual-r.expected)>Math.max(1,r.expected*.02)?'warn-text':''}>{money(r.actual-r.expected)}</td></tr>)}</tbody></table></div></>}
  {check&&<><h3>예상과 장부 대사</h3><div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>항목</th><th>기준 월</th><th>예상</th><th>장부 기록</th><th>차이</th></tr></thead><tbody>{check.rows.map(r=><tr key={r.id}><th scope="row">{r.label}</th><td>{r.month}</td><td>{money(r.expected)}</td><td>{money(r.actual)}</td><td className={Math.abs(r.actual-r.expected)>Math.max(1,r.expected*.05)?'warn-text':''}>{money(r.actual-r.expected)}</td></tr>)}</tbody></table></div></>}
 </section></Panel>;
}
