import {useUiLocale} from '@/components/i18n/locale-provider';
import {Flag,Shield} from 'lucide-react';
import flags from '@/lib/historical-flags.json';
export function NationFlag({nation,caption=false}:{nation:string;caption?:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();const data=flags[(nation==='한국'?'조선':nation) as keyof typeof flags];return <span className="nation-flag">{uiText(data?<img src={data.file} alt={uiText(data.labelKo)} title={uiText(data.labelKo)}/>:nation==='집행 전단'?<Shield aria-label={uiText("집행 전단 상징")}/>:<Flag aria-label={uiText("독립 항해자")}/>)}{uiText(caption&&<small>{uiText(data?.labelKo??(nation==='집행 전단'?'집행 전단':'독립 항해자'))}</small>)}</span>;}
export function FlagCredits(){const {t}=useUiLocale();return <details className="flag-credits"><summary>{t("항구 신호기")}</summary>{Object.keys(flags).map(n=><p key={n}><NationFlag nation={n}/> {t(n)}</p>)}</details>;}
