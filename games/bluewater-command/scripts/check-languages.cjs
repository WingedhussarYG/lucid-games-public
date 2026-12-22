const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),Module=require('node:module'),root=path.resolve(__dirname,'..'),ts=require(root+'/node_modules/typescript');
for(const ext of ['.ts','.tsx'])require.extensions[ext]=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,jsx:ts.JsxEmit.ReactJSX,esModuleInterop:true}}).outputText,f);
require.extensions['.css']=()=>{};const original=Module._load;Module._load=function(id,parent,isMain){if(id.startsWith('@/'))id=path.join(root,id.slice(2));return original.call(this,id,parent,isMain);};
const React=require(root+'/node_modules/react'),{renderToStaticMarkup}=require(root+'/node_modules/react-dom/server'),h=React.createElement;
const {CATALOG}=require(root+'/lib/catalog.server.ts'),{freshState,publicState,newBattle}=require(root+'/lib/state.ts'),{createSim}=require(root+'/lib/engine.ts');
const {LOCALES,LANGUAGE_COOKIE,validLocale,browserLocale}=require(root+'/lib/i18n/locales.ts'),Provider=require(root+'/components/i18n/LanguageProvider.tsx').default;
const now=Date.now(),normal=freshState(CATALOG),sandbox=freshState(CATALOG);sandbox.sandbox=true;
const noop=()=>{},act=async()=>null,boots=[publicState(normal,CATALOG,false,'Player',1),publicState(sandbox,CATALOG,true,'Player',1)];
const config=newBattle(normal,CATALOG,'lofoten',3,11,'locale-test'),sim=createSim(config);
const cases=[];for(const [i,boot] of boots.entries())for(const [file,props] of [
 ['NavalBase',{boot,busy:false,signedIn:true,act,onManage:act}],['OfficerCorps',{boot,busy:false,signedIn:true,act}],['Operations',{boot,busy:false,signedIn:true,act,onBattle:noop,mode:'raid'}],['Operations',{boot,busy:false,signedIn:true,act,onBattle:noop,mode:'dispatch'}],['EquipmentBay',{profile:boot.profile,ships:boot.catalog,busy:false,act}],['Pvp',{boot,signedIn:true,onBoot:noop,onReport:noop,onPort:noop}],
])cases.push([`${file}-${i}-${props.mode||''}`,require(root+`/components/game/${file}.tsx`).default,props]);
cases.push(['Game',require(root+'/components/game/Game.tsx').default,{initialCatalog:CATALOG,account:null}],['Battle',require(root+'/components/game/Battle.tsx').default,{config,onFinish:act,onReturnToPort:act,onForfeit:noop,practice:true}],['PvP-live',require(root+'/components/game/Pvp.tsx').PvpBattle,{room:{id:'test',mine:0,hostSlot:0,players:[],sim},request:act,onPort:noop}]);
// World War campaign: nation choice, orders, a clash and both endings, for every scenario.
{const D=require(root+'/lib/campaign-data.ts'),C=require(root+'/lib/campaign.ts'),View=require(root+'/components/game/Campaign.tsx').default,{applyAction}=require(root+'/lib/state.ts');
 const add=(name,state)=>cases.push([`Campaign-${name}`,View,{boot:JSON.parse(JSON.stringify(publicState(state,CATALOG,false,'Player',1))),busy:false,signedIn:true,act,onBattle:noop}]);
 add('setup',freshState(CATALOG));
 for(const s of D.SCENARIOS)for(const n of s.nations.filter(n=>n.playable)){
  const state=freshState(CATALOG);applyAction(state,{action:'campaignStart',scenario:s.id,nation:n.id,difficulty:3},CATALOG,false);add(`${s.id}-${n.id}-orders`,state);
  const c=C.campaignSlot(state).current;let clash=false,step=0;
  while(c.phase!=='over'){C.suggestOrders(c);C.endOrders(c);if(c.phase==='clash'){if(!clash){clash=true;add(`${s.id}-${n.id}-clash`,state);}C.resolveRest(c);}if(++step%8===0)add(`${s.id}-${n.id}-turn${step}`,state);}
  assert.ok(clash,`${s.id}-${n.id} meets the enemy`);add(`${s.id}-${n.id}-over`,state);
 }}
let reports=[];const before=JSON.stringify({boots,config});
for(const {id:locale} of LOCALES)for(const [name,C,props] of cases){const html=renderToStaticMarkup(h(Provider,{initialLocale:locale},h(C,props)));
 const cleaned=html.replace(/<label class="language-control"[\s\S]*?<\/label>/g,'').replace(/<script[\s\S]*?<\/script>/g,'');
 const ko=[...cleaned.matchAll(/(?:^|>)([^<]*[가-힣][^<]*)(?:<|$)/g)].map(m=>m[1]).concat([...cleaned.matchAll(/(?:aria-label|title|alt|placeholder)="([^"]*[가-힣][^"]*)"/g)].map(m=>m[1]));if(locale!=='ko-KR'&&ko.length)reports.push({locale,name,ko:[...new Set(ko)]});
}
assert.ok(JSON.stringify({boots,config})===before,'Rendering must preserve all account data and battle configuration');
if(process.env.LIST_MISSING)fs.writeFileSync(process.env.LIST_MISSING,JSON.stringify(reports));
assert.deepEqual(reports,[],'Every visible interface and accessibility label must be translated');
const {translate,searchTranslated}=require(root+'/lib/i18n/translate.ts'),{MESSAGE_ROWS}=require(root+'/lib/i18n/messages.ts'),{NAME_ROWS}=require(root+'/lib/i18n/names.ts');
const {localiseTree}=require(root+'/components/i18n/Localised.tsx'),{saveLanguage,readLanguage}=require(root+'/lib/i18n/preference.ts');
const placeholders=s=>(s.match(/\{\d+\}/g)||[]).sort();
let templates=0;for(const row of [...MESSAGE_ROWS,...NAME_ROWS]){assert.equal(row.length,7);for(let n=1;n<7;n++){assert.ok(row[n]&&!/[가-힣]/.test(row[n]));assert.deepEqual(placeholders(row[n]),placeholders(row[0]));}if(row[0].includes('{')){templates++;for(let i=1;i<7;i++){const substitute=s=>s.replace(/\{(\d+)\}/g,(_,n)=>`VALUE${n}`);assert.equal(translate(substitute(row[0]),LOCALES[i].id),substitute(row[i]),`Template: ${row[0]} / ${LOCALES[i].id}`);}}}
assert.equal(validLocale('en-US'),'ko-KR');assert.equal(validLocale('es-MX'),'ko-KR');assert.equal(validLocale('zh-TW'),'ko-KR');assert.equal(validLocale('de-DE'),'de-DE');
assert.equal(translate('동아시아 해역 · 나가사키 · 임무 없음','en-GB'),'East Asian waters · Nagasaki · No mission');
assert.ok(searchTranslated('드레드노트 Dreadnought','dreadnought','de-DE'));
assert.ok(searchTranslated('전함 야마토','Cuirassé','fr-FR'));
const fn=()=>{},ref={current:null},stateful=function Stateful(){return null;};
const input=h('section',{},['피해 ',42,' · 격침 ',3,h('button',{key:'action',onClick:fn,'aria-label':'항구'},'항구'),h(stateful,{ref,id:'battle',config}),h('input',{value:'일본',onChange:fn,placeholder:'함선명 검색'}),h('span',{translate:'no'},'전함'),h('span',{style:{color:'#fff'},'data-state':'미배치'},'미배치')]);
const shape=node=>Array.isArray(node)?node.map(shape):React.isValidElement(node)?[node.type,node.key,shape(node.props.children)]:node==null?null:typeof node;
const ko=localiseTree(input,'ko-KR');for(const {id} of LOCALES){const out=localiseTree(input,id),children=out.props.children;assert.deepEqual(shape(out),shape(ko));assert.equal(children[4].props.onClick,fn);assert.equal(children[5].type,stateful);assert.equal(children[5].props.config,config);assert.equal(children[5].props.ref,ref);assert.equal(children[6].props.value,'일본');assert.equal(children[6].props.onChange,fn);assert.equal(children[7].props.children,'전함');assert.equal(children[8].props['data-state'],'미배치');}
// Locale persistence is independent of the game's save endpoint and survives
// unavailable browser storage. Invalid cookie values always select Korean.
const writes=[];global.document={documentElement:{lang:'ko-KR'},cookie:''};global.localStorage={setItem:(...v)=>writes.push(v)};
for(const {id} of LOCALES){assert.equal(saveLanguage(id),id);assert.equal(browserLocale(),id);assert.ok(document.cookie.startsWith(LANGUAGE_COOKIE+'='+id+';'));assert.ok(document.cookie.includes('Max-Age=31536000'));assert.equal(validLocale(document.cookie.split(';')[0].split('=')[1]),id);}
global.localStorage={setItem:()=>{throw Error('Storage denied');}};assert.equal(saveLanguage('fr-FR'),'fr-FR');assert.equal(saveLanguage('not-a-language'),'ko-KR');document.cookie='';global.localStorage={getItem:()=> 'es-ES',setItem:()=>{}};assert.equal(readLanguage('ko-KR'),'es-ES');document.cookie=LANGUAGE_COOKIE+'=ja-JP';assert.equal(readLanguage('en-GB'),'ja-JP');Object.defineProperty(document,'cookie',{configurable:true,get(){throw Error('Cookies denied');},set(){throw Error('Cookies denied');}});assert.equal(saveLanguage('de-DE'),'de-DE');assert.equal(readLanguage('ko-KR'),'es-ES');global.localStorage={getItem:()=> 'bad-value',setItem:()=>{}};assert.equal(readLanguage('fr-FR'),'fr-FR');delete global.document;delete global.localStorage;
console.log(JSON.stringify({passed:true,locales:LOCALES.map(l=>l.id),screens:LOCALES.length*cases.length,messages:MESSAGE_ROWS.length,properNames:NAME_ROWS.length,templates,checks:['translated normal/sandbox/dispatch/raid/equipment/PvP/battle screens and accessibility labels','placeholder integrity in every language','account data and battle configuration remain byte-identical','React keys, child positions, refs, IDs, values and handlers survive switching','user-created content preserved; translated search works','validated year-long preference persistence; storage-denied fallback']},null,2));
