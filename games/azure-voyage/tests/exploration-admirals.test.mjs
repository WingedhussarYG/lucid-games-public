import {serviceCost as v28Cost,buildPrice as v28Build} from '../lib/nations.ts';
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {initial,schema,act,advanceVoyage,sailingSpeed} from '../lib/game.ts';
import {admirals,admiralSelectionOrder,ports,portId} from '../lib/world.ts';
import {landmarks} from '../lib/landmarks.ts';
import {explorationQuote,explorationChance,explorationStats} from '../lib/exploration.ts';
import {geoKm} from '../lib/sea-route.ts';
import {fleetPower} from '../lib/fleets.ts';
const T=1900000000000;
const starter=id=>act(initial(),{type:'admiral',index:id},()=>.5,T);
function at(s,name){s=structuredClone(s);s.port=portId(name);s.fleets.find(f=>f.id===s.activeFleet).port=s.port;for(const id of s.fleets.find(f=>f.id===s.activeFleet).ships)s.shipPorts[id]=s.port;return schema.parse(s);}

test('81 landmarks retain unique IDs and reachable local exploration facilities',()=>{
 assert.equal(landmarks.length,81);assert.equal(new Set(landmarks.map(l=>l.id)).size,81);assert.equal(new Set(landmarks.map(l=>l.illustration)).size,81);
 for(const l of landmarks){const p=ports[portId(l.portName)];assert.ok(p.facilities.includes('ruins'));if(l.illustration<36){assert.equal(p.discovery,l.name);assert.ok(geoKm([p.lon,p.lat],[l.lon,l.lat])<160,l.name);}assert.ok(l.kind==='전설 속 유적'||l.source.startsWith('https://'));}
 assert.equal(new Set(landmarks.map(l=>ports[portId(l.portName)].region)).size,12);
});
test('eleven free starter options preserve stable IDs and put Spanish woman first',()=>{
 assert.deepEqual(admirals.slice(0,4).map(a=>a.name),['두아르테 발렌테','비앙카 콘타리니','윤서진','셀마 레이스']);
 assert.equal(admiralSelectionOrder[0],4);assert.equal(admirals[4].nation,'스페인');
 for(let id=0;id<admirals.length;id++){const s=starter(id);assert.equal(s.port,admirals[id].start);assert.equal(s.gold,8000);assert.deepEqual(s.ownedAdmirals,[id]);assert.equal(s.fleets[0].port,s.port);assert.equal(s.shipPorts.legacy,s.port);}
});
test('existing saves keep active admiral, assets and old exploration records',()=>{
 const old=starter(3);old.gold=71234;old.found=[0,2];old.ruins=[5];delete old.ownedAdmirals;delete old.exploration;delete old.lastExploration;
 const s=schema.parse(old);assert.deepEqual(s.ownedAdmirals,[3]);assert.equal(s.admiral,3);assert.equal(s.gold,71234);assert.deepEqual(s.found,[0,2]);assert.deepEqual(s.ruins,[5]);assert.equal(s.exploration,null);
 assert.deepEqual(schema.parse(s),s);
});
test('admirals are purchased once only in their own capital and command changes require ownership',()=>{
 let s=starter(0);s.gold=100000;assert.throws(()=>act(s,{type:'switchadmiral',index:4},()=>.5,T),/먼저 영입/);assert.throws(()=>act(s,{type:'hireAdmiral',index:4},()=>.5,T),/세비야/);
 s=at(s,'세비야');const coins=s.gold;s=act(s,{type:'hireAdmiral',index:4},()=>.5,T);assert.equal(s.gold,coins-v28Cost(s,admirals[4].cost));assert.deepEqual(s.ownedAdmirals,[0,4]);assert.equal(s.admiral,0);assert.throws(()=>act(s,{type:'hireAdmiral',index:4},()=>.5,T),/이미/);
 const before=s.gold;s=act(s,{type:'switchadmiral',index:4},()=>.5,T);assert.equal(s.gold,before-v28Cost(s,500));assert.equal(s.port,portId('세비야'));assert.equal(s.admiral,4);assert.equal(s.day,2);
 for(const a of admirals){assert.ok(ports[a.hirePort].facilities.includes('office'));assert.ok(a.cost>4000);}
 const poor=at(starter(0),'세비야');assert.throws(()=>act(poor,{type:'hireAdmiral',index:4},()=>.5,T),/두카트/);
});
test('failure increases with distance and lower exploration or knowledge; support improves chances',()=>{
 const p=explorationChance(70,70,1000,3);assert.ok(explorationChance(70,70,12000,3)<p);assert.ok(explorationChance(45,70,1000,3)<p);assert.ok(explorationChance(70,45,1000,3)<p);assert.ok(explorationChance(70,70,1000,5)<p);
 let s=starter(0),base=explorationStats(s);s.research=2;s.crew=[3];s.crewPosts[3]='legacy';s.tools=['telescope'];const improved=explorationStats(s);assert.equal(improved.exploration,base.exploration+13);assert.equal(improved.knowledge,base.knowledge+10);
 s.crewPosts[3]='reserve';assert.equal(explorationStats(s).exploration,base.exploration+5);
 assert.ok(explorationQuote(at({...starter(0),nationality:'포르투갈'},'리스본')).distanceKm<10);assert.ok(explorationQuote(at({...starter(0),nationality:'포르투갈'},'베이징')).distanceKm>8000);
 for(const e of [0,50,100])for(const k of [0,50,100])for(const d of [0,10000,20100]){const p=explorationChance(e,k,d,5);assert.ok(p>=.08&&p<=.97);}
});
test('gauge completion is server-timed, refresh-safe, blocks conflicting actions and pays once',()=>{
 let s=starter(0);const q=explorationQuote(s),startGold=s.gold,startDay=s.day;s=act(s,{type:'ruins'},()=>0,T);
 assert.equal(s.found.length,0);assert.equal(s.gold,startGold);assert.equal(s.food,initial().food-q.food);assert.equal(s.water,initial().water-q.water);assert.equal(s.exploration.endsAt,T+q.seconds*1000);
 const copy=schema.parse(JSON.parse(JSON.stringify(s)));const before=advanceVoyage(copy,s.exploration.endsAt-1);assert.equal(before.found.length,0);assert.ok(before.exploration);
 for(const type of ['ruins','explore','sail','hunt','switchadmiral','research','activateFleet'])assert.throws(()=>act(s,{type,index:1},()=>0,T+1000),/탐사/);
 s=act(s,{type:'renameFleet',fleetId:'fleet-1',name:'탐사대 함대'},()=>0,T+1000);assert.equal(s.fleets[0].name,'탐사대 함대');
 s=advanceVoyage(s,T+q.seconds*1000);assert.equal(s.exploration,null);assert.equal(s.lastExploration.success,true);assert.deepEqual(s.found,[0]);assert.deepEqual(s.ruins,[0]);assert.equal(s.gold,startGold+q.gold);assert.equal(s.day,startDay+q.days);for(const key of ['gold','xp','day','found','ruins','lastExploration'])assert.deepEqual(advanceVoyage(s,T+999999)[key],s[key]);assert.throws(()=>act(s,{type:'explore'},()=>0,T+999999),/이미/);
});
test('failed exploration consumes supplies, gives no discovery or payout, and can be retried',()=>{
 let s=starter(0),q=explorationQuote(s),gold=s.gold;s=act(s,{type:'explore'},()=>.999,T);const end=s.exploration.endsAt;
 s=advanceVoyage(schema.parse(JSON.parse(JSON.stringify(s))),end+100000);assert.equal(s.lastExploration.success,false);assert.deepEqual(s.found,[]);assert.deepEqual(s.ruins,[]);assert.equal(s.gold,gold);assert.equal(s.xp,0);assert.equal(s.food,initial().food-q.food);assert.equal(s.water,initial().water-q.water);
 s=act(s,{type:'supply'},()=>0,end+100000);const afterRefill=s.gold;s=act(s,{type:'explore'},()=>0,end+100000);assert.equal(s.lastExploration,null);s=advanceVoyage(s,s.exploration.endsAt);assert.equal(s.lastExploration.success,true);assert.deepEqual(s.found,[0]);assert.equal(s.gold,afterRefill+q.gold);
});
test('exploration requires local target and supplies, and rejects malformed overlapping saves',()=>{
 assert.throws(()=>act(initial(),{type:'ruins'},()=>0,T),/제독/);assert.throws(()=>act({...starter(0),food:0},{type:'ruins'},()=>0,T),/식량/);assert.throws(()=>act(at(starter(0),'보르도'),{type:'explore'},()=>0,T),/시설/);
 let s=act(starter(0),{type:'ruins'},()=>0,T);assert.equal(schema.safeParse({...s,port:1}).success,false);const corrupt=structuredClone(s);corrupt.exploration.endsAt++;assert.equal(schema.safeParse(corrupt).success,false);
});
test('new admiral traits affect real sailing and combat values',()=>{
 const base=starter(1);assert.ok(sailingSpeed(starter(5))>sailingSpeed(base));assert.ok(fleetPower(starter(6))>fleetPower(starter(2)));assert.ok(fleetPower(starter(4))>fleetPower(base));
});
