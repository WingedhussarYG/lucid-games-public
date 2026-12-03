import assert from 'node:assert/strict';
import {CATALOG,catalogFor} from '../lib/catalog.server';
import {freshState,current,newBattle,applyAction,publicState,settlePending,advanceBattleJobs,type GameState} from '../lib/state';
import {createSim,step,replay,neutralInput,MAX_TICKS,type Input,type BattleConfig} from '../lib/engine';

// A controlled encounter isolates recovery from incoming weapon damage.
function repairFixture(){const s=createSim(newBattle(freshState(CATALOG),CATALOG,'channel',3,3023,'repair'));s.units.forEach(u=>u.cooldowns.fill(999999));return s;}
const full=repairFixture();step(full,{...neutralInput(),autoMask:0,ability:1});assert.equal(full.units[0].repairs,3);assert.equal(full.units[0].repair,0);
const repair=repairFixture(),u=repair.units[0];u.hp=u.ship.hp*.4;u.burn=8;u.burnOwner=10;
step(repair,{...neutralInput(),autoMask:0,ability:1});const damaged=u.hp;assert.equal(u.repairs,2);assert.equal(u.repair,10);assert.equal(u.burn,0);
for(let i=0;i<30;i++)step(repair,{...neutralInput(),autoMask:0,ability:1});assert.equal(u.repairs,2,'holding/repeating repair during recovery must not spend another charge');assert.ok(u.hp>damaged);assert.ok(u.repair<8&&u.repair>6);
for(let i=0;i<72;i++)step(repair,{...neutralInput(),autoMask:0});assert.ok(u.repair<=0);assert.ok(Math.abs((u.hp-damaged)/u.ship.hp-.19)<.0021,'10-second recovery heals about 19% max HP');
const capped=repairFixture();capped.units[0].hp-=10;step(capped,{...neutralInput(),autoMask:0,ability:1});for(let i=0;i<110;i++)step(capped,{...neutralInput(),autoMask:0});assert.equal(capped.units[0].hp,capped.units[0].ship.hp,'repair cannot exceed max HP');
const exhausted=repairFixture();exhausted.units[0].repairs=0;exhausted.units[0].hp=5000;step(exhausted,{...neutralInput(),autoMask:0,ability:1});assert.equal(exhausted.units[0].hp,5000);assert.equal(exhausted.units[0].repair,0);

// Use a real, unmodified 10v10 battle record to verify server acceptance and deterministic completion.
const startState=freshState(CATALOG);startState.progress.historical.selected='historical-SS-1';
const event:Input={...neutralInput(),autoMask:0,autopilot:true,t:0};let config:BattleConfig|undefined,deathTick=0;
for(let seed=1;seed<=8;seed++){const c=newBattle(startState,CATALOG,'channel',5,seed,`recovery-${seed}`);const s=createSim(c);while(!s.result&&s.units[0].hp>0)step(s,event);if(s.units[0].hp<=0&&!s.result){config=c;deathTick=s.tick;break;}}
assert.ok(config,'fixture requires a flagship sinking before the battle ends');
const realNow=Date.now;let clock=realNow();Date.now=()=>clock;
try{
 config.startedAt=clock-MAX_TICKS*100;
 let state=freshState(CATALOG);state.active=config;const startDollars=current(state).dollars;
 applyAction(state,{action:'returnToPort',battleId:config!.id,ticks:1,events:[event]},CATALOG,false);advanceBattleJobs(state);assert.equal(state.battleJobs![0].kind,'checkpoint');assert.ok(state.battleNotice?.includes('격침'));state.battleJobs=[];
 assert.throws(()=>applyAction(state,{action:'returnToPort',battleId:config!.id,ticks:deathTick,events:[{...event,x:Infinity}]},CATALOG,false));
 const action={action:'returnToPort',battleId:config.id,ticks:deathTick,events:[event]};
 applyAction(state,action,CATALOG,false);while(state.battleJobs?.some(j=>j.kind!=='checkpoint'))advanceBattleJobs(state);assert.equal(state.active,null);assert.equal(state.pending?.length,1);assert.equal(current(state).dollars,startDollars,'returning is not an immediate reward');assert.equal(state.history.length,0);
 const pending=state.pending![0],completed=replay(config,[event],MAX_TICKS);assert.equal(pending.report.result,completed.result);assert.equal(pending.readyAt,clock+(completed.tick-deathTick)*100);
 const client=publicState(state,CATALOG,false,'player',1);assert.deepEqual(Object.keys(client.pending[0]).sort(),['era','id','map','readyAt','ship']);assert.ok(!JSON.stringify(client.pending).includes('xp'),'do not reveal future outcome/reward');assert.equal(client.isDeveloper,false);assert.equal(client.catalog.filter(s=>s.era==='modern'&&s.tier===20).length,5);
 applyAction(state,action,CATALOG,false);assert.equal(state.pending!.length,1,'return retry must not queue twice');assert.equal(settlePending(state,pending.readyAt-1).length,0);
 // Persist/reconnect, change era, and launch a new battle while the old reward is pending.
 state=JSON.parse(JSON.stringify(state)) as GameState;applyAction(state,{action:'era',era:'modern'},CATALOG,false);applyAction(state,{action:'start',mapId:'lofoten',difficulty:2},CATALOG,false);const newBattleId=state.active!.id;
 clock=pending.readyAt;const settled=settlePending(state);assert.equal(settled.length,1);assert.equal(state.progress.historical.dollars,startDollars+pending.report.dollars);assert.equal(state.progress.historical.xp,pending.report.xp);assert.equal(state.progress.modern.dollars,startDollars,'reward stays in original era');assert.equal(state.active?.id,newBattleId,'settlement must not replace current battle');assert.equal(state.pending!.length,0);assert.equal(state.history.length,1);
 assert.equal(settlePending(state).length,0);assert.equal(applyAction(state,action,CATALOG,false)?.id,config.id);assert.equal(state.progress.historical.dollars,startDollars+pending.report.dollars,'no duplicate settlement');assert.equal(state.active?.id,newBattleId);
 const dev=freshState(CATALOG);dev.sandbox=true;dev.active={...config,id:'sandbox-return',sandbox:true};applyAction(dev,{...action,battleId:'sandbox-return'},CATALOG,true);while(dev.battleJobs?.length)advanceBattleJobs(dev);applyAction(dev,{action:'sandbox',enabled:false},CATALOG,true);assert.equal(publicState(dev,CATALOG,true,'developer',0).pending.length,0);settlePending(dev,Infinity);assert.equal(dev.progress.historical.xp,0,'sandbox rewards cannot affect ordinary progression');assert.ok(dev.devProgress.historical.xp>400000);
 // Existing accounts without the optional queue stay readable.
 const old=freshState(CATALOG);delete old.pending;assert.deepEqual(settlePending(old),[]);assert.deepEqual(publicState(old,catalogFor(false),false,'ordinary',0).pending,[]);
 console.log(JSON.stringify({passed:true,repair:'full-HP guard, activation, healing, fire suppression, repeat guard, max-HP cap, exhaustion',settlement:'real-record death verification, future result, safe projection, duplicate protection, persisted reconnect, era isolation, active-battle preservation, sandbox isolation, old saves',fixture:{seed:config.seed,deathTick,finalTick:completed.tick,result:completed.result}},null,2));
}finally{Date.now=realNow;}
