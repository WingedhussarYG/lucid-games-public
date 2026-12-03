'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {secretPortReason} from '@/lib/mythic-ports';
import {activePorts} from '@/lib/world';
import {useState} from 'react';
import {ports} from '@/lib/world';
import {hulls} from '@/lib/ships';
import {dualName} from '@/lib/place-names';
import {sandboxShipQuote,sandboxRestoreQuote} from '@/lib/sandbox';
import type {Game,Action} from '@/lib/game';
export function DeveloperConsole({s,act,disabled}:{s:Game;act:(a:Action)=>Promise<boolean|undefined>;disabled:boolean}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const [port,setPort]=useState(0),[ship,setShip]=useState('west-first-rate'),shipCost=sandboxShipQuote(s,ship),restoreCost=sandboxRestoreQuote(s);
 return <details className="developer-console"><summary>{uiText("샌드박스 도구 · 선단·제독 Lv.50")}</summary><p>{uiText("별도 시험 기록입니다. 시험 자금과 대응품은 처음에 한 번 지급되며 자동 보충되지 않습니다. 파견·건조·즉시 완료·시간 단축·선원 충원 등 모든 비용과 소모품은 일반 플레이와 동일하게 차감됩니다. 전체 지도와 선박·장비 제한 해제는 유지됩니다. 국적은 평판 손실 없이 즉시 변경합니다. 11~20등급 유명 함선 20종과 특수 카테고리의 21등급 전설 선박 5종은 아래에서 건조비와 즉시 완공비를 지불하고 구매할 수 있습니다.")}</p><div><label>{uiText("이동할 항구")}<select value={port} onChange={e=>setPort(Number(e.target.value))}>{activePorts.filter(p=>!secretPortReason(s,p.id)).map(p=><option key={p.id} value={p.id}>{uiText(dualName(p))} · {uiText(p.region)}</option>)}</select></label><button disabled={disabled} onClick={()=>act({type:'devTeleport',index:port})}>{uiText("즉시 이동")}</button><label>{uiText("즉시 구매할 선박")}<select value={ship} onChange={e=>setShip(e.target.value)}>{[...hulls].sort((a,b)=>a.tier-b.tier).map(h=><option key={h.id} value={h.id}>{uiMessage("{0}등급 · {1}",[h.tier,h.name])}</option>)}</select></label><button disabled={disabled||s.gold<shipCost} onClick={()=>act({type:'devGrantShip',hullId:ship})}>{uiMessage("선박 즉시 구매 · {0} D",[shipCost.toLocaleString(uiLocale)])}</button><button disabled={disabled||s.gold<restoreCost} onClick={()=>act({type:'devRestoreFleet'})}>{uiMessage("모든 선박·선원·사기 회복 · {0} D",[restoreCost.toLocaleString(uiLocale)])}</button></div><p className="muted">{uiText("시험 기록에서도 저장 구조상 선단 50척·함대 10척 한도는 유지됩니다. 일반 플레이로 돌아가면 기존 자원과 탐험 기록이 그대로 이어집니다.")}</p></details>;
}
