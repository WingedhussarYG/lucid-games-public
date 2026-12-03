// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join,dirname,resolve,relative} from 'node:path';import {pathToFileURL,fileURLToPath} from 'node:url';import ts from 'typescript';
import React from 'react';import {renderToStaticMarkup} from 'react-dom/server';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),tmp=mkdtempSync(join(tmpdir(),'chronica-rebellion-')),seen=new Set();
function compile(file){
 const output=join(tmp,relative(root,file).replace(/\.tsx?$/,'.mjs'));if(seen.has(file))return output;seen.add(file);
 let code=ts.transpileModule(readFileSync(file,'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
 code=code.replace(/(from\s*|import\s*)['"]([^'"]+)['"]/g,(_,prefix,spec)=>{
  let url;if(['next/headers','cloudflare:workers'].includes(spec))url=pathToFileURL(join(tmp,'context.mjs')).href;else if(spec==='@/lib/storage')url=pathToFileURL(join(tmp,'storage.mjs')).href;else if(spec.startsWith('.')||spec.startsWith('@/')){const base=spec.startsWith('@/')?join(root,spec.slice(2)):resolve(dirname(file),spec),source=['.ts','.tsx','/index.ts','/index.tsx'].map(ext=>base+ext).find(existsSync);if(!source)throw Error('Missing '+base);url=pathToFileURL(compile(source)).href;}else url=import.meta.resolve(spec);
  return `${prefix}'${url}'`;
 });mkdirSync(dirname(output),{recursive:true});writeFileSync(output,code);return output;
}
const mod=async file=>import(pathToFileURL(compile(join(root,file))).href);
const E=await mod('lib/engine.ts'),S=await mod('lib/surface.ts'),B=await mod('lib/surface-rebellion.ts'),R=await mod('lib/surface-rules.ts'),F=await mod('lib/frontier.ts'),P=await mod('lib/polity.ts'),C=await mod('lib/cosmos.ts');
const UI=await mod('components/sector-rebellion.tsx'),L=await mod('components/localisation.tsx');
const base=(sandbox=false)=>{let s=E.act({...legacyInitial(0,731),sandbox},{type:'start',race:0,government:0},0);s.aiPaused=true;s.hostiles=[];s.credits=s.alloy=s.science=s.influence=1000000;s=E.act(s,{type:'sectorSurvey',target:0},0);s.worlds[0].garrison=800;s.worlds[0].buildings.shield=1;s.worlds[0].troops={infantry:12,elite:6,armor:4,air:3};return s;};
const full=(sandbox=false)=>{const s=base(sandbox),b=s.surface.boards[0];b.initialSectors=structuredClone(b.sectors);for(const t of b.sectors){t.owner=s.activeRealm;t.strength=0;t.level=3;t.fort=3;}b.pacified=true;B.ensureRebellions(s,0);B.captureSectorInvestments(b,s.activeRealm);b.unrest.protectedUntil=0;return s;};
const step=(s,ms,roll=()=>.5)=>{const c=B.rebellionClock(s),from=c.activeMs;c.activeMs+=ms;B.progressRebellions(s,{delta:ms,from},roll);};
const revolt=s=>{step(s,B.REVOLT_INTERVAL_MS,()=>0);assert.ok(s.surface.boards[0].rebellion);return s.surface.boards[0];};
const support=(s,mode,roll)=>{const b=s.surface.boards[0],r=b.rebellion;return B.suppressSectorRebellion(s,b,{type:'sectorSuppress',target:0,operation:r.id,round:r.round,mode},roll);};
let passed=0;const test=async(name,fn)=>{await fn();passed++;console.log('PASS',name);};
try{
 await test('probability boundary is one national roll and fifty worlds create at most one incident',()=>{
  for(const count of [1,5,10,20,50]){const s=full();for(let p=1;p<count;p++){s.worlds[p].owner=0;s.worlds[p].native=null;const b=structuredClone(s.surface.boards[0]);b.planet=p;s.surface.boards[p]=b;}step(s,B.REVOLT_INTERVAL_MS,()=>0);assert.equal(Object.values(s.surface.boards).filter(b=>b.rebellion).length,1);step(s,B.REVOLT_INTERVAL_MS,()=>0);assert.equal(Object.values(s.surface.boards).filter(b=>b.rebellion).length,1);}
  const no=full();step(no,B.REVOLT_INTERVAL_MS,()=>.1);assert.equal(no.surface.boards[0].rebellion,undefined);const yes=full();step(yes,B.REVOLT_INTERVAL_MS,()=>.099);assert.ok(yes.surface.boards[0].rebellion);
 });
 await test('activity uses one server anchor, exact 15-second boundary, pause and backwards-clock protection',()=>{
  const s=full();for(const at of [2500,5000,7500,10000]){const x=B.accountRebellionActivity(s,at);assert.equal(x.delta,2500);s.lastPresence=at;}assert.equal(B.rebellionClock(s).activeMs,10000);assert.equal(B.accountRebellionActivity(s,10000).delta,0);
  assert.equal(B.accountRebellionActivity(s,25000).delta,15000);s.lastPresence=25000;assert.equal(B.accountRebellionActivity(s,40001).delta,0);s.lastPresence=40001;assert.equal(B.accountRebellionActivity(s,39000).delta,0);assert.equal(B.accountRebellionActivity(s,40001).delta,0);
  s.paused=true;assert.equal(B.accountRebellionActivity(s,45000).delta,0);s.lastPresence=45000;s.paused=false;assert.equal(B.accountRebellionActivity(s,50000).delta,5000);
 });
 await test('full engine offline progression freezes sector incidents and their RNG in both modes',()=>{
  for(const sandbox of [false,true]){const s=full(sandbox),b=revolt(s),clock=structuredClone(B.rebellionClock(s)),incident=structuredClone(b.rebellion),owners=b.sectors.map(t=>t.owner);const out=E.advance(s,120*C.DAY_MS);assert.equal(out.day,s.day+120);assert.deepEqual(out.surface.boards[0].rebellion,incident);assert.deepEqual(out.surface.boards[0].sectors.map(t=>t.owner),owners);assert.deepEqual(B.rebellionClock(out),clock);}
 });
 await test('country checks wait twenty active days and first conquest protection lasts 120 plus 20 days',()=>{
  const s=full(),b=s.surface.boards[0];B.completePacification(s,b);let rolls=0;const roll=()=>{rolls++;return .5;};for(let i=0;i<139;i++)step(s,C.DAY_MS,roll);assert.equal(rolls,0);step(s,C.DAY_MS,roll);assert.equal(rolls,1);
  const blocked=full();blocked.hostiles=[{planet:0,kind:0,hp:100}];const rng=B.rebellionClock(blocked).rng;for(let i=0;i<100;i++)step(blocked,C.DAY_MS);assert.equal(B.rebellionClock(blocked).rng,rng);blocked.hostiles=[];step(blocked,19*C.DAY_MS,()=>0);assert.equal(blocked.surface.boards[0].rebellion,undefined);step(blocked,C.DAY_MS,()=>0);assert.ok(blocked.surface.boards[0].rebellion);
 });
 await test('spread is 60 active days, preserves all investment and ends at original control without changing owner',()=>{
  const s=full(),b=revolt(s),invest=structuredClone(b.unrest.investments);step(s,59*C.DAY_MS);assert.equal(b.sectors.filter(t=>t.owner!==s.activeRealm).length,1);step(s,C.DAY_MS);assert.equal(b.sectors.filter(t=>t.owner!==s.activeRealm).length,2);
  for(let i=0;i<6;i++)step(s,B.SPREAD_MS);assert.equal(b.rebellion.restored,true);assert.equal(b.sectors.filter(t=>t.owner===s.activeRealm).length,4);assert.equal(s.worlds[0].owner,0);assert.deepEqual(b.unrest.investments,invest);assert.equal(b.sectors[0].level,3);assert.equal(b.sectors[0].fort,3);
  B.completePacification(s,b);assert.equal(b.rebellion,undefined);assert.ok(b.sectors.every(t=>t.level===3&&t.fort===3));assert.equal(b.unrest.protectedUntil,B.rebellionClock(s).activeMs+B.PLANET_PROTECTION_MS);
 });
 await test('failed rapid drop consumes one casualty; the second valid attempt wins and duplicates do nothing',()=>{
  const s=full(),b=revolt(s),r=b.rebellion,first={type:'sectorSuppress',operation:r.id,round:0,mode:'drop'};B.suppressSectorRebellion(s,b,first,()=>.999);assert.equal(s.worlds[0].garrison,780);assert.equal(r.deployed,19);assert.equal(r.round,1);
  const before=structuredClone(s);assert.throws(()=>B.suppressSectorRebellion(s,b,first,()=>0),/만료/);assert.deepEqual(s,before);assert.throws(()=>support(s,'drop',()=>0),/다음 활동/);
  step(s,B.RAPID_TURN_MS);support(s,'drop',()=>.999);assert.equal(b.rebellion,undefined);assert.equal(s.worlds[0].garrison,799);assert.equal(B.rebellionClock(s).protectedUntil,B.rebellionClock(s).activeMs+B.COUNTRY_PROTECTION_MS);
 });
 await test('air support has one-turn cooldown, a ground penalty and cannot be reused by immediate landing',()=>{
  const s=full(),b=revolt(s),air=s.worlds[0].troops.air;support(s,'air',()=>.999);assert.equal(s.worlds[0].troops.air,air);step(s,B.RAPID_TURN_MS);assert.throws(()=>support(s,'air',()=>0),/항공/);
  const landed=E.act(s,{type:'sectorStart',target:0,source:0,amount:50,mode:'manual'},0);assert.equal(landed.surface.operation.battle.airReadyRound,1);assert.equal(landed.surface.operation.battle.airPenaltyRound,0);
  step(s,B.RAPID_TURN_MS);support(s,'air',()=>.999);assert.equal(b.rebellion,undefined);assert.equal(s.worlds[0].troops.air,air);
 });
 await test('invalid supports preserve money, soldiers, RNG and attempts; refund is once when orbit is full',()=>{
  const s=full(),b=revolt(s);s.worlds[0].garrison=0;s.worlds[0].troops.air=0;const before=structuredClone(s);assert.throws(()=>support(s,'drop',()=>0));assert.throws(()=>support(s,'air',()=>0));assert.deepEqual(s,before);
  s.worlds[0].garrison=800;support(s,'drop',()=>.999);s.worlds[0].garrison=800;step(s,B.RAPID_TURN_MS);const credits=s.credits;support(s,'drop',()=>.999);assert.equal(s.worlds[0].garrison,800);assert.equal(s.credits,credits+19*5);const paid=s.credits;B.completePacification(s,b);assert.equal(s.credits,paid);
 });
 await test('migration preserves multiple incidents, late stages and ongoing battle state without replaying offline time',()=>{
  const s=full();delete s.surface.rebellions;const a=s.surface.boards[0];delete a.unrest;a.pacified=false;a.sectors[4].owner='rebels';a.rebellion={startedDay:0,nextSpreadDay:50};s.day=45;
  const b=structuredClone(a);b.planet=1;b.rebellion.nextSpreadDay=44;s.worlds[1].owner=0;s.surface.boards[1]=b;B.ensureRebellions(s,1000000);assert.equal(B.rebellionClock(s).activeMs,0);assert.equal(B.rebellionIsEarly(a),false);assert.equal(a.rebellion.nextSpreadMs-a.rebellion.elapsedMs,5*C.DAY_MS);assert.ok(a.rebellion.id!==b.rebellion.id);
  const saved=structuredClone(s);B.ensureRebellions(s,2000000);assert.deepEqual(s,saved);step(s,C.DAY_MS,()=>0);assert.equal(a.sectors.filter(t=>t.owner==='rebels').length,1);assert.equal(b.sectors.filter(t=>t.owner==='rebels').length,2);assert.equal(Object.values(s.surface.boards).filter(x=>x.rebellion).length,2);
  for(const mode of ['manual','auto']){let q=base();q=E.act(q,{type:'sectorStart',target:0,source:0,amount:50,mode},0);delete q.surface.rebellions;const op=structuredClone(q.surface.operation);B.ensureRebellions(q,100);assert.deepEqual(q.surface.operation,op);}
 });
 await test('automatic battles preserve remaining spread time and manual battles also protect vassal deadlines',()=>{
  const s=full(),b=revolt(s);step(s,B.SPREAD_MS-1000);let q=E.act(s,{type:'sectorStart',target:0,source:0,amount:50,mode:'manual'},0);q.worlds[2].rebellion={subject:'test',deadline:100000};const elapsed=q.surface.boards[0].rebellion.elapsedMs,clock=B.rebellionClock(q).activeMs;const out=E.advance(q,3600000);assert.equal(B.rebellionClock(out).activeMs,clock);assert.equal(out.surface.boards[0].rebellion.elapsedMs,elapsed);assert.equal(out.worlds[2].rebellion.deadline,3700000);assert.equal(E.advance(out,3600000).worlds[2].rebellion.deadline,3700000);
  const running=structuredClone(q);running.surface.operation.battle.mode='auto';delete running.surface.operation.clock;running.paused=false;const x=B.accountRebellionActivity(running,10000);B.progressRebellions(running,x);assert.equal(running.surface.boards[0].rebellion.elapsedMs,elapsed);running.surface.operation=null;step(running,999);assert.equal(running.surface.boards[0].sectors.filter(t=>t.owner!=='player').length,1);step(running,1);assert.equal(running.surface.boards[0].sectors.filter(t=>t.owner!=='player').length,2);
 });
 await test('realm switching preserves stable-ID clocks and internal realm simulation adds activity only once',()=>{
  let s=full(true);s=E.advance(s,10000);assert.equal(B.rebellionClock(s).activeMs,10000);const original=s.activeRealm;P.materializeRealm(s,0);s=E.advance(s,20000);assert.equal(B.rebellionClock(s).activeMs,20000);
  s=E.act(s,{type:'devControlFaction',target:0},20000);s=E.advance(s,30000);assert.equal(B.rebellionClock(s).activeMs,10000);const back=s.factions.findIndex(f=>f.id===original);s=E.act(s,{type:'devControlFaction',target:back},30000);s=E.advance(s,40000);assert.equal(B.rebellionClock(s).activeMs,30000);
 });
 await test('economics are smooth, special influence remains restricted and reconquest never refills a market',()=>{
  const s=full(),b=s.surface.boards[0],market=F.ensureMarket(s,0,0);market.quota.alloy=100;const beforeCredits=s.credits;for(const count of [12,11,8,6,4,1]){for(const t of b.sectors)t.owner=t.id<count?s.activeRealm:'rebels';const c=S.surfaceControl(s,0),r=count/12;assert.equal(c.tax,r*(1+.25*r));assert.equal(c.resources,r);assert.equal(c.populationDefense,r*(1+2*r));assert.equal(c.developmentLimit,Math.ceil(8*r));assert.equal(c.facilityLimit,Math.ceil(3*r));}F.ensureMarket(s,0,0);const after=structuredClone(s.markets[0]);B.completePacification(s,b);assert.deepEqual(s.markets[0],after);assert.equal(s.credits,beforeCredits);assert.equal(E.yieldFor(s,0).influence,0);for(const biome of [8,9,11]){const p=C.planets.find(p=>p.biome===biome).id;s.worlds[p].owner=0;s.worlds[p].native=null;assert.ok(E.yieldFor(s,p).influence>0);}
 });
 await test('normal and sandbox show identical incident controls and translated policy in all six languages',()=>{
  for(const sandbox of [false,true]){const s=full(sandbox);revolt(s);const props={s,planet:0,busy:false,run:async()=>true};const html=renderToStaticMarkup(React.createElement(UI.SectorRebellionPanel,props));assert.match(html,/원격 궤도 강하/);assert.match(html,/원격 공중 강습/);assert.match(html,/60활동일/);
   for(const locale of ['en-GB','es-ES','ja','zh-CN','de','fr']){const translated=renderToStaticMarkup(React.createElement(L.LanguageProvider,{initialLocale:locale},React.createElement(UI.SectorRebellionPanel,props)));assert.doesNotMatch(translated,/>[^<>]*[가-힣][^<>]*</,locale);}
  }
 });
 await test('regular landing restores saved investments and retreat cannot reset shared air cooldown',()=>{
  for(const sandbox of [false,true]){
   const s=full(sandbox);revolt(s);let q=E.act(s,{type:'sectorStart',target:0,source:0,amount:50,mode:'manual'},0),op=q.surface.operation,target=q.surface.boards[0].sectors.find(t=>t.owner!==q.activeRealm).id;
   q.surface.boards[0].rebellion.attempts=1;q=E.act(q,{type:'sectorOrder',target:0,operation:op.battle.id,round:0,key:'drop',sector:target},0);
   assert.equal(q.surface.operation,null);assert.equal(q.surface.boards[0].rebellion,undefined);assert.ok(q.surface.boards[0].sectors.every(t=>t.level===3&&t.fort===3));
   q=E.act(s,{type:'sectorStart',target:0,source:0,amount:50,mode:'manual'},0);op=q.surface.operation;let seed=1;while(((Math.imul(seed,1664525)+1013904223)>>>0)/4294967296<.99)seed++;op.battle.rng=seed;
   q=E.act(q,{type:'sectorOrder',target:0,operation:op.battle.id,round:0,key:'airstrike',sector:target},0);assert.equal(q.surface.boards[0].rebellion.attempts,1);op=q.surface.operation;
   q=E.act(q,{type:'sectorRetreat',target:0,operation:op.battle.id,round:op.battle.round},0);assert.equal(B.rapidSuppressionStatus(q,q.surface.boards[0]).airWaitMs,2*B.RAPID_TURN_MS);step(q,B.RAPID_TURN_MS);assert.throws(()=>support(q,'air',()=>0),/항공/);step(q,B.RAPID_TURN_MS);support(q,'air',()=>.999);assert.equal(q.surface.boards[0].rebellion,undefined);
  }
 });
 await test('income changes next day without retroactive payment; vassal deadlines still expire offline and paused',()=>{
  let s=full();revolt(s);const before=s.credits,income=E.dailyYield(s);s=E.advance(s,C.DAY_MS);assert.equal(s.credits,Math.round((before+income.credits)*100)/100);const low=E.yieldFor(s,0).credits,paid=s.credits;B.completePacification(s,s.surface.boards[0]);assert.equal(s.credits,paid);assert.ok(E.yieldFor(s,0).credits>low);
  const next=E.dailyYield(s);assert.equal(E.advance(s,2*C.DAY_MS).credits,Math.round((paid+next.credits)*100)/100);
  for(const paused of [false,true]){const q=full(),subject=q.factions[0].id,p=q.worlds.findIndex(w=>w.owner===1);q.sovereignty[subject]={subject,overlord:q.activeRealm,kind:'vassal',since:0};q.worlds[p].rebellion={subject,deadline:3600000};q.paused=paused;const out=E.advance(q,3600001);assert.equal(out.worlds[p].rebellion,null);assert.equal(out.sovereignty[subject],undefined);assert.equal(B.rebellionClock(out).activeMs,0);}
 });
 await test('legacy incidents all remain until suppressed and block new incidents independently of the new limit',()=>{
  const s=full(),a=revolt(s),b=structuredClone(a);b.planet=1;b.rebellion.id++;s.worlds[1].owner=0;s.worlds[1].native=null;s.surface.boards[1]=b;B.completePacification(s,a);step(s,B.COUNTRY_PROTECTION_MS+B.REVOLT_INTERVAL_MS,()=>0);assert.equal(a.rebellion,undefined);assert.ok(b.rebellion);assert.equal(B.rebellionClock(s).checkMs,0);
 });
 await test('100000 qualified national trials have 9.7–10.3 percent incidence with uniform targets',()=>{
  const s=full(),count=50;for(let p=1;p<count;p++){s.worlds[p].owner=0;s.worlds[p].native=null;const b=structuredClone(s.surface.boards[0]);b.planet=p;s.surface.boards[p]=b;}
  s.markets={};const clock=B.rebellionClock(s),frequency=Array(count).fill(0);let events=0;
  for(let i=0;i<100000;i++){const from=clock.activeMs;clock.activeMs+=B.REVOLT_INTERVAL_MS;B.progressRebellions(s,{from,delta:B.REVOLT_INTERVAL_MS});const incident=Object.values(s.surface.boards).filter(b=>b.rebellion);assert.ok(incident.length<=1);if(incident.length){events++;frequency[incident[0].planet]++;B.completePacification(s,incident[0]);clock.protectedUntil=0;incident[0].unrest.protectedUntil=0;}}
  const rate=events/100000,expected=events/count,chiSquared=frequency.reduce((n,v)=>n+(v-expected)**2/expected,0);assert.ok(rate>=.097&&rate<=.103,rate);assert.ok(chiSquared<85.35,chiSquared);console.log(JSON.stringify({seed:731,trials:100000,events,rate,targetChiSquared:chiSquared,df:49,min:Math.min(...frequency),max:Math.max(...frequency)}));
 });
 // The production handlers and SQLite CAS verify multi-tab time and one-time troop settlement.
 const {DatabaseSync}=await import('node:sqlite'),sql=new DatabaseSync(':memory:');sql.exec(readFileSync(join(root,'drizzle/0000_schema.sql'),'utf8'));
 globalThis.__rebellionHeaders=new Headers({'x-lucid-player-id':'rebellion-test','x-lucid-player-email':'rebellion@example.test'});
 globalThis.__rebellionDatabase={prepare(query){return {bind(...args){return {async first(){return sql.prepare(query).get(...args)||null;},async run(){const r=sql.prepare(query).run(...args);return {meta:{changes:Number(r.changes)}};}};}};}};
 writeFileSync(join(tmp,'context.mjs'),"export const headers=async()=>globalThis.__rebellionHeaders;export const env={CHRONICA_DEVELOPER_EMAIL:'developer@example.test'};");writeFileSync(join(tmp,'storage.mjs'),'export const database=()=>globalThis.__rebellionDatabase;');
 const api=await mod('app/api/game/route.ts'),realNow=Date.now;let now=0;Date.now=()=>now;
 try{await test('ordinary API commits rapid suppression once and concurrent polls never double active time',async()=>{
  const post=(revision,action)=>api.POST(new Request('https://chronica.example/api/game',{method:'POST',headers:{origin:'https://chronica.example','content-type':'application/json'},body:JSON.stringify({revision,action})}));
  await api.GET();const id=sql.prepare('SELECT user_id FROM campaigns').get().user_id,s=full(),b=revolt(s);b.rebellion.attempts=1;const action={type:'sectorSuppress',target:0,operation:b.rebellion.id,round:0,mode:'drop'};
  sql.prepare('UPDATE campaigns SET state=?,revision=10,updated_at=? WHERE user_id=?').run(JSON.stringify(s),now,id);const expected=E.act(s,action,now),results=await Promise.all([post(10,action),post(10,action)]);assert.deepEqual(results.map(r=>r.status).sort(),[200,409]);
  const saved=sql.prepare('SELECT * FROM campaigns WHERE user_id=?').get(id),actual=JSON.parse(saved.state);assert.equal(saved.revision,11);assert.equal(actual.surface.boards[0].rebellion,undefined);assert.equal(actual.worlds[0].garrison,expected.worlds[0].garrison);assert.equal(actual.credits,expected.credits);
  assert.equal((await post(11,action)).status,400);assert.deepEqual(sql.prepare('SELECT * FROM campaigns WHERE user_id=?').get(id),saved);
  const start=B.rebellionClock(actual).activeMs;now=10000;const polls=await Promise.all([api.GET(),api.GET(),api.GET()]);assert.ok(polls.every(r=>r.status===200));const after=JSON.parse(sql.prepare('SELECT state FROM campaigns WHERE user_id=?').get(id).state);assert.equal(B.rebellionClock(after).activeMs,start+10000);
  const off=full();revolt(off);off.surface.rebellions.clockAt=now;off.lastPresence=off.lastAt=now;sql.prepare('UPDATE campaigns SET state=?,revision=30,updated_at=? WHERE user_id=?').run(JSON.stringify(off),now,id);const incident=structuredClone(off.surface.boards[0].rebellion),clock=structuredClone(B.rebellionClock(off));now+=604800000;const response=await api.GET();assert.equal(response.status,200);const away=(await response.json()).state;assert.deepEqual(away.surface.boards[0].rebellion,incident);assert.deepEqual(B.rebellionClock(away),clock);assert.equal(away.day,off.day+120);
 });}finally{Date.now=realNow;sql.close();}
 console.log(passed,'rebellion v2 checks passed.');
}finally{rmSync(tmp,{recursive:true,force:true});}
