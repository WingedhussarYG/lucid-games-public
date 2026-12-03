'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useEffect,useState} from 'react';
import type {Action} from '@/lib/game';
export function ShipNameEditor({id,name,act,disabled=false}:{id:string;name:string;disabled?:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [draft,setDraft]=useState<string|null>(null),[saving,setSaving]=useState(false);
 useEffect(()=>setDraft(null),[id,name]);
 const value=draft??uiName(name);
 return <form className="ship-name-editor" onSubmit={async e=>{e.preventDefault();if(disabled||saving||draft===null||!value.trim()||value.trim()===name)return;setSaving(true);try{await act({type:'renameShip',hullId:id,name:value});}finally{setSaving(false);}}}><label htmlFor={`ship-name-${id}`}>{uiText("선박 이름 ")}<small>{uiText("무료 · 항해·파견 중에도 변경 가능")}</small></label><div><input id={`ship-name-${id}`} value={value} maxLength={24} onChange={e=>setDraft(e.target.value)} placeholder={uiText("선박 이름 1~24자")}/><button disabled={disabled||saving||draft===null||!value.trim()||value.trim()===name} type="submit">{uiText(saving?'저장 중':'이름 변경')}</button></div></form>;
}
