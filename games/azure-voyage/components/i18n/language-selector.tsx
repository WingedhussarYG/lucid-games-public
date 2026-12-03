'use client';
import {Globe} from 'lucide-react';
import {useId} from 'react';
import {UI_LOCALES,isUiLocale} from '@/lib/ui-i18n/locales';
import {useUiLocale} from './locale-provider';
export function LanguageSelector({showNote=false}:{showNote?:boolean}){
 const {locale,setLocale,t}=useUiLocale(),id=useId();
 return <div className="ui-language-control"><label className="ui-language-selector" htmlFor={id}><Globe size={17} aria-hidden="true"/><span>Languages</span><select id={id} value={locale} aria-label={t('화면 언어 선택')} onChange={event=>{if(isUiLocale(event.target.value))setLocale(event.target.value);}}>{UI_LOCALES.map(item=><option key={item.id} value={item.id} lang={item.lang}>{item.name}</option>)}</select></label>{showNote&&<p className="ui-language-note">{t('이 브라우저에 저장됩니다. 화면 언어는 게임 내 언어 숙련도와 별개입니다.')}</p>}</div>;
}
