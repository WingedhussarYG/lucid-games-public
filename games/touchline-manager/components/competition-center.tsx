'use client';
import {managedCompetitionTeams,participatingCompetitions} from '@/lib/competition-access';
import {plannedCup} from '@/lib/extra-cup-rules';
import {useState} from 'react';
import {type Game,teamName} from '@/lib/game';
import {competitionTable,worldFixtures} from '@/lib/world';
import {isNationsLeague,nationsLeagueDescription} from '@/lib/nations-league';
import {domesticRule} from '@/lib/domestic-rules';
import {teamCompetitionStatus} from '@/lib/domestic-cups';
import {SeasonRecords} from './season-records';
import {CompetitionGovernance} from './competition-governance';
import {cupRule,ENTRY_NOTE} from '@/lib/cup-rules';
import identity from '@/lib/data/identity.json';
import {nationName,nationFlag} from '@/lib/career';
import {ruleFor} from '@/lib/competition-rules';
import {MatchControls} from './match-controls';
import type {MatchCommand} from '@/lib/match-clock';
const phaseName=(p?:string)=>({announced:'규정 확정 대기','pro-playoff':'준결승 진출 플레이오프','gold-playin':'대륙선수권 진출 플레이인','gold-prelim':'대륙선수권 최종 예선','entry-playin':'챔피언스컵 진출 플레이인','third-place':'3·4위전',promotion:'승강 플레이오프','qualification-wait':'예선 결과 대기','qual-groups':'지역 예선 조별리그','qual-1':'예선 1라운드','qual-2':'예선 2라운드','qual-3':'예선 3라운드','qual-playoff':'본선 진출 플레이오프','regional-playoff':'지역 플레이오프','intercontinental-playoff':'대륙간 플레이오프','qual-final':'대륙간 플레이오프 결승',league:'리그 페이즈',groups:'조별리그',round128:'128강',round64:'64강',round32:'32강',regular:'정규리그',split:'파이널 스플릿',round16:'16강',quarter:'8강',semi:'준결승',final:'결승','prom-pre':'승격 예선','prom-sf':'승격 준결승','prom-final':'승격 결승','promotion-bar':'승강 플레이오프','bar-league':'승강 미니리그',elimination:'파이널 1라운드',wildcard:'와일드카드',round1:'AFD 라운드 1',semifinal:'컨퍼런스 준결승','conference-final':'컨퍼런스 결승',cup:'AFD 컵'}[p||'']||p||'경기');
export function CompetitionCenter({g,act}:{g:Game;act?:(fn:(g:Game)=>Game,success?:string)=>void}){
 const [scope,setScope]=useState<'club'|'national'>(g.career?.clubJob===null?'national':'club');
 const [selected,setSelected]=useState(g.teams.find(t=>t.id===g.teamId)?.league||''),[allMatches,setAllMatches]=useState(false);
 const clubId=managedCompetitionTeams(g,'club')[0],nationalId=managedCompetitionTeams(g,'national')[0];
 const activeScope=scope==='national'&&!nationalId?'club':scope==='club'&&!clubId&&nationalId?'national':scope;
 const teamId=(activeScope==='national'?nationalId:clubId)||'';
 const own=participatingCompetitions(g,activeScope);
 const c=own.find(c=>c.id===selected)||own[0];
 const changeScope=(next:'club'|'national')=>{setScope(next);setSelected('');setAllMatches(false);};
 const controls=<div className="career-actions">{clubId&&<button className={activeScope==='club'?'primary':'secondary'} onClick={()=>changeScope('club')}>내 구단 참가 대회</button>}{nationalId&&<button className={activeScope==='national'?'primary':'secondary'} onClick={()=>changeScope('national')}>내 국가대표 참가 대회</button>}</div>;
 if(!c)return <>{controls}<p className="muted">현재 참가가 확정된 대회가 없습니다.</p></>;
 const r=ruleFor(c.id),domestic=domesticRule(c.id),cup=domestic||cupRule(c.qualification?.target||c.parent||c.id)||plannedCup(c.id)||(isNationsLeague(c.id)?nationsLeagueDescription(c.id,c.season):undefined),badge=(identity as Record<string,{src:string}>)[c.id];
 const rows=competitionTable(g,c.id),matches=(g.schedules[c.id]||[]).flat().sort((a,b)=>a.date!.localeCompare(b.date!)),mine=true;
 const show=allMatches||!mine?matches:matches.filter(f=>f.h===teamId||f.a===teamId),status=teamCompetitionStatus(g,c,teamId);
 const label=(id:string)=>id.startsWith('NT:')?nationFlag(id.slice(3))+' '+nationName(id.slice(3)):teamName(g.teams.find(t=>t.id===id));
 return <>{controls}
 <section className="panel career-section"><h2>{label(teamId)} · 참가 대회</h2><div className="competition-cards">{own.map(x=>{const s=teamCompetitionStatus(g,x,teamId),b=(identity as Record<string,{src:string}>)[x.id];return <button key={x.id} className={'competition-card '+(c.id===x.id?'selected':'')} onClick={()=>{setSelected(x.id);setAllMatches(false);}} aria-pressed={c.id===x.id}>{b&&<img src={b.src} alt=""/>}<strong>{x.name}</strong><span>{s.status} · {x.season}{x.end.slice(0,4)!==String(x.season)?'/'+x.end.slice(2,4):''}</span><span>{s.date?`${!s.first||s.first.hg===null?'첫 경기':'다음 경기'} ${s.date}`:s.first?`첫 경기 ${s.first.date}`:'일정 확인 중'}</span><span>{s.opponent?`${s.reference?'시즌 시작 상대':'상대'} ${s.opponent}`:s.date?'상대: 추첨·이전 라운드 결과 대기':s.first?`상대 ${label(s.first.h===teamId?s.first.a:s.first.h)}`:'대회 종료'}</span>{s.reference&&<small className="muted">커리어 대진은 이전 라운드 결과에 따라 변경</small>}</button>})}</div>{!own.length&&<p className="muted">현재 참가가 확정된 대회가 없습니다.</p>}</section>
 <label className="competition-picker">내 팀 참가 대회<select className="text-input competition-select" aria-label="대회 선택" value={c.id} onChange={e=>setSelected(e.target.value)}><optgroup label="내 팀 참가 대회">{own.map(x=><option key={x.id} value={x.id}>{x.name} · {x.season}</option>)}</optgroup></select></label>
 <section className="panel career-section"><div className="career-section-head"><h2>{badge&&<img className="competition-emblem" src={badge.src} alt={c.name+' 엠블럼'}/>} {c.name}</h2><span className="window-badge">{c.phase==='announced'?'규정 확정 대기':c.complete?'시즌 종료':phaseName(c.phase)}</span></div>
 <p>{cup?.note||(!domestic?r.note:'국내 컵 대회 · 승리 팀이 다음 라운드에 진출합니다.')}</p>{domestic?<p className="career-hint">첫 시즌 참가 자격은 게임 시작 명단·소속 리그를 적용합니다. 미수록 하부 예선과 일부 대회 형식은 축약합니다. 첫 시즌 대진은 게임 설정이며 이후 경기는 커리어 결과에 따라 결정됩니다.</p>:cup?c.phase!=='announced'&&<p className="career-hint">{ENTRY_NOTE}</p>:<p className="career-hint">이적 등록 기간 {r.windows.map(([a,b])=>`${a} ~ ${b}`).join(' / ')}</p>}
 {c.drawNote&&<p className="data-note">{c.drawNote}</p>}{mine&&<p className="competition-first">{status.date?`${!status.first||status.first.hg===null?'첫 경기':'다음 경기'}: ${status.date} · ${status.reference?'시즌 시작 상대 ':''}${status.opponent||'상대 추첨·이전 라운드 결과 대기'}`:status.status}{status.reference&&<small className="muted"> · 커리어에서는 이전 라운드 결과에 따라 변경</small>}</p>}
 {!['domestic-cup','announced'].includes(c.format)&&<div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>순위</th><th>팀</th><th>경기</th><th>승</th><th>무</th><th>패</th><th>득실</th><th>승점</th></tr></thead><tbody>{rows.map((row,i)=><tr className={row.team.id===teamId?'own-team':''} key={row.team.id}><td>{i+1}</td><td>{label(row.team.id)} {c.groups.length>0&&<small className="muted">{String.fromCharCode(65+c.groups.findIndex(x=>x.includes(row.team.id)))}조</small>}</td><td>{row.played}</td><td>{row.w}</td><td>{row.d}</td><td>{row.l}</td><td>{row.gf-row.ga}</td><td><b>{row.points}</b></td></tr>)}</tbody></table></div>}
 {!!c.promoted.length&&<p className="lime-text">승격: {c.promoted.map(label).join(', ')}</p>}{!!c.relegated.length&&<p>강등: {c.relegated.map(label).join(', ')}</p>}</section>
 <section className="panel career-section"><div className="career-section-head"><h2>대회 일정 · 대진</h2>{mine&&<button className="secondary" onClick={()=>setAllMatches(!allMatches)}>{allMatches?'내 팀 경기만':'전체 경기 보기'}</button>}</div>{show.map(f=><div className="international-fixture" key={f.id}><span>{f.date} · {phaseName(f.phase)}{f.scheduleSource&&<small className="muted"> · {f.scheduleSource==='real'?'시즌 시작 대진':'게임 대진'}</small>}</span><span>{label(f.h)} · {label(f.a)}</span><b>{f.hg===null?'예정':`${f.hg} : ${f.ag}${f.pens?` (PK ${f.pens[0]}:${f.pens[1]})`:''}`}</b></div>)}{!show.length&&<p className="muted">{c.phase==='announced'?'대회 규정·일정이 아직 정해지지 않았습니다.':'시작 예정 '+(status.date||c.start)+' · 상대는 추첨 또는 이전 라운드 종료 후 확정됩니다.'}</p>}</section>
 <CompetitionGovernance g={g} c={c} act={act}/><SeasonRecords g={g} competition={c.id} teamId={teamId}/></>;
}
export function WorldSchedule({g,run,busy}:{g:Game;run:(cmd:MatchCommand)=>void;busy:boolean}){const fixtures=worldFixtures(g).filter(f=>f.h===g.teamId||f.a===g.teamId);return <section className="panel career-section"><h2>내 구단 · 전체 대회 일정</h2><MatchControls g={g} run={run} disabled={busy}/><div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>날짜</th><th>대회</th><th>홈</th><th>결과</th><th>원정</th></tr></thead><tbody>{fixtures.map(f=><tr key={f.id}><td>{f.date}</td><td>{g.world!.competitions[f.competition!]?.name} · {phaseName(f.phase)}</td><td>{teamName(g.teams.find(t=>t.id===f.h))}</td><td>{f.hg===null?'예정':`${f.hg} : ${f.ag}${f.delegated?' · 수석코치 대행':''}`}</td><td>{teamName(g.teams.find(t=>t.id===f.a))}</td></tr>)}</tbody></table></div></section>;}
