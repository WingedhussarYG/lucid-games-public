'use client';
// Backlog CM-07 / MK-03 (cash part): cash outlook for the club view. Each line is tagged 확정/가정/추정 so the user can
// see which numbers are signed and which are guesses; offers and unsigned deals are not in it.
import {LineChart} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/game';
import {cashOutlook,contractBurden,lastMonthCheck,KIND_LABEL,type OutlookKind} from '@/lib/cash-outlook';
import './cash-outlook.css';

const NOTE:Record<OutlookKind,string>={confirmed:'계약·일정으로 정해진 금액',conditional:'목표를 채워야 지급',reserved:'진행 중 제안이 묶어 둔 금액(서명하면 지출)',assumed:'계약이 아닌 현재 예산 설정 기준',estimated:'최근 장부 평균으로 추정'};
export function CashOutlook({g}:{g:Game}){
 const o=cashOutlook(g),burden=contractBurden(g),check=lastMonthCheck(g),agl=burden.some(b=>b.capLimit>0);
 return <section className="panel cash-outlook" aria-label="현금 전망">
  <div className="outlook-head"><h2><LineChart size={18}/> 현금 전망 · 12개월</h2><span className="muted small">{o.months[0]} → {o.months[11]}</span></div>
  {o.sandbox&&<p className="outlook-note">샌드박스 커리어는 운영 자본이 바뀌지 않습니다. 전망은 참고용입니다.</p>}
  <dl className="outlook-tiles">
   <div><dt>현재 운영 자본</dt><dd>{money(o.balance)}</dd></div>
   <div><dt>12개월 뒤 · 확정 항목만</dt><dd>{money(o.confirmedEnd[11])}</dd></div>
   {o.projectedEnd&&o.lowest!==null&&<><div><dt>12개월 뒤 · 추정 포함</dt><dd>{money(o.projectedEnd[11])}</dd></div>
   <div className={o.lowest<0?'warn':''}><dt>가장 낮은 월말 잔고(추정 포함)</dt><dd>{money(o.lowest)}</dd></div></>}
  </dl>
  <ul className="outlook-legend">{(['confirmed','reserved','assumed','estimated'] as OutlookKind[]).map(k=><li key={k}><span className={'kind kind-'+k}>{KIND_LABEL[k]}</span> <span>{NOTE[k]}</span></li>)}</ul>
  {!o.estimatedMonths&&<p className="outlook-note">아직 마감된 장부 월이 없어 기타 운영 수입·비용을 추정할 수 없습니다. 추정을 포함한 잔고는 한 달이 지나 장부가 마감되면 보여 줍니다.</p>}
  <div className="outlook-scroll"><table className="outlook-table"><thead><tr><th>항목</th><th>구분</th>{o.months.map(m=><th key={m}>{m.slice(2)}</th>)}<th>합계</th></tr></thead>
   <tbody>{o.lines.map(l=><tr key={l.id}><th scope="row">{l.label}</th><td><span className={'kind kind-'+l.kind}>{KIND_LABEL[l.kind]}</span></td>{l.months.map((v,i)=><td key={i} className={v<0?'neg':''}>{v?money(v):'—'}</td>)}<td className={l.total<0?'neg':''}>{money(l.total)}</td></tr>)}
    <tr className="outlook-sum"><th scope="row">월말 잔고 · 확정만</th><td/>{o.confirmedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>
    {o.projectedEnd&&<tr className="outlook-sum"><th scope="row">월말 잔고 · 추정 포함</th><td/>{o.projectedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{money(v)}</td>)}<td/></tr>}
   </tbody></table></div>
  <h3>3시즌 계약 부담</h3>
  <div className="outlook-scroll"><table className="outlook-table"><thead><tr><th>리그연도</th>{agl?<><th>계약 선수</th><th>선수 연봉(확정)</th><th>계약금·데드캡 상한 반영분</th><th>연봉 상한(규정 추정)</th><th>남는 상한 공간</th></>:<th>NIL 지원(가정)</th>}<th>직원 급여</th></tr></thead>
   <tbody>{burden.map(b=><tr key={b.season}><th scope="row">{b.season}</th>{agl?<><td>{b.players}</td><td>{money(b.salaries)}</td><td>{b.bonus?money(b.bonus):'—'}</td><td>{money(b.capLimit)}</td><td className={b.capLimit-b.salaries-b.bonus<0?'neg':''}>{money(b.capLimit-b.salaries-b.bonus)}</td></>:<td>{money(b.assumed)}</td>}<td>{b.staff?money(b.staff):'—'}</td></tr>)}</tbody></table></div>
  <p className="outlook-note">{agl?'리그연도는 3월 11일에 바뀌고, 그날 계약이 끝난 선수는 자유계약 선수가 됩니다. 다음 리그연도부터는 이미 계약한 선수만 셉니다. 연봉 상한은 매년 5% 오르는 규정으로 계산했고, 이월액은 이번 리그연도에만, 데드캡은 이번과 다음 리그연도에 넣었습니다. 직원 급여는 이번 시즌분만 넣었습니다.':'대학 팀은 선수 계약이 없어 NIL 지원 예산을 가정으로 보여 줍니다. 직원 급여는 이번 시즌분만 넣었습니다.'}</p>
  {check&&<><h3>예상과 장부 대사</h3><div className="outlook-scroll"><table className="outlook-table"><thead><tr><th>항목</th><th>기준 월</th><th>예상</th><th>장부 기록</th><th>차이</th></tr></thead><tbody>{check.rows.map(r=><tr key={r.id}><th scope="row">{r.label}</th><td>{r.month}</td><td>{money(r.expected)}</td><td>{money(r.actual)}</td><td className={Math.abs(r.actual-r.expected)>Math.max(1,r.expected*.05)?'warn-text':''}>{money(r.actual-r.expected)}</td></tr>)}</tbody></table></div></>}
 </section>;
}
