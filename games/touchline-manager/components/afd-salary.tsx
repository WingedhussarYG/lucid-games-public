'use client';
import {type Game} from '@/lib/game';
import {salaryBudget,registerDP,USD_PER_EUR} from '@/lib/afd-budget';
export function AfdSalary({g,act}:{g:Game;act:(fn:(g:Game)=>Game)=>void}){
 if(g.teams.find(t=>t.id===g.teamId)?.league!=='usa.1')return null;const b=salaryBudget(g),usd=(n:number)=>'$'+Math.round(n).toLocaleString();return <section className="panel career-section"><h2>AFD 급여 예산 · 지정선수</h2><p className={b.valid?'lime-text':'red-text'}>{usd(b.total)} / {usd(b.cap)} · DP {b.designated.length}/3</p><p className="career-hint">2026 기준 급여 예산 $6,425,000 · 일반 선수 최대 반영액 $803,125. DP는 실제 급여 대신 연령별 예산액을 반영합니다. 게임 회계 환산은 €1 = ${USD_PER_EUR}로 고정합니다.</p><div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>선수</th><th>예산 반영액</th><th>지정선수</th></tr></thead><tbody>{b.charges.map(x=><tr key={x.p.id}><td>{x.p.name}</td><td>{usd(x.charge)}</td><td><button className="secondary" disabled={g.career?.mode==='owner'||!!g.match} onClick={()=>act(g=>registerDP(g,x.p.id,!x.dp))}>{x.dp?'DP 해제':'DP 등록'}</button></td></tr>)}</tbody></table></div><p className="data-note">초기 게임 급여는 예산에 맞게 조정합니다. GAM·TAM·U22 배정은 적용하지 않습니다.</p></section>;
}
