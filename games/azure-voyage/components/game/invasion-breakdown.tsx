import {useUiLocale} from '@/components/i18n/locale-provider';
import type {invasionQuote} from '@/lib/occupations';
import {CombatEquipmentDetails} from './combat-equipment';
type Quote=ReturnType<typeof invasionQuote>;
const pct=(n:number)=>`${(n*100).toFixed(2)}%`,points=(n:number)=>`${n>=0?'+':''}${(n*100).toFixed(2)}%p`;
export function InvasionBreakdown({q}:{q:Quote}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 return <div className="invasion-breakdown">
  <p>{uiMessage("공격 전투력 {0} / 항구 방어력 {1} → ",[q.attackPower.toLocaleString(uiLocale),Math.round(q.defensePower).toLocaleString(uiLocale)])}<b>{uiMessage("기본 확률 {0}",[pct(q.baseChance)])}</b></p>
  <dl className="invasion-terms"><div><dt>{uiText("함선 부품 · 최대 10척 합산")}</dt><dd>{uiText(points(q.equipment.partsAssault))}</dd></div><div><dt>{uiText("함대 지휘 제독 장비")}</dt><dd>{uiText(points(q.equipment.admiralAssault))}</dd></div><div><dt>{uiText("국적 공격 보너스")}</dt><dd>{uiText(points(q.national))}</dd></div><div><dt>{uiText("상대 국적 방어")}</dt><dd>{uiText(points(-q.nationalDefense))}</dd></div><div><dt>{uiMessage("대기 함대 {0}개 × 5%p",[q.standbyNames.length])}</dt><dd>{uiText(points(q.standby))}</dd></div><div><dt>{uiText("인근 자국 함대 징발")}</dt><dd>{uiText(points(q.bonus))}</dd></div><div><dt>{uiText("사략 허가 · 징발과 중첩 불가")}</dt><dd>{uiText(points(q.privateerBonus))}</dd></div></dl>
  <p>{uiMessage("합계 {0} · 1~95% 제한 후 사략 허가 최대 +3%p (최종 95%까지) → ",[pct(q.unclamped)])}<strong>{uiMessage("최종 성공 확률 {0}",[pct(q.chance)])}</strong></p>
  <p>{uiMessage("영지국 투자 방어 {0} · 타국 투자 방어 약화 {1}는 기준 항구 방어력에 반영돼 있습니다.",[points(-q.defense.defense),points(q.defense.sabotage)])}</p>
  <p>{uiMessage("지원 대기 함대: {0}. 직접 공격·파견·전투 중인 함대와 빈 함대, 선원·내구도 부족 함대는 제외합니다. 최대 4개 함대 +20%p를 공격 시작 시 확정하며 전투 종료까지 지원 함대의 편성·파견·해체를 잠급니다.",[q.standbyNames.length?q.standbyNames.join(' · '):'없음'])}</p>
  <CombatEquipmentDetails bonus={q.equipment}/><details className="invasion-readiness"><summary>{uiText("기준 함대와 함선별 준비 상태")}</summary>
   <p>{uiText("기준은 20등급 열두째 선거 10척, 일반 10등급 함포·돛·승전상, 선체·선원 100%, 기본 지휘 제독 Lv.1입니다. 제독 장비·추가 항해사·국적·지원 효과가 없을 때, 투자 보정 전 소형 70%·중형 50%·대형 20%를 재현합니다.")}</p>
   <p>{uiText("이 기준에는 일반 부품 +10%p가 이미 포함됩니다. 부품 가산 전 목표인 60%·40%·10%로 방어력을 교정하고 실제 함대 전투력과 비교합니다. 준비도는 기준 10척 대비 상태를 설명하며 성공률에 다시 곱하지 않습니다.")}</p>
   <div className="portfolio-scroll"><table><thead><tr><th>{uiText("함선")}</th><th>{uiText("장착 등급")}</th><th>{uiText("선체")}</th><th>{uiText("선원")}</th><th>{uiText("전투력")}</th></tr></thead><tbody>{q.ships.map(h=><tr key={h.id}><td>{uiName(h.name)}<small>{uiMessage("{0}등급",[h.tier])}</small></td><td>{uiMessage("대포 {0} · 돛 {1} · 선수상 {2}",[h.cannon,h.sail,h.figurehead])}</td><td>{uiText(h.hp)}/{uiText(h.maxHP)}<small>{uiText(pct(h.hpRatio))}</small></td><td>{uiText(h.crew)}/{uiText(h.maxCrew)}<small>{uiText(pct(h.crewRatio))}</small></td><td>{uiText(Math.round(h.power).toLocaleString(uiLocale))}</td></tr>)}</tbody></table></div>
   <p>{uiMessage("기준 10척 대비 함선 준비도 {0}. 전투력은 부품·능력치·국적 효과를 반영하고, 명시된 점령 보너스만 별도로 더합니다.",[pct(q.quality)])}</p>
  </details>
 </div>;
}
