const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const {CATALOG}=require('../lib/catalog.server.ts');
const {freshState,newBattle,applyAction,advanceBattleJobs,settlePending,publicState,recoverInterruptedBattle}=require('../lib/state.ts');
const {createSim,replay,step,neutralInput,MAX_TICKS,visible}=require('../lib/engine.ts');
const {resumeBattle}=require('../lib/battle-replay.ts');
const {reserved}=require('../lib/operations.ts');
const {readGameResponse}=require('../lib/game-response.ts');
const now=Date.now;let clock=now();Date.now=()=>clock;
const events=[{...neutralInput(),t:0,autopilot:true,autoMask:31},{...neutralInput(),t:120,autopilot:true,autoMask:31,focus:2,ability:1},{...neutralInput(),t:121,autopilot:true,autoMask:31,focus:2}];
let calls=0,maxMs=0;
function drain(state,until=()=>!state.battleJobs?.length){for(let n=0;!until()&&n<200;n++){const begin=performance.now();advanceBattleJobs(state);maxMs=Math.max(maxMs,performance.now()-begin);calls++;state=Object.assign(state,JSON.parse(JSON.stringify(state)));}assert.ok(until(),'durable replay must finish bounded batches');return state;}
function fixture(id){const c=newBattle(freshState(CATALOG),CATALOG,'channel',3,19,id);c.startedAt=clock-MAX_TICKS*100;c.allyCount=2;c.ships=[{...c.ships[0],hp:1},c.ships[2],{...c.ships[10],damage:4000},c.ships[12]];return c;}
(async()=>{try{
 const c=fixture('durable'),sim=createSim(c);let at=0;
 while(!sim.result&&sim.units[0].hp>0){while(at+1<events.length&&events[at+1].t<=sim.tick)at++;step(sim,{...events[at],ability:events[at].t===sim.tick?events[at].ability:0});}
 assert.ok(sim.units[0].hp<=0&&!sim.result,'flagship dies while allies remain');
 const death=sim.tick,log=events.filter(e=>e.t<death),expected=replay(c,log,MAX_TICKS);
 const state=freshState(CATALOG);state.active=c;
 const prefix=log.filter(e=>e.t<100);
 applyAction(state,{action:'checkpoint',battleId:c.id,ticks:100,events:prefix},CATALOG,false);drain(state,()=>state.battleJobs[0].snapshot?.tick===100);
 const resumed=resumeBattle(c,publicState(state,CATALOG,false,null,0).activeReplay);
 assert.deepEqual(JSON.parse(JSON.stringify(resumed.sim)),JSON.parse(JSON.stringify(replay(c,prefix,100))),'resume preserves deterministic state');
 const originalId=state.active.id;applyAction(state,{action:'resume'},CATALOG,false);assert.equal(state.active.id,originalId);
 assert.throws(()=>applyAction(state,{action:'checkpoint',battleId:c.id,ticks:101,events:[{...prefix[0],throttle:1}]},CATALOG,false),/기록/);
 const a={action:'returnToPort',battleId:c.id,ticks:death,events:log};applyAction(state,a,CATALOG,false);
 const view=publicState(state,CATALOG,false,null,0);assert.equal(view.pending[0].processing,true);assert.ok(!JSON.stringify(view.pending).includes('damage'));
 drain(state);assert.equal(state.active,null);assert.equal(state.pending.length,1);
 const p=state.pending[0];assert.equal(p.report.result,expected.result);assert.equal(p.report.damage,Math.round(expected.units[0].damage));assert.equal(p.readyAt,clock+(expected.tick-death)*100);
 assert.ok(reserved(state).ships.has(c.ships[0].id));assert.equal(state.progress.historical.dollars,60000);
 applyAction(state,a,CATALOG,false);assert.equal(state.pending.length,1);
 state.era='modern';state.active=fixture('new-operation');
 assert.equal(settlePending(state,p.readyAt-1).length,0);clock=p.readyAt;assert.equal(settlePending(state).length,1);
 assert.equal(state.active.id,'new-operation');assert.equal(state.progress.modern.dollars,60000);assert.equal(state.progress.historical.dollars,60000+p.report.dollars);
 applyAction(state,a,CATALOG,false);settlePending(state,Infinity);assert.equal(state.history.length,1);
 const invalid=freshState(CATALOG);invalid.active=fixture('alive');applyAction(invalid,{...a,battleId:'alive',ticks:1,events:[events[0]]},CATALOG,false);advanceBattleJobs(invalid);assert.equal(invalid.active.id,'alive');assert.equal(invalid.battleJobs[0].kind,'checkpoint');assert.equal(invalid.pending.length,0);
 const end=freshState(CATALOG);end.active={...c,id:'finish',startedAt:clock-MAX_TICKS*100};applyAction(end,{action:'finish',battleId:'finish',ticks:expected.tick,events:log},CATALOG,false);drain(end);settlePending(end);assert.equal(end.history.length,1);
 const dev=freshState(CATALOG);dev.sandbox=true;dev.active={...c,id:'sandbox',sandbox:true,startedAt:clock-MAX_TICKS*100};applyAction(dev,{...a,battleId:'sandbox'},CATALOG,true);drain(dev);dev.sandbox=false;assert.equal(publicState(dev,CATALOG,true,null,0).pending.length,0);settlePending(dev,Infinity);assert.equal(dev.progress.historical.xp,0);assert.ok(dev.devProgress.historical.xp>400000);
 const crashed=freshState(CATALOG);crashed.active={...c,id:'old',startedAt:clock-400000};delete crashed.active.commandVersion;assert.equal(recoverInterruptedBattle(crashed),true);assert.equal(recoverInterruptedBattle(crashed),false);drain(crashed);settlePending(crashed,Infinity);assert.equal(crashed.history[0].id,'old');assert.ok(crashed.battleNotice.includes('수동'));
 const disconnect=freshState(CATALOG);disconnect.active={...c,id:'disconnect',startedAt:clock-MAX_TICKS*100};applyAction(disconnect,{...a,action:'checkpoint',battleId:'disconnect'},CATALOG,false);drain(disconnect);assert.equal(disconnect.active,null);settlePending(disconnect,Infinity);assert.equal(disconnect.history.length,1,'death checkpoint settles even without an explicit return/finish request');
 // Isolated, visible priority target: selecting another enemy cancels old hold
 // state; autoMask=0 still fires the chosen weapon during autopilot.
 const f=createSim(fixture('focus'));f.map={...f.map,islands:[]};f.units.forEach((u,i)=>{u.x=i<2?300:700;u.y=400+i*70;u.hp=u.ship.hp;u.cooldowns.fill(0);});f.units[0].hp=10000;
 let input={...neutralInput(),autopilot:true,autoMask:0,focus:3};step(f,input);assert.equal(f.units[0].target,3);assert.ok(f.shots.some(p=>p.owner===0));
 input.focus=2;step(f,input);assert.equal(f.units[0].commandFocus,2);assert.equal(f.units[0].nav.contact.id,2);
 f.units[2].x=2200;f.units[2].y=1450;f.sightTick=-1;assert.equal(visible(f,f.units[2]),false);const remembered={...f.units[0].nav.contact};step(f,input);assert.equal(f.units[0].target,2);assert.deepEqual(f.units[0].nav.contact,remembered);assert.notEqual(f.units[0].nav.contact.x,f.units[2].x,'hidden current coordinates must not leak into pursuit');
 f.units[2].hp=0;step(f,input);assert.equal(f.units[0].commandFocus,-1);assert.equal(f.units[0].target,3);
 const legacyConfig=fixture('legacy');delete legacyConfig.commandVersion;const old=createSim(legacyConfig);old.map={...old.map,islands:[]};old.units.forEach((u,i)=>{u.x=i<2?300:650;u.y=400+i*70;u.cooldowns.fill(0);});step(old,{...neutralInput(),autopilot:true,autoMask:0,focus:2});assert.equal(old.shots.some(p=>p.owner===0),false,'old battle replay retains its weapon semantics');
 await assert.rejects(()=>readGameResponse(new Response('<html>Worker exceeded CPU time limit.</html>',{status:503})),/서버 응답/);
 await assert.rejects(()=>readGameResponse(new Response('{"error":"retry"}',{status:409})),/retry/);
 assert.ok(maxMs<5000,'one checkpoint cannot approach the 30-second Worker CPU ceiling');
 console.log(JSON.stringify({passed:true,deathTick:death,finalTick:expected.tick,batches:calls,maxBatchMs:Math.round(maxMs),checks:['bounded durable replay and JSON roundtrip','unchanged inputs and resume identity','early port and disconnected death checkpoint','exactly once delayed rewards, era and sandbox isolation','old failed battle recovery','manual focus, auto attack, fog-of-war and legacy semantics','non-JSON infrastructure errors']},null,2));
}finally{Date.now=now;}})().catch(e=>{console.error(e);process.exitCode=1;});
