import {canonicalNationName} from './nation-names';
import {locales,type Locale} from './locales';
import {messages} from './messages';
const dictionaries=locales.map((_,column)=>new Map(messages.map(row=>[row[0],row[column]])));
const escape=(value:string)=>value.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
const patterns=messages.filter(row=>/\{\d+\}/.test(row[0])).map(row=>{
 const keys:number[]=[];let last=0,source='';for(const match of row[0].matchAll(/\{(\d+)\}/g)){source+=escape(row[0].slice(last,match.index))+'([\\s\\S]*?)';keys.push(+match[1]);last=match.index!+match[0].length;}source+=escape(row[0].slice(last));
 return {row,keys,pattern:new RegExp('^'+source+'$'),weight:row[0].replace(/\{\d+\}/g,'').length};
}).filter(p=>p.row[0].replace(/\{\d+\}/g,'').trim().length>=1).sort((a,b)=>b.weight-a.weight);
const emptyNames:ReadonlySet<string>=new Set();
const caches=new WeakMap<ReadonlySet<string>,Map<string,string>[]>();
// Only whole catalogue phrases are substituted. Names supplied by the player
// remain opaque even if they happen to equal a translated interface label.
const terms=[...new Set(messages.map(row=>row[0]).filter(s=>!/[{}\n]/.test(s)&&s.length>1))].sort((a,b)=>b.length-a.length);
const termPattern=new RegExp(terms.map(escape).join('|'),'g');
export function translate(source:string,locale:Locale,depth=0,preserved:ReadonlySet<string>=emptyNames):string{
 if(preserved.has(source.trim()))return source;
 source=canonicalNationName(source);
 if(locale==='ko'||!source)return source;const column=locales.indexOf(locale);if(column<1)return source;if(!/[가-힣]/.test(source)&&!dictionaries[column].has(source.trim()))return source;
 if(preserved.has(source.trim()))return source;
 let cache=caches.get(preserved);if(!cache){cache=locales.map(()=>new Map());caches.set(preserved,cache);}
 if(depth===0&&cache[column].has(source))return cache[column].get(source)!;
 const leading=source.match(/^\s*/)?.[0]??'',trailing=source.match(/\s*$/)?.[0]??'',text=source.trim();
 let result=dictionaries[column].get(text);
 if(result===undefined&&depth<6){for(const p of patterns){const match=p.pattern.exec(text);if(!match)continue;
 let invalid=false;
 for(const unit of p.row[0].matchAll(/\{(\d+)\}(?:일|분|초|척|기|개|장|억|곳|형|단계|등급|성계|행성|명|인|자리)/g)){
  const value=match[p.keys.indexOf(+unit[1])+1];if(!/^[+−-]?\d[\d,.]*$/.test(value))invalid=true;
 }
 // The ordinal prefix 제 takes a number only; a name such as 제니스리스 is not 제 + {0}.
 for(const ordinal of p.row[0].matchAll(/(?:^|[^가-힣])제\{(\d+)\}/g)){const value=match[p.keys.indexOf(+ordinal[1])+1];if(!/^\d+$/.test(value))invalid=true;}
 if(invalid)continue;
 if(p.row[0].startsWith('{0}급')&&(!dictionaries[column].has(match[1])||(match[2]&&!dictionaries[column].has(match[2]))))continue;
 const args=new Map(p.keys.map((key,i)=>[key,match[i+1]]));result=p.row[column].replace(/\{(\d+)\}/g,(_,key)=>translate(args.get(+key)??'',locale,depth+1,preserved));break;}}
 if(result===undefined){const contained=terms.find(term=>text.includes(term)&&(term.length>30||term.includes('·'))&&!Array.from(preserved).some(name=>name.includes(term)));if(contained){const at=text.indexOf(contained);result=translate(text.slice(0,at),locale,depth+1,preserved)+(dictionaries[column].get(contained)??contained)+translate(text.slice(at+contained.length),locale,depth+1,preserved);}}
 if(result===undefined&&depth<7){
  const parts=text.split(/(\s*[·\n]\s*)/);if(parts.length>1)result=parts.map(p=>/[·\n]/.test(p)?p:translate(p,locale,depth+1,preserved)).join('');
 }
 if(result===undefined){
  const protectedNames:string[]=[];
  let composed=text;
  for(const name of [...preserved].sort((a,b)=>b.length-a.length))if(name&&composed.includes(name)){const mark=`\uE000${protectedNames.length}\uE001`;protectedNames.push(name);composed=composed.split(name).join(mark);}
  // This covers generated proper names, stat labels and decorative separators.
  // Full sentences are explicitly catalogued so their word order stays natural.
  composed=composed.replace(termPattern,(term,offset)=>{
   const before=composed[offset-1],after=composed[offset+term.length];
   if((before&&/[가-힣]/.test(before))||(after&&/[가-힣]/.test(after)))return term;
   return dictionaries[column].get(term)??term;
  });
  composed=composed.replace(/(\d[\d,.]*)(일|분|초|척|기|개|장|억|곳|형|인)(?![가-힣])/g,(_,n,unit)=>{const template=dictionaries[column].get('{0}'+unit);return template?template.replace('{0}',n):n+unit;});
  result=composed.replace(/\uE000(\d+)\uE001/g,(_,i)=>protectedNames[+i]);
 }
 const value=leading+result+trailing;
 if(depth===0){if(cache[column].size>=6000)cache[column].clear();cache[column].set(source,value);}return value;
}
export function matchesLocalised(source:string,query:string,locale:Locale){const normalise=(s:string)=>s.normalize('NFKD').replace(/\p{M}/gu,'').toLocaleLowerCase(locale).trim();return normalise(source).includes(normalise(query))||normalise(translate(source,locale)).includes(normalise(query));}
