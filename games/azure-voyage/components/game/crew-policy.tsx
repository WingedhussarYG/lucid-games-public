'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {serviceCost} from '@/lib/nations';
import {shipLockReason} from '@/lib/fleet-availability';
import type {Game,Action} from '@/lib/game';
import {activeFleet,vessel} from '@/lib/fleets';
import {crewCount} from '@/lib/economy';
import {minimumCrew,shipComplement} from '@/lib/ships';
export function CrewPolicyButtons({s,disabled,act,hullId,fleetId}:{s:Game;disabled:boolean;hullId?:string;fleetId?:string;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const fleet=fleetId?s.fleets.find(f=>f.id===fleetId):activeFleet(s),ids=hullId?[hullId]:fleet?.ships??[];
 const total=(mode:'current'|'minimum'|'full')=>ids.reduce((n,id)=>n+(mode==='current'?crewCount(s,id):mode==='minimum'?minimumCrew(vessel(s,id)):shipComplement(vessel(s,id))),0);
 const quote=(minimum:boolean)=>serviceCost(s,ids.reduce((n,id)=>n+Math.max(0,(minimum?minimumCrew(vessel(s,id)):shipComplement(vessel(s,id)))-crewCount(s,id))*20,0));
 const unchanged=(minimum:boolean)=>ids.every(id=>crewCount(s,id)===(minimum?minimumCrew(vessel(s,id)):shipComplement(vessel(s,id))));
 return <div className="crew-policy">{uiText(!hullId&&<p><b>{uiMessage("{0} 전체 {1}척",[fleet?.name,ids.length])}</b>{uiMessage(" · 현재 {0}명 / 최소 {1}명 / 최대 {2}명",[total('current').toLocaleString(uiLocale),total('minimum').toLocaleString(uiLocale),total('full').toLocaleString(uiLocale)])}</p>)}<div className="two-actions">{(['minimum','full'] as const).map(mode=><button key={mode} disabled={disabled||!ids.length||ids.some(id=>!!shipLockReason(s,id))||unchanged(mode==='minimum')||quote(mode==='minimum')>s.gold} onClick={()=>act({type:'crewMode',mode,hullId,fleetId})}>{uiText(hullId?'':'함대 전체 ')}{uiText(mode==='minimum'?'최소 선원':'최대 선원')} · {uiText(quote(mode==='minimum').toLocaleString(uiLocale)+' D')}</button>)}</div><p>{uiText("최소 선원은 보급 공간을 늘리고, 최대 선원은 해전 전투력을 높입니다. 하선 비용·환급은 없으며 충원은 기본 1명당 20 D에 현지 비용 인상률을 적용합니다. 직접 지휘 함대를 최대 선원으로 바꾸면 보급 한도를 넘는 보급품이 제거됩니다.")}</p></div>;
}
