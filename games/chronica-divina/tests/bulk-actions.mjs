// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join,dirname,resolve,relative} from 'node:path';import {pathToFileURL,fileURLToPath} from 'node:url';import ts from 'typescript';
import React from 'react';import {renderToStaticMarkup} from 'react-dom/server';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),tmp=mkdtempSync(join(tmpdir(),'chronica-bulk-')),seen=new Set();
function compile(file){
 const output=join(tmp,relative(root,file).replace(/\.tsx?$/,'.mjs'));if(seen.has(file))return output;seen.add(file);
 let code=ts.transpileModule(readFileSync(file,'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
 code=code.replace(/(from\s*|import\s*)['"]([^'"]+)['"]/g,(_,prefix,spec)=>{
  let url;if(['next/headers','cloudflare:workers'].includes(spec))url=pathToFileURL(join(tmp,'context.mjs')).href;else if(spec==='@/lib/storage')url=pathToFileURL(join(tmp,'storage.mjs')).href;else if(spec.startsWith('.')||spec.startsWith('@/')){const base=spec.startsWith('@/')?join(root,spec.slice(2)):resolve(dirname(file),spec),source=['.ts','.tsx','/index.ts','/index.tsx'].map(ext=>base+ext).find(existsSync);if(!source)throw Error('Missing '+base);url=pathToFileURL(compile(source)).href;}else url=import.meta.resolve(spec);
  return `${prefix}'${url}'`;
 });mkdirSync(dirname(output),{recursive:true});writeFileSync(output,code);return output;
}
const mod=async file=>import(pathToFileURL(compile(join(root,file))).href);
const E=await mod('lib/engine.ts'),F=await mod('lib/frontier.ts'),O=await mod('lib/operations.ts'),C=await mod('lib/command.ts'),D=await mod('lib/frontier-data.ts'),P=await mod('lib/polity.ts');
const UI=await mod('components/frontier-panels.tsx'),Trade=await mod('components/trade.tsx'),L=await mod('components/localisation.tsx');
const now=1900000000000;
const base=(government=0,sandbox=false)=>{const s=E.act({...legacyInitial(now,731),sandbox},{type:'start',race:0,government},now);s.aiPaused=true;s.hostiles=[];s.credits=1000000;s.alloy=1000000;s.worlds[0].buildings.shield=1;s.worlds[0].garrison=77;s.worlds[0].troops={infantry:2,elite:1,armor:2,air:1};return s;};
const cargo=()=>{const s=base();s.cargo.fill(0);s.cargoCost.fill(0);s.cargoLots={};for(const i of [0,1,2]){s.cargo[i]=10;s.cargoCost[i]=1000;s.cargoLots[i]=[{planet:20,qty:10,cost:1000}];}const m=F.ensureMarket(s,0,now);m.demand[0]=4;m.demand[1]=7;m.demand[2]=0;O.syncActive(s);return s;};
let passed=0;const test=async(name,fn)=>{await fn();passed++;console.log('PASS',name);};
try{
 await test('all four troop types reach their own caps, charge scaled full costs and leave garrison intact',()=>{
  for(const government of [0,9])for(const t of D.troopTypes){const s=base(government),quote=F.troopReplenishmentQuote(s,0,t.key),before=structuredClone(s),out=E.act(s,{type:'trainTroop',target:0,key:t.key,mode:'max'},now);assert.deepEqual(s,before);assert.equal(out.worlds[0].troops[t.key],t.cap);assert.equal(out.credits,s.credits-quote.credits);assert.equal(out.alloy,s.alloy-quote.alloy);assert.equal(out.worlds[0].garrison,77);for(const other of D.troopTypes.filter(x=>x!==t))assert.equal(out.worlds[0].troops[other.key],s.worlds[0].troops[other.key]);}
 });
 await test('full, unaffordable, foreign, unusable and shieldless troop orders cannot partially charge',()=>{
  for(const alter of [s=>{s.credits=0;},s=>{s.alloy=0;},s=>{s.worlds[0].troops.air=4;},s=>{s.worlds[0].owner=1;},s=>{s.worlds[0].buildings.shield=0;},s=>{s.worlds[0].rebellion={subject:'x',deadline:now+60000};}]){const s=base();alter(s);const before=structuredClone(s);assert.throws(()=>E.act(s,{type:'trainTroop',target:0,key:'air',mode:'max'},now));assert.deepEqual(s,before);}
  assert.throws(()=>E.act(base(),{type:'trainTroop',target:0,key:'garrison',mode:'max'},now));assert.throws(()=>E.act(base(),{type:'trainTroop',target:0,key:'air',mode:'all'},now));
  const single=base();assert.equal(E.act(single,{type:'trainTroop',target:0,key:'air'},now).worlds[0].troops.air,2);
  const sandbox=base(0,true);assert.equal(E.act(sandbox,{type:'trainTroop',target:0,key:'infantry',mode:'max'},now).worlds[0].troops.infantry,20);
 });
 await test('bulk quote matches individual sales through tariff thresholds without mutating cargo or other fleets',()=>{
  const s=cargo();s.worlds[0].owner=1;s.factions[0].race=0;s.diplomacy[0]={...s.diplomacy[0],relation:29.9,treaty:'trade'};
  const other=structuredClone(s.fleets[0]);other.id=999;other.name='Other fleet';s.fleets.push(other);
  const before=structuredClone(s),q=C.bulkCargoQuote(s);assert.deepEqual(s,before);
  const individual=structuredClone(s);for(let i=0;i<s.cargo.length;i++){const n=C.maxTrade(individual,i,'sell');if(n)C.tradeGoods(individual,i,n,'sell');}
  const bulk=structuredClone(s);C.commandAction(bulk,{type:'sellCargo',target:0,key:String(s.activeFleet)},now);O.syncActive(bulk);O.syncActive(individual);
  for(const key of ['cargo','cargoCost','cargoLots','credits','stats','diplomacy','markets','fleets','xp'])assert.deepEqual(bulk[key],individual[key],key);
  assert.equal(q.quantity,11);assert.equal(q.remaining,19);assert.equal(bulk.credits-s.credits,q.total);assert.deepEqual(bulk.fleets.find(f=>f.id===999),other);assert.ok(bulk.diplomacy[0].relation>=30);
 });
 await test('bulk orders preserve demand overflow and reject zero-sale, changed fleet, changed planet and travel',()=>{
  const s=cargo(),q=C.bulkCargoQuote(s),out=E.act(s,{type:'sellCargo',target:0,key:String(s.activeFleet)},now);assert.equal(out.credits-s.credits,q.total);assert.deepEqual(out.cargo.slice(0,3),[6,3,10]);assert.equal(out.fleets.find(f=>f.id===out.activeFleet).cargo[0],6);
  for(const a of [{type:'sellCargo',target:1},{type:'sellCargo',key:'999'}])assert.throws(()=>E.act(s,a,now),/변경/);
  const empty=cargo();for(const i of Object.keys(empty.markets[0].demand))empty.markets[0].demand[i]=0;assert.throws(()=>E.act(empty,{type:'sellCargo'},now),/판매 가능한/);
  const travelling=cargo();travelling.journey={to:1,from:0,startedDay:0,doneDay:10};assert.throws(()=>E.act(travelling,{type:'sellCargo'},now),/항해 중/);
 });
 await test('ordinary and six translated troop panels expose one max button per type without Korean leakage',()=>{
  const s=base(),props={s,run:async()=>true,busy:false,planet:0};const korean=renderToStaticMarkup(React.createElement(UI.TroopPanel,props));assert.equal((korean.match(/상한까지 보충/g)||[]).length,4);assert.match(renderToStaticMarkup(React.createElement(Trade.Trade,{...props,selectDestination:()=>{}})),/화물 일괄 판매/);
  for(const locale of ['en-GB','es-ES','ja','zh-CN','de','fr']){const html=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(UI.TroopPanel,props)));assert.doesNotMatch(html,/>[^<>]*[가-힣][^<>]*</,locale);}
 });
 // Exercise production POST/CAS handlers against SQLite, with synthetic authenticated accounts only.
 const {DatabaseSync}=await import('node:sqlite'),sql=new DatabaseSync(':memory:');sql.exec(readFileSync(join(root,'drizzle/0000_schema.sql'),'utf8'));
 globalThis.__bulkHeaders=new Headers({'x-lucid-player-id':'bulk-test','x-lucid-player-email':'bulk@example.test'});
 globalThis.__bulkDatabase={prepare(query){return {bind(...args){return {async first(){return sql.prepare(query).get(...args)||null;},async run(){const r=sql.prepare(query).run(...args);return {meta:{changes:Number(r.changes)}};}};}};}};
 writeFileSync(join(tmp,'context.mjs'),"export const headers=async()=>globalThis.__bulkHeaders;export const env={CHRONICA_DEVELOPER_EMAIL:'developer@example.test'};");writeFileSync(join(tmp,'storage.mjs'),'export const database=()=>globalThis.__bulkDatabase;');
 const api=await mod('app/api/game/route.ts'),realNow=Date.now;Date.now=()=>now;
 try{await test('concurrent API requests commit bulk sales and max troop costs only once',async()=>{
  const post=(revision,action)=>api.POST(new Request('https://chronica.example/api/game',{method:'POST',headers:{origin:'https://chronica.example','content-type':'application/json'},body:JSON.stringify({revision,action})}));
  await api.GET();const id=sql.prepare('SELECT user_id FROM campaigns').get().user_id;
  for(const [s,action] of [[cargo(),{type:'sellCargo',target:0,key:'1'}],[base(),{type:'trainTroop',target:0,key:'air',mode:'max'}]]){
   if(action.type==='sellCargo')action.key=String(s.activeFleet);sql.prepare('UPDATE campaigns SET state=?,revision=10,updated_at=? WHERE user_id=?').run(JSON.stringify(s),now,id);
   const expected=E.act(s,action,now),results=await Promise.all([post(10,action),post(10,action)]);assert.deepEqual(results.map(r=>r.status).sort(),[200,409]);
   const saved=sql.prepare('SELECT * FROM campaigns WHERE user_id=?').get(id),actual=JSON.parse(saved.state);assert.equal(saved.revision,11);assert.equal(actual.credits,expected.credits);assert.equal(actual.alloy,expected.alloy);assert.deepEqual(actual.cargo,expected.cargo);assert.deepEqual(actual.worlds[0].troops,expected.worlds[0].troops);
  }
  const poor=base();poor.credits=0;sql.prepare('UPDATE campaigns SET state=?,revision=20,updated_at=? WHERE user_id=?').run(JSON.stringify(poor),now,id);const before=sql.prepare('SELECT * FROM campaigns WHERE user_id=?').get(id);assert.equal((await post(20,{type:'trainTroop',target:0,key:'air',mode:'max'})).status,400);assert.deepEqual(sql.prepare('SELECT * FROM campaigns WHERE user_id=?').get(id),before);
 });}finally{Date.now=realNow;sql.close();}
 console.log(passed,'bulk action checks passed.');
}finally{rmSync(tmp,{recursive:true,force:true});}
