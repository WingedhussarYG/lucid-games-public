'use client';
// Backlog CM-07 / MK-03: cash outlook for the finance view. Each line is tagged 확정/조건부/가정/추정 so the user can
// see which numbers are signed and which are guesses; offers and unsigned deals are not in it.
import {LineChart} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {cashOutlook,contractBurden,lastMonthCheck,KIND_LABEL,type OutlookKind} from '@/lib/cash-outlook';
import './cash-outlook.css';

const NOTE:Record<OutlookKind,string>={confirmed:'계약·일정으로 정해진 금액',conditional:'목표를 채워야 지급',assumed:'계약 기록이 없어 이번 시즌 말까지로 가정',estimated:'최근 장부 평균으로 추정',reserved:'수락 전 영입 제안의 예약액 · 전망 합계에는 넣지 않음'};
export function CashOutlook({g}:{g:Game}){
 const o=cashOutlook(g),burden=contractBurden(g),check=lastMonthCheck(g);
 return <section className="panel cash-outlook" aria-label="현금 전망">
  <div className="panel-head"><h2><LineChart size={17}/> 현금 전망 · 12개월</h2><span className="muted">{o.months[0]} → {o.months[11]}</span></div>
  {o.sandbox&&<p className="outlook-note">샌드박스 커리어는 잔고가 바뀌지 않습니다. 전망은 참고용입니다.</p>}
  <dl className="outlook-tiles">
   <div><dt>현재 잔고</dt><dd>{money(o.balance)}</dd></div>
   <div><dt>12개월 뒤 · 확정 항목만</dt><dd>{money(o.confirmedEnd[11])}</dd></div>
   {o.projectedEnd&&o.lowest!==null&&<><div><dt>12개월 뒤 · 추정 포함</dt><dd>{money(o.projectedEnd[11])}</dd></div>
   <div className={o.lowest<0?'warn':''}><dt>가장 낮은 월말 잔고(추정 포함)</dt><dd>{money(o.lowest)}</dd></div></>}
  </dl>
  <ul className="outlook-legend">{(Object.keys(KIND_LABEL) as OutlookKind[]).map(k=><li key={k}><span className={'kind kind-'+k}>{KIND_LABEL[k]}</span> <span>{NOTE[k]}</span></li>)}</ul>
  {!o.estimatedMonths&&<p className="outlook-note">아직 마감된 장부 월이 없어 기타 운영 수입·비용을 추정할 수 없습니다. 추정을 포함한 잔고는 한 달이 지나 장부가 마감되면 보여 줍니다.</p>}
  <div className="outlook-scroll"><table className="outlook-table"><thead><tr><th>항목</th><th>구분</th>{o.months.map(m=><th key={m}>{m.slice(2)}</th>)}<th>합계</th></tr></thead>
   <tbody>{o.lines.map(l=><tr key={l.id}><th scope="row">{l.label}</th><td><span className={'kind kind-'+l.kind}>{KIND_LABEL[l.kind]}</span></td>{l.months.map((v,i)=><td key={i} className={v<0?'neg':''}>{v?money(v):'—'}</td>)}<td className={l.total<0?'neg':''}>{money(l.total)}</td></tr>)}
    <tr className="outlook-sum"><th scope="row">월말 잔고 · 확정만</th><td/>{o.confirmedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>
    {o.projectedEnd&&<tr className="outlook-sum"><th scope="row">월말 잔고 · 추정 포함</th><td/>{o.projectedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>}
   </tbody></table></div>
  <h3>3시즌 계약 부담</h3>
  <div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>시즌</th><th>계약 선수</th><th>선수 급여(확정)</th><th>선수 급여(가정)</th><th>직원 급여</th><th>이적료 지급</th></tr></thead>
   <tbody>{burden.map(b=><tr key={b.season}><th scope="row">{b.season}</th><td>{b.players}</td><td>{money(b.wages)}</td><td>{b.assumed?money(b.assumed):'—'}</td><td>{b.staff?money(b.staff):'—'}</td><td>{b.payments?money(b.payments):'—'}</td></tr>)}</tbody></table></div>
  <p className="outlook-note">스폰서 수입과 직원 급여는 매달 1일에 정산됩니다. 다음 시즌부터는 계약 기록이 있는 선수만 셉니다. 직원 급여는 이번 시즌분만 넣었습니다.</p>
  {check&&<><h3>예상과 장부 대사</h3><div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>항목</th><th>기준 월</th><th>예상</th><th>장부 기록</th><th>차이</th></tr></thead><tbody>{check.rows.map(r=><tr key={r.id}><th scope="row">{r.label}</th><td>{r.month}</td><td>{money(r.expected)}</td><td>{money(r.actual)}</td><td className={Math.abs(r.actual-r.expected)>Math.max(1,r.expected*.05)?'warn-text':''}>{money(r.actual-r.expected)}</td></tr>)}</tbody></table></div></>}
 </section>;
}
