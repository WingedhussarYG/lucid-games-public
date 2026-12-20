import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {validatePortableState,fingerprint} from './portable/routes.mjs'
const {edition}=JSON.parse(readFileSync('portable/config.json'))
function reload(s){
 const clone=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(clone)
 return W.upgrade(clone)
}
function end(s){
 let limit=400
 while(s.queue.length){assert(limit--);W.advance(s)}
 assert.equal(s.phase,'off')
}
for(const l in W.leagues){
 const balance=Array(W.leagues[l]).fill(0)
 for(const d of W.schedule(l))for(const [i,j] of d){balance[i]++;balance[j]--}
 assert(balance.every(x=>Math.abs(x)<=1),l)
}
{
 let s=W.create('RS',2,'owner',false,321)
 const id=s.careerId,team=s.teamId
 assert(W.pyramidMode(s))
 assert(W.detailLeague(s,'JP')&&W.detailLeague(s,'KR'))
 assert(W.dualRegister(s))
 const id0=s.roster[0].id
 assert(W.registerExtra(s,id0))
 assert(!s.extra.registered.includes(id0))
 assert(W.sellPasses(s,30,15))
 const sold=s.tickets.total
 assert(!W.sellPasses(s,30,15))
 assert.equal(W.me(s).budget,15000000+sold)
 assert.equal(s.parentSupport.books.net,0)
 W.me(s).l=1000
 for(let i=0;i<7;i++)W.advance(s)
 s=reload(s)
 assert(!W.dualRegister(s)&&!W.registerExtra(s,id0))
 assert(s.world.JP.detailed&&s.world.KR.detailed)
 end(s)
 assert.equal(s.extra.log.length,2*W.leagues.REG)
 assert(!s.roster[0].splits.dual)
 assert(W.dualTable(s).every(t=>t.w+t.l===40))
 assert.equal(s.tickets.earned,sold)
 assert.equal(new Set(s.tickets.played).size,s.tickets.days.length)
 assert.equal(s.profile.years[0].move,'relegated')
 assert(!W.takeLeague(s,'JP',2))
 W.rollover(s)
 assert(s.upper&&!W.begin(s));assert.equal(s.teams.length,8)
 s=reload(s);W.me(s).w=999;W.me(s).l=0
 // Force the promotion boundary without relying on match variance.
 for(const t of s.teams)if(t.id!==team)t.l=999
 end(s);assert.equal(s.profile.years[0].move,'promoted')
 W.rollover(s);s=reload(s)
 assert(!s.upper&&s.career.clubJob&&s.careerId===id&&s.teamId===team&&W.begin(s))
 assert.equal(s.ticketHistory[0].earned,sold)
}
{
 let s=W.create('KR',1,'gm',false,61)
 const id=s.careerId
 end(s)
 const t=W.worldTable(s,'ES')[0],p=W.squad(t,'ES',s.year).players[0]
 assert(W.takeLeague(s,'ES',t.i))
 assert.equal(s.teamId,t.id);assert.equal(s.careerId,id)
 assert(s.passports[p.id].games.some(x=>x[1]==='ES'))
 assert(s.world.KR&&!s.world.ES)
 s=reload(s);end(s)
 assert(W.takeLeague(s,'KR',1));assert.equal(reload(s).profile.years.length,2)
}
{
 let s=W.create('KR',1,'gm',false,123)
 const p=s.roster[7];p.age=20
 assert(W.sendDown(s,p,2,3));assert(!W.eligible(s).includes(p))
 assert(!W.waive(s,p));assert(!W.begin(s).players.flat().some(x=>x.id===p.id))
 W.advance(s);s=reload(s)
 const kid=W.youthPool(s,18)[0];assert(kid)
 assert(W.youthPick(s,18,kid.id))
 while(s.day<3)W.advance(s)
 assert(kid.juniorDuty)
 W.advance(s);assert(!kid.juniorDuty)
 while(s.assignments.length===0)W.advance(s)
 assert.equal(s.assignments[0].log.length,3)
 assert(!s.roster.find(x=>x.id===p.id)?.loan)
 assert(s.passports[p.id].games.some(x=>x[1]==='II'&&x[3]===3))
 end(s)
 assert.equal(s.youthLog.length,5)
 for(const age of [16,17,18,19,20]){
  const c=reload(s).youthLog.find(x=>x.age===age)
  assert.equal(Object.keys(c.box).length,96)
  assert(Object.values(c.box).every(p=>p.age<age&&p.age>=14))
  c.sheets.forEach((pair,i)=>pair.forEach((team,k)=>{
   assert.equal(team.length,12)
   assert.equal(team.reduce((v,r)=>v+r[2],0),c.results[i][k+2])
   for(const [id] of team)assert.equal(c.box[id].nation,c.results[i][k])
  }))
 }
 const old=W.create('KR',1,'gm',false,123)
 old.juniors=old.juniors.filter(c=>[18,20].includes(c.age))
 assert.equal(reload(reload(old)).juniors.length,5)
 assert(W.youthPool(old,16).length>0&&W.youthPool(old,16).every(p=>p.age===15))
 assert(s.youthLog.every(c=>c.results.length===7&&c.winner))
}
{
 let s=W.create('US',0,'gm',false,75)
 s.threshold=300000
 const cash=W.cash(s)
 assert(!W.construct(s,'gym')&&!W.construct(s,'gym'))
 assert.equal(s.requests.length,1);assert.equal(W.cash(s),cash)
 s=reload(s)
 const id=s.requests[0].id
 assert(W.decideExpense(s,id,true));assert(!W.decideExpense(s,id,true))
 assert.equal(W.cash(s),cash-.35)
 W.construct(s,'clinic')
 assert(W.decideExpense(s,s.requests[0].id,false));assert.equal(s.builds.length,1)
 W.construct(s,'arena');W.me(s).budget=0
 assert(!W.decideExpense(s,s.requests[0].id,true))
 assert.equal(s.requests[0].status,'lapsed')
 const h=await fingerprint(s)
 assert.equal(h,await fingerprint(JSON.parse(JSON.stringify(s))))
 s.day++;assert.notEqual(h,await fingerprint(s))
}
console.log(edition,'league handoff, promotion, dual registration, seat revenue, assignments, youth competition, approvals and snapshot hashes passed')
