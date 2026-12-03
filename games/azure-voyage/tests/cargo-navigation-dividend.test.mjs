import test from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,advanceVoyage} from '../lib/game.ts';
import {ports} from '../lib/world.ts';
import {prepareCargoNavigation,hydrateCargoNavigation} from '../lib/cargo-navigation.ts';
import {hasTradeRoute,tradeRouteKm,saleTotal,primeTradeRoute} from '../lib/trade.ts';
import {storeDividend,claimPendingDividends,refreshPendingDividends,REAL_DAY_MS} from '../lib/economy.ts';
import {preserveRestoreLimits} from '../lib/verified-backup.ts';
const now=1900000000000;
const state=()=>{const s=initial();s.warehouse.fill(0);s.warehouse[0]=10;return s;};
test('verified cargo routes travel in snapshots without calculating missing routes during saves',()=>{
 const s=initial();s.cargo[0]=6;s.costs[0]=800;s.cargoLots[0]=[{port:45,qty:2,paid:200},{port:61,qty:4,paid:600}];s.warehouseLots[0]=[{port:149,location:240,qty:1,paid:0}];
 for(const to of [s.port,1])for(const from of [45,61,240])tradeRouteKm(from,to);
 s.voyage={to:1};prepareCargoNavigation(s);const snapshot=structuredClone(s.cargoNavigation);
 assert.deepEqual(Object.keys(snapshot.destinations).sort(),['0','1']);for(const row of Object.values(snapshot.destinations))assert.deepEqual(Object.keys(row).map(Number),[45,61,240]);
 const client={...s,cargoNavigation:JSON.parse(JSON.stringify(snapshot))};hydrateCargoNavigation(client);for(const id of [45,61,240])assert.ok(hasTradeRoute(id,1));
 s.port=1;s.voyage=null;const expected=saleTotal(s,0,6);prepareCargoNavigation(s);assert.deepEqual(s.cargoNavigation.destinations[1],snapshot.destinations[1]);assert.equal(saleTotal(s,0,6),expected);assert.deepEqual(s.cargoLots[0],client.cargoLots[0]);
 s.voyage={to:2};prepareCargoNavigation(s);assert.deepEqual(Object.keys(s.cargoNavigation.destinations),['1','2']);assert.deepEqual(s.cargoNavigation.destinations[2],{});assert.equal(hasTradeRoute(45,2),false);
 primeTradeRoute(45,2,12345);prepareCargoNavigation(s);assert.equal(s.cargoNavigation.destinations[2][45],12345);
});
test('24-hour investment overflow expires offline at the exact boundary, leaving stored goods intact',()=>{
 const s=state();storeDividend(s,1,45,5,now,true);assert.equal(s.pendingDividends['45:1'],5);assert.equal(s.pendingDividendBatches[0].expiresAt,now+REAL_DAY_MS);
 assert.equal(refreshPendingDividends(s,now+REAL_DAY_MS-1),0);assert.equal(refreshPendingDividends(s,now+REAL_DAY_MS),5);assert.equal(s.warehouse[0],10);assert.deepEqual(s.pendingDividends,{});assert.equal(refreshPendingDividends(s,now+2*REAL_DAY_MS),0);
});
test('partial collection and later grants do not extend older expiry; non-investment prizes remain separate',()=>{
 const s=state();storeDividend(s,1,45,5,now,true);storeDividend(s,1,45,4,now+1000,true);storeDividend(s,1,45,2,now+2000,false);s.warehouse[0]=8;
 assert.equal(claimPendingDividends(s,now+3000),2);assert.equal(s.pendingDividendBatches[0].qty,3);assert.equal(s.pendingDividendBatches[0].expiresAt,now+REAL_DAY_MS);
 assert.equal(refreshPendingDividends(s,now+REAL_DAY_MS),3);assert.equal(s.pendingDividends['45:1'],6);assert.equal(refreshPendingDividends(s,now+REAL_DAY_MS+1000),4);assert.equal(s.pendingDividends['45:1'],2);assert.equal(s.warehouseLots[1][0].port,45);
});
test('old saves receive one migration grace period preserved through backup restoration',()=>{
 const old=state();old.pendingDividends={'45:1':3};delete old.pendingDividendBatches;delete old.pendingDividendMigrationAt;const s=advanceVoyage(schema.parse(old),now);
 assert.equal(s.pendingDividendBatches[0].expiresAt,now+REAL_DAY_MS);const again=advanceVoyage(JSON.parse(JSON.stringify(s)),now+2000);assert.equal(again.pendingDividendBatches[0].expiresAt,now+REAL_DAY_MS);
 const restored=preserveRestoreLimits(schema.parse(old),again);refreshPendingDividends(restored,now+REAL_DAY_MS+1);assert.deepEqual(restored.pendingDividends,{});
});
