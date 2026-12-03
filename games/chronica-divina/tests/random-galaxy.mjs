import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
import {compileLocales} from './compile-locales.mjs';
const tmp=mkdtempSync(join(tmpdir(),'chronica-random-'));compileLocales(tmp);
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures','territory','multiplayer-galaxy','pvp'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const mod=name=>import(pathToFileURL(join(tmp,name+'.mjs')));
const E=await mod('engine'),G=await mod('galaxy-data'),C=await mod('cosmos'),F=await mod('frontier'),O=await mod('operations'),M=await mod('megastructures'),P=await mod('polity'),T=await mod('territory'),V=await mod('map-view');
const now=1800000000000;
const start=(seed=719,race=0,sandbox=false,opponents=8)=>E.act({...E.initial(now,seed),sandbox},{type:'start',race,government:C.species[race].governments[0],opponents},now);
let count=0;const test=(name,fn)=>{try{fn();count++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('six morphology families have reproducible, distinct, complete bounded maps',()=>{
  const shapes=new Set();for(const kind of G.galaxyKinds){const a=G.generateGalaxy(121,'ko',kind),b=G.generateGalaxy(121,'ko',kind);assert.deepEqual(a,b);assert.equal(a.systems.length,64);assert.equal(a.planets.length,192);assert.equal(new Set(a.planets.map(p=>p.name)).size,192);assert.equal(new Set(a.planets.map(p=>p.biome)).size,15);assert.ok(a.systems.every(p=>p.x>=25&&p.x<=975&&p.y>=20&&p.y<=710));shapes.add(JSON.stringify(a.systems.map(p=>[p.x,p.y])));const seen=new Set([0]);for(let i=0;i<64;i++)for(const [x,y]of a.lanes){if(seen.has(x))seen.add(y);if(seen.has(y))seen.add(x);}assert.equal(seen.size,64);}assert.equal(shapes.size,6);
 });
 test('starts cover the core, middle and edge; names, biomes and gates vary over seeds',()=>{
  const bands=new Set(),homes=new Set(),types=new Set(),gates=new Set(),names=new Set();for(let seed=1;seed<=180;seed++){const g=G.generateGalaxy(seed*7919),p=g.systems[g.startPlanet/3],r=Math.hypot((p.x-500)/440,(p.y-365)/310);bands.add(r<.25?'core':r<.6?'middle':'edge');homes.add(g.startPlanet);types.add(g.kind);names.add(g.planets[0].name);g.extraGates.forEach(p=>gates.add(p));}assert.notDeepEqual(G.generateGalaxy(1).systems.map(s=>s.name).sort(),G.generateGalaxy(2).systems.map(s=>s.name).sort());assert.equal(bands.size,3);assert.ok(homes.size>50);assert.equal(types.size,6);assert.ok(gates.size>170);assert.ok(names.size>40);
 });
 test('all player races and counts receive unique capitals, random geography and a safe home',()=>{
  for(let n=1;n<=10;n++){const s=start(89+n,[0,1,2,3,4,5,6,8,12,13,14][n%11],false,n);assert.equal(s.factions.length,n);assert.equal(s.capital,s.galaxy.startPlanet);assert.equal(s.planet,s.capital);assert.equal(s.fleets[0].planet,s.capital);assert.equal(s.worlds[s.capital].owner,0);assert.equal(E.colonyCount(s),1);assert.equal(new Set([s.race,...s.factions.map(f=>f.race)]).size,n+1);for(let i=0;i<n;i++)assert.equal(s.worlds[s.factions[i].home*3].owner,i+1);}
 });
 test('gates include all capitals and the actual core, with persistent random extras',()=>{
  const s=start();for(const p of [s.capital,...s.factions.map(f=>f.home*3),...s.galaxy.centralGates,...s.galaxy.extraGates])assert.ok(F.gateLocations(s).includes(p));assert.deepEqual(F.gateLocations(E.advance(s,now)),F.gateLocations(s));const saved=JSON.parse(JSON.stringify(s));assert.deepEqual(F.gateLocations(saved),F.gateLocations(s));const p=s.factions[0].home*3;s.diplomacy[0].treaty='war';assert.match(F.gateBlock(s,p),/전시/);
 });
 test('normal starter fleets can reach all systems on generated maps',()=>{
  for(let seed=1;seed<=24;seed++){const s=start(seed*439);for(let id=0;id<64;id++)assert.ok(E.travelPlan(s,id*3),`seed ${seed}, system ${id}`);}
 });
 test('navigation, trade distances, biomes and mega locations share each campaign map',()=>{
  const a=start(1),b=start(2);const before=JSON.stringify(a.galaxy);assert.notDeepEqual(a.galaxy,b.galaxy);for(const s of [a,b]){const p=s.capital,t=s.galaxy.systems[p/3];assert.equal(E.planetPosition(p,s).x,t.x);assert.equal(F.worldBiome(s,p),s.galaxy.planets[p].biome);assert.deepEqual(M.megaPosition({system:p/3},s),{x:t.x+26,y:t.y-25});s.cargoLots[0]=[{planet:p,qty:1,cost:0}];assert.equal(F.cargoDistance(s,(p+9)%192,0),G.galaxyDistance(s,p/3,Math.floor(((p+9)%192)/3)));}assert.equal(JSON.stringify(a.galaxy),before);
 });
 test('travel survives serialization, arrives and reroutes without teleporting',()=>{
  let s=start(927,1);s.aiPaused=true;const from=s.planet,target=(from+1)%192;s=E.act(s,{type:'travel',target},now);assert.deepEqual(E.positionOnJourney(s,0),E.planetPosition(from,s));s=E.advance(JSON.parse(JSON.stringify(s)),now+s.journey.days*C.DAY_MS);assert.equal(s.planet,target);assert.equal(s.fleets[0].planet,target);assert.equal(s.journey,null);
  s=E.act(s,{type:'travel',target:(target+12)%192},s.lastAt);const at=E.positionOnJourney(s,.2);s=E.act(s,{type:'reroute',target:(target+15)%192},s.lastAt+2000);assert.deepEqual(E.positionOnJourney(s,.2),at);
 });
 test('restart restores original campaign, realm, home, progress and roster after switching or renaming',()=>{
  let s=start(142,0,true,10);const origin=JSON.parse(s.campaignOrigin);s=E.act(s,{type:'renameNation',name:'Changed'},now);s=E.act(s,{type:'devControlFaction',target:2},now);s.day=80;s.worlds[3].owner=0;assert.throws(()=>E.act(s,{type:'resetProgress'},now));s=E.act(s,{type:'resetProgress',confirm:true},now+900000);assert.equal(s.started,true);assert.equal(s.activeRealm,origin.activeRealm);assert.equal(s.name,origin.name);assert.equal(s.race,origin.race);assert.equal(s.capital,origin.capital);assert.equal(s.day,0);assert.deepEqual(s.worlds,origin.worlds);assert.deepEqual(s.factions,origin.factions);assert.deepEqual(s.galaxy,origin.galaxy);assert.equal(s.lastAt,now+900000);assert.equal(s.journey,null);
 });
 test('normal reset restores resources and original leader; repeated resets keep the same origin',()=>{
  const base=start(232),origin=JSON.parse(base.campaignOrigin);base.credits=123;base.tech.nav=4;base.day=99;base.planet=101;const a=E.act(base,{type:'resetProgress',confirm:true},now+1000),b=E.act(a,{type:'resetProgress',confirm:true},now+2000);for(const s of [a,b]){assert.equal(s.credits,origin.credits);assert.deepEqual(s.admiral,origin.admiral);assert.deepEqual(s.tech,origin.tech);assert.equal(s.planet,origin.planet);assert.equal(s.campaignOrigin,base.campaignOrigin);}
 });
 test('emigration chooses a new race, map and start, without changing the previous campaign',()=>{
  const a=start(555),old=JSON.stringify(a),b=E.act(a,{type:'emigrate',race:5,government:C.species[5].governments[0],confirm:true,opponents:2},now+999);assert.equal(b.race,5);assert.equal(b.factions.length,2);assert.notDeepEqual(b.galaxy,a.galaxy);assert.equal(b.emigrations,a.emigrations+1);assert.equal(b.planet,b.galaxy.startPlanet);assert.equal(JSON.stringify(a),old);
 });
 test('legacy save load and confirmed restart preserve legacy geometry and remaining roster',()=>{
  let s=E.act({...E.initial(now,71),galaxy:G.legacyGalaxy},{type:'start',race:0,government:0},now);delete s.galaxy;delete s.campaignOrigin;s.day=72;s.credits=25;const before=JSON.stringify(s);const loaded=E.advance(s,now);assert.equal(JSON.stringify(s),before);assert.deepEqual(G.galaxyOf(loaded).systems,C.systems);const fresh=E.act(s,{type:'resetProgress',confirm:true},now);assert.equal(fresh.day,0);assert.equal(fresh.started,true);assert.equal(fresh.capital,s.admiral.home);assert.deepEqual(fresh.factions.map(f=>[f.id,f.home,f.race]),s.factions.map(f=>[f.id,f.home,f.race]));assert.deepEqual(fresh.galaxy.systems,C.systems);
 });
 test('territories use generated geometry and panning/zoom retain limits and zoom anchor',()=>{
  const s=start(18),t=T.buildTerritories(s.worlds.map(w=>w.owner),s.galaxy.systems);assert.ok(t.regions.length);assert.ok(t.regions.every(r=>!r.path.includes('NaN')));const a={zoom:2,focus:{x:500,y:365}},point={x:450,y:320},b=V.zoomMapAt(a,3,point);assert.ok(Math.abs((point.x-b.focus.x)*b.zoom-(point.x-a.focus.x)*a.zoom)<1e-8);assert.ok(Math.abs((point.y-b.focus.y)*b.zoom-(point.y-a.focus.y)*a.zoom)<1e-8);assert.deepEqual(V.clampMapView({zoom:1,focus:{x:-999,y:9999}}),{zoom:1,focus:{x:500,y:365}});assert.deepEqual(V.clampMapView({zoom:4,focus:{x:-999,y:9999}}),{zoom:4,focus:{x:125,y:638.75}});
 });
 console.log(`${count} procedural galaxy checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
