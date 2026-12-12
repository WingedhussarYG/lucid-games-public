import {agreeCounts} from './plural-agreement';
export type Catalog={locale:string;messages:Record<string,string>;identities?:Record<string,string>;sourceRevision?:string};
type Template={pattern:RegExp;target:string;head:string;score:number;numeric:boolean[];anchor:string};
type Prepared={templates:Template[];terms:RegExp|null;cache:Map<string,string>};
const compiled=new WeakMap<Catalog,Prepared>();
const escape=(s:string)=>s.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
const normal=(s:string)=>s.replace(/\s+/g,' ').trim();
function prepare(catalog:Catalog):Prepared{
 const templates:Template[]=[];
 for(const [source,target] of Object.entries(catalog.messages))if(/\{\d+\}/.test(source)){
  const parts=source.split(/(\{\d+\})/),ids:number[]=[];
  // A placeholder beside a score colon ("{1} {2} : {3} {4}") is a number, so team names keep all their words.
  const pattern=parts.map((part,j)=>/^\{\d+\}$/.test(part)?(ids.push(Number(part.slice(1,-1))),/^ : /.test(parts[j+1]||'')||/ : $/.test(parts[j-1]||'')?'(\\d+|\\{\\d+\\})':'(.*?)'):escape(part)).join('');
  if(ids.every((id,i)=>id===i))templates.push({pattern:new RegExp('^'+pattern+'$'),target,head:parts[0],score:source.replace(/\{\d+\}/g,'').length,numeric:ids.map((_,i)=>/^\s*(?:명|장|건|위|회|점|세|일|주|년|개월|승|무|패|차|주차|단계|개|분|초|원|배|경기|라운드|시즌)(?:$|[\s·.,/])/.test(parts[i*2+2]||'')),anchor:parts.filter((_,i)=>i%2===0).sort((a,b)=>b.length-a.length)[0]||''});
 }
 templates.sort((a,b)=>b.score-a.score||b.head.length-a.head.length);
 const terms=Object.keys(catalog.messages).filter(s=>!s.includes('{')&&s.length>1&&s.length<=180&&/[가-힣]/.test(s)).sort((a,b)=>b.length-a.length);
 const result={templates,terms:terms.length?new RegExp(terms.map(escape).join('|'),'g'):null,cache:new Map<string,string>()};compiled.set(catalog,result);return result;
}
const own=(map:Record<string,string>|undefined,key:string)=>map&&Object.hasOwn(map,key)?map[key]:undefined;
export function romanisePersonName(value:string):string{
 if(!/^[가-힣]{2,4}$/.test(value))return value;
 const onset=['g','kk','n','d','tt','r','m','b','pp','s','ss','','j','jj','ch','k','t','p','h'],vowels=['a','ae','ya','yae','eo','e','yeo','ye','o','wa','wae','oe','yo','u','wo','we','wi','yu','eu','ui','i'],coda=['','k','k','k','n','n','n','t','l','k','m','l','l','l','p','l','m','p','p','t','t','ng','t','t','k','t','p','t'];
 const surnames:Record<string,string>={'김':'Kim','이':'Lee','박':'Park','최':'Choi','정':'Jeong','강':'Kang','조':'Cho','윤':'Yoon','장':'Jang','임':'Lim','한':'Han','서':'Seo','오':'Oh','신':'Shin','권':'Kwon','황':'Hwang','안':'Ahn','송':'Song','류':'Ryu','유':'Yoo','전':'Jeon','홍':'Hong','고':'Ko','문':'Moon','양':'Yang','손':'Son','배':'Bae','백':'Baek','허':'Heo','노':'Noh','심':'Shim','하':'Ha'};
 const syllable=(ch:string)=>{const n=ch.charCodeAt(0)-0xac00;return onset[Math.floor(n/588)]+vowels[Math.floor(n%588/28)]+coda[n%28];};
 const family=surnames[value[0]]||syllable(value[0]).replace(/^./,c=>c.toUpperCase()),given=[...value.slice(1)].map(syllable).join('');return family+' '+given.replace(/^./,c=>c.toUpperCase());
}
// A stored name may carry a Latin suffix ("<club> Arena", "<team> Stadium"); the club part is still an identity.
const suffixed=(input:string,catalog:Catalog)=>{const m=/^(.*[가-힣].*) ([A-Z][A-Za-z]+)$/.exec(input);const base=m&&own(catalog.identities,m[1]);return base===undefined||!m?undefined:base+' '+m[2];};
export function translateIdentity(input:string,catalog?:Catalog,person=false):string{return catalog?own(catalog.identities,input)??suffixed(input,catalog)??(person?romanisePersonName(input):whole(input,catalog)):input;}
// Generated team labels such as "<team> 2군" read through the catalogue phrase, but only when nothing Korean is left over.
function whole(input:string,catalog:Catalog):string{if(!/[가-힣]/.test(input))return input;const out=translateWithCatalog(input,catalog);return /[가-힣]/.test(out)?input:out;}
function translated(text:string,catalog:Catalog,state:Prepared,depth:number):string{
 const edges=text.match(/^(\s*)([\s\S]*?)(\s*)$/)!;const clean=normal(edges[2]);
 if(clean!==text)return edges[1]+translated(clean,catalog,state,depth)+edges[3];
 const direct=own(catalog.messages,text)??own(catalog.identities,text);if(direct!==undefined)return direct;
 if(!/[가-힣]/.test(text)||depth>7)return text;
 // A leading icon or trailing badge is not a grammatical part of a button label.
 const boundary=/^((?:\{\d+\}\s*)*)(.*?)(\s*(?:\{\d+\}\s*)*)$/.exec(text);
 if(boundary&&(boundary[1]||boundary[3])){const core=normal(boundary[2]),value=own(catalog.messages,core)??own(catalog.identities,core);if(value!==undefined)return boundary[1]+value+boundary[3];}
 const decorated=/^([↗↘↖↙←→↑↓✓✔✕×•·:!…\s]*)(.*?)([↗↘↖↙←→↑↓✓✔✕×•·:!…\s]*)$/.exec(text);
 if(decorated&&(decorated[1]||decorated[3])){const core=normal(decorated[2]),value=own(catalog.messages,core)??own(catalog.identities,core);if(value!==undefined)return decorated[1]+value+decorated[3];}
 const date=/^(\d{4})년\s*(\d{1,2})월\s*(\d{1,2})일$/.exec(text);
 if(date)return new Intl.DateTimeFormat(catalog.locale,{year:'numeric',month:'long',day:'numeric',timeZone:'UTC'}).format(new Date(Date.UTC(+date[1],+date[2]-1,+date[3])));
 const clock=/^(오전|오후)\s*(\d{1,2}):(\d{2})(?::(\d{2}))?$/.exec(text);
 if(clock)return new Intl.DateTimeFormat(catalog.locale,{hour:'2-digit',minute:'2-digit',...(clock[4]?{second:'2-digit'}:{}),timeZone:'UTC'}).format(new Date(Date.UTC(2000,0,1,+clock[2]%12+(clock[1]==='오후'?12:0),+clock[3],+(clock[4]||0))));
 // Lines around inline markup ('…{0}…' for a <br/>) that are each complete catalogue phrases translate as phrases.
 if(/\{\d+\}/.test(text)){const tokens=text.split(/(\{\d+\})/);if(tokens.every((part,i)=>i%2===1||!part.trim()||own(catalog.messages,normal(part))!==undefined||own(catalog.identities,normal(part))!==undefined)){const result=tokens.map((part,i)=>i%2===1||!part.trim()?part:translated(part,catalog,state,depth+1)).join('');if(result!==text)return result;}}
 for(const entry of state.templates){
  if(entry.head&&!text.startsWith(entry.head)||entry.anchor&&!text.includes(entry.anchor))continue;
  const match=entry.pattern.exec(text);if(!match)continue;
  // "{0}장" counts items; it must never match "입장", "시장" or "저장".
  if(entry.numeric.some((required,i)=>required&&!/^(?:[+−–\-]?\d[\d,.\s/]*|∞|\{\d+\})$/.test(match[i+1])))continue;
  const result=entry.target.replace(/\{(\d+)\}/g,(_,id)=>{const value=match[Number(id)+1]??'',key=normal(value);return key===text?value:translated(key,catalog,state,depth+1);});
  if(result!==text)return result;
 }
 const tokens=text.split(/(\{\d+\})/);
 if(tokens.length>1)return tokens.map((part,i)=>i%2?part:translated(part,catalog,state,depth+1)).join('');
 const parts=text.split(/(\s+·\s+|\s+\/\s+|\s+→\s+|\s+\|\s+|\n)/);
 if(parts.length>1){const result=parts.map((part,i)=>i%2?part:translated(part,catalog,state,depth+1)).join('');if(result!==text)return result;}
 // Longest complete phrases win. Identity fields use the separate exact-name dictionary.
 return state.terms?text.replace(state.terms,word=>catalog.messages[word]??word):text;
}
/** Translated text with counts in the right singular/plural form ("1 people" → "1 person"). */
export function translateWithCatalog(input:string,catalog?:Catalog):string{const out=translateRaw(input,catalog);return catalog&&out!==input?agreeCounts(out,catalog.locale):out;}
function translateRaw(input:string,catalog?:Catalog):string{
 if(!catalog||!input)return input;
 const space=input.match(/^(\s*)([\s\S]*?)(\s*)$/)!;const text=normal(space[2]);
 const direct=own(catalog.messages,text)??own(catalog.identities,text);if(direct!==undefined)return space[1]+direct+space[3];
 if(!/[가-힣]/.test(text))return input;
 const state=compiled.get(catalog)||prepare(catalog),cached=state.cache.get(text);if(cached!==undefined)return space[1]+cached+space[3];
 const result=translated(text,catalog,state,0);if(state.cache.size>6000)state.cache.clear();state.cache.set(text,result);return space[1]+result+space[3];
}
