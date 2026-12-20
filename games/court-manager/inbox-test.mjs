import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import * as I from './inbox.mjs'
import {langs,tr} from './i18n.mjs'
import {validatePortableState} from './portable/routes.mjs'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
function load(s){
 const save=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(save)
 return W.upgrade(save)
}
function ui(lang){
 return {W,T:k=>tr(k,lang),locale:()=>lang,mapped:String,pn:p=>p.name,empty:()=>'',dateText:String,money:String,btn:(a,t)=>'<button data-a="'+a+'">'+t+'</button>',sel:(id,rows)=>id+JSON.stringify(rows)}
}
let s=W.create('US',0,'gm',true)
assert.equal(s.reportCadence,undefined)
const legacy=load(s)
assert.equal(legacy.mail.length,s.mail.length)
const guard=s.roster.find(p=>p.start&&p.pos===0)
assert(W.injury(s,guard,'knee',2))
const injury=s.mail[0]
assert.equal(I.pauseReason(s),injury)
assert(I.renderInbox(s,{},ui('en'),120,true).includes('coverage:0'))
injury.read=true
assert(I.mailInfo(s,injury).pending)
assert(I.matching(s,{page:'urgent',tags:{player:String(guard.id),handler:'physio'}}).includes(injury))
injury.defer=true
assert.equal(I.mailInfo(s,injury).state,'mailHold')
s.staff[0]=2
const choices=s.pool.filter(x=>x.pos===0&&x.age>=18&&x.source==='freeAgent'&&x.rating<=72&&!W.unavailable(x)).slice(0,3)
assert.equal(choices.length,3)
for(const p of choices)assert(W.observe(s,p))
assert(!W.observe(s,choices[0]))
for(let i=0;i<4;i++)W.advance(s)
assert.equal(s.mail.filter(m=>m.key==='report'&&choices.some(p=>p.id===m.id)).length,3)
const guardId=guard.id,sub=choices[0]
assert.equal(W.sign(s,sub,1,1,false,'shortTerm'),'signed')
const cash=W.cash(s)
assert.equal(W.sign(s,sub,1,1,false,'shortTerm'),'ineligible')
assert.equal(cash,W.cash(s))
const stale=s.mail.find(x=>x.key==='report'&&x.id===sub.id)
assert.equal(I.mailInfo(s,stale).state,'mailDone')
assert.equal(W.observe(s,sub),false)
const lost=choices[1],lostReport=s.mail.find(x=>x.key==='report'&&x.id===lost.id)
s.pool=s.pool.filter(x=>x!==lost)
assert.equal(I.mailInfo(s,lostReport).state,'mailUnavailable')
assert(!I.renderInbox(s,{tags:{player:String(lost.id)}},ui('ko'),120,true).includes('maildo:'+lostReport.uid+':scout'))
assert.equal(W.sign(s,lost),'ineligible')
assert.equal(cash,W.cash(s))
guard.start=false;guard.minutes=0;sub.start=true;sub.minutes=33
W.advance(s)
assert(sub.gp>0)
while(guard.hurt)W.advance(s)
const notice=s.mail.find(x=>x.key==='return'&&x.id===guardId)
assert(notice)
const total=()=>s.roster.reduce((n,p)=>n+p.minutes,0)
const before=total()
assert(!I.applyProposal(s,notice,false))
assert(I.applyProposal(s,notice,true))
assert(guard.minutes>0&&guard.minutes<=24)
assert.equal(total(),before)
assert(!I.applyProposal(s,notice,true))
s.reportCadence='weekReport'
s.scoutingBrief={criteria:{roleFit:'switchDefender',costMax:'3'},position:'PG',filter:'all',sort:'salary'}
s=load(s)
assert.equal(s.reportCadence,'weekReport')
assert.equal(s.scoutingBrief.criteria.roleFit,'switchDefender')
const games=s.mail.filter(x=>x.matchup)
assert(games.length&&games.every(x=>x.leader?.pts>0&&x.competition))
const day=I.groups(s,games,'dayReport'),week=I.groups(s,games,'weekReport')
assert(week.length<day.length)
assert(week.every(g=>new Date(g.start).getUTCDay()===1&&g.letters.every(m=>I.calendarDay(s,m.day)>=g.start&&I.calendarDay(s,m.day)<=g.end)))
assert.equal(week.reduce((n,g)=>n+g.wins+g.losses,0),games.length)
const saved=JSON.stringify(s)
for(const lang of langs){
 const content=I.renderInbox(s,{},ui(lang),120,true)
 assert(content.includes(tr('readGroup',lang)))
 assert(!content.includes('undefined'))
 assert(I.inboxTools(s,{},ui(lang)).includes(tr('mailFilters',lang)))
 for(const k of I.cadences)assert.notEqual(tr(k,lang),k)
}
assert.equal(JSON.stringify(s),saved)
const test=W.create('US',0,'gm',true)
test.threshold=100000
const c=test.pool.find(p=>p.source==='freeAgent'&&p.salary>=1)
assert.equal(W.sign(test,c),'awaiting')
const req=test.requests[0].id
assert.equal(I.pauseReason(test).uid,req)
assert(W.decideExpense(test,req,true))
const finalCash=W.cash(test)
assert(!W.decideExpense(test,req,true))
assert.equal(W.cash(test),finalCash)
assert.equal(test.roster.filter(x=>x.id===c.id).length,1)
console.log(edition,'injury → 3 reports → signing → minutes after return, 7 locales, saved daily and weekly reports, duplicate payment checks passed')
