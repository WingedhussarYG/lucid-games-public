// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-expansion-'));
compileLocales(tmp);
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const E=await import(pathToFileURL(join(tmp,'engine.mjs'))),O=await import(pathToFileURL(join(tmp,'operations.mjs'))),C=await import(pathToFileURL(join(tmp,'cosmos.mjs'))),X=await import(pathToFileURL(join(tmp,'expansion.mjs')));
const P=await import(pathToFileURL(join(tmp,'polity.mjs')));
const base=()=>({...E.act(legacyInitial(0,17),{type:'start',race:0,government:0,admiral:0},0),credits:1e7,alloy:1e5,science:1e5,influence:1e5});
const act=(s,a)=>E.act(s,a,s.lastAt),days=(s,n)=>E.advance({...s,paused:false},s.lastAt+n*C.DAY_MS);
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('legacy migration preserves all 14 ships, cargo, resources, territory and an in-progress voyage',()=>{let s=base();s.version=1;delete s.fleets;s.ship=5;s.ownedHulls=[0,1,2,3,4,5];s.escorts=8;s.hp=1100;s.fuel=220;s.paused=true;s.journey={from:0,to:60,path:[0,20],distance:55,days:6,departDay:0,processed:0};for(const w of s.worlds)w.buildings={port:w.buildings.port,lab:w.buildings.lab,forge:w.buildings.forge,shield:w.buildings.shield};const snap=structuredClone(s),m=E.advance(s,0);assert.equal(m.version,2);assert.equal(m.fleets.length,2);assert.equal(m.fleets.flatMap(f=>f.ships).length,14);assert.ok(m.fleets.every(f=>f.ships.length<=10));assert.deepEqual(m.journey,snap.journey);assert.deepEqual(m.cargo,snap.cargo);assert.equal(m.credits,snap.credits);assert.equal(m.worlds[0].owner,0);assert.deepEqual(E.advance(m,0),m);});
 test('account fleet limit charges only successful creations',()=>{let s=base();for(let i=1;i<10;i++)s=act(s,{type:'createFleet'});assert.equal(s.fleets.length,10);const original=JSON.stringify(s);assert.throws(()=>act(s,{type:'createFleet'}));assert.equal(JSON.stringify(s),original);assert.equal(new Set(s.fleets.flatMap(f=>f.ships.map(x=>x.id))).size,10);});
 test('ship limit includes paid construction orders and completions cannot repeat',()=>{let s=base();for(let i=0;i<9;i++)s=act(s,{type:'buildShip',target:0});assert.equal(s.shipyard.length,9);assert.throws(()=>act(s,{type:'buildShip',target:0}));assert.throws(()=>act(s,{type:'warp',target:45}));s=days(s,3);assert.equal(s.fleets[0].ships.length,10);assert.equal(s.shipyard.length,0);assert.deepEqual(E.advance(s,s.lastAt),s);assert.throws(()=>act(s,{type:'buildShip',target:0}));});
 test('fleet switches preserve each fleet cargo, damage, fuel and location',()=>{let s=act(base(),{type:'createFleet'});s.hp=57;s.fuel=21;s.cargo=[3,2,1,0,0,0];s.planet=6;s=act(s,{type:'switchFleet',target:2});assert.equal(s.planet,0);assert.equal(s.hp,C.hulls[0].hp);assert.deepEqual(s.cargo,C.goods.map(()=>0));s=act(s,{type:'switchFleet',target:1});assert.equal(s.planet,6);assert.equal(s.hp,57);assert.equal(s.fuel,21);assert.deepEqual(s.cargo,[3,2,1,...C.goods.slice(3).map(()=>0)]);});
 test('dispatch rejects active fleet and fuel shortfalls, persists across reload, rewards once',()=>{let s=act(base(),{type:'createFleet'});assert.throws(()=>act(s,{type:'dispatch',key:'1',target:3,mode:'credits'}));s.fleets[1].fuel=0;assert.throws(()=>act(s,{type:'dispatch',key:'2',target:3,mode:'credits'}));s.fleets[1].fuel=100;s=act(s,{type:'dispatch',key:'2',target:3,mode:'alloy'});const end=s.fleets[1].dispatch.doneDay;assert.throws(()=>act(s,{type:'switchFleet',target:2}));s=days(JSON.parse(JSON.stringify(s)),end);assert.equal(s.fleets[1].dispatch,null);assert.equal(s.fleets[1].planet,0);assert.equal(s.log.filter(x=>x.text.includes('파견 귀환')).length,1);assert.deepEqual(E.advance(s,s.lastAt),s);});
 test('all fifteen biomes and nine functional facilities have valid data and prices',()=>{assert.equal(C.biomes.length,15);assert.equal(C.buildings.length,9);assert.equal(X.officers.length,174);assert.equal(X.ruins.length,6);const s=base();for(const p of C.planets){assert.ok(p.biome>=0&&p.biome<15);for(let i=0;i<6;i++)assert.ok(Number.isFinite(E.price(s,p.id,i).bid));}const gas=C.planets.filter(p=>p.biome===6);assert.ok(gas.length>8);});
 test('forge, administration jobs and garrison reinforcement perform distinct effects',()=>{let s=base();const defense=E.defense(s,0);s=act(s,{type:'reinforce',target:0});assert.ok(E.defense(s,0)>defense);s=act(s,{type:'forge',target:0});assert.throws(()=>act(s,{type:'forge',target:0}));s=act(s,{type:'work'});assert.throws(()=>act(s,{type:'work'}));const startAlloy=s.alloy;s=days(s,3);assert.equal(s.forgeJob,null);assert.equal(s.officeJob,null);assert.ok(s.alloy>=startAlloy+60);assert.throws(()=>act(s,{type:'work'}));s=days(s,7);assert.doesNotThrow(()=>act(s,{type:'work'}));});
 test('government and upgraded labs improve production and research completion time',()=>{let s=base();const shrine=C.planets.find(p=>p.biome===8).id;s.worlds[shrine].owner=0;s.worlds[shrine].buildings.government=3;s.worlds[shrine].buildings.office=3;s.worlds[shrine].development=8;s.worlds[shrine].surveyed=true;for(const p of [0,shrine]){s=act(s,{type:'sectorSurvey',target:p});for(const tile of s.surface.boards[p].sectors)tile.owner=s.activeRealm;}const income=E.dailyYield(s).influence,time=E.researchCost(s,'nav').days;s=act(s,{type:'civic',target:0});assert.ok(E.dailyYield(s).influence>income);s=act(s,{type:'build',target:0,key:'lab'});s=act(s,{type:'build',target:0,key:'lab'});assert.ok(E.researchCost(s,'nav').days<=time);s.worlds[0].buildings.lab=0;assert.throws(()=>act(s,{type:'research',key:'nav'}));});
 test('hourly officer offers are stable, location-specific and cannot duplicate ownership',()=>{let s=base();assert.deepEqual(O.officerOffers(s,0,1),O.officerOffers(s,0,3599999));assert.notDeepEqual(O.officerOffers(s,0,1),O.officerOffers(s,0,3600001));const o=O.officerOffers(s,0,0)[0];s=act(s,{type:'hireOfficer',target:o.id});assert.throws(()=>act(s,{type:'hireOfficer',target:o.id}));assert.ok(!O.officerOffers(s,0,0).some(x=>x.id===o.id));});
 test('navigator and advisor assignments change real stats and lock during missions',()=>{let s=base();s.officers=[{id:0,assignment:'reserve',target:0},{id:1,assignment:'reserve',target:0}];const power=E.shipStats(s).power,income=E.dailyYield(s).credits,def=E.defense(s,0);s=act(s,{type:'assignOfficer',target:0,mode:'fleet',key:'1'});s=act(s,{type:'assignOfficer',target:1,mode:'planet',key:'0'});assert.ok(E.shipStats(s).power>power);assert.ok(E.dailyYield(s).credits>income);assert.ok(E.defense(s,0)>def);assert.throws(()=>act(s,{type:'assignOfficer',target:1,mode:'fleet',key:'1'}));s=act(s,{type:'travel',target:1});assert.throws(()=>act(s,{type:'assignOfficer',target:0,mode:'reserve'}));});
 test('exploration probability decreases with distance and weak admiral stats',()=>{const s=base(),near=O.explorationChance(s,0),far=C.planets.filter(p=>p.id%6===0).sort((a,b)=>C.starDistance(0,b.system)-C.starDistance(0,a.system))[0];assert.ok(O.explorationChance(s,far.id).chance<near.chance);s.admiral.exploration=10;s.admiral.knowledge=10;assert.ok(O.explorationChance(s,0).chance<near.chance);});
 test('exploration waits for gauge completion, survives serialization and awards discovery once',()=>{let s=act(base(),{type:'explore'});assert.throws(()=>act(s,{type:'travel',target:1}));assert.throws(()=>act(s,{type:'explore'}));assert.equal(s.discoveries.length,0);s.day=s.expedition.doneDay-1;s.rng=1;s=days(JSON.parse(JSON.stringify(s)),1);assert.equal(s.expedition,null);assert.equal(s.discoveries.length,1);assert.ok(s.admiral.exploration>80);assert.throws(()=>act(s,{type:'explore'}));assert.deepEqual(E.advance(s,s.lastAt),s);});
 test('warp consumes exactly 8 fuel and arrives in one day regardless of distance',()=>{let s=base();const gate=s.factions.find(f=>f.race!==4).home*3;s.worlds[gate].owner=0;s.worlds[gate].buildings.port=1;const money=s.credits;s=act(s,{type:'warp',target:gate});assert.equal(s.planet,0);assert.equal(s.fuel,C.hulls[0].fuel-7);assert.equal(s.credits,money-450);assert.ok(s.journey.warp);s=days(s,1);assert.equal(s.planet,gate);assert.equal(s.fuel,C.hulls[0].fuel-8);assert.deepEqual(E.advance(s,s.lastAt),s);assert.throws(()=>act(s,{type:'warp',target:10}));});
 test('near-equal battles are close and overwhelming force never guarantees victory',()=>{assert.equal(O.winChance(100,100),.5);assert.ok(O.winChance(110,100)<.55);assert.ok(O.winChance(90,100)>.45);assert.equal(O.winChance(10000,1),.95);assert.equal(O.winChance(1,10000),.05);});
 test('every race has its own gated, charged weapon; ion effects preserve development',()=>{assert.equal(new Set(X.racialWeapons.map(w=>w.name)).size,15);for(let race=0;race<15;race++){let s=base();s.race=race;const target=s.factions[0].home*3;s.rank=2;s.tech.arms=3;s.tech.physics=2;s=act(s,{type:'buildSuper',target:3});assert.equal(s.superweapons[3].owned,true);assert.throws(()=>act(s,{type:'fireSuper',key:'3',target}));s.day=s.superweapons[3].readyDay;const level=s.worlds[target].development;s=act(s,{type:'fireSuper',key:'3',target});assert.equal(s.worlds[target].buildings.shield,0);assert.ok(s.superweapons[3].readyDay>s.day);if(race===5)assert.equal(s.worlds[target].development,level);}});
 test('admiral origins are valid starting colonies and do not erase owned saves',()=>{for(const home of X.homePlanets){const s=E.act(legacyInitial(0),{type:'start',race:3,government:2,admiral:7,home},0);assert.equal(s.admiral.home,home);assert.equal(s.planet,home);assert.equal(s.capital,home);assert.equal(s.worlds[home].owner,0);assert.equal(s.admiral.knowledge,80);}});
 test('human leaders use Western names while six additional human personnel preserve the original ID range',()=>{
  assert.equal(X.officers.filter(o=>o.race===0).length,17);
  for(let id=0;id<28;id++){assert.equal(X.officers[id].id,id);assert.equal(X.officers[id].race,Math.floor(id/2));assert.equal(X.officers[id].portrait,id);}
  assert.equal(new Set(X.officers.map(o=>o.id)).size,X.officers.length);
  for(const [portrait,name] of [[0,'에이드리언 콜'],[1,'엘레나 워드']]){
   const s=E.act(legacyInitial(0),{type:'start',race:0,government:0,admiral:portrait},0);
   assert.equal(s.admiral.name,name+' 제독');
  }
  assert.deepEqual(X.humanOfficers.filter(o=>o.appearance==='east-asian').map(o=>o.name),['이준서','윤서진']);
  for(const o of X.humanOfficers){assert.equal(o.race,0);assert.equal(X.officers[o.id],o);assert.throws(()=>E.act(legacyInitial(0),{type:'start',race:0,government:0,admiral:o.id},0));}
 });
 test('legacy human names migrate in active and dormant nations without changing hires, assignments or custom names',()=>{
  let s=base();s.paused=true;s.admiral.name='강도윤 제독';s.officers=[{id:1,assignment:'planet',target:0,bond:'contract'}];
  s.log=[{day:0,text:'한서윤 참모 고용.',kind:'fleet'},{day:0,text:'강도윤 함대의 항해 기록',kind:'info'}];
  s.factions[6].race=0;s.factions[6].gov=0;P.switchRealm(s,6,true);s.admiral.name='한서윤 제독';s.admiral.portrait=1;delete s.humanNamesVersion;
  const before=structuredClone(s),m=E.advance(s,s.lastAt);
  assert.equal(s.admiral.name,'한서윤 제독');assert.equal(m.admiral.name,'엘레나 워드 제독');
  assert.equal(m.realmStates.player.admiral.name,'에이드리언 콜 제독');
  assert.deepEqual(m.realmStates.player.officers,before.realmStates.player.officers);
  assert.equal(m.realmStates.player.credits,before.realmStates.player.credits);
  assert.equal(m.realmStates.player.log[0].text,'엘레나 워드 참모 고용.');
  assert.equal(m.realmStates.player.log[1].text,'강도윤 함대의 항해 기록');
  assert.deepEqual(m.worlds,before.worlds);assert.deepEqual(E.advance(JSON.parse(JSON.stringify(m)),m.lastAt),m);
  const custom=base();custom.admiral.name='나만의 제독';delete custom.humanNamesVersion;
  assert.equal(E.advance(custom,0).admiral.name,'나만의 제독');
 });
 test('every added human officer can visit, be hired and assigned in ordinary play with working bonuses',()=>{
  for(const o of X.humanOfficers){
   let s=base();s.paused=true;
   const hour=Array.from({length:168},(_,i)=>i).find(i=>O.officerOffers(s,0,i*3600000).some(x=>x.id===o.id));
   assert.notEqual(hour,undefined,`${o.name} never visits`);const now=hour*3600000;
   const credit=s.credits,power=E.shipStats(s).power,income=E.dailyYield(s).credits;
   s=E.act(s,{type:'hireOfficer',target:o.id},now);assert.equal(s.credits,credit-o.cost);
   assert.throws(()=>E.act(s,{type:'hireOfficer',target:o.id},now),/방문/);
   const navigator=o.role==='navigator';s=E.act(s,{type:'assignOfficer',target:o.id,mode:navigator?'fleet':'planet',key:navigator?'1':'0'},now);
   assert.equal(s.officers[0].assignment,navigator?'fleet':'planet');
   if(navigator)assert.ok(E.shipStats(s).power>power);else assert.ok(E.dailyYield(s).credits>income);
   const restored=E.advance(JSON.parse(JSON.stringify(s)),now);assert.deepEqual(restored.officers,s.officers);
  }
 });
 test('sandbox recruitment adds all new humans once and retains the two-navigator fleet limit',()=>{
  let s=E.act({...legacyInitial(0),sandbox:true},{type:'start',race:0,government:0,admiral:0},0);s.paused=true;
  assert.ok(X.humanOfficers.every(o=>O.officerOffers(s,0,0).some(x=>x.id===o.id)));
  s=act(s,{type:'devCrew'});s=act(s,{type:'devCrew'});
  for(const o of X.humanOfficers)assert.equal(s.officers.filter(x=>x.id===o.id).length,1);
  s=act(s,{type:'assignOfficer',target:28,mode:'fleet',key:'1'});s=act(s,{type:'assignOfficer',target:30,mode:'fleet',key:'1'});
  assert.throws(()=>act(s,{type:'assignOfficer',target:32,mode:'fleet',key:'1'}),/2명/);
 });
 test('Kingdom humanoid and elven commanders are valid only for their own race',()=>{
  assert.equal(X.kingdomOfficers.length,6);assert.deepEqual(X.admiralCandidates(8).map(o=>o.id),[16,17,34,35,36,37,101,102,107]);
  for(const o of X.kingdomOfficers){assert.equal(X.officers[o.id],o);assert.equal(o.race,8);assert.equal(o.portrait,o.id);
   assert.throws(()=>E.act(legacyInitial(0),{type:'start',race:0,government:0,admiral:o.id},0));
   if(o.leader){const s=E.act(legacyInitial(0),{type:'start',race:8,government:9,admiral:o.id},0);assert.equal(s.admiral.name,o.name+' 제독');assert.equal(s.admiral.portrait,o.id);assert.ok(!O.officerOffers(s,0,0).some(x=>x.id===o.id));}
   else assert.throws(()=>E.act(legacyInitial(0),{type:'start',race:8,government:9,admiral:o.id},0));
  }
  assert.deepEqual(X.admiralCandidates(0).map(o=>o.id),[0,1,96,97,98,99,105]);
 });
 test('paid lounge rotation changes visitors once and survives reload until its exact expiry',()=>{
  let s=base();s.paused=true;s.lastAt=123456;s.officers=[{id:1,assignment:'planet',target:0,bond:'contract'}];
  const before=structuredClone(s),old=O.officerOffers(s,0,s.lastAt).map(o=>o.id),remote=O.officerOffers(s,3,s.lastAt);
  s=act(s,{type:'refreshOfficers',target:0});const ids=O.officerOffers(s,0,s.lastAt).map(o=>o.id);
  assert.equal(ids.length,4);assert.equal(new Set(ids).size,4);assert.ok(ids.every(id=>!old.includes(id)));assert.equal(s.credits,before.credits-500);
  assert.deepEqual(s.officers,before.officers);assert.deepEqual(s.worlds,before.worlds);assert.deepEqual(O.officerOffers(s,3,s.lastAt),remote);assert.deepEqual(before.loungeVisits,{});
  const saved=E.advance(JSON.parse(JSON.stringify(s)),s.lastAt);assert.deepEqual(O.officerOffers(saved,0,s.lastAt).map(o=>o.id),ids);
  assert.deepEqual(O.officerOffers(saved,0,s.loungeVisits[0].expiresAt-1).map(o=>o.id),ids);
  const natural={...saved};delete natural.loungeVisits;assert.deepEqual(O.officerOffers(saved,0,s.loungeVisits[0].expiresAt),O.officerOffers(natural,0,s.loungeVisits[0].expiresAt));
  s=act(s,{type:'hireOfficer',target:ids[0]});assert.ok(!O.officerOffers(s,0,s.lastAt).some(o=>o.id===ids[0]));assert.deepEqual(s.officers.find(o=>o.id===1),before.officers[0]);
 });
 test('rotation rejects unavailable facilities, blocked markets and insufficient funds without payment',()=>{
  for(const mutate of [s=>s.credits=499,s=>s.worlds[0].buildings.cantina=0,s=>s.hostiles.push({planet:0,kind:0,hp:85}),s=>s.journey={from:0,to:1,path:[0,0],distance:1,days:1,departDay:0,processed:0},s=>s.combat={fleet:1,doneDay:1},s=>s.planet=3,s=>{s.worlds[0].owner=1;s.diplomacy[0].treaty='war';}]){
   const s=base();s.paused=true;mutate(s);const snapshot=JSON.stringify(s);assert.throws(()=>act(s,{type:'refreshOfficers',target:0}));assert.equal(JSON.stringify(s),snapshot);
  }
  const s=base();assert.throws(()=>act(s,{type:'refreshOfficers',target:999}));assert.doesNotThrow(()=>act({...s,sandbox:true},{type:'refreshOfficers',target:0}));
 });
 test('repeated rotations guarantee a new visitor and charge nothing when no alternatives remain',()=>{
  let s=base();s.paused=true;const all=O.officerOffers({...s,sandbox:true},0,0);s.officers=all.slice(5).map(o=>({id:o.id,assignment:'reserve',target:0}));
  for(let i=0;i<5;i++){const previous=O.officerOffers(s,0,0).map(o=>o.id),credits=s.credits;s=act(s,{type:'refreshOfficers',target:0});const next=O.officerOffers(s,0,0).map(o=>o.id);assert.ok(next.some(id=>!previous.includes(id)));assert.equal(new Set(next).size,4);assert.equal(s.credits,credits-500);}
  const shown=new Set(O.officerOffers(s,0,0).map(o=>o.id));s.officers.push(...all.slice(0,5).filter(o=>!shown.has(o.id)).map(o=>({id:o.id,assignment:'reserve',target:0})));
  const cash=s.credits;assert.equal(O.loungeRefreshBlockReason(s,0,0),null);s=act(s,{type:'refreshOfficers',target:0});assert.equal(s.credits,cash-500);assert.ok(O.officerOffers(s,0,0).every(o=>o.race!==4));
 });
 test('paid visitor lists stay with their realm, support old saves and clear on emigration',()=>{
  let s=act(base(),{type:'refreshOfficers',target:0});const visits=structuredClone(s.loungeVisits),crew=structuredClone(s.officers);
  P.switchRealm(s,1,true);assert.deepEqual(s.loungeVisits,{});P.switchRealm(s,1,true);assert.deepEqual(s.loungeVisits,visits);assert.deepEqual(s.officers,crew);
  P.switchRealm(s,1,true);delete s.realmStates.player.loungeVisits;s.loungeVisits={48:{ids:[10],expiresAt:3600000}};P.switchRealm(s,1,true);assert.deepEqual(s.loungeVisits,{});
  s=act(s,{type:'emigrate',confirm:true,race:0,government:0});assert.deepEqual(s.loungeVisits,{});
 });
 test('new demons follow same-race recruitment, dark-theocracy prices and mind-control-only foreign recruitment',()=>{
  let s=E.act(legacyInitial(0),{type:'start',race:8,government:9,admiral:16},0);s.paused=true;s.credits=100000;
  const before=s.credits;s=act(s,{type:'refreshOfficers',target:0});assert.equal(s.credits,before-400);assert.ok(O.officerOffers(s,0,0).every(o=>o.race===8));
  for(const o of X.kingdomOfficers){let now=-1;const natural={...s};delete natural.loungeVisits;for(let hour=0;hour<40;hour++)if(O.officerOffers(natural,0,hour*3600000).some(x=>x.id===o.id)){now=hour*3600000;break;}assert.ok(now>=0);natural.lastAt=now;const hired=E.act(natural,{type:'hireOfficer',target:o.id},now);assert.ok(hired.officers.some(x=>x.id===o.id));}
  let human=act({...base(),sandbox:true},{type:'devCrew'});for(const o of X.kingdomOfficers){if(o.leader){assert.ok(human.captives.includes(o.id));assert.throws(()=>act(human,{type:'mindControl',target:o.id}));}else assert.ok(human.officers.some(x=>x.id===o.id));assert.ok(!O.officerOffers(human,0,0).some(x=>x.id===o.id));}
  human=act(human,{type:'assignOfficer',target:38,mode:'fleet',key:'1'});assert.equal(human.officers.find(o=>o.id===38).assignment,'fleet');
 });
 console.log(`\n${passed} expansion checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
