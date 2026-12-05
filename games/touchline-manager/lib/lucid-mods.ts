// User mods (data and images only) for the downloadable launchers. See docs/MODDING.md.
// The launcher validates every mod, then hands the enabled ones to the game as window.__PORTABLE__.mods
// (desktop: the module's server.mjs; mobile: the app's host). The website never sets it, so on the
// website this file only removes mod data that a save brought along and shows the stock data.
// This file is the same in every game that supports mods; lib/mod-hooks.ts says where the game keeps its data.
export type ModKind='club'|'person'|'staff'|'league'|'stadium';
export type ModField='name'|'short'|'abbr'|'crest'|'stadium'|'color';
export type ModEntity={kind:ModKind;obj:Record<string,any>};
export type ModAdapter={
 game:string;
 /** true for a value that is this game's saved career state */
 isState(value:any):boolean;
 /** every record in a career state that a mod may rename, with its kind */
 entities(state:any):Iterable<ModEntity>;
 /** the same for the game's stock data (club lists shown before a career starts) */
 dbEntities?(db:any):Iterable<ModEntity>;
 /** where each mod field is stored on a record of each kind (a missing field is not supported) */
 fields:Partial<Record<ModKind,Partial<Record<ModField,string>>>>;
 /** a club the player created: never changed by a mod */
 created?(obj:any):boolean;
 /** run after mod data is taken out of a state (the game's own rename tables) */
 normalise?(state:any):unknown;
 /** other spellings of a stock name that appear in text (a Korean display name, for example) */
 aliases?(kind:ModKind,stock:string):string[];
};
type Override=Partial<Record<ModField,string>>&{names?:Record<string,string>};
type Active={sig:string;mods:{id:string;version:string;name:string}[];over:Record<ModKind,Map<string,Override>>;text:Map<string,Map<string,string>>};
export type ModRecord={schema:1;sig:string;mods:{id:string;version:string;name:string}[];original:Record<string,Record<string,unknown>>;applied:Record<string,Record<string,unknown>>;swaps:[string,string][]};
const KINDS:ModKind[]=['club','person','staff','league','stadium'];
const SECTION:Record<string,ModKind>={clubs:'club',people:'person',staff:'staff',leagues:'league',stadiums:'stadium'};
const FIELDS:ModField[]=['name','short','abbr','crest','stadium','color'];
const LOCALE=/^[a-z]{2}(?:-[A-Z]{2})?$/;
const ASSET=/^\/__lucid_mods\/[a-z0-9][a-z0-9-]{1,46}[a-z0-9]\/assets\/[A-Za-z0-9][A-Za-z0-9._\/-]{0,180}\.(?:png|webp|jpe?g)$/;
const own=(o:any,k:string)=>!!o&&typeof o==='object'&&Object.prototype.hasOwnProperty.call(o,k);
const plain=(v:any)=>!!v&&typeof v==='object'&&!Array.isArray(v);
const text=(v:unknown,max=120)=>typeof v==='string'&&v.length>0&&v.length<=max&&!/[\u0000-\u001f\u007f<>]/.test(v)&&v.trim()===v;
const safeKey=(k:string)=>k.length>0&&k.length<=160&&!['__proto__','constructor','prototype'].includes(k);
function field(name:ModField,v:unknown):string|undefined{
 if(name==='crest')return typeof v==='string'&&ASSET.test(v)&&!v.includes('..')&&!v.includes('//',2)?v:undefined;
 if(name==='color')return typeof v==='string'&&/^#[0-9a-fA-F]{6}$/.test(v)?v.toLowerCase():undefined;
 return text(v,name==='abbr'?8:100)?v as string:undefined;
}
let cache:Active|null|undefined;
/** The enabled mods for this game, merged in load order (a later mod wins). Empty on the website and on the server. */
export function activeMods():Active|null{
 if(cache!==undefined)return cache;
 cache=null;
 const g=globalThis as any;
 if(typeof g.window==='undefined'||typeof g.document==='undefined')return cache;
 const boot=g.window.__PORTABLE__,manifest=boot?.mods;
 if(!plain(manifest)||manifest.schema!==1||typeof boot.slug!=='string'||manifest.game!==boot.slug||!Array.isArray(manifest.mods)||!manifest.mods.length||manifest.mods.length>64)return cache;
 const over={club:new Map(),person:new Map(),staff:new Map(),league:new Map(),stadium:new Map()} as Active['over'],texts=new Map<string,Map<string,string>>(),list:Active['mods']=[];
 const addText=(locale:string,from:string,to:string)=>{if(!LOCALE.test(locale)||!text(from,500)||!text(to,500))return;if(!texts.has(locale))texts.set(locale,new Map());texts.get(locale)!.set(from,to);};
 for(const mod of manifest.mods){
  if(!plain(mod)||!/^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$/.test(mod.id)||!text(mod.version,40)||!plain(mod.content))continue;
  list.push({id:mod.id,version:mod.version,name:text(mod.name,80)?mod.name:mod.id});
  for(const [section,kind] of Object.entries(SECTION)){
   const entries=mod.content[section];if(!plain(entries))continue;
   for(const [id,raw] of Object.entries(entries as Record<string,any>)){
    if(!safeKey(id)||!plain(raw))continue;
    const merged:Override={...(over[kind].get(id)||{})};
    for(const f of FIELDS)if(own(raw,f)){const v=field(f,raw[f]);if(v!==undefined)merged[f]=v;}
    if(plain(raw.names)){merged.names={...(merged.names||{})};for(const [l,v] of Object.entries(raw.names))if(LOCALE.test(l)&&text(v,100))merged.names[l]=v as string;}
    over[kind].set(id,merged);
   }
  }
  if(plain(mod.content.text))for(const [locale,table] of Object.entries(mod.content.text as Record<string,any>))if(plain(table))for(const [from,to] of Object.entries(table))if(safeKey(from))addText(locale,from,to as string);
 }
 if(!list.length)return cache;
 for(const kind of KINDS)for(const o of over[kind].values())if(o.name&&o.names)for(const [l,v] of Object.entries(o.names))addText(l,o.name,v);
 cache={sig:list.map(m=>m.id+'@'+m.version).join('|'),mods:list,over,text:texts};
 mountBadge(list.length);
 return cache;
}
/** Text replacement for the current language (mod "text" tables and per-language names), or undefined. */
export function modText(value:string,locale:string):string|undefined{
 const active=activeMods();if(!active||!active.text.size)return undefined;
 const key=value.replace(/\s+/g,' ').trim();
 for(const tag of [locale,locale.slice(0,2)]){const hit=active.text.get(tag)?.get(key);if(hit!==undefined)return hit;}
 return undefined;
}
// Stock values of records that were renamed in the stock data before a career was made from it.
const stock=new Map<string,Record<string,unknown>>();let seen=new WeakSet<object>();
/** Rename records in the game's stock data (shown before a career starts; new careers start from it). */
export function applyModsToDatabase<T>(db:T,adapter:ModAdapter):T{
 const active=activeMods();
 if(!active||!adapter.dbEntities||!db||typeof db!=='object'||seen.has(db as object))return db;
 seen.add(db as object);
 for(const e of adapter.dbEntities(db))overlay(e,active,adapter,(key,f,was)=>{const s=stock.get(key)||{};if(!own(s,f))s[f]=was;stock.set(key,s);});
 return db;
}
/** Replace values of an id → value table (a crest path table, for example). */
export function applyModsToTable(table:Record<string,string>,kind:ModKind,f:ModField):Record<string,string>{
 const active=activeMods();if(!active)return table;
 for(const [id,o] of active.over[kind])if(o[f]!==undefined)table[id]=o[f]!;
 return table;
}
/** The mods a saved career was made with (id, version, name), or an empty list. */
export function modsOf(state:any):{id:string;version:string;name:string}[]{const r=state?.lucidMods;return plain(r)&&Array.isArray(r.mods)?r.mods.filter((m:any)=>plain(m)&&typeof m.id==='string'&&typeof m.version==='string'):[];}
function overlay(e:ModEntity,active:Active,adapter:ModAdapter,record:(key:string,f:string,was:unknown,value:string)=>void){
 const id=e.obj?.id;if(typeof id!=='string'||adapter.created?.(e.obj))return;
 const o=active.over[e.kind].get(id);if(!o)return;
 const map=adapter.fields[e.kind]||{};
 for(const f of FIELDS){const target=map[f],value=o[f];if(!target||value===undefined)continue;record(e.kind+':'+id,target,e.obj[target],value);e.obj[target]=value;}
}
function validRecord(r:any):r is ModRecord{
 return plain(r)&&r.schema===1&&typeof r.sig==='string'&&Array.isArray(r.mods)&&plain(r.original)&&plain(r.applied)&&(r.swaps===undefined||Array.isArray(r.swaps));
}
/**
 * Bring a career state in line with the enabled mods, in place:
 * 1. take out the mod data the state carries (only values that still hold what the mod set),
 * 2. run the game's own rename tables on the stock data again,
 * 3. apply the enabled mods and record them (with the stock values) in state.lucidMods.
 * Clubs the player created are never touched. Running it twice changes nothing.
 * Text written while a mod was active (news, history) is changed only when the set of mods changes.
 */
export function applyMods<T>(state:T,adapter:ModAdapter):T{
 const g=globalThis as any;
 if(typeof g.window==='undefined'||!state||typeof state!=='object'||!adapter.isState(state))return state;
 const s=state as any,active=adapter.game===(g.window.__PORTABLE__?.slug??adapter.game)?activeMods():null,previous=validRecord(s.lucidMods)?s.lucidMods as ModRecord:null;
 if(!previous&&!active){if(own(s,'lucidMods'))delete s.lucidMods;return state;}
 const sig=active?.sig||'',changed=(previous?.sig||'')!==sig;
 if(previous){
  for(const e of adapter.entities(s)){
   const id=e.obj?.id;if(typeof id!=='string'||adapter.created?.(e.obj))continue;
   const key=e.kind+':'+id,was=previous.original[key],set=previous.applied[key];
   if(plain(was)&&plain(set))for(const f of Object.keys(set))if(own(was,f)&&e.obj[f]===set[f])e.obj[f]=was[f];
  }
  if(changed&&previous.swaps?.length)swapText(s,previous.swaps.filter(p=>Array.isArray(p)&&typeof p[0]==='string'&&typeof p[1]==='string').map(([a,b])=>[b,a] as [string,string]),adapter);
 }
 delete s.lucidMods;
 if(previous&&changed){
  adapter.normalise?.(s);
  const now=new Set((active?.mods||[]).map(m=>m.id+'@'+m.version)),missing=previous.mods.filter(m=>plain(m)&&!now.has(m.id+'@'+m.version));
  if(missing.length)notice(missing.map(m=>(typeof m.name==='string'?m.name:m.id)+' '+m.version));
 }
 if(!active)return state;
 const original:ModRecord['original']={},applied:ModRecord['applied']={},swaps=new Map<string,string>();
 for(const e of adapter.entities(s))overlay(e,active,adapter,(key,f,was,value)=>{
  const o=(original[key]||={}),a=(applied[key]||={});
  if(!own(o,f)){const st=stock.get(key);o[f]=st&&own(st,f)&&was===value?st[f]:was;}
  a[f]=value;
  const before=o[f];
  if(typeof before==='string'&&before!==value&&(f===(adapter.fields[e.kind]?.name))){
   for(const from of [before,...(adapter.aliases?.(e.kind,before)||[])])if(typeof from==='string'&&from.length>=4&&from!==value&&!swaps.has(from))swaps.set(from,value);
  }
 });
 const pairs=[...swaps].slice(0,20000);
 if(changed&&pairs.length)swapText(s,pairs,adapter);
 s.lucidMods={schema:1,sig,mods:active.mods,original,applied,swaps:pairs} satisfies ModRecord;
 return state;
}
// Whole-phrase replacement in every string of a state (not in clubs the player created, not in the mod record).
function swapText(state:any,pairs:[string,string][],adapter:ModAdapter){
 if(!pairs.length)return;
 const table=new Map(pairs),escape=(v:string)=>v.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
 const pattern=new RegExp('(?<![\\p{L}\\p{N}])(?:'+[...table.keys()].sort((a,b)=>b.length-a.length).map(escape).join('|')+')(?![\\p{L}\\p{N}])','gu');
 const fix=(v:string)=>v.length<4?v:v.replace(pattern,m=>table.get(m)??m);
 const walk=(v:any,depth:number):any=>{
  if(typeof v==='string')return fix(v);
  if(depth>40||!v||typeof v!=='object')return v;
  if(Array.isArray(v)){for(let i=0;i<v.length;i++)v[i]=walk(v[i],depth+1);return v;}
  if(adapter.created?.(v))return v;
  for(const k of Object.keys(v))if(k!=='id'&&k!=='lucidMods')v[k]=walk(v[k],depth+1);
  return v;
 };
 walk(state,0);
}
const WORDS:Record<string,[string,string,string]>={
 ko:['모드 적용','이 세이브를 만들 때 쓰던 모드가 지금은 꺼져 있습니다: {0}. 게임 기본 데이터로 표시합니다.','닫기'],
 en:['Modded','This save was made with mods that are not active now: {0}. The game shows its own data instead.','Close'],
 es:['Con mods','Esta partida se creó con mods que ahora no están activos: {0}. El juego muestra sus propios datos.','Cerrar'],
 ja:['MOD適用中','このセーブの作成時に使ったMODが現在は無効です: {0}。ゲーム本来のデータで表示します。','閉じる'],
 zh:['已启用模组','此存档创建时使用的模组当前未启用：{0}。游戏将显示原始数据。','关闭'],
 de:['Mit Mods','Dieser Spielstand wurde mit Mods erstellt, die jetzt nicht aktiv sind: {0}. Das Spiel zeigt seine eigenen Daten.','Schließen'],
 fr:['Moddé','Cette sauvegarde a été créée avec des mods qui ne sont plus actifs : {0}. Le jeu affiche ses propres données.','Fermer'],
};
const words=()=>{const d=(globalThis as any).document;return WORDS[String(d?.documentElement?.lang||'ko').slice(0,2)]||WORDS.en;};
function mountBadge(count:number){
 const d=(globalThis as any).document;if(!d?.body){(globalThis as any).addEventListener?.('DOMContentLoaded',()=>mountBadge(count),{once:true});return;}
 if(d.getElementById('lucid-mods-badge'))return;
 const b=d.createElement('div');b.id='lucid-mods-badge';b.setAttribute('role','status');b.dataset.count=String(count);b.setAttribute('translate','no');
 Object.assign(b.style,{position:'fixed',left:'8px',bottom:'42px',zIndex:'2147483646',padding:'2px 8px',borderRadius:'4px',background:'#5b2a86',color:'#fff',font:'bold 11px/18px system-ui,sans-serif',pointerEvents:'none',opacity:'0.88'});
 const paint=()=>{b.textContent=words()[0]+' · '+count;};paint();
 try{new (globalThis as any).MutationObserver(paint).observe(d.documentElement,{attributes:true,attributeFilter:['lang']});}catch{}
 d.body.append(b);
}
let shown='';
function notice(names:string[]){
 const d=(globalThis as any).document,message=names.join(', ');if(!d||shown===message)return;shown=message;
 const show=()=>{
  d.getElementById('lucid-mods-notice')?.remove();
  const box=d.createElement('div'),p=d.createElement('span'),close=d.createElement('button');
  box.id='lucid-mods-notice';box.setAttribute('role','alert');box.setAttribute('translate','no');
  Object.assign(box.style,{position:'fixed',left:'50%',top:'12px',transform:'translateX(-50%)',zIndex:'2147483647',maxWidth:'min(640px,92vw)',display:'flex',gap:'12px',alignItems:'center',padding:'10px 14px',borderRadius:'8px',background:'#2a1d3a',color:'#fff',border:'1px solid #a07cc8',font:'13px/1.5 system-ui,sans-serif',boxShadow:'0 4px 18px #0006'});
  const w=words();p.textContent=w[1].replace('{0}',message);close.textContent=w[2];
  Object.assign(close.style,{background:'#a07cc8',color:'#160d22',border:'0',borderRadius:'4px',padding:'3px 10px',cursor:'pointer',font:'bold 12px system-ui,sans-serif',whiteSpace:'nowrap',flex:'none'});
  close.onclick=()=>box.remove();box.append(p,close);d.body.append(box);
 };
 if(d.body)show();else (globalThis as any).addEventListener?.('DOMContentLoaded',show,{once:true});
}
/** Tests only: forget the merged mods so a test can change window.__PORTABLE__.mods. */
export function resetModsForTests(){cache=undefined;stock.clear();seen=new WeakSet();shown='';}
