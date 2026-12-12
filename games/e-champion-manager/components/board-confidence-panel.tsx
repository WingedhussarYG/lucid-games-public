'use client';
// Board confidence screen shared by the fixed-team games: stage, the four factors, next review, notices and,
// after a dismissal, the job offers that let the career continue. The game passes a plain view object.
import './board-confidence.css';
import {BOARD_DIFFICULTIES,BOARD_STAGE_LABEL,BOARD_DIFFICULTY_LABEL,BOARD_FACTOR_LABEL,BOARD_BAND_LABEL,BOARD_GRACE_LABEL,type BoardStage,type BoardOutlook,type BoardObjective,type BoardEvent,type ObjectiveStatus} from '@/lib/board-confidence';

export type BoardPanelView=BoardOutlook&{owner:boolean;objectives:BoardObjective[];log:BoardEvent[];legacy:boolean;reputation:number;
 job?:{since:string;rested:boolean;from:string;offers:{team:string;name:string;reputation:number;rank:number}[]};jobs:{name:string;from:string;to:string}[]};
const STATUS:Record<ObjectiveStatus,string>={pending:'평가 전','on-track':'순조로움','at-risk':'위험',achieved:'달성',failed:'미달'};
const TONE:Record<BoardStage,string>={stable:'good',observe:'warn',vote:'warn',ultimatum:'bad',dismissed:'bad',crisis:'bad'};
export function BoardConfidencePanel({view:v,labels,points,unit,crisisNote,notice,disabled,onDifficulty,onAccept}:{view:BoardPanelView;labels:Record<string,string>;points:(n:number|string)=>string;unit:string;crisisNote:string;notice:(e:BoardEvent)=>{title:string;body:string}|null;disabled?:boolean;onDifficulty?:(value:string)=>void;onAccept?:(team:string)=>void}){
 const last:BoardStage=v.owner?'crisis':'dismissed',track:BoardStage[]=['stable','observe','vote','ultimatum',last],at=track.indexOf(v.stage);
 const off=v.difficulty==='off',score=Math.round(v.score),out=!!v.job;
 const risk=off?'이사회 평가를 껐습니다. 신뢰도는 참고용으로만 표시되며 단계가 바뀌지 않습니다.'
  :v.stage==='crisis'?crisisNote
  :v.stage==='ultimatum'&&v.ultimatum?`${v.ultimatum.matches}${unit} 안에 ${points(v.ultimatum.target)} 이상이 필요합니다. 현재 ${v.ultimatum.played}${unit} · ${points(v.ultimatum.points)} · 기한 ${v.ultimatum.deadline}`
  :v.grace?`${BOARD_GRACE_LABEL[v.grace]} · ${v.graceUntil}까지 단계가 나빠지지 않습니다.`
  :v.riskBelow!==null&&v.riskStage?`다음 평가(${v.nextReview})에서 신뢰도가 ${v.riskBelow}점 미만이면 ${BOARD_STAGE_LABEL[v.riskStage]} 단계로 넘어갑니다.`:'';
 const recover=!off&&v.recoverAt!==null&&v.stage!=='dismissed'?`신뢰도가 ${v.recoverAt}점 이상이면 다음 평가에서 한 단계 완화됩니다.`:'';
 const expectation=v.expectation?`${v.expectation.teams}팀 중 ${v.expectation.rank}위 · ${BOARD_BAND_LABEL[v.expectation.band]}`:'';
 const events=[...v.log].reverse().map(e=>({e,text:notice(e)})).filter(x=>x.text).slice(0,6);
 if(out)return <section className="board-confidence" aria-label="감독 제안" data-board="job-search">
  <div className="board-jobs"><h4>{`${v.job!.from} 감독직에서 물러났습니다`}</h4>
   <p className="board-note">{v.job!.offers.length?'평판에 맞는 팀이 감독직을 제안했습니다. 하나를 수락하면 그 팀에서 커리어를 이어 갑니다. 제안은 이번 시즌 동안 유효하며, 그동안 이전 팀은 대행 체제로 운영됩니다.':'지금은 감독 제안이 없습니다. 자동 진행으로 이번 시즌을 쉬면 다음 시즌 개막 전에 새 제안을 받습니다.'}</p>
   <p className="board-note muted">{`감독 평판 ${v.reputation} / 100`}{v.job!.rested?' · 한 시즌 휴식 후 받은 제안입니다.':''}</p>
   {v.job!.offers.length>0&&<ul className="board-offers">{v.job!.offers.map(o=><li key={o.team} data-offer={o.team}><b>{o.name}</b><span>{o.rank>0?`구단 평판 ${Math.round(o.reputation)} · 현재 ${o.rank}위`:`구단 평판 ${Math.round(o.reputation)}`}</span><button type="button" disabled={disabled||!onAccept} onClick={()=>onAccept?.(o.team)}>제안 수락</button></li>)}</ul>}
  </div>
  {events.length>0&&<details className="board-log"><summary>이사회 통지 기록</summary><ul>{events.map(({e,text},i)=><li key={i}><span>{e.day}</span><b>{text!.title}</b><p>{text!.body}</p></li>)}</ul></details>}
 </section>;
 return <section className="board-confidence" aria-label="이사회 신뢰" data-board="confidence">
  <div className="board-confidence-head"><div><span className="small-label">이사회 신뢰</span><strong className="board-score">{score}<small> / 100</small></strong></div><span className={'board-stage '+TONE[v.stage]} data-stage={v.stage}>{off?'평가 끔':BOARD_STAGE_LABEL[v.stage]}</span></div>
  {!off&&<ol className="board-track" aria-label="이사회 평가 단계">{track.map((s,i)=><li key={s} className={i===at?'current '+TONE[s]:i<at?'passed':''} aria-current={i===at?'step':undefined}>{BOARD_STAGE_LABEL[s]}</li>)}</ol>}
  {risk&&<p className="board-note" data-board-note="risk">{risk}</p>}{recover&&<p className="board-note muted">{recover}</p>}
  {v.legacy&&<p className="board-note muted">새 평가 제도가 적용되었습니다. 유예 기간 동안은 단계가 나빠지지 않습니다.</p>}
  <table className="board-factors"><thead><tr><th>요인</th><th>점수</th><th>비중</th><th>기여</th></tr></thead><tbody>{v.factors.map(f=><tr key={f.id}><td>{BOARD_FACTOR_LABEL[f.id]}</td><td><span className="board-bar"><i style={{width:f.score+'%'}}/></span>{Math.round(f.score)}</td><td>{Math.round(f.weight*100)}%</td><td>{f.contribution.toFixed(1)}</td></tr>)}<tr className="total"><td>합계 · 신뢰도가 향하는 값</td><td/><td>100%</td><td>{v.target.toFixed(1)}</td></tr></tbody></table>
  <dl className="board-facts">{expectation&&<div><dt>시즌 기대</dt><dd>{expectation}</dd></div>}{!off&&<div><dt>다음 평가</dt><dd>{v.nextReview}</dd></div>}{v.objectives.map(o=><div key={o.id}><dt>{labels[o.id]||o.id}</dt><dd className={'objective '+o.status}>{STATUS[o.status]}</dd></div>)}</dl>
  {onDifficulty&&<label className="board-difficulty">이사회 평가 난이도<select value={v.difficulty} disabled={disabled} aria-label="이사회 평가 난이도" onChange={e=>onDifficulty(e.target.value)}>{BOARD_DIFFICULTIES.map(d=><option key={d} value={d}>{BOARD_DIFFICULTY_LABEL[d]}</option>)}</select><small><span>{'끔: 단계 없음 · 관대/표준/엄격: 단계가 바뀌는 기준과 유예 기간이 달라집니다.'}</span> <span>{v.owner?'구단주는 경질되지 않고, 마지막 단계가 재정 위기입니다.':'경질되면 평판에 맞는 다른 팀의 제안으로 커리어를 이어 갑니다.'}</span></small></label>}
  {v.jobs.length>0&&<p className="board-note muted">{`이전 감독직: ${v.jobs.map(j=>`${j.name} (${j.from} ~ ${j.to})`).join(', ')}`}</p>}
  {events.length>0&&<details className="board-log"><summary>이사회 통지 기록</summary><ul>{events.map(({e,text},i)=><li key={i}><span>{e.day}</span><b>{text!.title}</b><p>{text!.body}</p></li>)}</ul></details>}
 </section>;
}
