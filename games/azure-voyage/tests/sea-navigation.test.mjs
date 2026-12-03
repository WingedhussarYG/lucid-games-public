import {gameReady} from './language-fixture.mjs';
import assert from 'node:assert/strict';
import {writeFileSync} from 'node:fs';
import graph from '../lib/ocean-graph.json' with {type:'json'};
import {clearSeaSegment} from '../lib/sea-visibility.ts';
import {waterways} from '../lib/waterways.ts';
import {oceanRoute,geoKm,positionOnRoute,portAnchorage,SEA_ROUTE_VERSION} from '../lib/sea-route.ts';
import {ports,portId} from '../lib/world.ts';
import {initial,schema,act,advanceVoyage,shipCrew,tavernOffers} from '../lib/game.ts';
import {voyageMotion} from '../lib/wind.ts';
import {hullById,shipComplement,hullArt,hulls} from '../lib/ships.ts';
const T=1900000000000;
const nodeIds=new Map(graph.nodes.map((p,i)=>[p.join(','),i])),edgeIds=new Set();
for(let i=0;i<graph.edges.length;i+=2){const a=graph.edges[i],b=graph.edges[i+1];edgeIds.add(`${Math.min(a,b)}:${Math.max(a,b)}`);}
const riverEdges=new Set();
const key=(a,b)=>[a.join(','),b.join(',')].sort().join('|');
for(const w of waterways.filter(w=>w.port)){for(let i=1;i<w.points.length;i++)riverEdges.add(key(w.points[i-1],w.points[i]));const mouth=w.points.at(-1);let nearest=graph.nodes[0],distance=Infinity;for(const p of graph.nodes){const d=geoKm(mouth,p);if(d<distance){distance=d;nearest=p;}}riverEdges.add(key(mouth,nearest));}
const pairs=[['리스본','세비야'],['마르세유','바르셀로나'],['런던','암스테르담'],['나폴리','베네치아'],['이스탄불','오데사'],['시애틀','밴쿠버'],['리스본','나가사키'],['동래·부산','사카이'],['호놀룰루','나가사키'],['알렉산드리아','아덴'],['덩저우·펑라이','해랑도'],['나하','청람도'],['상하이','난징'],['난징','우한'],['호바트','집행 전단 임시 주둔 기지']];
const results=[];
for(const [an,bn] of pairs){const a=ports[portId(an)],b=ports[portId(bn)];assert.ok(a&&b,`${an}/${bn}`);const r=oceanRoute([a.lon,a.lat],[b.lon,b.lat]);assert.deepEqual(r.points[0],portAnchorage(a.id));assert.deepEqual(r.points.at(-1),portAnchorage(b.id));assert.ok(r.points.length<4096);for(let i=1;i<r.points.length;i++){const u=nodeIds.get(r.points[i-1].join(',')),v=nodeIds.get(r.points[i].join(','));assert.ok(u!==undefined&&v!==undefined&&(u===v||edgeIds.has(`${Math.min(u,v)}:${Math.max(u,v)}`))||riverEdges.has(key(r.points[i-1],r.points[i]))||clearSeaSegment(r.points[i-1],r.points[i]),'Every leg must be certified sea visibility or an explicit river centerline');}const summed=r.points.slice(1).reduce((km,p,i)=>km+geoKm(r.points[i],p),0);assert.equal(r.km,Math.round(summed));assert.deepEqual(positionOnRoute(r.points,0),r.points[0]);assert.deepEqual(positionOnRoute(r.points,1),r.points.at(-1));results.push({from:a.id,to:b.id,...r,riverLegs:r.points.slice(1).flatMap((p,i)=>riverEdges.has(key(r.points[i],p))?[[r.points[i],p]]:[])});}
assert.ok(results[0].points.length>2,'Short nearby voyages must also avoid land');
// Returned routes cannot mutate cached server geometry.
const a=ports[0],b=ports[1],first=oceanRoute([a.lon,a.lat],[b.lon,b.lat]),good=first.points[0][0];first.points[0][0]=0;assert.equal(oceanRoute([a.lon,a.lat],[b.lon,b.lat]).points[0][0],good);
// Legacy active voyages are rerouted without extra elapsed days or rations.
const departed=act(gameReady(),{type:'sail',index:1},()=>.3,T),legacy=structuredClone(departed);delete legacy.voyage.pathVersion;delete legacy.voyage.travelled;delete legacy.voyage.stepKm;delete legacy.voyage.disaster;legacy.voyage.points=[[0,0],[12,12]];legacy.voyage.km=1000;legacy.voyage.baseSpeed=200;
const untouched=JSON.stringify(legacy),migrated=schema.parse(legacy);assert.equal(JSON.stringify(legacy),untouched);assert.equal(migrated.voyage.startedAt,T);assert.equal(migrated.voyage.days,legacy.voyage.days);assert.equal(migrated.voyage.processed,0);assert.equal(migrated.food,departed.food);assert.equal(migrated.water,departed.water);assert.equal(migrated.voyage.pathVersion,SEA_ROUTE_VERSION);
assert.ok(Math.abs(voyageMotion(legacy.voyage,T+12000).fraction-voyageMotion(migrated.voyage,T+12000).fraction)<1e-9);assert.deepEqual(schema.parse(migrated),migrated);assert.equal(advanceVoyage(migrated,T+10000).food,departed.food-1);
// Stable per-ship manifests, migration, reassignment and server ownership gates.
let fleet={...gameReady(),crew:[0,2],ownedHulls:['west-caravel']};delete fleet.crewPosts;delete fleet.fleets;delete fleet.activeFleet;delete fleet.shipHP;delete fleet.shipPorts;fleet=schema.parse(fleet);assert.deepEqual(shipCrew(fleet,'legacy'),[0,2]);fleet=act(fleet,{type:'assignSailor',index:2,hullId:'west-caravel'},()=>.5,T);assert.deepEqual(shipCrew(fleet,'west-caravel'),[2]);assert.deepEqual(shipCrew(fleet,'legacy'),[0]);assert.equal(fleet.gold,8000);assert.equal(fleet.day,1);
fleet=act(fleet,{type:'flagship',hullId:'west-caravel'},()=>.5,T);assert.deepEqual(shipCrew(fleet,'legacy'),[0]);assert.deepEqual(shipCrew(fleet,'west-caravel'),[2]);assert.deepEqual(schema.parse(JSON.parse(JSON.stringify(fleet))),fleet);
fleet=act(fleet,{type:'assignSailor',index:2,hullId:'reserve'},()=>.5,T);assert.deepEqual(shipCrew(fleet,'reserve'),[2]);assert.throws(()=>act(fleet,{type:'assignSailor',index:5,hullId:'legacy'},()=>.5,T));assert.throws(()=>act(fleet,{type:'assignSailor',index:2,hullId:'west-first-rate'},()=>.5,T));assert.throws(()=>act({...departed,crew:[0]},{type:'assignSailor',index:0,hullId:'legacy'},()=>.5,T+1));
let recruitment={...gameReady(),gold:100000,seed:4343};const offer=tavernOffers(recruitment,T)[0];assert.notEqual(offer,undefined);recruitment=act(recruitment,{type:'recruit',index:offer},()=>.5,T);assert.equal(recruitment.crewPosts[offer],recruitment.flagship);
for(const h of hulls){assert.ok(shipComplement(h)>0);assert.ok(h.legendaryArt!==undefined?h.legendaryArt>=0&&h.legendaryArt<5:h.artIndex!==undefined?h.artIndex>=0&&h.artIndex<16:hullArt(h).index>=0&&hullArt(h).index<10);}
if(process.env.NAV_ROUTE_REPORT)writeFileSync(process.env.NAV_ROUTE_REPORT,JSON.stringify(results));
console.log(`PASS: ${results.length} difficult sea routes use certified sea shortcuts and river edges; cache isolation, old voyage continuity, per-ship assignment, recruitment and ownership gates.`);
