import {gameReady} from './language-fixture.mjs';
import assert from 'node:assert/strict';
import {initial,schema,act,advanceVoyage,capacity,sailingSpeed,shipCrew} from '../lib/game.ts';
import {activeFleet,fleetPower,expeditionQuote,hullHP,vessel,allShipIds} from '../lib/fleets.ts';
import {enemies,enemyPower,victoryChance,isRealtimeBattle} from '../lib/naval-combat.ts';
import {hulls,hullById} from '../lib/ships.ts';
const T=1900000000000,rng=()=>.2;
function build(s,design='west-caravel',now=T){s=act(s,{type:'build',hullId:design},rng,now);return act(s,{type:'launch'},rng,s.constructions[0].readyAt);}
// An existing 31-vessel collection retains every vessel and officer, split into legal fleets.
const old={...gameReady(),ownedHulls:hulls.filter(h=>h.tier<=10&&!h.id.startsWith('charter-')&&!h.id.startsWith('regional-')).map(h=>h.id),flagship:'west-first-rate',hp:333,crew:[0,2],crewPosts:{0:'west-first-rate',2:'east-panokseon'},gold:123456};for(const k of ['fleets','activeFleet','shipHP','shipPorts','lastBattle'])delete old[k];
const migrated=schema.parse(old);assert.equal(migrated.fleets.length,4);assert.equal(migrated.fleets.flatMap(f=>f.ships).length,31);assert.equal(activeFleet(migrated).flagship,'west-first-rate');assert.equal(migrated.hp,333);assert.equal(migrated.gold,123456);assert.deepEqual(migrated.crewPosts,old.crewPosts);assert.ok(migrated.fleets.every(f=>f.ships.length<=10));assert.deepEqual(schema.parse(migrated),migrated);
// Five fleets / ten vessels are enforced by the server and save validation.
let s={...gameReady(),gold:1000000};for(let i=0;i<4;i++)s=act(s,{type:'createFleet'},rng,T);assert.equal(s.fleets.length,5);assert.throws(()=>act(s,{type:'createFleet'},rng,T));
for(let i=0;i<11;i++)s=build(s,'west-caravel',T+i*100000);assert.equal(activeFleet(s).ships.length,10);assert.equal(s.ownedHulls.length,11);assert.equal(new Set(allShipIds(s)).size,12);assert.ok(hullById('west-caravel~11'));
assert.throws(()=>act(s,{type:'assignShip',hullId:'west-caravel~10',fleetId:s.activeFleet},rng,T));
s=act(s,{type:'assignShip',hullId:'west-caravel~10',fleetId:'fleet-2'},rng,T);assert.equal(s.fleets[1].ships.length,1);assert.equal(capacity(s),Math.floor((50+9*hullById('west-caravel').cargo)/10));
assert.throws(()=>act(s,{type:'assignShip',hullId:'legacy',fleetId:'fleet-2'},rng,T));
const duplicate=structuredClone(s);duplicate.fleets[1].ships.push('legacy');assert.equal(schema.safeParse(duplicate).success,false);
const oversized=structuredClone(s);oversized.fleets[0].ships.push('west-caravel~11');assert.equal(schema.safeParse(oversized).success,false);
const sixty={...s,ownedHulls:Array.from({length:50},(_,i)=>i?'west-caravel~'+(i+1):'west-caravel')};assert.equal(schema.safeParse(sixty).success,false);
// Integrity belongs to a ship and is not restored by changing flagships/fleets.
s.hp=50;s.shipHP.legacy=50;s=act(s,{type:'flagship',hullId:'west-caravel'},rng,T);assert.equal(s.hp,hullById('west-caravel').hp);s=act(s,{type:'flagship',hullId:'legacy'},rng,T);assert.equal(s.hp,50);
// Dispatch freezes composition, quotes costs once and pays exactly once after the server deadline.
const f=s.fleets[1],q=expeditionQuote(s,f,'mediterranean'),gold=s.gold;s=act(s,{type:'dispatch',fleetId:f.id,region:'mediterranean'},rng,T);const ready=f.id&&s.fleets[1].dispatch.readyAt;assert.equal(s.gold,gold-q.fee);assert.equal(ready,T+q.seconds*1000);assert.equal(s.food,gameReady().food);assert.equal(s.water,gameReady().water);
assert.throws(()=>act(s,{type:'dispatch',fleetId:s.activeFleet,region:'asia'},rng,T));assert.throws(()=>act(s,{type:'dispatch',fleetId:f.id,region:'asia'},rng,T));assert.throws(()=>act(s,{type:'assignShip',hullId:f.ships[0],fleetId:'reserve'},rng,T));assert.throws(()=>act(s,{type:'activateFleet',fleetId:f.id},rng,T));assert.throws(()=>act(s,{type:'claimDispatch',fleetId:f.id},rng,ready-1));
const offline=schema.parse(JSON.parse(JSON.stringify(s)));assert.equal(offline.fleets[1].dispatch.readyAt,ready);s=act(offline,{type:'claimDispatch',fleetId:f.id},rng,ready);assert.equal(s.gold,gold-q.fee+q.gold);assert.equal(s.fleets[1].dispatch,null);assert.throws(()=>act(s,{type:'claimDispatch',fleetId:f.id},rng,ready));
// A dispatched officer cannot be moved; idle additional fleets have no port.
s.crew=[0];s.crewPosts={0:f.ships[0]};s=act(s,{type:'dispatch',fleetId:f.id,region:'asia'},rng,T);assert.throws(()=>act(s,{type:'assignSailor',index:0,hullId:'legacy'},rng,T));assert.equal(s.fleets[1].port,null);
const voyage=act(s,{type:'sail',index:1},rng,T),v=voyage.voyage;const remote=act(voyage,{type:'claimDispatch',fleetId:f.id},rng,s.fleets[1].dispatch.readyAt);assert.equal(remote.fleets[1].dispatch,null);assert.equal(remote.fleets[1].port,null);
// Nearby powers are close contests; extreme advantages never guarantee a win.
assert.equal(victoryChance(100,100),.5);assert.ok(Math.abs(victoryChance(100,80)-1/(1+.8**1.2))<1e-12);assert.ok(Math.abs(victoryChance(80,100)-(1-1/(1+.8**1.2)))<1e-12);assert.ok(victoryChance(100000,1)<1);assert.ok(victoryChance(1,100000)>0);let last=0;for(let p=1;p<=1000;p++){const chance=victoryChance(p,100);assert.ok(chance>=last);assert.ok(Math.abs(chance+victoryChance(100,p)-1)<1e-10);last=chance;}
// New combats are real-time, deterministic on reload and settled once at the deadline.
let battle=act(gameReady(),{type:'hunt',index:0},()=>.1,T);assert.ok(isRealtimeBattle(battle.battle));const b=battle.battle;assert.equal(b.endsAt,T+24000);assert.equal(battle.gold,8000);assert.equal(advanceVoyage(battle,T+23999).wins,0);assert.throws(()=>act(battle,{type:'work'},rng,T+1000));assert.throws(()=>act(battle,{type:'combat',mode:'fire'},rng,T+1000));assert.throws(()=>act(battle,{type:'combat',mode:'broadside'},rng,T+2999));
battle=act(battle,{type:'combat',mode:'broadside'},rng,T+3000);assert.ok(battle.battle.playerPower>b.playerPower);assert.ok(battle.battle.chance>b.chance);assert.equal(battle.battle.roll,b.roll);assert.throws(()=>act(battle,{type:'combat',mode:'broadside'},rng,T+6000));
const replay=schema.parse(JSON.parse(JSON.stringify(battle)));assert.deepEqual(replay.battle,battle.battle);const won=advanceVoyage(replay,T+24000);assert.equal(won.battle,null);assert.equal(won.wins,1);assert.equal(won.gold,8000+enemies[0].reward);assert.equal(won.lastBattle.outcome,'win');assert.ok(won.hp<100);for(const key of ['gold','xp','wins','hp','lastBattle'])assert.deepEqual(advanceVoyage(won,T+999999)[key],won[key]);
const loss=advanceVoyage(act(gameReady(),{type:'hunt',index:0},()=>.99,T),T+24000);assert.equal(loss.lastBattle.outcome,'loss');assert.equal(loss.wins,0);assert.ok(loss.gold<8000);assert.equal(loss.ownedHulls.length,0);assert.ok(loss.hp>0);
const retreat=act(act(gameReady(),{type:'hunt',index:0},rng,T),{type:'combat',mode:'escape'},rng,T+5000);assert.equal(retreat.lastBattle.outcome,'retreat');assert.equal(retreat.gold,8000);assert.equal(retreat.wins,0);
// Legacy turn-based fights can be finished without deleting the old save.
const legacy=act({...gameReady(),battle:{hp:10,turn:3}},{type:'combat',mode:'fire'},()=>0,T);assert.equal(legacy.battle,null);assert.equal(legacy.wins,1);
console.log('PASS: 5×10 fleet limits, repeated ship designs, legacy migration, per-ship integrity, dispatch locks/deadlines/exactly-once rewards, officer isolation, bounded close-contest odds, live orders, persistent combat, victory/loss/retreat and legacy battles.');
