import {goods,marketGoods} from '../lib/commodities.ts';
import {gameReady} from './language-fixture.mjs';
import assert from 'node:assert/strict';
import {initial,schema,act,tavernOffers,route,advanceVoyage} from '../lib/game.ts';
import {ports,activePorts,portId,admirals,sailors} from '../lib/world.ts';
assert.equal(ports.length,314);assert.equal(new Set(ports.map(p=>p.name)).size,314);
for(const p of ports){assert.ok(Math.abs(p.lat)<=90&&Math.abs(p.lon)<=180);assert.equal(p.goods.length,goods.length);}
for(const c of sailors)for(const p of c.ports)assert.ok(ports[portId(p)].hub);
const old=initial();for(const k of ['admiral','seed','bank','tools','reported','blessing','starterSelectionPending'])delete old[k];old.crew=[0,1,2];old.port=11;old.gold=12345;const migrated=schema.parse(old);assert.equal(migrated.gold,12345);assert.equal(migrated.port,11);assert.deepEqual(migrated.crew,[0,1,2]);assert.equal(migrated.admiral,null);
for(let i=0;i<admirals.length;i++){const s=act(initial(),{type:'admiral',index:i});assert.equal(s.admiral,i);assert.equal(s.port,admirals[i].start);assert.equal(s.gold,8000);assert.throws(()=>act(s,{type:'admiral',index:0}));}
let existing=act(migrated,{type:'admiral',index:2});assert.equal(existing.port,11);assert.equal(existing.gold,12345);
let s={...initial(),seed:4343,gold:1000000};let found=false;const schedules=[];for(let hour=0;hour<15;hour++){const now=1900000800000+hour*3600000,offers=tavernOffers(s,now);schedules.push(offers.join(','));assert.deepEqual(offers,tavernOffers(structuredClone(s),now));assert.deepEqual(offers,tavernOffers({...s,day:s.day+5},now+1000));if(offers.length){let hired=act(gameReady(s),{type:'recruit',index:offers[0]},()=>.5,now);assert.ok(hired.crew.includes(offers[0]));assert.ok(!tavernOffers(hired,now).includes(offers[0]));assert.throws(()=>act(hired,{type:'recruit',index:offers[0]},()=>.5,now));found=true;}}assert.ok(found);assert.ok(new Set(schedules).size>1);
s={...gameReady(),port:portId('파루')};assert.deepEqual(tavernOffers(s),[]);assert.throws(()=>act(s,{type:'recruit',index:0}));assert.equal(act(s,{type:'bank',qty:100,mode:'deposit'}).bank,100);
s=gameReady();s=act(s,{type:'bank',qty:1000,mode:'deposit'});assert.equal(s.gold,7000);assert.equal(s.bank,1000);s=act(s,{type:'bank',qty:600,mode:'withdraw'});assert.equal(s.gold,7600);assert.equal(s.bank,400);assert.throws(()=>act(s,{type:'bank',qty:1000,mode:'withdraw'}));
s=act(s,{type:'explore'},()=>0,1900000000000);s=advanceVoyage(s,s.exploration.endsAt);s=act(s,{type:'report'});assert.deepEqual(s.reported,[0]);assert.throws(()=>act(s,{type:'report'}));s=act(s,{type:'buytool',index:0});assert.throws(()=>act(s,{type:'buytool',index:0}));s=act(s,{type:'pray'});assert.throws(()=>act(s,{type:'pray'}));
let merchant=act(initial(),{type:'admiral',index:1});merchant=act(merchant,{type:'trade',index:marketGoods(ports[merchant.port])[0],qty:5},()=>.99);merchant=act(merchant,{type:'trade',index:marketGoods(ports[merchant.port])[0],qty:5,mode:'sell'},()=>.99);assert.equal(merchant.profit,0);
const reached=new Set([0]);let changed=true;while(changed){changed=false;for(let j=0;j<ports.length;j++){if(ports[j].retired||reached.has(j))continue;for(const i of reached)if(route({...initial(),port:i},j).cost<=100){reached.add(j);changed=true;break;}}}assert.equal(reached.size,activePorts.length);
console.log('PASS: geography bounds, legacy saves, admirals, fixed random offers, allowed-port hiring, bank and facility gates, discovery reporting, tools, blessings, trade, global connectivity.');
