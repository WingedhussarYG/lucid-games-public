'use client';
// Backlog CM-07 / MK-03 (baseball): cash outlook for the club management view. Each line is tagged 확정/가정/추정 so
// the user can see which numbers are signed and which are guesses; offers and unsigned deals are not in it.
import {LineChart} from 'lucide-react';
import type {Game} from '@/lib/game';
import {money} from '@/lib/rules';
import {useLanguage} from './language-provider';
import {cashOutlook,contractBurden,lastMonthCheck,dealChecks,KIND_LABEL,type OutlookKind} from '@/lib/cash-outlook';
import './cash-outlook.css';

const NOTE:Record<OutlookKind,string>={reserved:'예약액',confirmed:'계약·일정으로 정해진 금액',conditional:'합의했지만 서명 전이라 서명해야 생기는 금액',assumed:'보장이 없거나 현재 계획이 이어진다고 가정',estimated:'최근 장부 평균·현재 연봉 총액으로 추정'};
const SHOWN:OutlookKind[]=['reserved','confirmed','conditional','assumed','estimated'];
export function CashOutlook({g}:{g:Game}){
 const words=({ko:['예약액','사용 가능','답변 대기 · 역제안','서명 전 사용 한도만 차감'],en:['Reserved','Available','Pending bids and counters','Reduces spending room only until signing'],ja:['予約額','利用可能','回答待ち・再提案','署名前は利用可能額のみ減少'],zh:['预留金额','可用余额','待回复及还价','签约前只扣减可用额度'],fr:['Réservé','Disponible','Offres et contre-offres','Seul le budget disponible baisse avant signature'],de:['Reserviert','Verfügbar','Offene Angebote und Gegenangebote','Vor Vertragsabschluss sinkt nur der Spielraum'],es:['Reservado','Disponible','Ofertas y contraofertas','Solo reduce el disponible hasta la firma']} as Record<string,string[]>)[useLanguage().slice(0,2)]!;
 const o=cashOutlook(g);if(!o)return null;
 const held=o.held,deals=dealChecks(g),burden=contractBurden(g),check=lastMonthCheck(g),tax=burden.some(b=>b.tax!==null);
 return <section className="cash-outlook" aria-label="현금 전망">
  <div className="outlook-head"><h2><LineChart size={17}/> 현금 전망 · 12개월</h2><span className="outlook-sub">{o.months[0]} → {o.months[11]}</span></div>
  {o.sandbox&&<p className="outlook-note">샌드박스 커리어는 잔고가 바뀌지 않습니다. 전망은 참고용입니다.</p>}
  <dl className="outlook-tiles">
   <div><dt>현재 잔고</dt><dd>{money(o.balance)}</dd></div>
   {held>0&&<><div><dt>{words[0]}</dt><dd>{money(held)}</dd></div><div><dt>{words[1]}</dt><dd>{money(o.available)}</dd></div></>}
   {o.lines.some(l=>l.kind==='conditional')&&<div><dt>12개월 뒤 · 합의분 서명 시</dt><dd>{money(o.conditionalEnd[11])}</dd></div>}
   <div><dt>12개월 뒤 · 확정 항목만</dt><dd>{money(o.confirmedEnd[11])}</dd></div>
   {o.projectedEnd&&o.lowest!==null&&<><div><dt>12개월 뒤 · 추정 포함</dt><dd>{money(o.projectedEnd[11])}</dd></div>
   <div className={o.lowest<0?'warn':''}><dt>가장 낮은 월말 잔고(추정 포함)</dt><dd>{money(o.lowest)}</dd></div></>}
  </dl>
  <ul className="outlook-legend">{SHOWN.map(k=><li key={k}><span className={'kind kind-'+k}>{k==='reserved'?words[0]:KIND_LABEL[k]}</span> <span>{k==='reserved'?words[3]:NOTE[k]}</span></li>)}</ul>
  {!o.estimatedMonths&&<p className="outlook-note">아직 마감된 장부 월이 없어 기타 운영 수입·비용을 추정할 수 없습니다. 추정을 포함한 잔고는 한 달이 지나 장부가 마감되면 보여 줍니다.</p>}
  <div className="outlook-scroll"><table className="outlook-table"><thead><tr><th>항목</th><th>구분</th>{o.months.map(m=><th key={m}>{m.slice(2)}</th>)}<th>합계</th></tr></thead>
   <tbody>{o.lines.map(l=><tr key={l.id}><th scope="row">{l.kind==='reserved'?words[2]:l.label}</th><td><span className={'kind kind-'+l.kind}>{l.kind==='reserved'?words[0]:KIND_LABEL[l.kind]}</span></td>{l.months.map((v,i)=><td key={i} className={v<0?'neg':''}>{v?money(Math.abs(v)):'—'}</td>)}<td className={l.total<0?'neg':''}>{money(Math.abs(l.total))}</td></tr>)}
    <tr className="outlook-sum"><th scope="row">월말 잔고 · 확정만</th><td/>{o.confirmedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{v<0?'−':''}{money(Math.abs(v))}</td>)}<td/></tr>
    {o.projectedEnd&&<tr className="outlook-sum"><th scope="row">월말 잔고 · 추정 포함</th><td/>{o.projectedEnd.map((v,i)=><td key={i} className={v<0?'neg':''}>{v<0?'−':''}{money(Math.abs(v))}</td>)}<td/></tr>}
   </tbody></table></div>
  <p className="outlook-note">빨간 숫자는 지출입니다. 스폰서 수입·직원 급여·선수 연봉은 매달 1일에 정산되고, 계약은 다음 시즌 개막 때 끝납니다.</p>
  <h3>3시즌 계약 부담</h3>
  <div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>시즌</th><th>계약 선수</th><th>보장 연봉(확정)</th><th>보장 없는 연봉(가정)</th><th>직원 급여</th>{tax&&<th>경쟁균형세(추정)</th>}</tr></thead>
   <tbody>{burden.map(b=><tr key={b.season}><th scope="row">{b.season}</th><td>{b.players}</td><td>{money(b.wages)}</td><td>{b.assumed?money(b.assumed):'—'}</td><td>{b.staff?money(b.staff):'—'}</td>{tax&&<td>{b.tax?money(b.tax):'—'}</td>}</tr>)}</tbody></table></div>
  <p className="outlook-note">이번 시즌은 아직 정산되지 않은 달만 셉니다. 다음 시즌부터는 그 시즌까지 계약이 남은 선수만 셉니다. 직원 급여는 이번 시즌분만 넣었습니다.</p>
  {deals.length>0&&<><h3>실행한 계약 · 예고와 실제</h3><div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>계약</th><th>날짜</th><th>예고한 지출</th><th>실제 잔고 변화</th><th>연봉 변화</th></tr></thead><tbody>{deals.map(d=><tr key={d.id}><th scope="row">{d.label}</th><td>{d.day}</td><td>{money(d.expected)}</td><td className={d.actual!==d.expected?'warn-text':''}>{money(d.actual)}</td><td>{money(d.salary)}</td></tr>)}</tbody></table></div><p className="outlook-note">서명할 때 예고한 금액과 실제로 잔고에서 빠진 금액입니다. 연봉은 이후 매달 1일에 정산됩니다.</p></>}
  {check&&<><h3>예상과 장부 대사</h3><div className="outlook-scroll"><table className="outlook-table burden"><thead><tr><th>항목</th><th>기준 월</th><th>예상</th><th>장부 기록</th><th>차이</th></tr></thead><tbody>{check.rows.map(r=><tr key={r.id}><th scope="row">{r.label}</th><td>{r.month}</td><td>{money(r.expected)}</td><td>{money(r.actual)}</td><td className={Math.abs(r.actual-r.expected)>Math.max(1,r.expected*.05)?'warn-text':''}>{r.actual<r.expected?'−':''}{money(Math.abs(r.actual-r.expected))}</td></tr>)}</tbody></table></div></>}
 </section>;
}
