'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {serviceCost} from '@/lib/nations';
import {LanguageResearch} from './language-research';
import {Library,Map} from 'lucide-react';
import {chartResearchQuote,chartNeighbours,knownPortIds} from '@/lib/port-knowledge';
import {nationalTerritories,overseasTerritories} from '@/lib/national-routes';
import {ports} from '@/lib/world';
import {dualName} from '@/lib/place-names';
import type {Game,Action} from '@/lib/game';

export function LibraryPanel({s,disabled,act}:{s:Game;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const q=chartResearchQuote(s),known=knownPortIds(s),overseas=overseasTerritories(s.port),title=q.nation?`${q.nation} 국가 영지 문헌 연구`:'주변 항구 문헌 연구';
 return <section className="library-panel"><Library size={36}/><h3>{uiText("바다를 기록한 서고")}</h3>
 <h4><Map size={18}/> {uiText(title)}</h4>
 {uiText(q.nation?<p>{uiMessage("국가 중심도시의 문헌을 연구하면 {0}의 모든 영지 항구 {1}곳과 주변 항로가 해도에 기록됩니다.{2}",[q.nation,nationalTerritories(q.nation).length,overseas.length>0&&` 다른 대륙의 영지 ${overseas.length}곳은 연구 후 이 도시 조합에서 목적지별 항로 개척 의뢰를 수락해야 처음 출항할 수 있습니다.`])}</p>:<p>{uiText("이 도시의 문헌으로 주변 항구와 다음 해역으로 이어지는 항구를 기록합니다. 각 국가 중심도시에서는 해당 국가의 모든 영지 항구를 연구할 수 있습니다. 지형의 안개는 직접 항해하며 걷힙니다.")}</p>)}
 <p>{uiText(q.done?'이 항구의 문헌 연구 완료':q.ports.length?`새로 기록할 수 있는 항구 ${q.ports.length}곳`:q.nation?'항구 위치를 이미 알아도 국가 영지 문헌을 연구할 수 있습니다.':'주변 항구를 이미 모두 알고 있습니다.')}</p>
 <button className="gold" disabled={disabled||q.done||(!q.ports.length&&!q.nation)||s.gold<q.cost} onClick={()=>act({type:'chartResearch'})}>{uiMessage("{0} 연구 · {1} D · 1일",[q.nation?'국가 영지':'주변 항구',q.cost.toLocaleString(uiLocale)])}</button>
 {uiText(q.done&&overseas.length>0&&<p className="notice">{uiMessage("{0} 조합에서 해외 영지 항로 개척 의뢰를 받으세요. 의뢰는 목표 항구에 직접 도착한 뒤 그곳 조합에서만 완료할 수 있습니다.",[ports[s.port].name])}</p>)}
 <details><summary>{uiText("이 문헌에 기록된 항구 보기")}</summary><p className="muted">{uiText(chartNeighbours(s.port,true).filter(id=>known.has(id)).map(id=>dualName(ports[id])).join(' · '))}</p></details>
 <hr/><LanguageResearch s={s} disabled={disabled} act={act}/><hr/><h4>{uiText("탐사 학술 연구")}</h4><p>{uiMessage("문헌 연구 {0}/3단계. 단계마다 탐사 지식 +5, 발견 보상 +100 D. 항구 문헌은 학술 연구를 모두 마쳐도 도시마다 연구할 수 있습니다.",[s.research])}</p><button disabled={disabled||s.research>=3||s.gold<serviceCost(s,(s.research+1)*1000)} onClick={()=>act({type:'research'})}>{uiMessage("학술 연구 · {0}",[s.research>=3?'완료':`${serviceCost(s,(s.research+1)*1000).toLocaleString(uiLocale)} D · 1일`])}</button></section>;
}
