import {serviceCost as v28Cost,buildPrice as v28Build} from '../lib/nations.ts';
import {gameReady} from './language-fixture.mjs';
import {oceanReady} from './provision-fixture.mjs';
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,act,advanceVoyage,route,price,tavernOffers} from '../lib/game.ts';
import {ports,portId,admirals,sailors,innHubs} from '../lib/world.ts';
import {goods,marketGoods,specialty} from '../lib/commodities.ts';
import {waterways} from '../lib/waterways.ts';
import {oceanRoute,geoKm,positionOnRoute} from '../lib/sea-route.ts';
import {accountLevel,buildLimit,investmentTier,dividendQuote,recordLoss,settleInsurance,crewCount,complement,insuranceLevels,premium} from '../lib/economy.ts';
import {plannedDisaster,DISASTER_CHANCE,activeDisaster,conditionFactor,disasters} from '../lib/disasters.ts';
import {voyageMotion} from '../lib/wind.ts';
import {cityArt,cultureOf,citySize} from '../lib/port-culture.ts';
const T=1900000000000,rng=()=>.5;
function at(state,name){const s=structuredClone(state),id=portId(name);s.port=id;s.fleets.find(f=>f.id===s.activeFleet).port=id;for(const ship of s.fleets[0].ships)s.shipPorts[ship]=id;return schema.parse(s);}
function voyage(kind=0,duration=5){let s=oceanReady({...gameReady(),gold:50000,bank:12345});s.cargo[1]=20;s.costs[1]=4000;s=act(s,{type:'insure',index:10},rng,T);s=act(s,{type:'sail',index:portId('케이프타운'),mode:'ocean'},rng,T);s.voyage.disaster={kind,trigger:0,duration,resolved:false};s.voyage.stepKm=s.voyage.baseSpeed*.5;return s;}

test('old saves retain six cargo IDs, cost basis, investments, deposits and discovery fame',()=>{
 const old=gameReady();old.cargo=[3,5,0,2,0,1];old.costs=[240,500,0,400,0,150];old.investments={0:3,1:2};old.bank=7788;old.reported=[0,1];for(const key of ['invested','dividendDays','fame','warehouse','shipCrew','items','insurance','claims','pendingLoss'])delete old[key];
 const before=JSON.stringify(old),s=schema.parse(old);assert.equal(JSON.stringify(old),before);assert.deepEqual(s.cargo.slice(0,6),old.cargo);assert.equal(s.cargo.length,goods.length);assert.equal(s.invested[0],9000);assert.equal(s.invested[1],4500);assert.equal(s.bank,7788);assert.equal(s.fame,200);assert.equal(dividendQuote(s,0).periods,0);assert.deepEqual(schema.parse(s),s);
});
test('canals shorten both directions, quote and charge once, and support free ocean detours',()=>{
 for(const w of waterways.filter(w=>w.ends)){const s=at(gameReady(),w.ends[0]),to=portId(w.ends[1]),paid=route(s,to,true),free=route(s,to,false);assert.ok(paid.km<free.km*.2,w.name);assert.deepEqual(paid.canals,[w.id]);assert.equal(free.toll,0);assert.equal(paid.toll,v28Cost(s,w.fee+100));const p=ports[to],r=oceanRoute([p.lon,p.lat],[ports[s.port].lon,ports[s.port].lat],true);assert.equal(r.km,paid.km);assert.deepEqual(r.canals,[w.id]);let departed=act(s,{type:'sail',index:to},rng,T);assert.equal(departed.gold,s.gold-paid.toll);assert.equal(departed.voyage.toll,paid.toll);const end=advanceVoyage(departed,T+10000);assert.equal(end.port,to);assert.equal(end.gold,s.gold-paid.toll);assert.throws(()=>act({...s,gold:paid.toll-1},{type:'sail',index:to},rng,T),/두카트/);}
});
test('five requested inland ports start on visible waterways and reach the sea in both directions',()=>{
 for(const name of ['충칭','시안','베이징','바그다드','팀북투']){const p=ports[portId(name)],dest=ports[0],r=oceanRoute([p.lon,p.lat],[dest.lon,dest.lat]);assert.deepEqual(r.points[0],[p.lon,p.lat]);const water=waterways.find(w=>w.port===name);for(const point of water.points)assert.ok(r.points.some(p=>p[0]===point[0]&&p[1]===point[1]));assert.ok(r.points.length<4096);assert.ok(r.km>geoKm([p.lon,p.lat],[dest.lon,dest.lat]));const rev=oceanRoute([dest.lon,dest.lat],[p.lon,p.lat]);assert.equal(rev.km,r.km);assert.deepEqual(rev.points.at(-1),[p.lon,p.lat]);}
});
test('country markets differ, invested local specialties unlock, imported cargo can be sold without arbitrage',()=>{
 const names=['리스본','세비야','런던','암스테르담','베네치아'];assert.equal(new Set(names.map(n=>marketGoods(ports[portId(n)]).join(','))).size,5);
 let s={...gameReady(),gold:60000000},special=specialty(ports[0]);s.reputations['포르투갈']=1000;assert.throws(()=>act(s,{type:'trade',index:special},rng,T),/해금/);s=act(s,{type:'invest',qty:50000000},rng,T);assert.equal(investmentTier(s,0),2);s=act(s,{type:'trade',index:special,qty:3},rng,T);assert.equal(s.cargo[special],3);
 const abroad=at(s,'나가사키');assert.equal(act(abroad,{type:'trade',index:special,qty:3,mode:'sell'},rng,T).cargo[special],0);
 for(const p of ports)for(const investment of [0,50000000,400000000,1000000000])for(const i of marketGoods(p)){const state={...s,port:p.id,cargo:goods.map(()=>0),costs:goods.map(()=>0),cargoLots:{},invested:{[p.id]:investment},crew:[1]};assert.ok(price(state,i,true)<=price(state,i),`${p.name}/${goods[i]}`);}
});
test('portfolio dividends are account-wide, capacity-safe and cannot be collected twice',()=>{
 let s={...gameReady(),gold:250000000};s=act(s,{type:'invest',qty:150000000},rng,T);s=at(s,'세비야');s=act(s,{type:'invest',qty:50000000},rng,T);const due=Math.max(...Object.values(s.dividendEligibleAt));const before=s.gold;s=act(s,{type:'dividend'},rng,due);assert.equal(s.gold,before+100000);assert.equal(s.warehouse.reduce((a,b)=>a+b,0),5);assert.throws(()=>act(s,{type:'dividend'},rng,due),/배당/);const full={...s,cargo:goods.map((_,i)=>i===0?50:0)};assert.throws(()=>act(full,{type:'warehouse',index:specialty(ports[s.port]),qty:1},rng,due),/적재/);assert.deepEqual(schema.parse(s),s);
});
test('building is gated by account level, investment ships need local investment, old orders remain valid',()=>{
 assert.equal(accountLevel(gameReady()),1);assert.equal(buildLimit(gameReady()),1);assert.throws(()=>act({...gameReady(),gold:999999},{type:'build',hullId:'west-first-rate'},rng,T),/선단/);
 let s={...gameReady(),xp:100000,gold:1000000000,reputations:{"포르투갈":6000}};assert.equal(buildLimit(s),11);assert.throws(()=>act(s,{type:'build',hullId:'charter-indiaman'},rng,T),/투자/);s=act(s,{type:'invest',qty:1000000000},rng,T);s.gold=200000;s=act(s,{type:'build',hullId:'charter-indiaman'},rng,T);s.xp=0;s=act(s,{type:'launch'},rng,s.constructions[0].readyAt);assert.ok(s.ownedHulls.includes('charter-indiaman'));
});
test('recruitment covers major ports and local elite officers require investment',()=>{
 assert.ok(innHubs.length>=100);for(const name of ['베이징','아르한겔스크','도쿄·에도','팀북투','카이로','아유타야','바그다드'])assert.ok(ports[portId(name)].hub);
 let s=gameReady(),elite=sailors.findIndex(x=>x.elite&&x.ports.includes('리스본'));assert.ok(elite>=32);for(let hour=0;hour<8;hour++)assert.ok(!tavernOffers(s,T+hour*3600000).includes(elite));s=act({...s,gold:500000000},{type:'invest',qty:400000000},rng,T);assert.ok(Array.from({length:20},(_,i)=>tavernOffers(s,T+i*3600000).includes(elite)).some(Boolean));
 assert.equal(admirals.length,13);for(const id of [8,9,10])assert.ok(ports[admirals[id].hirePort].facilities.includes('office'));
 for(const p of ports){const a=cityArt(p);assert.ok(a.col>=0&&a.col<4&&a.row>=0&&a.row<3);}assert.notEqual(cultureOf(ports[portId('베네치아')]),cultureOf(ports[portId('런던')]));
});
test('3.5% hazard rate is per voyage, with one persisted outcome and five selectable types',()=>{
 assert.equal(DISASTER_CHANCE,.035);let count=0;for(let i=0;i<10000;i++){let call=0;const d=plannedDisaster(10,()=>call++===0?i/10000:.5);if(d)count++;}assert.equal(count,350);
 const types=new Set();for(let i=0;i<5;i++){let call=0;const d=plannedDisaster(10,()=>[.01,i/5+.01,.5,.5][call++]);types.add(d.kind);}assert.equal(types.size,5);
 const s=voyage();assert.deepEqual(schema.parse(JSON.parse(JSON.stringify(s))).voyage.disaster,s.voyage.disaster);
});
test('continuous damage slows ships; offline and daily ticks agree; expiry ends the event',()=>{
 const start=voyage(0,3);let tick=start;for(let day=1;day<=8;day++)tick=advanceVoyage(tick,T+day*10000);const offline=advanceVoyage(start,T+80000);assert.deepEqual(offline,tick);assert.ok(offline.hp<start.hp);assert.ok(crewCount(offline,offline.flagship)<complement(offline,offline.flagship));assert.ok(conditionFactor(offline)<1);assert.equal(offline.voyage.disaster.resolved,true);assert.equal(activeDisaster(offline),null);assert.equal(offline.bank,12345);
});
test('countermeasure works during a voyage, preserves physical position and is consumed once',()=>{
 let s=voyage();s.items['storm-sail']=1;const before=voyageMotion(s.voyage,T+5000).fraction;s=act(s,{type:'useItem'},rng,T+5000);assert.equal(s.items['storm-sail'],0);assert.equal(s.voyage.disaster.resolved,true);assert.equal(voyageMotion(s.voyage,T+5000).fraction,before);assert.equal(act(s,{type:'useItem'},rng,T+5000).items['storm-sail'],0);const next=advanceVoyage(s,T+10000);assert.equal(next.hp,s.hp);assert.equal(next.food,s.food-1);
});
test('shipwreck salvages the fleet, loses cargo/cash, preserves bank and pays insurance once',()=>{
 let s=voyage(3,7);s.hp=16;s.shipHP[s.flagship]=16;s.shipCrew[s.flagship]=4;const bank=s.bank,cargo=s.cargo[1],money=s.gold;const end=advanceVoyage(s,T+20000);assert.equal(end.voyage,null);assert.ok(end.lastRescue);assert.ok(end.cargo[1]<cargo);assert.equal(end.bank,bank);assert.ok(end.lastRescue.cash>0);assert.ok(end.claims[0].payout>0);assert.ok(end.hp>0);assert.ok(crewCount(end,end.flagship)>0);assert.equal(end.gold,money-end.lastRescue.cash+end.claims[0].payout);
 // World-market clocks continue while docked, but rescue and insurance cannot settle again.
 assert.deepEqual({...advanceVoyage(end,T+999999),automaticInvestments:end.automaticInvestments,markets:end.markets,aiSurgeHour:end.aiSurgeHour},end);
});
test('insurance coverage, expiration and losses are real; buying later cannot insure past damage',()=>{
 let s=gameReady();recordLoss(s,'가입 전 사고',{cargo:1000,hull:500,crew:100,cash:500});assert.equal(s.pendingLoss.payout,0);s=act(s,{type:'insure',index:1},rng,T);assert.equal(s.claims[0].payout,0);assert.equal(s.pendingLoss,null);recordLoss(s,'풍랑',{cargo:1000,hull:500,crew:100,cash:500},T);assert.equal(s.pendingLoss.payout,90);const before=s.gold;settleInsurance(s);assert.equal(s.gold,before+90);settleInsurance(s);assert.equal(s.gold,before+90);s.day=s.insurance.expiresDay;recordLoss(s,'기간 후',{cargo:1000},s.insurance.expiresAt);assert.equal(s.pendingLoss.payout,0);
 for(let tier=2;tier<=10;tier++)assert.ok(premium(gameReady(),tier)>premium(gameReady(),tier-1));assert.equal(insuranceLevels[9].cargo,.9);assert.equal(insuranceLevels[0].hull,0);
});
test('battle defeat loses cargo and crew then settles at harbor without duplicate claim',()=>{
 let s={...gameReady(),gold:50000,bank:14000};s.cargo[1]=20;s.costs[1]=4000;s=act(s,{type:'insure',index:10},rng,T);s=act(s,{type:'hunt',index:0},()=>.99,T);const end=advanceVoyage(s,T+24000);assert.equal(end.lastBattle.outcome,'loss');assert.equal(end.cargo[1],16);assert.ok(crewCount(end,'legacy')<24);assert.equal(end.claims.length,1);assert.ok(end.claims[0].payout>0);assert.equal(end.bank,14000);assert.deepEqual({...advanceVoyage(end,T+100000),automaticInvestments:end.automaticInvestments,markets:end.markets},end);
});
test('every bank and collector uses shared account balances, report markers and fame',()=>{
 assert.ok(ports.filter(p=>p.id!==308).every(p=>p.facilities.includes('bank')));let s=act(gameReady(),{type:'bank',mode:'deposit',qty:2000},rng,T);s=at(s,'팀북투');s=act(s,{type:'bank',mode:'withdraw',qty:500},rng,T);assert.equal(s.bank,1500);s.found=[0,1];delete s.landmarkFinds;delete s.landmarkReports;delete s.legacyFinds;s=act(s,{type:'report'},rng,T);assert.equal(s.fame,200);s=at(s,'베이징');assert.throws(()=>act(s,{type:'report'},rng,T),/새롭게/);assert.deepEqual(s.reported,[0,1]);assert.equal(s.fame,200);
});
