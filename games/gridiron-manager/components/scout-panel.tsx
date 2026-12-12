'use client';
// Backlog SC-01/SC-02: one player's observation report, the observation buttons, and the information setting.
import {Binoculars} from 'lucide-react';
import type {Game,Player} from '@/lib/game';
import {reportFor,reportAge,scoutPlayer,advice,infoMode,setInfoMode,usedThisWeek,weeklyAllowance,scopeCost,SCOPE_NAME,MODE_LABEL,type Scope,type InfoMode} from '@/lib/scouting';
import type {Act} from './roster-center';
import './club-systems.css';
const ATTR:Record<string,string>={speed:'스피드',power:'근력',skill:'기술'};
export function ScoutPanel({g,p,act}:{g:Game;p:Player;act:Act}){
 if(p.team===g.teamId||g.career.job!==g.teamId)return null;
 const r=reportFor(g,p.id),age=r?reportAge(r,g.day):undefined,a=advice(g,p),used=usedThisWeek(g),allow=weeklyAllowance(g);
 return <section className="cs-scout" aria-label="관찰 보고서">
  <div className="cs-head"><h3><Binoculars size={16}/> <span>관찰 보고서</span> · {p.name}</h3><span className="muted small">{`이번 주 관찰 ${used}/${allow}`}</span></div>
  {r&&age?<div>
   <p className="small"><span>관찰일</span> <b>{r.day}</b> · <span>{SCOPE_NAME[r.scope]}</span> · <span>{`관찰 ${r.n}회`}</span> · <span>담당</span> <b>{r.observer}</b></p>
   <div className="cs-ranges"><div><span>현재 능력</span><b>{`${r.current[0]}–${r.current[1]}`}</b></div><div><span>잠재 능력</span><b>{`${r.potential[0]}–${r.potential[1]}`}</b></div><div><span>확신</span><b>{`${age.confidence}%`}</b></div></div>
   {r.attrs&&<ul className="cs-factors">{Object.entries(r.attrs).map(([k,v])=><li key={k}><span>{ATTR[k]||k}</span><b>{`${Math.round(v[0])}–${Math.round(v[1])}`}</b></li>)}</ul>}
   {age.stale&&<p className="cs-warn small">{`${age.days}일 지난 보고서입니다. 지금 능력과 다를 수 있습니다.`}</p>}
   <p className="cs-note">범위는 스카우트의 추정입니다. 다시 열어도 바뀌지 않으며, 새로 관찰해야 좁아집니다. 관찰은 선수 능력을 바꾸지 않습니다.</p>
  </div>:<p className="muted small">아직 관찰 보고서가 없습니다.</p>}
  <p className={'cs-advice cs-'+a.verdict}><b>{a.label}</b> · <span>{a.reason}</span></p>
  <div className="cs-actions">{(['video','live','full'] as Scope[]).map(s=><button key={s} type="button" disabled={!!g.match||used+scopeCost[s]>allow} onClick={()=>act(x=>scoutPlayer(x,p.id,s),'관찰 보고서를 받았습니다.')}>{SCOPE_NAME[s]} <small>{`(${scopeCost[s]})`}</small></button>)}</div>
 </section>;
}
export function InfoModeSetting({g,act,disabled}:{g:Game;act:Act;disabled?:boolean}){
 const mode=infoMode(g);
 return <div className="cs-mode" role="group" aria-label="선수 정보 방식"><span>선수 정보</span>{(['full','reports'] as InfoMode[]).map(m=><button key={m} type="button" className={mode===m?'active':''} aria-pressed={mode===m} disabled={disabled} onClick={()=>act(x=>setInfoMode(x,m),'정보 방식을 바꿨습니다.')}>{MODE_LABEL[m]}</button>)}
  <small className="muted">{mode==='reports'?'다른 구단·FA·드래프트·고교 선수의 능력과 요구 가치는 관찰 보고서의 추정 범위로만 보입니다. 정렬·가격·추천도 보고서를 따릅니다. 제휴 구단 선수는 보고를 공유합니다.':'모든 선수의 실제 능력이 보입니다.'}</small></div>;
}
