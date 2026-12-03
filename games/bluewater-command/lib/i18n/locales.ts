export const LOCALES=[{id:'ko-KR',label:'한국어'},{id:'en-GB',label:'English (UK)'},{id:'es-ES',label:'Español (España)'},{id:'ja-JP',label:'日本語'},{id:'zh-CN',label:'简体中文'},{id:'de-DE',label:'Deutsch'},{id:'fr-FR',label:'Français'}] as const;
export type Locale=typeof LOCALES[number]['id'];
export const LANGUAGE_COOKIE='bluewater-language';
export const DEFAULT_LOCALE:Locale='ko-KR';
export function validLocale(value:unknown):Locale{return LOCALES.some(l=>l.id===value)?value as Locale:DEFAULT_LOCALE;}
export function browserLocale():Locale{return typeof document==='undefined'?DEFAULT_LOCALE:validLocale(document.documentElement.lang);}
