import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {nationalSeason} from './national.mjs'
import {seniorBoard,seniorText} from './national-view.mjs'
import {validatePortableState} from './portable/routes.mjs'
const {edition}=JSON.parse(readFileSync('portable/config.json'))
const reload=s=>{
 const copy=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(copy)
 return W.upgrade(copy)
}
function checkRound(comp){
 const seen=new Set()
 for(const pair of comp.fixtures[0])for(const id of pair){
  assert(comp.field.some(t=>t.id===id))
  assert(!seen.has(id),'duplicate appearance '+id)
  seen.add(id)
 }
}
const unique=(xs,k)=>{assert.equal(xs.length,k);assert.equal(new Set(xs).size,k)}
let s=W.create('US',0,'national',false,111,'KR')
const advance=()=>{
 let i=0,stage=''
 while(s.queue.length){
  assert(i++<140)
  const n=W.next(s)
  if(n.comp?.federation){
   checkRound(n.comp)
   if(stage!==n.comp.stage){
    stage=n.comp.stage
    s=reload(s)
    assert.deepEqual(W.next(s).pair,n.pair)
   }
  }
  W.advance(s)
 }
 assert.equal(s.phase,'off')
}
assert.equal(W.toggleCall(s,s.call[0]),true)
const replacement=s.ntShort.find(id=>!s.call.includes(id))
assert(W.toggleCall(s,replacement))
unique(s.call,12)
assert(!W.toggleCandidate(s,replacement))
assert(!W.ntEligible(s,{age:27,nation:'JP'}))
assert(!W.ntEligible(s,{age:27,nation:'KR',juniorDuty:20}))
while(!W.next(s)?.pair)W.advance(s)
const banned=s.call[0]
s.passports[banned]={federation:'FR'}
W.begin(s);assert(!s.call.includes(banned));unique(s.call,12)
delete s.passports[banned]
const midway=reload(s)
W.advance(s);W.advance(midway)
assert.deepEqual(s.results,midway.results)
advance()
const wc=s.cups.find(c=>c.c===0)
assert.equal(wc.year,2027)
unique(wc.qualifiedEntry,80)
assert.equal(wc.stages[1].groups.length,20)
assert.equal(wc.stages[2].groups.length,10)
for(const g of wc.stages[2].groups)for(const t of g)assert.equal(t.w+t.l,12)
unique(wc.finals,32)
unique(wc.ranking,32)
assert(wc.finals.includes('QA'))
assert.deepEqual(W.areas.map(g=>wc.finals.filter(t=>g.includes(t)).length),[7,8,12,5])
unique(s.worldFinish.ranking,84)
W.rollover(s);s=reload(s)
const o=s.cups[0]
assert.equal(o.year,2028)
assert(!o.reconstructed)
assert.deepEqual(o.world,wc.ranking)
assert.equal(o.host,'US')
unique([o.host,...o.direct],8)
assert(!o.preliminary.flat().includes(o.host))
assert.deepEqual(o.preliminary.map(x=>x.length),[6,6,8,8,6])
unique(o.fromWorld,19)
for(const id of o.fromWorld)assert(o.world.includes(id))
assert.deepEqual(o.reserved,[3,0,1].map(i=>wc.ranking.find(id=>W.areas[i].includes(id)&&!o.direct.includes(id)&&id!==o.host)))
assert(o.direct.includes(wc.ranking[0])||o.host===wc.ranking[0])
advance()
const olympics=s.cups[0]
unique(olympics.preWinners,5)
unique(olympics.lastChance,24)
unique(olympics.lastWinners,4)
unique(olympics.finals,12)
for(const t of [...o.direct,o.host])assert(!olympics.lastChance.includes(t)&&olympics.finals.includes(t))
for(const id of olympics.preWinners)assert(olympics.lastChance.includes(id))
for(const id of olympics.lastWinners)assert(olympics.finals.includes(id))
const legacy=nationalSeason({year:2027,nat:'KR',hostApproval:{2028:false},history:[{year:2026,honours:[['national',0,'KR']]}]},W.areas,['#fff'],()=>0)[0]
assert(legacy.reconstructed&&legacy.world[0]==='KR'&&!legacy.host)
unique(legacy.direct,8)
W.rollover(s)
advance()
for(const [c,n] of [[2,24],[3,16],[4,12],[5,16]]){
 const t=s.cups.find(x=>x.c===c)
 assert(t.stages[0].results.length&&t.stages[1].results.length)
 assert.deepEqual(t.stages.slice(0,3).map(x=>x.name),['pre','qualifying','finals'])
 unique(t.finals,n);unique(t.ranking,n)
 if(c===3)assert(t.qualifiedEntry.includes('AU')&&t.qualifiedEntry.includes('NZ'))
}
W.rollover(s)
advance()
const games=s.cups.find(c=>c.c===6)
assert(!games.entry.includes('AU')&&!games.entry.includes('NZ'))
assert(games.projected)
assert.equal(s.seniorHistory.length,7)
for(const lang of ['ko','en','ja','zh','es','de','fr']){
 const concat=(...args)=>args.join(' ')
 const out=seniorBoard(s,{lang,T:String,esc:String,country:String,panel:concat,line:concat,table:concat})
 assert(out.includes(seniorText(lang,'finished'))&&!out.includes('undefined'))
}
const dual=W.create('KR',0,'gm',false,321,'KR')
while(!W.next(dual)?.nt||!W.next(dual)?.pair)W.advance(dual)
const roster=dual.roster.filter(p=>W.ntEligible(dual,p))
dual.call=roster.slice(0,8).map(p=>p.id)
W.advance(dual)
assert(roster.some(p=>p.ntReturn&&W.unavailable(p)))
const active=roster.filter(p=>p.ntReturn)
while(dual.queue.length&&W.next(dual).nt)W.advance(dual)
const next=W.begin(dual)
if(next)for(const p of active.filter(p=>p.ntReturn))assert(!next.players[next.k].some(t=>t.id===p.id))
for(let i=0;i<4&&dual.queue.length;i++)W.advance(dual)
console.log(edition,'senior cycle, 80 regional qualifiers, 32 WC, 7+host+4, 19+5, four continental cups and regional Games passed')
