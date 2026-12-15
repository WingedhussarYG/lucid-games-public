import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {limits,usTrade,usOffer,seasonTax,krAllowed} from './regulations.mjs'
import {validatePortableState as valid} from './portable/routes.mjs'
import {sum} from './match.mjs'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
const b=limits(2026)
assert.equal(b.cap,164.961)
assert.equal(seasonTax(2026,b.tax,false),0)
assert(seasonTax(2026,220,true)>seasonTax(2026,220,false))
assert(!usTrade(2026,211,12,12.1,1))
assert(usTrade(2026,211,12,12,1))
assert(!usTrade(2026,224,15,15,2))
assert.equal(usOffer({year:2026},201,6,false,'standard',2).exception,'standard')
assert.equal(usOffer({year:2026},210,6,false,'standard',2).exception,'taxpayer')
assert.equal(usOffer({year:2026},210,7,false,'standard',2),null)
assert.equal(usOffer({year:2026,hardLimit:209},208,2,true,'standard',2),null)
let s=W.create('KR',1,'owner',false,421,'KR')
s.edition=edition;s.slot=1
for(let i=0;i<10;i++){
 const club=W.create('KR',i)
 assert(krAllowed(club,club.roster,W.areas[1]))
}
assert(!krAllowed(s,[{nation:'US',salary:.72}],W.areas[1]))
assert(!krAllowed(s,[{nation:'US',salary:.53},{nation:'CA',salary:.53}],W.areas[1]))
assert(!krAllowed(s,[{nation:'KR',salary:2.15}],W.areas[1]))
const coupon={id:(edition==='public'?'sc-pub-':'sc-prv-')+'test-17',game:s.gameId,mode:'player',status:'pending',clubId:s.teamId,slot:1,edition,currency:'USD',amount:400000,issuedWeek:13,expiresWeek:18,purpose:'capital'}
const cash=W.me(s).budget
for(const mod of [{amount:-1},{clubId:'X'},{edition:'other'},{mode:'sandbox'},{slot:2},{status:'expired'}])assert(!W.paySupport(s,{...coupon,...mod},15,true))
for(const week of [12,18,19])assert(!W.paySupport(s,coupon,week,true))
assert(W.paySupport(s,coupon,15,true))
s=W.upgrade(JSON.parse(JSON.stringify(s)))
assert(!W.paySupport(s,coupon,15,true));assert.equal(W.me(s).budget,cash+coupon.amount)
assert(!W.dividend(s))
let n=0
while(s.queue.length){
 const q=s.queue[0]
 W.advance(s)
 if(q.kind==='league')n++
 assert.equal(W.leagueDay(s),n)
}
assert.equal(s.ledger.filter(row=>row[2]==='wages').length,54)
assert(W.dividend(s));assert(!W.dividend(s));valid(s)
const duplicate=structuredClone(s);duplicate.parentSupport.dividends.push(duplicate.parentSupport.dividends[0]);assert.throws(()=>valid(duplicate))
for(const l in s.world){
 const g=s.world[l]
 for(const idx of [0,...W.list(l).map((t,i)=>W.squad(t,l,s.year).players.length<10?i:-1).filter(i=>i>0)]){
 const logs=Array.from({length:Math.min(10,W.squad(W.club(l,idx),l,s.year).players.length)},(_,j)=>W.foreignLog(s,l,idx,j))
 for(const [k,o] of logs[0].entries()){
  const line=logs.map(a=>a[k])
  assert.equal(sum(line,p=>p.pts),o.pf)
  assert.equal(sum(line,p=>p.min),l==='US'?240:200)
  assert(line.every(p=>p.pts===2*p.fg+p.tp+p.ft&&p.fg<=p.fga&&p.min>=0))
 }
 assert.equal(sum(logs.flat(),p=>p.pts),g.rows[idx][2])
 }
}
s=W.create('U',3,'coach',false,177);s.edition=edition
let p=s.roster.find(x=>x.nil>0)
const start=W.me(s).budget
assert(W.nilAction(s,p,'accept'));assert(!W.nilAction(s,p,'accept'));assert(!W.nilAction(s,p,'appearance'))
assert(W.nilAction(s,p,'fileNIL'));assert(W.nilAction(s,p,'appearance'))
assert.equal(W.me(s).budget,start);assert.equal(W.funding(s).outside,0)
const amount=W.nilOffer(s,p).amount
W.advance(s);assert.equal(p.nilIncome,amount)
assert.equal(W.funding(s).outside,amount/1e6)
assert(!W.nilAction(s,p,'appearance'));assert(!W.dividend(s))
const pending=s.roster.find(x=>x!==p&&x.nil>0)
assert(W.nilAction(s,pending,'accept'))
for(let j=0;j<6;j++)W.advance(s)
assert.equal(W.nilOffer(s,pending).stage,'lapsed')
assert(!pending.nilIncome);assert.equal(p.nilIncome,amount);valid(s)
console.log(edition,'cap rules, school sponsorship, world lines, owner support and settlement checks passed')
