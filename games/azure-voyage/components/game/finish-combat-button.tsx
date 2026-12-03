'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useRef,useState} from 'react';
import type {Action} from '@/lib/game';

type Props={kind:'battle'|'raid';encounterId:string;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>};
export function FinishCombatButton({kind,encounterId,disabled,act}:Props){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const lock=useRef(false),[pending,setPending]=useState(false);
 async function finish(){
  if(disabled||lock.current)return;
  lock.current=true;setPending(true);
  try{await act(kind==='raid'?{type:'raidFinish',contactId:encounterId}:{type:'combat',mode:'finish',contactId:encounterId});}
  finally{lock.current=false;setPending(false);}
 }
 return <button type="button" disabled={disabled||pending} aria-busy={pending} onClick={finish}>{uiText(pending?'결과 확인 중…':'즉시 종료 · 결과 확인')}</button>;
}
