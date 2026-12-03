import {type Game,teamName} from '@/lib/game';
import {previousSeason,historicalTeamName} from '@/lib/season-history';
export function SeasonRecords({g,competition,teamId=g.teamId}:{g:Game;competition:string;teamId?:string}){
 const real=previousSeason(competition),archive=g.world?.archive.filter(a=>a.competition===competition)||[];
 return <section className="panel career-section"><h2>지난 시즌 기록</h2>{archive.slice(-6).reverse().map(a=><p key={a.year}>{a.year} · 커리어 기록 · 우승 {teamName(g.teams.find(t=>t.id===a.champion))}{a.ranking.includes(teamId)&&` · 내 팀 ${a.ranking.indexOf(teamId)+1}위`}</p>)}
 {real&&<><h3>{real.season} · <span>지난 시즌 기록</span></h3>{real.champion&&<p>우승: <strong>{historicalTeamName(g,real.champion)}</strong></p>}<div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>팀</th><th>성적</th><th>경기</th><th>승·무·패</th><th>득점·실점</th><th>승점</th></tr></thead><tbody>{real.rows.map((r,i)=><tr key={r.id+':'+i} className={r.id===teamId?'own-team':''}><td>{teamName(g.teams.find(t=>t.id===r.id))==='—'?r.name:teamName(g.teams.find(t=>t.id===r.id))}</td><td>{r.result||`${r.rank}위`}{r.group&&<small className="muted"> · {r.group}</small>}</td><td>{r.played??'—'}</td><td>{r.w!==undefined?`${r.w} · ${r.d} · ${r.l}`:'—'}</td><td>{r.gf!==undefined?`${r.gf} · ${r.ga}`:'—'}</td><td>{r.points??'—'}</td></tr>)}</tbody></table></div></>}
 {!real&&!archive.length&&<p className="muted">지난 시즌 자료가 없습니다.</p>}</section>;
}
