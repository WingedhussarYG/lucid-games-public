import {serviceCost as v28Cost,buildPrice as v28Build} from '../lib/nations.ts';
import {gameReady} from './language-fixture.mjs';
import assert from 'node:assert/strict';
import {legacyHull} from '../lib/ships.ts';
import {initial,schema,act,advanceVoyage,activeHull,maxHP,capacity,route} from '../lib/game.ts';
import {hulls,hullById,catalogTiers,catalogHulls} from '../lib/ships.ts';
import {windAt,windDuration,voyageMotion} from '../lib/wind.ts';
const T=1900000000000;
const rng=()=>.234;
assert.equal(catalogHulls({}).length,69);
assert.equal(hulls.length,74);
assert.equal(new Set(hulls.map(h=>h.id)).size,74);
assert.deepEqual(catalogTiers,Array.from({length:21},(_,i)=>i+1));
for(const category of ['east','west','special']){
 const list=catalogHulls({}).filter(h=>h.tier<=10&&h.category===category&&!h.id.startsWith('charter-')&&!h.id.startsWith('regional-')).sort((a,b)=>a.tier-b.tier);
 assert.deepEqual(list.map(h=>h.tier),category==='special'?[1,2,3,4,5,6,7,9,9,10]:catalogTiers.filter(t=>t<=10));
 list.slice(1).forEach((h,i)=>{assert.ok(h.price>=list[i].price);assert.ok(h.buildSeconds>=list[i].buildSeconds);});
}
// Server-clock construction: pay once, require no materials, cannot accelerate by port actions.
const h=hullById('west-fluyt');
let s=act({...gameReady(),xp:100000,gold:20000},{type:'build',hullId:h.id},rng,T);
assert.equal(s.gold,20000-v28Build(s,h.price));assert.equal(s.day,1);assert.equal(s.food,gameReady().food);assert.equal(s.water,gameReady().water);
assert.equal(s.constructions[0].readyAt,T+h.buildSeconds*1000);
assert.throws(()=>act(s,{type:'build',hullId:hulls[0].id},rng,T));
assert.throws(()=>act(s,{type:'launch'},rng,s.constructions[0].readyAt-1));assert.equal(act(s,{type:'launch'},rng,s.constructions[0].readyAt).ownedHulls[0],h.id);
assert.ok(act({...s,port:1},{type:'launch'},rng,s.constructions[0].readyAt).gold<s.gold,'remote delivery charges a fee');
assert.throws(()=>act({...gameReady(),gold:h.price-1},{type:'build',hullId:h.id},rng,T));
assert.throws(()=>act(gameReady(),{type:'build',hullId:'fake'},rng,T));
s=act(s,{type:'work'},rng,T+1);assert.equal(s.constructions[0].readyAt,T+h.buildSeconds*1000);
s=act(schema.parse(JSON.parse(JSON.stringify(s))),{type:'launch'},rng,T+900000);
assert.deepEqual(s.ownedHulls,[h.id]);assert.equal(s.constructions.length,0);
assert.throws(()=>act(s,{type:'launch'},rng,T+900000));assert.throws(()=>act({...s,gold:0},{type:'build',hullId:h.id},rng,T+900000));
const before=s; s=act({...s,hp:50},{type:'flagship',hullId:h.id},rng,T+900000);
assert.equal(activeHull(s).id,h.id);assert.equal(capacity(s),Math.floor((h.cargo+50)/2));assert.equal(s.hp,h.hp);
assert.equal(s.gold,before.gold);assert.deepEqual(s.crew,before.crew);
assert.throws(()=>act(s,{type:'flagship',hullId:'west-first-rate'},rng,T+900000));
assert.equal(act({...s,cargo:[50,0,0,0,0,0]},{type:'flagship',hullId:'legacy'},rng,T+900000).cargo[0],50);
const repaired=act(s,{type:'repair'},rng,T+900000);assert.equal(repaired.hp,maxHP(s));
const merchant=act({...s,gold:100000},{type:'trade',index:0,qty:capacity(s)},()=>.99,T+900000);assert.equal(merchant.cargo[0],capacity(s));
const slow=schema.parse({...gameReady(),fleets:undefined,activeFleet:undefined,ownedHulls:['east-atakebune'],flagship:'east-atakebune'});
const fast=schema.parse({...gameReady(),fleets:undefined,activeFleet:undefined,ownedHulls:['west-frigate'],flagship:'west-frigate'});
slow.fleets[0].ships=[slow.flagship];fast.fleets[0].ships=[fast.flagship];assert.ok(route(slow,3).days>route(fast,3).days);
const foe={hp:180,turn:1};
const weak=act({...gameReady(),battle:foe},{type:'combat',mode:'fire'},()=>0,T);
const strong=act({...slow,battle:foe},{type:'combat',mode:'fire'},()=>0,T);
assert.ok(strong.battle.hp<weak.battle.hp);
// Each wind changes physical progress. Reload and polling never reroll the schedule.
const samples=new Map();for(let seed=1;seed<100;seed++)samples.set(windAt(seed,0).name,seed);assert.equal(samples.size,3);
const motions=[...samples].map(([name,seed])=>[name,voyageMotion({startedAt:T,days:30,km:10000,windSeed:seed,baseSpeed:400},T+5000)]);
assert.ok(motions.find(([n])=>n==='순풍')[1].fraction>motions.find(([n])=>n==='측풍')[1].fraction);
assert.ok(motions.find(([n])=>n==='측풍')[1].fraction>motions.find(([n])=>n==='역풍')[1].fraction);
assert.ok(new Set(Array.from({length:40},(_,i)=>windDuration(10000,400,i+1))).size>1);
const windNames=new Set(Array.from({length:50},(_,d)=>windAt(321,d).name));assert.equal(windNames.size,3);
const sailingState={...gameReady(),knownPorts:[3],level:3,hp:legacyHull(3).hp,shipHP:{legacy:legacyHull(3).hp},shipCrew:{legacy:legacyHull(3).crew},food:12,water:12};
let departure=act(sailingState,{type:'sail',index:3},rng,T),v=departure.voyage;
assert.equal(v.days,windDuration(v.km,v.baseSpeed,v.windSeed));
assert.ok(v.days>=route(sailingState,3).minDays&&v.days<=route(sailingState,3).maxDays);
assert.equal(departure.port,0);assert.equal(advanceVoyage(departure,T+9999).food,departure.food);
assert.equal(advanceVoyage(departure,T+10000).food,departure.food-1);
let ticked=departure;for(let d=1;d<=v.days;d++)ticked=advanceVoyage(ticked,T+d*10000);
const offline=advanceVoyage(departure,T+900000);
assert.equal(offline.food,departure.food-v.days);assert.equal(offline.water,departure.water-v.days);assert.equal(offline.port,3);assert.equal(offline.voyage,null);
for(const key of ['day','food','water','port','hp','xp'])assert.equal(offline[key],ticked[key]);
// Passage of a real UTC day refills the new refusal counter; voyage state stays settled.
assert.deepEqual({...advanceVoyage(offline,T+90000000),automaticInvestments:offline.automaticInvestments,markets:offline.markets},{...offline,aiSurgeHour:Math.floor((T+90000000)/3600000),protectionResetAt:(Math.floor((T+90000000)/86400000)+1)*86400000});
let last=0;for(let ms=0;ms<=v.days*10000;ms+=100){const snapshot=advanceVoyage(departure,T+ms);const m=snapshot.voyage?voyageMotion(snapshot.voyage,T+ms):{fraction:1};assert.ok(m.fraction>=last&&m.fraction<=1);last=m.fraction;}
assert.equal(last,1);assert.deepEqual(voyageMotion(v,T+15500),voyageMotion(JSON.parse(JSON.stringify(v)),T+15500));
// Existing ship upgrades and an in-progress fixed-speed voyage survive the migration.
const old=gameReady();delete old.ownedHulls;delete old.flagship;delete old.construction;old.level=5;old.hp=160;old.gold=45678;old.crew=[1,2];
old.voyage={from:0,to:3,startedAt:T,days:12,processed:0,km:4000,points:[[0,0],[30,0]]};
const migrated=schema.parse(old);assert.equal(migrated.flagship,'legacy');assert.equal(maxHP(migrated),legacyHull(5).hp);assert.equal(capacity(migrated),legacyHull(5).cargo);assert.equal(migrated.gold,45678);assert.deepEqual(migrated.crew,[1,2]);
assert.equal(voyageMotion(migrated.voyage,T+60000).fraction,.5);assert.equal(advanceVoyage(migrated,T+120000).port,3);
console.log('PASS: 30 hulls, 10 extensible tiers, paid timed construction, port pickup, ownership and cargo gates, ship stats affect trade/combat/travel, wind animation and random schedules, exact daily rations, offline arrival, legacy continuity.');
