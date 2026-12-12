'use client';
// Backlog SC-01/SC-02: the observation report of one player, the request buttons, and the information setting.
import {Binoculars} from 'lucide-react';
import type {Game,Player} from '@/lib/game';
import {reportFor,reportAge,scoutPlayer,advice,infoMode,setInfoMode,usedThisWeek,weeklyAllowance,scopeCost,SCOPE_LABEL,MODE_LABEL,type Scope,type InfoMode} from '@/lib/scouting';
import './scout-panel.css';
type Act=(fn:(g:Game)=>Game,success?:string)=>void;
const ATTR:Record<string,string>={pace:'속도',shooting:'슈팅',passing:'패스',defending:'수비',physical:'피지컬',goalkeeping:'골키핑'};
export function ScoutPanel({g,p,act}:{g:Game;p:Player;act:Act}){
 if(p.teamId===g.teamId||g.career?.clubJob===null)return null;
 const r=reportFor(g,p.id),age=r?reportAge(r,g.day):undefined,a=advice(g,p),used=usedThisWeek(g),allow=weeklyAllowance(g);
 return <section className="scout-panel" aria-label="관찰 보고서">
  <div className="scout-head"><h3><Binoculars size={16}/> 관찰 보고서</h3><span className="muted">{`이번 주 관찰 ${used}/${allow}`}</span></div>
  {r&&age?<div className="scout-report">
   <p><span>관찰일</span> <b>{r.day}</b> · <span>{SCOPE_LABEL[r.scope]}</span> · <span>{`관찰 ${r.n}회`}</span> · <span>담당</span> <b>{r.observer}</b></p>
   <div className="scout-ranges"><div><span>현재 능력</span><b>{`${r.current[0]}–${r.current[1]}`}</b></div><div><span>잠재 능력</span><b>{`${r.potential[0]}–${r.potential[1]}`}</b></div><div><span>확신</span><b>{`${age.confidence}%`}</b></div></div>
   {r.attrs&&<ul className="scout-attrs">{Object.entries(r.attrs).map(([k,v])=><li key={k}><span>{ATTR[k]||k}</span> <b>{`${Math.round(v[0])}–${Math.round(v[1])}`}</b></li>)}</ul>}
   {age.stale&&<p className="scout-stale">{`${age.days}일 지난 보고서입니다. 지금 능력과 다를 수 있습니다.`}</p>}
   <p className="data-note">범위는 관찰자의 추정입니다. 다시 열어도 바뀌지 않으며, 새로 관찰해야 좁아집니다.</p>
  </div>:<p className="muted">아직 관찰 보고서가 없습니다.</p>}
  <p className={'scout-advice scout-'+a.verdict}><b>{a.label}</b> · <span>{a.reason}</span></p>
  <div className="scout-actions">{(['video','live','full'] as Scope[]).map(s=><button key={s} type="button" className="secondary" disabled={!!g.match||used+scopeCost[s]>allow} onClick={()=>act(x=>scoutPlayer(x,p.id,s),'관찰 보고서를 받았습니다.')}>{SCOPE_LABEL[s]} <small>{`(${scopeCost[s]})`}</small></button>)}</div>
 </section>;
}
import {Vacancy} from './preparation';
export function InfoModeSetting({g,act,disabled}:{g:Game;act:Act;disabled?:boolean}){
 const mode=infoMode(g);
 return <>{!disabled&&g.career?.mode!=='owner'&&g.career?.clubJob!==null&&<Vacancy g={g} act={act}/>}<div className="info-mode"  role="group" aria-label="선수 정보 방식"><span>선수 정보</span>{(['full','reports'] as InfoMode[]).map(m=><button key={m} type="button" className={mode===m?'active':''} aria-pressed={mode===m} disabled={disabled} onClick={()=>act(x=>setInfoMode(x,m),'정보 방식을 바꿨습니다.')}>{MODE_LABEL[m]}</button>)}
  <small className="muted">{mode==='reports'?'다른 구단 선수의 능력·가치는 관찰 보고서의 추정 범위로만 보입니다. 정렬·가격·추천도 보고서를 따릅니다.':'모든 선수의 실제 능력이 보입니다.'}</small></div></>;
}
