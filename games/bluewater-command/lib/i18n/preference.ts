import {LANGUAGE_COOKIE,validLocale,type Locale} from './locales';

/** Presentation preference only: never writes account progress or battle state. */
export function saveLanguage(value:unknown):Locale{
 const locale=validLocale(value);
 document.documentElement.lang=locale;
 try{document.cookie=`${LANGUAGE_COOKIE}=${locale}; Path=/; Max-Age=31536000; SameSite=Lax`;}catch{/* Embedded browsers may restrict cookies. */}
 try{localStorage.setItem(LANGUAGE_COOKIE,locale);}catch{/* Cookies still retain the preference. */}
 return locale;
}

export function readLanguage(fallback:Locale):Locale{
 try{
  const saved=document.cookie.split(';').map(c=>c.trim()).find(c=>c.startsWith(LANGUAGE_COOKIE+'='))?.split('=')[1];
  if(saved&&validLocale(saved)===saved)return validLocale(saved);
 }catch{/* Fall back to browser storage when cookies are unavailable. */}
 try{const saved=localStorage.getItem(LANGUAGE_COOKIE);if(saved&&validLocale(saved)===saved)return validLocale(saved);}catch{}
 return fallback;
}
