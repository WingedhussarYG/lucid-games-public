// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join} from 'node:path';import {pathToFileURL} from 'node:url';import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-orbital-'));
compileLocales(tmp);
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const mod=n=>import(pathToFileURL(join(tmp,n+'.mjs'))),E=await mod('engine'),F=await mod('frontier'),C=await mod('cosmos'),O=await mod('operations'),P=await mod('polity'),D=await mod('frontier-data'),X=await mod('expansion'),Contact=await mod('contact'),AI=await mod('ai-invasions');
const base=(sandbox=false,race=0,opponents=10)=>{const s=E.act({...legacyInitial(0,719),sandbox},{type:'start',race,government:C.species[race].governments[0],opponents},0);s.credits=s.alloy=s.science=s.influence=1e7;s.paused=true;s.aiPaused=true;return s;};
const act=(s,a)=>E.act(s,a,s.lastAt),sameOnError=(s,a,re)=>{const before=JSON.stringify(s);assert.throws(()=>act(s,a),re);assert.equal(JSON.stringify(s),before);};
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('sandbox office recruits every participating foreign leader, including Kabila, without vassals',()=>{
  let s=base(true);assert.equal(Object.keys(s.sovereignty).length,0);
  for(let i=0;i<s.factions.length;i++){const id=s.factions[i].leader;assert.deepEqual(F.administrativeCandidates(s,i).map(o=>o.id),[id]);s=act(s,{type:'recruitVassal',target:id,key:String(i)});assert.ok(s.officers.some(o=>o.id===id));assert.ok(Contact.officerUsable(s,s.officers.find(o=>o.id===id)));}
  const saved=E.advance(JSON.parse(JSON.stringify(s)),0);for(const f of s.factions)assert.ok(saved.officers.some(o=>o.id===f.leader&&o.bond==='vassal'));
 });
 test('sandbox exception does not recruit absent factions, dead rulers, alternate templates or ordinary foreign crew',()=>{
  let s=base(true,0,1),f=s.factions[0];const other=X.officers.find(o=>o.race===f.race&&o.id!==f.leader);sameOnError(s,{type:'recruitVassal',target:other.id,key:'0'},/선택/);sameOnError(s,{type:'recruitVassal',target:f.leader,key:'1'},/선택/);
  const dead=base(true);dead.worlds.forEach(w=>{if(w.owner===1)w.owner=-1;});sameOnError(dead,{type:'recruitVassal',target:dead.factions[0].leader,key:'0'},/선택/);
  sameOnError(s,{type:'hireOfficer',target:f.leader},/지도자|방문|영입|고용/);
 });
 test('normal recruitment still requires a vassal and cannot bypass hive restrictions',()=>{
  let s=base(),f=s.factions[0];sameOnError(s,{type:'recruitVassal',target:f.leader,key:'0'},/선택/);
  s.sovereignty[f.id]={subject:f.id,overlord:s.activeRealm,since:0,nextRequest:20};s=act(s,{type:'recruitVassal',target:f.leader,key:'0'});assert.ok(s.officers.some(o=>o.id===f.leader));
  const hive=s.factions.findIndex(f=>f.race===4),hf=s.factions[hive];s.sovereignty[hf.id]={subject:hf.id,overlord:s.activeRealm,since:0,nextRequest:20};sameOnError(s,{type:'recruitVassal',target:hf.leader,key:String(hive)},/정신조종/);
 });
 test('leader recruitment enforces local office, no duplicates and requires overlord approval for sandbox subjects',()=>{
  let s=base(true),f=s.factions[0],action={type:'recruitVassal',target:f.leader,key:'0'};const ordinary=base();ordinary.worlds[0].buildings.office=0;sameOnError(ordinary,{...action,target:ordinary.factions[0].leader},/행정/);
  s.journey={from:0,to:1,path:[0,0],distance:1,days:1,departDay:0,processed:0};sameOnError(s,action,/항해/);s.journey=null;
  s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:f.id,since:0,nextRequest:20};s=act(s,action);assert.ok(!s.officers.some(o=>o.id===f.leader));const permission=s.permissions.at(-1);assert.equal(permission.status,'pending');permission.status='approved';permission.expiresAt=s.lastAt+60000;s=act(s,action);assert.ok(s.officers.some(o=>o.id===f.leader));assert.equal(s.permissions.length,0);delete s.sovereignty[s.activeRealm];sameOnError(s,action,/선택/);
 });
 test('all four battery types upgrade monotonically to ten with exact payments and reject eleven',()=>{
  for(const weapon of D.orbitalWeapons){let s=base(),previous=E.defense(s,0);
   for(let level=1;level<=10;level++){const before={credits:s.credits,alloy:s.alloy,science:s.science},cost=D.orbitalBatteryCost(level);s=act(s,{type:'upgradeBattery',target:0,key:weapon.key});assert.deepEqual(s.worlds[0].orbitalBattery,{weapon:weapon.key,level});for(const k of Object.keys(cost))assert.equal(s[k],before[k]-cost[k]);const value=E.defense(s,0);assert.ok(value>previous);previous=value;}
   sameOnError(s,{type:'upgradeBattery',target:0,key:weapon.key},/10단계/);
  }
 });
 test('paid weapon switching preserves level and validates unbuilt, unchanged and forged weapon keys',()=>{
  let s=base();sameOnError(s,{type:'switchBattery',target:0,key:'laser'},/설치/);s=act(s,{type:'upgradeBattery',target:0,key:'laser'});s=act(s,{type:'upgradeBattery',target:0,key:'laser'});
  sameOnError(s,{type:'upgradeBattery',target:0,key:'missile'},/교체/);sameOnError(s,{type:'switchBattery',target:0,key:'laser'},/다른/);sameOnError(s,{type:'switchBattery',target:0,key:'unknown'},/타입/);
  const money=s.credits,cost=D.orbitalBatteryCost(2,true);s=act(s,{type:'switchBattery',target:0,key:'sonic'});assert.deepEqual(s.worlds[0].orbitalBattery,{weapon:'sonic',level:2});assert.equal(s.credits,money-cost.credits);
 });
 test('battery construction requires ownership, an operational shield, sufficient resources and no battle',()=>{
  const action={type:'upgradeBattery',target:0,key:'laser'};
  for(const change of [s=>s.worlds[0].owner=1,s=>s.worlds[0].buildings.shield=0,s=>s.worlds[0].rebellion={subject:s.factions[0].id,deadline:3600000},s=>s.invasions=[{id:1,planet:0,kind:0,power:999,deadline:0,occupied:true}],s=>s.alloy=0,s=>s.combat={planet:1,doneDay:10}]){const s=base();change(s);sameOnError(s,action);}
  const dark=base(false,8),money=dark.credits;const built=act(dark,action);assert.equal(money-built.credits,P.resourceCost(dark,D.orbitalBatteryCost(1).credits));
 });
 test('weapon specializations use the actual incoming fleet composition',()=>{
  const s=base(),p=s.factions[0].home*3;s.worlds[p].buildings.shield=1;
  const fixtures=[['laser','fighter',{}],['missile','warship',{}],['sonic','warship',{shield:1}],['kinetic','fortress',{}]];
  for(const [weapon,category,modules] of fixtures){s.worlds[p].orbitalBattery={weapon,level:3};s.fleets[0].ships[0]={id:1,hull:C.hulls.findIndex(h=>h.category===category),modules,ready:{}};const neutral=F.orbitalBatteryPower(s,p,'external'),matched=F.orbitalBatteryPower(s,p);assert.ok(matched>neutral,weapon);assert.equal(matched,Math.round(D.orbitalWeapons.find(w=>w.key===weapon).power*3*1.24*(1+D.orbitalWeapons.find(w=>w.key===weapon).bonus)));}
 });
 test('enemy orbital batteries increase invasion defense and lower actual combat odds',()=>{
  let s=base(),p=s.factions[1].home*3;s.hostiles=[];s.planet=s.fleets[0].planet=p;s.worlds[p].buildings.shield=1;s.worlds[p].garrison=0;s.worlds[p].development=1;
  const before=O.combatEstimate(s,'invasion');s.worlds[p].orbitalBattery={weapon:'missile',level:10};const after=O.combatEstimate(s,'invasion');assert.ok(after.theirs>before.theirs);assert.ok(after.chance<before.chance);s.diplomacy[1].treaty='war';s=act(s,{type:'invade'});assert.equal(s.combat.enemyPower,after.theirs);
 });
 test('orbital batteries automatically repel an external invasion that otherwise occupies the planet',()=>{
  const bare=base(),armed=structuredClone(bare),power=E.defense(bare,0,'external')+300;armed.worlds[0].orbitalBattery={weapon:'kinetic',level:5};
  for(const s of [bare,armed]){s.invasions=[{id:99,planet:0,kind:0,power,deadline:0,occupied:false}];F.frontierTick(s);}
  assert.equal(bare.invasions.find(e=>e.id===99)?.occupied,true);assert.ok(!armed.invasions.some(e=>e.id===99));
 });
 test('AI national invasions use orbital batteries in the same defense calculation',()=>{
  const bare=base(),armed=structuredClone(bare);for(const s of [bare,armed]){s.aiPaused=false;s.paused=false;s.day=20;s.lastAt=0;for(let seed=1;seed<100000;seed++)if(E.rng({rng:seed})<.02){s.rng=seed;break;}s.diplomacy.forEach((d,i)=>{d.treaty=i===0?'war':'alliance';d.relation=i===0?-100:100;});s.factions[0].aggression=1;s.diplomacy[0].treaty='war';s.worlds[3].owner=1;s.worlds[0].garrison=0;s.worlds[0].development=1;s.fleets[0].planet=2;s.planet=2;s.worlds[0].stability=60;}
  armed.worlds[0].orbitalBattery={weapon:'kinetic',level:5};AI.aiInvasionTurn(bare);AI.aiInvasionTurn(armed);const a=bare,b=armed;assert.ok(b.worlds[0].stability>a.worlds[0].stability);assert.ok(b.log.some(l=>l.text.includes('격퇴')));
 });
 test('legacy saves default to no batteries and installed batteries survive JSON and faction switching',()=>{
  let s=base(true),i=1,p=s.factions[i].home*3;delete s.worlds[0].orbitalBattery;s=E.advance(JSON.parse(JSON.stringify(s)),0);assert.equal(s.worlds[0].orbitalBattery,null);
  s=act(s,{type:'devControlFaction',target:i});s.worlds[p].buildings.shield=1;s=act(s,{type:'upgradeBattery',target:p,key:'sonic'});const power=E.defense(s,p,'external');s=act(s,{type:'devControlFaction',target:s.factions.findIndex(f=>f.id==='player')});assert.equal(E.defense(s,p,'external'),power);s=E.advance(JSON.parse(JSON.stringify(s)),0);assert.deepEqual(s.worlds[p].orbitalBattery,{weapon:'sonic',level:1});
 });
 test('orbital batteries cannot be projected from a remote troop origin and are destroyed on liberation',()=>{
  const s=base();s.worlds[0].orbitalBattery={weapon:'kinetic',level:10};const ground=E.defense(s,0,'external',false);assert.ok(E.defense(s,0,'external')>ground);s.worlds[0].orbitalBattery=null;assert.equal(E.defense(s,0,'external'),ground);s.worlds[0].orbitalBattery={weapon:'laser',level:5};s.invasions=[{id:1,planet:0,kind:0,power:999,deadline:0,occupied:true}];assert.equal(F.orbitalBatteryPower(s,0),0);assert.equal(E.defense(s,0),0);F.resetLiberatedWorld(s,0);assert.equal(s.worlds[0].orbitalBattery,null);
 });
 test('vassal battery construction and refitting require military authorization',()=>{
  const s=base();s.sovereignty[s.activeRealm]={subject:s.activeRealm,overlord:s.factions[0].id,since:0,nextRequest:20};for(const type of ['upgradeBattery','switchBattery']){assert.equal(F.approvalGate(s,{type,target:0,key:'laser'}),true);assert.equal(s.permissions.at(-1).category,'군사');}
 });
 console.log(`${passed} orbital defense and administrative recruitment checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
