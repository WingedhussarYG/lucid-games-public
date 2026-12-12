'use client';
// Backlog SC-01/02: information setting, observation reports and report-based ratings in the market.
import {Binoculars} from 'lucide-react';
import type {GameState,Player} from '@/lib/types';
import {infoMode,setInfoMode,hidden,knownOf,adviceFor,reportView,observePlayer,scoutCapacity,nextObservation,observerOf,SKILL_KEYS} from '@/lib/scouting';
import {MODE_LABEL,SCOPE_LABEL,SCOPE_DAYS,VERDICT_LABEL,type Scope} from '@/lib/scout-reports';
import {effective} from '@/lib/engine';
import {Rating} from './game-ui';
import './work-home.css';

type Change=(fn:(s:GameState)=>void,notice?:string)=>void;
const SKILL_NAME:Record<string,string>={laning:'라인전',mechanics:'메커닉',teamfight:'팀 교전',vision:'시야',macro:'운영',pool:'챔피언 폭'};
export function ScoutBar({game:s,change,disabled}:{game:GameState;change:Change;disabled?:boolean}){
 const mode=infoMode(s),cap=scoutCapacity(s),o=observerOf(s);
 return <section className="panel offer-desk scout-bar" aria-label="선수 정보 방식" data-info-mode={mode}>
  <div className="panel-title"><h3><Binoculars size={17}/> 선수 정보 방식</h3><span className="tag">{MODE_LABEL[mode]}</span></div>
  <div className="work-filters" role="group" aria-label="선수 정보 방식">{(['full','reports'] as const).map(m=><button key={m} type="button" className={mode===m?'active':''} aria-pressed={mode===m} disabled={disabled} onClick={()=>change(t=>setInfoMode(t,m),'선수 정보 방식을 바꿨습니다.')}>{MODE_LABEL[m]}</button>)}</div>
  <p className="work-note">{mode==='full'?'다른 구단 선수의 능력을 모두 그대로 봅니다.':'다른 구단 선수의 능력은 관찰 보고서의 추정 범위로만 보이고, 정렬과 추천도 보고서를 따릅니다. 경기 기록·계약·연봉은 공개 정보라 그대로 보입니다.'}</p>
  {mode==='reports'&&<p className="work-note"><span>{`이번 주 관찰 ${cap.used}/${cap.total}회`}</span> · <span>관찰 담당</span> {o.staff?<span className="scout-observer">{o.name}</span>:<span className="scout-observer">감독 직접 관찰</span>}</p>}
 </section>;
}
/** Rating cell: the true value for our players or in full-information play, otherwise the report estimate. */
export function KnownRating({game:s,p}:{game:GameState;p:Player}){
 if(!hidden(s,p))return <Rating n={effective(p)}/>;
 const k=knownOf(s,p);if(k.source==='none')return <span className="tag" data-known="none">미관찰</span>;
 const a=adviceFor(s,p);
 return <span className="known-rating" data-known="report"><b>{k.range![0]}–{k.range![1]}</b> <span className="tag">{VERDICT_LABEL[a.verdict]}</span></span>;
}
export function ScoutReport({game:s,p,change,disabled}:{game:GameState;p:Player;change:Change;disabled?:boolean}){
 if(!hidden(s,p))return null;
 const v=reportView(s,p),a=adviceFor(s,p),cap=scoutCapacity(s);
 return <section className="scout-report" aria-label="관찰 보고서" data-report={v?v.report.n:0}>
  <h3>관찰 보고서</h3>
  {v?<><p className="work-note"><span>현재 능력</span> <b>{v.report.current[0]}–{v.report.current[1]}</b> · <span>성장 한계</span> <b>{v.report.potential[0]}–{v.report.potential[1]}</b> · <span>{`확신 ${v.age.confidence}%`}</span></p>
   <p className="work-note"><span>{v.report.day}</span> · <span>{SCOPE_LABEL[v.report.scope]}</span> · <span>{`관찰 ${v.report.n}회`}</span> · <span>{v.report.observer}</span>{v.age.stale&&<> · <span>오래된 보고서</span></>}</p>
   {v.report.attrs&&<dl className="scout-attrs">{SKILL_KEYS.map(k=>v.report.attrs![k]&&<div key={k}><dt>{SKILL_NAME[k]}</dt><dd>{Math.round(v.report.attrs![k][0])}–{Math.round(v.report.attrs![k][1])}</dd></div>)}</dl>}</>
   :<p className="work-note">아직 관찰하지 않았습니다. 능력은 관찰한 뒤에 추정 범위로 보입니다.</p>}
  <p className="work-note"><b>{VERDICT_LABEL[a.verdict]}</b> · <span>{a.reason}</span></p>
  <div className="work-actions">{(Object.keys(SCOPE_LABEL) as Scope[]).map(sc=>{const wait=nextObservation(s,p,sc);return <button key={sc} type="button" className="secondary" disabled={disabled||!!wait||cap.used>=cap.total} title={wait?`${wait}부터 가능`:undefined} onClick={()=>change(t=>observePlayer(t,p.id,sc),'관찰 보고서를 갱신했습니다.')}>{`${SCOPE_LABEL[sc]} (${SCOPE_DAYS[sc]}일 간격)`}</button>;})}</div>
  <p className="work-note">관찰은 선수 능력을 바꾸지 않습니다. 같은 보고서는 다시 열어도 같고, 새로 관찰할 때만 범위가 좁아집니다.</p>
 </section>;
}
