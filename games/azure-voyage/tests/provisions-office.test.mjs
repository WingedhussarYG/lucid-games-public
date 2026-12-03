import {gameReady} from './language-fixture.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {initial,schema,act,advanceVoyage,route,supplyCost} from '../lib/game.ts';
import {provisionCapacity} from '../lib/provisions.ts';
import {hulls,hullById,isSandboxHull} from '../lib/ships.ts';
import {ports,portId,facilityNames} from '../lib/world.ts';
import {nationalCapitals,courtByCity} from '../lib/court-data.ts';
import {activeFleet,fleetPower} from '../lib/fleets.ts';
import {tariffs} from '../lib/nations.ts';
import {oceanReady} from './provision-fixture.mjs';
const T=1900000000000,rng=()=>.5;

test('low grades need coastal stops while ordinary ocean hulls carry at most half the former universal stock',()=>{
 const low=initial();low.knownPorts=[portId('케이프타운')];low.openedOverseas=[portId('케이프타운')];assert.equal(provisionCapacity(low),8);
 assert.ok(hulls.filter(h=>!isSandboxHull(h)).every(h=>h.provisions<=50));assert.equal(hullById('west-first-rate').provisions,28);
 assert.ok(hulls.every(h=>h.provisions<=100),'hidden grades still fit the saved provision limit');
 assert.throws(()=>act(low,{type:'sail',index:portId('케이프타운')},rng,T),/함대 한도/);
 assert.ok(act(oceanReady(),{type:'sail',index:portId('케이프타운')},rng,T).voyage);
 // Every starting nationality has a reachable next port without buying a new ship.
 const next={'독립':'피사·리보르노','베네치아':'안코나','프랑스':'몽펠리에·세트','스페인':'리스본','포르투갈':'포르투','잉글랜드':'칼레','네덜란드':'흐로닝언','오스만':'바르나','중국':'덩저우·펑라이','일본':'다테·센다이','한국':'목포','러시아':'탈린','해적':'아바나'};
 for(const [nation,capital] of Object.entries(nationalCapitals))assert.ok(route({...low,port:portId(capital)},portId(next[nation])).cost<=provisionCapacity(low),nation);
});

test('all supply sources respect capacity, and extra low-grade vessels cannot stack endurance',()=>{
 let s=gameReady();s.food=0;s.water=1;const price=supplyCost(s);s=act(s,{type:'supply'},rng,T);assert.equal(s.food,8);assert.equal(s.water,8);assert.equal(s.gold,8000-price);
 s=act(s,{type:'rest'},rng,T);s=act(s,{type:'work'},rng,T);assert.equal(s.food,8);assert.equal(s.water,8);
 let ocean=oceanReady();const oceanCap=provisionCapacity(ocean),mixed=Math.floor((oceanCap+8)/2);assert.equal(oceanCap,44);
 ocean=act(ocean,{type:'assignShip',hullId:'legacy',fleetId:ocean.activeFleet},rng,T);assert.equal(provisionCapacity(ocean),mixed);assert.equal(ocean.food,mixed);
 ocean=act(ocean,{type:'assignShip',hullId:'legacy',fleetId:'reserve'},rng,T);assert.equal(provisionCapacity(ocean),oceanCap);assert.equal(ocean.food,mixed,'removing a ship never creates free food');
 for(let i=0;i<8;i++){const id=i?'west-caravel~'+(i+1):'west-caravel';ocean.ownedHulls.push(id);activeFleet(ocean).ships.push(id);ocean.shipPorts[id]=ocean.port;}
 assert.equal(provisionCapacity(ocean),Math.floor((oceanCap+8*8)/9));
});

test('old in-flight rations survive until arrival; docked saves adopt the new cap idempotently',()=>{
 const old={...initial(),food:80,water:75,supplies:75};delete old.provisionVersion;
 const docked=schema.parse(old);assert.equal(docked.food,8);assert.equal(docked.water,8);assert.equal(docked.gold,old.gold);assert.deepEqual(schema.parse(docked),docked);
 const departed=act(initial(),{type:'sail',index:portId('세비야')},rng,T);delete departed.provisionVersion;departed.food=80;departed.water=75;
 const migrated=schema.parse(departed);assert.equal(migrated.voyage.provisionGrace,true);assert.equal(migrated.food,80);assert.equal(migrated.water,75);assert.deepEqual(schema.parse(migrated),migrated);
 const tick=advanceVoyage(migrated,T+10000);assert.equal(tick.food,79);assert.equal(tick.water,74);
 const arrived=advanceVoyage(migrated,T+999999);assert.equal(arrived.voyage,null);assert.equal(arrived.food,8);assert.equal(arrived.water,8);assert.equal(arrived.gold,migrated.gold);
 const sailed=act(arrived,{type:'sail',index:0},rng,T+1000000);assert.equal(sailed.voyage.provisionGrace,false);assert.ok(sailed.food<=8);
});

test('every city has one office, real courts stay separate, and office services do not bypass royal guards',()=>{
 assert.equal(facilityNames.office,'공관');assert.equal(facilityNames.palace,'왕궁');assert.equal(facilityNames.governor,undefined);assert.equal(facilityNames.admiralty,undefined);
 for(const p of ports){assert.equal(p.facilities.filter(f=>f==='office').length,1);assert.equal(p.facilities.includes('palace'),p.id===308||!!courtByCity(p.name));}
 let s=act(initial(),{type:'admiral',index:4},rng,T);s=act(s,{type:'invest',qty:1500},rng,T);assert.equal(s.invested[s.port],1500);
 assert.throws(()=>act(s,{type:'edictAccept',mode:'trade'},rng,T),/자국|국적/);
 const p=portId('리스본');s.port=p;activeFleet(s).port=p;s.shipPorts.legacy=p;s.gold=50000;s=act(s,{type:'hireAdmiral',index:0},rng,T);assert.ok(s.ownedAdmirals.includes(0));
 s=act(s,{type:'switchadmiral',index:0},rng,T);assert.equal(s.admiral,0);
});

test.skip('future royal benefits remain editable data with no current economy, combat or catalog effects',()=>{
 const plan=JSON.parse(readFileSync('private/data/court-expansion-plan.json','utf8'));
 const records=[...plan.benefits,...plan.shipDesigns,...plan.edictCampaigns],ids=records.map(r=>r.id);
 assert.equal(plan.enabled,false);assert.equal(new Set(ids).size,ids.length);assert.equal(plan.benefits.length,16);assert.equal(plan.shipDesigns.length,11);
 for(const r of records){assert.equal(r.enabled,false);assert.equal(r.status,'draft');for(const id of r.dependencies??[])assert.ok(ids.includes(id),id);}
 assert.ok(plan.shipDesigns.every(h=>!hullById(h.id)));
 const s=initial(),t={...s,royalMerit:12000};assert.deepEqual(tariffs(s),tariffs(t));assert.equal(fleetPower(s),fleetPower(t));assert.equal(provisionCapacity(s),provisionCapacity(t));
});
