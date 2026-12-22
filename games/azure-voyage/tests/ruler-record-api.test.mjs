import test,{after} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,readdirSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import {DatabaseSync} from 'node:sqlite';
import ts from 'typescript';
import {initial} from '../lib/game.ts';
import {startRuler} from '../lib/ruler-record.ts';

const temp=mkdtempSync(join(tmpdir(),'azure-ruler-')),sql=new DatabaseSync(':memory:');
for(const file of readdirSync(new URL('../drizzle/',import.meta.url)).filter(f=>f.endsWith('.sql')).sort())sql.exec(readFileSync(new URL('../drizzle/'+file,import.meta.url),'utf8'));
let failWrites=0;
globalThis.__rulerDb={prepare(query){return {bind(...args){return {
 async first(){return sql.prepare(query).get(...args)||null;},async all(){return {results:sql.prepare(query).all(...args)};},
 async run(){if(failWrites&&query.startsWith('UPDATE')){failWrites--;throw Error('disk');}return {meta:{changes:Number(sql.prepare(query).run(...args).changes)}};}
 };}};}};
// Both editions name their trusted identity headers differently; the dispatcher supplies them, never the page.
const ids=(id,email)=>new Headers({'x-lucid-player-id':id,'x-lucid-player-email':email,'oai-authenticated-user-id':id,'oai-authenticated-user-email':email});
globalThis.__rulerHeaders=ids('captain','owner@example.test');
const lib=name=>new URL('../lib/'+name+'.ts',import.meta.url).href,local=new Set(['access','storage','launcher-save','launcher-save-common','portable-save-validate']);
const compile=path=>ts.transpileModule(readFileSync(new URL('../'+path,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText
 .replace("'next/headers'","'./headers.mjs'").replace("'cloudflare:workers'","'./env.mjs'")
 .replace(/'(?:@\/lib|\.)\/([a-z-]+)(?:\.ts)?'/g,(all,name)=>local.has(name)?`'./${name}.mjs'`:JSON.stringify(lib(name)));
writeFileSync(join(temp,'headers.mjs'),'export const headers=async()=>globalThis.__rulerHeaders;');
writeFileSync(join(temp,'env.mjs'),"export const env={AZURE_DEVELOPER_EMAIL:'owner@example.test'};");
writeFileSync(join(temp,'storage.mjs'),'export const database=()=>globalThis.__rulerDb;');
for(const name of ['access','launcher-save','launcher-save-common','portable-save-validate'])writeFileSync(join(temp,name+'.mjs'),compile('lib/'+name+'.ts'));
writeFileSync(join(temp,'api.mjs'),compile('app/api/game/route.ts'));
const load=name=>import(pathToFileURL(join(temp,name+'.mjs')).href);
const api=await load('api'),{importSave,importRevision}=await load('launcher-save'),{validatePortableState}=await load('portable-save-validate');
after(()=>{sql.close();rmSync(temp,{recursive:true,force:true});delete globalThis.__rulerDb;delete globalThis.__rulerHeaders;});

const url=(mode,record)=>`https://azure.example/api/game?mode=${mode}${record?'&record='+record:''}`;
const get=async(mode,record)=>{const r=await api.GET(new Request(url(mode,record)));return {status:r.status,...await r.json()};};
let n=0;const send=async(mode,record,action,revision,{id='ruler-test-'+(++n),state}={})=>{const r=await api.POST(new Request(url(mode,record),{method:'POST',headers:{origin:'https://azure.example','content-type':'application/json'},body:JSON.stringify({action,requestId:id,revision,state})}));return {status:r.status,...await r.json()};};
const SANDBOX='azure:sandbox:v1:captain',row=key=>sql.prepare('SELECT state,revision FROM saves WHERE user_id=?').get(key);
const parts=()=>{const {rulerRecord,...main}=JSON.parse(row(SANDBOX).state);return {main:JSON.stringify(main),ruler:JSON.stringify(rulerRecord)};};
const strategy=strategy=>({type:'strategy',strategy});

test('starting a ruler record keeps the normal save and the existing sandbox game',async()=>{
 await get('player');let s=await get('sandbox');assert.equal(s.rulerRecord,null);assert.equal((await get('sandbox','ruler')).code,'NO_RULER_RECORD');
 s=await send('sandbox','',strategy({kind:'enable'}),s.revision);const player=row('captain'),before=JSON.parse(parts().main);
 for(const [mode,record] of [['player',''],['player','ruler'],['sandbox','ruler']]){const r=await send(mode,record,{type:'rulerStart',name:'프랑스'},s.revision);assert.equal(r.status,403,mode+record);}
 assert.equal((await send('sandbox','',{type:'rulerStart',name:'없는 나라'},s.revision)).status,400);
 const id='ruler-start-once',made=await send('sandbox','',{type:'rulerStart',name:'프랑스'},s.revision,{id});
 assert.equal(made.status,200,made.error);assert.deepEqual(made.rulerRecord,{nation:'프랑스',month:0,day:1});
 const again=await send('sandbox','',{type:'rulerStart',name:'프랑스'},s.revision,{id});assert.equal(again.operation.replayed,true);assert.equal(row(SANDBOX).revision,made.revision);
 const after=JSON.parse(parts().main);for(const key of ['grandStrategy','gold','fleets','admiral','log','day','seed'])assert.deepEqual(after[key],before[key],key);
 assert.deepEqual(row('captain').state,player.state);
 const ruler=await get('sandbox','ruler');assert.equal(ruler.state.grandStrategy.ruler,'프랑스');assert.equal(ruler.state.grandStrategy.commission.role,'sovereign');assert.notEqual(ruler.state.seed,after.seed);
 const twice=await send('sandbox','',{type:'rulerStart',name:'스페인'},made.revision);assert.equal(twice.status,409);assert.equal((await get('sandbox')).rulerRecord.nation,'프랑스');
});
test('each record is written back untouched while the other one is played',async()=>{
 let main=await get('sandbox'),ruler=await get('sandbox','ruler');const held=parts();
 ruler=await send('sandbox','ruler',strategy({kind:'policy',policy:'naval'}),ruler.revision);assert.equal(ruler.status,200,ruler.error);assert.equal(parts().main,held.main);
 const kept=parts().ruler;
 // The tab showing the main record is older than the row, but no other action touched its record.
 main=await send('sandbox','',strategy({kind:'appoint',nation:'포르투갈',role:'minister'}),main.revision);assert.equal(main.status,200,main.error);assert.equal(parts().ruler,kept);
 const stale=await send('sandbox','ruler',strategy({kind:'policy',policy:'commerce'}),ruler.revision-1);assert.equal(stale.status,409);
});
test('thrones are refused in normal and existing sandbox records, whatever is sent',async()=>{
 let p=await get('player');p=await send('player','',strategy({kind:'enable'}),p.revision);
 for(const mode of ['player','sandbox']){
  const s=await get(mode),before=row(mode==='player'?'captain':SANDBOX).state;
  for(const extra of [{},{ruler:'프랑스'}])assert.equal((await send(mode,'',strategy({kind:'appoint',nation:'프랑스',role:'sovereign',...extra}),s.revision)).status,400);
  assert.equal(row(mode==='player'?'captain':SANDBOX).state,before);
 }
 const s=await get('sandbox'),ruler=await get('sandbox','ruler');
 for(const forge of [x=>x.grandStrategy.ruler='프랑스',x=>x.grandStrategy.commission={nation:'프랑스',role:'sovereign',port:null}]){const state=structuredClone(s.state);forge(state);const r=await send('sandbox','',{type:'restore'},s.revision,{state});assert.equal(r.status,400);assert.match(r.error,/통치/);}
 assert.equal((await send('sandbox','',{type:'restore'},s.revision,{state:ruler.state})).status,400);
 assert.equal((await send('sandbox','ruler',{type:'restore'},ruler.revision,{state:s.state})).status,400);
 const other=structuredClone(ruler.state);other.grandStrategy.ruler='스페인';other.grandStrategy.commission.nation='스페인';assert.equal((await send('sandbox','ruler',{type:'restore'},ruler.revision,{state:other})).status,400);
});
test('a row edited outside the game opens without the authority it does not own',async()=>{
 const saved=row('captain'),state=JSON.parse(saved.state);state.grandStrategy.ruler='프랑스';state.grandStrategy.commission={nation:'프랑스',role:'sovereign',port:null};state.rulerRecord={x:1};
 sql.prepare('UPDATE saves SET state=? WHERE user_id=?').run(JSON.stringify(state),'captain');
 const s=await get('player');assert.equal(s.state.grandStrategy.ruler,undefined);assert.equal(s.state.grandStrategy.commission.role,'minister');assert.equal((await send('player','',strategy({kind:'war',port:5}),s.revision)).status,400);
 assert.equal(JSON.parse(row('captain').state).rulerRecord,undefined);sql.prepare('UPDATE saves SET state=? WHERE user_id=?').run(saved.state,'captain');
});
test('returning survives lost responses, storage errors and double submission',async()=>{
 let s=await get('player');s=await send('player','',strategy({kind:'appoint',nation:'포르투갈',role:'charter'}),s.revision);
 const back=strategy({kind:'return'}),revision=s.revision;failWrites=1;const failed=await send('player','',back,revision,{id:'return-once'});assert.equal(failed.status,503);assert.equal((await get('player')).state.grandStrategy.commission.role,'charter');
 const done=await send('player','',back,revision,{id:'return-once'});assert.equal(done.status,200,done.error);assert.equal(done.state.grandStrategy.commission.role,'merchant');
 assert.equal((await send('player','',back,revision,{id:'return-once'})).operation.replayed,true);
 assert.equal((await send('player','',back,revision)).status,409,'a second click with the old screen is refused');
 const again=await get('player');assert.equal(again.state.grandStrategy.commission.role,'merchant');assert.equal(again.state.grandStrategy.previous.role,'charter');
});
test('a summary read before a settlement is refused with the latest state available',async()=>{
 let s=await get('player');s=await send('player','',strategy({kind:'step',months:1}),s.revision);const month=s.state.grandStrategy.month;
 const r=await send('player','',strategy({kind:'appoint',nation:'프랑스',role:'minister',month:month-1}),s.revision);assert.equal(r.status,409);assert.equal(r.code,'SAVE_CHANGED');
 assert.equal((await send('player','',strategy({kind:'appoint',nation:'프랑스',role:'minister',month}),s.revision)).status,200);
});
test('in-game backup, restore and reset stay inside the selected record',async()=>{
 let s=await get('sandbox','ruler');const held=parts().main;s=await send('sandbox','ruler',{type:'backupCreate'},s.revision);const backup=s.state;
 s=await send('sandbox','ruler',strategy({kind:'step',months:3}),s.revision);assert.equal(s.state.grandStrategy.month,backup.grandStrategy.month+3);
 s=await send('sandbox','ruler',{type:'restore'},s.revision,{state:backup});assert.equal(s.status,200,s.error);assert.equal(s.state.grandStrategy.month,backup.grandStrategy.month);assert.equal(s.state.grandStrategy.ruler,'프랑스');
 s=await send('sandbox','ruler',{type:'reset',confirmed:true},s.revision);assert.equal(s.status,200,s.error);assert.equal(s.state.grandStrategy.ruler,'프랑스');assert.equal(s.state.admiral,null);assert.equal(parts().main,held);
 const kept=parts().ruler;let m=await get('sandbox');m=await send('sandbox','',{type:'reset',confirmed:true},m.revision);assert.equal(m.status,200);assert.equal(m.state.grandStrategy,null);assert.equal(parts().ruler,kept);
});
test('launcher archives carry both records and keep a ruler game an older file lacks',async()=>{
 const whole=JSON.parse(row(SANDBOX).state);assert.doesNotThrow(()=>validatePortableState(whole));
 const {rulerRecord,...old}=whole;assert.doesNotThrow(()=>validatePortableState(old));assert.doesNotThrow(()=>validatePortableState(initial()));
 for(const bad of [{...whole,rulerRecord:old},{...whole,rulerRecord:'x'},{...initial(),rulerRecord},{...old,grandStrategy:rulerRecord.grandStrategy}])assert.throws(()=>validatePortableState(bad));
 await importSave({id:'sandbox',mode:'sandbox',state:old,expectedRevision:await importRevision('sandbox')});assert.equal((await get('sandbox')).rulerRecord.nation,'프랑스');
 const sent={...whole,rulerRecord:JSON.parse(JSON.stringify(startRuler('스페인',Date.now())))};
 await importSave({id:'sandbox',mode:'sandbox',state:sent,expectedRevision:await importRevision('sandbox')});let r=await get('sandbox','ruler');assert.equal(r.state.grandStrategy.ruler,'스페인');
 r=await send('sandbox','ruler',strategy({kind:'step',months:1}),r.revision);assert.equal(r.status,200,r.error);
 // The web and desktop launchers write the row themselves and look only at the main record's counter.
 const high=JSON.parse(row(SANDBOX).state);high.saveControl.lastActionRevision=3;high.rulerRecord.saveControl.lastActionRevision=900;
 sql.prepare('UPDATE saves SET state=?,revision=? WHERE user_id=?').run(JSON.stringify(high),4,SANDBOX);
 r=await get('sandbox','ruler');r=await send('sandbox','ruler',strategy({kind:'step',months:1}),r.revision);assert.equal(r.status,200,r.error);
});
test('owner maintenance does not drop the ruler record',async()=>{
 const state=JSON.parse(row(SANDBOX).state);state.ownerRepair=null;sql.prepare('UPDATE saves SET state=? WHERE user_id=?').run(JSON.stringify(state),SANDBOX);
 assert.equal((await get('sandbox')).rulerRecord.nation,'스페인');
});
