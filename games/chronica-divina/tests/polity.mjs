// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-polity-'));
compileLocales(tmp);
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const mod=name=>import(pathToFileURL(join(tmp,name+'.mjs')));
const E=await mod('engine'),C=await mod('cosmos'),R=await mod('species'),P=await mod('polity'),O=await mod('operations'),T=await mod('contact'),F=await mod('frontier');
const start=(race=0,{sandbox=false,opponents=8,government=R.species[race].governments[0]}={})=>E.act({...legacyInitial(0,71),sandbox},{type:'start',race,government,opponents},0);
const order=(s,a)=>E.act(s,a,s.lastAt);
const days=(s,n)=>E.advance({...s,paused:false},s.lastAt+C.DAY_MS*n);
const rich=s=>({...s,credits:1000000,alloy:100000,science:100000,influence:100000});
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('species IDs, leaders, hidden visibility and server-side political restrictions',()=>{
  assert.deepEqual([1,6,4,5,3,2,8,12,13].map(i=>R.species[i].name),['헤테보잔','브레나','카빌라','초신성 연맹','엘다 연합','우주야만족','킹덤 선봉대','우마르','미르']);
  assert.equal(R.visibleSpecies(false).length,11);assert.equal(R.visibleSpecies(true).length,15);
  for(let race=0;race<15;race++)for(let government=0;government<10;government++){if(!R.governmentAllowed(race,government)||R.species[race].hidden)assert.throws(()=>start(race,{government}));else assert.equal(start(race,{government}).government,government);}
  for(const race of [7,9,10,11])assert.equal(start(race,{sandbox:true}).race,race);
  for(const race of [2,4,5,6,8])assert.throws(()=>order(rich(start(race)),{type:'reform',target:0}));
 });
 test('each opponent count 1 through 10 creates the correct unique sovereigns and safe starting planets',()=>{
  for(let n=1;n<=10;n++){const s=start(0,{opponents:n});assert.equal(s.factions.length,n);assert.equal(s.diplomacy.length,n);assert.equal(new Set(s.factions.map(f=>f.id)).size,n);s.factions.forEach((f,i)=>assert.equal(s.worlds[f.home*3].owner,i+1));assert.ok(s.factions.every(f=>!R.species[f.race].hidden));assert.equal(E.colonyCount(s),1);}
  for(const n of [0,11,1.5])assert.throws(()=>start(0,{opponents:n}));
 });
 test('Hetebozan use real fleet stats, transport production and normal cargo capacity',()=>{
  let s=rich(start(1)),human=start(0,{government:1});assert.deepEqual(E.shipStats(s),O.fleetStats(s));assert.equal(s.hp,s.fleets[0].hp);assert.equal(s.fuel,s.fleets[0].fuel);assert.ok(s.fuel>0);assert.ok(E.shipStats(s).capacity>0);assert.deepEqual(E.travelPlan(s,55),E.travelPlan(human,55));
  assert.ok(P.fleetAllowed(s,0));s=order(s,{type:'buildShip',target:0});s=days(s,s.shipyard[0].doneDay);assert.equal(s.fleets[0].ships.length,2);assert.equal(s.hp,s.fleets[0].hp);
  s=order({...s,sandbox:true},{type:'devGrantShip',target:0});assert.equal(s.fleets[0].ships.length,3);assert.equal(s.hp,s.fleets[0].hp);
 });
 test('Hetebozan departure resumes a paused clock, consumes fuel over time and arrives with the fleet after reload',()=>{
  let s=rich(start(1));s.aiPaused=true;s.paused=true;s.pausedFraction=.5;const fuel=s.fuel;
  s=order(s,{type:'travel',target:3});const route=structuredClone(s.journey);assert.ok(route.days>0);assert.equal(s.paused,false);assert.equal(s.pausedFraction,undefined);assert.equal(s.planet,0);assert.equal(s.fleets[0].planet,0);assert.equal(s.fuel,fuel);
  const middle=E.positionOnJourney({...s,day:route.days/2});assert.notDeepEqual(middle,E.planetPosition(0));assert.notDeepEqual(middle,E.planetPosition(3));
  s=E.advance(JSON.parse(JSON.stringify(s)),s.lastAt+route.days*C.DAY_MS);assert.equal(s.planet,3);assert.equal(s.fleets[0].planet,3);assert.equal(s.journey,null);assert.equal(s.fuel,fuel-P.resourceCost(s,route.days));assert.equal(s.fleets[0].fuel,s.fuel);
 });
 test('Hetebozan travel rejects empty fuel, low hull and unfinished construction without mutating saves',()=>{
  const s=rich(start(1));s.fuel=0;O.syncActive(s);const before=JSON.stringify(s);assert.throws(()=>order(s,{type:'travel',target:3}),/연료/);assert.equal(JSON.stringify(s),before);
  s.fuel=100;s.hp=1;assert.throws(()=>order(s,{type:'travel',target:3}),/수리/);s.hp=O.fleetStats(s).hp;s.shipyard.push({fleet:1,hull:0,planet:0,doneDay:10});assert.throws(()=>order(s,{type:'travel',target:3}),/건조/);
  s.shipyard=[];assert.notEqual(s.worlds[3].owner,0);assert.ok(order(s,{type:'travel',target:3}).journey);assert.throws(()=>order(s,{type:'redeployDefense',key:'1',target:3}),/지원하지/);
 });
 test('Hetebozan reroute keeps their current position and inactive fleets use ordinary dispatch and switching',()=>{
  let s=rich(start(1));s=order(s,{type:'createFleet'});s=order(s,{type:'dispatch',key:'2',target:3,mode:'science'});assert.equal(s.fleets[1].dispatch.mode,'science');assert.throws(()=>order(s,{type:'switchFleet',target:2}),/운용/);
  s=order(s,{type:'dispatchAdjust',target:2,mode:'cancel'});s=order(s,{type:'switchFleet',target:2});assert.equal(s.activeFleet,2);assert.equal(s.planet,s.fleets[1].planet);
  s=order(s,{type:'travel',target:55});const position=E.positionOnJourney(s,.25);s=E.act(s,{type:'reroute',target:3},s.lastAt+2500);assert.deepEqual(E.positionOnJourney(s,.25),position);assert.ok(s.journey.days>0);
  s=days(s,Math.ceil(s.journey.days)+1);assert.equal(s.planet,3);assert.equal(s.fleets[1].planet,3);assert.equal(s.fleets[0].planet,0);
 });
 test('legacy separate commander saves migrate once using saved fleet location, damage, fuel, ships and cargo',()=>{
  let s=rich(start(1));delete s.fleetNavigationVersion;s.paused=true;s.planet=190;s.hp=1800;s.fuel=0;s.fleets[0].name='제1 무인 방어함대';s.fleets[0].hp=43;s.fleets[0].fuel=21;s.fleets[0].ships[0].modules={armor:2};const original=JSON.stringify(s),worlds=structuredClone(s.worlds),ships=structuredClone(s.fleets[0].ships),credits=s.credits;
  s=E.advance(s,0);assert.equal(s.planet,0);assert.equal(s.hp,43);assert.equal(s.fuel,21);assert.equal(s.credits,credits);assert.equal(s.fleets[0].name,'제1 원정함대');assert.deepEqual(s.worlds,worlds);assert.deepEqual(s.fleets[0].ships,ships);assert.notEqual(JSON.stringify(s),original);assert.deepEqual(E.advance(JSON.parse(JSON.stringify(s)),0),s);
  const leaving=order(s,{type:'travel',target:3});assert.ok(leaving.journey);assert.equal(leaving.planet,0);
 });
 test('legacy moving defence orders become normal travel without double fuel charges or lost reserve fleets',()=>{
  let s=rich(start(1));s=order(s,{type:'createFleet'});delete s.fleetNavigationVersion;s.aiPaused=true;s.paused=true;s.day=3;s.lastAt=30000;s.planet=190;s.hp=1800;s.fuel=0;
  for(const f of s.fleets){f.fuel=20;f.dispatch={to:3,mode:'defense',departDay:0,doneDay:12,days:12,power:0,capacity:0,path:[0,1],distance:20};}
  s=E.advance(s,s.lastAt);assert.equal(s.journey.to,3);assert.equal(s.journey.processed,3);assert.equal(s.planet,0);assert.equal(s.fuel,29);assert.equal(s.fleets[0].dispatch,null);assert.equal(s.fleets[1].dispatch.mode,'relocate');
  s=days(JSON.parse(JSON.stringify(s)),9);assert.equal(s.planet,3);assert.equal(s.fuel,20);assert.equal(s.journey,null);assert.ok(s.fleets.every(f=>f.planet===3&&!f.dispatch));
 });
 test('saved sandbox Hetebozan realms migrate before control switches and keep shared fleet navigation',()=>{
  let s=start(0,{sandbox:true,opponents:10});s.aiPaused=true;const index=s.factions.findIndex(f=>f.race===1),id=s.factions[index].id;P.materializeRealm(s,index);const saved=s.realmStates[id];delete saved.fleetNavigationVersion;saved.planet=190;saved.fuel=0;saved.hp=1800;saved.fleets[0].fuel=26;const actual=saved.fleets[0].planet;
  s=E.advance(s,0);assert.equal(s.realmStates[id].planet,actual);assert.equal(s.realmStates[id].fuel,26);s=order(s,{type:'devControlFaction',target:index});assert.equal(s.planet,actual);assert.equal(s.fuel,26);assert.equal(s.hp,s.fleets[0].hp);s=order(s,{type:'travel',target:actual+1});assert.ok(s.journey);assert.equal(s.planet,actual);
 });
 test('robots have no magic, ELTHA has strongest defense and Umar has real movement and cargo penalties',()=>{
  const human=start(),machine=start(5),eltha=start(3),het=start(1),umar=start(12);assert.throws(()=>order(machine,{type:'castMagic',mode:'ward',target:0}),/마법/);assert.equal(P.raceStat(machine,'magic'),0);assert.ok(E.dailyYield(machine).science>E.dailyYield(human).science*1.8);assert.ok(E.defense(eltha,0)>E.defense(het,0));assert.ok(O.fleetStats(umar).speed<O.fleetStats(human).speed*.25);assert.ok(O.fleetStats(umar).capacity<O.fleetStats(human).capacity*.2);assert.ok(E.travelPlan(umar,60).days>E.travelPlan(human,60).days);
  const ward=order(start(6),{type:'castMagic',mode:'ward',target:0});assert.ok(ward.worlds[0].garrison>100);assert.throws(()=>order(ward,{type:'castMagic',mode:'heal',target:0}),/회복/);
 });
 test('fallen empire growth is severely reduced and settlement cooldown covers claim and invasion',()=>{
  const human=days(start(),10),fallen=days(start(3),10);assert.ok((fallen.worlds[0].population-C.planets[0].population)<(human.worlds[0].population-C.planets[0].population)*.05);
  let s=rich(start(3));s.hostiles=[];for(const p of [1,2]){s.worlds[p].surveyed=true;s.worlds[p].investment=3;}s=order(s,{type:'claim',target:1});assert.throws(()=>order(s,{type:'claim',target:2}),/정착/);s.planet=33;s.diplomacy[0].treaty='war';assert.throws(()=>order(s,{type:'invade',target:33}),/정착/);s.day+=45;assert.doesNotThrow(()=>order(s,{type:'claim',target:2}));
 });
 test('dark theocracy applies stat increase and twenty percent cost reduction without charging research duration',()=>{
  let s=rich(start(8));const base=s.credits;assert.equal(P.raceStat(s,'combat'),264);assert.equal(P.raceStat(s,'magic'),108);E.spend(s,{credits:100,alloy:10,science:20,influence:5,days:3});assert.equal(s.credits,base-80);assert.equal(s.alloy,99992);assert.equal(s.science,99984);assert.equal(s.influence,99996);assert.ok(!('days' in s));s=order(s,{type:'travel',target:1});const fuel=s.fuel;s=days(s,1);assert.equal(s.fuel,fuel-.8);assert.ok(E.price(s,0,0).bid<P.resourceCost(s,E.price(s,0,0).ask));
 });
 test('dark alliance success force-converts partner, failure starts war, ordinary diplomacy remains available',()=>{
  let s=rich(start(8));s.rank=1;s.diplomacy[0]={relation:60,treaty:'none',budget:2500};assert.equal(P.allianceChance(s,0),.5);s.rng=1;s=order(s,{type:'diplomacy',target:0,mode:'alliance'});assert.equal(s.diplomacy[0].treaty,'alliance');assert.equal(s.factions[0].gov,9);assert.equal(s.factions[0].forced,true);
  let failed=rich(start(8));failed.rank=1;failed.diplomacy[0]={relation:60,treaty:'none',budget:2500};failed.rng=1000;failed=order(failed,{type:'diplomacy',target:0,mode:'alliance'});assert.equal(failed.diplomacy[0].treaty,'war');assert.equal(failed.diplomacy[0].relation,-100);
  let human=rich(start(0,{opponents:10}));const dark=human.factions.findIndex(f=>f.race===8);human.rank=1;human.diplomacy[dark]={relation:60,treaty:'none',budget:2500};human.rng=1;human=order(human,{type:'diplomacy',target:dark,mode:'alliance'});assert.equal(human.government,9);assert.throws(()=>order(human,{type:'reform',target:0}),/체제/);
 });
 test('hive core loss immediately ends control and the remaining hive destroys itself',()=>{
  let s=start(4);s.worlds[1].owner=0;s.worlds[2].owner=0;s.worlds[0].owner=1;s=E.advance(s,0);assert.equal(s.outcome,'lost');assert.equal(s.controlLost,true);assert.throws(()=>order(s,{type:'trade',mode:'buy',key:'0',amount:1}),/소멸/);const before=E.colonyCount(s);s=days(s,3);assert.ok(E.colonyCount(s)<before);assert.ok(s.hostiles.length);assert.ok(s.log.some(x=>x.text.includes('탈출')));
  let dev=start(0,{sandbox:true,opponents:10});const hive=dev.factions.findIndex(f=>f.race===4);dev=order(dev,{type:'devClaim',target:dev.factions[hive].home*3});assert.ok(dev.factions[hive].controlLost);assert.throws(()=>order(dev,{type:'devControlFaction',target:hive}),/군체 중추/);
 });
 test('Brena civil war is a rare seeded event with real damage and a rebel hostile',()=>{
  let s=start(6);s.worlds[1].owner=0;s.hostiles=[];s.aiPaused=true;s.rng=0;
  for(let seed=1;seed<100000;seed++){const trial={rng:seed};if(E.rng(trial)<.003){s.rng=seed;break;}}
  s=days(s,1);assert.equal(s.worlds[1].stability,25);assert.ok(s.hostiles.some(h=>h.planet===1));assert.ok(s.log.some(l=>l.text.includes('부족 내전')));
 });
 test('victory requires sole sovereignty, can be dismissed, and emigration resets only the selected profile',()=>{
  let s=start(0,{sandbox:true,opponents:1});assert.equal(s.rank,4);assert.equal(s.outcome,'playing');s.worlds.forEach(w=>{if(w.owner>0)w.owner=-1;});s=E.advance(s,0);assert.equal(s.outcome,'won');s=order(s,{type:'dismissOutcome'});assert.equal(s.outcomeDismissed,true);s=order(s,{type:'renameNation',name:'마지막 왕국'});assert.equal(s.name,'마지막 왕국');const old=JSON.stringify(s);assert.throws(()=>order(s,{type:'emigrate',race:6,government:2,opponents:10}));assert.equal(JSON.stringify(s),old);s=order(s,{type:'emigrate',confirm:true,race:6,government:2,opponents:10,name:'새 은하'});assert.equal(s.day,0);assert.equal(s.emigrations,1);assert.equal(s.factions.length,10);assert.equal(s.sandbox,true);assert.equal(s.outcome,'playing');assert.equal(E.colonyCount(s),1);
 });
 test('AI pause freezes autonomous growth and orders while the clock and player commands advance',()=>{
  let s=start(0,{sandbox:true});s=order(s,{type:'devPauseAI'});const owners=s.worlds.map(w=>w.owner),rival=s.worlds.find(w=>w.owner===2).population,budgets=s.diplomacy.map(d=>d.budget);s=order(s,{type:'buildShip',target:1});s=days(s,48);assert.equal(s.day,48);assert.deepEqual(s.worlds.map(w=>w.owner),owners);assert.equal(s.worlds.find(w=>w.owner===2).population,rival);assert.deepEqual(s.diplomacy.map(d=>d.budget),budgets);assert.equal(s.fleets[0].ships.length,2);s=order(s,{type:'devPauseAI'});s=days(s,24);assert.notDeepEqual(s.worlds.map(w=>w.owner),owners);
 });
 test('switching factions preserves every territory, name, fleet, orders, bilateral relation and serialization',()=>{
  let s=start(0,{sandbox:true,opponents:10});s=order(s,{type:'devPauseAI'});s=order(s,{type:'renameNation',name:'원래 나라'});s=order(s,{type:'renameFleet',target:1,name:'원래 함대'});s=order(s,{type:'buildShip',target:1});const machine=s.factions.findIndex(f=>f.race===5),machineCapital=s.factions[machine].home*3;s.diplomacy[machine]={relation:77,treaty:'trade',budget:4321};const owners=s.worlds.map(w=>w.owner),original=s.activeRealm;s=order(s,{type:'devControlFaction',target:machine});assert.equal(s.race,5);assert.equal(s.diplomacy[machine].relation,77);assert.equal(s.diplomacy[machine].treaty,'trade');assert.equal(s.worlds[0].owner,machine+1);assert.equal(s.worlds[machineCapital].owner,0);s=order(s,{type:'renameNation',name:'기계 나라'});s=order(s,{type:'renameFleet',target:1,name:'기계 함대'});s=days(s,8);const back=s.factions.findIndex(f=>f.id===original);s=order(s,{type:'devControlFaction',target:back});assert.equal(s.name,'원래 나라');assert.equal(s.fleets[0].name,'원래 함대');assert.equal(s.fleets[0].ships.length,2);assert.deepEqual(s.worlds.map(w=>w.owner),owners);assert.equal(s.diplomacy[machine].relation,77);assert.equal(s.factions[machine].name,'기계 나라');assert.deepEqual(E.advance(JSON.parse(JSON.stringify(s)),s.lastAt),s);
  for(let i=0;i<10;i++){const id=s.factions[i].id;s=order(s,{type:'devControlFaction',target:i});assert.equal(s.activeRealm,id);assert.ok(s.worlds[s.planet].owner===0||s.journey);s=order(s,{type:'devControlFaction',target:s.factions.findIndex(f=>f.id===original)});assert.equal(s.name,'원래 나라');}
  s=days(s,120);assert.equal(s.activeRealm,original);assert.equal(Object.keys(s.realmStates).length,10);assert.deepEqual(E.advance(JSON.parse(JSON.stringify(s)),s.lastAt),s);
 });
 test('legacy save migration preserves progression and fixes now restricted governments exactly once',()=>{
  const old=start(6);delete old.campaignVersion;delete old.factions;delete old.relations;delete old.realmStates;old.government=4;old.credits=12123;old.log=[{day:0,text:'카이루 수인 천혈족 식해 군체',kind:'info'}];old.paused=true;const original=JSON.stringify(old);const s=E.advance(old,0);assert.equal(JSON.stringify(old),original);assert.equal(s.government,2);assert.equal(s.credits,12123);assert.equal(s.worlds[0].owner,0);assert.ok(s.log.some(l=>l.text.includes('브레나 헤테보잔 카빌라')));assert.deepEqual(E.advance(s,0),s);
 });
 test('sandbox sovereignty commands cannot leak into ordinary mode',()=>{
  const s=start();for(const a of [{type:'devPauseAI'},{type:'devControlFaction',target:0},{type:'devSeverHiveCore',target:5}])assert.throws(()=>order(s,a),/샌드박스/);assert.ok(O.officerOffers(s,0,0).every(o=>!R.species[o.race].hidden));assert.ok(T.controlQuote(start(8),26).chance<T.controlQuote(start(8),0).chance);
 });
 test('a previously controlled invader can defeat the selected realm without breaking advancement',()=>{
  for(const race of [0,4]){
   let s=start(race,{sandbox:true,opponents:2});s.aiPaused=true;
   s=order(s,{type:'devControlFaction',target:1});
   const player=s.factions.findIndex(f=>f.id==='player');
   if(s.diplomacy[player].treaty!=='war')s=order(s,{type:'diplomacy',target:player,mode:'war'});
   s=order(s,{type:'devTeleport',target:0});s=order(s,{type:'invade',target:0});
   s.combat.won=true;const attacker=s.activeRealm;
   s=order(s,{type:'devControlFaction',target:player});
   s=days(s,2);assert.equal(s.activeRealm,'player');assert.equal(s.outcome,'lost');assert.equal(E.colonyCount(s),0);
   if(race===4)assert.equal(s.controlLost,true);
   assert.equal(s.realmStates[attacker].combat,null);
   const saved=E.advance(JSON.parse(JSON.stringify(s)),s.lastAt);assert.equal(saved.outcome,'lost');
   const other=order(saved,{type:'devControlFaction',target:saved.factions.findIndex(f=>f.id===attacker)});assert.throws(()=>order(other,{type:'devControlFaction',target:other.factions.findIndex(f=>f.id==='player')}),/존속|군체 중추/);
   const next=order(saved,{type:'emigrate',confirm:true,race:0,government:0,opponents:1});assert.equal(next.outcome,'playing');
  }
 });
 test('every new civilization and acquired realm starts within its cargo capacity',()=>{
  for(let race=0;race<R.species.length;race++){
   const s=start(race,{sandbox:true});assert.ok(E.cargoTotal(s)<=E.shipStats(s).capacity,`${R.species[race].name}: cargo exceeds capacity`);
  }
  let s=start(0,{sandbox:true,opponents:10});s=order(s,{type:'devControlFaction',target:s.factions.findIndex(f=>f.race===12)});assert.equal(s.race,12);assert.ok(E.cargoTotal(s)<=E.shipStats(s).capacity);
 });
 test('Hetebozan combat damage and emergency return apply to the actual commanded fleet',()=>{
  let s=rich(start(1));s=order(s,{type:'travel',target:1});s=days(s,1);s=order(s,{type:'attack',target:1});s.combat.won=false;s=order(s,{type:'finishCombat',target:s.combat.id});
  assert.equal(s.planet,s.capital);assert.equal(s.fleets[0].planet,s.capital);assert.equal(s.hp,s.fleets[0].hp);assert.ok(s.hp<E.shipStats(s).hp);assert.ok(s.fuel>0);assert.equal(s.fuel,s.fleets[0].fuel);
 });
 test('sandbox Hetebozan vassals wait for their overlord, then consume one permission and arrive normally',()=>{
  let s=start(0,{sandbox:true,opponents:10});s.aiPaused=true;s.paused=true;
  const index=s.factions.findIndex(f=>f.race===1),id=s.factions[index].id,overlord=s.activeRealm;
  for(let n=0;n<8;n++)s=order(s,{type:'coerce',target:index});
  s=order(s,{type:'subjugate',target:index});s=order(s,{type:'devControlFaction',target:index});
  const from=s.planet,target=from+1,fuel=s.fuel,action={type:'travel',target};
  s=order(s,action);assert.equal(s.journey,null);assert.equal(s.fuel,fuel);const request=s.permissions.find(r=>r.subject===id);assert.equal(request.status,'pending');
  s=order(JSON.parse(JSON.stringify(s)),action);assert.equal(s.permissions.filter(r=>r.subject===id).length,1);assert.equal(s.journey,null);
  assert.throws(()=>order(s,{type:'vassalPermission',target:request.id,confirm:true}),/승인할 속국/);
  s=order(s,{type:'devControlFaction',target:s.factions.findIndex(f=>f.id===overlord)});
  s=order(s,{type:'vassalPermission',target:request.id,confirm:true});
  s=order(s,{type:'devControlFaction',target:s.factions.findIndex(f=>f.id===id)});assert.equal(s.journey,null);
  s=order(s,action);assert.equal(s.journey.to,target);assert.equal(s.planet,from);assert.equal(s.paused,false);assert.ok(!s.permissions.some(r=>r.id===request.id));
  s=days(JSON.parse(JSON.stringify(s)),1);assert.equal(s.planet,target);assert.equal(s.fleets[0].planet,target);assert.equal(s.journey,null);assert.equal(s.fuel,fuel-1);assert.ok(s.sovereignty[id]);
 });
 test('ordinary, sandbox and multiplayer subjects require the same permission, without duplicate requests or reusable grants',()=>{
  for(const mode of ['ordinary','sandbox','multiplayer']){
   let s=start(1,{sandbox:mode==='sandbox'});s.paused=true;s.aiPaused=true;s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,since:0,nextRequest:20};
   if(mode==='multiplayer'){s.sandbox=true;s.multiplayer={room:'test-room',players:{},revisions:{}};}
   const fuel=s.fuel;s=order(s,{type:'travel',target:1});assert.equal(s.journey,null);assert.equal(s.permissions.length,1);assert.equal(s.permissions[0].status,'pending');assert.equal(s.fuel,fuel);
   s=order(s,{target:1,type:'travel'});assert.equal(s.permissions.length,1);assert.equal(s.journey,null);
   s.permissions[0].status='approved';s=order(s,{target:1,type:'travel'});assert.ok(s.journey);assert.equal(s.permissions.length,0);s=days(s,1);assert.equal(s.planet,1);
   s=order(s,{type:'travel',target:2});assert.equal(s.journey,null);assert.equal(s.permissions[0].status,'pending');
  }
 });
 test('conquest, investments, policy, military, diplomacy and equivalent sandbox tools cannot bypass approval',()=>{
  for(const sandbox of [false,true]){
   const s=sandbox?start(1,{sandbox}):rich(start(1));s.paused=true;s.aiPaused=true;s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,since:0,nextRequest:20};
   const actions=[{type:'claim',target:3},{type:'invade',target:s.factions[0].home*3},{type:'planetInvest',target:0,amount:2000},{type:'nationalInvest',target:0,amount:2000},{type:'build',target:0,key:'office'},{type:'research',key:'weapons'},{type:'dispatch',target:3,key:'1'},{type:'warp',target:3},{type:'reroute',target:3},{type:'recruitVassal',target:0},{type:'trainTroop',target:0,key:'infantry'},{type:'diplomacy',target:0,mode:'trade'},{type:'coerce',target:0}];
   if(sandbox)actions.push({type:'devClaim',target:3},{type:'devTeleport',target:3},{type:'devGrantShip',target:0},{type:'devRestore'},{type:'devCrew'},{type:'devFinish'});
   for(const action of actions){const next=order(s,action);assert.equal(next.permissions.length,1,JSON.stringify(action));assert.equal(next.permissions[0].status,'pending');assert.deepEqual(next.worlds,s.worlds);assert.deepEqual(next.fleets,s.fleets);for(const key of ['credits','alloy','science','influence','planet','journey','research','shipyard','nationalInvestments','diplomacy'])assert.deepEqual(next[key],s[key],action.type+': '+key);}
  }
 });
 test('denial requires a fresh request and grants are bound to the overlord, fleet and place',()=>{
  let s=start(1);s.paused=true;const a={type:'travel',target:1};s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,since:0,nextRequest:20};s=order(s,a);
  s.permissions[0].status='denied';s=order(s,a);assert.equal(s.permissions.length,2);assert.equal(F.orderPermission(s,a).status,'pending');s.permissions[1].status='approved';
  assert.equal(F.orderPermission({...s,activeFleet:99},a),undefined);assert.equal(F.orderPermission({...s,planet:2},a),undefined);
  s.sovereignty[s.activeRealm].overlord=s.factions[1].id;assert.equal(F.orderPermission(s,a),undefined);s=order(s,a);assert.equal(s.journey,null);assert.equal(F.orderPermission(s,a).status,'pending');
 });
 test('AI rulers review requests after a day, honour pause and never approve for human rulers',()=>{
  let s=start(1);s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,since:0,nextRequest:20};s=order(s,{type:'travel',target:1});const r=s.permissions[0];
  F.reviewAIPermissions(s);assert.equal(r.status,'pending');s.day++;s.aiPaused=true;F.reviewAIPermissions(s);assert.equal(r.status,'pending');s.aiPaused=false;s.paused=true;F.reviewAIPermissions(s);assert.equal(r.status,'pending');s.paused=false;
  s.multiplayer={room:'test',players:{[r.overlord]:{human:true}},revisions:{}};F.reviewAIPermissions(s);assert.equal(r.status,'pending');s.multiplayer.players[r.overlord].human=false;F.reviewAIPermissions(s);assert.equal(r.status,'approved');assert.equal(s.journey,null);
  delete s.multiplayer;s=order(s,{type:'invade',target:s.factions[0].home*3});s.day++;F.reviewAIPermissions(s);assert.equal(s.permissions.at(-1).status,'denied');assert.equal(s.combat,null);
 });
 console.log(`${passed} civilization and galaxy lifecycle checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
