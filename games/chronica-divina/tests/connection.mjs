import {compileLocales} from './compile-locales.mjs';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import {DatabaseSync} from 'node:sqlite';
import ts from 'typescript';
const temp=mkdtempSync(join(tmpdir(),'astral-connection-'));
compileLocales(temp);
const compile=(path,out)=>{
 let source=readFileSync(new URL(path,import.meta.url),'utf8');
 let code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText;
 code=code.replace(/from ['"]\.\/([\w\/-]+)['"]/g,"from './$1.mjs'").replace(/from ['"]@\/lib\/([\w\/-]+)['"]/g,"from './$1.mjs'").replace(/from ['"]next\/headers['"]/g,"from './context.mjs'").replace(/from ['"]cloudflare:workers['"]/g,"from './context.mjs'").replace(/from ['"]zod['"]/g,`from '${import.meta.resolve('zod')}'`);
 writeFileSync(join(temp,out),code);
};
for(const name of ['frontier','frontier-data','polity','cosmos','species','contact','ships','expansion','operations','engine','command','megastructures','identity','game-request','account','action-schema'])compile(`../lib/${name}.ts`,`${name}.mjs`);
compile('../app/api/game/route.ts','api.mjs');
writeFileSync(join(temp,'context.mjs'),`export const headers=async()=>globalThis.__testHeaders;export const env={CHRONICA_DEVELOPER_EMAIL:'captain@example.com'};`);
writeFileSync(join(temp,'storage.mjs'),`export const database=()=>globalThis.__testDatabase;`);
const sql=new DatabaseSync(':memory:');sql.exec(readFileSync(new URL('../drizzle/0000_schema.sql',import.meta.url),'utf8'));
globalThis.__testDatabase={prepare(query){return {bind(...args){return {async first(){return sql.prepare(query).get(...args)||null;},async run(){const r=sql.prepare(query).run(...args);return {meta:{changes:Number(r.changes)}};}};}};}};
const api=await import(pathToFileURL(join(temp,'api.mjs')).href);
const E=await import(pathToFileURL(join(temp,'engine.mjs')).href);
const F=await import(pathToFileURL(join(temp,'frontier.mjs')).href);
const localItem=s=>F.localGoods(s,s.planet).sort((a,b)=>E.price(s,s.planet,a).ask-E.price(s,s.planet,b).ask)[0];
const R=await import(pathToFileURL(join(temp,'game-request.mjs')).href);
const identify=(email,id)=>{globalThis.__testHeaders=new Headers();if(email)globalThis.__testHeaders.set('x-lucid-player-email',email);if(id)globalThis.__testHeaders.set('x-lucid-player-id',id);};
const post=(revision,action,origin='https://astral.example')=>api.POST(new Request('https://astral.example/api/game',{method:'POST',headers:{origin,'content-type':'application/json'},body:JSON.stringify({revision,action,userId:'another-user',email:'other@example.com'})}));
let passed=0;const test=async(name,fn)=>{await fn();passed++;console.log('PASS',name);};
const originalFetch=globalThis.fetch;
try{
 await test('anonymous requests and display-name-only headers cannot load or write saves',async()=>{
  identify();globalThis.__testHeaders.set('x-lucid-player-full-name','Test');
  assert.equal((await api.GET()).status,401);assert.equal((await post(0,{type:'pause'})).status,401);
  assert.equal(sql.prepare('SELECT count(*) AS n FROM campaigns').get().n,0);
  identify('not-an-email');assert.equal((await api.GET()).status,401);
 });
 let first,started,key;
 await test('production email-only header shape loads a campaign and hashes its persistence key',async()=>{
  identify('Captain@Example.com');const response=await api.GET();assert.equal(response.status,200);first=await response.json();assert.equal(first.state.started,false);
  key=sql.prepare('SELECT user_id FROM campaigns').get().user_id;assert.ok(key.startsWith('workspace-email:v1:'));assert.ok(!key.includes('captain'));
 });
 await test('authenticated player starts a campaign and a repeated load preserves it',async()=>{
  const response=await post(first.revision,{type:'start',name:'연결 복구 원정',race:0,government:0});assert.equal(response.status,200);started=await response.json();assert.equal(started.state.started,true);
  identify('captain@example.com');const loaded=await (await api.GET()).json();assert.equal(loaded.state.name,'연결 복구 원정');assert.equal(loaded.state.credits,started.state.credits);
 });
 await test('a second authenticated account cannot read or mutate the first account',async()=>{
  identify('other@example.com');const response=await api.GET();assert.equal(response.status,200);const other=await response.json();assert.equal(other.state.started,false);
  await post(other.revision,{type:'start',name:'별도 원정',race:1,government:1});identify('captain@example.com');assert.equal((await (await api.GET()).json()).state.name,'연결 복구 원정');
 });
 await test('later user-ID delivery keeps the existing email-session save and creates no duplicate',async()=>{
  identify('captain@example.com','new-platform-user-id');const response=await api.GET();assert.equal(response.status,200);assert.equal((await response.json()).state.name,'연결 복구 원정');
  assert.equal(sql.prepare('SELECT count(*) AS n FROM campaigns').get().n,2);
 });
 await test('existing stable-ID saves retain their state and key',async()=>{
  const old=E.act(E.initial(Date.now(),718),{type:'start',name:'기존 ID 원정',race:2,government:2},Date.now());
  sql.prepare('INSERT INTO campaigns(user_id,state,revision,updated_at) VALUES(?,?,?,?)').run('legacy-user-id',JSON.stringify(old),12,Date.now());
  identify('legacy@example.com','legacy-user-id');const data=await (await api.GET()).json();assert.equal(data.state.name,'기존 ID 원정');assert.ok(data.revision>=12);
 });
 await test('origin protection and revision conflict checks remain enforced',async()=>{
  identify('captain@example.com');assert.equal((await post(0,{type:'pause'},'https://evil.example')).status,403);assert.equal((await post(999999,{type:'pause'})).status,409);
 });
 await test('successful client responses expose saved state and include same-origin credentials',async()=>{
  globalThis.fetch=async(url,options)=>{assert.equal(url,'/api/game');assert.equal(options.credentials,'same-origin');assert.equal(options.cache,'no-store');return Response.json({state:{started:true},revision:4,serverNow:5});};
  assert.equal((await R.gameRequest()).revision,4);
 });
 await test('client authentication errors are distinguishable from a temporary outage',async()=>{
  globalThis.fetch=async()=>Response.json({error:'인증 필요'},{status:401});await assert.rejects(R.gameRequest(),e=>e instanceof R.GameRequestError&&e.status===401);
  globalThis.fetch=async()=>new Response('<html>unavailable</html>',{status:503,headers:{'content-type':'text/html'}});await assert.rejects(R.gameRequest(),e=>e instanceof R.GameRequestError&&e.status===503&&!e.message.includes('Unexpected'));
 });
 await test('a hung connection times out and a subsequent retry succeeds',async()=>{
  globalThis.fetch=(_url,{signal})=>new Promise((_resolve,reject)=>signal.addEventListener('abort',()=>reject(new DOMException('Aborted','AbortError')),{once:true}));
  await assert.rejects(R.gameRequest({},10),e=>e instanceof R.GameRequestError&&e.message.includes('지연'));
  globalThis.fetch=async()=>Response.json({state:{started:true},revision:5,serverNow:6});assert.equal((await R.gameRequest()).revision,5);
 });
 await test('a click waits for an in-flight refresh and does not overlap polling or duplicate spending',async()=>{
  const queue=new R.GameRequestQueue(),events=[];let releaseLoad,releaseSave;
  const loading=new Promise(resolve=>{releaseLoad=resolve;}),saving=new Promise(resolve=>{releaseSave=resolve;});
  const load=queue.read(async()=>{events.push('load');await loading;events.push('accepted');});
  assert.equal(queue.read(async()=>assert.fail('duplicate refresh')),load);
  const save=queue.write(async()=>{events.push('command');await saving;events.push('saved');return true;});
  await Promise.resolve();assert.deepEqual(events,['load']);assert.equal(queue.writing,true);
  await queue.read(async()=>assert.fail('poll while saving'));
  assert.equal(await queue.write(async()=>assert.fail('duplicate command')),undefined);
  releaseLoad();await load;await Promise.resolve();assert.deepEqual(events,['load','accepted','command']);
  releaseSave();assert.equal(await save,true);assert.equal(queue.busy,false);
  await queue.read(async()=>events.push('next poll'));assert.deepEqual(events,['load','accepted','command','saved','next poll']);
 });
 await test('failed reads and writes release the request queue for recovery',async()=>{
  const queue=new R.GameRequestQueue();
  await assert.rejects(queue.read(async()=>{throw Error('offline');}),/offline/);assert.equal(queue.busy,false);
  await assert.rejects(queue.write(async()=>{throw Error('rejected command');}),/rejected command/);assert.equal(queue.busy,false);
  assert.equal(await queue.write(async()=>true),true);
 });
 await test('late refreshes cannot roll the screen back within the same command revision',async()=>{
  const current={revision:8,syncVersion:102,serverNow:100};
  assert.equal(R.olderGameSnapshot({revision:8,syncVersion:101,serverNow:110},current),true);
  assert.equal(R.olderGameSnapshot({revision:7,syncVersion:200,serverNow:200},current),true);
  assert.equal(R.olderGameSnapshot({revision:8,syncVersion:103,serverNow:100},current),false);
  assert.equal(R.olderGameSnapshot({revision:9,syncVersion:104,serverNow:99},current),false);
  assert.equal(R.olderGameSnapshot({revision:8,serverNow:99},{revision:8,serverNow:100}),true);
 });
 await test('owner sandbox and player profiles have independent saves and revisions',async()=>{
  identify('captain@example.com','new-platform-user-id');const player=await (await api.GET()).json();
  const getSandbox=()=>api.GET(new Request('https://astral.example/api/game?mode=sandbox'));
  let sandbox=await (await getSandbox()).json();assert.equal(sandbox.mode,'sandbox');assert.equal(sandbox.developer,true);assert.equal(sandbox.state.started,false);assert.equal(sandbox.state.credits,100000000);
  const req=new Request('https://astral.example/api/game?mode=sandbox',{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:sandbox.revision,action:{type:'start',race:0,government:0,name:'개발자 시험'}})});
  const res=await api.POST(req);assert.equal(res.status,200);sandbox=await res.json();assert.equal(sandbox.state.sandbox,true);assert.equal(sandbox.state.rank,4);assert.equal(sandbox.state.credits,100000000);
  const next=await (await api.GET()).json();assert.equal(next.state.name,player.state.name);assert.equal(next.state.sandbox,false);assert.equal(next.state.credits,player.state.credits);assert.equal(next.revision,player.revision);
  assert.equal((await (await getSandbox()).json()).state.name,'개발자 시험');
 });
 await test('ordinary accounts cannot request sandbox or grant developer powers through the body',async()=>{
  identify('other@example.com');assert.equal((await api.GET(new Request('https://astral.example/api/game?mode=sandbox'))).status,403);
  const d=await (await api.GET()).json();assert.equal(d.developer,false);
  const r=await api.POST(new Request('https://astral.example/api/game',{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:d.revision,sandbox:true,developer:true,action:{type:'devRestore',sandbox:true}})}));assert.equal(r.status,403);
  const next=await (await api.GET()).json();assert.equal(next.state.sandbox,false);assert.equal(next.revision,d.revision);
 });
 await test('sector API supports released player mode and validates bounded orders before touching saves',async()=>{
  identify('other@example.com');let player=await (await api.GET()).json();let target=player.state.capital;const survey=await post(player.revision,{type:'sectorSurvey',target});assert.equal(survey.status,200);player=await survey.json();assert.equal((await post(player.revision,{type:'sectorOrder',target,sector:12})).status,400);
  identify('captain@example.com','new-platform-user-id');const url='https://astral.example/api/game?mode=sandbox',send=(revision,action)=>api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision,action})}));
  let saved=await (await api.GET(new Request(url))).json();target=saved.state.capital;const previousRevision=saved.revision;let response=await send(saved.revision,{type:'sectorSurvey',target});assert.equal(response.status,200);saved=await response.json();assert.equal(saved.revision,previousRevision+1);assert.equal(saved.state.surface.boards[target].sectors.length,12);
  assert.equal((await send(previousRevision,{type:'sectorSurvey',target})).status,409);
  assert.equal((await send(saved.revision,{type:'sectorStart',target,source:192,amount:50,mode:'manual'})).status,400);
  response=await send(saved.revision,{type:'sectorStart',target,source:target,amount:100,mode:'manual'});assert.equal(response.status,200);saved=await response.json();const operation=saved.state.surface.operation.battle.id,round=saved.state.surface.operation.battle.round;
  assert.equal((await send(saved.revision,{type:'sectorOrder',target,operation,round,key:'attack',sector:12})).status,400);
  assert.equal((await send(saved.revision,{type:'sectorOrder',target,operation,round,key:'move',sector:1,army:3})).status,400);
  assert.equal((await send(saved.revision,{type:'sectorOrder',target,operation,round:29,key:'hold',sector:0,army:0})).status,400);
  response=await send(saved.revision,{type:'sectorOrder',target,operation,round,key:'resupply',sector:0});assert.equal(response.status,200);const updated=await response.json();assert.equal(updated.state.surface.operation.battle.round,1);assert.equal(updated.state.surface.operation.battle.armies.length,3);
  assert.equal((await send(saved.revision,{type:'sectorOrder',target,operation,round,key:'resupply',sector:0})).status,409);
  const reloaded=await (await api.GET(new Request(url))).json();assert.equal(reloaded.state.surface.operation.battle.round,1);assert.equal(reloaded.state.paused,true);
  const move=await send(reloaded.revision,{type:'sectorOrder',target,operation,round:1,key:'move',sector:1,army:0});assert.equal(move.status,200);const moved=await move.json();const battle=moved.state.surface.operation.battle;assert.ok(battle.log.some(l=>l.kind==='move'&&l.army===0&&l.from===0&&l.sector===1));if(battle.armies[0].sector!==1)assert.ok(battle.log.some(l=>l.kind==='counter'&&l.sector===1&&!l.won));assert.equal((await send(moved.revision,{type:'sectorRetreat',target,operation,round:2})).status,200);
 });
 await test('normal API permits tier 20 ships and fortresses while enforcing megastructure research gates',async()=>{
  identify('captain@example.com');let d=await (await api.GET()).json();assert.equal((await post(d.revision,{type:'megaBuild',target:0,key:'sunshell'})).status,400);
  const C=await import(pathToFileURL(join(temp,'ships.mjs')));const ids=['warship','fortress'].map(category=>C.hulls.findIndex(h=>h.tier===20&&h.category===category));
  assert.equal((await post(d.revision,{type:'buildShip',target:ids[0]})).status,400);
  d.state.tech.nav=d.state.tech.arms=4;d.state.rank=4;d.state.credits=d.state.alloy=1e8;d.state.paused=true;
  sql.prepare('UPDATE campaigns SET state=? WHERE user_id=?').run(JSON.stringify(d.state),key);
  for(const id of ids){const response=await post(d.revision,{type:'buildShip',target:id});assert.equal(response.status,200,(await response.clone().json()).error);d=await response.json();assert.ok(d.state.shipyard.some(x=>x.hull===id));assert.equal(d.state.sandbox,false);}
  assert.equal((await (await api.GET()).json()).state.shipyard.length,2);
 });
 await test('ordinary authenticated API unlocks and preserves megastructures after all requirements are met',async()=>{
  identify('captain@example.com');let d=await (await api.GET()).json();d.state.tech={nav:4,arms:4,industry:4,society:4,physics:4};d.state.rank=4;d.state.credits=d.state.alloy=d.state.science=1e8;for(const w of d.state.worlds.slice(0,3))w.owner=0;d.state.paused=true;sql.prepare('UPDATE campaigns SET state=? WHERE user_id=?').run(JSON.stringify(d.state),key);
  const response=await post(d.revision,{type:'megaBuild',key:'sunshell',target:0});assert.equal(response.status,200,(await response.clone().json()).error);d=await response.json();assert.equal(d.state.megastructures.length,1);assert.equal(d.state.sandbox,false);assert.equal((await (await api.GET()).json()).state.megastructures.length,1);
 });
 await test('API rejects forced monster hire, uncaptured mental control and hostile peace without changing the save',async()=>{
  identify('captain@example.com');let d=await (await api.GET()).json();
  // A normal galaxy may randomly replace the hive slot with pirates. Make this
  // hostile-contact fixture explicit instead of depending on that random roll.
  d.state.factions[4].race=4;d.state.factions[4].gov=7;d.state.diplomacy[4].relation=-100;d.state.diplomacy[4].treaty='war';
  sql.prepare('UPDATE campaigns SET state=? WHERE user_id=?').run(JSON.stringify(E.advance(d.state,Date.now())),key);d=await (await api.GET()).json();
  for(const action of [{type:'hireOfficer',target:8,bond:'controlled'},{type:'mindControl',target:8,bond:'controlled'},{type:'diplomacy',target:4,mode:'peace'}])assert.equal((await post(d.revision,action)).status,400);
  const after=await (await api.GET()).json();assert.equal(after.revision,d.revision);assert.deepEqual(after.state.officers,d.state.officers);
 });
 await test('sandbox API separates containment from recruitment and persists explicit mental-control success',async()=>{
  identify('captain@example.com','new-platform-user-id');const url='https://astral.example/api/game?mode=sandbox';let d=await (await api.GET(new Request(url))).json();
  const send=action=>api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:d.revision,action})}));
  let res=await send({type:'devCrew'});assert.equal(res.status,200,(await res.clone().json()).error);d=await res.json();assert.ok(d.state.captives.includes(56));assert.ok(!d.state.officers.some(o=>o.id===56));
  res=await send({type:'hireOfficer',target:56});assert.equal(res.status,400);
  res=await send({type:'mindControl',target:56});assert.equal(res.status,200);d=await res.json();assert.equal(d.state.officers.find(o=>o.id===56).bond,'controlled');
  assert.equal((await send({type:'mindControl',target:56})).status,400);const after=await (await api.GET(new Request(url))).json();assert.equal(after.revision,d.revision);assert.equal(after.state.officers.find(o=>o.id===56).bond,'controlled');
 });
 await test('API validates new race and government pairs, opponent range and sandbox powers atomically',async()=>{
  identify('captain@example.com','new-platform-user-id');let d=await (await api.GET()).json();
  for(const action of [{type:'emigrate',confirm:true,race:7,government:3,opponents:3},{type:'emigrate',confirm:true,race:6,government:0,opponents:3},{type:'emigrate',confirm:true,race:13,government:1,opponents:11}])assert.equal((await post(d.revision,action)).status,400);
  for(const action of [{type:'devPauseAI'},{type:'devControlFaction',target:0},{type:'devSeverHiveCore',target:5}])assert.equal((await post(d.revision,action)).status,403);
  assert.equal((await (await api.GET()).json()).revision,d.revision);
  let res=await post(d.revision,{type:'emigrate',confirm:true,race:13,government:1,opponents:10,admiral:27,name:'미르 검증'});assert.equal(res.status,200,(await res.clone().json()).error);d=await res.json();assert.equal(d.state.factions.length,10);assert.equal(d.state.race,13);assert.equal(d.state.admiral.portrait,27);
  res=await post(d.revision,{type:'renameNation',name:'변경한 국가'});assert.equal(res.status,200);d=await res.json();assert.equal(d.state.name,'변경한 국가');
 });
 await test('sandbox AI pause and control changes persist while the ordinary save stays independent',async()=>{
  identify('captain@example.com','new-platform-user-id');const player=await (await api.GET()).json(),url='https://astral.example/api/game?mode=sandbox';let d=await (await api.GET(new Request(url))).json();
  const send=action=>api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:d.revision,action})}));
  let res=await send({type:'devPauseAI'});assert.equal(res.status,200);d=await res.json();assert.equal(d.state.aiPaused,true);
  const expected=d.state.factions[1];res=await send({type:'devControlFaction',target:1});assert.equal(res.status,200,(await res.clone().json()).error);d=await res.json();assert.equal(d.state.race,expected.race);assert.equal(d.state.government,expected.gov);assert.equal(d.state.aiPaused,true);
  const saved=await (await api.GET(new Request(url))).json();assert.equal(saved.state.activeRealm,d.state.activeRealm);assert.equal(saved.state.aiPaused,true);const after=await (await api.GET()).json();assert.equal(after.state.name,player.state.name);assert.equal(after.state.race,13);
 });
 await test('simultaneous spending commands accept one revision and debit the save exactly once',async()=>{
  identify('concurrency@example.com','concurrency-user');let d=await (await api.GET()).json();
  d=await (await post(d.revision,{type:'start',race:0,government:0,name:'동시 저장 검증'})).json();
  const item=localItem(d.state),before=d.state.credits,unit=E.price(d.state,d.state.planet,item).ask;
  const responses=await Promise.all([post(d.revision,{type:'trade',key:String(item),amount:1,mode:'buy'}),post(d.revision,{type:'trade',key:String(item),amount:1,mode:'buy'})]);
  assert.deepEqual(responses.map(r=>r.status).sort(),[200,409]);
  const saved=await (await api.GET()).json();assert.equal(saved.revision,d.revision+1);assert.equal(saved.state.credits,before-unit);assert.equal(saved.state.cargo[item],d.state.cargo[item]+1);
 });
 await test('a polling catch-up and a simultaneous command cannot overwrite each other',async()=>{
  identify('concurrency@example.com','concurrency-user');const row=sql.prepare('SELECT state,revision FROM campaigns WHERE user_id=?').get('concurrency-user');
  const old=JSON.parse(row.state);old.lastAt=Date.now()-10050;old.paused=false;sql.prepare('UPDATE campaigns SET state=? WHERE user_id=?').run(JSON.stringify(old),'concurrency-user');
  const [load,command]=await Promise.all([api.GET(),post(row.revision,{type:'renameNation',name:'동시 명령 보존'})]);
  assert.equal(load.status,200);assert.equal(command.status,200);
  const saved=await (await api.GET()).json();assert.equal(saved.state.day,old.day+1);assert.equal(saved.state.credits,Math.round((old.credits+E.dailyYield(old).credits)*10)/10);
  assert.equal(saved.state.name,'동시 명령 보존');
 });
 await test('background progression does not invalidate the command version already displayed',async()=>{
  identify('concurrency@example.com','concurrency-user');const displayed=await (await api.GET()).json();
  const before=structuredClone(displayed.state);before.paused=false;before.lastAt=Date.now()-10050;before.lastPresence=Date.now()-6000;
  sql.prepare('UPDATE campaigns SET state=? WHERE user_id=?').run(JSON.stringify(before),'concurrency-user');
  const refreshed=await (await api.GET()).json();assert.equal(refreshed.state.day,before.day+1);assert.equal(refreshed.revision,displayed.revision);
  const response=await post(displayed.revision,{type:'renameNation',name:'자동 갱신 중 명령'});assert.equal(response.status,200);
  const saved=await response.json();assert.equal(saved.revision,displayed.revision+1);assert.equal(saved.state.name,'자동 갱신 중 명령');assert.equal(saved.state.day,before.day+1);
 });
 await test('same-millisecond multi-tab polls and spending preserve income and charge only once',async()=>{
  identify('concurrency@example.com','concurrency-user');const d=await (await api.GET()).json(),originalNow=Date.now,fixed=originalNow();
  try{
   Date.now=()=>fixed;
   const before=structuredClone(d.state);before.paused=false;before.lastAt=fixed-10050;before.lastPresence=fixed-6000;
   sql.prepare('UPDATE campaigns SET state=?,updated_at=? WHERE user_id=?').run(JSON.stringify(before),fixed,'concurrency-user');
   const progressed=E.advance(before,fixed),item=localItem(progressed),unit=E.price(progressed,progressed.planet,item).ask;
   const responses=await Promise.all([api.GET(),api.GET(),api.GET(),post(d.revision,{type:'trade',key:String(item),amount:1,mode:'buy'})]);
   assert.deepEqual(responses.map(r=>r.status),[200,200,200,200]);
   const saved=await (await api.GET()).json();assert.equal(saved.revision,d.revision+1);assert.equal(saved.state.day,before.day+1);
   assert.equal(saved.state.cargo[item],before.cargo[item]+1);assert.equal(saved.state.credits,progressed.credits-unit);assert.ok(saved.syncVersion>fixed);
   const again=await post(d.revision,{type:'trade',key:String(item),amount:1,mode:'buy'});assert.equal(again.status,409);
   const latest=await (await api.GET()).json();assert.equal(latest.state.credits,saved.state.credits);assert.equal(latest.state.cargo[item],saved.state.cargo[item]);
  }finally{Date.now=originalNow;}
 });
 await test('malformed and oversized requests leave the existing revision untouched',async()=>{
  identify('concurrency@example.com','concurrency-user');const d=await (await api.GET()).json();
  for(const [body,status] of [['{bad json',400],['x'.repeat(8193),413],[JSON.stringify({revision:d.revision,action:{type:'renameNation',name:'  '}}),400]]){
   const response=await api.POST(new Request('https://astral.example/api/game',{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body}));assert.equal(response.status,status);
  }
  assert.equal((await (await api.GET()).json()).revision,d.revision);
 });
 await test('API accepts Kingdom leader portraits and rejects crew-only or cross-race choices',async()=>{
  identify('kingdom-portraits@example.com','kingdom-portraits-user');let d=await (await api.GET()).json();
  for(const action of [{type:'start',race:0,government:0,admiral:36},{type:'start',race:8,government:9,admiral:39}])assert.equal((await post(d.revision,action)).status,400);
  const res=await post(d.revision,{type:'start',race:8,government:9,admiral:36});assert.equal(res.status,200,(await res.clone().json()).error);d=await res.json();assert.equal(d.state.admiral.portrait,36);assert.equal((await (await api.GET()).json()).state.admiral.name,'세라벨 제독');
  assert.equal((await post(d.revision,{type:'hireOfficer',target:28})).status,400);
 });
 await test('simultaneous paid lounge refreshes debit once and persist the server-selected list',async()=>{
  identify('paid-lounge@example.com','paid-lounge-user');let d=await (await api.GET()).json();d=await (await post(d.revision,{type:'start',race:0,government:0})).json();d=await (await post(d.revision,{type:'pause'})).json();
  const before=d.state.credits,action={type:'refreshOfficers',target:d.state.planet,amount:1,ids:[34,35,36,37]};const responses=await Promise.all([post(d.revision,action),post(d.revision,action)]);assert.deepEqual(responses.map(r=>r.status).sort(),[200,409]);
  const saved=await (await api.GET()).json();assert.equal(saved.state.credits,before-500);assert.equal(saved.revision,d.revision+1);assert.equal(saved.state.loungeVisits[d.state.planet].ids.length,4);assert.ok(saved.state.loungeVisits[d.state.planet].ids.every(id=>! [8,9,16,17].includes(id)));assert.ok(saved.state.loungeVisits[d.state.planet].expiresAt>saved.serverNow);
  const selected=saved.state.loungeVisits[d.state.planet].ids[0],hired=await post(saved.revision,{type:'hireOfficer',target:selected});assert.equal(hired.status,200);assert.ok((await hired.json()).state.officers.some(o=>o.id===selected));
 });

 await test('frontier API persists stock resets and equipment and rejects invalid tiers without debiting',async()=>{
  identify('frontier-api@example.com','frontier-api-user');let d=await (await api.GET()).json();d=await (await post(d.revision,{type:'start',race:0,government:0,admiral:96})).json();d=await (await post(d.revision,{type:'pause'})).json();
  const send=async action=>{const response=await post(d.revision,action);assert.equal(response.status,200,(await response.clone().json()).error);d=await response.json();};
  await send({type:'trade',key:String(localItem(d.state)),amount:2,mode:'buy'});const before=d.state.credits;await send({type:'refreshMarket'});assert.equal(d.state.credits,before-1200);assert.equal(d.state.markets[d.state.planet].quota.science,60);
  const revision=d.revision;assert.equal((await post(revision,{type:'buyModule',key:'shield',amount:11})).status,400);assert.equal((await (await api.GET()).json()).revision,revision);
  await send({type:'buyModule',key:'shield',amount:1});await send({type:'equipModule',target:1,key:'shield',amount:1});assert.equal(d.state.fleets[0].ships[0].modules.shield,1);const loaded=await (await api.GET()).json();assert.deepEqual(loaded.state.cargoLots,d.state.cargoLots);assert.equal(loaded.state.fleets[0].ships[0].modules.shield,1);
 });
 await test('destructive reset requires confirmation and does not erase the other authenticated save',async()=>{
  identify('frontier-api@example.com','frontier-api-user');let d=await (await api.GET()).json();assert.equal((await post(d.revision,{type:'resetProgress'})).status,400);
  const res=await post(d.revision,{type:'resetProgress',confirm:true});assert.equal(res.status,200);d=await res.json();assert.equal(d.state.started,true);assert.equal(d.state.fleets[0].ships[0].modules.shield,undefined);const resetLoaded=await (await api.GET()).json();assert.equal(resetLoaded.revision,d.revision,JSON.stringify(Object.keys(d.state).filter(k=>JSON.stringify(d.state[k])!==JSON.stringify(resetLoaded.state[k])).map(k=>({k,before:d.state[k],after:resetLoaded.state[k]}))));
  identify('paid-lounge@example.com','paid-lounge-user');const other=await (await api.GET()).json();assert.equal(other.state.started,true);assert.ok(other.state.officers.length>0);
 });
 await test('sandbox API respects selected count for a hidden player, rejects eleven and preserves the normal save',async()=>{
  identify('captain@example.com','new-platform-user-id');const normal=await (await api.GET()).json(),url='https://astral.example/api/game?mode=sandbox';const before=await (await api.GET(new Request(url))).json();
  const response=await api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:before.revision,action:{type:'emigrate',confirm:true,race:7,government:3,opponents:3,name:'히든 종족 검사'}})}));
  assert.equal(response.status,200,(await response.clone().json()).error);const result=await response.json();assert.equal(result.state.race,7);assert.equal(result.state.factions.length,3);assert.equal(new Set(result.state.factions.map(f=>f.race)).size,3);assert.ok(result.state.factions.every(f=>![7,9,10,11].includes(f.race)));
  const rejected=await api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:result.revision,action:{type:'emigrate',confirm:true,race:7,government:3,opponents:11}})}));assert.equal(rejected.status,400);
  const loaded=await (await api.GET(new Request(url))).json();assert.equal(loaded.state.factions.length,3);assert.equal(loaded.state.name,'히든 종족 검사');const ordinary=await (await api.GET()).json();assert.equal(ordinary.state.name,normal.state.name);assert.deepEqual(ordinary.state.factions,normal.state.factions);
 });
 await test('sandbox API persists orbital batteries and foreign leaders in its own save slot',async()=>{
  identify('captain@example.com','new-platform-user-id');const normal=await (await api.GET()).json(),url='https://astral.example/api/game?mode=sandbox';let result=await (await api.GET(new Request(url))).json();
  const submit=async action=>{const response=await api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:result.revision,action})}));assert.equal(response.status,200,(await response.clone().json()).error);result=await response.json();};
  const p=result.state.capital,leader=result.state.factions[0].leader;await submit({type:'upgradeBattery',target:p,key:'sonic'});await submit({type:'upgradeBattery',target:p,key:'sonic'});await submit({type:'switchBattery',target:p,key:'missile'});await submit({type:'recruitVassal',target:leader,key:'0'});
  const loaded=await (await api.GET(new Request(url))).json();assert.deepEqual(loaded.state.worlds[p].orbitalBattery,{weapon:'missile',level:2});assert.ok(loaded.state.officers.some(o=>o.id===leader));const ordinary=await (await api.GET()).json();assert.equal(ordinary.state.name,normal.state.name);assert.deepEqual(ordinary.state.worlds,normal.state.worlds);
 });
 await test('authenticated reroutes persist their current position, fuel and new destination without resetting the clock',async()=>{
  const realNow=Date.now;let clock=1_800_000_000_000;Date.now=()=>clock;
  try{
   identify('navigation-api@example.com','navigation-api-user');let d=await (await api.GET()).json();
   d=await (await post(d.revision,{type:'start',race:0,government:0})).json();
   const home=d.state.capital,target=d.state.galaxy.planets.filter(p=>p.system!==Math.floor(home/3)).map(p=>({id:p.id,route:E.travelPlan(d.state,p.id)})).filter(p=>p.route).sort((a,b)=>a.route.days-b.route.days)[0].id;d=await (await post(d.revision,{type:'travel',target})).json();const original=d;
   clock+=4250;const expected=E.positionOnJourney(d.state,.425),response=await post(d.revision,{type:'reroute',target:home});assert.equal(response.status,200);d=await response.json();
   assert.equal(d.revision,original.revision+1);assert.equal(d.state.lastAt,original.state.lastAt);assert.equal(d.state.journey.to,home);assert.deepEqual(d.state.journey.start,expected);assert.equal(d.state.fuel,Math.round((original.state.fuel-.43)*100)/100);
   const loaded=await (await api.GET()).json();assert.deepEqual(loaded.state.journey,d.state.journey);assert.equal(loaded.state.fuel,d.state.fuel);assert.equal(loaded.revision,d.revision);
   for(const target of [home,192])assert.equal((await post(d.revision,{type:'reroute',target})).status,400);
   assert.equal((await (await api.GET()).json()).revision,d.revision);
   clock=d.state.lastAt+(Math.round(d.state.journey.departDay+d.state.journey.days)-d.state.day)*10_000;
   assert.equal((await post(d.revision,{type:'reroute',target:2})).status,400);
   const arrived=await (await api.GET()).json();assert.equal(arrived.state.journey,null);assert.equal(arrived.state.planet,home);assert.equal(arrived.revision,d.revision);
  }finally{Date.now=realNow;}
 });
 await test('immediate battle results persist, reject stale targets and award rewards once under simultaneous requests',async()=>{
  const realNow=Date.now;Date.now=()=>1_800_000_000_000;
  try{
   identify('combat-api@example.com','combat-api-user');let d=await (await api.GET()).json();d=await (await post(d.revision,{type:'start',race:0,government:0})).json();
   const row=sql.prepare('SELECT user_id FROM campaigns WHERE json_extract(state,\'$.started\')=1 AND user_id=?').get('combat-api-user');assert.ok(row);
   d.state.hostiles.push({planet:d.state.planet,kind:0,hp:85});d.state=E.act(d.state,{type:'attack'},Date.now());d.state.combat.won=true;
   sql.prepare('UPDATE campaigns SET state=? WHERE user_id=?').run(JSON.stringify(d.state),row.user_id);const id=d.state.combat.id;
   assert.equal((await post(d.revision,{type:'finishCombat',target:id+1})).status,400);
   const results=await Promise.all([post(d.revision,{type:'finishCombat',target:id}),post(d.revision,{type:'finishCombat',target:id})]);assert.deepEqual(results.map(r=>r.status).sort(),[200,409]);
   const saved=await results.find(r=>r.status===200).json(),loaded=await (await api.GET()).json();assert.equal(saved.state.combat,null);assert.equal(saved.state.battle.id,id);assert.equal(saved.state.stats.defeated,d.state.stats.defeated+1);assert.equal(saved.state.day,d.state.day);assert.ok(saved.state.credits>d.state.credits);assert.deepEqual(loaded.state.battle,saved.state.battle);
   const repeat=await (await post(saved.revision,{type:'finishCombat',target:id})).json();assert.equal(repeat.state.credits,saved.state.credits);assert.equal(repeat.state.alloy,saved.state.alloy);assert.equal(repeat.state.hp,saved.state.hp);assert.equal(repeat.state.stats.defeated,saved.state.stats.defeated);
  }finally{Date.now=realNow;}
 });
 await test('actual sandbox API persists permission waits, overlord approval and the subsequent Hetebozan journey',async()=>{
  const realNow=Date.now;let clock=1_800_000_000_000;Date.now=()=>clock;
  try{
   identify('captain@example.com','new-platform-user-id');const url='https://astral.example/api/game?mode=sandbox';let result=await (await api.GET(new Request(url))).json();
   const submit=async action=>{const r=await api.POST(new Request(url,{method:'POST',headers:{origin:'https://astral.example','content-type':'application/json'},body:JSON.stringify({revision:result.revision,action})}));assert.equal(r.status,200,(await r.clone().json()).error);result=await r.json();};
   await submit({type:'emigrate',confirm:true,race:0,government:0,opponents:10});await submit({type:'devPauseAI'});
   const index=result.state.factions.findIndex(f=>f.race===1),id=result.state.factions[index].id,overlord=result.state.activeRealm;
   for(let n=0;n<8;n++)await submit({type:'coerce',target:index});
   await submit({type:'subjugate',target:index});await submit({type:'devControlFaction',target:index});await submit({type:'pause'});
   const from=result.state.planet,target=from+1,fuel=result.state.fuel;
   await submit({type:'travel',target});assert.equal(result.state.journey,null);assert.equal(result.state.planet,from);assert.equal(result.state.fuel,fuel);const permission=result.state.permissions.find(r=>r.subject===id);assert.equal(permission.status,'pending');
   result=await (await api.GET(new Request(url))).json();assert.equal(result.state.journey,null);assert.equal(result.state.permissions.find(r=>r.id===permission.id).status,'pending');
   await submit({type:'devControlFaction',target:result.state.factions.findIndex(f=>f.id===overlord)});await submit({type:'vassalPermission',target:permission.id,confirm:true});
   await submit({type:'devControlFaction',target:result.state.factions.findIndex(f=>f.id===id)});assert.equal(result.state.journey,null);
   await submit({type:'travel',target});assert.equal(result.state.paused,false);assert.equal(result.state.journey.to,target);assert.equal(result.state.planet,from);assert.ok(!result.state.permissions.some(r=>r.id===permission.id));
   const reload=await (await api.GET(new Request(url))).json();assert.deepEqual(reload.state.journey,result.state.journey);
   clock+=10_000;const arrived=await (await api.GET(new Request(url))).json();assert.equal(arrived.state.journey,null);assert.equal(arrived.state.planet,target);assert.equal(arrived.state.fleets[0].planet,target);assert.equal(arrived.state.fuel,fuel-1);assert.ok(arrived.state.sovereignty[id]);
  }finally{Date.now=realNow;}
 });
 console.log(`${passed} connection checks passed.`);
}finally{globalThis.fetch=originalFetch;delete globalThis.__testDatabase;delete globalThis.__testHeaders;sql.close();rmSync(temp,{recursive:true,force:true});}
