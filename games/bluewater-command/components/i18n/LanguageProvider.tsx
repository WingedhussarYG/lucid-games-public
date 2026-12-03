'use client';
import {createContext,useContext,useEffect,useMemo,useState,type ReactNode} from 'react';
import {DEFAULT_LOCALE,type Locale} from '@/lib/i18n/locales';
import {readLanguage,saveLanguage} from '@/lib/i18n/preference';
import {translate} from '@/lib/i18n/translate';
const Context=createContext({locale:DEFAULT_LOCALE,setLocale:(_locale:Locale)=>{}});
export function useLanguage(){return useContext(Context);}
export default function LanguageProvider({initialLocale,children}:{initialLocale:Locale;children:ReactNode}){
 const [locale,setLanguage]=useState(initialLocale);
 useEffect(()=>{setLanguage(readLanguage(initialLocale));},[initialLocale]);
 const value=useMemo(()=>({locale,setLocale:(next:Locale)=>setLanguage(saveLanguage(next))}),[locale]);
 useEffect(()=>{document.documentElement.lang=locale;document.title=translate('대양 함대',locale)+' | Bluewater Command';},[locale]);
 return <Context.Provider value={value}>{children}</Context.Provider>;
}
