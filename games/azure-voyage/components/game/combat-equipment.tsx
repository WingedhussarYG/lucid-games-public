import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import type {fleetEquipmentBonus} from '@/lib/equipment';
import type {CombatChanceBonus,CombatOdds} from '@/lib/combat-bonuses';
const points=(n:number)=>`${n>=0?'+':''}${(n*100).toFixed(2)}%p`,pct=(n:number)=>`${(n*100).toFixed(2)}%`;
type EquipmentBonus=ReturnType<typeof fleetEquipmentBonus>;
export function CombatEquipmentDetails({bonus}:{bonus:EquipmentBonus}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 return <details className="combat-equipment"><summary>{uiMessage("장비 확률 보너스 · 부품 장착 {0}/{1}척",[bonus.equippedShipCount,bonus.shipCount])}</summary>
  <p>{uiText("부품은 함선별로 합산합니다. 척당 일반 보너스 최대 1%p, 해적 추가 최대 0.3%p이며, 10척 합계 최대 13%p입니다. 최고급 일반 승전상을 1척에 장착하면 +1%p, 10척이면 +10%p입니다.")}</p>
  <p>{uiText("일반 함포·돛은 포격·속도로 전투력에 반영합니다. 승전상과 해적 부품에 명시된 승리·점령 보너스는 해당 판정에 한 번만 더합니다. 창고·예비선·다른 함대 장비는 제외합니다.")}</p>
  <div className="portfolio-scroll"><table><thead><tr><th>{uiText("함선")}</th><th>{uiText("부품·등급")}</th><th>{uiText("해전 기여")}</th><th>{uiText("점령 기여")}</th></tr></thead><tbody>{bonus.ships.map(ship=><tr key={ship.id}><td>{uiName(ship.name)}</td><td>{uiText(ship.items.length?ship.items.map(item=><span key={item.id}>{uiMessage("{0} · {1}등급",[item.name,item.tier])}</span>):'미장착')}</td><td>{uiText(points(ship.victory))}</td><td>{uiText(points(ship.assault))}</td></tr>)}</tbody></table></div>
  <p>{uiText("직접 확률 보너스는 함대 지휘 제독 1명의 유효 장비만 적용합니다. 일반 4슬롯 최대 5%p, 해적 추가 최대 1%p입니다. 다른 승선 제독의 포격 보조 등 능력치는 해당 함선에 반영합니다.")}</p>
  {uiText(bonus.admirals.length>0&&<div className="portfolio-scroll"><table><thead><tr><th>{uiText("제독")}</th><th>{uiText("유효 장비")}</th><th>{uiText("역할")}</th><th>{uiText("해전 기여")}</th><th>{uiText("점령 기여")}</th></tr></thead><tbody>{bonus.admirals.map(admiral=><tr key={admiral.id}><td>{uiName(admiral.name)}</td><td>{uiText(admiral.items.length?admiral.items.map(item=><span key={item.id}>{uiName(item.name)}</span>):'미착용·레벨 미달')}</td><td>{uiText(admiral.chanceWeight?'함대 지휘':'승선')}</td><td>{uiText(points(admiral.victory*admiral.chanceWeight))}</td><td>{uiText(points(admiral.assault*admiral.chanceWeight))}</td></tr>)}</tbody></table></div>)}
  <p>{uiMessage("해전: 부품 {0} + 제독 {1} = ",[points(bonus.partsVictory),points(bonus.admiralVictory)])}<b>{uiText(points(bonus.victory))}</b>.<br/>{uiMessage("점령: 부품 {0} + 제독 {1} = ",[points(bonus.partsAssault),points(bonus.admiralAssault)])}<b>{uiText(points(bonus.assault))}</b>{uiText(". 장비 총합 최대 19%p.")}</p>
  <p>{uiText("장비 1~2 / 3~4 / 5~6 / 7~8 / 9~10등급이 다섯 보너스 구간에 대응합니다. 최종 승률은 해전 5~95%, 항구 공격 1~95%입니다. 강적 토벌은 승률 추첨 없이 누적 피해를 평가합니다.")}</p>
 </details>;
}
export function NavalChanceDetails({bonus,chance,odds}:{player:number;enemy:number;bonus:CombatChanceBonus;chance:number;odds?:CombatOdds}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 return <div className="combat-chance-details">{uiText(odds?<p>{uiMessage("전투력 기준 {0} · 부품 {1} · 지휘 제독 {2} · 국적 {3} · 상대 방어 {4} · 사략 허가 {5} → ",[pct(odds.base),points(bonus.parts),points(bonus.admirals),points(odds.national),points(-odds.defense),points(odds.privateer??0)])}<b>{uiMessage("최종 승률 {0}",[pct(chance)])}</b>{uiText(" · 5~95% 범위")}</p>:<p>{uiText("교전 시작 시 저장된 승률 ")}<b>{uiText(pct(chance))}</b>{uiMessage(" · 당시 장비 보너스 {0}",[points(bonus.total)])}</p>)}<p>{uiText("장비·국적 효과와 난수는 교전 시작 시 확정합니다. 일제사격은 전투력만 높이며, 즉시 종료와 일반 연출은 같은 승패·보상·피해를 적용합니다.")}</p></div>;
}
