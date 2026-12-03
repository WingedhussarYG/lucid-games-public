export const UI_LOCALES = [
  {id:'ko-KR',name:'한국어',lang:'ko'},
  {id:'en-GB',name:'English (UK)',lang:'en-GB'},
  {id:'es-ES',name:'Español (España)',lang:'es-ES'},
  {id:'ja-JP',name:'日本語',lang:'ja'},
  {id:'zh-CN',name:'简体中文',lang:'zh-Hans'},
  {id:'de-DE',name:'Deutsch',lang:'de'},
  {id:'fr-FR',name:'Français',lang:'fr'},
] as const;
export type UiLocale = typeof UI_LOCALES[number]['id'];
export const DEFAULT_UI_LOCALE:UiLocale='ko-KR';
export const UI_LOCALE_STORAGE_KEY='azure-voyage:ui-locale:v1';
export function isUiLocale(value:unknown):value is UiLocale{return UI_LOCALES.some(item=>item.id===value);}
export function readUiLocale(storage:Pick<Storage,'getItem'>|undefined):UiLocale{try{const value=storage?.getItem(UI_LOCALE_STORAGE_KEY);return isUiLocale(value)?value:DEFAULT_UI_LOCALE;}catch{return DEFAULT_UI_LOCALE;}}
export function saveUiLocale(storage:Pick<Storage,'setItem'>|undefined,locale:UiLocale){try{storage?.setItem(UI_LOCALE_STORAGE_KEY,locale);}catch{/* Restricted storage still permits changing this tab's display. */}}
