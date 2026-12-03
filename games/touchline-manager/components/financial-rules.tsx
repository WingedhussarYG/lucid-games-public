'use client';
import {type Game,money} from '@/lib/game';
import {fairplayReport} from '@/lib/financial-fairplay';
import {settleFinance} from '@/lib/transfers';
export function FinancialRules({g,act}:{g:Game;act:(fn:(g:Game)=>Game,success?:string)=>void}){
 const r=fairplayReport(g);
 return <section className="panel career-section">
  <h2>{r.policy.title}</h2>
  <p>{r.sandbox?'샌드박스 · 위반 규모만 표시 / 영입 제약 없음':r.monitored?'대륙 대회 참가 · 소속 협회 재정 심사 적용':'대륙 대회 참가 대비 모니터링 · 현재 강제 제한 없음'}</p>
  <div className="player-data">
   {r.european&&<div><span>예상 선수단 비용 비율</span><b className={!r.costExempt&&r.ratio>.7?'red-text':'lime-text'}>{(r.ratio*100).toFixed(1)}% / 70%</b></div>}
   <div><span>연간 임금</span><b>{money(r.annualWages)}</b></div>
   <div><span>연간 계약 비용 상각</span><b>{money(r.amortisation)}</b></div>
   <div><span>연간 운영 수익 예상</span><b>{money(r.revenue)}</b></div>
   {r.european&&<><div><span>선수 매각 손익 · 3년 평균</span><b>{money(r.disposalAverage)}</b></div><div><span>3년 누적 손실 / 허용</span><b>{money(r.loss)} / {money(r.allowedLoss)}</b></div></>}
   <div><span>자본 출자 · 수익에서 제외</span><b>{money(r.contribution)}</b></div>
   <div><span>연체 지급금</span><b>{money(r.overdue)}</b></div>
  </div>
  {r.policy.requirements.map(text=><p key={text}>{text}</p>)}
  {r.violations.map(x=><p className="red-text" key={x}>{x}</p>)}
  {!r.violations.length&&<p className="lime-text">현재 계산상 위반 없음</p>}
  {r.policy.deadline&&<p>최근 정산 기한: {r.debt.settlement} · 심사 대상 연체금: {money(r.debt.assessable)}</p>}
  {r.european&&<p>{r.costExempt?'임금 3천만 유로 미만 기준에 따른 비용 비율 면제 추정. ':''}{r.stabilityExempt?'임금 5백만 유로 미만 기준에 따른 손익 심사 면제 추정. ':''}</p>}
  {r.blocked&&!r.sandbox&&<p>개선 전까지 재정 부담을 늘리는 영입·재계약을 제한합니다.</p>}
  <button className="secondary" disabled={!!g.match||!!g.career?.national?.match} onClick={()=>act(settleFinance,'지급 가능한 예정·연체 채무를 정산했습니다.')}>지급 채무 정산</button>
  <details><summary>계산 내역과 적용 범위</summary>
   <p>규정 확인: 2026-10-07 · {r.policy.edition}</p>
   {r.european?<><p>선수단 비용 = 연간 임금 + 이적료·계약금·중개 비용 상각 + 별도 중개 비용. 분할 납부 여부와 관계없이 계약 전체 비용을 계약 기간(최대 5년)에 배분합니다. 선수 매각은 잔여 장부가를 차감한 손익으로 계산합니다.</p><p>기본 손실 허용액은 3년 500만 유로이며, 게임상 자본 출자로 충당한 범위에서 6천만 유로까지 늘어납니다. 출자금은 선수단 비용 비율의 운영 수익에 포함하지 않습니다.</p></>:<p>소속 협회의 재무 보고·예산·채무 기준을 적용합니다. EUFC의 70% 비용 한도와 3년 손실 한도는 적용하지 않습니다.</p>}
   <p>게임 재무 기간: {r.a.since}부터. 최초 운영 수익·운영비는 구단 임금 규모로 설정한 게임 예산입니다. 이후 임금·상각·경기 수익·매각·출자는 커리어에서 기록합니다. 과거 결산 없는 첫 시즌의 면제는 추정치입니다.</p>
   <p>재무 보고와 예산은 게임 장부로 자동 작성합니다. 영입 제한은 게임용 조치이며, 외부 감사·세무 채무·협회 채무·법적 분쟁 심사는 별도로 재현하지 않습니다.</p>
   <p>예산 전망은 현재 수익·임금·운영비가 유지된다는 가정입니다. 적자 전망 자체는 영입 금지 사유가 아닙니다.</p>
   <div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>연도</th><th>운영 수익</th><th>임금</th><th>운영 비용</th><th>예상 운영 손익</th></tr></thead><tbody>{r.forecast.map(p=><tr key={p.year}><td>{p.year}</td><td>{money(p.revenue)}</td><td>{money(p.wages)}</td><td>{money(p.other)}</td><td>{money(p.net)}</td></tr>)}</tbody></table></div>
   
  </details>
  <div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>연도</th><th>운영 수익</th><th>임금</th><th>상각</th><th>운영 비용</th><th>매각 손익</th><th>출자</th></tr></thead><tbody>{r.periods.map(p=><tr key={p.year}><td>{p.year}</td><td>{money(p.revenue)}</td><td>{money(p.wages)}</td><td>{money(p.amortisation)}</td><td>{money(p.other+p.agents)}</td><td>{money(p.disposals)}</td><td>{money(p.contributions)}</td></tr>)}</tbody></table></div>
 </section>;
}
