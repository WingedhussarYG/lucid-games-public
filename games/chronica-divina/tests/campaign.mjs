// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';

const temp=mkdtempSync(join(tmpdir(),'astral-rules-'));
compileLocales(temp);
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures']){
 const source=readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8');
 const compiled=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'");
 writeFileSync(join(temp,`${name}.mjs`),compiled);
}
const C=await import(pathToFileURL(join(temp,'cosmos.mjs')).href);
const E=await import(pathToFileURL(join(temp,'engine.mjs')).href);
const AI=await import(pathToFileURL(join(temp,'ai-invasions.mjs')).href);
const Surface=await import(pathToFileURL(join(temp,'surface.mjs')).href);
const P=await import(pathToFileURL(join(temp,'polity.mjs')).href);
let passed=0;
const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
const start=(race=0,government=0)=>E.act({...legacyInitial(0,719),sandbox:!!C.species[race].hidden},{type:'start',name:'검증 원정',race,government},0);
const doOrder=(s,a)=>E.act(s,a,s.lastAt);
const wealthy=()=>({...start(),credits:10_000_000,alloy:100_000,science:100_000,influence:100_000});
const days=(s,n)=>E.advance({...s,paused:false},s.lastAt+C.DAY_MS*n);
try{
 test('64 systems, 192 distinct planets, 15 species, 10 governments and protected faction capitals',()=>{
  assert.equal(C.systems.length,64);assert.equal(C.planets.length,192);assert.equal(new Set(C.planets.map(p=>p.name)).size,192);assert.equal(C.species.length,15);assert.equal(C.governments.length,10);
  const s=start();assert.equal(E.colonyCount(s),1);assert.equal(s.worlds[1].owner,-1);assert.equal(s.worlds[2].owner,-1);
  s.factions.forEach((f,i)=>{assert.equal(s.worlds[f.home*3].owner,i+1);assert.equal(E.colonyCount(s,i+1),9);});
 });
 test('new game choices persist and every race/government bonus remains numeric',()=>{
  for(let race=0;race<C.species.length;race++)for(const gov of C.species[race].governments){const s=start(race,gov);assert.equal(s.race,race);assert.equal(s.government,gov);assert.ok(Object.values(E.dailyYield(s)).every(Number.isFinite));assert.ok(E.shipStats(s).power>0);}
  assert.throws(()=>doOrder(start(),{type:'start',race:0,government:0}));assert.throws(()=>doOrder(start(),{type:'reset',race:0,government:0}));
 });
 test('no teleportation, exact 10-second day, fuel deduction and orbit movement',()=>{
  const base=start();const flight=doOrder(base,{type:'travel',target:1});assert.equal(flight.planet,0);assert.equal(flight.fuel,C.hulls[0].fuel);assert.equal(flight.day,0);
  const halfway=E.positionOnJourney(flight,.5);assert.notDeepEqual(halfway,E.planetPosition(0));assert.notDeepEqual(halfway,E.planetPosition(1));
  const early=E.advance(flight,9999);assert.equal(early.day,0);assert.equal(early.fuel,C.hulls[0].fuel);assert.ok(early.journey);
  const arrived=E.advance(early,10000);assert.equal(arrived.day,1);assert.equal(arrived.planet,1);assert.equal(arrived.fuel,C.hulls[0].fuel-1);assert.equal(arrived.journey,null);
  assert.deepEqual(E.advance(arrived,10000),arrived);assert.equal(base.journey,null);
 });
 test('multi-hop routes respect hull range and every planet is reachable',()=>{
  const s=start();s.fleets[0].ships[0].hull=3;s.fuel=C.hulls[3].fuel;for(const p of C.planets){const route=E.travelPlan(s,p.id);assert.ok(route,`unreachable ${p.name}`);assert.ok(route.days<=200);for(let i=1;i<route.path.length;i++)assert.ok(C.starDistance(route.path[i-1],route.path[i])<=E.shipStats(s).range+.0001);}
  const far=C.planets.find(p=>E.travelPlan(s,p.id).days>3);const j=doOrder(s,{type:'travel',target:far.id});const ended=days(j,j.journey.days+3);assert.equal(ended.planet,far.id);assert.equal(ended.fuel,C.hulls[3].fuel-j.journey.days);
 });
 test('pausing freezes research, travel, income, rival expansion and anomaly rolls',()=>{
  let s=doOrder(start(),{type:'travel',target:100});s=doOrder(s,{type:'pause'});assert.equal(s.paused,true);const paused=E.advance(s,5_000_000);for(const key of ['day','credits','alloy','science','influence','journey','research','worlds'])assert.deepEqual(paused[key],s[key]);
  const restored=E.act(s,{type:'pause'},5_000_000);assert.equal(restored.lastAt,5_000_000);assert.equal(E.advance(restored,5_009_999).day,0);
 });
 test('offline catch-up is bounded to 120 days and cannot repeat',()=>{const s=start(),a=E.advance(s,C.DAY_MS*1000);assert.equal(a.day,120);assert.equal(a.lastAt,C.DAY_MS*1000);assert.deepEqual(E.advance(a,C.DAY_MS*1000),a);});
 test('travel blocks local actions and rejects insufficient fuel',()=>{
  const s=doOrder(start(),{type:'travel',target:55});for(const a of [{type:'travel',target:1},{type:'trade',mode:'buy',key:'0',amount:1},{type:'survey'},{type:'refuel'},{type:'repair'},{type:'attack',mode:'precise'}])assert.throws(()=>doOrder(s,a));
  assert.throws(()=>doOrder({...start(),fuel:0},{type:'travel',target:1}));
 });
 test('mid-voyage return departs from the current position, respects range and preserves the world clock',()=>{
  const original=doOrder(start(),{type:'travel',target:55}),now=14_250,flight=E.advance(original,now),phase=(now-flight.lastAt)/C.DAY_MS;
  const before=E.positionOnJourney(flight,phase),quote=E.reroutePlan(flight,0,phase),snapshot=JSON.stringify(flight);
  assert.ok(quote);const changed=E.act(flight,{type:'reroute',target:0},now);
  assert.equal(changed.planet,flight.planet);assert.equal(changed.journey.to,0);assert.equal(changed.day,flight.day);assert.equal(changed.lastAt,flight.lastAt);assert.equal(changed.credits,flight.credits);
  const after=E.positionOnJourney(changed,phase);assert.ok(Math.hypot(before.x-after.x,before.y-after.y)<1e-8);
  assert.equal(changed.fuel,Math.round((original.fuel-P.resourceCost(flight,now/C.DAY_MS))*100)/100);assert.equal(changed.fleets[0].fuel,changed.fuel);assert.equal(JSON.stringify(flight),snapshot);
  const points=E.journeyPoints(changed.journey);for(let i=1;i<points.length;i++)assert.ok(Math.hypot(points[i].x-points[i-1].x,points[i].y-points[i-1].y)/7<=E.shipStats(changed).range+1e-8);
  const arrival=changed.lastAt+(Math.round(changed.journey.departDay+changed.journey.days)-changed.day)*C.DAY_MS;
  assert.ok(E.advance(changed,arrival-1).journey);const arrived=E.advance(JSON.parse(JSON.stringify(changed)),arrival);
  assert.equal(arrived.journey,null);assert.equal(arrived.planet,0);assert.equal(arrived.fuel,Math.round((flight.fuel-quote.fuel)*100)/100);assert.deepEqual(E.advance(arrived,arrival),arrived);
 });
 test('frequent fractional reroutes cannot refund or round away consumed fuel, including discounted governments',()=>{
  for(const government of [0,9]){
   let s=doOrder(start(0,government),{type:'travel',target:55});const fuel=s.fuel;
   for(let i=0;i<80;i++){
    const now=4100+i*2,phase=now/C.DAY_MS,before=E.positionOnJourney(s,phase);
    s=E.act(s,{type:'reroute',target:i%2},now);const after=E.positionOnJourney(s,phase);
    assert.ok(Math.hypot(before.x-after.x,before.y-after.y)<1e-7);assert.equal(s.fuel,Math.round((fuel-P.resourceCost(s,phase))*100)/100);
    assert.equal(s.lastAt,0);assert.equal(s.day,0);
   }
   const arrival=Math.round(s.journey.departDay+s.journey.days)*C.DAY_MS,arrived=E.advance(s,arrival);
   assert.equal(arrived.journey,null);assert.equal(arrived.fuel,Math.round((fuel-P.resourceCost(s,arrival/C.DAY_MS))*100)/100);
  }
 });
 test('invalid reroutes preserve the existing destination and resources',()=>{
  const s=doOrder(start(),{type:'travel',target:55}),snapshot=JSON.stringify(s);
  for(const action of [{type:'reroute',target:55},{type:'reroute',target:192},{type:'reroute',target:-1},{type:'reroute',target:1.5},{type:'reroute'}])assert.throws(()=>E.act(s,action,4250));
  assert.throws(()=>E.act({...s,fuel:0},{type:'reroute',target:0},4250),/연료/);
  assert.throws(()=>E.act({...s,combat:{planet:0}},{type:'reroute',target:0},4250),/교전/);
  const isolated={...s,journey:{...s.journey,start:{x:-10000,y:-10000},path:[0]}};
  assert.equal(E.reroutePlan(isolated,0),null);assert.throws(()=>E.act(isolated,{type:'reroute',target:0},0),/항속거리/);
  assert.equal(JSON.stringify(s),snapshot);
 });
 test('paused voyages retain their exact position through rerouting, reloading and resuming',()=>{
  let s=doOrder(start(),{type:'travel',target:55});const point=E.positionOnJourney(s,.425);
  s=E.act(s,{type:'pause'},4250);assert.deepEqual(E.positionOnJourney(s),point);
  const changed=E.act(s,{type:'reroute',target:0},60_000);assert.equal(changed.paused,true);assert.deepEqual(E.positionOnJourney(changed),point);
  const loaded=E.advance(JSON.parse(JSON.stringify(changed)),600_000);assert.deepEqual(loaded.journey,changed.journey);assert.equal(loaded.fuel,changed.fuel);
  const resumed=E.act(loaded,{type:'pause'},600_000),phase=(600_000-resumed.lastAt)/C.DAY_MS;
  assert.equal(resumed.paused,false);assert.deepEqual(E.positionOnJourney(resumed,phase),point);
  const arrival=resumed.lastAt+(Math.round(resumed.journey.departDay+resumed.journey.days)-resumed.day)*C.DAY_MS;
  assert.ok(E.advance(resumed,arrival-1).journey);assert.equal(E.advance(resumed,arrival).planet,0);
 });
 test('warp rerouting becomes normal flight and never refunds prepaid gate fuel',()=>{
  let s=wealthy();const gate=s.factions[0].home*3;s.worlds[gate].owner=0;s.worlds[gate].buildings.port=1;s.hostiles=[];
  const fuel=s.fuel,warped=doOrder(s,{type:'warp',target:gate}),point=E.positionOnJourney(warped,.1);
  const changed=E.act(warped,{type:'reroute',target:0},1000);assert.equal(changed.journey.warp,undefined);assert.deepEqual(changed.journey.start,point);
  assert.equal(changed.fuel,fuel-7.1);assert.equal(changed.credits,warped.credits);
  const arrival=Math.round(changed.journey.departDay+changed.journey.days)*C.DAY_MS,arrived=E.advance(changed,arrival);
  assert.equal(arrived.planet,0);assert.equal(arrived.fuel,fuel-7-arrival/C.DAY_MS);
 });
 test('an arrival racing with a reroute does not silently launch another voyage',()=>{
  const s=doOrder(start(),{type:'travel',target:1});assert.throws(()=>E.act(s,{type:'reroute',target:2},10_000),/이미 끝/);
  const arrived=E.advance(s,10_000);assert.equal(arrived.planet,1);assert.equal(arrived.journey,null);
 });
 test('rerouting obeys vassal military permissions',()=>{
  const s=doOrder(start(),{type:'travel',target:55});s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,nextRequest:100};
  const pending=E.act(s,{type:'reroute',target:0},4250);assert.equal(pending.journey.to,55);assert.equal(pending.fuel,s.fuel);assert.equal(pending.permissions.at(-1).category,'군사');
  pending.permissions.at(-1).status='approved';const approved=E.act(pending,{type:'reroute',target:0},4250);assert.equal(approved.journey.to,0);
 });
 test('anomaly probabilities total 7.95%, strictly decrease and never trigger on actions',()=>{
  let counts=[0,0,0,0,0,0];for(let i=0;i<100000;i++){const grade=E.anomalyRoll((i+.5)/100000);counts[grade+1]++;}
  assert.deepEqual(counts,[92050,5000,2000,700,200,50]);assert.ok(C.anomalyGrades.reduce((a,g)=>a+g.prob,0)<.1);
  const s=start();const after=doOrder(s,{type:'trade',mode:'buy',key:'0',amount:1});assert.equal(after.rng,s.rng);assert.equal(after.phenomena.length,0);
 });
 test('anomaly active cap and stable save replay',()=>{
  let s=start();s.phenomena=Array.from({length:12},(_,i)=>({id:i+1,kind:10,planet:i,day:0,progress:0}));s.nextEvent=13;
  const a=days(s,1);assert.equal(a.phenomena.length,12);assert.deepEqual(E.advance(JSON.parse(JSON.stringify(a)),a.lastAt),a);
 });
 test('trade guards prevent negative quantities, duplicate resale and same-port arbitrage',()=>{
  for(let race=0;race<C.species.length;race++)for(const gov of C.species[race].governments){const s=start(race,gov);for(const p of C.planets)for(let i=0;i<6;i++){const q=E.price(s,p.id,i);assert.ok(q.bid>0);if(p.id===s.planet)assert.ok(q.ask>q.bid);}}
  const s=start();assert.throws(()=>doOrder(s,{type:'trade',mode:'buy',key:'0',amount:-1}));assert.throws(()=>doOrder(s,{type:'trade',mode:'buy',key:'0',amount:61}));assert.throws(()=>doOrder(s,{type:'trade',mode:'sell',key:'1',amount:1}));
  const a=doOrder(s,{type:'trade',mode:'buy',key:'0',amount:5}),b=doOrder(a,{type:'trade',mode:'sell',key:'0',amount:5});assert.equal(b.cargo[0],s.cargo[0]);assert.ok(b.credits<s.credits);
 });
 test('first-session pirate combat lasts 20 seconds and settles the stored outcome once',()=>{
  let s=days(doOrder(start(),{type:'travel',target:1}),1);assert.throws(()=>doOrder(s,{type:'trade',mode:'sell',key:'0',amount:10}));s=doOrder(s,{type:'attack',mode:'precise'});assert.ok(s.combat);const expected=s.combat.won;
  assert.throws(()=>doOrder(s,{type:'attack',mode:'precise'}));assert.throws(()=>doOrder(s,{type:'repair'}));const early=days(s,1);assert.ok(early.combat);s=days(early,1);assert.equal(s.combat,null);assert.equal(s.battle.victory,expected);assert.deepEqual(E.advance(s,s.lastAt),s);
  if(expected){assert.equal(s.planet,1);assert.equal(s.stats.defeated,1);s=doOrder(s,{type:'trade',mode:'sell',key:'0',amount:10});assert.equal(s.cargo[0],0);}else assert.equal(s.planet,s.capital);
 });
 test('immediate victory settles the saved outcome once without advancing research, production or world time',()=>{
  let s=start();s.hostiles.push({planet:0,kind:0,hp:C.threats[0].hp});s=doOrder(s,{type:'attack'});s.combat.won=true;
  s.research={key:'nav',level:1,doneDay:s.day+1};s.forgeJob={planet:0,doneDay:s.day+1,alloy:120};s.officeJob={planet:0,doneDay:s.day+1,credits:500};
  const before=structuredClone(s),id=s.combat.id,done=doOrder(s,{type:'finishCombat',target:id});
  assert.equal(done.combat,null);assert.equal(done.battle.id,id);assert.equal(done.battle.victory,true);assert.equal(done.day,s.day);assert.equal(done.lastAt,s.lastAt);assert.equal(done.rng,s.rng);
  assert.equal(done.credits,s.credits+C.threats[0].reward);assert.equal(done.alloy,s.alloy+C.threats[0].alloy);assert.equal(done.stats.defeated,s.stats.defeated+1);assert.equal(done.xp,s.xp+150);assert.ok(done.hp<s.hp);assert.equal(done.fleets[0].hp,done.hp);
  for(const key of ['research','forgeJob','officeJob','tech','worlds'])assert.deepEqual(done[key],s[key]);assert.deepEqual(s,before);
  assert.deepEqual(doOrder(JSON.parse(JSON.stringify(done)),{type:'finishCombat',target:id}),done);
 });
 test('immediate defeat preserves withdrawal, hull damage and cargo penalties without a second charge',()=>{
  let s=days(doOrder(start(),{type:'travel',target:1}),1);s=doOrder(s,{type:'attack',mode:'guard'});s.combat.won=false;
  const id=s.combat.id,done=doOrder(s,{type:'finishCombat',target:id});assert.equal(done.battle.victory,false);assert.equal(done.planet,s.capital);assert.equal(done.credits,Math.floor(s.credits*.9));assert.deepEqual(done.cargo,s.cargo.map(n=>Math.floor(n*.5)));assert.equal(done.hp,Math.max(12,Math.floor(E.shipStats(s).hp*.3)));assert.equal(done.stats.defeated,s.stats.defeated);assert.equal(done.rng,s.rng);
  assert.deepEqual(doOrder(done,{type:'finishCombat',target:id}),done);
 });
 test('immediate completion retains the effect of used combat skills and cannot roll the outcome again',()=>{
  let s=start();s.hostiles.push({planet:0,kind:0,hp:C.threats[0].hp});s=doOrder(s,{type:'attack'});s=doOrder(s,{type:'combatSkill',mode:'salvo'});
  const won=s.combat.won,alloy=s.alloy,id=s.combat.id,done=doOrder(s,{type:'finishCombat',target:id});assert.equal(done.battle.victory,won);assert.equal(done.rng,s.rng);assert.equal(done.alloy,alloy+(won?C.threats[0].alloy:0));assert.throws(()=>doOrder(done,{type:'combatSkill',mode:'salvo'}));
 });
 test('invasion completion applies occupation and captured personnel through the ordinary settlement rules',()=>{
  let s=wealthy();const p=s.factions[0].home*3;s.planet=p;s.hostiles=[];s.diplomacy[0].treaty='war';s.worlds[p].buildings.lab=3;s.worlds[p].troops.elite=4;
  s=doOrder(s,{type:'invade',target:p});s.combat.won=true;const done=doOrder(s,{type:'finishCombat',target:s.combat.id});
  assert.equal(done.combat,null);assert.equal(done.worlds[p].owner,0);assert.equal(done.worlds[p].stability,50);assert.equal(done.worlds[p].buildings.lab,2);assert.equal(done.worlds[p].troops.elite,0);assert.ok(done.battle.lines.some(l=>l.includes('행성 점령 완료')));assert.equal(done.day,s.day);
 });
 test('stale or missing battle IDs cannot finish another battle and natural completion is safe to confirm',()=>{
  let s=start();assert.throws(()=>doOrder(s,{type:'finishCombat',target:1}));s.hostiles.push({planet:0,kind:0,hp:C.threats[0].hp});s=doOrder(s,{type:'attack'});const id=s.combat.id,snapshot=JSON.stringify(s);
  for(const action of [{type:'finishCombat'},{type:'finishCombat',target:id+1}])assert.throws(()=>doOrder(s,action));assert.equal(JSON.stringify(s),snapshot);
  const now=s.lastAt+(s.combat.doneDay-s.day)*C.DAY_MS,natural=E.advance(s,now),confirmed=E.act(s,{type:'finishCombat',target:id},now);assert.deepEqual(confirmed,natural);
  const next=structuredClone(s);next.combat.id=id+1;next.battle={id,enemy:'이전 전투',victory:true,lines:[],day:0};assert.throws(()=>doOrder(next,{type:'finishCombat',target:id}));assert.equal(next.combat.id,id+1);
 });
 test('immediate results work while paused and in developer sandbox without resuming the simulation',()=>{
  for(const sandbox of [false,true]){let s=start();s.sandbox=sandbox;s.hostiles.push({planet:0,kind:0,hp:C.threats[0].hp});s=doOrder(s,{type:'attack'});s=doOrder(s,{type:'pause'});const id=s.combat.id,won=s.combat.won;const done=E.act(s,{type:'finishCombat',target:id},60_000);assert.equal(done.combat,null);assert.equal(done.battle.victory,won);assert.equal(done.paused,true);assert.equal(done.day,s.day);}
 });
 test('survey is once per system, development leads to ownership and colony income',()=>{
  let s=wealthy();s.hostiles=[];assert.throws(()=>doOrder(s,{type:'invest',target:1}));s=doOrder(s,{type:'survey'});assert.equal(s.stats.surveyed,3);assert.equal(s.fuel,C.hulls[0].fuel-5);assert.throws(()=>doOrder(s,{type:'survey'}));
  assert.throws(()=>doOrder(s,{type:'claim',target:1}));for(let i=0;i<3;i++)s=doOrder(s,{type:'invest',target:1});const before=E.dailyYield(s).credits;s=doOrder(s,{type:'claim',target:1});assert.equal(s.worlds[1].owner,0);assert.ok(E.dailyYield(s).credits>before);assert.throws(()=>doOrder(s,{type:'claim',target:1}));
  s=doOrder(s,{type:'sectorSurvey',target:1});const board=Surface.surfaceBoard(s,1);assert.ok(board);for(const sector of board.sectors)sector.owner=s.activeRealm;for(let i=0;i<3;i++)s=doOrder(s,{type:'build',target:1,key:'shield'});assert.equal(s.worlds[1].buildings.shield,3);assert.throws(()=>doOrder(s,{type:'build',target:1,key:'shield'}));assert.throws(()=>doOrder(s,{type:'build',target:2,key:'lab'}));
 });
 test('foreign planet investment weakens cities, increases local influence and peace transfer still costs resources',()=>{
 let s=wealthy();const p=s.factions[0].home*3;s.worlds[p].surveyed=true;s.hostiles=[];const dev=s.worlds[p].development,rep=s.diplomacy[0].relation;
 s=doOrder(s,{type:'planetInvest',target:p,amount:60000});assert.equal(s.worlds[p].development,dev);assert.equal(s.worlds[p].investment,5);assert.ok(s.diplomacy[0].relation<rep);
 s.diplomacy[0]={...s.diplomacy[0],relation:80,treaty:'trade'};const cost=E.claimCost(s,p),credits=s.credits;s=doOrder(s,{type:'claim',target:p});assert.equal(s.worlds[p].owner,0);assert.equal(s.credits,credits-cost.credits);
 });
 test('ship unlocks, paid construction queue, flagship selection and aggregate stats',()=>{
  let s=wealthy();assert.throws(()=>doOrder(s,{type:'buyShip',target:1}));s.tech.nav=1;const cash=s.credits;s=doOrder(s,{type:'buildShip',target:1});assert.equal(s.credits,cash-C.hulls[1].cost);assert.equal(s.fleets[0].ships.length,1);assert.equal(s.shipyard.length,1);assert.throws(()=>doOrder(s,{type:'travel',target:1}));
  s=days(s,s.shipyard[0].doneDay-s.day);assert.equal(s.fleets[0].ships.length,2);assert.equal(E.shipStats(s).hp,170);assert.equal(E.shipStats(s).capacity,75);assert.equal(E.shipStats(s).range,14);const id=s.fleets[0].ships[1].id;s=doOrder(s,{type:'flagship',target:id});assert.equal(s.ship,1);assert.equal(s.fleets[0].ships[0].id,id);
  s.fuel=20;const old=s.credits;s=doOrder(s,{type:'refuel'});assert.equal(s.fuel,50);assert.equal(s.credits,old-90);
 });
 test('AI expands and wars enable player invasions and AI retaliation',()=>{
  const s=start(),a=days(s,48);assert.ok(C.factions.some((f,i)=>E.colonyCount(a,i+1)>E.colonyCount(s,i+1)));assert.equal(a.worlds[0].owner,0);
  let w=wealthy();const p=w.factions[0].home*3;w.planet=p;w.hostiles=[];w.ship=5;w.fleets[0].ships[0].hull=5;w.ownedHulls.push(5);w.hp=2200;assert.throws(()=>doOrder(w,{type:'invade',target:p}));w=doOrder(w,{type:'diplomacy',target:0,mode:'war'});w=doOrder(w,{type:'invade',target:p});assert.ok(w.combat);w.combat.won=true;w=days(w,2);assert.equal(w.worlds[p].owner,0);assert.ok(w.worlds[p].stability>=50);
  const lost=structuredClone(w);lost.ship=0;lost.fleets[0].ships[0].hull=0;lost.planet=0;for(const key of Object.keys(lost.worlds[p].buildings))lost.worlds[p].buildings[key]=0;lost.worlds[p].garrison=0;lost.worlds[p].troops={infantry:0,elite:0,armor:0,air:0};lost.worlds[p].development=1;lost.worlds[p].stability=30;lost.day=20;for(let seed=1;seed<100000;seed++)if(E.rng({rng:seed})<.02){lost.rng=seed;break;}lost.diplomacy.forEach((d,i)=>{d.treaty=i===0?'war':'alliance';d.relation=i===0?-100:100;});lost.factions[0].controlLost=false;AI.aiInvasionTurn(lost);assert.ok(lost.worlds[p].owner!==0||lost.worlds[p].stability<31);
 });
 test('reform costs apply and rapid repeated reforms are rejected',()=>{let s=wealthy();const cash=s.credits;s=doOrder(s,{type:'reform',target:3});assert.equal(s.government,3);assert.equal(s.credits,cash-2500);assert.throws(()=>doOrder(s,{type:'reform',target:5}));});
 test('sovereignty thresholds require both planet and complete system control',()=>{
  let s=wealthy();assert.throws(()=>doOrder(s,{type:'proclaim'}));for(let i=0;i<96;i++)s.worlds[i].owner=0;assert.ok(E.controlledSystems(s)>=18);for(let n=1;n<=4;n++){s=doOrder(s,{type:'proclaim'});assert.equal(s.rank,n);}assert.equal(s.victory,false);assert.throws(()=>doOrder(s,{type:'proclaim'}));
  const split=wealthy();split.worlds.forEach(w=>w.owner=-1);for(let i=0;i<10;i++)split.worlds[i*3].owner=0;assert.equal(E.eligibleRank(split),1);
 });
 test('large anomalies affect multiple planets, containment postpones damage and event IDs exceed planet count safely',()=>{
  let s=wealthy();const e={id:500,kind:20,planet:1,day:0,progress:0};s.phenomena=[e];assert.ok(E.affected(e,190));assert.ok(E.dailyYield(s).credits<E.dailyYield({...s,phenomena:[]}).credits);s=doOrder(s,{type:'contain',target:500});assert.equal(s.phenomena[0].day,25);s=days(s,1);assert.ok(s.phenomena[0].progress>=0);s=doOrder(s,{type:'resolve',target:500});assert.ok(!s.phenomena.some(e=>e.id===500));assert.equal(s.stats.resolved,1);
 });
 test('superweapons require gates, debit all resources, charge and execute distinct effects',()=>{
  let s=wealthy();assert.throws(()=>doOrder(s,{type:'buildSuper',target:0}));s.rank=3;s.tech.arms=4;s.tech.physics=4;
  for(let i=0;i<3;i++){const b=s.credits,a=s.alloy,r=s.science;s=doOrder(s,{type:'buildSuper',target:i});assert.equal(s.credits,b-C.superweapons[i].cost);assert.equal(s.alloy,a-C.superweapons[i].alloy);assert.equal(s.science,r-C.superweapons[i].science);assert.ok(!('cost' in s));}
  assert.throws(()=>doOrder(s,{type:'fireSuper',key:'0',target:s.factions[0].home*3}));s.day=100;s.phenomena=[];const target=s.factions[0].home*3;s=doOrder(s,{type:'fireSuper',key:'0',target});assert.equal(s.worlds[target].owner,-1);assert.equal(s.diplomacy[0].treaty,'war');assert.equal(s.superweapons[0].readyDay,130);
  s.worlds[0].development=3;s=doOrder(s,{type:'fireSuper',key:'1',target:0});assert.equal(s.worlds[0].development,5);assert.equal(s.worlds[0].terraformed,true);
  s.phenomena=[{id:800,kind:24,planet:55,day:0,progress:90}];s=doOrder(s,{type:'fireSuper',key:'2',target:800});assert.equal(s.phenomena.length,0);assert.equal(s.stats.resolved,1);assert.equal(s.superweapons[2].readyDay,140);
 });
 test('failed actions preserve input and state serializes without non-finite numeric values',()=>{const s=start(),snapshot=JSON.stringify(s);assert.throws(()=>doOrder(s,{type:'buyShip',target:5}));assert.equal(JSON.stringify(s),snapshot);const a=days(s,120);const walk=x=>{if(typeof x==='number')assert.ok(Number.isFinite(x));else if(x&&typeof x==='object')Object.values(x).forEach(walk);};walk(a);assert.deepEqual(JSON.parse(JSON.stringify(a)),a);});
 process.stdout.write(`\n${passed} campaign checks passed.\n`);
}finally{rmSync(temp,{recursive:true,force:true});}
