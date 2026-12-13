// Run in a disposable checkout with tools/run_cases.py. No network or user saves.
import assert from 'node:assert/strict';
import {createCareer} from '../lib/engine';
import {CLUBS} from '../lib/catalog';
import {aiClubs} from '../lib/ai-plans';
import {marketDay, reserved} from '../lib/market-offers';
const state=createCareer({club:CLUBS[3].id,mode:'manager',manager:'QA',national:null,sandbox:false,slot:1});
const ai=aiClubs(state);
const player=state.players.find(p=>p.team && p.team!==state.club && !p.loan &&
  Object.hasOwn(ai.cash,p.team) && state.players.some(q=>q.team===p.team && q.id!==p.id && q.role===p.role));
assert(player,'Need a contracted seller with cover');
const from=player.team;
const rival=Object.keys(ai.cash).find(x=>x!==from && x!==state.club && !CLUBS.find(c=>c.id===x)?.guest && state.players.filter(p=>p.team===x).length<9);
assert(rival);
state.day=40; // outside the normal registration windows in the 40 baseline
player.availableDay=0;
ai.income[rival]=100_000_000; // ample wage room as well as cash
ai.cash[rival]=1_000_000_000;
const before={user:state.cash,seller:ai.cash[from],buyer:ai.cash[rival]};
state.offers={v:1,list:[{buyer:state.club,id:'qa-only',player:player.id,handle:player.handle,from,
 kind:'transfer',salary:30000,years:2,fee:100000,wage:30000,made:37,respondBy:40,
 year:state.year,round:1,status:'pending',rival}]};
player.salary=150000;
const prior=structuredClone(state);
const poor=structuredClone(state);aiClubs(poor).income[rival]=0;marketDay(poor);
assert.equal(poor.players.find(p=>p.id===player.id)!.team,from);
assert.equal(aiClubs(poor).cash[from],before.seller);
const loan=structuredClone(prior);loan.offers!.list[0].kind='loan';marketDay(loan);
assert.equal(loan.players.find(p=>p.id===player.id)!.loan?.owner,from);
assert.equal(aiClubs(loan).cash[from]-before.seller,before.buyer-aiClubs(loan).cash[rival]);
const free=structuredClone(prior);free.players.find(p=>p.id===player.id)!.team='';free.offers!.list[0].from='';marketDay(free);
assert.equal(aiClubs(free).cash[from],before.seller);assert.equal(free.players.find(p=>p.id===player.id)!.team,rival);
marketDay(state);
assert.equal(player.team,rival,'Fixture did not yield a rival win. Review eligibility and test setup.');
const after={user:state.cash,seller:aiClubs(state).cash[from],buyer:aiClubs(state).cash[rival],eligible:player.availableDay};
console.log({before,after});
assert.equal(state.cash,before.user);
assert.equal(reserved(state).count,0);
assert(after.buyer<before.buyer && after.seller>before.seller,'Rival transfer lacks both cash postings');
assert.equal(before.buyer-after.buyer,after.seller-before.seller);
assert.equal(aiClubs(state).moves[0].fee,before.buyer-after.buyer);
assert.equal(after.eligible,82);
assert(after.eligible>state.day,'Recheck registration date');
const snapshot=JSON.stringify(state);
marketDay(state);
assert.equal(JSON.stringify(state),snapshot,'Repeated settlement changed the state');
console.log('PASS: rival postings, registration delay, replay');
