import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {validatePortableState} from './portable/routes.mjs'
import {sum} from './match.mjs'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
function resume(s){
 const v=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(v);return W.upgrade(v)
}
function end(s){
 while(s.queue.length)W.advance(s)
 return s
}
for(let seed=111;seed<=120;seed++){
 const s=W.create('U',0,'coach',false,seed)
 while(s.phase==='regular')W.advance(s)
 let copy=resume(s)
 while(!s.selection){W.advance(s);W.advance(copy)}
 assert.deepEqual(s.selection,copy.selection)
 const {mainIds,nitIds,automatic}=copy.selection
 assert.equal(mainIds.length,76);assert.equal(nitIds.length,24)
 assert.equal(new Set([...mainIds,...nitIds]).size,100)
 assert(automatic.every(id=>mainIds.includes(id)))
 const draw=copy.cups.at(-1).opening.flat()
 assert.equal(new Set(draw).size,24)
 assert.equal(draw.filter(id=>automatic.includes(id)).length,12)
 if(seed===111){
   const old=structuredClone(s)
   delete old.selection.mainIds
   old.cups.at(-1).field[0]=old.cups.at(-1).field[1]
   assert.deepEqual(resume(old).selection,s.selection)
   while(copy.queue.length){copy=resume(copy);W.advance(copy)}
   end(s);assert.deepEqual(s.honours,copy.honours);assert.deepEqual(s.results,copy.results)
 }
}
for(const l of ['TW','TP'])for(let i=0;i<W.leagues[l];i++){
 const s=W.create(l,i)
 assert(W.quota(s,s.roster))
 while(!W.next(s)?.pair)W.advance(s)
 const m=W.begin(s)
 for(const t of m.teams)assert(W.quota({...s,teamId:t.id},t.players))
}
for(const l of ['US','KR','ES']){
 let s=W.create(l,0,'gm',false,111,'KR')
 const opening=s.roster.filter(x=>x.years===1&&x.age<39)
 while(s.phase==='regular'){
  W.advance(s)
  for(const o of s.mail.filter(x=>x.key==='renew'&&x.months)){
   assert(!o.closed);assert(o.due>s.day)
  }
 }
 assert.equal(W.me(s).pf,sum(W.leaderboard(s).filter(x=>x.t.id===s.teamId),x=>x.r[6]))
 assert.equal(W.me(s).pf,sum(s.roster,p=>p.splits?.league?.pts||0))
 if(l==='US')assert(s.moves.some(x=>x.player))
 for(const move of s.moves.filter(x=>x.player)){
  const t=s.teams.find(t=>t.id===move.team)
  assert(s.book[t.id].some(r=>r[0]===move.player))
  assert(W.squad(t,l,s.year).players.some(p=>p.id===move.player))
  assert(!s.pool.some(p=>p.id===move.player))
 }
 W.rollover(end(s));s=resume(s)
 assert(opening.every(x=>s.pool.some(p=>p.id===x.id)))
}
let s=W.create('US',0,'gm',false,111)
const id=s.pool.filter(p=>p.source==='freeAgent'&&p.age>=18).sort((a,b)=>a.interest-b.interest)[0].id
for(let i=0;i<8;i++){
 s=resume(s);let p=s.pool.find(x=>x.id===id)
 assert.equal(W.sign(s,p,1,2),'counter')
 assert.equal(s.pending.length,1);assert.equal(p.interest,32)
}
s=W.create('US',0,'coach',false,111)
const cash=W.cash(s)
assert.equal(W.sign(s,s.pool[0]),'ineligible');assert(!W.construct(s,'gym'));assert(!W.hire(s,W.staffPool[0].id))
assert(!W.waive(s,s.roster[0]));assert(!W.trade(s,s.roster[0],s.teams[1],0,1));assert.equal(W.cash(s),cash)
for(const l of ['KR','US']){
 s=end(W.create(l,0,'national',false,111,'KR'))
 const r=s.profile.years[0]
 assert.equal(r.team,'KR');assert.equal(r.w+r.l,s.results.length);assert(!r.rank)
 assert.equal(s.history[0].league,'N')
}
console.log(edition,'saved draws, deadlines, foreign slots, FA continuity, permissions, competition splits and national records passed')
const club=W.create('US',0,'gm',true,111)
assert(W.found(club,'Test Club','#016a4b'))
assert(!W.found(club,'Another Club','#016a4b'))
const agent=W.staffPool.find(x=>x.job===3&&x.grade===5)
assert(W.hire(club,agent.id))
club.approval=true;club.delegate=4;club.limit=15
const star=club.roster[0]
star.years=1
W.delegate(club)
assert(star.review&&star.years===1)
assert(W.decideRenewal(club,star,true))
assert(!W.decideRenewal(club,star,true))
const prospect=club.pool.find(x=>x.source==='draft')
assert(W.assess(club,prospect))
assert(!W.assess(club,prospect))
console.log(edition,'founding, renewal approval and prospect workout passed')
