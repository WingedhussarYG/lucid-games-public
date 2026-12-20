import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {enterClubs,advanceClub,federation} from './club-routes.mjs'
import {validatePortableState} from './portable/routes.mjs'
import {langs,tr} from './i18n.mjs'
const {edition}=JSON.parse(readFileSync('portable/config.json'))
const all=Object.fromEntries(Object.keys(W.leagues).filter(l=>l!=='U').map(l=>[l,W.list(l)]))
const make=(t,y=2026,ranks=null)=>{
 const s={year:y,l:t.league,teamId:t.id,world:all,role:'gm',honours:[],cups:[],roster:[],queue:[],clubTables:ranks}
 enterClubs(s,all)
 return s
}
const cities=Object.values(all).flat()
const rights=Object.fromEntries(cities.map(t=>[t.id,make(t)]))
const kinds=Array.from({length:7},(_,i)=>Object.values(rights).find(s=>s.cups.some(c=>c.c===i)))
assert(kinds.every(Boolean))
const c4=kinds[4].cups.find(c=>c.c===4)
assert.deepEqual(c4.groups.map(g=>g.map(x=>x.id).filter(x=>!x.includes('-'))),[['JP2','KR4','TP3'],['KR1','TP1','JP12'],['JP15','TP2']])
assert(c4.field.some(t=>t.nation==='PH'&&t.league==='island'))
assert.equal(c4.fixtures.flat().length,36)
assert(!rights.PH0.cups.some(c=>c.c===4))
assert.equal(rights.ES0.cups[0].route,'clubLicense')
assert.equal(rights.FR12.cups[0].route,'clubWild')
assert.equal(rights.ES0.cups[0].fixtures.length,38)
assert.equal(rights.ES0.cups[0].field.length,20)
assert(!rights.US0.cups.length)
assert(!rights.AU0.cups.length)
assert.equal(rights.TP0.cups[0].route,'clubEast')
assert(rights.TP0.cups[0].field.filter(x=>x.route==='clubWest').length===8)
assert(rights.BR0.cups[0].field.some(t=>t.nation==='UY'))
for(const t of cities){
 const s=rights[t.id]
 const target=federation(s,t)
 if(t.league==='REG')assert.equal(target,t.nation)
 else assert.equal(target,t.league==='RS'&&s.clubSeats.rank<=4?'REG':'')
 if(s.clubSeats.rights.includes(0))assert(s.cups.length<=1)
}
const shuffled=Object.fromEntries(Object.entries(all).map(([l,teams])=>[l,teams.map(t=>t.id).reverse()]))
assert.equal(make(all.RS[15],2027,shuffled).clubSeats.rank,1)
assert.equal(make(all.RS[0],2027,shuffled).clubSeats.rank,16)
assert.equal(federation(make(all.RS[0],2027,shuffled),all.RS[0]),'')
assert(make(all.KR.at(-1),2027,shuffled).cups.some(c=>c.c===4))
assert(!make(all.KR[0],2027,shuffled).cups.some(c=>c.c===4))
const complete=(state,loseEarly=true)=>{
 let s=JSON.parse(JSON.stringify(state)),n=0
 while(s.queue.length){
  assert(++n<160)
  const q=s.queue.shift(),c=s.cups[q.index]
  assert.equal(new Set(c.entry).size,c.entry.length)
  const pairs=c.fixtures[0].map(pair=>pair.map(id=>c.field.find(t=>t.id===id)))
  assert.equal(new Set(pairs.flat().map(t=>t.id)).size,pairs.length*2)
  const pick=pairs.map(([a,b])=>loseEarly?+(a.id===s.teamId):+(b.id===s.teamId))
  advanceClub(s,c,q,pairs,pairs.map((p,i)=>p[pick[i]]),pick.map(w=>w?[68,73]:[78,65]))
  if(c.round===3)s=JSON.parse(JSON.stringify(s))
 }
 assert(s.cups.every(c=>c.stage==='clubComplete'&&c.field.length===1))
 assert.equal(s.honours.length,s.cups.length)
 return s
}
for(let i=0;i<kinds.length;i++){
 const s=kinds[i],a=complete(s),cup=a.cups.find(c=>c.c===i)
 assert.equal(cup.main.length,[20,32,32,48,12,8,12][i])
 if(i!==2)assert.deepEqual(a.cups.map(t=>t.c),s.cups.map(t=>t.c))
 const w=complete(s,false)
 assert(w.cups.every(c=>c.field[0].id===s.teamId))
}
const opt=Object.values(rights).find(s=>s.cups.some(c=>c.c===2&&c.opted))
assert(opt)
assert.equal(complete(opt).cups[1].route,'clubReserve')
assert.equal(complete(opt,false).cups.length,1)
assert(W.cupReserve(opt,0))
assert.equal(complete(opt).cups.length,1)
const legacyCheck=W.create('US')
assert(!W.dualRegister(legacyCheck))
legacyCheck.secondary='REG';legacyCheck.extra={log:[],registered:[]}
assert.equal(W.secondLeague(legacyCheck),'REG')
assert(W.dualRegister(legacyCheck))
assert(!W.dualRegister(legacyCheck))
let s=W.create('REG',0)
assert.equal(s.extra.local.length,7)
assert.equal(W.dualTable(s).length,8)
assert(!W.dualRegister(s))
assert(W.cupRoster(s,0,s.roster[3].id))
assert(!s.cups[0].registered.includes(s.roster[3].id))
let watched=0
while(s.queue.length){
 if(W.next(s).q.kind==='cup'&&W.next(s).pair&&!watched++){
  const m=W.begin(s)
  assert(!m.players[m.k].some(p=>p.id===s.roster[3].id))
  const copy=JSON.parse(JSON.stringify({...s,edition}));validatePortableState(copy)
  s=W.upgrade(copy)
 }
 W.advance(s)
}
assert(watched)
assert(W.dualTable(s).every(t=>t.l+t.w===14))
assert.equal(W.dualTable(s).reduce((n,t)=>n+t.pf-t.pa,0),0)
assert(s.history[0].dual.winner)
assert.equal(s.clubHistory[0].played,watched)
assert(s.clubHistory[0].lines.length>4)
assert.equal(s.clubTables.REG.length,W.leagues.REG)
W.rollover(s);assert(s.clubHistory.length)
for(const l of langs)for(const k of ['clubPrelim','clubReserve','clubSeats','clubGroups','clubRegionRule','clubLicense','clubEast','clubWest','clubFinals'])assert.notEqual(tr(k,l),k)
console.log(edition,'7 international club events, license, separate bids, opt-in qualifiers, federation access, roster, local standings, reload, rollover passed')
