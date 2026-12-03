import {useUiLocale} from '@/components/i18n/locale-provider';
import type {Game} from '@/lib/game';
import {portNation} from '@/lib/nations';
import {investmentLeader} from '@/lib/national-investment';
import {NationFlag} from './nation-flag';
export function FreePortInvestment({s,port,now}:{s:Game;port:number;now:number}){
 const {t:uiText,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 if(portNation(port,s,now)!=='독립')return null;
 const leader=investmentLeader(s,port,now);
 return <div className="free-port-investment"><p><b>{uiText("투자 선두국")}</b> · {uiText(leader?<><NationFlag nation={leader.nation}/>{uiText(leader.nation)} · {uiText(leader.total.toLocaleString(uiLocale))}{uiText(" D")}</>:'없음')}</p><small>{uiText("국가별 플레이어 기여금과 자동 투자의 합산 순위 · 1분마다 갱신")}</small></div>;
}
