import assert from 'node:assert/strict'
import * as W from './world.mjs'
import {step,finish,game,sum,seq,plan,substitute} from './match.mjs'
function verify(m){
 assert.equal(m.forfeit,undefined)
 assert.notEqual(...m.score)
 for(let i of [0,1]){
 const t=m.players[i]
 assert.equal(sum(t,p=>p.stat.pts),m.score[i])
 assert.equal(sum(t,p=>p.stat.sec),m.elapsed*5)
 assert.equal(m.elapsed,m.r.periods*m.r.duration+(m.q-m.r.periods)*300)
 assert.equal(sum(t,p=>p.stat.fg*2+p.stat.tp+p.stat.ft),m.score[i])
 assert.equal(sum(m.events,e=>e.a===i?e.pts:0),m.score[i])
 for(let e of m.events){assert.equal(new Set(e.five[i]).size,5);assert(e.clock>=0&&e.left>=0)}
 for(let p of t){assert(p.stat.pf<=m.r.limit);assert(Number.isFinite(p.stat.pm))}
 }
}
for(let l of ['US','KR','U']){
 let s=W.create(l,1,'gm',false,37)
 let m=W.begin(s)
 for(let j=0;j<52;j++)step(m)
 assert(!substitute(m,0,0,m.five[0][1]))
 let n=JSON.parse(JSON.stringify(m));finish(m);finish(n);assert.deepEqual(m,n)
 let avg=0,ot=0,gp=0,bytes=0
 for(let j=0;j<10;j++){
 let count=0
 while(s.phase!=='off'){
 assert(++count<300)
 let match=W.advance(s)
 if(match){verify(match);avg+=sum(match.score)/2;gp++;ot+=+(match.q>match.r.periods)}
 }
 assert(s.honours.some(h=>h[0]==='playoffs'))
 assert.equal(sum(s.teams,t=>t.w),sum(s.teams,t=>t.l))
 assert.equal(sum(s.teams,t=>t.pf),sum(s.teams,t=>t.pa))
 bytes=Math.max(bytes,JSON.stringify(s).length)
 W.rollover(s)
 assert(new Set(s.roster.map(p=>p.id)).size===s.roster.length)
 }
 console.log(l,{gp,avg:avg/gp,ot,bytes})
}
for(let l of Object.keys(W.leagues)){
 let s=W.create(l,0,'gm',false,234,'KR')
 let p=s.pool[0];assert(W.observe(s,p));assert(!W.observe(s,p))
 for(let j=0;j<3;j++)W.advance(s)
 assert.equal(s.reports[p.id].level,1)
 while(s.phase!=='off'){let m=W.advance(s);if(m)verify(m)}
 W.rollover(s);assert.equal(s.year,2027)
}
let s=W.create('KR'),p=s.pool.find(p=>p.source==='freeAgent');p.interest=99;p.salary=.01;s.sandbox=true
assert.equal(W.sign(s,p),'signed');assert.equal(W.sign(s,p),'ineligible')
for(let l of ['US','KR','U']){
 let a=W.squad(W.club(l,2),l,2026),b=W.squad(W.club(l,3),l,2026)
 let tempo=[0,2].map(pace=>sum(seq(80,i=>finish(game(i,l,[a,b],[{...plan(),pace},plan()])).events.length))/80)
 assert(tempo[0]<tempo[1]);console.log(l,tempo)
}
console.log('PASS')
const allIds=new Set()
for(const l in W.leagues)for(const t of W.list(l)){
 const team=W.squad(t,l,2026,true)
 assert(team.players.length>=8)
 for(let p of team.players){assert(!allIds.has(p.id));allIds.add(p.id)}
}
assert.equal(allIds.size,10670)
let a=W.create(),b=W.create('US',1,'owner',true)
assert.deepEqual(a.roster.map(p=>p.id),W.squad(b.teams[0],'US',2026).players.map(p=>p.id))
let x=b.roster[0],target=a.roster[0]
assert(W.trade(b,x,b.teams[0],0,0))
assert.equal(b.roster[0].id,target.id)
assert.equal(W.squad(b.teams[0],'US',2027).players[0].id,x.id)
assert(W.swap(b,b.reserve[0].id,b.roster[3].id))
console.log('Identity and transaction checks passed')
const d=W.create('US',1,'gm',false,115)
const staff=W.staffPool.find(a=>a.job===3&&a.grade===5)
assert(W.hire(d,staff.id));d.delegate=4;d.limit=3
let player=d.roster[0];player.years=1;player.option=false
assert(W.renumber(d,player,99));assert(!W.renumber(d,d.roster[1],99));assert(!W.renumber(d,player,100))
W.delegate(d);assert.equal(player.years,1);assert.equal(player.held,'limit')
d.limit=10;W.delegate(d);assert.equal(player.years,3)
let total=W.payroll(d);W.delegate(d);assert.equal(total,W.payroll(d))
assert.equal(new Set(W.staffPool.map(a=>a.id)).size,782)
assert(!W.renumber(d,player,NaN))
let dm=W.begin(d);assert.equal(dm.players[dm.k][0].no,99)
assert(!W.renumber(d,player,33));W.advance(d)
for(let t of d.teams){assert.equal(sum(d.book[t.id],r=>r[6]),t.pf)}
let old=JSON.parse(JSON.stringify(d));delete old.directors;delete old.book;delete old.staffPage;for(let p of old.roster)delete p.no
W.upgrade(old);assert.equal(new Set(old.roster.map(p=>p.no)).size,old.roster.length)
const k=W.create('KR',0,'gm',false,17)
for(let p of k.roster.slice(0,2))p.nation='US'
for(let p of k.roster.slice(2))p.nation='KR'
const km=W.advance(k)
for(let e of km.events)assert(e.five[km.k].filter(i=>km.players[km.k][i].foreign).length<=([2,3].includes(e.q)?2:1))
console.log('Delegation, shirt numbers, Korean rotations, league points and upgrade passed')
