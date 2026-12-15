import assert from 'node:assert/strict'
import * as W from './world.mjs'
import {report,sum} from './match.mjs'
import {validatePortableState} from './portable/routes.mjs'
import fs from 'node:fs'
const edition=JSON.parse(fs.readFileSync('portable/config.json')).edition
const save=s=>{s.edition=edition;const v=JSON.parse(JSON.stringify(s));validatePortableState(v);return W.upgrade(v)}
const s=W.create('US',0,'gm',true,802,'US')
const p=s.roster[0];p.hurt=3
assert(W.recover(s,p));assert(!W.recover(s,p,true))
for(let i=0;i<3;i++)W.advance(s)
assert(p.ramp===3&&!p.hurt)
assert(W.talk(s,p,true));assert(!W.talk(s,p,true))
const old=s.pool[0];assert(W.observe(s,old));assert(!W.observe(s,old))
for(let i=0;i<3;i++)W.advance(s)
assert(!p.trial&&s.reports[old.id].level===1)
const before=JSON.stringify(s),other=s.teams[1]
assert(!W.deal(s,[p,p],other,[1,2],1));assert.equal(before,JSON.stringify(s))
const good=s.roster.filter(p=>!p.hurt).slice(0,2)
assert(W.deal(s,good,other,[0,1],1));assert.equal(s.draftAssets[1].owner,other.id)
assert.equal(s.picks,1)
for(let t of s.teams)assert.equal(sum(W.leaderboard(s).filter(r=>r.t===t),x=>x.r[6]),t.pf)
const restored=save(s)
assert.deepEqual(W.advance(s)?.score,W.advance(restored)?.score)
for(let i=0;i<2;i++){
 const stats=report(s.last,i)
 assert.equal(sum(Object.values(stats.periods)),s.last.score[i])
 assert.equal(sum(stats.zones,r=>r[1]),sum(s.last.players[i],p=>p.stat.fga))
}
let univ=W.create('U',2,'coach',true,196)
let c=univ.pool.find(p=>p.age>=18&&p.academic>=50&&p.interest>=70)
assert.notEqual(W.sign(univ,c),'signed')
for(let i=0;i<3;i++)assert(W.recruit(univ,c,i))
assert(!W.recruit(univ,c,2));assert.equal(W.sign(univ,c),'signed')
let career=univ.careerId
while(univ.phase!=='off')W.advance(univ)
if(!c.declared&&c.eligible>1)assert(W.declare(univ,c))
const pts=c.stat.pts,id=c.id
assert(W.takeProJob(univ,(W.leagues.US-univ.year%W.leagues.US)%W.leagues.US));assert.equal(univ.careerId,career)
univ=save(univ)
let prospect=univ.pool.find(x=>x.id===id)
assert.equal(prospect.campus.pts,pts)
W.draftAdvance(univ,true);assert.equal(univ.draft.order[univ.draft.cursor].owner,univ.teamId)
assert.equal(W.sign(univ,prospect),'signed')
assert.equal(W.sign(univ,prospect),'ineligible')
W.rollover(univ);univ=save(univ)
assert.equal(univ.roster.find(p=>p.id===id).seasons[0].pts,pts)
assert.equal(univ.roster.find(p=>p.id===id).gp,0)
assert.equal(univ.l,'US')
W.advance(univ)
let nat=W.create('US',0,'national',false,852,'KR')
while(nat.phase!=='off')W.advance(nat)
assert(nat.cups.some(c=>c.stats))
for(const cup of nat.cups)for(const rows of Object.values(cup.stats||{}))
 for(const r of rows)assert.equal(r[6],2*r[10]+r[12]+r[13])
save(nat)
console.log(edition,'career checks passed')
