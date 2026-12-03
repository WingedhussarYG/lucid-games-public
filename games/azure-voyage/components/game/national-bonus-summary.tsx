import {useUiLocale} from '@/components/i18n/locale-provider';
import type {Game} from '@/lib/game';
import type {Nation} from '@/lib/nations';
import {nationalBonuses,nationalEffectText,nationalMasteryUnlocked} from '@/lib/national-bonuses';
import {accountLevel,MAX_ACCOUNT_LEVEL} from '@/lib/account-level';
export function NationalBonusSummary({s,nation=s.nationality,preview=false}:{s:Game;nation?:Nation;preview?:boolean}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const bonus=nationalBonuses[nation],unlocked=nationalMasteryUnlocked(s);
 if(!bonus.base&&!bonus.mastery)return <div className="national-bonus-summary"><p>{uiText("효과 없음")}</p></div>;
 return <div className="national-bonus-summary"><p>{uiText(bonus.description)}</p><p><b>{uiText("기본 효과")}</b> · {uiText(nationalEffectText(bonus.base))}</p><p><b>{uiMessage("Lv.{0} 추가 효과",[MAX_ACCOUNT_LEVEL])}</b> · {uiText(nationalEffectText(bonus.mastery))}{uiText(bonus.masteryExtra?` · ${nationalEffectText(bonus.masteryExtra)}`:"")}<br/><small>{uiText(preview?(unlocked?'이 국적 선택 시 두 효과 모두 적용':`선단 Lv.${MAX_ACCOUNT_LEVEL}에서 기본 효과에 추가`):(unlocked?'두 효과 모두 적용 중':`해금 전 · 현재 선단 Lv.${accountLevel(s)}`))}</small></p></div>;
}
