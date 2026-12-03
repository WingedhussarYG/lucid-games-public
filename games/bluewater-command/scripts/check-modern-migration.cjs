const assert=require('node:assert/strict'),fs=require('node:fs'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const old=require('./fixtures/catalog-v20.json'),oldOfficers=require('./fixtures/officers-v20.json');
const {CATALOG}=require('../lib/catalog.server.ts'),{OFFICERS}=require('../lib/naval.ts');
const {freshState}=require('../lib/state.ts'),{normalizeProgress}=require('../lib/progress.ts'),{modernShipId}=require('../lib/catalog-migration.ts');
const {shipGeometry}=require('../lib/ship-geometry.ts');
const modern=CATALOG.filter(s=>s.era==='modern'),oldModern=old.filter(s=>s.era==='modern');
assert.equal(modern.length,100);assert.equal(new Set(modern.map(s=>s.designId)).size,100);assert.ok(modern.every(s=>s.kind==='실함'&&s.designId&&s.year));
for(const cls of ['DD','CA','CV','SS','FF'])assert.deepEqual(modern.filter(s=>s.classId===cls).map(s=>s.tier),Array.from({length:20},(_,i)=>i+1));
assert.equal(new Set(oldModern.map(s=>modernShipId(s.id))).size,100);
for(const ship of oldModern.filter(s=>s.kind==='실함'))assert.equal(CATALOG.find(s=>s.id===modernShipId(ship.id)).english,ship.english,'existing real ships must retain their identity after retiering');
const state=freshState(old);delete state.catalogVersion;
for(const fleet of [state.progress,state.devProgress]){
 const p=fleet.modern;p.owned=oldModern.map(s=>s.id);p.favorites=p.owned.slice();p.selected='modern-DD-10';p.xp=234567;p.dollars=7654321;
 p.upgrades=Object.fromEntries(oldModern.map((s,i)=>[s.id,{hull:i%6,guns:(i+1)%6,engine:(i+2)%6,aa:(i+3)%6}]));
 p.captains=Object.fromEntries(oldOfficers.filter(o=>o.type==='captain'&&o.shipId?.startsWith('modern-')).map(o=>[o.shipId,o.id]));p.officers=oldOfficers.map(o=>o.id);
 p.loadouts=Object.fromEntries(oldModern.map((s,i)=>[s.id,{radar:`gear-${i}`}]));
}
state.active={id:'old-active',engineVersion:2,physicsVersion:2,seed:193,mapId:'channel',difficulty:3,era:'modern',ships:oldModern.slice(0,20),aa:2,startedAt:1,sandbox:false};
state.pending=[{report:{id:'old-pending',era:'modern',sandbox:false,result:'victory',map:'channel',ship:'old',damage:42,kills:1,xp:100,dollars:300,at:1},readyAt:9e15,shipIds:['modern-CA-2'],officerIds:['kim']}];
state.operations={normal:{raidWeek:0,raidAttempts:1,raidDamage:250,dispatches:[{id:'run',mission:{requiredShipId:'modern-DD-4'},members:[{shipId:'modern-DD-4',captainId:'kim'}]}]}};
const before=structuredClone(state),geometry=state.active.ships.map(shipGeometry);
normalizeProgress(state,CATALOG);
assert.equal(state.catalogVersion,2);assert.deepEqual({...state.progress.historical,officers:[]},{...before.progress.historical,officers:[]},'historical inventory is unchanged; officer recruitment is shared across eras');
for(const key of ['progress','devProgress']){
 const p=state[key].modern,b=before[key].modern;
 assert.equal(p.xp,b.xp);assert.equal(p.dollars,b.dollars);assert.equal(p.owned.length,100);assert.equal(new Set(p.favorites).size,100);assert.equal(p.selected,modernShipId(b.selected));
 for(const s of oldModern){const id=modernShipId(s.id);assert.deepEqual(p.upgrades[id],b.upgrades[s.id]);assert.deepEqual(p.loadouts[id],b.loadouts[s.id]);assert.equal(p.captains[id],b.captains[s.id]);}
}
assert.deepEqual(state.active.ships.map(shipGeometry),geometry,'in-flight battles keep their old hull geometry and replay physics');
state.active.ships.forEach((s,i)=>{const b=before.active.ships[i];assert.deepEqual({...s,id:b.id},b);assert.equal(s.designId,undefined);});
assert.equal(state.pending[0].shipIds[0],modernShipId('modern-CA-2'));assert.equal(state.operations.normal.dispatches[0].members[0].shipId,modernShipId('modern-DD-4'));assert.equal(state.operations.normal.dispatches[0].mission.requiredShipId,modernShipId('modern-DD-4'));
for(const o of oldOfficers){const n=OFFICERS.find(n=>n.id===o.id);assert.ok(n);for(const key of ['price','level','stat','value','type'])assert.equal(n[key],o[key]);}
const saved=JSON.stringify(state);normalizeProgress(state,CATALOG);assert.equal(JSON.stringify(state),saved,'migration must be idempotent');
console.log(JSON.stringify({passed:true,modernShips:100,historicalShips:100,officers:OFFICERS.length,checks:['100 real designs and full T1–T20 coverage','100-to-100 bijection preserves paid inventory, upgrades, loadouts and captains','existing real ship names follow their new tiers','dispatch and pending reservations follow inventory','active replay stats/geometry unchanged','unchanged officer contracts and idempotent migration']},null,2));
