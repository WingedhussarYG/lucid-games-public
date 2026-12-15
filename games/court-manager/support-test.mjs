import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {tr,langs} from './i18n.mjs'
import {validatePortableState} from './portable/routes.mjs'
const {edition}=JSON.parse(readFileSync('portable/config.json'))
const owner=()=>Object.assign(W.create('US',0,'owner',false,81),{slot:2,edition})
let s=owner()
const coupon={id:'sc-'+(edition==='public'?'pub':'prv')+'-group-3-1',game:s.gameId,status:'pending',mode:'player',clubId:s.teamId,slot:2,edition,currency:'USD',amount:700001,issuedWeek:105,expiresWeek:157,purpose:'sponsor',years:3}
const feed={format:'lucid-support-coupons',version:1,edition,issuer:{week:110,runId:'group'},coupons:[coupon]}
const check=(o,f=feed)=>W.currentSupport(s,f,o,'group')
assert(check(coupon))
for(const edit of [{years:4},{purpose:'capital'},{expiresWeek:160},{amount:800000}])assert(!check({...coupon,...edit}))
assert(!check(coupon,{...feed,coupons:[coupon,coupon]}))
assert(!check(coupon,{...feed,issuer:{week:110,runId:'new'}}))
for(const edit of [{id:'test'},{years:1},{years:6},{amount:99999},{purpose:'other'},{purpose:'facility'},{currency:'EUR'}])assert(!W.paySupport(s,{...coupon,...edit},110,true))
const cash=W.me(s).budget
assert(W.paySupport(s,coupon,110,true))
assert.equal(W.me(s).budget,cash+233333)
assert(!check(coupon))
const bad=structuredClone(s)
bad.parentSupport.sponsors[0].paid++
assert.throws(()=>validatePortableState(bad))
const invalid=structuredClone(s)
invalid.parentSupport.funds.clinic=-1
assert.throws(()=>validatePortableState(invalid))
const facility={...coupon,id:coupon.id+'f',purpose:'facility',facilityKey:'clinic'}
assert(W.paySupport(s,facility,110,true))
assert.equal(W.me(s).budget,cash+233333)
assert(W.construct(s,'gym'))
assert.equal(s.parentSupport.funds.clinic,700001)
assert(W.construct(s,'clinic'))
assert(!W.construct(s,'clinic'))
assert.equal(s.parentSupport.funds.clinic,350001)
assert.equal(W.me(s).budget,cash+233333-350000)
const unknown={...facility,id:coupon.id+'u',facilityKey:'unknown'}
assert(!W.paySupport(s,unknown,110,true))
assert(W.paySupport(s,unknown,110,false))
assert(!W.paySupport(s,unknown,110,false))
assert(W.paySupport(s,{...coupon,id:coupon.id+'c',purpose:'capital'},110,true))
assert.equal(W.dividendQuote(s).net,233333)
W.ledger(s,-1,'wages')
assert.equal(W.dividendQuote(s).amount,0)
W.ledger(s,2,'gate')
assert.equal(W.dividendQuote(s).amount,123333)
const saved=W.me(s).budget
W.me(s).budget=259999
assert.equal(W.dividendQuote(s).amount,0)
W.me(s).budget=265555
assert.equal(W.dividendQuote(s).amount,15555)
W.me(s).budget=saved
assert(!W.dividend(s))
for(let year=1;year<=2;year++){
 while(s.phase!=='off')W.advance(s)
 W.ledger(s,100,'gate')
 const q=W.dividendQuote(s)
 assert(q.amount>0)
 s.sandbox=true;assert(!W.dividend(s));s.sandbox=false
 W.rollover(s)
 validatePortableState(s)
 s=W.upgrade(JSON.parse(JSON.stringify(s)))
 assert.equal(s.parentSupport.dividends.length,year)
 assert.equal(s.parentSupport.dividends.at(-1).amount,q.amount)
 assert.equal(s.parentSupport.sponsors[0].paid,year===1?466666:700001)
 assert.equal(s.ledger.filter(x=>x[2]==='groupSponsor').length,year+1)
}
console.log(edition,'parent offers, restricted funds, annual installments, profit reserve and automatic dividends passed')
s=owner()
const scout=W.staffPool.find(a=>a.job===0),ops=W.staffPool.find(a=>a.job===3)
assert(W.hire(s,scout.id)&&W.hire(s,ops.id))
const set=(k,v)=>assert(W.assignRenewals(s,k,v))
let p=s.roster[1],r=s.reserve[0]
p.years=r.years=1
W.monitor(s)
set('noticeLead',1)
assert(!s.delegate)
const alerts=()=>s.mail.filter(m=>m.key==='renew'&&m.id===p.id)
for(let i=0;i<82;i++){
 W.advance(s)
 if(W.leagueDay(s)>=s.rounds-1)break
}
while(W.leagueDay(s)<s.rounds-1)W.advance(s)
W.monitor(s)
assert.equal(p.years,1)
assert.deepEqual(alerts().map(m=>m.months),[1,3,6,12])
assert(alerts().every(m=>m.agent===scout.id))
set('approval',true);set('delegate',4);set('limit',15)
W.delegate(s)
assert.equal(p.review.agent,ops.id)
assert(r.review)
set('delegate',1)
assert(!p.review)
assert(!W.decideRenewal(s,p,true))
W.delegate(s)
assert.equal(p.review.agent,scout.id)
assert(W.decideRenewal(s,p,true))
assert(alerts().every(m=>m.closed))
assert(W.decideRenewal(s,r,false))
assert(W.releaseEmployee(s,0))
assert.equal(s.noticeLead,0);assert.equal(s.delegate,0)
assert(!s.mail.some(m=>m.key==='renewOffers'&&!m.closed))
set('approval',false);set('delegate',4)
W.delegate(s)
assert.equal(r.years,1)
assert(W.renew(s,r))
assert.equal(r.years,3)
assert(!W.assignRenewals(s,'noticeLead',2))
for(const key of ['noticeLead','supportHelp','supportRefresh','groupSponsor','facilityFund','seasonNet','reviewWarning'])for(const lang of langs)assert.notEqual(tr(key,lang),key)
for(const [key,word] of [['Offence','Offense'],['Defence','Defense'],['colour','Team color'],['roster','Roster'],['playoffs','Playoffs']])assert.equal(tr(key,'en'),word)
console.log(edition,'renewal alerts, delegation, staff changes, approvals and U.S. English passed')
