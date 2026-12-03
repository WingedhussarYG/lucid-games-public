'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import type {Action,Game} from '@/lib/game';
import {languageBlocked,languageNotice} from '@/lib/languages';
import {facilityRestriction,facilitiesBlocked} from '@/lib/nations';
import {ANTARCTIC_NAME,ANTARCTIC_QUEST} from '@/lib/special-ports';
import {ports} from '@/lib/world';

// The accepted charter stays visible as a persistent route to its destination.
export function AntarcticQuest({s,disabled,act,onMap,onOffice,office=false,now=Date.now()}:{
 s:Game;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>;
 onMap:()=>void;onOffice?:()=>void;office?:boolean;now?:number;
}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const hobart=ports[s.port].name==='호바트';
 if(!hobart&&!s.antarcticCharter)return null;
 const restriction=facilityRestriction(s,'office',s.port,now)||(facilitiesBlocked(s)?'평판을 회복한 뒤 호바트 공관을 방문하세요.':'');
 const reason=s.admiral===null?'먼저 제독을 선택하세요.':restriction||(languageBlocked(s)?languageNotice(s):'');
 return <section className="notice antarctic-quest" aria-label={uiText("남극 기지 개척 의뢰")}>
  <small>{uiText("호바트 공관 · 일회성 개척 의뢰")}</small>
  <h3>{uiText(ANTARCTIC_QUEST)}</h3>
  {uiText(s.antarcticCharter?<>
   <p><b>{uiText(s.antarcticQuestDone?'보고 완료':'탐사 진행 중')}</b> · {uiText(ANTARCTIC_NAME)}</p>
   <p>{uiText(s.antarcticQuestDone?'기지 위치는 항해도에 계속 남습니다.':'호바트 정남쪽의 기지로 항해한 뒤 공관·조합(행정 업무국)에 도착을 보고하세요.')}</p>
   <button className="gold" onClick={onMap}>{uiText("남극 기지 항해도 보기")}</button>
  </>:<>
   <p>{uiText("남쪽 얼음 대륙의 구조물을 조사하는 의뢰입니다. 호바트 공관에서 수락하면 남극 기지 위치가 항해도에 기록됩니다.")}</p>
   {uiText(office?<>
    {uiText(reason&&<p className="quest-requirement" role="status">{uiMessage("수락 조건 · {0}",[reason])}</p>)}
    <button className="gold" disabled={disabled||!!reason} onClick={()=>act({type:'antarcticQuest'})}>{uiText("기지 탐사 의뢰 수락")}</button>
   </>:<button className="gold" disabled={disabled} onClick={onOffice}>{uiText("호바트 공관에서 의뢰 확인")}</button>)}
  </>)}
 </section>;
}
