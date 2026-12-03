// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync,existsSync,readdirSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join,dirname,resolve,relative} from 'node:path';
import {pathToFileURL,fileURLToPath} from 'node:url';
import {AsyncLocalStorage} from 'node:async_hooks';
import {DatabaseSync} from 'node:sqlite';
import ts from 'typescript';
import React from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),tmp=mkdtempSync(join(tmpdir(),'chronica-mega-')),seen=new Set();
function compile(file){
 const output=join(tmp,relative(root,file).replace(/\.tsx?$/,'.mjs'));if(seen.has(file))return output;seen.add(file);
 let code=ts.transpileModule(readFileSync(file,'utf8'),{fileName:file,compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
 code=code.replace(/(from\s*|import\s*)['"]([^'"]+)['"]/g,(_,prefix,spec)=>{
  let url;if(spec==='next/headers'||spec==='@/lib/storage')url=pathToFileURL(join(tmp,'context.mjs')).href;
  else if(spec.startsWith('.')||spec.startsWith('@/')){const base=spec.startsWith('@/')?join(root,spec.slice(2)):resolve(dirname(file),spec),source=['.ts','.tsx','/index.ts','/index.tsx'].map(ext=>base+ext).find(existsSync);if(!source)throw Error('Missing '+base);url=pathToFileURL(compile(source)).href;}else url=import.meta.resolve(spec);
  return `${prefix}'${url}'`;
 });mkdirSync(dirname(output),{recursive:true});writeFileSync(output,code);return output;
}
writeFileSync(join(tmp,'context.mjs'),'export const headers=async()=>globalThis.__pvpHeaders.getStore()??new Headers();export const database=()=>globalThis.__pvpDatabase;');
const mod=async file=>import(pathToFileURL(compile(join(root,file))).href),P=await mod('lib/pvp.ts'),S=await mod('lib/pvp-store.ts'),C=await mod('lib/cosmos.ts'),E=await mod('lib/engine.ts'),M=await mod('lib/megastructures.ts'),T=await mod('lib/i18n/translate.ts'),MG=await mod('lib/i18n/mega-conquest.ts'),MapUI=await mod('components/galaxy.tsx'),MegaUI=await mod('components/command-deck.tsx'),G=await mod('lib/multiplayer-galaxy.ts'),O=await mod('lib/operations.ts'),X=await mod('lib/expansion.ts'),D=await mod('lib/command.ts'),L=await mod('lib/polity.ts'),SH=await mod('lib/ships.ts'),api=await mod('app/api/pvp/route.ts'),galaxyApi=await mod('app/api/pvp/campaign/route.ts');
const sql=new DatabaseSync(':memory:');for(const f of readdirSync(join(root,'drizzle')).filter(f=>f.endsWith('.sql')).sort())sql.exec(readFileSync(join(root,'drizzle',f),'utf8'));
// Real SQLite statements and atomic batches, with asynchronous reads to exercise CAS retries.
const db={prepare(query){const statement=args=>({bind(...next){return statement(next);},async first(){return sql.prepare(query).get(...args)??null;},async all(){return{results:sql.prepare(query).all(...args)};},runSync(){const r=sql.prepare(query).run(...args);return{meta:{changes:Number(r.changes)}};},async run(){return this.runSync();}});return statement([]);},async batch(statements){sql.exec('BEGIN');try{const results=statements.map(s=>s.runSync());sql.exec('COMMIT');return results;}catch(e){sql.exec('ROLLBACK');throw e;}}};
globalThis.__pvpDatabase=db;globalThis.__pvpHeaders=new AsyncLocalStorage();
const store=new S.PvpStore(db),NOW=1_800_000_000_000,realNow=Date.now;let clock=NOW;Date.now=()=>clock;
const config=(team='blue',tier=20,race=0,category='warship',name='지휘관')=>({team,race,name,hull:P.pvpHulls(tier,race).find(h=>h.category===category).id});
const room=(seed=23,tier=20)=>P.createPvpRoom('1234ABCD','검증 함대전',tier,'host',config('blue',tier),NOW,seed);
const command=(r,u,type,extra={},at=NOW)=>P.pvpAction(r,u,{type,setupVersion:r.setupVersion,rosterVersion:r.rosterVersion,...extra},at);
const start=()=>{const r=room();command(r,'host','start');return r;};
const id=()=>crypto.randomUUID();
const authenticated=(user,fn,email)=>{const h=new Headers();if(user)h.set('x-lucid-player-id',user);if(email)h.set('x-lucid-player-email',email);return globalThis.__pvpHeaders.run(h,fn);};
const post=(user,action,code,extra={})=>authenticated(user,()=>api.POST(new Request('https://chronica.example/api/pvp',{method:'POST',headers:{origin:extra.origin??'https://chronica.example','content-type':'application/json'},body:JSON.stringify({requestId:extra.requestId??id(),...(code?{room:code}:{}),action,...extra.body})})),extra.email);
const get=(user,code,email)=>authenticated(user,()=>api.GET(new Request('https://chronica.example/api/pvp'+(code?'?room='+code:''))),email);
let passed=0;const test=async(name,fn)=>{try{await fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
const solo=(seed=719,race=0,n=10)=>E.act(legacyInitial(NOW,seed),{type:'start',race,government:C.species[race].governments[0],opponents:n},NOW);
const rich=s=>Object.assign(s,{credits:100_000_000,alloy:100_000_000,science:100_000_000,influence:100_000_000});
const unlocked=s=>Object.assign(rich(s),{rank:4,tech:{nav:4,arms:4,industry:4,society:4,physics:4}});
const order=(s,a)=>E.act(s,a,s.lastAt);
const complete=(s,kind='sunshell',owner=s.activeRealm,system=0)=>{s.megastructures=[{id:1,kind,system,stage:3,startedDay:0,doneDay:null,ownerRealm:owner,builderRealm:owner,builderName:'Builder',builderColor:'#123456',condition:'active',revision:1}];s.nextMega=2;return s;};
function assaultSeed(chance,outcome){for(let seed=1;seed<100000;seed++){const r={rng:seed},destroyed=E.rng(r)<.075,won=!destroyed&&E.rng(r)<chance;if(outcome==='destroyed'?destroyed:!destroyed&&won===(outcome==='won'))return seed;}throw Error('seed unavailable');}
const shared=(humans=2,slots=humans)=>{const r=P.createPvpRoom('87654321','Shared galaxy',20,'host',config('blue',20,0),NOW,23,{mode:'ffa',capacities:Array(slots).fill(1)},'galaxy');for(let n=1;n<humans;n++)command(r,'guest'+n,'join',config(P.pvpTeams(r.layout)[n].id,20,[0,5,3,6][n%4]));for(let n=1;n<humans;n++)command(r,'guest'+n,'ready',{ready:true});command(r,'host','start');return r;};
const sharedOrder=(r,user,action)=>{const seat=r.players.find(p=>p.owner===user);command(r,user,'campaign',{campaignAction:action,campaignRevision:r.campaign.multiplayer.revisions[seat.realm]});};
const galaxyGet=(user,room)=>authenticated(user,()=>galaxyApi.GET(new Request('https://chronica.example/api/pvp/campaign?room='+room)));
const galaxyPost=(user,room,action,revision=0,requestId=id(),origin='https://chronica.example')=>authenticated(user,()=>galaxyApi.POST(new Request('https://chronica.example/api/pvp/campaign?room='+room,{method:'POST',headers:{origin,'content-type':'application/json','x-game-request-id':requestId},body:JSON.stringify({action,revision})})));
try{
 await test('random single-player rosters and capitals preserve all counts, uniqueness and the chosen home',()=>{
  const rosters=new Set(),homes=new Set();for(let seed=1;seed<=20;seed++)for(let n=1;n<=10;n++){const s=solo(seed,seed%2?0:3,n);assert.equal(s.factions.length,n);assert.equal(new Set([s.race,...s.factions.map(f=>f.race)]).size,n+1);assert.equal(new Set(s.factions.map(f=>f.home)).size,n);for(const [i,f]of s.factions.entries()){assert.ok(!C.species[f.race].hidden);assert.equal(s.worlds[f.home*3].owner,i+1);}if(n===4){rosters.add(s.factions.map(f=>f.race).join());homes.add(s.factions.map(f=>f.home).join());}}
  assert.ok(rosters.size>10);assert.ok(homes.size>10);for(const home of X.homePlanets){const s=E.act(legacyInitial(NOW,123),{type:'start',race:0,government:0,home,opponents:10},NOW);assert.equal(s.capital,home);assert.ok(s.factions.every(f=>f.home!==C.planets[home].system));}
 });
 await test('dispatch records only successful orders and survives cancellation and reload independently per fleet',()=>{
  let s=rich(solo());s=order(s,{type:'createFleet'});s=order(s,{type:'dispatch',key:'2',target:3,mode:'science'});assert.deepEqual(s.fleets[1].lastDispatch,{to:3,mode:'science'});assert.equal(s.fleets[0].lastDispatch,undefined);
  s=order(s,{type:'dispatchAdjust',target:2,mode:'cancel'});assert.deepEqual(s.fleets[1].lastDispatch,{to:3,mode:'science'});s=E.advance(JSON.parse(JSON.stringify(s)),s.lastAt);assert.deepEqual(s.fleets[1].lastDispatch,{to:3,mode:'science'});const snapshot=JSON.stringify(s);assert.throws(()=>order(s,{type:'dispatch',key:'2',target:999,mode:'science'}));assert.equal(JSON.stringify(s),snapshot);
 });
 await test('ordinary megastructure unlock requires empire rank AND every research branch; all costs and times are tenfold',()=>{
  const original={sunshell:[180000,7000,3000,24],bioband:[240000,10000,5000,30],science:[160000,6000,4000,20],farsight:[130000,5000,4500,18],gravwell:[220000,8000,5000,28],shipyard:[200000,9000,2500,24],command:[190000,7500,3500,22],forum:[150000,5000,2000,18]};
  for(const def of M.megastructures)assert.deepEqual([def.cost,def.alloy,def.science,def.days],original[def.key].map(x=>x*10));
  let s=unlocked(solo());for(let p=0;p<3;p++)s.worlds[p].owner=0;assert.equal(s.sandbox,false);assert.throws(()=>order({...s,rank:3},{type:'megaBuild',key:'sunshell',target:0}),/4단계/);
  for(const key of Object.keys(s.tech))assert.throws(()=>order({...s,tech:{...s.tech,[key]:3}},{type:'megaBuild',key:'sunshell',target:0}),/4단계/);
  const def=M.megastructures[0],before={credits:s.credits,alloy:s.alloy,science:s.science};s=order(s,{type:'megaBuild',key:'sunshell',target:0});assert.equal(s.credits,before.credits-def.cost);assert.equal(s.alloy,before.alloy-def.alloy);assert.equal(s.science,before.science-def.science);assert.equal(s.megastructures[0].doneDay-s.day,def.days);
  // Fast-forward only this construction queue so random wars do not invalidate a 1,440-day economic fixture.
  for(let stage=1;stage<=3;stage++){s.day=s.megastructures[0].doneDay;D.commandTick(s);assert.equal(s.megastructures[0].stage,stage);if(stage<3){const before=s.credits;s=order(s,{type:'megaUpgrade',target:1});assert.equal(s.megastructures[0].doneDay-s.day,def.days*(stage+1));assert.equal(s.credits,before-def.cost*(stage+1));}}
  assert.equal(M.megaYield(s).credits,20000);assert.equal(M.megaOperational(s,s.megastructures[0]),true);assert.equal(M.megaBuildAllowed(unlocked(solo(4,14))),false);
 });
 await test('mobile fortress costs are fivefold, time twofold, with combat specs and non-fortress prices unchanged',()=>{
  const previous=JSON.parse(readFileSync(join(root,'tests/fixtures/fortress-before.json'),'utf8'));
  for(const old of previous){const h=SH.hulls[old.id];assert.equal(h.cost,old.cost*(h.category==='fortress'?5:1));assert.equal(h.alloy,old.alloy*(h.category==='fortress'?5:1));assert.equal(SH.shipBuildDays(h,1,0,0),old.days*(h.category==='fortress'?2:1));for(const key of ['hp','power','speed','armor'])assert.equal(h[key],old[key]);}
 });
 await test('capture uses real fleet strength and succeeds only once, then requires half total resources to reactivate',()=>{
  let s=complete(unlocked(solo()),'sunshell','rival-1');s.factions[0].id='rival-1';s.planet=0;s.hostiles=[];s.hp=E.shipStats(s).hp;
  const q=M.megaAssaultQuote(s,s.megastructures[0]);const stronger=structuredClone(s);stronger.fleets[0].ships[0].hull=SH.hulls.findIndex(h=>h.tier===20&&h.category==='fortress');stronger.ship=stronger.fleets[0].ships[0].hull;stronger.hp=E.shipStats(stronger).hp;assert.ok(M.megaAssaultQuote(stronger,stronger.megastructures[0]).chance>q.chance);
  s.rng=assaultSeed(q.chance,'won');const money=s.credits;s=order(s,{type:'megaAttack',target:1,amount:1});const m=s.megastructures[0];assert.equal(m.ownerRealm,s.activeRealm);assert.equal(m.condition,'damaged');assert.equal(m.builderName,'Builder');assert.equal(M.megaYield(s).credits,0);assert.equal(s.credits,money-q.cost.credits);assert.throws(()=>order(s,{type:'megaAttack',target:1,amount:1}));
  const repair=M.megaRepairCost('sunshell'),full=M.megaTotalCost('sunshell');for(const k of Object.keys(full))assert.equal(repair[k],full[k]/2);const before={credits:s.credits,alloy:s.alloy,science:s.science};s=order(s,{type:'megaRepair',target:1,amount:m.revision});for(const k of Object.keys(repair))assert.equal(s[k],before[k]-repair[k]);assert.equal(M.megaYield(s).credits,20000);assert.throws(()=>order(s,{type:'megaRepair',target:1,amount:s.megastructures[0].revision}));
 });
 await test('destruction is exactly 7.5%, permanent, and failed attacks preserve ownership with a cooldown',()=>{
  assert.equal(M.MEGA_DESTRUCTION_CHANCE,.075);for(const outcome of ['destroyed','lost']){let s=complete(unlocked(solo()),'command','rival-1');const owner=s.factions[0].id;s.megastructures[0].ownerRealm=owner;s.hp=E.shipStats(s).hp;s.rng=assaultSeed(M.megaAssaultQuote(s,s.megastructures[0]).chance,outcome);s=order(s,{type:'megaAttack',target:1,amount:1});assert.equal(s.megastructures[0].ownerRealm,owner);assert.equal(M.megaBonus(s,'power'),0);assert.equal(s.megastructures[0].condition,outcome==='destroyed'?'destroyed':'active');assert.throws(()=>order(s,{type:'megaAttack',target:1,amount:2}),outcome==='destroyed'?/파괴/:/정리/);if(outcome==='destroyed')assert.throws(()=>order(s,{type:'megaRepair',target:1,amount:2}),/파괴/);}
 });
 await test('legacy per-realm structures migrate once into a shared registry without losing original ownership',()=>{
  let s=solo();L.materializeRealm(s,0);delete s.megaVersion;s.megastructures=[{id:1,kind:'sunshell',system:0,stage:3,doneDay:null,startedDay:0}];s.realmStates[s.factions[0].id].megastructures=[{id:1,kind:'science',system:2,stage:3,doneDay:null,startedDay:0}];M.ensureMegastructures(s);assert.equal(s.megastructures.length,2);assert.equal(new Set(s.megastructures.map(m=>m.id)).size,2);const ids=s.megastructures.map(m=>m.id),owner=s.activeRealm;L.switchRealm(s,0,true);assert.equal(s.megastructures.find(m=>m.kind==='sunshell').ownerRealm,owner);assert.equal(M.megaYield(s).credits,0);assert.equal(M.megaYield(s).science,2500);M.ensureMegastructures(s);assert.deepEqual(s.megastructures.map(m=>m.id),ids);assert.deepEqual(E.advance(JSON.parse(JSON.stringify(s)),s.lastAt).megastructures,s.megastructures);
 });
 await test('shared galaxies give all seats ordinary equal starts and stable nation indices across account switches',()=>{
  for(const count of [2,3,10]){const r=shared(Math.min(count,3),count);assert.equal(r.game,'galaxy');assert.equal(r.players.length,count);assert.ok(!('campaign'in P.publicPvp(r,'host',NOW)));for(const p of r.players){const s=G.publicSharedGalaxy(r,p);assert.equal(s.activeRealm,p.realm);assert.equal(s.race,p.race);assert.equal(s.sandbox,false);assert.equal(s.rank,0);assert.equal(E.colonyCount(s),1);assert.equal(s.credits,6500);assert.equal(s.worlds[s.capital].owner,0);assert.equal(s.controlLost,false);assert.ok(s.hp>0);assert.ok(!M.megaUnlocked(s));}
   const a=G.publicSharedGalaxy(r,r.players[0]),ids=a.factions.map(f=>f.id),owners=a.worlds.map(w=>w.owner);for(let i=0;i<4;i++){sharedOrder(r,'guest1',{type:'renameNation',name:'Guest '+i});sharedOrder(r,'host',{type:'renameNation',name:'Host '+i});const view=G.publicSharedGalaxy(r,r.players[0]);assert.deepEqual(view.factions.map(f=>f.id),ids);assert.deepEqual(view.worlds.map(w=>w.owner),owners);assert.equal(view.name,'Host '+i);}
  }
 });
 await test('shared commands do not reset the world clock or permit pause, reset, developer controls or friendly fire',()=>{
  const r=shared(),before=r.campaign.lastAt,target=r.campaign.capital+1;sharedOrder(r,'host',{type:'travel',target});assert.equal(r.campaign.lastAt,before);for(const type of ['pause','resetProgress','emigrate','devRestore','devControlFaction'])assert.throws(()=>sharedOrder(r,'host',{type}));P.advancePvp(r,NOW+C.DAY_MS);const host=G.publicSharedGalaxy(r,r.players[0]),guest=G.publicSharedGalaxy(r,r.players[1]);assert.equal(host.day,1);assert.equal(guest.day,1);assert.equal(host.planet,target);assert.ok(host.credits>6500);assert.ok(guest.credits>6500);
  const p=r.players[1];r.campaign.multiplayer.players[p.realm].team='blue';G.selectRealm(r.campaign,r.players[0].realm);complete(r.campaign,'sunshell',p.realm,0);r.campaign.hp=E.shipStats(r.campaign).hp;assert.throws(()=>sharedOrder(r,'host',{type:'megaAttack',target:1,amount:1}),/같은 진영/);
 });
 let code;
 await test('shared HTTP API uses authenticated memberships and isolated per-player revisions',async()=>{
  const created=await post('gal-host',{type:'create',game:'galaxy',title:'Galaxy API',tier:20,layout:{mode:'teams',capacities:[1,1]},...config()});assert.equal(created.status,200,(await created.clone().json()).error);code=(await created.json()).room.id;
  assert.equal((await post('gal-guest',{type:'join',setupVersion:0,...config('red',20,5)},code)).status,200);assert.equal((await post('gal-guest',{type:'ready',ready:true,setupVersion:0},code)).status,200);assert.equal((await post('gal-host',{type:'start',setupVersion:0},code)).status,200);
  assert.equal((await galaxyGet(null,code)).status,401);assert.equal((await galaxyGet('stranger',code)).status,403);assert.equal((await galaxyPost('gal-host',code,{type:'renameNation',name:'Host'},0,id(),'https://evil.example')).status,403);
  const a=await (await galaxyGet('gal-host',code)).json(),b=await (await galaxyGet('gal-guest',code)).json();assert.notEqual(a.state.activeRealm,b.state.activeRealm);assert.equal(a.revision,0);assert.equal(b.revision,0);assert.ok(!JSON.stringify(a).includes('gal-guest'));assert.equal(a.mode,'player');
  const responses=await Promise.all([galaxyPost('gal-host',code,{type:'renameNation',name:'Host nation'}),galaxyPost('gal-guest',code,{type:'renameNation',name:'Guest nation'})]);for(const response of responses)assert.equal(response.status,200,(await response.clone().json()).error);assert.equal((await (await galaxyGet('gal-host',code)).json()).state.name,'Host nation');assert.equal((await (await galaxyGet('gal-guest',code)).json()).state.name,'Guest nation');assert.equal(sql.prepare('SELECT count(*) n FROM campaigns').get().n,0);
 });
 await test('concurrent attacks on one shared structure commit at most once and request replay cannot charge twice',async()=>{
  let r=await store.view(code,'gal-host',NOW);const a=r.players[0],b=r.players[1];G.selectRealm(r.campaign,a.realm);unlocked(r.campaign);r.campaign.planet=0;O.syncActive(r.campaign);r.campaign.hp=E.shipStats(r.campaign).hp;complete(r.campaign,'sunshell',b.realm,0);r.campaign.rng=assaultSeed(M.megaAssaultQuote(r.campaign,r.campaign.megastructures[0]).chance,'won');
  G.selectRealm(r.campaign,b.realm);unlocked(r.campaign);r.campaign.planet=0;O.syncActive(r.campaign);G.selectRealm(r.campaign,a.realm);sql.prepare('UPDATE pvp_rooms SET state=?,revision=revision+1 WHERE id=?').run(JSON.stringify(r),code);
  const request=id(),revision=r.campaign.multiplayer.revisions[a.realm],money=r.campaign.credits;const results=await Promise.all([galaxyPost('gal-host',code,{type:'megaAttack',target:1,amount:1},revision,request),galaxyPost('gal-host',code,{type:'megaAttack',target:1,amount:1},revision,request)]);for(const response of results)assert.equal(response.status,200,(await response.clone().json()).error);
  let after=await (await galaxyGet('gal-host',code)).json();assert.equal(after.state.megastructures[0].ownerRealm,a.realm);assert.equal(after.state.megastructures[0].condition,'damaged');assert.equal(after.state.credits,money-1500);assert.equal(after.revision,revision+1);
  const peer=await (await galaxyGet('gal-guest',code)).json();assert.equal(peer.state.megastructures[0].ownerRealm,a.realm);const stale=await galaxyPost('gal-guest',code,{type:'megaAttack',target:1,amount:1},peer.revision);assert.equal(stale.status,409);assert.match((await stale.json()).error,/상태가 변경/);
  const repaired=await galaxyPost('gal-host',code,{type:'megaRepair',target:1,amount:2},after.revision);assert.equal(repaired.status,200,(await repaired.clone().json()).error);after=await repaired.json();assert.equal(M.megaYield(after.state).credits,20000);assert.equal(after.state.credits,money-1500-M.megaRepairCost('sunshell').credits);
 });
 await test('two different accounts racing for one structure commit a single charged attack',async()=>{
  let r=await store.create('race-a','Contested structure',20,config(),id(),NOW,{mode:'ffa',capacities:[1,1,1]},'galaxy');await store.change(r.id,'race-b',{type:'join',setupVersion:0,...config('red',20,5)},id(),NOW);await store.change(r.id,'race-b',{type:'ready',ready:true,setupVersion:0},id(),NOW);r=await store.change(r.id,'race-a',{type:'start',setupVersion:0},id(),NOW);
  const [a,b,bot]=r.players;for(const seat of [a,b]){G.selectRealm(r.campaign,seat.realm);unlocked(r.campaign);r.campaign.planet=0;r.campaign.hp=E.shipStats(r.campaign).hp;O.syncActive(r.campaign);}complete(r.campaign,'science',bot.realm,0);/* Keep this CAS conflict fixture intact: destruction is tested separately and returns an unusable-target error. */r.campaign.rng=assaultSeed(.5,'won');sql.prepare('UPDATE pvp_rooms SET state=?,revision=revision+1 WHERE id=?').run(JSON.stringify(r),r.id);
  const results=await Promise.all([galaxyPost('race-a',r.id,{type:'megaAttack',target:1,amount:1}),galaxyPost('race-b',r.id,{type:'megaAttack',target:1,amount:1})]);assert.deepEqual(results.map(r=>r.status).sort(),[200,409]);const after=await store.view(r.id,'race-a',NOW),views=[a,b].map(p=>G.publicSharedGalaxy(after,p));assert.equal(views.reduce((n,s)=>n+s.credits,0),200000000-1500);assert.equal(after.campaign.megastructures[0].revision,2);
 });
 await test('Hetebozan shared campaigns travel with time and fuel, including legacy data before realm selection',()=>{
  const r=P.createPvpRoom('ABCD1234','Hetebozan navigation',20,'hete-host',config('blue',20,1),NOW,19,{mode:'teams',capacities:[1,1]},'galaxy');command(r,'hete-host','start');const p=r.players[0],s=G.publicSharedGalaxy(r,p);assert.equal(s.race,1);assert.ok(s.fuel>0);assert.equal(s.hp,O.fleetStats(s).hp);
  const target=s.capital+1;G.sharedGalaxyAction(r,p,{type:'travel',target},0,NOW);let moving=G.publicSharedGalaxy(r,p);assert.equal(moving.planet,s.capital);assert.ok(moving.journey);P.advancePvp(r,NOW+C.DAY_MS);let arrived=G.publicSharedGalaxy(r,p);assert.equal(arrived.planet,target);assert.equal(arrived.fleets[0].planet,target);assert.equal(arrived.journey,null);assert.equal(arrived.fuel,s.fuel-1);
  G.selectRealm(r.campaign,p.realm);delete r.campaign.fleetNavigationVersion;r.campaign.planet=190;r.campaign.hp=1800;r.campaign.fuel=0;r.campaign.fleets[0].fuel=27;const actual=r.campaign.fleets[0].planet;G.selectRealm(r.campaign,r.players[1].realm);G.selectRealm(r.campaign,p.realm);assert.equal(r.campaign.planet,actual);assert.equal(r.campaign.fuel,27);assert.equal(r.campaign.fleets[0].fuel,27);assert.equal(r.campaign.hp,r.campaign.fleets[0].hp);
 });
 await test('shared HTTP subjects cannot self-approve and wait for the actual human overlord before travel',async()=>{
  let room=await store.create('permission-ruler','Permission check',20,config(),id(),NOW,{mode:'ffa',capacities:[1,1]},'galaxy');
  await store.change(room.id,'permission-subject',{type:'join',setupVersion:0,...config('red',20,1)},id(),NOW);
  await store.change(room.id,'permission-subject',{type:'ready',ready:true,setupVersion:0},id(),NOW);
  room=await store.change(room.id,'permission-ruler',{type:'start',setupVersion:0},id(),NOW);
  const [ruler,subject]=room.players;room.campaign.sovereignty[subject.realm]={subject:subject.realm,overlord:ruler.realm,since:0,nextRequest:20};
  sql.prepare('UPDATE pvp_rooms SET state=?,revision=revision+1 WHERE id=?').run(JSON.stringify(room),room.id);
  let before=await(await galaxyGet('permission-subject',room.id)).json();const target=before.state.planet+1,fuel=before.state.fuel;
  let response=await galaxyPost('permission-subject',room.id,{type:'travel',target},before.revision);assert.equal(response.status,200);let pending=await response.json();assert.equal(pending.state.journey,null);assert.equal(pending.state.fuel,fuel);const request=pending.state.permissions.find(r=>r.subject===subject.realm);assert.equal(request.status,'pending');
  response=await galaxyPost('permission-subject',room.id,{type:'vassalPermission',target:request.id,confirm:true},pending.revision);assert.equal(response.status,400);
  let rulerView=await(await galaxyGet('permission-ruler',room.id)).json();assert.equal(rulerView.state.permissions.find(r=>r.id===request.id).status,'pending');
  response=await galaxyPost('permission-ruler',room.id,{type:'vassalPermission',target:request.id,confirm:true},rulerView.revision);assert.equal(response.status,200);
  pending=await(await galaxyGet('permission-subject',room.id)).json();assert.equal(pending.state.permissions.find(r=>r.id===request.id).status,'approved');assert.equal(pending.state.journey,null);
  response=await galaxyPost('permission-subject',room.id,{type:'travel',target},pending.revision);assert.equal(response.status,200);const travelling=await response.json();assert.equal(travelling.state.journey.to,target);assert.ok(!travelling.state.permissions.some(r=>r.id===request.id));
 });
 await test('every playable species starts a valid shared nation and AI cannot issue attacks for connected human factions',()=>{
  for(const race of C.species.flatMap((r,i)=>r.hidden?[]:[i])){const r=P.createPvpRoom('ABCDEF12','Species',20,'species-host',config('blue',20,race),NOW,19,{mode:'teams',capacities:[1,1]},'galaxy');command(r,'species-host','start');const seat=r.players[0],s=G.publicSharedGalaxy(r,seat);assert.equal(s.race,race);assert.equal(s.controlLost,false);assert.equal(E.colonyCount(s),1);assert.ok(s.worlds[s.hiveCorePlanet].owner===0);P.advancePvp(r,NOW+C.DAY_MS);assert.equal(G.publicSharedGalaxy(r,seat).day,1);}
  const r=shared(3,3);P.advancePvp(r,NOW+20*C.DAY_MS);for(const p of r.players){const s=G.publicSharedGalaxy(r,p);assert.equal(E.colonyCount(s),1);assert.ok(!s.log.some(e=>e.text.includes('곳이 공격받고 있습니다.')));}
 });
 await test('modules and assigned navigator levels raise actual megastructure assault chances',()=>{
  const s=complete(unlocked(solo()),'sunshell','foreign');s.ship=s.fleets[0].ships[0].hull=SH.hulls.findIndex(h=>h.category==='warship'&&h.tier===20);s.hp=E.shipStats(s).hp;const weak=M.megaAssaultQuote(s,s.megastructures[0]).chance;s.fleets[0].ships[0].modules.weapon=10;const equipped=M.megaAssaultQuote(s,s.megastructures[0]).chance;assert.ok(equipped>weak);s.officers=[{id:0,assignment:'fleet',target:s.activeFleet,bond:'hired'}];assert.ok(M.megaAssaultQuote(s,s.megastructures[0]).chance>equipped);
 });
 await test('completed structures render distinct map markers, builder labels and nation colours in ordinary/shared views',()=>{
  const r=shared(),s=complete(unlocked(G.publicSharedGalaxy(r,r.players[0])),'sunshell');s.megastructures[0].builderName='Captain Vega';const html=renderToStaticMarkup(React.createElement(MapUI.Galaxy,{s,run:async()=>true,busy:false,selected:s.planet,setSelected:()=>{},fraction:0,go:()=>{}}));assert.match(html,/mega-map-layer/);assert.ok(html.includes('Captain Vega'));assert.ok(html.includes(s.realmColors[s.activeRealm]));assert.match(html,/거대구조물 선택/);
  const manage=renderToStaticMarkup(React.createElement(MegaUI.Megastructures,{s,run:async()=>true,busy:false,fraction:0}));assert.match(manage,/건설 해금/);assert.match(manage,/가동 중/);assert.ok(JSON.stringify(r.campaign).length<900000);
 });
 await test('new interface and error text translate into all six supported languages',()=>{
  for(const line of MG.megaConquest.trim().split('\n')){const row=line.split('|');assert.equal(row.length,7,row[0]);for(let i=1;i<7;i++)assert.ok(row[i].length,row[0]);}
  for(const locale of ['en-GB','es-ES','ja','zh-CN','de','fr'])for(const source of ['거대구조물 수리','공유 은하 원정','이전 파견지·임무 선택','점령 확률 52% · 완전 파괴 확률 7.5%','전체 공사: 1,000 Cr · 합금 200 · 연구 300 · 240일','공격 전력 123 · 방어 전력 456','은하 제국 수립과 모든 분야 연구 4단계가 필요합니다.'])assert.doesNotMatch(T.translate(source,locale),/[가-힣]/,source+' '+locale);
 });
 console.log(`${passed} random galaxy, dispatch and megastructure checks passed.`);
}finally{Date.now=realNow;sql.close();rmSync(tmp,{recursive:true,force:true});delete globalThis.__pvpDatabase;delete globalThis.__pvpHeaders;}
