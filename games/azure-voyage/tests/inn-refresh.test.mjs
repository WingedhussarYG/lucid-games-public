import test from 'node:test';
import assert from 'node:assert/strict';
import {act,initial,schema,tavernCandidates,tavernOffers,tavernRefreshReason} from '../lib/game.ts';
import {gameReady} from './language-fixture.mjs';
import {ports,portId,sailors} from '../lib/world.ts';
import {INN_REFRESH_MS,INN_REFRESH_COST,nextInnRefresh} from '../lib/port-services.ts';

const T=1900000800000;
function fixture(sandbox=false){
 const s=gameReady();s.seed=17737;s.sandbox=sandbox;s.sandboxResourcesGranted=sandbox;
 // A paid replacement starts with a known, nonempty roster.
 s.innVisitors[s.port]={epoch:Math.floor(T/INN_REFRESH_MS),indices:tavernCandidates(s).slice(0,1)};
 return s;
}

test('paid inn refresh charges both modes and adds a new visitor without changing unrelated progress',()=>{
 assert.equal(INN_REFRESH_COST,500);
 for(const sandbox of [false,true]){
  const s=fixture(sandbox),before=structuredClone(s),visitors=tavernOffers(s,T);
  const refreshed=act(s,{type:'refreshInn'},()=>.99,T);
  assert.equal(refreshed.gold,s.gold-500);assert.equal(refreshed.day,s.day);assert.equal(refreshed.seed,s.seed);
  assert.ok(tavernOffers(refreshed,T).some(i=>!visitors.includes(i)));
  assert.deepEqual(refreshed.crew,s.crew);assert.deepEqual(refreshed.ownedAdmirals,s.ownedAdmirals);
  assert.deepEqual(refreshed.crewPosts,s.crewPosts);assert.deepEqual(s,before);
  const empty=fixture(sandbox);empty.innVisitors[empty.port].indices=[];
  assert.ok(tavernOffers(act(empty,{type:'refreshInn'},()=>.99,T),T).length>0);
 }
});

test('paid visitors survive reloads and port changes, and expire at the original hourly boundary',()=>{
 const s=fixture(),other={...s,port:portId('세비야')},otherOffers=tavernOffers(other,T);
 const refreshed=act(s,{type:'refreshInn'},()=>.99,T),offers=tavernOffers(refreshed,T),boundary=nextInnRefresh(T);
 const loaded=schema.parse(JSON.parse(JSON.stringify(refreshed)));
 assert.deepEqual(tavernOffers(loaded,T+1234),offers);
 assert.deepEqual(tavernOffers({...loaded,day:loaded.day+10},boundary-1),offers);
 assert.deepEqual(tavernOffers({...loaded,port:other.port},T),otherOffers);
 assert.deepEqual(tavernOffers(loaded,boundary),tavernOffers({...loaded,innVisitors:{}},boundary));
 const legacy=structuredClone(s);delete legacy.innVisitors;assert.deepEqual(schema.parse(legacy).innVisitors,{});
});

test('new visitors can be hired immediately and recruitment rejects visitors who have left',()=>{
 const s={...fixture(),gold:1000000},oldVisitor=tavernOffers(s,T)[0],refreshed=act(s,{type:'refreshInn'},()=>.99,T);
 assert.throws(()=>act(refreshed,{type:'recruit',index:oldVisitor},()=>.5,T),/없는 항해사/);
 const visitor=tavernOffers(refreshed,T)[0],hired=act(refreshed,{type:'recruit',index:visitor},()=>.5,T);
 assert.ok(hired.crew.includes(visitor));assert.ok(!tavernOffers(hired,T).includes(visitor));
 assert.ok(hired.gold<refreshed.gold);
});

test('refresh keeps regional and investment gates and excludes every already hired sailor',()=>{
 const s=fixture();s.crew=[tavernCandidates(s).at(-1)];s.crewPosts[s.crew[0]]='reserve';s.innVisitors[s.port].indices=[];
 const refreshed=act(s,{type:'refreshInn'},()=>.5,T),offers=tavernOffers(refreshed,T);
 assert.ok(offers.length>0);
 for(const id of offers){assert.ok(!s.crew.includes(id));assert.ok(!sailors[id].elite);assert.ok(sailors[id].ports.includes(ports[s.port].name));}
 const elite=sailors.findIndex(p=>p.elite&&p.ports.includes(ports[s.port].name));assert.ok(elite>=0);
 const invested={...refreshed,invested:{[s.port]:400000000}};
 const withElite=act(invested,{type:'refreshInn'},()=>.5,T);assert.ok(tavernOffers(withElite,T).includes(elite));
});

test('unavailable, complete and unaffordable refreshes never charge or mutate a save',()=>{
 for(const sandbox of [false,true]){
  const poor=fixture(sandbox);poor.gold=499;const before=structuredClone(poor);
  assert.throws(()=>act(poor,{type:'refreshInn'},()=>.5,T),/부족/);assert.deepEqual(poor,before);
  const all=fixture(sandbox);all.innVisitors[all.port].indices=tavernCandidates(all);
  assert.match(tavernRefreshReason(all,T),/이미 모두/);assert.throws(()=>act(all,{type:'refreshInn'},()=>.5,T),/이미 모두/);
  const full=fixture(sandbox);full.crew=tavernCandidates(full);full.crewPosts=Object.fromEntries(full.crew.map(i=>[i,'reserve']));
  assert.throws(()=>act(full,{type:'refreshInn'},()=>.5,T),/남아 있지/);
 }
 const nonHub={...fixture(),port:portId('파루')};assert.throws(()=>act(nonHub,{type:'refreshInn'},()=>.5,T),/모집 거점/);
 let untranslated=act(initial(),{type:'admiral',index:0},()=>.5,T);untranslated.port=portId('도쿄·에도');
 assert.throws(()=>act(untranslated,{type:'refreshInn'},()=>.5,T),/언어|일본어/);
 const sailing=act(fixture(),{type:'sail',index:portId('세비야')},()=>.5,T);
 assert.throws(()=>act(sailing,{type:'refreshInn'},()=>.5,T),/항해 중/);
});
