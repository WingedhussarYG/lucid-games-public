// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';

const tmp=mkdtempSync(join(tmpdir(),'chronica-intelligence-'));
compileLocales(tmp);
for(const name of ['frontier','frontier-data','intelligence','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'"));
const mod=name=>import(pathToFileURL(join(tmp,name+'.mjs')));
const E=await mod('engine'),P=await mod('polity'),I=await mod('intelligence');
const start=(opponents=10)=>E.act({...legacyInitial(0,71),sandbox:true},{type:'start',race:0,government:0,opponents},0);
const order=(s,a)=>E.act(s,a,s.lastAt);
let passed=0;
const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};

try{
  test('development measures current territory and facilities, excluding investment balances',()=>{
    const s=start();s.worlds[1].owner=0;
    for(const key of Object.keys(s.worlds[0].buildings)){s.worlds[0].buildings[key]=1;s.worlds[1].buildings[key]=0;}
    Object.assign(s.worlds[0],{population:2,development:4,stability:80,garrison:100});
    Object.assign(s.worlds[1],{population:3,development:6,stability:60,garrison:150,investment:999999});
    s.worlds[1].buildings.forge=3;s.worlds[1].buildings.lab=2;
    s.worlds[1].buildings.port=2;s.worlds[1].buildings.shield=3;
    const info=I.nationIntelligence(s)[0];
    assert.deepEqual(info.metrics,{colonies:2,systems:0,population:5,development:5,stability:70,garrison:250,commerce:4,industry:4,science:3,defense:4,administration:2});
    s.worlds[2].owner=0;assert.equal(I.nationIntelligence(s)[0].metrics.systems,1);
    s.worlds[1].owner=-1;assert.equal(I.nationIntelligence(s)[0].metrics.industry,1);
  });
  test('the current treaty overrides an older stored bilateral snapshot in either direction',()=>{
    const s=start(),n=I.nationIntelligence(s);
    s.relations[P.relationKey(n[0].id,n[1].id)]={relation:80,treaty:'alliance',budget:1000};
    s.diplomacy[0]={relation:-80,treaty:'war',budget:2000};
    assert.equal(I.nationRelation(s,n[0],n[1]).status,'war');
    assert.deepEqual(I.nationRelation(s,n[0],n[1]),I.nationRelation(s,n[1],n[0]));
  });
  test('hostility is distinguished from war and treaties take precedence over sentiment',()=>{
    const s=start(),n=I.nationIntelligence(s);
    for(const [treaty,relation,expected] of [['none',-1,'hostile'],['none',0,'neutral'],['none',40,'friendly'],['trade',-10,'trade'],['alliance',-10,'alliance'],['war',90,'war']]){
      s.diplomacy[0]={treaty,relation,budget:1000};
      assert.equal(I.nationRelation(s,n[0],n[1]).status,expected);
    }
    assert.equal(I.nationRelation(s,n[0],n[0]).status,'self');
  });
  test('uncontacted countries use the same neutral or hive-war rules as taking command',()=>{
    let s=start();let n=I.nationIntelligence(s);
    const machine=n.find(x=>x.race===5),eltha=n.find(x=>!x.active&&x.race===3),hive=n.find(x=>x.race===4);
    assert.equal(I.nationRelation(s,machine,eltha).status,'neutral');
    assert.equal(I.nationRelation(s,machine,eltha).score,P.defaultRelation(5,3).relation);
    for(const other of n.filter(x=>x.id!==hive.id)){
      const relation=I.nationRelation(s,hive,other);assert.equal(relation.status,'war');assert.equal(relation.permanent,true);
    }
    s=order(s,{type:'devControlFaction',target:machine.owner-1});n=I.nationIntelligence(s);
    const target=n.find(x=>x.id===eltha.id);assert.equal(I.nationRelation(s,n[0],target).status,'neutral');
  });
  test('all pairwise treaties, names and development survive ownership-index rotation',()=>{
    let s=start();s.paused=true;
    s=order(s,{type:'devControlFaction',target:1});
    const machine=s.activeRealm;s=order(s,{type:'renameNation',name:'새로운 기계 국가'});
    const third=s.factions[0].id;s.diplomacy[0]={relation:77,treaty:'trade',budget:4321};
    const before=I.nationIntelligence(s).find(n=>n.id===machine);
    s=order(s,{type:'devControlFaction',target:s.factions.findIndex(f=>f.id==='player')});
    const nations=I.nationIntelligence(s),after=nations.find(n=>n.id===machine),other=nations.find(n=>n.id===third);
    assert.equal(after.name,'새로운 기계 국가');assert.equal(after.active,false);assert.deepEqual(after.metrics,before.metrics);
    assert.equal(I.nationRelation(s,after,other).status,'trade');assert.equal(I.nationRelation(s,other,after).score,77);
  });
  test('research separates unrecorded opponents from known zero and maximum research',()=>{
    const normal=E.act(legacyInitial(0,71),{type:'start',race:0,government:0,opponents:10},0);
    assert.equal(I.nationIntelligence(normal)[0].tech.nav,0);
    let s=start();let nations=I.nationIntelligence(s);
    assert.equal(nations[0].tech.nav,4);assert.equal(nations[0].tech.physics,4);assert.equal(nations[1].tech,null);
    s=order(s,{type:'devControlFaction',target:1});nations=I.nationIntelligence(s);
    assert.equal(nations[0].tech.physics,4);assert.equal(nations.find(n=>n.id==='player').tech.nav,4);
  });
  test('extinct countries have no active relations, averages or stale home navigation',()=>{
    const s=start(1);s.worlds.forEach(w=>{if(w.owner===1)w.owner=-1;});
    const [active,dead]=I.nationIntelligence(s);
    assert.equal(dead.alive,false);assert.equal(dead.home,-1);assert.equal(dead.metrics.development,0);assert.equal(dead.metrics.stability,0);
    assert.equal(I.nationRelation(s,active,dead).status,'extinct');
    assert.equal(I.sortNations([dead,active],'colonies','asc').at(-1).id,dead.id);
  });
  test('lost capitals navigate to a remaining colony and population changes remain visible',()=>{
    const s=start(),owner=2,home=s.factions[owner-1].home*3;
    s.worlds[home].owner=-1;const before=I.nationIntelligence(s)[owner];
    assert.notEqual(before.home,home);assert.equal(s.worlds[before.home].owner,owner);
    s.worlds[before.home].population+=2;assert.ok(Math.abs(I.nationIntelligence(s)[owner].metrics.population-before.metrics.population-2)<1e-9);
  });
  test('sorting reverses values and inspecting every pair does not change saves or time',()=>{
    const s=start(),original=JSON.stringify(s),nations=I.nationIntelligence(s);
    const desc=I.sortNations(nations,'colonies'),asc=I.sortNations(nations,'colonies','asc');
    assert.equal(desc[0].metrics.colonies,9);assert.equal(asc[0].metrics.colonies,1);
    for(const a of nations)for(const b of nations)I.nationRelation(s,a,b);
    nations[0].tech.nav=99;assert.equal(JSON.stringify(s),original);
  });
  console.log(`${passed} diplomacy intelligence checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
