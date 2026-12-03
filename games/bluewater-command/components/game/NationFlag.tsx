'use client';
import {useLanguage} from '@/components/i18n/LanguageProvider';
import {translate} from '@/lib/i18n/translate';
import {NATIONS} from '@/lib/naval';

export default function NationFlag({nation}:{nation:string}) {
 const {locale}=useLanguage();
 const country=NATIONS[nation];
 if(!country)return null;
 const label=translate(nation==='CW'?'호주 국기':`${country.name} 국기`,locale);
 return country.flag.startsWith('/')
  ? <img className="nation-flag" src={country.flag} alt={label} title={label} width={32} height={16}/>
  : <span className="nation-flag-emoji" role="img" aria-label={label} title={label}>{country.flag}</span>;
}
