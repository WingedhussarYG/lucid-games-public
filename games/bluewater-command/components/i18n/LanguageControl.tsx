'use client';
import {Globe2} from 'lucide-react';
import {LOCALES,validLocale} from '@/lib/i18n/locales';
import {useLanguage} from './LanguageProvider';
export default function LanguageControl(){const {locale,setLocale}=useLanguage();return <label className="language-control" translate="no"><Globe2 size={17} aria-hidden="true"/><span>Languages</span><select aria-label="Languages" value={locale} onChange={e=>setLocale(validLocale(e.target.value))}>{LOCALES.map(l=><option value={l.id} lang={l.id} key={l.id}>{l.label}</option>)}</select></label>;}
