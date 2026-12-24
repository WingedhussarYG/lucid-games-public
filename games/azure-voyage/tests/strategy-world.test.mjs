import test from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,act,advanceVoyage} from '../lib/game.ts';
import {gameReady} from './language-fixture.mjs';
import {createGrandStrategy,advanceGrandStrategy,beginStrategyWar,endStrategyWar,recordStrategyAssault,recordStrategyNavalVictory,relationFor} from '../lib/grand-strategy.ts';
import {grandStrategySchema,STRATEGY_MONTH_MS} from '../lib/grand-strategy-state.ts';
import {strategyEntryRestriction,strategyHostile,recordStrategyTrade} from '../lib/grand-strategy-effects.ts';
import {worldTrade,settleWars,settleProposals} from '../lib/strategy-world.ts';
import {warMissionOffers,routeDanger} from '../lib/strategy-missions.ts';
import {propose} from '../lib/strategy-wars.ts';
import {entryRestriction} from '../lib/nations.ts';
import {isProtectedAssaultPort} from '../lib/world.ts';
const now=1900000000000,spain='스페인',ottoman='오스만',france='프랑스';
function world(role='merchant',seed=71,nation=spain){
 const s=gameReady(initial());s.seed=seed;const g=s.grandStrategy=createGrandStrategy(s,now);
 g.commission={nation,role,port:null};return {s,g};
}
const run=(s,months)=>{for(let i=0;i<months;i++)advanceGrandStrategy(s,now,1);};
const target=(g,owner)=>Object.values(g.territories).find(t=>t.owner===owner&&!isProtectedAssaultPort(t.port)).port;
const nation=(g,id)=>g.nations.find(n=>n.id===id);
const command=(s,strategy)=>act(s,{type:'strategy',strategy},()=>.9,now);

test('national war, alliances and peace never change personal reputation',()=>{
 for(const intensity of ['calm','normal','stormy']){
  const {s,g}=world('merchant',5);g.intensity=intensity;s.reputations={'오스만':4200,'프랑스':-1500};
  const before=JSON.stringify(s.reputations);beginStrategyWar(g,spain,ottoman,target(g,ottoman));run(s,60);
  assert.equal(JSON.stringify(s.reputations),before);
 }
});
test('good personal reputation keeps an enemy nation open and its fleets peaceful',()=>{
 const {s,g}=world(),port=target(g,ottoman);beginStrategyWar(g,spain,ottoman,port);
 assert.match(entryRestriction(s,port),/전쟁/);assert.equal(strategyHostile(s,ottoman),true);
 s.reputations[ottoman]=999;assert.match(entryRestriction(s,port),/전쟁/);
 s.reputations[ottoman]=1000;assert.equal(entryRestriction(s,port),'');assert.equal(strategyHostile(s,ottoman),false);
 const own=target(g,spain);g.territories[own].blockade=ottoman;assert.equal(strategyEntryRestriction(s,own),'');
 s.reputations[ottoman]=0;assert.match(strategyEntryRestriction(s,own),/봉쇄/);
});
test('a personal coastal raid leaves relations between the nations alone',()=>{
 const {s,g}=world(),port=target(g,ottoman),r=relationFor(g,spain,ottoman).value;recordStrategyAssault(s,port,true);
 assert.equal(relationFor(g,spain,ottoman).value,r);
});
test('allies of an attacked nation join or refuse, and refusal costs the friendship',()=>{
 let joined=0,refused=0;
 for(let seed=1;seed<=40;seed++){
  const {g}=world('merchant',seed),r=relationFor(g,ottoman,france);r.treaty='alliance';r.value=80;
  beginStrategyWar(g,spain,ottoman,target(g,ottoman));
  const help=g.wars.find(w=>w.a===france&&w.b===spain);
  if(help){joined++;assert.equal(help.joined,g.wars[0].id);assert.ok(r.value>80);}
  else{refused++;assert.equal(r.value,50);}
  assert.equal(g.wars.length,help?2:1);
  // The helper stops when the war it joined is over.
  endStrategyWar(g,g.wars[0],spain,'white');assert.equal(g.wars.length,0);
 }
 assert.ok(joined>10&&refused>3,`${joined} joined, ${refused} refused`);
});
test('a war of the player nation ends by itself unless the player rules',()=>{
 for(const role of ['merchant','minister']){
  const {s,g}=world(role);beginStrategyWar(g,spain,ottoman,target(g,ottoman));const id=g.wars[0].id;run(s,60);
  assert.equal(g.wars.some(w=>w.id===id),false,role);
 }
 const {s,g}=world('sovereign');beginStrategyWar(g,spain,ottoman,target(g,ottoman));const id=g.wars[0].id;run(s,60);
 assert.equal(g.wars.some(w=>w.id===id),true);
});
test('a court peace takes one occupied port at most and leaves small nations standing',()=>{
 const owned=(g,id)=>Object.values(g.territories).filter(t=>t.owner===id).length;
 const conquer=(count)=>{for(let seed=1;seed<60;seed++){
  const {g}=world('merchant',seed,france);const ports=Object.values(g.territories).filter(t=>t.owner===ottoman&&!isProtectedAssaultPort(t.port));
  for(const t of Object.values(g.territories).filter(t=>t.owner===ottoman).slice(count))if(!ports.slice(0,2).includes(t))t.owner=france;
  beginStrategyWar(g,spain,ottoman,ports[0].port);const w=g.wars[0];
  for(const t of ports.slice(0,2)){t.owner=ottoman;t.controller=spain;}
  g.month=20;w.score=100;w.wearyA=w.wearyB=90;const before=owned(g,ottoman);nation(g,spain).army=nation(g,spain).navy=90;
  settleWars(g);if(!g.wars.length)return before-owned(g,ottoman);
 }};
 assert.equal(conquer(20),1);assert.equal(conquer(0),0);
});
test('decades of world politics stay valid, bounded, deterministic and spare the protected cities',()=>{
 for(const [seed,intensity] of [[3,'normal'],[11,'stormy'],[23,'stormy']]){
  const {s,g}=world('merchant',seed);g.intensity=intensity;const safe=Object.values(g.territories).filter(t=>isProtectedAssaultPort(t.port)).map(t=>[t.port,t.owner]);
  const copy=structuredClone(s);let wars=0,pacts=0,most=0;
  for(let i=0;i<120;i++){run(s,1);most=Math.max(most,g.wars.length);const fresh=g.events.filter(e=>e.month===g.month);wars+=fresh.filter(e=>e.kind==='war').length;pacts+=fresh.filter(e=>e.kind==='alliance'||e.kind==='trade').length;}
  run(copy,120);assert.deepEqual(copy.grandStrategy,g);
  assert.ok(wars>=6&&pacts>=10,`${intensity}: ${wars} wars, ${pacts} treaties`);assert.ok(most<=8);
  assert.equal(grandStrategySchema.safeParse(g).success,true);
  for(const [port,owner] of safe)assert.equal(g.territories[port].owner,owner);
  assert.ok(g.nations.filter(n=>n.active&&n.treasury<20000).length<=4,'courts stay solvent');
 }
});
test('courts sign nothing with pirates and allies share a region or an enemy',()=>{
 for(const seed of [11,222,3333]){
  const {s,g}=world('merchant',seed);g.intensity='stormy';
  for(let i=0;i<120;i++){const known=new Set(g.relations.filter(r=>r.treaty==='alliance'||r.treaty==='trade').map(r=>r.a+r.b));run(s,1);
   assert.ok(!g.relations.some(r=>(r.a==='해적'||r.b==='해적')&&['alliance','trade'].includes(r.treaty)&&!known.has(r.a+r.b)));
   assert.ok(!g.events.some(e=>e.kind==='cession'&&e.a==='해적'));}
 }
});
test('the intensity setting changes how often wars start',()=>{
 const wars=level=>{let count=0;for(const seed of [2,9,17]){const {s,g}=world('merchant',seed);g.intensity=level;for(let i=0;i<60;i++){run(s,1);count+=g.events.filter(e=>e.month===g.month&&e.kind==='war').length;}}return count;};
 const [calm,normal,stormy]=['calm','normal','stormy'].map(wars);assert.ok(calm<normal&&normal<=stormy,`${calm} ${normal} ${stormy}`);
 const {s}=world();assert.equal(command(s,{kind:'intensity',level:'calm'}).grandStrategy.intensity,'calm');assert.throws(()=>command(s,{kind:'intensity',level:'chaos'}));
});
test('offers wait for a minister and the court answers for lower offices',()=>{
 let {s,g}=world('minister');relationFor(g,spain,ottoman).value=50;propose(g,ottoman,spain,'trade');
 const id=g.proposals[0].id,low=structuredClone(s);low.grandStrategy.commission.role='merchant';
 assert.throws(()=>command(low,{kind:'proposal',proposal:id,accept:true}),/권한/);settleProposals(low.grandStrategy);
 assert.equal(low.grandStrategy.proposals.length,0);assert.equal(relationFor(low.grandStrategy,spain,ottoman).treaty,'trade');
 const treasury=nation(g,spain).treasury,yes=command(s,{kind:'proposal',proposal:id,accept:true});
 assert.equal(relationFor(yes.grandStrategy,spain,ottoman).treaty,'trade');assert.equal(nation(yes.grandStrategy,spain).treasury,treasury);
 assert.throws(()=>command(yes,{kind:'proposal',proposal:id,accept:true}),/끝난/);
 const no=command(s,{kind:'proposal',proposal:id,accept:false});assert.equal(relationFor(no.grandStrategy,spain,ottoman).treaty,'none');
 // Silence is a refusal once the date passes.
 g.month=g.proposals[0].expires;settleProposals(g);assert.equal(g.proposals.length,0);assert.equal(relationFor(g,spain,ottoman).treaty,'none');
});
test('a call to arms asks the minister, who can bring the nation in or stay out',()=>{
 const {s,g}=world('minister'),r=relationFor(g,spain,ottoman);r.treaty='alliance';r.value=80;
 beginStrategyWar(g,france,ottoman,target(g,ottoman));assert.equal(g.wars.length,1);assert.equal(g.proposals[0].kind,'join');
 const id=g.proposals[0].id,yes=command(s,{kind:'proposal',proposal:id,accept:true}).grandStrategy;
 assert.ok(yes.wars.some(w=>w.a===spain&&w.b===france&&w.joined));
 const no=command(s,{kind:'proposal',proposal:id,accept:false}).grandStrategy;assert.equal(no.wars.length,1);assert.equal(relationFor(no,spain,ottoman).value,50);
});
test('treaty partners move real supplies, and war or a blockade stops them',()=>{
 const {g}=world();const a=g.territories[target(g,spain)],b=g.territories[target(g,ottoman)];
 for(const t of Object.values(g.territories))t.supply=60;a.supply=90;b.supply=20;
 relationFor(g,spain,ottoman).treaty='trade';worldTrade(g);
 assert.deepEqual(g.flows,[{from:a.port,to:b.port,qty:8}]);assert.equal(a.supply,82);assert.equal(b.supply,28);
 b.blockade=france;worldTrade(g);assert.ok(g.flows.every(f=>f.to!==b.port));b.blockade=null;
 g.wars.push({id:'x',a:spain,b:ottoman,started:0,score:0,target:null});worldTrade(g);assert.deepEqual(g.flows,[]);
});
test('wartime missions follow real wars, ignore local round trips and pay once',()=>{
 let {s,g}=world();assert.deepEqual(warMissionOffers(s,g),[]);beginStrategyWar(g,ottoman,spain,target(g,spain));
 const port=target(g,spain);s.visited.push(port);g.territories[port].supply=20;g.territories[port].blockade=ottoman;
 assert.deepEqual(warMissionOffers(s,g).map(o=>o.kind).sort(),['escort','runner','supply']);
 const runner=warMissionOffers(s,g).find(o=>o.kind==='runner');assert.equal(runner.port,port);assert.match(strategyEntryRestriction(s,port),/봉쇄/);
 s=command(s,{kind:'warMission',work:'accept',mission:runner.id});g=s.grandStrategy;assert.equal(strategyEntryRestriction(s,port),'');
 assert.throws(()=>command(s,{kind:'warMission',work:'accept',mission:runner.id}),/바뀌/);
 recordStrategyTrade(s,port,20,false,0);recordStrategyTrade(s,port,20,true,0);assert.equal(g.warMissions[0].progress,0,'goods bought in the port do not count');
 assert.throws(()=>command(s,{kind:'warMission',work:'claim',mission:runner.id}),/목표/);
 recordStrategyTrade(s,port,25,true,0);assert.equal(g.warMissions[0].progress,20);
 const gold=s.gold,treasury=nation(g,spain).treasury;s=command(s,{kind:'warMission',work:'claim',mission:runner.id});
 assert.equal(s.gold,gold+70000);assert.equal(nation(s.grandStrategy,spain).treasury,treasury-70000);
 assert.throws(()=>command(s,{kind:'warMission',work:'claim',mission:runner.id}),/수령/);
 const escort=warMissionOffers(s,s.grandStrategy).find(o=>o.kind==='escort');s=command(s,{kind:'warMission',work:'accept',mission:escort.id});
 recordStrategyNavalVictory(s,france);assert.equal(s.grandStrategy.warMissions.at(-1).progress,0);recordStrategyNavalVictory(s,ottoman);assert.equal(s.grandStrategy.warMissions.at(-1).progress,1);
});
test('founding a company names the dangers of its route',()=>{
 const {g}=world(),from=target(g,spain),to=target(g,ottoman);relationFor(g,spain,ottoman).value=-50;
 assert.deepEqual(routeDanger(g,from,to),{blockade:[],war:[],tense:[ottoman]});
 beginStrategyWar(g,france,ottoman,to);g.territories[to].blockade=france;const d=routeDanger(g,from,to);assert.deepEqual(d.war,[ottoman]);assert.deepEqual(d.blockade,[to]);
});
test('saves from before this version load unchanged and continue; own news reaches the log',()=>{
 const {s,g}=world();for(const key of ['intensity','proposals','warMissions','flows'])assert.equal(key in g,false);
 g.month=40;g.wars=[{id:'war-30-old',a:'프랑스',b:'잉글랜드',started:30,score:20,target:target(g,'잉글랜드')}];g.events=[{month:40,text:'프랑스 · 잉글랜드 전쟁 발발.'}];
 const loaded=schema.parse(JSON.parse(JSON.stringify(s)));assert.deepEqual(loaded.grandStrategy,g);
 loaded.grandStrategy.lastAt=now;const later=advanceVoyage(loaded,now+3*STRATEGY_MONTH_MS);assert.equal(later.grandStrategy.month,43);assert.deepEqual(schema.parse(later),later);
 const own=world();relationFor(own.g,spain,ottoman).value=50;beginStrategyWar(own.g,france,ottoman,target(own.g,ottoman));own.s.log=[];
 own.g.events=[];let i=0;while(!own.s.log.length&&i++<200)run(own.s,1);assert.match(own.s.log[0],/일 · .*스페인/);
});
test('a donation moves personal money into the own treasury once, for any office, and changes nothing else',()=>{
 for(const role of ['merchant','minister','sovereign']){
  const {s,g}=world(role);s.gold=250000;s.reputations={'스페인':300,'오스만':-20};const before=structuredClone(s),held=nation(g,spain).treasury;
  const after=command(s,{kind:'donate',amount:200000});
  assert.equal(after.gold,50000);assert.equal(nation(after.grandStrategy,spain).treasury,held+200000);
  assert.deepEqual(after.reputations,before.reputations);assert.equal(after.royalMerit,before.royalMerit);assert.equal(after.fame,before.fame);
  assert.deepEqual(after.grandStrategy.nations.filter(n=>n.id!==spain),before.grandStrategy.nations.filter(n=>n.id!==spain));
  assert.deepEqual(after.grandStrategy.commission,before.grandStrategy.commission);assert.deepEqual(schema.parse(JSON.parse(JSON.stringify(after))),after);
  assert.throws(()=>command(after,{kind:'donate',amount:50001}),/잔액/);
 }
 const {s,g}=world();s.gold=9e9;for(const amount of [0,-5,1.5,1e9+1,NaN,'100'])assert.throws(()=>command(s,{kind:'donate',amount}),/수치/);
 nation(g,spain).treasury=9e12-10;assert.throws(()=>command(s,{kind:'donate',amount:11}),/헌납/);
});
