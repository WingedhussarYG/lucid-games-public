'use client';
import {createContext,useCallback,useContext,useEffect,useMemo,useState,type ReactNode} from 'react';
import {DEFAULT_UI_LOCALE,UI_LOCALES,UI_LOCALE_STORAGE_KEY,isUiLocale,readUiLocale,saveUiLocale,type UiLocale} from '@/lib/ui-i18n/locales';
import {messagePattern,translateUiText,formatUiText,numberForLocale} from '@/lib/ui-i18n/translate';
type RawText={readonly kind:'raw-ui-text';readonly value:ReactNode};
export function rawUiText(value:ReactNode):RawText{return {kind:'raw-ui-text',value};}
const isRaw=(value:unknown):value is RawText=>!!value&&typeof value==='object'&&'kind' in value&&(value as RawText).kind==='raw-ui-text';
const noNames:ReadonlySet<string>=new Set();
function display<T>(value:T,locale:UiLocale,names:ReadonlySet<string>=noNames,preserve=false):T{
 if(typeof value==='string')return (preserve&&names.has(value)?value:translateUiText(value,locale,0,names)) as T;
 if(Array.isArray(value))return value.map(v=>display(v,locale,names,preserve)) as T;
 return value;
}
export function renderUiMessage(source:string,values:readonly (ReactNode|RawText)[],locale:UiLocale,names:ReadonlySet<string>=noNames):ReactNode{
 return messagePattern(source,locale).split(/(\{\d+\})/g).map(part=>{
  const match=/^\{(\d+)\}$/.exec(part);if(!match)return translateUiText(part,locale,0,names);
  const value=values[Number(match[1])];return isRaw(value)?value.value:display(value,locale,names,true);
 });
}
type LocaleContextValue={locale:UiLocale;setLocale:(locale:UiLocale)=>void;setProtectedNames:(names:string[])=>void;t:<T>(text:T)=>T;n:(text:string|undefined)=>string;f:(source:string,values:readonly unknown[])=>string;m:(source:string,values:readonly (ReactNode|RawText)[])=>ReactNode;number:(value:number)=>string};
const noop=()=>{};
const LocaleContext=createContext<LocaleContextValue>({locale:DEFAULT_UI_LOCALE,setLocale:noop,setProtectedNames:noop,t:v=>v,n:v=>v??'',f:(s,v)=>formatUiText(s,v,DEFAULT_UI_LOCALE),m:(s,v)=>renderUiMessage(s,v,DEFAULT_UI_LOCALE),number:n=>numberForLocale(n,DEFAULT_UI_LOCALE)});
export function UiLocaleProvider({children,initialLocale=DEFAULT_UI_LOCALE}:{children:ReactNode;initialLocale?:UiLocale}){
 const [locale,setCurrent]=useState<UiLocale>(initialLocale),[nameKey,setNameKey]=useState('[]');
 const setProtectedNames=useCallback((names:string[])=>setNameKey(JSON.stringify([...new Set(names.filter(Boolean))].sort())),[]);
 const names=useMemo(()=>new Set<string>(JSON.parse(nameKey)),[nameKey]);
 useEffect(()=>{
  try{setCurrent(readUiLocale(window.localStorage));}catch{setCurrent(DEFAULT_UI_LOCALE);}
  const sync=(event:StorageEvent)=>{if(event.key===UI_LOCALE_STORAGE_KEY)setCurrent(isUiLocale(event.newValue)?event.newValue:DEFAULT_UI_LOCALE);};
  window.addEventListener('storage',sync);return()=>window.removeEventListener('storage',sync);
 },[]);
 const setLocale=useCallback((next:UiLocale)=>{if(!isUiLocale(next))return;setCurrent(next);try{saveUiLocale(window.localStorage,next);}catch{}},[]);
 useEffect(()=>{document.documentElement.lang=UI_LOCALES.find(item=>item.id===locale)!.lang;document.documentElement.dataset.uiLocale=locale;document.title=translateUiText('청해의 항로',locale)+' | '+translateUiText('항해 RPG',locale);},[locale]);
 const value=useMemo(()=>({locale,setLocale,setProtectedNames,t:<T,>(text:T)=>display(text,locale,names),n:(text:string|undefined)=>text?(names.has(text)?text:translateUiText(text,locale)):'' ,f:(source:string,values:readonly unknown[])=>formatUiText(source,values,locale,names),m:(source:string,values:readonly (ReactNode|RawText)[])=>renderUiMessage(source,values,locale,names),number:(n:number)=>numberForLocale(n,locale)}),[locale,setLocale,setProtectedNames,names]);
 return <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>;
}
export const useUiLocale=()=>useContext(LocaleContext);
export function UiText({children}:{children:ReactNode}){const {t}=useUiLocale();return <>{t(children)}</>;}
