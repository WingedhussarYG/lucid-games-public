// Saves keep working across renames: an earlier public save shows the current megastructure names,
// and an earlier-release save keeps names the public edition shares with it.
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import test from 'node:test';
import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-renames-'));
const file=join(tmp,'public-renames.mjs');
writeFileSync(file,ts.transpileModule(readFileSync(new URL('../lib/public-renames.ts',import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText);
const {applyPublicRenames}=await import(pathToFileURL(file).href);
const {migratePrivate}=await import(new URL('../portable/migrate-private.mjs',import.meta.url).href);
const table=JSON.parse(readFileSync(new URL('../portable/migrate/table.json',import.meta.url),'utf8'));
rmSync(tmp,{recursive:true,force:true});
const retired='항성 집광각';

test('an earlier public save shows the Dyson names and key',()=>{
 const s={megastructures:[{id:1,kind:'sunshell',stage:3}],realmStates:{a:{megastructures:[{id:2,kind:'sunshell'}]}},log:[`${retired}을 완공했습니다.`,`${retired} 건설 시작`],ruins:[{desc:'항성을 감싼 집광 구조체 내부.'}],labels:{['sunshell']:1}};
 applyPublicRenames(s);
 assert.equal(s.megastructures[0].kind,'dyson');
 assert.equal(s.realmStates.a.megastructures[0].kind,'dyson');
 assert.deepEqual(s.log,['다이슨 스피어를 완공했습니다.','다이슨 스피어 건설 시작']);
 assert.equal(s.ruins[0].desc,'항성을 감싼 다이슨 구조체 내부.');
 assert.deepEqual(s.labels,{dyson:1});
});

test('current names are left as they are',()=>{
 const s={megastructures:[{kind:'dyson'}],log:['다이슨 스피어를 완공했습니다.','궤도 생태환','엘다 유산 연합'],en:'Dyson Sphere'};
 assert.deepEqual(applyPublicRenames(structuredClone(s)),s);
});

test('an earlier-release save keeps the Dyson names',async()=>{
 const game='chronica-divina';
 const ctx={origin:'private-v1',game,hash:v=>createHash('sha256').update(v).digest('hex'),data:async()=>structuredClone(table)};
 const state={megastructures:[{id:1,kind:'dyson',stage:3},{id:2,kind:'ring',stage:3}],log:['다이슨 스피어를 완공했습니다.'],name:'다이슨 스피어',desc:'항성을 감싼 다이슨 구조체 내부. 빛이 닿지 않는 대륙에 정체불명의 정원이 남아 있다.'};
 const out=(await migratePrivate({saves:[{payload:{mode:'normal',title:'t',savedAt:'2026-01-01',state}}]},ctx)).payloads[0].state;
 assert.equal(out.megastructures[0].kind,'dyson');
 assert.equal(out.megastructures[1].kind,'bioband');
 assert.equal(out.name,'다이슨 스피어');
 assert.equal(out.log[0],'다이슨 스피어를 완공했습니다.');
 assert.equal(out.desc,state.desc);
});
