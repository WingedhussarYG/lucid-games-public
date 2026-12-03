import knownData from './data/person-localisations.json';
import legacyData from './data/person-name-legacy-aliases.json';
import generatedData from './data/generated-name-localisations.json';

type Forms=[string,string,string,string];
type Pattern={culture:string;order:string;first:Record<string,Forms>;last:Record<string,Forms>};
const known=knownData as unknown as Record<string,Forms>;
const patterns=generatedData as unknown as Pattern[];
const normal=(s:string)=>s.normalize('NFKC').replace(/\s+/g,' ').trim();
const escape=(s:string)=>s.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
const column=(locale:string)=>locale.startsWith('ko')?1:locale.startsWith('ja')?2:locale.startsWith('zh')?3:0;
const aliases=new Map<string,Forms>();
for(const [name,forms]of Object.entries(known))aliases.set(normal(name),forms);
// Display aliases also support old saved log entries. Canonical spellings always win.
for(const forms of Object.values(known))for(const value of forms)if(value&&!aliases.has(normal(value)))aliases.set(normal(value),forms);

// Recognise old display spellings without rewriting saves or overriding current identities.
const legacySearch=new Map<Forms,string[]>();
const legacyCandidates=new Map<string,Forms[]>();
for(const [canonical,values]of Object.entries(legacyData as Record<string,string[]>)){
 const forms=known[canonical];if(!forms)continue;
 legacySearch.set(forms,values);
 for(const value of values){const key=normal(value),matches=legacyCandidates.get(key)||[];matches.push(forms);legacyCandidates.set(key,matches);}
}
for(const [value,matches]of legacyCandidates){
 if(!aliases.has(value)&&matches.every(forms=>forms.every((name,index)=>name===matches[0][index])))aliases.set(value,matches[0]);
}

const group=(keys:string[])=>'(?:'+keys.sort((a,b)=>b.length-a.length).map(escape).join('|')+')';
const generators=patterns.map(p=>{
 const first=group(Object.keys(p.first)),last=group(Object.keys(p.last)),family=p.order==='family',space=family?'':' ';
 const source=family||p.order==='family-spaced'?`(${last})${space}(${first})(?:${space}(${first}))?`:
  p.order==='spanish'?`(${first}) (${last})(?: (${last}))?`:`(${first})(?: (${first}))? (${last})`;
 return {...p,source,exact:new RegExp('^'+source+'$','u')};
});
const generatedCache=new Map<string,Forms|null>();
function generatedForms(name:string):Forms|undefined{
 if(generatedCache.has(name))return generatedCache.get(name)||undefined;
 for(const p of generators){
  const m=p.exact.exec(name);if(!m)continue;
  let parts:Forms[];
  if(p.order==='family'||p.order==='family-spaced')parts=[p.last[m[1]],p.first[m[2]],...(m[3]?[p.first[m[3]]]:[])];
  else if(p.order==='spanish')parts=[p.first[m[1]],p.last[m[2]],...(m[3]?[p.last[m[3]]]:[])];
  else parts=[p.first[m[1]],...(m[2]?[p.first[m[2]]]:[]),p.last[m[3]]];
  const result=[0,1,2,3].map(index=>{
   const separator=index===2?'・':index===3?'·':' ';
   if(p.order==='family'&&((p.culture==='ko'&&index===1)||(p.culture==='ja'&&[2,3].includes(index))||(p.culture==='zh'&&[1,3].includes(index))))return parts.map(x=>x[index]).join('');
   return parts.map(x=>x[index]).join(separator);
  })as Forms;
  if(generatedCache.size>10000)generatedCache.clear();generatedCache.set(name,result);return result;
 }
 if(generatedCache.size>10000)generatedCache.clear();generatedCache.set(name,null);return undefined;
}

/** Presentation only: never write translated names back to a player, staff member or save. */
export function personNameForms(input:string,generated=false):Forms|undefined{if(generated){const forms=generatedForms(normal(input));if(forms)return forms;}if(Object.prototype.hasOwnProperty.call(known,input))return known[input];const key=normal(input);return aliases.get(key)||generatedForms(key);}
export function localisePersonName(input:string,locale:string,generated=false):string{
 const forms=personNameForms(input,generated);return forms?.[column(locale)]||input;
}

let embedded:Map<string,string[]>|undefined;
const generatedEmbedded=generators.map(p=>new RegExp('(?<![\\p{L}\\p{N}])'+p.source+'(?![A-Za-z\\u0400-\\u052f\\u0600-\\u06ff])','gu'));
function embeddedNames(){
 if(!embedded){
  // Single Latin words can be club names or ordinary UI words. Only exact identity fields use them.
  // A single 130,000-alternative regexp makes first render expensive, especially on phones.
  // Keep only small prefix buckets and compare literal names, longest first.
  embedded=new Map();
  for(const name of aliases.keys())if(name.length>2&&(/[\u0400-\u052f\u0600-\u06ff\u3040-\u9fff가-힣]/u.test(name)||/[\s,]/.test(name))){
   const prefix=name.slice(0,2),bucket=embedded.get(prefix);
   if(bucket)bucket.push(name);else embedded.set(prefix,[name]);
  }
  for(const bucket of embedded.values())bucket.sort((a,b)=>b.length-a.length);
 }
 return embedded;
}
const namePrefix=/[\p{L}\p{N}]/u,nameSuffix=/[A-Za-z\u0400-\u052f\u0600-\u06ff]/u;
function replaceNamedText(input:string,replace:(name:string)=>string):string{
 const index=embeddedNames();let result='',copied=0;
 for(let at=0;at<input.length;at++){
  if(at&&namePrefix.test(input[at-1]))continue;
  const bucket=index.get(input.slice(at,at+2));if(!bucket)continue;
  const name=bucket.find(name=>input.startsWith(name,at)&&!nameSuffix.test(input[at+name.length]||''));
  if(!name)continue;
  result+=input.slice(copied,at)+replace(name);at+=name.length-1;copied=at+1;
 }
 return result+input.slice(copied);
}
const unchanged=(value:string)=>value;
const textCaches=new WeakMap<(value:string)=>string,Map<string,string>>();
/** Keep names intact while translating surrounding commentary, labels and notifications. */
export function localiseNamedText(input:string,locale:string,translate:(value:string)=>string=unchanged):string{
 const direct=personNameForms(input);if(direct)return direct[column(locale)];
 let textCache=textCaches.get(translate);if(!textCache){textCache=new Map();textCaches.set(translate,textCache);}
 const cacheKey=locale+'\0'+input;const cached=textCache.get(cacheKey);if(cached!==undefined)return cached;
 const held:string[]=[];
 const protect=(name:string)=>{const display=localisePersonName(name,locale);const key='\uE100'+held.length+'\uE101';held.push(display);return key;};
 let masked=replaceNamedText(input,protect);
 for(const regex of generatedEmbedded)masked=masked.replace(regex,protect);
 const result=translate(masked).replace(/\uE100(\d+)\uE101/g,(_,id)=>held[Number(id)]??'');
 if(textCache.size>12000)textCache.clear();textCache.set(cacheKey,result);return result;
}
export function personSearchText(value:unknown,locale:string,generated=false):string{
 const text=String(value??'');const forms=personNameForms(text,generated);
 return [text,...(forms||[]),...(forms?legacySearch.get(forms)||[]:[]),localiseNamedText(text,locale),localiseNamedText(text,'en-GB')].join(' ').normalize('NFKC').toLocaleLowerCase(locale);
}
