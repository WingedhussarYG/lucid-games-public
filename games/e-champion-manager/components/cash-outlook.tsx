'use client';
// Backlog CM-07 / MK-03: 12-month cash outlook (each line marked confirmed / reserved / conditional / assumed /
// estimated), the 3-season wage burden and last week's forecast-versus-record check.
import {useState} from 'react';
import {LineChart} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {cashOutlook,contractBurden,lastWeekCheck,KIND_LABEL} from '@/lib/cash-outlook';
import {compact,usd} from './game-ui';
import './work-home.css';

export function CashOutlook({game:s}:{game:GameState}){
 const [show,setShow]=useState(false);
 const o=cashOutlook(s),burden=contractBurden(s),check=lastWeekCheck(s);
 const total=(i:number)=>o.lines.reduce((a,l)=>a+l.months[i],0);
 return <section className="panel cash-outlook" aria-label="12개월 자금 전망" data-cash-outlook={o.lines.length}>
  <div className="panel-title"><h3><LineChart size={17}/> 12개월 자금 전망</h3><span className="tag">{o.start} 기준</span></div>
  {o.sandbox?<p className="work-note">샌드박스 커리어는 자금 제한이 없어 전망을 계산하지 않습니다.</p>:<>
  <div className="outlook-metrics">
   <div><span>현재 잔액</span><strong>{compact(o.cash)}</strong></div>
   <div><span>12개월 뒤 · 확정분과 예약만</span><strong className={o.confirmedEnd.at(-1)!<0?'negative':''}>{compact(o.confirmedEnd.at(-1)!)}</strong></div>
   <div><span>12개월 뒤 · 가정·추정 포함</span><strong className={o.projectedEnd.at(-1)!<0?'negative':''}>{compact(o.projectedEnd.at(-1)!)}</strong></div>
   <div><span>가장 낮은 달</span><strong className={o.lowest<0?'negative':''}>{compact(o.lowest)}</strong><span>{o.lowestMonth}</span></div>
  </div>
  <p className="work-note">확정: 서명된 계약. 예약: 답변 대기 제안. 조건부: 제안이 수락될 때만. 가정: 현재 구성이 그대로 갈 때. 추정: 최근 운영보고 {o.estimatedWeeks}주 평균과 리그 배분 규정.</p>
  <p className="work-note">계산하지 않음: {o.excluded.join(' · ')}</p>
  <button type="button" className="text-button" aria-expanded={show} onClick={()=>setShow(!show)}>{show?'월별 표 닫기':'월별 표 보기'}</button>
  {show&&<div className="outlook-table-wrap"><table className="outlook-table"><thead><tr><th>항목</th>{o.months.map(m=><th key={m}>{m.slice(2)}</th>)}<th>합계</th></tr></thead><tbody>
   {o.lines.map(l=><tr key={l.id}><td><span className={'outlook-kind '+l.kind}>{KIND_LABEL[l.kind]}</span><span>{l.label}</span></td>{l.months.map((v,i)=><td key={i} className={v<0?'negative':''}>{v?compact(Math.abs(v)):'–'}</td>)}<td className={l.total<0?'negative':'positive'}>{usd(l.total)}</td></tr>)}
   <tr className="total"><td>월 합계</td>{o.months.map((_,i)=><td key={i} className={total(i)<0?'negative':'positive'}>{compact(Math.abs(total(i)))}</td>)}<td/></tr>
   <tr className="total"><td>월말 예상 잔액</td>{o.projectedEnd.map((v,i)=><td key={i} className={v<0?'negative':''}>{compact(v)}</td>)}<td/></tr>
  </tbody></table></div>}
  <h4>시즌별 급여 부담(3시즌)</h4>
  <div className="outlook-table-wrap"><table className="outlook-table"><thead><tr><th>시즌</th><th>계약 선수</th><th>선수 급여 확정분</th><th>스태프 급여 확정분</th><th>계약일 미확인(가정)</th><th>제안 수락 시(조건부)</th></tr></thead><tbody>
   {burden.map(b=><tr key={b.season}><td>{b.season}</td><td>{b.players}</td><td>{usd(b.wages)}</td><td>{usd(b.staff)}</td><td>{usd(b.assumed)}</td><td>{usd(b.conditional)}</td></tr>)}
  </tbody></table></div>
  {check&&<><h4>지난주 예고와 실제 기록</h4><p className="work-note">{check.from} – {check.to}</p><div className="outlook-table-wrap"><table className="outlook-table"><thead><tr><th>항목</th><th>현재 계약 기준</th><th>운영보고 기록</th><th>차이</th></tr></thead><tbody>
   {check.rows.map(r=><tr key={r.id}><td>{r.label}</td><td>{usd(r.expected)}</td><td>{usd(r.actual)}</td><td className={r.gap?'negative':''}>{usd(r.gap)}</td></tr>)}
  </tbody></table></div><p className="work-note">차이는 그 주에 바뀐 계약(영입·방출·후원 변경) 때문입니다.</p></>}
  </>}
 </section>;
}
