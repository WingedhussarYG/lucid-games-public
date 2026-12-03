'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useEffect,useState} from 'react';
import type {Action,Game} from '@/lib/game';
import {languageBlocked} from '@/lib/languages';
import {facilitiesBlocked} from '@/lib/nations';
import {workReadyAt} from '@/lib/port-services';
import {durationLabel} from '@/lib/ships';

export function PortWorkButton({s,serverOffset,disabled,act,className}:{s:Game;serverOffset:number;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>;className?:string}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [time,setTime]=useState(Date.now());
 useEffect(()=>{const timer=setInterval(()=>setTime(Date.now()),1000);return()=>clearInterval(timer);},[]);
 const remaining=Math.max(0,workReadyAt(s)-Math.max(time+serverOffset,s.lastWorkAt??0)),seconds=Math.ceil(remaining/1000),hours=Math.floor(seconds/3600);
 const wait=hours>0?`${hours}시간 ${Math.floor(seconds%3600/60)}분`:durationLabel(seconds);
 return <button className={className} disabled={disabled||remaining>0||languageBlocked(s)||facilitiesBlocked(s)} onClick={()=>act({type:'work'})}>{uiText("도시 일손 돕기 ")}<small>{uiText(remaining>0?`다음 수행까지 ${wait}`:'120 D · 식량·식수 +5 · 수행 후 24시간 대기')}</small></button>;
}
