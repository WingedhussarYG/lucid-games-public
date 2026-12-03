'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useMemo} from 'react';
import {Radar,Swords} from 'lucide-react';
import type {Game,Action} from '@/lib/game';
import {nearbyFleets,seaPosition,TRAFFIC_REFRESH_MS} from '@/lib/encounters';
import {tierFor,repTiers,nationBonus} from '@/lib/nations';
import {navalQuote} from '@/lib/naval-combat';
import {fleetEquipmentBonus} from '@/lib/equipment';
import {fleetPower} from '@/lib/fleets';
import {hullById} from '@/lib/ships';
import {ShipArt} from './ship-art';
import {useSeaClock,ProtectionControl} from './diplomacy';
export function SeaRadar({s,act,disabled,serverOffset}:{s:Game;act:(a:Action)=>Promise<boolean|undefined>;disabled:boolean;serverOffset:number}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const now=useSeaClock(serverOffset),contacts=useMemo(()=>nearbyFleets(s,now),[s,now]),point=seaPosition(s,now),power=fleetPower(s),equipmentBonus=fleetEquipmentBonus(s);
 return <><ProtectionControl s={s} act={act} disabled={disabled} serverOffset={serverOffset}/>{uiText(!s.battle&&<section className="sea-radar"><header><Radar/><div><h2>{uiText(s.voyage?'항로 주변 실시간 탐지':'항구 인근 해역 탐지')}</h2><p>{uiMessage("현재 {0}°, {1}° · 탐지 반경 550km",[point[1].toFixed(2),point[0].toFixed(2)])}</p></div><span className="live-label">{uiText("LIVE")}</span></header><p className="muted">{uiMessage("지역별 상단·탐사 선단·순찰대·해적이 90초마다 교체됩니다. 플레이어 성장과 무관한 5단계 고정 편성이 순환합니다. 다음 교체까지 {0}초. 이동하면서 거리도 바뀝니다. 해적 및 적대적 이하 국가 함대가 기습할 수 있습니다. 우호 함대에 선제 공격하면 평판이 크게 하락합니다.",[Math.ceil((TRAFFIC_REFRESH_MS-now%TRAFFIC_REFRESH_MS)/1000)])}</p><div className="contact-grid">{contacts.map(c=><article key={c.id} className={c.hostile?'hostile-contact':''}><ShipArt hull={hullById(c.ships[0])!}/><div><small>{uiText(c.region)} · {uiText(c.nation)} · {uiText(c.distance)}{uiText("km · ")}{uiName(repTiers[tierFor(s,c.nation)].name)}</small><h3>{uiName(c.name)}</h3><p>{uiMessage("위협 {0}/5 · {1}척 · 전투력 {2}",[c.index+1,c.ships.length,c.power.toLocaleString(uiLocale)])}<br/>{uiMessage("예상 승률 {0}% · 장비 +{1}%p 포함 · 보상 {2} D",[(navalQuote(s,c.power,c.nation,now).chance*100).toFixed(1),(equipmentBonus.victory*100).toFixed(2),Math.round(c.reward*(1+nationBonus(s).bounty)).toLocaleString(uiLocale)])}</p><small>{uiText(c.nation==='해적'?'해적 격파 시 인근 영지 평판 상승':c.nation==='독립'?'독립 탐사 선단':'선제 공격 시 해당 국가 평판 −3,500')}</small><button disabled={disabled||s.protectionEnabled||s.hp<40} onClick={()=>act({type:'hunt',contactId:c.id})}><Swords size={15}/>{uiText(s.protectionEnabled?'거부권 해제 후 공격':'이 함대와 교전')}</button></div></article>)}</div>{uiText(!contacts.length&&<p>{uiText("지금은 탐지된 함대가 없습니다. 항로를 따라 이동하며 계속 탐색합니다.")}</p>)}</section>)}</>;
}
