'use client';
// FB-06: what the match recorded (observations) and, kept apart, what may explain it (estimates, with their counts).
import {ClipboardList} from 'lucide-react';
import type {Game,Match} from '@/lib/game';
import {teamName} from '@/lib/game';
import {buildMatchReview,ZONE_LABEL,ROUTE_LABEL,type MatchReview,type CauseId,type ReviewSide} from '@/lib/match-review';
import './match-review.css';

const LINE:Record<string,string>={deep:'낮게',standard:'보통',high:'높게'},TRANSITION:Record<string,string>={hold:'대형 유지',counter:'빠른 역습',counterpress:'즉시 재압박'};
const ANSWER:Record<string,string>={passing:'패스 방식',line:'수비 라인',transition:'공수 전환'};
const OBSERVED:Record<CauseId,(v:number[])=>string>={
 'own-half-losses':v=>`자기 진영 볼 상실 ${v[0]}회 중 ${v[1]}회가 상대 슈팅으로 이어짐`,
 'line-exposed':v=>`높은 수비선을 상대로 역습 슈팅 ${v[0]}회 허용, 그중 ${v[1]}골`,
 'press-paid':v=>`상대 진영 볼 탈취 ${v[0]}회, 탈취 직후 슈팅 ${v[1]}회, 그중 ${v[2]}골`,
 'press-beaten':v=>`강한 압박에도 상대 진영 볼 탈취 ${v[0]}회, 상대 패스 성공률 ${v[1]}%`,
 'duels-lost':v=>`드리블 돌파 ${v[0]}회 시도, 성공률 ${v[1]}%`,
 'passing-under-pressure':v=>`강한 압박을 상대로 패스 성공률 ${v[0]}%`,
 'keeper-stood-out':v=>`상대 골키퍼 선방 ${v[0]}회 (유효 슈팅 ${v[1]}회)`,
 'finishing-low':v=>`슈팅 ${v[0]}회, 유효 슈팅 ${v[1]}회, 득점 ${v[2]}`,
};
const ESTIMATE:Record<CauseId,string>={
 'own-half-losses':'자기 진영에서 압박을 풀지 못한 것으로 보입니다. 패스 방식이나 후방 선수 역할을 점검해 볼 수 있습니다.',
 'line-exposed':'높은 수비선 뒤 공간이 역습에 노출된 것으로 보입니다.',
 'press-paid':'전방 압박이 상대 진영 탈취와 슈팅으로 이어진 것으로 보입니다.',
 'press-beaten':'압박을 걸었지만 상대가 패스로 빠져나간 것으로 보입니다. 체력 소모만 컸을 수 있습니다.',
 'duels-lost':'1대1 돌파가 상대 수비에 자주 막힌 것으로 보입니다.',
 'passing-under-pressure':'상대의 강한 압박 아래 패스가 자주 끊긴 것으로 보입니다.',
 'keeper-stood-out':'상대 골키퍼의 선방이 득점을 막은 것으로 보입니다.',
 'finishing-low':'슈팅은 많았지만 좋은 위치에서 나온 슈팅이 적었던 것으로 보입니다.',
};
const pct=(a:number,b:number)=>b?Math.round(a/b*100)+'%':'—';
function Rows({s}:{s:ReviewSide}){
 return <><td>{s.passes[1]}/{s.passes[0]} · {pct(s.passes[1],s.passes[0])}</td><td>{s.carries[1]}/{s.carries[0]}</td><td>{s.recoveries} ({s.highRecoveries})</td><td>{s.losses.def} / {s.losses.mid} / {s.losses.att}</td><td>{s.routes.pass} / {s.routes.carry} / {s.routes.counter} / {s.routes.press}</td></>;
}
export function MatchReviewPanel({g,match,review}:{g:Game;match?:Match|null;review?:MatchReview}){
 const r=review||(match?buildMatchReview(g,match):g.matchReview);if(!r)return null;
 const playerName=(id?:string)=>id?g.players.find(p=>p.id===id)?.name||'—':'—';
 const us=r.own,them=(1-us) as 0|1,label=(side:0|1)=>side===us?'우리 팀':'상대 팀';
 return <section className="panel match-review" aria-label="경기 복기">
  <div className="panel-head"><h2><ClipboardList size={17}/> 경기 복기</h2><span className="muted">{teamName(g.teams.find(t=>t.id===r.home))} {r.hg} : {r.ag} {teamName(g.teams.find(t=>t.id===r.away))} · {r.day}</span></div>
  {!r.recorded?<p className="review-note">이 경기는 세부 기록이 없는 이전 규칙으로 진행되어 점수만 표시합니다.</p>:<>
  <h3>관찰된 기록</h3>
  <div className="review-table"><table><thead><tr><th/><th>패스 성공</th><th>드리블 돌파</th><th>볼 탈취(상대 진영)</th><th>볼 상실 자기 진영/중앙/상대 진영</th><th>슈팅 경로 패스/드리블/역습/전방 탈취</th></tr></thead>
   <tbody>{([us,them] as (0|1)[]).map(s=><tr key={s}><th>{label(s)}</th><Rows s={r.sides[s]}/></tr>)}</tbody></table></div>
  {r.moments.length>0&&<><h3>주요 장면</h3><ol className="review-moments">{r.moments.map((x,i)=><li key={i} className={x.side===us?'ours':'theirs'}><span className="minute">{x.minute}′</span>{x.type==='goal'?<p><b>{playerName(x.player)}</b> <span>득점</span> · <span>{ROUTE_LABEL[x.route||'pass']}</span>{x.other&&<> · <span>도움</span> <b>{playerName(x.other)}</b></>}</p>
    :<p><b>{playerName(x.player)}</b> · <span>{ZONE_LABEL[x.zone||'mid']}</span> · <span>{x.kind==='carry'?'드리블 저지됨':'패스 차단됨'}</span> → <b>{playerName(x.other)}</b> · <span>상대 슈팅으로 연결</span></p>}</li>)}</ol></>}
  {r.topLosses.length>0&&<><h3>볼 상실이 많았던 선수</h3><ul className="review-losses">{r.topLosses.map(l=><li key={l.player}><b>{playerName(l.player)}</b> · <span>{l.count}회</span> · <span>{ZONE_LABEL[l.zone]}</span></li>)}</ul></>}
  <h3>상대 전술 (관찰)</h3>
  <p className="review-plan"><span>경기 성향</span> {r.opponent.mentality} · <span>압박</span> {r.opponent.press} · <span>패스</span> {r.opponent.passing} · <span>수비 라인</span> {LINE[r.opponent.line]||r.opponent.line} · <span>공수 전환</span> {TRANSITION[r.opponent.transition]||r.opponent.transition}</p>
  {r.opponent.answered.length>0&&<p className="review-plan"><span>우리 전술에 맞춰 바꾼 부분</span>: {r.opponent.answered.map(a=>ANSWER[a]||a).join(', ')}</p>}
  <h3>원인 추정</h3>
  {r.causes.length?<ul className="review-causes">{r.causes.map((c,i)=><li key={i}><p className="observed"><b>{label(c.side)}</b> · <span>{OBSERVED[c.id](c.values)}</span></p><p className="estimate"><em>추정</em> <span>{ESTIMATE[c.id]}</span></p></li>)}</ul>:<p className="review-note">기록에서 뚜렷한 원인을 찾지 못했습니다.</p>}
  <p className="review-note">한 경기 기록에서 나온 추정이며, 승패의 원인을 단정하지 않습니다.</p></>}
 </section>;
}
