import * as W from './world.mjs'
import {step,finish,report,sum} from './match.mjs'
import {validatePortableState} from './portable/routes.mjs'
import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
function restore(s){
 const copy=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(copy)
 return W.upgrade(copy)
}
function complete(s){let n=0;while(s.queue.length){assert(++n<240);W.advance(s)}return s}
let s=W.create('US',0,'gm',true,421)
const other=s.teams[1]
assert(W.deal(s,[s.roster[0]],other,[0],0,10))
let snapshot=JSON.stringify(s)
assert(!W.deal(s,[s.roster[1]],other,[1],0,5))
assert.equal(JSON.stringify(s),snapshot)
s=restore(s);W.rollover(complete(s))
assert.equal(s.picks,1)
assert.equal(s.draftAssets[0].owner,other.id)
s=restore(s)
complete(s)
const protectedPick=s.draftSlot<=10
assert.equal(s.picks,protectedPick?2:1)
W.rollover(s)
if(protectedPick){
 assert.equal(s.picks,1);assert.equal(s.draftAssets[0].owner,other.id)
 W.rollover(complete(s))
}
assert.equal(s.pickLog.filter(a=>a.owner===other.id&&a.round===1).length,1)
const conveyed=s.pickLog.find(a=>a.owner===other.id)
assert(conveyed.used&&conveyed.player)
s=W.create('US',1,'gm',true,724)
let p=s.pool.find(p=>p.source==='freeAgent'&&p.rating<=72)
assert.equal(W.sign(s,p,1,1,false,'shortTerm'),'signed')
for(let i=0;i<10;i++)W.advance(s)
assert(!s.roster.includes(p))
let q=s.pool.find(p=>p.source==='freeAgent'&&p.age<=24&&p.rating<=72)
assert(q)
assert.equal(W.sign(s,q,1,1,false,'twoWay'),'signed')
assert.equal(q.allowance,50)
assert(W.renew(s,q))
assert.equal(q.contractType,'standard')
assert(W.annual(q,1)>q.salary)
q.years=1;q.option=true
assert(W.exercise(s,q));assert(!W.exercise(s,q))
assert(W.construct(s,'gym'));assert(!W.construct(s,'gym'))
for(let i=0;i<3;i++)W.advance(s)
assert.equal(W.me(s).facilities.gym,2)
assert.equal(Object.keys(s.world).length,20)
const recruit=s.pool.find(p=>p.foreignClub&&p.games>0)
const origin=recruit.foreignClub
assert.equal(W.sign(s,recruit),'signed')
assert.equal(W.sign(s,recruit),'ineligible')
assert.equal(recruit.seasons[0].team,origin.id)
s=restore(s)
const m=W.begin(s);for(let i=0;i<14;i++)step(m)
let copy=restore(s)
const original=JSON.stringify(m)
report(m,0);W.worldTable(s,'ES')
assert.equal(JSON.stringify(m),original)
assert.deepEqual(finish(m).events,finish(copy.live).events)
complete(s)
for(const [l,g] of Object.entries(s.world)){
 assert.equal(g.round,W.schedule(l).length)
 assert.equal(sum(g.rows,r=>r[2]),sum(g.rows,r=>r[3]))
 for(let [i,r] of g.rows.entries())assert.equal(sum(r.slice(5))+sum((g.splits||[]).filter(x=>x.club===i),a=>a.pts),r[2])
}
let career=s.careerId
assert(W.changeTeam(s,s.profile.offers[0]));assert.equal(s.careerId,career)
assert.equal(s.year,2027);W.advance(restore(s))
s=W.create('U',1,'coach',true,2)
let prospect=s.pool.find(x=>x.source==='portal'&&x.academic>=50&&x.interest>65)
for(let i=0;i<3;i++)assert(W.recruit(s,prospect,i))
assert.equal(W.sign(s,prospect),'signed')
assert(prospect.red)
for(let i=0;i<3;i++)W.advance(s)
assert.equal(prospect.gp,0);assert(!prospect.red)
assert(W.funding(s).count<=15)
complete(s)
assert(!(s.selection.seed&&s.selection.nit))
const student=s.roster.find(x=>x.eligible>=2&&!x.reserve)
if(!student.declared)assert(W.declare(s,student))
assert(W.combine(s,student));assert(!W.combine(s,student))
assert(W.declare(s,student));assert(!student.declared)
assert(W.transfer(s,student,false))
assert(!W.transfer(s,student,false))
W.rollover(s);s=restore(s)
assert(!s.roster.some(p=>p.id===student.id))
assert.equal(Object.values(s.book).flat().filter(x=>x[0]===student.id).length,1)
for(let i=0;i<4;i++){complete(s);W.rollover(s)}
assert(s.alumni.some(a=>a.id===student.id&&a.seasons.length>=2))
console.log(edition,'rights, eligibility, world totals, scouting and deterministic play passed')
