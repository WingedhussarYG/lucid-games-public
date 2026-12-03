'use client';
import {createContext,useContext,useEffect,useMemo,useState,cloneElement,isValidElement,type ReactNode,type ReactElement} from 'react';
import {languageOptions,LOCALE_STORAGE_KEY,isLocale,readLocalePreference,writeLocalePreference,type Locale} from '@/lib/i18n/locales';
import {translate} from '@/lib/i18n/translate';
const LanguageContext=createContext<{locale:Locale;setLocale:(locale:Locale)=>void}>({locale:'ko',setLocale:()=>{}});
const PreservedNamesContext=createContext<ReadonlySet<string>>(new Set());
export function PreserveNames({names,children}:{names:string[];children:ReactNode}){const key=JSON.stringify(names.filter(Boolean)),value=useMemo<ReadonlySet<string>>(()=>new Set(JSON.parse(key)),[key]);return <PreservedNamesContext.Provider value={value}>{children}</PreservedNamesContext.Provider>;}
export function LanguageProvider({children,initialLocale='ko'}:{children:ReactNode;initialLocale?:Locale}){
 const [locale,setCurrent]=useState<Locale>(initialLocale);
 useEffect(()=>{
  setCurrent(readLocalePreference());
  const sync=(event:StorageEvent)=>{if(event.key===LOCALE_STORAGE_KEY)setCurrent(isLocale(event.newValue)?event.newValue:'ko');};
  window.addEventListener('storage',sync);return()=>window.removeEventListener('storage',sync);
 },[]);
 useEffect(()=>{document.documentElement.lang=locale;document.title=locale==='ko'?'신성 연대기 · Chronica Divina':'Chronica Divina';},[locale]);
 const value=useMemo(()=>({locale,setLocale:(next:Locale)=>{if(!isLocale(next))return;setCurrent(next);writeLocalePreference(next);}}),[locale]);
 return <LanguageContext.Provider value={value}>{children}</LanguageContext.Provider>;
}
export const useLanguage=()=>useContext(LanguageContext);
export function LanguagePicker(){const {locale,setLocale}=useLanguage();return <label className="language-picker" translate="no"><span>Languages</span><select className="choice language-select" aria-label="Languages" value={locale} onChange={e=>{if(isLocale(e.target.value))setLocale(e.target.value);}}>{languageOptions.map(option=><option key={option.value} value={option.value} lang={option.value}>{option.label}</option>)}</select></label>;}
// User-entered names and codes are never passed through the message catalogue.
export function UserText({children}:{children:ReactNode}){return <>{children}</>;}
const attributes=['title','aria-label','aria-description','placeholder','alt','label'] as const;
export function localiseNodes(node:ReactNode,locale:Locale,preserved:ReadonlySet<string>=new Set()):ReactNode{
 if(typeof node==='string')return translate(node,locale,0,preserved);
 if(typeof node==='number'||node==null||typeof node==='boolean')return node;
 if(Array.isArray(node)){
  const result:ReactNode[]=[];
  for(let i=0;i<node.length;i++){
   const child=node[i];
   if(typeof child==='string'||typeof child==='number'){
    let text=String(child),count=1;
    while(i+1<node.length&&(typeof node[i+1]==='string'||typeof node[i+1]==='number')){text+=node[++i];count++;}
    result.push(translate(text,locale,0,preserved));
    // Keep React's child positions stable when changing language.
    for(let j=1;j<count;j++)result.push('');
   }else{const translated=localiseNodes(child,locale,preserved);result.push(isValidElement(translated)&&translated.key==null?cloneElement(translated,{key:'locale-'+i}):translated);}
  }
  return result;
 }
 if(!isValidElement(node))return node;
 const element=node as ReactElement<Record<string,unknown>>;
 if(element.type===UserText||element.props.translate==='no'||element.props['data-localise']==='no')return node;
 const props:Record<string,unknown>={};
 for(const key of attributes)if(typeof element.props[key]==='string')props[key]=translate(element.props[key] as string,locale,0,preserved);
 if('children' in element.props)props.children=localiseNodes(element.props.children as ReactNode,locale,preserved);
 return cloneElement(element,props);
}
// This is a React rendering boundary, not a DOM mutation observer. React retains
// ownership of text nodes, focus, events and game component state during switches.
export function Localise({children}:{children:ReactNode}){const {locale}=useLanguage(),names=useContext(PreservedNamesContext);return <>{localiseNodes(children,locale,names)}</>;}
export function LocalisedText({text}:{text:string}){const {locale}=useLanguage(),names=useContext(PreservedNamesContext);return <>{translate(text,locale,0,names)}</>;}

export function useTranslator(){const {locale}=useLanguage(),names=useContext(PreservedNamesContext);return (text:string)=>translate(text,locale,0,names);}
