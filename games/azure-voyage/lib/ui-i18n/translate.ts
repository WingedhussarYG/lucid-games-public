import catalog from './catalog.json';
import {DEFAULT_UI_LOCALE,type UiLocale} from './locales';
const locales=['en-GB','es-ES','ja-JP','zh-CN','de-DE','fr-FR'] as const;
const entries=catalog as Record<string,string[]>;
const escape=(s:string)=>s.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
const korean=/[가-힣ㄱ-ㅎㅏ-ㅣ]/;
const placeholders=/\{(\d+)\}/g;
const noNames:ReadonlySet<string>=new Set();
type Pattern={key:string;literals:string[];ids:number[];weight:number;anchor:string};
const patterns:Pattern[]=Object.keys(entries).filter(key=>/\{\d+\}/.test(key)).map(key=>{
 const literals:string[]=[],ids:number[]=[];let at=0;
 for(const m of key.matchAll(placeholders)){literals.push(key.slice(at,m.index));ids.push(Number(m[1]));at=m.index!+m[0].length;}literals.push(key.slice(at));
 return {key,literals,ids,weight:literals.join('').length,anchor:[...literals].sort((a,b)=>b.length-a.length)[0]};
}).filter(p=>p.weight>=1).sort((a,b)=>b.weight-a.weight);
const fragmentPatterns=new Map<string,Pattern[]>();
for(const p of patterns)if(p.literals[0]&&p.weight>=6){const first=p.literals[0][0],list=fragmentPatterns.get(first)??[];list.push(p);fragmentPatterns.set(first,list);}
// Literal matching with a fixed search budget, rather than unbounded wildcard
// regular expressions. Long dynamic log messages cannot monopolise the UI thread.
function matchPattern(source:string,p:Pattern):string[]|undefined{
 if(!source.includes(p.anchor)||!source.startsWith(p.literals[0])||!source.endsWith(p.literals.at(-1)!))return;
 let budget=160;const failed=new Set<string>();
 function match(index:number,at:number):string[]|undefined{
  if(--budget<0)return;
  if(index===p.ids.length)return at===source.length?[]:undefined;
  const state=`${index}:${at}`;if(failed.has(state))return;
  const literal=p.literals[index+1];
  // Percentage fields contain a number, never another joined description.
  // Without this guard, a short `+{0}%` template can swallow several effects.
  const valid=(value:string)=>!literal.startsWith('%')||/^[+−-]?\d[\d.,\u00a0\u202f ]*$/.test(value);
  if(index===p.ids.length-1){const end=source.length-literal.length;if(end<at)return;const value=source.slice(at,end);return valid(value)?[value]:undefined;}
  if(!literal){
   // Older server journals contain adjacent fields (enemy + encounter status,
   // or sign + amount). Split only at a known value, with the same fixed budget.
   const next=p.literals.slice(index+2).find(Boolean),end=next?source.indexOf(next,at):source.length;
   if(end<at)return;
   const known=(value:string)=>!!entries[value]||/^[+−-]?[\d.,]+$/.test(value);
   const boundaries:number[]=[];
   for(let split=at;split<=end;split++)if(known(source.slice(split,end)))boundaries.push(split);
   for(let split=end;split>=at;split--)if(known(source.slice(at,split))&&!boundaries.includes(split))boundaries.push(split);
   for(const split of boundaries){if(budget<=0)break;const rest=match(index+1,split);if(rest)return [source.slice(at,split),...rest];}
   failed.add(state);return;
  }
  let end=source.indexOf(literal,at);
  while(end!==-1&&budget>0){const value=source.slice(at,end);if(valid(value)){const rest=match(index+1,end+literal.length);if(rest)return [value,...rest];}end=source.indexOf(literal,end+1);}
  failed.add(state);return;
 }
 return match(0,p.literals[0].length);
}
export function messagePattern(source:string,locale:UiLocale){if(locale===DEFAULT_UI_LOCALE)return source;return entries[source]?.[locales.indexOf(locale as typeof locales[number])]||source;}
export function formatUiText(source:string,values:readonly unknown[],locale:UiLocale,names:ReadonlySet<string>=noNames):string{
 return messagePattern(source,locale).replace(placeholders,(_,id)=>{const value=values[Number(id)];if(value===undefined||value===null||value===false)return '';return typeof value==='string'?(names.has(value)?value:translateUiText(value,locale,0,names)):String(value);});
}
const literals=Object.keys(entries).filter(k=>korean.test(k)&&!k.includes('{')&&k.trim()===k&&k.length>=2).sort((a,b)=>b.length-a.length);
const glossary=literals.length?new RegExp(literals.map(escape).join('|'),'g'):null;
const cache=new Map<string,string>();
const namedCaches=new WeakMap<ReadonlySet<string>,Map<string,string>>();
export function translateUiText(source:string,locale:UiLocale,depth=0,names:ReadonlySet<string>=noNames):string{
 if(locale===DEFAULT_UI_LOCALE||!source||depth>7)return source;
 const direct=messagePattern(source,locale);if(direct!==source)return direct;
 if(names.has(source)||!korean.test(source))return source;
 const key=locale+'\0'+source;
 let activeCache=cache;
 if(names.size){let existing=namedCaches.get(names);if(!existing){existing=new Map();namedCaches.set(names,existing);}activeCache=existing;}
 if(activeCache.has(key))return activeCache.get(key)!;
 const recurse=(text:string)=>names.has(text)?text:translateUiText(text,locale,depth+1,names);
 function translate(){
  // Server receipts reuse journal text. Keep the entire action together before
  // trying generic multi-column templates, whose dots also occur inside actions.
  const journal=/^(\d[\d,.]*)일 · ([\s\S]+)$/.exec(source);
  if(journal){
   for(const p of patterns){
    if(!p.key.startsWith('{0}일 · ')||p.weight<=7)continue;
    const values=matchPattern(source,p);
    if(values)return formatUiText(p.key,p.ids.reduce((out,id,i)=>(out[id]=recurse(values[i]),out),[] as string[]),locale,names);
   }
   return formatUiText('{0}일 · {1}',[journal[1],recurse(journal[2])],locale,names);
  }
  for(const p of patterns){if(p.weight<6)continue;const values=matchPattern(source,p);if(values)return formatUiText(p.key,p.ids.reduce((out,id,i)=>(out[id]=recurse(values[i]),out),[] as string[]),locale,names);}
  // Short, complete labels still outrank separator splitting. Restrict numeric
  // suffixes to numbers so a unit template cannot swallow a whole sentence.
  for(const p of patterns){if(!['{0}위','{0} · {1}곳','{0}회차 · {1}','강적 · {0}'].includes(p.key))continue;const values=matchPattern(source,p);if(!values)continue;
   if(p.ids.length===1&&p.literals[0]===''&&!/^[+−-]?\d[\d.,\u00a0\u202f ]*$/.test(values[0]))continue;
   return formatUiText(p.key,p.ids.reduce((out,id,i)=>(out[id]=recurse(values[i]),out),[] as string[]),locale,names);
  }
  const trimmed=source.trim();if(trimmed!==source){const at=source.indexOf(trimmed);return source.slice(0,at)+recurse(trimmed)+source.slice(at+trimmed.length);}
  if(/[.!?]$/.test(source)){const body=source.slice(0,-1),translated=recurse(body);if(translated!==body)return translated+source.slice(-1);}
  // A middle dot inside a historical name is part of that name.
  const parts=source.split(/(\s+·\s+|\n|, )/);
  if(parts.length>1){
   // Repeated unrecognised fragments must not scan the same templates again
   // for every separator. Keep this per-message memo small, including misses.
   const memo=new Map<string,string>();
   const fragment=(group:string)=>{
    const cached=memo.get(group);if(cached!==undefined)return cached;
    let text=messagePattern(group,locale);
    if(text===group)for(const p of fragmentPatterns.get(group[0])??[]){const values=matchPattern(group,p);if(values){text=formatUiText(p.key,p.ids.reduce((out,id,i)=>(out[id]=recurse(values[i]),out),[] as string[]),locale,names);break;}}
    if(memo.size<256)memo.set(group,text);return text;
   };
   let output='';for(let at=0;at<parts.length;){let found=false;for(let end=Math.min(parts.length,at+15);end>at+1;end--){const group=parts.slice(at,end).join(''),text=fragment(group);if(text!==group){output+=text;at=end;found=true;break;}}if(!found){output+=at%2?parts[at]:recurse(parts[at]);at++;}}return output;
  }
  const parenthesised=source.replace(/\(([^()]*)\)/g,(_,inside)=>`(${recurse(inside)})`);
  const units=parenthesised.replace(/([\d.,]+)(초|분|시간|일|개|척|명|장|등급)/g,(_,value,unit)=>formatUiText(`{0}${unit}`,[value],locale,names));
  let value=glossary?units.replace(glossary,key=>messagePattern(key,locale)):units;
  if(!korean.test(value))return value;
  for(const p of patterns){if(p.weight>=6)continue;const values=matchPattern(source,p);if(values)return formatUiText(p.key,p.ids.reduce((out,id,i)=>(out[id]=recurse(values[i]),out),[] as string[]),locale,names);}
  return source;
 }
 const result=translate();if(activeCache.size>=12000)activeCache.delete(activeCache.keys().next().value!);activeCache.set(key,result);return result;
}
export const numberForLocale=(value:number,locale:UiLocale)=>new Intl.NumberFormat(locale).format(value);
export function matchesUiSearch(query:string,values:readonly unknown[],locale:UiLocale){const normalise=(v:string)=>v.toLocaleLowerCase(locale).normalize('NFKD').replace(/\p{M}/gu,'');const needle=normalise(query.trim());return !needle||values.some(v=>typeof v==='string'&&[v,translateUiText(v,locale)].some(text=>normalise(text).includes(needle)));}
