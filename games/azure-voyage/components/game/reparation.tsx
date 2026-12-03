'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {useState} from 'react';
import type {Game,Action} from '@/lib/game';
import {diplomaticNationIds,sovereigns,reparationQuote,reparationLocation,repTiers,reputation} from '@/lib/nations';
import {NumberInput} from '@/components/ui/number-input';
import {nationalCapitals} from '@/lib/court-data';
import {ports} from '@/lib/world';
export function ReparationPanel({s,disabled,act}:{s:Game;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const eligible=sovereigns.filter(n=>!reparationLocation(s,n)),[choice,setChoice]=useState(''),[amount,setAmount]=useState(s.sandbox?100:200000),nation=eligible.find(n=>n===choice)||eligible[0];
 if(!nation)return ports[s.port].name===nationalCapitals[s.nationality]?<p className="muted">{uiText("관계 회복 중재: 입항이 금지된 적국이 생기면 자국 중심도시 공관에서 배상금을 납부할 수 있습니다. 적대적·약간 적대적 단계에서는 상대 국가 중심도시 공관을 방문하세요.")}</p>:null;
 const q=reparationQuote(s,nation);return <section className="reparation-panel"><h3>{uiText("외교 배상금 · 관계 회복")}</h3><label>{uiText("상대 국가")}<select value={nation} onChange={e=>setChoice(e.target.value)}>{eligible.map(n=><option key={n} value={n}>{uiText(n)}</option>)}</select></label><p>{uiMessage("{0} · 평판 {1}점",[repTiers[q.tier].name,reputation(s,nation).toLocaleString(uiLocale)])}</p><p>{uiMessage("평판 {0}점당 {1} D · 기납부 {2} D · 다음 {3}점까지 {4} D",[q.points.toLocaleString(uiLocale),q.rate.toLocaleString(uiLocale),q.balance.toLocaleString(uiLocale),q.points.toLocaleString(uiLocale),q.needed.toLocaleString(uiLocale)])}</p><label>{uiText("배상 납부액")}<NumberInput aria-label={uiText("외교 배상 납부액")} min={1} max={Math.min(s.gold,1000000000)} value={amount} onValueChange={setAmount}/></label><div className="two-actions"><button onClick={()=>setAmount(Math.min(q.needed,s.gold,1000000000))}>{uiMessage("다음 {0}점 금액",[q.points.toLocaleString(uiLocale)])}</button><button className="gold" disabled={disabled||!Number.isSafeInteger(amount)||amount<1||amount>s.gold||amount>1000000000} onClick={()=>act({type:'reparation',index:diplomaticNationIds.indexOf(nation),qty:amount})}>{uiText("배상금 납부")}</button></div><p className="muted">{uiMessage("분할 납부액을 합산하여 기준액을 채울 때마다 {0}점씩 회복합니다. 인플레이션 없이 고정 요율을 적용합니다. 배당·투자 혜택은 없으며 중립적부터 납부할 수 없습니다. 자국 공관 중재는 상대국 공관에 갈 수 있는 적대적 단계까지 진행합니다. 목표 단계 도달 뒤 남은 금액은 돌려드립니다.",[q.points.toLocaleString(uiLocale)])}</p></section>;
}
