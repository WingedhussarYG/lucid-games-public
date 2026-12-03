import test from 'node:test';
import assert from 'node:assert/strict';
import {act,initial,schema,advanceVoyage} from '../lib/game.ts';
import {activePorts,ports,portId,isProtectedAssaultPort,protectedAssaultReason} from '../lib/world.ts';
import {invasionReason,invasionQuote,invasionTargetReason,startSiege,refreshOccupations} from '../lib/occupations.ts';
import {createGrandStrategy,advanceGrandStrategy,beginStrategyWar,endStrategyWar,recordStrategyAssault,relationFor} from '../lib/grand-strategy.ts';
import {grandStrategyAction} from '../lib/grand-strategy-actions.ts';
import {activeFleet,vessel} from '../lib/fleets.ts';
import {minimumCrew} from '../lib/ships.ts';
import {citySize} from '../lib/port-culture.ts';
import {gameReady} from './language-fixture.mjs';

const now=1900000000000;
const capitals=['런던','세비야','리스본','베네치아','나소','암스테르담','마르세유','이스탄불','한양','베이징','에도'].map(portId);
const london=portId('런던'),plymouth=portId('플리머스');
function setup(strategy=false,sandbox=false){
 const s=gameReady(initial());
 s.sandbox=sandbox;s.nationality='중국';s.knownPorts=activePorts.map(p=>p.id);
 s.port=plymouth;activeFleet(s).port=s.port;
 for(const id of activeFleet(s).ships)s.shipCrew[id]=minimumCrew(vessel(s,id));
 if(strategy){s.grandStrategy=createGrandStrategy(s,now);s.grandStrategy.paused=true;s.grandStrategy.commission.role='admiral';}
 return s;
}
function occupation(port){
 return {port,nation:'중국',originalNation:'잉글랜드',capturedAt:now-3600000,expiresAt:now+3600000,lastDividendDay:-1,nextRebellionAt:now+3600000,rebellionAt:now-5};
}
test('the eleven capitals and their old merged IDs are protected in both modes and account types',()=>{
 assert.deepEqual(activePorts.filter(p=>isProtectedAssaultPort(p.id)).map(p=>p.id).sort((a,b)=>a-b),[...capitals].sort((a,b)=>a-b));
 const merged=ports.filter(p=>p.retired&&capitals.includes(p.redirect));
 assert.ok(merged.length>=5);
 for(const strategy of [false,true])for(const sandbox of [false,true]){
  const s=setup(strategy,sandbox);
  for(const port of [...capitals,...merged.map(p=>p.id)]){
   s.occupations=[occupation(port)];
   assert.equal(invasionReason(s,port,now),protectedAssaultReason);
   assert.throws(()=>startSiege(s,port,true,()=>assert.fail('no combat roll'),now),{message:protectedAssaultReason});
   assert.equal(s.siege,null);
  }
  for(const port of capitals){
   const quote=invasionQuote(s,port,true,now);
   assert.equal(quote.blocked,protectedAssaultReason);assert.equal(quote.chance,0);assert.equal(quote.odds.chance,0);
   assert.throws(()=>act(s,{type:'attackPort',index:port},()=>0,now),{message:protectedAssaultReason});
   assert.throws(()=>act(s,{type:'coastApproach',index:port},()=>0,now),{message:protectedAssaultReason});
  }
  assert.equal(invasionReason(s,plymouth,now),'');
  const otherHub=portId('상트페테르부르크');
  assert.equal(citySize(ports[otherHub]),3);assert.equal(isProtectedAssaultPort(otherHub),false);
  if(strategy)assert.equal(invasionTargetReason(s,otherHub,now),'');
 }
});
test('manual war, blockade, raid, occupation and forced cession cannot target capitals or spend funds',()=>{
 const s=setup(true),g=s.grandStrategy;
 for(const port of capitals){
  const t=g.territories[port],actor=t.owner==='중국'?'잉글랜드':'중국';
  g.commission.nation=actor;g.commission.role='sovereign';
  const before=structuredClone(g),gold=s.gold;
  assert.throws(()=>grandStrategyAction(s,{kind:'war',port},now),{message:protectedAssaultReason});
  assert.throws(()=>grandStrategyAction(s,{kind:'blockade',port,enabled:true},now),{message:protectedAssaultReason});
  assert.equal(recordStrategyAssault(s,port,true),0);assert.equal(recordStrategyAssault(s,port,false),0);
  assert.deepEqual(g,before);assert.equal(s.gold,gold);
  const w={a:actor,b:t.owner,id:'legacy',score:100,target:port,started:0};
  g.wars=[w];t.controller=actor;
  assert.throws(()=>grandStrategyAction(s,{kind:'peace',war:w.id,terms:'cession',port},now),{message:protectedAssaultReason});
  assert.equal(t.owner,before.territories[port].owner);
  g.wars.length=0;t.controller=null;
 }
 g.commission={nation:'중국',role:'sovereign',port:null};
 beginStrategyWar(g,'중국','잉글랜드',plymouth);
 grandStrategyAction(s,{kind:'blockade',port:plymouth,enabled:true},now);
 assert.equal(g.territories[plymouth].blockade,'중국');
 assert.ok(recordStrategyAssault(s,plymouth,true)>0);assert.equal(g.territories[plymouth].controller,'중국');
 g.wars[0].score=80;endStrategyWar(g,g.wars[0],'중국','cession',plymouth);
 assert.equal(g.territories[plymouth].owner,'중국');
});
test('loading a live or overdue legacy capital assault releases the fleet without damage, loot or occupation',()=>{
 for(const elapsed of [5,50000]){
  const s=setup(true);startSiege(s,plymouth,false,()=>0,now);
  s.siege.port=london;s.siege.chance=1;s.occupations=[occupation(london),occupation(plymouth)];
  s.occupationCooldowns[london]=now+360000;s.occupationCooldowns[plymouth]=now+360000;
  const before={gold:s.gold,hp:structuredClone(s.shipHP),crew:structuredClone(s.shipCrew),owner:s.grandStrategy.territories[london].owner};
  const loaded=schema.parse(JSON.parse(JSON.stringify(s)));
  refreshOccupations(loaded,now+elapsed);
  assert.equal(loaded.siege,null);assert.equal(loaded.lastSiege,null);assert.equal(loaded.gold,before.gold);
  assert.deepEqual(loaded.shipHP,before.hp);assert.deepEqual(loaded.shipCrew,before.crew);
  assert.equal(loaded.grandStrategy.territories[london].owner,before.owner);assert.equal(loaded.grandStrategy.territories[london].controller,null);
  assert.deepEqual(loaded.occupations.map(o=>o.port),[plymouth]);assert.equal(loaded.occupationCooldowns[london],undefined);assert.equal(loaded.occupationCooldowns[plymouth],now+360000);
  const log=[...loaded.log];refreshOccupations(loaded,now+elapsed+1);assert.deepEqual(loaded.log,log);
 }
});
test('an old coastal approach becomes a normal voyage; hostile docking rules and redirection still apply',()=>{
 let s=setup(true);
 s.protectionEnabled=true;
 s=act(s,{type:'sail',index:london},()=>.99,now);
 const route=s.voyage;assert.ok(route);
 assert.throws(()=>act(s,{type:'redirect',mode:'coast',index:portId('암스테르담')},()=>.99,now+100),{message:protectedAssaultReason});
 route.coastalApproach=true;route.pausedAt=now;
 const stats=setup(true);startSiege(stats,plymouth,false,()=>0,now);s.siege={...stats.siege,port:london};
 const result=advanceVoyage(s,now+200);
 assert.ok(result.voyage);assert.equal(result.voyage.coastalApproach,false);
 assert.equal(result.voyage.pausedAt,undefined);assert.equal(result.voyage.startedAt,route.startedAt+200);
 assert.equal(result.siege,null);assert.equal(result.voyage.to,london);
 result.voyage.arrivalBlocked=true;
 const hostile=structuredClone(result);beginStrategyWar(hostile.grandStrategy,'중국','잉글랜드',plymouth);
 assert.equal(advanceVoyage(hostile,now+201).voyage.arrivalBlocked,true);
 const docked=advanceVoyage(result,now+201);assert.equal(docked.voyage,null);assert.equal(docked.port,london);
});
test('paused and active legacy wars preserve national conflict and clear military actions against capitals',()=>{
 for(const otherTerritory of [true,false]){
  const s=setup(true),g=s.grandStrategy,owner=g.territories[london].owner;
  beginStrategyWar(g,'중국',owner,plymouth);
  g.wars[0].target=london;g.wars[0].score=45;g.territories[london].blockade='중국';g.territories[london].controller='중국';
  if(!otherTerritory)for(const t of Object.values(g.territories))if(t.port!==london&&t.owner===owner)t.owner='프랑스';
  const before=g.territories[london].garrison;advanceGrandStrategy(s,now);
  const w=g.wars[0];assert.equal(g.territories[london].blockade,null);assert.equal(g.territories[london].controller,null);
  if(otherTerritory){assert.equal(g.territories[w.target].owner,owner);assert.equal(isProtectedAssaultPort(w.target),false);}else assert.equal(w.target,null);
  advanceGrandStrategy(s,now,1);assert.equal(g.wars[0].id,w.id);assert.equal(g.territories[london].garrison,before);assert.equal(g.territories[london].owner,owner);
  assert.equal(g.territories[london].controller,null);assert.equal(g.territories[london].blockade,null);assert.ok(schema.safeParse(s).success);
 }
});
test('quarterly AI may attack an ordinary port but cannot select a capital as its war objective',()=>{
 const s=setup(true),g=s.grandStrategy;
 g.seed=1;
 for(const n of g.nations)n.active=n.id==='베네치아'||n.id==='스페인';
 const rel=relationFor(g,'베네치아','스페인');rel.value=-100;
 advanceGrandStrategy(s,now,3);
 assert.ok(g.wars.length);assert.ok(g.wars.every(w=>w.target!==null&&!isProtectedAssaultPort(w.target)));
 for(const port of capitals){assert.equal(g.territories[port].controller,null);assert.equal(g.territories[port].blockade,null);}
});
