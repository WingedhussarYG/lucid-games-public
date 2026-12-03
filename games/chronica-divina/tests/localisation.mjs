// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join,dirname,resolve,relative} from 'node:path';import {pathToFileURL,fileURLToPath} from 'node:url';import ts from 'typescript';
import React from 'react';import {renderToStaticMarkup} from 'react-dom/server';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),tmp=mkdtempSync(join(tmpdir(),'chronica-ui-audit-')),seen=new Set();
function compile(file){
 const output=join(tmp,relative(root,file).replace(/\.tsx?$/,'.mjs'));if(seen.has(file))return output;seen.add(file);
 let code=ts.transpileModule(readFileSync(file,'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
 code=code.replace(/(from\s*|import\s*)['"]([^'"]+)['"]/g,(_,prefix,spec)=>{
  let url;if(spec.startsWith('.')||spec.startsWith('@/')){const base=spec.startsWith('@/')?join(root,spec.slice(2)):resolve(dirname(file),spec),source=['.ts','.tsx','/index.ts','/index.tsx'].map(ext=>base+ext).find(existsSync);if(!source)throw Error('Missing '+base);url=pathToFileURL(compile(source)).href;}else url=import.meta.resolve(spec);
  return `${prefix}'${url}'`;
 });mkdirSync(dirname(output),{recursive:true});writeFileSync(output,code);return output;
}
const mod=async file=>import(pathToFileURL(compile(join(root,file))).href);
const galaxyPairs=(await mod('lib/galaxy-data.ts')).starNamePairs,T=await mod('lib/i18n/translate.ts'),L=await mod('components/localisation.tsx'),M=await mod('lib/i18n/messages.ts'),I=await mod('lib/i18n/locales.ts'),E=await mod('lib/engine.ts'),C=await mod('lib/cosmos.ts'),X=await mod('lib/expansion.ts');
const N=await mod('lib/i18n/nation-names.ts');
let passed=0;const test=(name,fn)=>{fn();passed++;console.log('PASS',name);};
try{
 test('seven supported locales, explicit UK and Spain variants, invalid preferences rejected',()=>{assert.deepEqual(I.locales,['ko','en-GB','es-ES','ja','zh-CN','de','fr']);assert.equal(I.isLocale('en-US'),false);assert.equal(I.isLocale(null),false);for(const l of I.locales)assert.equal(I.isLocale(l),true);assert.equal(I.languageOptions.length,7);});
 test('language preference persists independently of saves and tolerates unavailable storage',()=>{const data=new Map([['campaign','unchanged']]),storage={getItem:key=>data.get(key)??null,setItem:(key,value)=>data.set(key,value)};assert.equal(I.readLocalePreference(storage),'ko');for(const locale of I.locales){I.writeLocalePreference(locale,storage);assert.equal(I.readLocalePreference(storage),locale);}assert.equal(data.get('campaign'),'unchanged');data.set(I.LOCALE_STORAGE_KEY,'unsupported');assert.equal(I.readLocalePreference(storage),'ko');const denied={getItem(){throw Error('blocked');},setItem(){throw Error('blocked');}};assert.equal(I.readLocalePreference(denied),'ko');assert.doesNotThrow(()=>I.writeLocalePreference('fr',denied));});
 test('all messages contain six translations and preserve every interpolation argument',()=>{for(const row of M.messages){assert.equal(row.length,7,row[0]);const keys=s=>[...new Set([...s.matchAll(/\{(\d+)\}/g)].map(m=>m[1]))].sort();for(let c=1;c<7;c++){assert.ok(row[c].trim(),row[0]);assert.deepEqual(keys(row[c]),keys(row[0]),row[0]);assert.doesNotMatch(row[c],/[가-힣]/,row[0]);}}console.log('Validated',M.messages.length,'catalogue messages');});
 test('counter suffixes never corrupt Korean words and ship classes remain intact',()=>{for(const locale of I.locales.slice(1)){for(const source of ['보급','미사일','무기','독립 행성','1급 전열함급 전함','1등급 · 탐사정','테라 · 독립 행성','관세 6.0% · 재고 갱신 30분 후'])assert.doesNotMatch(T.translate(source,locale),/[가-힣]/,source+' '+locale);}assert.equal(T.translate('미사일','en-GB'),'Missiles');assert.match(T.translate('1급 전열함급 전함','en-GB'),/First-rate/);assert.equal(T.translate('8일','en-GB'),'8 days');assert.equal(T.translate('8일','ko'),'8일');});
 test('translated search supports case folding and accents without changing original labels',()=>{assert.ok(T.matchesLocalised('시리우스 프라임','SIRIUS','en-GB'));assert.ok(T.matchesLocalised('항성 집광각','cosechadora','es-ES'));assert.ok(T.matchesLocalised('영향력','influencia','es-ES'));assert.ok(T.matchesLocalised('테라','테라','en-GB'));assert.equal(T.matchesLocalised('테라','zzzz','fr'),false);});
 test('a star name starting with 제 is never read as the ordinal 제 + number',()=>{for(const [ko,en] of galaxyPairs)for(const locale of I.locales.slice(1)){const out=T.translate(ko+' 성계',locale);assert.ok(out.includes(en)&&!/[가-힣]/.test(out),`${locale}: ${ko} -> ${out}`);}assert.equal(T.translate('제니스리스 성계','en-GB'),'Zenithris System');assert.equal(T.translate('제3 원정함대','en-GB'),'Expedition fleet 3');});
 test('user names are preserved in labels and interpolated sentences',()=>{const names=new Set(['미사일','나의 국가','독립 행성']);for(const locale of I.locales){assert.equal(T.translate('미사일',locale,0,names),'미사일');assert.equal(T.translate('나의 국가',locale,0,names),'나의 국가');assert.ok(T.translate('나의 국가 점령 영역',locale,0,names).includes('나의 국가'));assert.ok(T.translate('독립 행성에 선전포고',locale,0,names).includes('독립 행성'));}});
 test('React element keys, values, handlers and component types stay stable across languages',()=>{const handler=()=>{},source=React.createElement('div',{},['화물 ',42,React.createElement('input',{value:'내 이름',onChange:handler,placeholder:'함명·함종 검색'}),React.createElement('button',{onClick:handler},'교역')]);const ko=L.localiseNodes(source,'ko'),fr=L.localiseNodes(source,'fr');assert.equal(ko.type,fr.type);assert.equal(ko.props.children.length,fr.props.children.length);const a=ko.props.children[2],b=fr.props.children[2];assert.equal(a.key,b.key);assert.equal(a.type,b.type);assert.equal(b.props.value,'내 이름');assert.equal(b.props.onChange,handler);assert.equal(fr.props.children[3].props.onClick,handler);assert.notEqual(a.props.placeholder,b.props.placeholder);assert.equal(source.props.children[2].props.placeholder,'함명·함종 검색');});
 test('language selector exposes all autonyms and a labelled control in every locale',()=>{for(const locale of I.locales){const html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(L.LanguagePicker)));assert.ok(html.includes('<select'));assert.ok(html.includes('aria-label='));assert.ok(html.includes(I.languageOptions.find(x=>x.value===locale).label));}});
 const N=await mod('lib/i18n/nation-names.ts'),D=await mod('lib/frontier-data.ts');
 test('new campaign faction names use the selected locale, preserve species and seed, and survive reload',()=>{
  for(const locale of I.locales)for(const race of [0,3,12]){
   const base={...legacyInitial(0,719),sandbox:true},options={type:'start',race,government:C.species[race].governments[0],opponents:10};
   const korean=E.act(base,options,0),state=E.act(base,{...options,locale},0);
   assert.deepEqual(state.factions.map(f=>f.race),korean.factions.map(f=>f.race));assert.equal(state.rng,korean.rng);
   assert.deepEqual(state.factions.map(f=>f.name),korean.factions.map(f=>N.localiseNationName(f.name,locale)));
   if(locale!=='ko')assert.ok(state.factions.every(f=>!/[가-힣]/.test(f.name+f.short)));
   assert.deepEqual(E.advance(JSON.parse(JSON.stringify(state)),0).factions,state.factions);
   const emigrated=E.act(state,{...options,type:'emigrate',confirm:true,locale:'ja'},0);assert.ok(emigrated.factions.every(f=>!/[가-힣]/.test(f.name)));
  }
 });
 test('author-approved Enforcement title and exact saved aliases are consistent',()=>{
  assert.equal(N.localiseNationName('집행 전단','en-GB'),'Legion of Enforcement');assert.equal(N.localiseNationName('집행 전단','es-ES'),'Legión del Orden');assert.equal(N.localiseNationName('집행 전단','fr'),'Légion de l’Ordre');
  for(const [oldName,name] of [['Jiphaeng Flotilla','Legion of Enforcement'],['Enforcement Squadron','Legion of Enforcement'],['Flotilla Jiphaeng','Legión del Orden'],['Flottille Jiphaeng','Légion de l’Ordre']]){let s=E.act({...legacyInitial(0,719),sandbox:true},{type:'start',race:3,government:0},0);s.name='My Empire';s.factions[0].name=oldName;s=E.advance(s,0);assert.equal(s.factions[0].name,name);assert.equal(s.name,'My Empire');s.name=oldName;s=E.advance(s,0);assert.equal(s.name,name);}
 });
 test('all weighted names and sandbox founding names have six translations; novel spellings and custom input are preserved',()=>{
  assert.equal(N.localiseNationName('벨로키아 왕국','en-GB'),'Kingdom of Bellokia');assert.equal(N.localiseNationName('크라시아 공화국','en-GB'),'Krasian Republic');assert.equal(N.localiseNationName('가빈 신성 제국','en-GB'),'Holy Gabin Empire');
  for(const locale of I.locales.slice(1))for(let race=0;race<15;race++)for(let i=0;i<40;i++){const name=N.localiseNationName(D.foundingNationName(race,i/40),locale);assert.ok(!/[가-힣]/.test(name),name);assert.ok(name.length<=64);}
  const name='헤테보잔 자치령 — My own unmodified name';const state=E.act(legacyInitial(0,12),{type:'start',race:0,government:0,locale:'fr',name},0);assert.equal(state.name,name);
  const long=N.localiseNationName('헤테보잔 자치령','fr');assert.ok(long.length>24);assert.equal(E.act(legacyInitial(0,12),{type:'start',race:0,government:0,locale:'fr',name:long},0).name,long);
  for(const locale of I.locales){const html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(L.LanguagePicker)));assert.match(html,/>Languages<\/span>/);assert.match(html,/aria-label="Languages"/);}
 });
 const P=await mod('components/pvp-setup.tsx');
 test('multiplayer team, duel and free-for-all setup renders in all six new languages',()=>{for(const locale of I.locales.slice(1))for(const layout of [{mode:'teams',capacities:[5,5]},{mode:'teams',capacities:[1,1]},{mode:'teams',capacities:[3,3,4]},{mode:'ffa',capacities:[1,1,1,1]}]){const html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(P.PvpLayoutFields,{layout,onChange:()=>{}})));const missing=[...html.matchAll(/>([^<>]*[가-힣][^<>]*)</g)].map(m=>m[1]);assert.deepEqual(missing,[],locale+' '+JSON.stringify(layout));}});
 const Notice=await mod('components/permission-notice.tsx'),Frontier=await mod('lib/frontier.ts');
 test('galaxy and faction names stored in Korean read localised in every other language; typed names stay',()=>{
  const now=1800000000000;
  const s=E.act({...E.initial(now,719)},{type:'start',race:0,government:C.species[0].governments[0],opponents:6,locale:'ko'},now);
  const typed='카빌라 군체 동호회',preserved=new Set([s.name,typed,...s.factions.map(f=>f.name)].filter(n=>!N.isGeneratedNationName(n)));
  for(const locale of I.locales.slice(1))for(const x of [...s.galaxy.systems,...s.galaxy.planets,...s.factions]){const out=T.translate(x.name,locale,0,preserved);assert.ok(!/[가-힣]/.test(out),`${locale}: ${x.name} -> ${out}`);}
  for(const locale of I.locales.slice(1))assert.equal(T.translate(typed,locale,0,preserved),typed);
  for(const name of ['제1 원정함대','예비 함대 2']){assert.ok(N.isGeneratedFleetName(name));for(const locale of I.locales.slice(1))assert.ok(!/[가-힣]/.test(T.translate(name,locale)),`${locale}: ${name}`);}
  assert.equal(N.isGeneratedFleetName('제1 원정함대 동호회'),false);
 });
 test('faction event lines name the whole faction; stored seven-character short names are repaired once',()=>{
  const now=1800000000000,s=E.act({...E.initial(now,719)},{type:'start',race:0,government:C.species[0].governments[0],opponents:8,locale:'ko'},now);
  for(const f of s.factions)assert.equal(f.short,f.name);
  const long=s.factions.find(f=>f.name.length>7)??Object.assign(s.factions[0],{name:'자유 항성 약탈단'});
  long.short=long.name.slice(0,7);s.log.unshift({text:`${long.short} 세력이 행성의 지배권을 확보했습니다.`,kind:'rival',day:s.day},{text:`${long.name}과 교역`,kind:'rival',day:s.day});
  const once=E.advance(s,now),twice=E.advance(once,now);
  assert.equal(once.factions.find(f=>f.id===long.id).short,long.name);
  assert.ok(once.log.some(l=>l.text===`${long.name} 세력이 행성의 지배권을 확보했습니다.`));assert.ok(once.log.some(l=>l.text===`${long.name}과 교역`));
  const mine=x=>x.log.map(l=>l.text).filter(text=>text.includes(long.name));assert.deepEqual(mine(twice),mine(once));assert.ok(!mine(twice).some(text=>text.includes(long.name+long.name.slice(7))));
  for(const locale of I.locales.slice(1))assert.ok(!/[가-힣]/.test(T.translate(`${long.short} 세력이 행성의 지배권을 확보했습니다.`.split(' 세력')[0],locale)));
 });
 test('approval action labels translate without exposing internal command identifiers',()=>{
  const source=readFileSync(join(root,'lib/frontier.ts'),'utf8').split('const permissionLabels:')[1].split('export const permissionLabel')[0],labels=[...source.matchAll(/:'([^']+)'/g)].map(m=>m[1]);
  const missing=labels.filter(label=>I.locales.slice(1).some(locale=>/[가-힣]/.test(T.translate(label,locale))));assert.deepEqual([...new Set(missing)],[]);
 });
 test('large approval messages and persistent requests are translated in all six languages',()=>{
  for(const locale of I.locales.slice(1)){
   let s=E.act({...legacyInitial(0,719),sandbox:true},{type:'start',race:1,government:1,locale},0);s.paused=true;s.aiPaused=true;
   s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,since:0,nextRequest:20};
   for(const action of [{type:'travel',target:1},{type:'claim',target:3},{type:'planetInvest',target:0,amount:2000},{type:'nationalInvest',target:0,amount:2000}])s=E.act(s,action,0);
   for(const request of Frontier.subjectPermissions(s)){
    request.targetName='Test Planet';for(const status of ['pending','approved','denied']){request.status=status;const html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(Notice.PermissionNoticeBody,{s,request})));const missing=[...html.matchAll(/>([^<>]*[가-힣][^<>]*)</g)].map(m=>m[1]);assert.deepEqual(missing,[],locale+' '+status);}
    request.status='pending';
   }
   const html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(Notice.PermissionBanner,{requests:Frontier.subjectPermissions(s),open:()=>{}})));assert.doesNotMatch(html,/[가-힣]/,locale);
  }
 });
 const modules={'components/galaxy.tsx':['Galaxy'],'components/fleet.tsx':['Fleet'],'components/command-deck.tsx':['Shipyard','Megastructures'],'components/empire.tsx':['Empire'],'components/personnel.tsx':['Personnel','OfficerLounge'],'components/science.tsx':['Science'],'components/trade.tsx':['Trade'],'components/planet-surface.tsx':['PlanetSurface'],'components/civilization-controls.tsx':['RacialStatus'],'components/frontier-panels.tsx':['EquipmentPanel','InvestmentPanel','TroopPanel','SovereigntyPanel','VassalRecruitment']};
 let rendered=0;
 for(const [file,names] of Object.entries(modules)){const m=await mod(file);for(const name of names){for(const locale of I.locales){const race=locale==='ko'?0:[0,1,4,8,12,14][I.locales.indexOf(locale)-1];const s=E.act({...legacyInitial(0,719,10),sandbox:true},{type:'start',race,government:C.species[race].governments[0],admiral:X.admiralCandidates(race)[0].id,opponents:10},0);s.credits=s.alloy=s.science=s.influence=1e6;s.paused=true;s.name='Custom Empire';s.fleets.forEach((f,i)=>f.name='Custom Fleet '+i);const before=JSON.stringify(s);
 const child=React.createElement(m[name],{s,run:async()=>true,busy:false,planet:0,selected:0,setSelected:()=>{},fraction:0,go:()=>{},selectDestination:()=>{},confirm:()=>{}}),html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},child));assert.equal(JSON.stringify(s),before,'Rendering mutated campaign');if(locale!=='ko'){const missing=[...html.matchAll(/>([^<>]*[가-힣][^<>]*)</g)].map(m=>m[1]);assert.deepEqual(missing,[],name+' '+locale);}rendered++;
 }}}
 console.log('PASS',rendered,'localized screen renders; campaign data unchanged');passed++;
 console.log(passed,'localisation checks passed.');
}finally{rmSync(tmp,{recursive:true,force:true});}
