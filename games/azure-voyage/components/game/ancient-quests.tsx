'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import type {Game,Action} from '@/lib/game';
import {ancientPorts,ANCIENT_QUEST} from '@/lib/mythic-ports';
import {ports} from '@/lib/world';
export function AncientQuests({s,act,disabled}:{s:Game;act:(a:Action)=>Promise<boolean|undefined>;disabled:boolean}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();const available=ancientPorts.filter(p=>p.origin===ports[s.port].name||p.id===s.port&&s.ancientCharters.includes(p.id));return <>{available.map(p=><section className="notice ancient-quest" key={p.id}><h3>{uiText(ANCIENT_QUEST)}</h3><p>{uiMessage("{0} · 가라앉은 고대 대륙의 옛 수도를 찾아 출항하십시오.",[p.name])}</p>{uiText(s.ancientQuestDone.includes(p.id)?<b>{uiText("개척 의뢰 완료")}</b>:!s.ancientCharters.includes(p.id)?<button className="gold" disabled={disabled} onClick={()=>act({type:'ancientAccept',index:p.id})}>{uiText("의뢰 수락 · 위치 기록")}</button>:s.port===p.id?<button className="gold" disabled={disabled} onClick={()=>act({type:'ancientClaim'})}>{uiText("현지 조합에 도착 보고")}</button>:<p>{uiMessage("항해도에 위치가 표시되었습니다. {0} 조합에 직접 방문해 보고하세요.",[p.name])}</p>)}</section>)}</>;}
