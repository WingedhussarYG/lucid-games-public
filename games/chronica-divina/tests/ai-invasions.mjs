// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join,dirname,resolve,relative} from 'node:path';import {pathToFileURL,fileURLToPath} from 'node:url';import ts from 'typescript';
import React from 'react';import {renderToStaticMarkup} from 'react-dom/server';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),tmp=mkdtempSync(join(tmpdir(),'chronica-surface-')),seen=new Set();
function compile(file){
 const output=join(tmp,relative(root,file).replace(/\.tsx?$/,'.mjs'));if(seen.has(file))return output;seen.add(file);
 let code=ts.transpileModule(readFileSync(file,'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
 code=code.replace(/(from\s*|import\s*)['"]([^'"]+)['"]/g,(_,prefix,spec)=>{
  let url;if(spec.startsWith('.')||spec.startsWith('@/')){const base=spec.startsWith('@/')?join(root,spec.slice(2)):resolve(dirname(file),spec),source=['.ts','.tsx','/index.ts','/index.tsx'].map(ext=>base+ext).find(existsSync);if(!source)throw Error('Missing '+base);url=pathToFileURL(compile(source)).href;}else url=import.meta.resolve(spec);
  return `${prefix}'${url}'`;
 });mkdirSync(dirname(output),{recursive:true});writeFileSync(output,code);return output;
}
const mod=async file=>import(pathToFileURL(compile(join(root,file))).href);
const E=await mod('lib/engine.ts'),AI=await mod('lib/ai-invasions.ts'),C=await mod('lib/cosmos.ts'),T=await mod('lib/i18n/translate.ts');
const clone=s=>JSON.parse(JSON.stringify(s));
const seedFor=(lo,hi)=>{for(let seed=0;seed<100000;seed++){const roll=E.rng({rng:seed});if(roll>=lo&&roll<hi)return seed;}throw Error('No seed');};
const fixture=(treaty='none',lo=.04,hi=.041)=>{const s=legacyInitial(0,731,1);s.started=true;s.paused=false;s.day=20;s.aiPaused=false;s.hostiles=[];s.invasions=[];s.phenomena=[];s.log=[];for(let p=0;p<3;p++)Object.assign(s.worlds[p],{owner:0,stability:90,garrison:0,development:1,native:null,rebellion:null,buildings:Object.fromEntries(C.buildings.map(b=>[b.key,0])),troops:{infantry:0,elite:0,armor:0,air:0}});s.fleets.forEach(f=>f.planet=10);s.diplomacy.forEach(d=>Object.assign(d,{relation:100,treaty:'alliance'}));Object.assign(s.diplomacy[0],{relation:-50,treaty,budget:10000});s.rng=seedFor(lo,hi);return s;};
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('attack probabilities and full-scale subsets match exact policy boundaries',()=>{for(const [treaty,total,full] of [['none',500,50],['war',1000,200]]){const d={relation:-50,treaty},rolls=Array.from({length:10000},(_,i)=>AI.aiAttackScale(d,i/10000));assert.equal(rolls.filter(Boolean).length,total);assert.equal(rolls.filter(x=>x==='full').length,full);assert.equal(AI.aiAttackScale(d,total/10000),null);}for(const treaty of ['trade','alliance'])assert.equal(AI.aiAttackScale({relation:-100,treaty},0),null);assert.equal(AI.aiAttackScale({relation:0,treaty:'none'},0),null);assert.equal(AI.aiAttackScale({relation:-1,treaty:'none'},NaN),null);});
 test('hostility and war produce raids, planetary campaigns and nation-wide invasions',()=>{for(const [treaty,lo,hi,name,count] of [['none',.04,.041,'소규모 습격',1],['war',.04,.041,'행성 침공',3],['none',.001,.002,'전면침공',3],['war',.01,.011,'전면침공',3]]){const s=fixture(treaty,lo,hi);AI.aiInvasionTurn(s);const alert=s.log.find(l=>l.text.includes('곳이 공격받고'));assert.ok(alert,JSON.stringify(s.log));assert.ok(alert.text.includes(name));assert.ok(alert.text.includes(`행성 ${count}곳`));if(name==='전면침공')assert.equal(s.diplomacy[0].treaty,'war');}});
 test('inactive, collapsed, vassal and landless nations cannot invade',()=>{for(const change of [s=>s.aiPaused=true,s=>s.day=21,s=>s.controlLost=true,s=>s.factions[0].controlLost=true,s=>s.sovereignty[s.factions[0].id]={},s=>s.worlds.forEach(w=>{if(w.owner===1)w.owner=-1;})]){const s=fixture('war',0,.001);change(s);AI.aiInvasionTurn(s);assert.equal(s.log.length,0);}const quiet=fixture('war',.11,.111);AI.aiInvasionTurn(quiet);assert.equal(quiet.log.length,0);});
 test('defences repel attacks and weak planets can be captured',()=>{const strong=fixture('war',.01,.011);strong.worlds.slice(0,3).forEach(w=>w.garrison=1e8);AI.aiInvasionTurn(strong);assert.ok(strong.log.some(l=>l.text.includes('격퇴')));assert.ok(strong.worlds.slice(0,3).every(w=>w.owner===0&&w.stability===90));const weak=fixture('war',.01,.011);weak.worlds.slice(0,3).forEach(w=>w.stability=1);AI.aiInvasionTurn(weak);assert.ok(weak.worlds.slice(0,3).some(w=>w.owner===1));});
 test('polling the same timestamp does not duplicate invasion checks',()=>{const s=fixture('war',0,.001);s.day=19;const a=E.advance(s,10000),b=E.advance(clone(a),10000);assert.equal(a.day,20);assert.deepEqual(b,a);});
 test('new attack terms and messages translate into every supported language',()=>{for(const locale of ['en-GB','es-ES','ja','zh-CN','de','fr'])for(const text of ['소규모 습격','행성 침공','전면침공','이 플레이 모드에서는 행성 섹터전을 사용할 수 없습니다.','Alpha의 전면침공: 자국 행성 3곳이 공격받고 있습니다.','Alpha이 Beta을 공격했습니다. 안정도 −25.'])assert.doesNotMatch(T.translate(text,locale),/[가-힣]/);});
 console.log(passed,'AI invasion checks passed.');
}finally{rmSync(tmp,{recursive:true,force:true});}
