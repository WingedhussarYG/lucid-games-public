import {serviceCost as v28Cost,buildPrice as v28Build} from '../lib/nations.ts';
import {gameReady} from './language-fixture.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,act,advanceVoyage,sailingSpeed,capacity,tavernOffers} from '../lib/game.ts';
import {ports,portId} from '../lib/world.ts';
import {investmentBoard} from '../lib/national-investment.ts';
import {INVESTMENT_WEEK_MS as WEEK,aiInvestmentBalance} from '../lib/investment-decay.ts';
import {nextWeeklyReset,weekStartAt} from '../lib/weekly-reset.ts';
import {edictValue} from '../lib/courts.ts';
import {revealRoute,fogCell,fogPath} from '../lib/fog.ts';
import {minimumCrew,officerCapacity,hulls,hullById,legacyHull,shipComplement} from '../lib/ships.ts';
import {provisionCapacity} from '../lib/provisions.ts';
import {crewCount} from '../lib/economy.ts';
import {fleetPower,activeFleet} from '../lib/fleets.ts';
import {oceanReady} from './provision-fixture.mjs';
const T=1900000000000,R=nextWeeklyReset(T),rng=()=>.5;
function at(s,name){const id=portId(name);s.port=id;activeFleet(s).port=id;for(const ship of activeFleet(s).ships)s.shipPorts[ship]=id;return s;}
test('investments decay on shared Mondays, offline and exactly once; top-ups preserve clocks',()=>{
 let s={...gameReady(),gold:1000000,nationality:'포르투갈'};
 s=act(s,{type:'invest',qty:10000},rng,T);s.nationality='스페인';s=act(s,{type:'invest',qty:5000},rng,R-1);
 assert.equal(s.investmentClocks[0].epoch,weekStartAt(T));assert.equal(s.invested[0],15000);
 const first=advanceVoyage(s,R);assert.equal(first.invested[0],13500);assert.deepEqual(first.nationalInvestments[0],{'포르투갈':9000,'스페인':4500});
 assert.deepEqual(advanceVoyage(first,R),first);assert.equal(edictValue(first,'invest'),15000);
 const offline=advanceVoyage(s,R+2*WEEK);assert.equal(offline.invested[0],10935);assert.equal(Object.values(offline.nationalInvestments[0]).reduce((a,b)=>a+b,0),10935);
 let daily=s;for(let w=1;w<=3;w++)daily=advanceVoyage(daily,R+(w-1)*WEEK);assert.deepEqual(daily,offline);
 const clock=offline.investmentClocks[0].epoch;offline.day+=1000;assert.equal(advanceVoyage(offline,R+2*WEEK).invested[0],10935);assert.equal(clock,weekStartAt(T));
});
test('old investments retain balances and separate ports join the same Monday reset',()=>{
 let s={...gameReady(),invested:{0:15001},nationalInvestments:{0:{독립:15001}},gold:100000};delete s.investmentTurnover;delete s.investmentClocks;
 s=advanceVoyage(schema.parse(s),T);assert.equal(s.invested[0],15001);assert.equal(s.investmentTurnover,15001);
 s=at(s,'세비야');s=act(s,{type:'invest',qty:1000},rng,T+3*86400000);
 s=advanceVoyage(s,R);assert.equal(s.invested[0],13500);assert.equal(s.invested[portId('세비야')],900);
 s=advanceVoyage(s,R+3*86400000);assert.equal(s.invested[portId('세비야')],900);
});
test('AI investment loses value on the same weekly clock and stays below 70% without affecting player progress',()=>{
 let s=at({...gameReady(),gold:1e9},'스톡홀름');s=act(s,{type:'invest',qty:100000000},rng,T);const id=s.port;
 assert.equal(aiInvestmentBalance(s,id,R),9000000);
 const before=investmentBoard(s,id,R-1);assert.equal(before.budget,10000000);
 s=advanceVoyage(s,R);const after=investmentBoard(s,id,R);assert.equal(s.invested[id],90000000);assert.equal(after.budget,9000000);assert.equal(after.rows.reduce((n,r)=>n+r.ai,0),after.budget+Object.values(s.aiSurges[id]??{}).reduce((a,b)=>a+b,0));
 assert.equal(s.investmentTurnover,100000000);assert.equal(edictValue(s,'invest'),100000000);
});
test('fog migrates visited ports, follows only completed sea travel, persists and wraps the date line',()=>{
 const raw={...gameReady(),visited:[0,portId('나가사키')]};delete raw.fogVersion;delete raw.exploredCells;
 const migrated=schema.parse(raw);assert.ok(migrated.exploredCells.includes(fogCell(ports[portId('나가사키')].lon,ports[portId('나가사키')].lat)));assert.ok(!migrated.exploredCells.includes(fogCell(0,0)));
 let s=act(oceanReady(),{type:'sail',index:portId('케이프타운'),mode:'ocean'},rng,T);const target=ports[s.voyage.to];assert.ok(!s.exploredCells.includes(fogCell(target.lon,target.lat)));
 const before=s.exploredCells.length;s=advanceVoyage(s,T+20000);assert.ok(s.exploredCells.length>before);assert.ok(!s.exploredCells.includes(fogCell(target.lon,target.lat)));assert.deepEqual(schema.parse(JSON.parse(JSON.stringify(s))).exploredCells,s.exploredCells);
 s=advanceVoyage(s,T+10000000);assert.ok(s.exploredCells.includes(fogCell(target.lon,target.lat)));
 const seam={exploredCells:[]};revealRoute(seam,[[179,0],[-179,0]],0,1);assert.ok(seam.exploredCells.includes(fogCell(179,0)));assert.ok(seam.exploredCells.includes(fogCell(-179,0)));assert.ok(!seam.exploredCells.includes(fogCell(0,0)));assert.ok(fogPath(seam.exploredCells).length>0);
});
test('tier capacities increase, minimum crews extend storage without creating supplies and full crews retain combat advantage',()=>{
 for(const category of ['east','west','special']){const list=hulls.filter(h=>h.tier<=10&&h.category===category&&!h.id.startsWith('charter-')&&!h.id.startsWith('regional-')).sort((a,b)=>a.tier-b.tier);for(let i=1;i<list.length;i++){assert.ok(list[i].cargo>=list[i-1].cargo);assert.ok(officerCapacity(list[i])>=officerCapacity(list[i-1]));}}
 for(const h of hulls){assert.ok(minimumCrew(h)>0);assert.ok(minimumCrew(h)<shipComplement(h));}
 const original=gameReady(),speed=sailingSpeed(original),power=fleetPower(original),food=original.food;
 let s=act(original,{type:'crewMode',mode:'minimum'},rng,T);assert.equal(crewCount(s,'legacy'),minimumCrew(legacyHull(1)));assert.equal(s.gold,original.gold);assert.equal(s.food,food);assert.equal(provisionCapacity(s),12);assert.equal(sailingSpeed(s),speed);assert.ok(fleetPower(s)<power);assert.equal(capacity(s),50);
 s=act(s,{type:'supply'},rng,T);assert.equal(s.food,12);assert.equal(s.water,12);const before=s.gold;
 s=act(s,{type:'crewMode',mode:'full'},rng,T);assert.equal(s.gold,before-v28Cost(s,(24-10)*20));assert.equal(s.food,8);assert.equal(provisionCapacity(s),8);
 const poor={...s,gold:0,shipCrew:{legacy:9}};assert.throws(()=>act(poor,{type:'crewMode',mode:'minimum'},rng,T),/비용/);assert.throws(()=>act(poor,{type:'sail',index:1},rng,T),/최소/);
});
test('officer quotas are enforced, old excess officers go to reserve, and recruitment never loses a paid officer',()=>{
 let s=schema.parse({...gameReady(),crew:[0,1,2],crewPosts:{0:'legacy',1:'legacy',2:'legacy'}});assert.equal(s.crew.length,3);assert.equal(s.crewPosts[2],'reserve');
 assert.throws(()=>act(s,{type:'assignSailor',index:2,hullId:'legacy'},rng,T),/정원/);
 s=act(s,{type:'assignSailor',index:0,hullId:'reserve'},rng,T);s=act(s,{type:'assignSailor',index:2,hullId:'legacy'},rng,T);assert.equal(s.crewPosts[2],'legacy');
 let offerTime=T;for(let tries=0;tries<20&&!tavernOffers(s,offerTime).length;tries++)offerTime+=3600000;const offer=tavernOffers(s,offerTime)[0];assert.notEqual(offer,undefined);s=act({...s,gold:1e6},{type:'recruit',index:offer},rng,offerTime);assert.ok(s.crew.includes(offer));assert.equal(s.crewPosts[offer],'reserve');
});
test('sandbox starter budget and items are finite, with paid construction and normal voyage supplies',()=>{
 let s=advanceVoyage({...gameReady(),sandbox:true},T);assert.equal(s.gold,1e9);assert.ok(Object.values(s.items).every(n=>n===99));assert.ok(Object.values(s.admiralXp).every(n=>n===1e8));
 const shipPrice=v28Build(s,hullById('charter-treasure').price);s=act(s,{type:'build',hullId:'charter-treasure'},rng,T);assert.equal(s.constructions[0].readyAt,T+960000);s=act(s,{type:'expedite',orderId:s.constructions[0].id,mode:'finish'},rng,T);s=act(s,{type:'launch'},rng,T);assert.ok(s.ownedHulls.includes('charter-treasure'));assert.equal(s.gold,1e9-shipPrice-v28Cost(s,Math.ceil(shipPrice*.6)));const paidGold=s.gold;
 s=act(s,{type:'nationality',index:3},rng,T);s=act(s,{type:'nationality',index:4},rng,T);assert.equal(s.nationality,'포르투갈');
 assert.throws(()=>act(s,{type:'sail',index:portId('나가사키'),mode:'ocean'},rng,T),/함대 한도/);s=act(s,{type:'sail',index:portId('리스본'),mode:'ocean'},rng,T);assert.ok(s.voyage);const food=s.food;s=advanceVoyage(s,T+10000);assert.equal(s.food,food-1);assert.equal(s.gold,paidGold);
 assert.throws(()=>act(gameReady(),{type:'devTeleport',index:1},rng,T),/개발자/);
});
