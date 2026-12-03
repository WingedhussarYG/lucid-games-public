import {readFileSync,writeFileSync,existsSync} from 'node:fs';
const base=new URL('../lib/ui-i18n/',import.meta.url),catalog={};
for(const file of ['supplemental.json','reviewed-extra.json','grand-strategy-messages.json'])if(existsSync(new URL(file,base)))Object.assign(catalog,JSON.parse(readFileSync(new URL(file,base),'utf8')));
for(const file of ['messages.tsv','overrides.tsv','language-names.tsv']){
 if(!existsSync(new URL(file,base)))continue;
 for(const [index,line] of readFileSync(new URL(file,base),'utf8').split('\n').entries()){
  if(!line.trim())continue;const row=line.split('|');
  if(row.length!==7||row.some(value=>!value.trim()))throw Error(`Invalid ${file} row ${index+1}`);
  const [source,...translations]=row;catalog[source]=translations;
 }
}
if(existsSync(new URL('proper-names.tsv',base)))for(const line of readFileSync(new URL('proper-names.tsv',base),'utf8').split('\n')){
 if(!line.trim())continue;const [source,latin,japanese,chinese]=line.split('|');if(!chinese)throw Error(`Invalid proper name: ${source}`);
 catalog[source]=[latin,latin,japanese,chinese,latin,latin];
}
if(existsSync(new URL('port-names.tsv',base)))for(const line of readFileSync(new URL('port-names.tsv',base),'utf8').split('\n')){
 if(!line.trim())continue;const [source,en,ja,zh]=line.split('|');const old=catalog[source];catalog[source]=[en,old?.[1]??en,ja,zh,old?.[4]??en,old?.[5]??en];
}
if(existsSync(new URL('port-exonyms.tsv',base)))for(const line of readFileSync(new URL('port-exonyms.tsv',base),'utf8').split('\n')){
 if(!line.trim())continue;const [source,es,de,fr]=line.split('|');if(!catalog[source]||!fr)throw Error(`Invalid exonym: ${source}`);catalog[source][1]=es;catalog[source][4]=de;catalog[source][5]=fr;
}
if(existsSync(new URL('locale-reviewed.json',base)))for(const [source,values] of Object.entries(JSON.parse(readFileSync(new URL('locale-reviewed.json',base),'utf8')))){
 if(!catalog[source])continue;
 for(const [locale,text] of Object.entries(values)){const index=['en','es','ja','zh','de','fr'].indexOf(locale);if(index<0)throw Error(`Unknown locale ${locale}`);catalog[source][index]=text;}
}
// Data registries preserve their sourced individual names, including exonyms.
if(existsSync(new URL('source-messages.json',base)))for(const source of Object.keys(JSON.parse(readFileSync(new URL('source-messages.json',base),'utf8')))){
 const separator=source.includes('|')?'|':source.includes(',')?',':null;
 if(!separator)continue;
 const parts=source.split(separator);
 if(parts.length<3||parts.some(part=>!catalog[part.trim()]))continue;
 catalog[source]=Array.from({length:6},(_,i)=>parts.map(part=>catalog[part.trim()][i]).join(separator==='|'?'|':', '));
}
if(existsSync(new URL('runtime-messages.json',base)))for(const [source,parts] of Object.entries(JSON.parse(readFileSync(new URL('runtime-messages.json',base),'utf8')))){
 if(catalog[source]||parts.some(p=>!catalog[p]))continue;
 catalog[source]=Array.from({length:6},(_,i)=>parts.map(p=>catalog[p][i]).join(' · '));
}
// Optional journal fragments are also rendered without their joining dot.
const unjoin=text=>text.trim().replace(/^[·•・]\s*|\s*[·•・]$/g,'').trim();
for(const [source,values] of Object.entries(catalog)){
 const alias=unjoin(source);
 if(alias&&alias!==source&&!catalog[alias])catalog[alias]=values.map(unjoin);
}
const fields=s=>[...s.matchAll(/\{(\d+)\}/g)].map(m=>m[1]).sort().join(',');
for(const [source,values] of Object.entries(catalog)){
 if(values.length!==6||values.some(v=>typeof v!=='string'||!v.trim()))throw Error(`Incomplete message: ${source}`);
 for(const value of values){if(fields(source)!==fields(value))throw Error(`Placeholder mismatch: ${source} -> ${value}`);if(/[가-힣ㄱ-ㅎㅏ-ㅣ]|⁇|<unk>/.test(value))throw Error(`Untranslated message: ${source} -> ${value}`);}
}
writeFileSync(new URL('catalog.json',base),JSON.stringify(catalog,null,2)+'\n');
console.log(`${Object.keys(catalog).length} messages × 6 languages`);
