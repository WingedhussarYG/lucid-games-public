export const locales = ['ko', 'en-GB', 'es-ES', 'ja', 'zh-CN', 'de', 'fr'] as const;
export type Locale = typeof locales[number];
export const languageOptions = [
 {value:'ko',label:'한국어'},
 {value:'en-GB',label:'English (UK)'},
 {value:'es-ES',label:'Español (España)'},
 {value:'ja',label:'日本語'},
 {value:'zh-CN',label:'简体中文'},
 {value:'de',label:'Deutsch'},
 {value:'fr',label:'Français'},
];
export const LOCALE_STORAGE_KEY='chronica-divina:language';
export const isLocale=(value:unknown):value is Locale=>typeof value==='string'&&locales.includes(value as Locale);
export function readLocalePreference(storage?:Pick<Storage,'getItem'>):Locale{
 try{const value=(storage??window.localStorage).getItem(LOCALE_STORAGE_KEY);return isLocale(value)?value:'ko';}catch{return 'ko';}
}
export function writeLocalePreference(locale:Locale,storage?:Pick<Storage,'setItem'>):void{
 if(!isLocale(locale))return;
 try{(storage??window.localStorage).setItem(LOCALE_STORAGE_KEY,locale);}catch{}
}
