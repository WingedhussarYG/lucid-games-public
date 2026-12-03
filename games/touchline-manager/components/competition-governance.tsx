'use client';
import {useState} from 'react';
import {type Game,teamName} from '@/lib/game';
import type {Competition} from '@/lib/world-types';
import {cupRule} from '@/lib/cup-rules';
import {associationRanking,licenseReview} from '@/lib/competition-policy';
import {autoTournamentList,needsTournamentList,submitTournamentList,tournamentList,tournamentTarget,tournamentWindow,trainingEligibility} from '@/lib/tournament-registration';
type Act=(fn:(g:Game)=>Game,success?:string)=>void;
export function CompetitionGovernance({g,c,act}:{g:Game;c:Competition;act?:Act}){
 const rule=cupRule(tournamentTarget(c));if(!rule)return null;
 const q=c.qualification,review=licenseReview(g,g.teamId),through=c.season-(rule.conf==='EUFC'?2:1),ranking=associationRanking(g,rule.conf,through),audits=g.world?.policy?.audits.filter(a=>a.competition===tournamentTarget(c)&&a.season===c.season&&!a.eligible)||[];
 const name=(id:string)=>teamName(g.teams.find(t=>t.id===id));
 return <>
 <section className="panel career-section"><h2>참가 자격 · 예선 · 추첨</h2>
 {q?<><p>{c.start} ~ {c.end} · {c.category==='club'?`${q.rounds}개 예선 라운드 · 홈/원정 2차전`:'지역 조별 예선·플레이오프'} · {c.complete?'본선 진출 확정':'진행 중'}</p><p>{q.regions?q.regions.map(r=>`${r.conf} ${r.slots}장`).join(' · '):`본선 직행 ${q.direct.length}팀 + 예선 통과 ${q.slots}팀`}</p>{!!q.qualified?.length&&<p className="lime-text">본선 진출: {q.qualified.map(name).join(', ')}</p>}{!!Object.keys(c.entrants||{}).length&&<details><summary>상위 시드의 후속 라운드 참가</summary>{Object.entries(c.entrants!).map(([round,ids])=><p key={round}>{Number(round)+1}라운드: {ids.map(name).join(', ')}</p>)}</details>}</>:<p>{c.phase==='qualification-wait'?`${c.start} 본선 시작 예정 · 예선 종료 후 대진 확정`:'첫 시즌의 확정 참가 명단과 대진을 유지하며, 후속 시즌은 커리어 성적으로 진출팀을 결정합니다.'}</p>}
 <p className="career-hint">예선은 수록된 구단·국가를 대상으로 전 일정을 진행합니다. 협회별 세부 경로·면제 규정은 게임용 진입 라운드와 지역별 출전권으로 조정합니다. 예선 추첨은 계수 시드와 동일 협회 회피를 적용합니다.</p>
 {c.drawNote&&<p role="status">추첨 조정: {c.drawNote}</p>}
 {!rule.national&&rule.conf!=='WORLD'&&<><p>내 구단 자격 점검: {review.eligible?'통과':review.reasons.join(' · ')}. 시즌 배정 시 소속 대륙 협회의 연체금 기준과 계약 선수 수를 심사합니다. 공통 소유·이사회 제휴 구단도 참가 자격을 갖추면 같은 EUFC 대회에 함께 출전할 수 있습니다.</p>{!!audits.length&&<details><summary>참가 제외·차순위 승계 내역 ({audits.length})</summary>{audits.map((a,i)=><p key={i}>{name(a.team)}: {a.reasons.map(reason=>reason==='같은 대회의 공통 이사회 구단 중복'?'공통 이사회 제한에 따른 과거 제외 (현재 규칙에서는 해제)':reason).join(' · ')}</p>)}</details>}<details><summary>협회 계수와 출전권 순위 · {through-4}–{through}</summary><p className="career-hint">최근 5시즌 승점·보너스를 협회 참가 구단 수로 나눕니다. EUFC 출전권에는 2년 시차를 적용합니다. {g.world?.policy?.since||g.day}부터 확보한 커리어 성적만 계산하며, 자료가 없는 동률 협회는 초기 배정 순서를 사용합니다. 커리어 이전 계수는 포함하지 않습니다.</p><div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>순위</th><th>협회</th>{Array.from({length:5},(_,i)=><th key={i}>{through-4+i}</th>)}<th>합계</th></tr></thead><tbody>{ranking.map((a,i)=><tr key={a.association}><td>{i+1}</td><td>{g.leagues.find(l=>l.id===a.association+'.1')?.country||a.association.toUpperCase()}</td>{Array.from({length:5},(_,i)=><td key={i}>{a.seasons[String(through-4+i)]?.toFixed(3)??'—'}</td>)}<td>{a.total.toFixed(3)}</td></tr>)}</tbody></table></div></details></>}
 </section>
 {needsTournamentList(c)&&c.teams.includes(g.teamId)&&<TournamentRegistration key={c.id+c.season+g.teamId+tournamentWindow(g,c).period} g={g} c={c} act={act}/>}
 </>;
}
export function TournamentRegistration({g,c,act}:{g:Game;c:Competition;act?:Act}){
 const saved=tournamentList(g,c),[a,setA]=useState(saved.listA),[b,setB]=useState(saved.listB),window=tournamentWindow(g,c),eufc=tournamentTarget(c).startsWith('eufc.'),owner=g.career?.mode==='owner',locked=!!g.match||!!g.career?.national?.match||owner||!act;
 const roster=g.players.filter(p=>p.teamId===g.teamId).sort((x,y)=>x.pos.localeCompare(y.pos)||y.rating-x.rating),pick=(id:string,list:string)=>{setA(old=>list==='A'?[...old.filter(x=>x!==id),id]:old.filter(x=>x!==id));setB(old=>list==='B'?[...old.filter(x=>x!==id),id]:old.filter(x=>x!==id));};
 return <section className="panel career-section"><h2>대회별 선수 등록</h2><p>{window.label} · 마감 {window.deadline} · A {a.length}/{eufc?25:30}명{eufc?` · B ${b.length}명`:''}</p>
 {eufc?<p className="career-hint">A: 일반 17명 + 협회 양성 4명 + 구단 양성 4명. 부족한 양성 자리는 비워 둡니다. B: 해당 시즌 연령 기준 + 이 구단의 관측 재적 2년. 과거 양성 이력이 없는 선수는 국적을 협회 양성 추정에 사용하며, 구단 양성은 커리어에서 15~21세 재적 3년을 관측한 경우만 인정합니다.</p>:<p className="career-hint">이 대회는 게임 공통 A명단 30명과 단계별 등록 마감을 적용합니다.</p>}
 {c.qualification&&<p>일반 등록 {window.normalDeadline}까지 · 이후 첫 경기 전날까지 추가 등록 누적 2명.</p>}{window.period==='knockout'&&<p>이번 단계 추가 등록 누적 최대 {window.limit}명 · 이미 추가한 선수 {saved.additions.length}명.</p>}
 {owner&&<p>선수 명단은 감독이 관리합니다.</p>}
 <div className="career-actions"><button className="secondary" disabled={locked||g.day>window.deadline} onClick={()=>{const list=autoTournamentList(g,c);setA(list.listA);setB(list.listB);}}>자동 명단 제안</button><button className="primary" disabled={locked} onClick={()=>act?.(game=>submitTournamentList(game,c.id,a,b),'대회 선수 명단을 저장했습니다.')}>등록 명단 저장</button></div>
 <div className="rules-table-wrap"><table className="rules-table"><thead><tr><th>선수</th><th>포지션</th><th>양성 판정</th><th>명단</th></tr></thead><tbody>{roster.map(p=>{const e=trainingEligibility(g,p,c);return <tr key={p.id}><td>{p.name}</td><td>{p.pos}</td><td>{e.club?'구단 양성':e.estimated?'협회 양성 (추정)':'일반'}{e.b?' · B 자격':''}</td><td><select aria-label={p.name+' 대회 등록'} className="text-input" disabled={locked} value={a.includes(p.id)?'A':b.includes(p.id)?'B':''} onChange={event=>pick(p.id,event.target.value)}><option value="">미등록</option><option value="A">A명단</option>{eufc&&e.b&&<option value="B">B명단</option>}</select></td></tr>;})}</tbody></table></div>
 </section>;
}
