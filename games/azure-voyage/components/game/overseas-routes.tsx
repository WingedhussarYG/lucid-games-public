'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {capitalNation,overseasCapital,overseasTerritories} from '@/lib/national-routes';
import {ports} from '@/lib/world';
import {dualName} from '@/lib/place-names';
import type {Game,Action} from '@/lib/game';

export function OverseasRoutes({s,act,disabled}:{s:Game;act:(a:Action)=>Promise<boolean|undefined>;disabled:boolean}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const nation=capitalNation(s.port),targets=overseasTerritories(s.port),studied=s.researchedPorts.includes(s.port);
 const contracts=[...s.overseasContracts].sort((a,b)=>Number(b===s.port)-Number(a===s.port));
 if(!targets.length&&!s.overseasContracts.length)return null;
 return <section className="overseas-routes"><h3>{uiText("해외 영지 항로 개척")}</h3><p>{uiText("중심도시 문헌 연구 → 중심도시 조합에서 목적지별 의뢰 수락 → 목표 항구로 항해 → 목표 항구 조합에 도착 보고. 지역 조합 의뢰와 함께 진행할 수 있습니다.")}</p>
 {uiText(contracts.length>0&&<div className="route-contracts"><h4>{uiMessage("진행 중인 개척 의뢰 · {0}건",[contracts.length])}</h4>{contracts.map(id=><article key={id}><div><strong>{uiText(dualName(ports[overseasCapital(id)!]))} → {uiText(dualName(ports[id]))}</strong><p>{uiText(id===s.port?'목표 항구에 도착했습니다. 조합에 보고하면 개척이 완료됩니다.':`${ports[id].name} 조합에 직접 도착하여 보고하세요.`)}</p></div><button className="gold" disabled={disabled||s.port!==id} onClick={()=>act({type:'overseasClaim',index:id})}>{uiText(s.port===id?'도착 보고 · 개척 완료':'목표 항구 조합에서 완료')}</button></article>)}</div>)}
 {uiText(targets.length>0&&<><h4>{uiMessage("{0} 중심도시 · {1}",[nation,ports[s.port].name])}</h4>{uiText(!studied&&<p className="notice">{uiText("먼저 이 도시 도서관에서 국가 영지 문헌을 연구하세요.")}</p>)}<div className="route-contracts">{targets.map(id=>{const opened=s.openedOverseas.includes(id),accepted=s.overseasContracts.includes(id);return <article key={id}><div><strong>{uiText(dualName(ports[id]))}</strong><p>{uiText(ports[id].region)} · {uiText(opened?'개척 완료 · 자유 방문':accepted?'개척 진행 중 · 출항 가능':studied?'문헌 연구 완료 · 의뢰 수락 후 출항 가능':'국가 영지 문헌 연구 필요')}</p></div><button disabled={disabled||!studied||opened||accepted} onClick={()=>act({type:'overseasAccept',index:id})}>{uiText(opened?'개척 완료':accepted?'수락 완료':'개척 의뢰 수락')}</button></article>;})}</div></>)}
 </section>;
}
