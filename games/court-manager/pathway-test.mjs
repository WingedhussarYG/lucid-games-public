import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {sum} from './match.mjs'
import {validatePortableState} from './portable/routes.mjs'
import {tr,langs} from './i18n.mjs'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
function load(s){
 const clone=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(clone)
 return W.upgrade(clone)
}
function finish(s){while(s.queue.length)W.advance(s)}
for(const label of ['pathways','filmStudy','fieldStudy','interview','roleFit','desk','activity','junior','costMax','campus']){
 for(const lang of langs)assert.notEqual(tr(label,lang),label)
}
let s=W.create('US',0,'gm',true,119)
const after=id=>s.pool.find(p=>p.id===id)
let youth=s.pool.find(p=>p.youthTrack)
const {id,name}=youth
assert.equal(youth.age,16)
assert.equal(W.sign(s,youth),'ineligible')
assert(W.markProspect(s,youth))
const staff=W.staffPool.find(x=>x.job===0)
assert(W.hire(s,staff.id))
while(youth.games<4&&s.queue.length)W.advance(s)
assert(youth.games>=4)
const amount=W.cash(s)
assert(!W.observe(s,youth,'other',0))
assert(!W.observe(s,youth,'fieldStudy',3))
assert.equal(W.cash(s),amount)
const fee=W.scoutTerms(s,youth,'fieldStudy',0).fee
assert(W.observe(s,youth,'fieldStudy',0))
assert(!W.observe(s,youth,'filmStudy',0))
assert(!W.observe(s,s.pool[0],'filmStudy',0))
assert(Math.abs(amount-W.cash(s)-fee)<1e-7)
s=load(s)
while(s.scouts.length)W.advance(s)
assert.equal(s.reports[id].level,2)
assert.equal(s.reportLog[0].agent,staff.id)
assert.equal(s.reportLog[0].fee,fee)
const interest=after(id).interest
assert(W.observe(s,after(id),'interview'))
while(s.scouts.length)W.advance(s)
assert.equal(after(id).interest,interest+3)
assert.equal(W.estimate(s,after(id))[2],95)
const snapshot=JSON.stringify(s)
for(const key of W.circuits(s)){
 const rows=W.pathwayTable(s,key)
 assert.equal(rows.length,key==='campus'?365:8)
 assert.equal(sum(rows,t=>t.pf),sum(rows,t=>t.pa))
 assert.equal(sum(rows,t=>t.w),sum(rows,t=>t.l))
}
assert.equal(JSON.stringify(s),snapshot)
finish(s)
assert(W.estimate(s,after(id))[2]<95)
assert.equal(s.reportLog[0].confidence,95)
assert(!W.observe(s,after(id)))
for(const key of ['academy','school','campus','draft']){
 const p=after(id)
 assert.equal(p.name,name);assert.equal(p.source,key)
 assert(s.targets.includes(id))
 assert.equal(s.reportLog.filter(r=>r.id===id).length,2)
 finish(s)
 const log=W.pathwayLog(s,p)
 assert(log.length>=14)
 assert.equal(log.length,p.games)
 assert.equal(+(sum(log,r=>r.pts)/p.games).toFixed(1),p.ppg)
 const row=W.pathwayTable(s,p.path.key).find(t=>t.i===p.path.team)
 assert.equal(sum(log,g=>g.pf),row.pf)
 assert.equal(sum(log,g=>g.pa),row.pa)
 assert.equal(log.filter(g=>g.pf>g.pa).length,row.w)
 const copy=load(s)
 assert.deepEqual(W.pathwayLog(copy,copy.pool.find(x=>x.id===id)),log)
 if(key==='campus'){
  assert.equal(p.campus.pts,sum(log,g=>g.pts))
  assert.equal(W.sign(s,p),'ineligible')
 }
 if(key==='draft'){
  assert.equal(p.pathHistory.length,3)
  W.draftAdvance(s,true)
  assert(W.assess(s,p))
  assert.equal(W.sign(s,p),'signed')
  assert(!after(id));assert(!p.path)
  assert.equal(p.pathHistory.length,4)
  assert.equal(p.pathHistory[3].pts,sum(log,g=>g.pts))
  assert.equal(s.roster.filter(x=>x.id===id).length,1)
  load(s)
 }else{W.rollover(s);s=load(s)}
}
const u=W.create('U',0,'coach',true,111)
assert(!W.circuits(u).includes('campus'))
const first=u.pool.find(p=>p.youthTrack)
W.markProspect(u,first)
for(let i=0;i<2;i++){finish(u);W.rollover(u)}
const newcomer=u.pool.find(p=>p.id===first.id)
assert.equal(newcomer.age,18)
assert.equal(newcomer.pathHistory.length,2)
assert.equal(newcomer.source,'school')
assert(W.recruit(u,newcomer,0))
assert(u.targets.includes(first.id))
const old=W.create('KR')
W.advance(old);delete old.pathways;delete old.reportLog;delete old.notebook
const resumed=load(old)
assert(resumed.prePathways)
finish(resumed);W.rollover(resumed)
assert(resumed.pathways&&!resumed.prePathways)
const campus=W.create('U',0,'coach',true,114)
finish(campus)
const records=structuredClone(campus.book),home=campus.teamId
assert(W.takeProJob(campus,1))
const peers=campus.pool.filter(p=>p.source==='draft'&&p.campus&&p.campus.id!==home)
assert(peers.length>14);assert.equal(new Set(peers.map(p=>p.id)).size,peers.length)
for(const p of peers){
 const r=records[p.campus.id].find(r=>r[0]===p.id)
 assert.equal(p.name,r[1]);assert.equal(p.games,r[5]);assert.equal(p.campus.pts,r[6])
}
load(campus)
console.log(edition,'pathways, season progression, scouting, assignments, reload, old saves and draft signing passed')
