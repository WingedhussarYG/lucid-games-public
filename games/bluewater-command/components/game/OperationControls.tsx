'use client';
import Localised from '@/components/i18n/Localised';

import {Select,SelectTrigger,SelectValue,SelectContent,SelectItem} from '@/components/ui/select';
import {CLASSES,type Ship} from '@/lib/naval';

export function Choice({label,value,onChange,options,disabled=false}:{label:string;value:string;onChange:(value:string)=>void;options:{value:string;label:string;disabled?:boolean}[];disabled?:boolean}){
 return <Localised><label className="op-choice"><span>{label}</span><Select value={value||'none'} onValueChange={v=>onChange(v==='none'?'':v)} disabled={disabled}><SelectTrigger aria-label={label}><SelectValue placeholder="선택하십시오"/></SelectTrigger><SelectContent><SelectItem value="none">선택하십시오</SelectItem>{options.map(o=><SelectItem value={o.value} key={o.value} disabled={o.disabled}>{o.label}</SelectItem>)}</SelectContent></Select></label></Localised>;
}
export const timeLeft=(ms:number)=>ms<=0?'귀환 완료':`${Math.floor(ms/3600000)}시간 ${Math.floor(ms/60000)%60}분 ${Math.floor(ms/1000)%60}초`;
export const shipLabel=(s:Ship)=>`${s.era==='historical'?'역사':'현대'} · T${s.tier} ${s.name} · ${CLASSES[s.classId].name}`;
