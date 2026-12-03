// Stable legacy-map fixtures keep pre-existing mechanics regressions reproducible.
function legacyInitial(...args){return {...E.initial(...args),galaxy:E.legacyGalaxy};}
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join,dirname,resolve,relative} from 'node:path';import {pathToFileURL,fileURLToPath} from 'node:url';import ts from 'typescript';
import React from 'react';import {renderToStaticMarkup} from 'react-dom/server';
const root=resolve(dirname(fileURLToPath(import.meta.url)),'..'),tmp=mkdtempSync(join(tmpdir(),'chronica-ui-audit-')),seen=new Set();
function compile(file){
 const output=join(tmp,relative(root,file).replace(/\.tsx?$/,'.mjs'));if(seen.has(file))return output;seen.add(file);
 let code=ts.transpileModule(readFileSync(file,'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022,jsx:ts.JsxEmit.ReactJSX}}).outputText;
 code=code.replace(/(from\s*|import\s*)['"]([^'"]+)['"]/g,(_,prefix,spec)=>{
  let url;if(spec.startsWith('.')||spec.startsWith('@/')){const base=spec.startsWith('@/')?join(root,spec.slice(2)):resolve(dirname(file),spec),source=['.ts','.tsx','/index.ts','/index.tsx'].map(ext=>base+ext).find(existsSync);if(!source)throw Error('Missing '+base);url=pathToFileURL(compile(source)).href;}else url=import.meta.resolve(spec);
  return `${prefix}'${url}'`;
 });mkdirSync(dirname(output),{recursive:true});writeFileSync(output,code);return output;
}
const mod=async file=>import(pathToFileURL(compile(join(root,file))).href);
const E=await mod('lib/engine.ts'),S=await mod('lib/species.ts'),X=await mod('lib/expansion.ts'),H=await mod('lib/ships.ts'),F=await mod('lib/frontier.ts'),C=await mod('lib/cosmos.ts'),D=await mod('lib/frontier-data.ts'),T=await mod('lib/i18n/translate.ts'),I=await mod('lib/i18n/locales.ts'),A=await mod('components/art.tsx'),M=await mod('lib/military-art.ts');
const start=(race,government=S.species[race].governments[0],sandbox=true)=>E.act({...legacyInitial(0,71),sandbox},{type:'start',race,government,opponents:3},0);
const expected={2:[2,5],7:[3,6],9:[1,2,3,5],10:[1,2,5,6],11:[6,7,9]};
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('author-specified governments are enforced by start and reform, including ordinary Space Barbarians military rule',()=>{
  assert.equal(start(2,5,false).government,5);
  for(const [raceKey,allowed] of Object.entries(expected)){
   const race=+raceKey;
   for(let gov=0;gov<10;gov++){
    if(allowed.includes(gov))assert.equal(start(race,gov).government,gov);else assert.throws(()=>start(race,gov),/정치 체제/);
    const current=allowed.find(x=>x!==gov)??allowed[0],s=start(race,current);s.worlds[s.capital].buildings.government=1;s.day=30;
    if(allowed.includes(gov)&&gov!==current)assert.equal(E.act(s,{type:'reform',target:gov},0).government,gov);
    else if(!allowed.includes(gov))assert.throws(()=>E.act(s,{type:'reform',target:gov},0),/체제/);
   }
  }
 });
 test('renamed species retain their IDs and sandbox-only selection restriction',()=>{
  assert.deepEqual([7,9,10,11].map(r=>S.species[r].name),['이르케인','니다벨리르','카카루쿠','네크로노미언']);
  for(const r of [7,9,10,11]){assert.throws(()=>start(r,expected[r][0],false),/히든 종족/);assert.equal(start(r).race,r);}
  assert.equal(S.species[11].kind,'undead');assert.equal(S.visibleSpecies(false).length,11);
 });
 test('already-migrated saves repair obsolete governments without resetting progress or forced conversions',()=>{
  let s=start(9);s.government=4;s.name='내가 붙인 국가명';s.admiral.name='내가 붙인 지도자';s.factions[0].race=11;s.factions[0].gov=8;
  const snapshot=structuredClone(s);s.realmStates.oldRealm={...snapshot,race:11,government:3,name:'보존할 세력'};s.realmStates.forced={...snapshot,race:9,government:9,forcedGovernment:true};
  const before=structuredClone(s);s=E.advance(JSON.parse(JSON.stringify(s)),0);
  assert.equal(s.campaignVersion,1);assert.equal(s.government,1);assert.equal(s.realmStates.oldRealm.government,6);assert.equal(s.factions[0].gov,6);assert.equal(s.realmStates.forced.government,9);
  for(const key of ['worlds','fleets','officers','cargo','tech','research','shipyard','journey','credits','alloy','science','influence','name','admiral'])assert.deepEqual(s[key],before[key],key);
  assert.deepEqual(E.advance(JSON.parse(JSON.stringify(s)),0),s,'Reload is idempotent');
 });
 test('Necronomian staff mix four ancestries and both undead and ghost forms without changing hire identities',()=>{
  assert.deepEqual([84,85,86,87].map(id=>X.officers[id].ancestry),[0,3,10,13]);
  assert.deepEqual([84,85,86,87].map(id=>X.officers[id].form),['undead','ghost','undead','ghost']);
  for(const id of [22,23,84,85,86,87]){const o=X.officers[id];assert.equal(o.id,id);assert.equal(o.race,11);assert.equal(o.portrait,id);assert.ok(M.revisedPortraits[id]);}
  for(const o of X.officers.filter(o=>o.race===14&&o.heritage===11))assert.ok(M.revisedPortraits[o.portrait],'Pirate copies retain revised artwork');
 });
 test('facility names follow the source-game port catalogue and Kingdom naming exactly',()=>{
  const azure=['출항소','도서관','조선소','조합','왕궁','교역소','여관·선술집','공관','유적'];
  assert.deepEqual(C.buildings.map(b=>F.facilityName(10,b.key)),azure);
  for(const b of C.buildings)assert.equal(F.facilityName(11,b.key),F.facilityName(8,b.key));
 });
 test('every hull uses the new class names at every tier while retaining hull statistics and IDs',()=>{
  for(const race of [7,9,10,11]){
   assert.equal(new Set(H.revisedClassNames[race]).size,12);
   const tiers=new Set();for(const h of H.hulls){tiers.add(h.tier);assert.equal(H.vesselName(h,race),H.revisedClassNames[race][h.art]+' '+h.tier+'형');}
   assert.equal(tiers.size,20);
  }
  assert.deepEqual(H.revisedClassNames[7],['아르발린','무스카트','분데릴','아키젠','칼리스토','로잘린','레노아','오를레앙','콘월','그란디아스','아르덴','살데란트']);
 });
 test('all revised names, lore, personnel, facilities and 396 ship names translate in all six languages',()=>{
  const text=[];
  for(const r of [7,9,10,11]){text.push(S.species[r].name,S.species[r].desc,S.species[r].origin);for(const h of H.hulls)text.push(H.vesselName(h,r));}
  for(const id of [22,23,84,85,86,87])text.push(X.officers[id].desc);
  for(const b of C.buildings)for(const r of [10,11])text.push(F.facilityName(r,b.key));for(const r of [10,11,13])for(const t of D.troopTypes)text.push(D.troopDescription(r,t.key));
  for(const l of I.locales.slice(1))for(const value of text)assert.doesNotMatch(T.translate(value,l),/[가-힣]/,l+': '+value);
 });
 test('all revised portrait and troop slots render within the intended single tile without mutating state',()=>{
  for(const [race,ids] of [[7,[14,15,68,69,70,71]],[11,[22,23,84,85,86,87]]]){
   for(const [tile,id] of ids.entries()){
    const html=renderToStaticMarkup(React.createElement(A.Atlas,{type:'crew',index:id,label:X.officers[id].name}));
    assert.ok(html.includes(`viewBox="${tile%3*512} ${Math.floor(tile/3)*512} 512 512"`));assert.ok(html.includes(M.revisedPortraits[id].src));assert.ok(existsSync(join(root,'public',M.revisedPortraits[id].src)));
   }
   const html=renderToStaticMarkup(React.createElement(A.Atlas,{type:'race',index:race,label:S.species[race].name}));assert.ok(html.includes(M.revisedPortraits[ids[0]].src));
  }
  for(const race of [10,11,13])for(let tile=0;tile<4;tile++){
   const html=renderToStaticMarkup(React.createElement(A.Atlas,{type:'troop',index:tile,race,label:'Unit'}));assert.ok(html.includes(`viewBox="${tile%2*627} ${Math.floor(tile/2)*627} 627 627"`));assert.match(html,/overflow="hidden"/);assert.ok(existsSync(join(root,'public',M.troopArt[race])));
  }
 });
 console.log(passed,'species revision acceptance checks passed.');
}finally{rmSync(tmp,{recursive:true,force:true});}
