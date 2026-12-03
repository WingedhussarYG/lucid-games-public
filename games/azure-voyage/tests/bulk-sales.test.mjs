import test from 'node:test';
import assert from 'node:assert/strict';
import {gameReady} from './language-fixture.mjs';
import {act,advanceVoyage} from '../lib/game.ts';
import {bulkSaleQuote,sellAllCargo,beginTrade} from '../lib/trade.ts';
import {refreshMarket,marketItem} from '../lib/market-stock.ts';
import {goods,products,culturalTradeBan} from '../lib/commodities.ts';
import {ports} from '../lib/world.ts';
const now=1900000000000;
const base=()=>{const s=advanceVoyage(gameReady(),now);s.cargo.fill(0);s.costs.fill(0);s.cargoLots={};for(const i of [0,1,2]){s.cargo[i]=10;s.costs[i]=1000;s.cargoLots[i]=[{port:45,qty:4,paid:400},{port:61,qty:6,paid:600}];}s.royalRewards.tariff={until:now+60000,remaining:75};s.warehouse[0]=7;refreshMarket(s,now);marketItem(s,0).demand=4;marketItem(s,1).demand=7;marketItem(s,2).demand=0;return s;};
test('bulk quote is immutable and matches ordered individual settlements including a shared tariff allowance',()=>{
 const s=base(),before=structuredClone(s),quote=bulkSaleQuote(s,now);assert.deepEqual(s,before);
 const sequential=structuredClone(s),bulk=structuredClone(s);for(let i=0;i<goods.length;i++){const n=Math.min(sequential.cargo[i],marketItem(sequential,i).demand);if(n)beginTrade(sequential,{type:'trade',index:i,mode:'sell',qty:n},()=>1,now);}
 sellAllCargo(bulk,{type:'sellCargo',index:s.port,fleetId:s.activeFleet},now);
 assert.deepEqual(bulk,sequential);assert.equal(quote.quantity,11);assert.equal(quote.remaining,19);assert.equal(bulk.gold-s.gold,quote.total);assert.equal(bulk.royalRewards.tariff.remaining,0);assert.equal(bulk.royalRewards.stats.tariffSaved-s.royalRewards.stats.tariffSaved,75);assert.equal(bulk.warehouse[0],7);assert.equal(bulk.cargo[2],10);
});
test('bulk action persists active cargo, cost lots and ledger without moving warehouses or other fleets',()=>{
 const s=base(),before=structuredClone(s),out=act(s,{type:'sellCargo',index:s.port,fleetId:s.activeFleet},()=>1,now);
 assert.deepEqual(s,before);assert.equal(out.cargo[0],6);assert.equal(out.cargo[1],3);assert.equal(out.costs[0],600);assert.equal(out.cargoLots[1].reduce((n,l)=>n+l.qty,0),3);assert.deepEqual(out.warehouse,s.warehouse);assert.deepEqual(out.fleets,s.fleets);assert.match(out.log[0],/일괄 판매/);
});
test('prohibited goods remain aboard while legal goods sell',()=>{
 const s=base();const port=ports.find(p=>products.some((g,i)=>!g.sandboxOnly&&culturalTradeBan(p,i)));assert.ok(port);s.port=port.id;s.cargo.fill(0);s.cargoLots={};
 const banned=products.findIndex((g,i)=>!g.sandboxOnly&&culturalTradeBan(port,i)),legal=products.findIndex((g,i)=>!g.sandboxOnly&&!culturalTradeBan(port,i));
 for(const i of [banned,legal]){assert.ok(i>=0);s.cargo[i]=3;s.costs[i]=0;s.cargoLots[i]=[{port:0,qty:3,paid:0}];}refreshMarket(s,now);
 const quote=bulkSaleQuote(s,now);assert.equal(quote.quantity,3);sellAllCargo(s,{type:'sellCargo'},now);assert.equal(s.cargo[banned],3);assert.equal(s.cargo[legal],0);
});
test('stale context, empty demand, ongoing negotiations and sailing cannot execute a bulk sale',()=>{
 const s=base(),before=structuredClone(s);for(const action of [{type:'sellCargo',index:s.port+1},{type:'sellCargo',fleetId:'fleet-5'}])assert.throws(()=>act(s,action,()=>1,now),/변경/);assert.deepEqual(s,before);
 const noDemand=base();for(const x of Object.values(noDemand.markets[noDemand.port].items))x.demand=0;assert.throws(()=>act(noDemand,{type:'sellCargo'},()=>1,now),/판매 가능한/);
 const talking=base();beginTrade(talking,{type:'trade',mode:'sell',index:0,qty:1},()=>0,now);assert.ok(talking.negotiation);assert.throws(()=>act(talking,{type:'sellCargo'},()=>1,now),/협상/);
 const sailing=act(gameReady(),{type:'sail',index:1},()=>1,now);assert.ok(sailing.voyage);assert.throws(()=>act(sailing,{type:'sellCargo'},()=>1,now),/항해 중/);
});
