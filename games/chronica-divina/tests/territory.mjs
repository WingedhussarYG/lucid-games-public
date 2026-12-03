// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join} from 'node:path';import {pathToFileURL} from 'node:url';import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-territory-'));
compileLocales(tmp);
for(const name of ['territory','frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const mod=name=>import(pathToFileURL(join(tmp,name+'.mjs'))),E=await mod('engine'),T=await mod('territory'),P=await mod('polity'),C=await mod('cosmos'),R=await mod('species');
const start=(race=0,sandbox=true,opponents=1,home=0,seed=719)=>E.act({...legacyInitial(0,seed),sandbox},{type:'start',race,government:C.species[race].governments[0],opponents,home},0);
const owners=s=>s.worlds.map(w=>w.owner),area=region=>region.pieces.reduce((sum,p)=>sum+T.polygonArea(p.polygon),0);
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('both game modes respect all 1–10 counts without any repeated or hidden rival species',()=>{
  for(const sandbox of [false,true])for(let race=0;race<C.species.length;race++){
   if(!sandbox&&C.species[race].hidden)continue;
   for(let count=1;count<=10;count++){
    const s=start(race,sandbox,count);assert.equal(s.factions.length,count);assert.equal(s.opponents,count);assert.equal(s.diplomacy.length,count);
    assert.equal(new Set([s.race,...s.factions.map(f=>f.race)]).size,count+1);assert.equal(new Set(s.factions.map(f=>f.id)).size,count);
    s.factions.forEach((f,i)=>{assert.ok(!C.species[f.race].hidden);assert.equal(s.worlds[f.home*3].owner,i+1);assert.ok(R.governmentAllowed(f.race,f.gov));assert.equal(E.colonyCount(s,i+1),9);});
    assert.equal(E.colonyCount(s),1);
   }
   for(const count of [0,11,1.5])assert.throws(()=>start(race,sandbox,count),/1~10/);
  }
 });
 test('all home choices and seeds retain selected counts, separate capitals and valid ownership',()=>{
  for(const race of [0,4,7,14])for(const home of [0,48,96,144])for(const seed of [1,719,319999]){
   const s=start(race,true,10,home,seed);assert.equal(s.factions.length,10);assert.equal(s.capital,home);assert.equal(s.worlds[home].owner,0);
   s.factions.forEach((f,i)=>assert.equal(s.worlds[f.home*3].owner,i+1));
  }
 });
 test('emigration and reset creation respect chosen counts without rewriting existing saves',()=>{
  let old=start(0,false,2);old.sandbox=true;const saved=E.advance(structuredClone(old),0);assert.equal(saved.factions.length,2);
  for(const type of ['emigrate','reset']){const next=E.act(old,{type,confirm:true,race:7,government:3,opponents:3},0);assert.equal(next.factions.length,3);assert.ok(next.factions.every(f=>!C.species[f.race].hidden));}
  const cleared=E.act(old,{type:'resetProgress',confirm:true},0);assert.equal(cleared.started,true);assert.equal(cleared.factions.length,old.factions.length);assert.deepEqual(cleared.galaxy,old.galaxy);
 });
 test('neutral space has no territory; claims and conquest change the exact affected cells',()=>{
  const p=Array(192).fill(-1);assert.deepEqual(T.buildTerritories(p).regions,[]);
  p[0]=0;const one=T.buildTerritories(p);assert.equal(one.regions.length,1);assert.deepEqual(one.regions[0].pieces.map(p=>p.system),[0]);
  p[3]=0;const expanded=T.buildTerritories(p);assert.ok(area(expanded.regions[0])>area(one.regions[0]));
  p[0]=1;const conquered=T.buildTerritories(p);assert.deepEqual(conquered.regions.find(r=>r.owner===1).pieces.map(p=>p.system),[0]);
  p[3]=-1;assert.ok(!T.buildTerritories(p).regions.some(r=>r.owner===0));
 });
 test('mixed-ownership systems divide their cell without overlaps or losing minority owners',()=>{
  const p=Array(192).fill(-1);p[0]=0;p[1]=1;p[2]=2;const t=T.buildTerritories(p);
  assert.deepEqual(t.ownersBySystem[0],[0,1,2]);assert.equal(t.regions.length,3);
  const sum=t.regions.reduce((sum,r)=>sum+area(r),0);assert.ok(Math.abs(sum-T.polygonArea(T.systemCells[0]))<.001);
  p[2]=-1;const partlyNeutral=T.buildTerritories(p);assert.equal(partlyNeutral.regions.length,2);assert.ok(partlyNeutral.regions.reduce((sum,r)=>sum+area(r),0)<sum);
 });
 test('connected territory removes internal borders; remote enclaves stay distinct',()=>{
  const all=T.buildTerritories(Array(192).fill(0)).regions[0];assert.equal(all.labels.length,1);assert.ok((all.border.match(/M/g)||[]).length<all.pieces.reduce((n,p)=>n+p.polygon.length,0));assert.ok(all.labels.every(l=>Number.isFinite(l.x+l.y+l.size)));
  const p=Array(192).fill(-1);p[0]=0;p[45]=0;const islands=T.buildTerritories(p).regions[0];assert.equal(islands.pieces.length,2);assert.ok(islands.labels.length>=2);
 });
 test('sandbox control rotation preserves sovereign colors and physical borders',()=>{
  let s=start(0,true,10);s.paused=true;const before=T.buildTerritories(owners(s)),colors=new Map(s.factions.map((f,i)=>[f.id,P.realmColor(s,i+1)]));colors.set(s.activeRealm,P.realmColor(s,0));
  const target=s.factions.findIndex(f=>f.race===14),id=s.factions[target].id,shape=before.regions.find(r=>r.owner===target+1).path;
  s=E.act(s,{type:'devControlFaction',target},0);assert.equal(P.realmColor(s,0),colors.get(id));assert.equal(T.buildTerritories(owners(s)).regions.find(r=>r.owner===0).path,shape);
  for(const [i,f] of s.factions.entries())assert.equal(P.realmColor(s,i+1),colors.get(f.id));
  s=E.act(s,{type:'renameNation',name:'새로운 해적 연방'},0);assert.equal(s.name,'새로운 해적 연방');assert.equal(P.realmColor(s,0),colors.get(id));assert.equal(E.advance(JSON.parse(JSON.stringify(s)),0).realmColors[id],colors.get(id));
 });
 test('territory labels preserve full names and remain finite for every new sandbox galaxy',()=>{
  for(const name of ['킹덤 선봉대','아우렐리안 성약회','아주긴국가명으로변경한플레이어의새로운제국'])assert.equal(T.territoryNameLines(name).join('').replaceAll(' ',''),name.replaceAll(' ',''));
  const s=start(7,true,10),map=T.buildTerritories(owners(s));assert.equal(map.regions.length,11);for(const r of map.regions){assert.ok(r.labels.length);assert.ok(!/NaN|Infinity/.test(r.path+r.border));}
 });
 console.log(`${passed} territory and sandbox roster checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
