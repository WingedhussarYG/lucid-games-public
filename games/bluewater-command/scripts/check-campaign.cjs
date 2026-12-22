// World War campaign: data integrity, turn rules, restart/reset, saves and staff results.
// Run all parts: node scripts/check-campaign.cjs    One part: node scripts/check-campaign.cjs data|turns|saves|staff|hidden
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const {CATALOG}=require('../lib/catalog.server.ts'),{freshState,applyAction,advanceBattleJobs,settlePending,publicState}=require('../lib/state.ts');
const {createSim,step,neutralInput}=require('../lib/engine.ts'),{findMap}=require('../lib/naval.ts');
const D=require('../lib/campaign-data.ts'),S=require('../lib/campaign-ships.ts'),C=require('../lib/campaign.ts'),H=require('../lib/campaign-hidden.ts');
const only=process.argv[2],done={},copy=v=>JSON.parse(JSON.stringify(v));
const part=(name,run)=>{if(!only||only===name)done[name]=run()??true;};
const ROSTER={ww2:['GB','FR','DE','IT','SU','US','JP'],pacific:['US','JP','GB'],ww1:['GB','DE','FR','RU','IT','TR','US']};
const act=(s,action,extra={})=>applyAction(s,{action,...extra},CATALOG,false);
const slot=s=>C.campaignSlot(s),now=s=>({campaignId:slot(s).current.id,turn:slot(s).current.turn});
function sound(c){
 const s=D.scenarioDef(c.scenario),seen=new Set();
 for(const [z,v] of Object.entries(c.zones))assert.ok(v.control>=-100&&v.control<=100&&Number.isInteger(v.control),`${z} ${v.control}`);
 for(const f of c.fleets){assert.ok(s.zones.includes(f.zone)&&(C.zoneOpen(c,f.zone)||f.zone===s.nations.find(n=>n.id===f.nation).fleets[f.id.split('-')[1]-1]?.zone),`${f.id} sailed into a closed sea`);assert.ok(f.ships.length<=C.FLEET_LIMIT);for(const id of f.ships){assert.ok(!seen.has(id),`${id} in two fleets`);seen.add(id);assert.ok(c.ships[id]?.hp>0);assert.ok(!c.gone.includes(id));}}
 for(const n of Object.values(c.nations))assert.ok(n.points>=0&&n.points<=60&&Number.isFinite(n.points));
 // Saves are JSON: an absent optional field may be undefined, but nothing else may be lost.
 (function plain(v,at){
  if(v===null||v===undefined||typeof v==='string'||typeof v==='boolean')return;
  if(typeof v==='number')return assert.ok(Number.isFinite(v),`${at} is ${v}`);
  if(Array.isArray(v))return v.forEach((x,i)=>{assert.notEqual(x,undefined,`${at}[${i}]`);plain(x,`${at}[${i}]`);});
  assert.equal(Object.getPrototypeOf(v),Object.prototype,`${at} is not plain data`);
  for(const [k,x] of Object.entries(v))plain(x,`${at}.${k}`);
 })(c,'campaign');
}

part('data',()=>{
 for(const s of D.SCENARIOS){
  assert.deepEqual(s.nations.map(n=>n.id).sort(),[...ROSTER[s.id]].sort(),`${s.id} roster`);
  for(const z of s.zones){assert.ok(findMap(D.zoneDef(z).map));for(const l of D.zoneDef(z).links)assert.ok(D.zoneDef(l));}
  const seen=new Set([s.zones[0]]),queue=[s.zones[0]];while(queue.length){const a=queue.pop();for(const b of s.zones)if(!seen.has(b)&&(D.zoneDef(a).links.includes(b)||D.zoneDef(b).links.includes(a))){seen.add(b);queue.push(b);}}
  assert.equal(seen.size,s.zones.length,`${s.id} seas connect`);
  for(const l of s.lands)assert.ok(s.zones.includes(l.zone));
  for(const g of [...s.nations.filter(n=>n.playable).map(n=>n.goal),s.sideGoal.A,s.sideGoal.B]){assert.ok(g.lands||g.control||g.hold);for(const l of g.lands||[])assert.ok(s.lands.some(x=>x.id===l&&!x.core));for(const [z] of g.control||[])assert.ok(s.zones.includes(z));for(const z of g.hold?.zones||[])assert.ok(s.zones.includes(z));}
 }
 assert.equal(new Set(S.CAMPAIGN_SHIPS.map(x=>x.id)).size,S.CAMPAIGN_SHIPS.length);
 for(const x of S.CAMPAIGN_SHIPS){const b=S.battleShip(x.id,CATALOG);assert.ok(b.hp>0&&b.speed>0&&b.classId===x.classId,x.id);}
 return {scenarios:D.SCENARIOS.length,ships:S.CAMPAIGN_SHIPS.length};
});

part('turns',()=>{
 let games=0,slowest=0;const active={};
 for(const s of D.SCENARIOS)for(const n of s.nations.filter(n=>n.playable))for(let k=0;k<2;k++){
  const c=C.createCampaign(s.id,n.id,1+games%5,1000+games,0,`t${games}`);let attacked=0,turns=0;sound(c);
  while(c.phase!=='over'){
   const turn=c.turn,began=performance.now();C.staffTurn(c);C.suggestOrders(c);C.endOrders(c);
   if(c.phase==='clash'){attacked++;C.resolveRest(c);}
   slowest=Math.max(slowest,performance.now()-began);turns++;sound(c);
   assert.ok(c.phase==='over'||c.turn===turn+1,'exactly one turn passes');assert.ok(turns<=s.turns);
  }
  assert.ok(c.result&&['victory','defeat','draw'].includes(c.result.outcome));
  active[`${s.id}-${n.id}`]=Math.max(active[`${s.id}-${n.id}`]||0,attacked/turns);games++;
 }
 for(const [k,v] of Object.entries(active))assert.ok(v>=.25,`${k}: the player should see battles in at least a quarter of the turns (${v})`);
 assert.ok(slowest<1000,`a turn must settle within a second (${slowest})`);
 return {games,slowestTurnMs:Math.round(slowest)};
});

part('saves',()=>{
 let s=freshState(CATALOG);
 assert.throws(()=>act(s,'campaignStart',{scenario:'ww2',nation:'PL',difficulty:3}),/국가/);
 act(s,'campaignStart',{scenario:'pacific',nation:'US',difficulty:3});const first=slot(s).current.id;
 assert.throws(()=>act(s,'campaignStart',{scenario:'ww1',nation:'GB',difficulty:3}),/초기화/);
 s=copy(s);const old=now(s);act(s,'campaignEndOrders',old);
 for(let i=0;i<8&&slot(s).current.phase!=='clash';i++)act(s,'campaignEndOrders',now(s));
 assert.equal(slot(s).current.phase,'clash');
 if(slot(s).current.turn!==old.turn)assert.throws(()=>act(s,'campaignEndOrders',old),/진행/);
 const c=slot(s).current,x=c.clashes.find(C.commandable);act(s,'campaignEngage',{...now(s),clashId:x.id});
 assert.equal(s.active.mode,'campaign');assert.equal(slot(s).current.phase,'battle');
 assert.throws(()=>act(s,'campaignEndOrders',now(s)));
 // The enemy fleet is never sent whole: only sightings are.
 const view=publicState(s,CATALOG,false,null,0).campaign;assert.ok(view.fleets.every(f=>C.sideOf(view,f.nation)==='A')&&!('rng' in view));
 // A withdrawal is settled once and moves the campaign on by one turn.
 s=copy(s);const config=s.active,sim=createSim(config),orders=[{...neutralInput(),t:0,autopilot:true,autoMask:31},{...neutralInput(),t:30,autopilot:true,autoMask:31,retreat:true}];let at=0;
 while(!sim.result){while(at+1<orders.length&&orders[at+1].t<=sim.tick)at++;step(sim,orders[at]);}
 const turn=slot(s).current.turn,money=copy(s.progress);
 // The server refuses a record that claims more play than the clock allows.
 assert.throws(()=>act(s,'finish',{battleId:config.id,events:orders,ticks:sim.tick}),/완료되지/);
 s.active.startedAt-=sim.tick*100;act(s,'finish',{battleId:config.id,events:orders,ticks:sim.tick});
 for(let i=0;i<300&&slot(s).current.phase==='battle';i++){advanceBattleJobs(s);settlePending(s);s=copy(s);}
 assert.equal(slot(s).current.turn,turn+1,'one battle, one turn');assert.equal(slot(s).current.battles,1);assert.equal(s.active,null);
 assert.equal(C.settleCampaignBattle(slot(s).current,config.id,first,'victory',[]),false,'a repeated result is ignored');
 // Reset during a battle: only the campaign goes; progress and ships stay.
 for(let i=0;i<8&&slot(s).current.phase!=='clash';i++)act(s,'campaignEndOrders',now(s));
 act(s,'campaignEngage',{...now(s),clashId:slot(s).current.clashes.find(C.commandable).id});
 const kept=copy(s.progress);assert.throws(()=>act(s,'campaignRestart',{campaignId:'other'}),/새로고침/);
 act(s,'campaignRestart',{campaignId:first,difficulty:5});
 const again=slot(s).current;assert.notEqual(again.id,first);assert.deepEqual([again.scenario,again.nation,again.difficulty,again.turn,again.phase],['pacific','US',5,1,'orders']);
 assert.equal(s.active,null);assert.equal(s.battleJobs?.length||0,0);assert.deepEqual(copy(s.progress),kept);assert.equal(slot(s).records[0].outcome,'abandoned');
 // A finished campaign can be replayed as the same nation, or left to choose another.
 while(slot(s).current.phase!=='over'){act(s,slot(s).current.phase==='clash'?'campaignResolve':'campaignEndOrders',now(s));}
 const result=slot(s).current.result.outcome,over=slot(s).current.id;assert.throws(()=>act(s,'campaignEndOrders',now(s)),/끝난/);
 act(s,'campaignRestart',{campaignId:over});assert.equal(slot(s).current.turn,1);assert.equal(slot(s).records[0].outcome,result);
 act(s,'campaignAbandon',{campaignId:slot(s).current.id});assert.equal(slot(s).current,null);
 act(s,'campaignStart',{scenario:'ww1',nation:'DE',difficulty:2});assert.equal(slot(s).current.nation,'DE');
 // Player and developer modes hold separate campaigns; an old save without campaigns opens.
 s.sandbox=true;assert.equal(slot(s).current,null);s.sandbox=false;assert.equal(slot(s).current.nation,'DE');
 const legacy=freshState(CATALOG);delete legacy.campaigns;assert.equal(publicState(legacy,CATALOG,false,null,0).campaign,null);
 return {records:slot(s).records.length};
});

part('staff',()=>{
 // Battles fought by the full engine and not used to fit the staff formula.
 const rows=JSON.parse(fs.readFileSync(path.join(__dirname,'fixtures/campaign-battles.json')));let right=0,sum=0,won=0;
 const power=side=>side.reduce((n,[k,t,hp])=>n+C.STRENGTH[k]*(1+(t-1)*.075)**C.EXP.tier*hp**C.EXP.hp,0);
 for(const [a,b,win] of rows){const p=1/(1+(power(b)/power(a))**C.EXP.odds);right+=Number((p>.5)===!!win);sum+=p;won+=win;}
 const accuracy=right/rows.length,gap=Math.abs(sum-won)/rows.length;
 assert.ok(accuracy>=.8,`accuracy ${accuracy}`);assert.ok(gap<=.1,`win rate gap ${gap}`);
 return {battles:rows.length,accuracy:+accuracy.toFixed(3),winRateGap:+gap.toFixed(3)};
});

part('hidden',()=>{
 // Hidden navies must not appear, yet stay complete enough to be switched on again.
 let kept=0;assert.deepEqual(H.ENABLED_HIDDEN,{});
 for(const [id,list] of Object.entries(H.HIDDEN_NATIONS)){const s=D.scenarioDef(id);
  for(const n of list){kept++;assert.ok(!s.nations.some(x=>x.id===n.id));s.nations.push(n);
   try{if(n.playable){const c=C.createCampaign(id,n.id,3,7,0,'h');while(c.phase!=='over'){C.staffTurn(c);C.suggestOrders(c);C.endOrders(c);if(c.phase==='clash')C.resolveRest(c);sound(c);}}
    else{const c=C.createCampaign(id,s.nations[0].id,3,7,0,'h');assert.ok(c.nations[n.id]);for(let i=0;i<4&&c.phase!=='over';i++){C.endOrders(c);if(c.phase==='clash')C.resolveRest(c);sound(c);}}
   }finally{s.nations.pop();}}}
 return {kept};
});
assert.ok(Object.keys(done).length,'unknown part');
console.log(JSON.stringify({passed:true,...done},null,1));
