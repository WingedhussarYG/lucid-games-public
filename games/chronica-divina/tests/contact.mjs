// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-contact-'));
compileLocales(tmp);
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const mod=async name=>import(pathToFileURL(join(tmp,name+'.mjs')));
const X=await mod('expansion');
const E=await mod('engine'),C=await mod('cosmos'),O=await mod('operations'),R=await mod('contact');
const base=(race=0)=>E.act(legacyInitial(0,1),{type:'start',race,government:C.species[race].governments[0],opponents:10},0);
const order=(s,a)=>E.act(s,a,s.lastAt);
const ready=()=>({...base(),credits:100000,science:1000,influence:1000,captives:[56,57,38],tech:{nav:2,arms:2,industry:2,society:2,physics:2}});
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('hostile contact works in both directions and government changes cannot enable diplomacy',()=>{
  for(const race of [0,4]){let s=base(race);s.credits=s.influence=100000;const targets=race===0?[s.factions.findIndex(f=>f.race===4)]:s.factions.map((_,i)=>i);for(const target of targets){assert.equal(s.diplomacy[target].treaty,'war');for(const mode of ['envoy','trade','alliance','peace'])assert.throws(()=>order(s,{type:'diplomacy',target,mode}),/불가능/);}if(race===0)s=order(s,{type:'reform',target:2});else assert.throws(()=>order(s,{type:'reform',target:2}));for(const target of targets)assert.equal(s.diplomacy[target].treaty,'war');}
  const normal=base();assert.doesNotThrow(()=>order(normal,{type:'diplomacy',target:normal.factions.findIndex(f=>f.race!==4),mode:'envoy'}));
 });
 test('direct and batch trade, investment and peaceful annexation reject hostile species',()=>{
  {const s=base(),target=s.factions.find(f=>f.race===4).home*3;s.planet=target;s.hostiles=[];const w=s.worlds[target];w.surveyed=true;w.investment=5;s.diplomacy[w.owner-1]={relation:100,treaty:'alliance',budget:2500};for(const action of [{type:'trade',mode:'buy',key:'0',amount:1},{type:'trade',mode:'sell',key:'0',amount:1},{type:'sellCargo'},{type:'refuel'},{type:'repair'},{type:'serviceFleet'},{type:'invest',target},{type:'claim',target}])assert.throws(()=>order(s,action));assert.ok(R.marketBlockReason(s,target));}
 });
 test('monster players retain internal supplies but cannot trade with neutral or civilized outsiders',()=>{
  for(const race of [4]){const s=base(race);assert.equal(R.marketBlockReason(s,0),null);assert.throws(()=>order(s,{type:'trade',mode:'buy',key:'0',amount:1}),/추출/);for(const target of [1,33]){s.planet=target;s.hostiles=[];assert.ok(R.marketBlockReason(s,target));assert.throws(()=>order(s,{type:'sellCargo'}));}}
 });
 test('lounge and direct hiring never bypass cross-species restrictions, including sandbox',()=>{
  for(const race of [0,4,8])for(const sandbox of [false,true]){const s={...base(race),sandbox};for(const now of [0,3600000,7200000])assert.ok(O.officerOffers(s,0,now).every(o=>R.recruitAllowed(s,o.id)));const target=race===0?8:0;assert.throws(()=>order(s,{type:'hireOfficer',target}),/정신조종/);}
 });
 test('sandbox grants specimens separately and requires explicit mental control before assignments',()=>{
  let s=order({...base(),sandbox:true},{type:'devCrew'});const before=s.captives.length;assert.ok(before>0);assert.ok(!s.officers.some(o=>X.officers[o.id].race===4));assert.throws(()=>order(s,{type:'assignOfficer',target:56,mode:'fleet',key:'1'}));s=order(s,{type:'mindControl',target:56});assert.equal(s.officers.find(o=>o.id===56).bond,'controlled');assert.equal(s.captives.length,before-1);assert.doesNotThrow(()=>order(s,{type:'assignOfficer',target:56,mode:'fleet',key:'1'}));assert.throws(()=>order(s,{type:'mindControl',target:56}));
 });
 test('legacy incompatible hires are retained but lose bonuses and old alliances are normalized once',()=>{
  const old=base();delete old.contactVersion;delete old.captives;delete old.controlCooldowns;old.officers=[{id:56,assignment:'fleet',target:1},{id:17,assignment:'planet',target:0},{id:1,assignment:'reserve',target:0}];old.diplomacy[old.factions.findIndex(f=>f.race===4)].treaty='alliance';old.diplomacy[old.factions.findIndex(f=>f.race===4)].relation=100;old.log.unshift({day:0,text:'성림족과 식해 군체 기록. 히페리온 프라임에서 히페리온급 건조' ,kind:'info'});const snapshot=JSON.stringify(old),s=E.advance(old,0);assert.equal(JSON.stringify(old),snapshot);assert.equal(s.credits,old.credits);assert.equal(s.officers.length,3);assert.ok(s.officers.slice(0,2).every(o=>o.bond==='contained'&&o.assignment==='reserve'));assert.equal(O.crewFor(s,1).length,0);assert.equal(O.advisorBonus(s,0,'command'),0);assert.equal(s.diplomacy[s.factions.findIndex(f=>f.race===4)].treaty,'war');assert.equal(R.controlCandidates(s).length,1);assert.ok(!s.log.some(x=>/성림족|식해 군체/.test(x.text)));assert.ok(s.log.some(x=>x.text.includes('히페리온 프라임에서 천해급')));assert.deepEqual(E.advance(s,0),s);
 });
 test('invasion victory captures one eligible officer without granting abilities or duplicating a replay',()=>{
  let s=base();const hive=s.factions.find(f=>f.race===4).home*3;s.planet=hive;s.combat={id:1,fleet:1,planet:hive,kind:'invasion',enemy:'식해 군체',enemyKind:4,ourPower:100,enemyPower:20,chance:.9,won:true,startDay:0,doneDay:1,hull:0,ships:1,mode:'precise'};s=E.advance(s,C.DAY_MS);assert.equal(s.worlds[hive].owner,0);assert.deepEqual(s.captives,[56]);assert.equal(s.officers.length,0);assert.equal(O.crewFor(s,1).length,0);assert.deepEqual(E.advance(JSON.parse(JSON.stringify(s)),s.lastAt),s);
 });
 test('mental control checks captive ownership, lab, location and research before consuming resources',()=>{
  for(const mutate of [s=>s.captives=[],s=>s.tech.physics=1,s=>s.tech.society=1,s=>s.worlds[0].buildings.lab=0,s=>s.worlds[0].owner=1,s=>s.science=199,s=>s.influence=59,s=>s.journey={from:0,to:1,path:[0,0],distance:1,days:1,departDay:0,processed:0}]){const s=ready();mutate(s);const copy=JSON.stringify(s);assert.throws(()=>order(s,{type:'mindControl',target:56}));assert.equal(JSON.stringify(s),copy);}
 });
 test('failed control spends once, keeps the captive and cooldown, then success survives reload and provides bonuses',()=>{
  let s=ready();s.rng=1000;const science=s.science,influence=s.influence;s=order(s,{type:'mindControl',target:56});assert.equal(s.science,science-200);assert.equal(s.influence,influence-60);assert.ok(s.captives.includes(56));assert.equal(s.controlCooldowns[56],10);assert.throws(()=>order(s,{type:'mindControl',target:56}));s=JSON.parse(JSON.stringify(s));s.day=10;s.rng=1;s=order(s,{type:'mindControl',target:56});assert.equal(s.officers[0].bond,'controlled');s.fleets[0].ships[0].hull=3;const power=E.shipStats(s).power;s=order(s,{type:'assignOfficer',target:56,mode:'fleet',key:'1'});assert.ok(E.shipStats(s).power>power);assert.equal(E.advance(JSON.parse(JSON.stringify(s)),s.lastAt).officers[0].bond,'controlled');assert.throws(()=>order(s,{type:'mindControl',target:56}));
 });
 test('trade dispatch is blocked at departure and legacy missions cannot pay on hostile destinations',()=>{
  let s=order(base(),{type:'createFleet'});const hive=s.factions.find(f=>f.race===4).home*3;s.fleets[1].fuel=10000;assert.throws(()=>order(s,{type:'dispatch',key:'2',target:hive,mode:'credits'}));s.fleets[1].dispatch={to:hive,mode:'credits',departDay:0,doneDay:1,days:1,power:1000,capacity:1000};const expected=s.credits+E.dailyYield(s).credits;s=E.advance(s,C.DAY_MS);assert.equal(s.credits,expected);assert.equal(s.fleets[1].dispatch,null);assert.ok(s.log.some(x=>x.text.includes('교역 파견이 취소')));
 });
 console.log(`${passed} species and contact checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
