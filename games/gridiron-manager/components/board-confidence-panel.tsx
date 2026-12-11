'use client';
import {ShieldCheck} from 'lucide-react';
import './board-confidence.css';
import type {Game} from '@/lib/football-types';
import {boardTrustView,setBoardTrustDifficulty,boardWins,OBJECTIVE_LABEL,DISMISSED_NEWS} from '@/lib/board-trust';
import {BOARD_DIFFICULTIES,BOARD_STAGE_LABEL,BOARD_FACTOR_LABEL,BOARD_BAND_LABEL,BOARD_GRACE_LABEL,boardEventText,type BoardStage,type BoardDifficulty,type ObjectiveStatus} from '@/lib/board-confidence';

const STATUS:Record<ObjectiveStatus,string>={pending:'평가 전','on-track':'순조로움','at-risk':'위험',achieved:'달성',failed:'미달'};
const TONE:Record<BoardStage,string>={stable:'good',observe:'warn',vote:'warn',ultimatum:'bad',dismissed:'bad',crisis:'bad'};
const DIFFICULTY:Record<BoardDifficulty,string>={off:'평가 끔',lenient:'관대한 평가',standard:'표준 평가',strict:'엄격한 평가'};
// The leagues have no relegation: the lowest band is about staying off the bottom.
const band=(b:keyof typeof BOARD_BAND_LABEL)=>b==='survive'?'최하위 탈출':BOARD_BAND_LABEL[b];
type Act=(fn:(draft:Game)=>Game|void,message?:string)=>void;
/** One line for the home screen: number, stage, next review and a way to the full panel. */
export function BoardConfidenceLine({g,open}:{g:Game;open:()=>void}){
 const v=boardTrustView(g);if(!v)return null;
 const off=v.difficulty==='off';
 return <div className="board-line" data-board-line={v.stage}><ShieldCheck size={15}/><span>이사회 신뢰</span><strong>{Math.round(v.score)} / 100</strong><span className={'board-stage '+TONE[v.stage]}>{off?'평가 끔':BOARD_STAGE_LABEL[v.stage]}</span>{!off&&v.stage!=='dismissed'&&v.nextReview&&<span className="muted">다음 평가 {v.nextReview}</span>}<button type="button" onClick={open}>이사회 평가 보기</button></div>;
}
/** Stage, factor contributions, next review and what the next review can change. */
export function BoardConfidencePanel({g,act}:{g:Game;act?:Act}){
 const v=boardTrustView(g);if(!v)return null;
 const last=v.owner?'crisis':'dismissed',track:BoardStage[]=['stable','observe','vote','ultimatum',last],at=track.indexOf(v.stage);
 const off=v.difficulty==='off',score=Math.round(v.score);
 const risk=off?'이사회 평가를 껐습니다. 신뢰도는 참고용으로만 표시되며 단계가 바뀌지 않습니다.'
  :v.stage==='dismissed'?'감독직에서 경질되었습니다. 아래 감독직 오퍼에서 새 팀을 찾으세요.'
  :v.stage==='crisis'?'재정 위기 단계입니다. 신뢰도가 회복될 때까지 매달 후원 수입 일부가 보류되고 영입 지원이 제한됩니다.'
  :v.stage==='ultimatum'&&v.ultimatum?`${v.ultimatum.matches}경기에서 ${v.ultimatum.target}승 이상이 필요합니다. 현재 ${v.ultimatum.played}경기 ${v.ultimatum.points}승 · 기한 ${v.ultimatum.deadline}`
  :v.grace?`${BOARD_GRACE_LABEL[v.grace]} · ${v.graceUntil}까지 단계가 나빠지지 않습니다.`
  :v.riskBelow!==null&&v.riskStage&&v.nextReview?`다음 평가(${v.nextReview})에서 신뢰도가 ${v.riskBelow}점 미만이면 ${BOARD_STAGE_LABEL[v.riskStage]} 단계로 넘어갑니다.`:'';
 const recover=!off&&v.recoverAt!==null&&v.stage!=='dismissed'?`신뢰도가 ${v.recoverAt}점 이상이면 다음 평가에서 한 단계 완화됩니다.`:'';
 const expectation=v.expectation?`${v.expectation.teams}팀 중 ${v.expectation.rank}위 · ${band(v.expectation.band)}`:'';
 const events=[...v.log].reverse().map(e=>({e,text:boardEventText(e,boardWins)})).filter(x=>x.text).slice(0,5);
 return <section className="board-confidence" aria-label="이사회 신뢰" data-board-stage={v.stage}>
  <div className="board-confidence-head"><div><span className="small-label"><ShieldCheck size={15}/> 이사회 신뢰</span><strong className="board-score">{score}<small> / 100</small></strong></div><span className={'board-stage '+TONE[v.stage]} data-stage={v.stage}>{off?'평가 끔':BOARD_STAGE_LABEL[v.stage]}</span></div>
  {!off&&<ol className="board-track" aria-label="이사회 평가 단계">{track.map((s,i)=><li key={s} className={i===at?'current '+TONE[s]:i<at?'passed':''} aria-current={i===at?'step':undefined}>{BOARD_STAGE_LABEL[s]}</li>)}</ol>}
  {risk&&<p className="board-note" data-board-note="risk">{risk}</p>}{recover&&<p className="board-note muted">{recover}</p>}
  {!off&&v.stage!=='dismissed'&&<p className="board-note muted">{SCHEDULE_NOTE}</p>}
  {!v.stored&&<p className="board-note muted">다음 경기부터 새 평가 제도가 적용되며, 현재 신뢰도에서 시작해 90일 동안 단계가 나빠지지 않습니다.</p>}
  {v.stage!=='dismissed'&&<table className="board-factors"><thead><tr><th>요인</th><th>점수</th><th>비중</th><th>기여</th></tr></thead><tbody>{v.factors.map(f=><tr key={f.id}><td>{BOARD_FACTOR_LABEL[f.id]}</td><td><span className="board-bar"><i style={{width:f.score+'%'}}/></span>{Math.round(f.score)}</td><td>{Math.round(f.weight*100)}%</td><td>{f.contribution.toFixed(1)}</td></tr>)}<tr className="total"><td>합계 · 신뢰도가 향하는 값</td><td/><td>100%</td><td>{v.target.toFixed(1)}</td></tr></tbody></table>}
  <dl className="board-facts">{expectation&&<div><dt>시즌 기대</dt><dd>{expectation}</dd></div>}{!off&&v.stage!=='dismissed'&&<div><dt>다음 평가</dt><dd>{v.nextReview||'다음 시즌 일정 확정 후'}</dd></div>}{v.stage!=='dismissed'&&v.objectives.map(o=><div key={o.id}><dt>{OBJECTIVE_LABEL[o.id]||o.id}</dt><dd className={'objective '+o.status}>{STATUS[o.status]}</dd></div>)}{v.barred&&v.barred.until>g.day&&<div><dt>재지원 제한</dt><dd>{v.barred.until}</dd></div>}</dl>
  {act&&v.stage!=='dismissed'&&<label className="board-difficulty">이사회 평가 난이도<select value={v.difficulty} aria-label="이사회 평가 난이도" onChange={e=>act(x=>setBoardTrustDifficulty(x,e.target.value as BoardDifficulty),'이사회 평가 난이도를 바꿨습니다.')}>{BOARD_DIFFICULTIES.map(d=><option key={d} value={d}>{DIFFICULTY[d]}</option>)}</select><small>{v.owner?'구단주는 경질되지 않습니다. 마지막 단계는 재정 위기입니다.':'끔: 단계 없음 · 관대/표준/엄격: 단계가 바뀌는 기준과 유예 기간이 달라집니다.'}</small></label>}
  {events.length>0&&<details className="board-log"><summary>이사회 통지 기록</summary><ul>{events.map(({e,text},i)=><li key={i}><span>{e.day}</span><b>{text!.title}</b><p>{e.type==='dismissed'?DISMISSED_NEWS:text!.body}</p></li>)}</ul></details>}
 </section>;
}
const SCHEDULE_NOTE='이사회는 정규시즌 6번째·12번째 경기 다음 날과 정규시즌 마지막 경기 다음 날(블랙 먼데이)에 평가합니다. 시즌 중에 받은 최후통첩은 정규시즌이 끝날 때 판정합니다.';
