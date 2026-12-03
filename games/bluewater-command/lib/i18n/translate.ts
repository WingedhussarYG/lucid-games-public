import {LOCALES,type Locale} from './locales';
import {MESSAGE_ROWS} from './messages';
import {NAME_ROWS} from './names';
const languages=LOCALES.slice(1).map(l=>l.id);
const tables=new Map<Locale,Map<string,string>>();
for(const locale of languages)tables.set(locale,new Map());
for(const row of [...NAME_ROWS,...MESSAGE_ROWS])for(let i=0;i<languages.length;i++)if(row[i+1])tables.get(languages[i])!.set(row[0],row[i+1]);
const escape=(s:string)=>s.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
const templateKeys=[...new Set([...tables.values()].flatMap(t=>[...t.keys()]))].filter(k=>/\{\d+\}/.test(k)).sort((a,b)=>b.replace(/\{\d+\}/g,'').length-a.replace(/\{\d+\}/g,'').length);
const templates=templateKeys.map(key=>{const slots:number[]=[];let cursor=0,pattern='';for(const m of key.matchAll(/\{(\d+)\}/g)){pattern+=escape(key.slice(cursor,m.index))+'(.+?)';slots.push(Number(m[1]));cursor=m.index!+m[0].length;}pattern+=escape(key.slice(cursor));return {key,slots,regex:new RegExp('^'+pattern+'$')};});
const terms=[...new Set([...tables.values()].flatMap(t=>[...t.keys()]))].filter(k=>!k.includes('{')).sort((a,b)=>b.length-a.length);
// Whole Korean words only: a status such as "· 나" must not replace the
// beginning of a port name such as "· 나가사키" in a combined label.
const termRegex=new RegExp('(?<![가-힣])(?:'+terms.map(escape).join('|')+')(?![가-힣])','g');
const cache=new Map<string,string>();
function core(source:string,locale:Locale,depth=0):string{
 const table=tables.get(locale);if(!table)return source;const exact=table.get(source);if(exact!==undefined)return exact;
 if(depth<4)for(const item of templates){const match=item.regex.exec(source),target=table.get(item.key);if(match&&target){const args:Record<number,string>={};item.slots.forEach((slot,i)=>args[slot]=core(match[i+1],locale,depth+1));return target.replace(/\{(\d+)\}/g,(_,slot)=>args[Number(slot)]??'');}}
 return source.replace(termRegex,part=>table.get(part)||part);
}
export function translate(text:string,locale:Locale):string{
 if(locale==='ko-KR'||(!/[가-힣]/.test(text)&&!tables.get(locale)?.has(text.trim())))return text;
 const key=locale+'\u0000'+text,cached=cache.get(key);if(cached!==undefined)return cached;
 const normal=text.replace(/\s+/g,' ').trim(),translated=core(normal,locale),result=(/^\s/.test(text)?' ':'')+translated+(/\s$/.test(text)?' ':'');
 if(cache.size>=4096)cache.delete(cache.keys().next().value!);cache.set(key,result);return result;
}
export function searchTranslated(text:string,query:string,locale:Locale){return (text+' '+translate(text,locale)).toLocaleLowerCase(locale).includes(query.toLocaleLowerCase(locale));}
