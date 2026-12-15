import assert from 'node:assert/strict'
import * as W from './world.mjs'
import {readFileSync} from 'node:fs'
import {validatePortableState} from './portable/routes.mjs'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
function load(s){
 const a=JSON.parse(JSON.stringify({...s,edition}));validatePortableState(a);return W.upgrade(a)
}
function end(s){while(s.queue.length)W.advance(s);return s}
for(const l of Object.keys(W.leagues).filter(l=>l!=='U')){
 let s=W.create(l,0,'gm',false,21)
 if(l==='US'){const t=s.teams.find(t=>t.power>=W.me(s).power&&t!==W.me(s));assert(W.buySwap(s,t));assert(!W.buySwap(s,t))}
 end(s)
 const rules=W.draftRules(s)
 if(!rules.rounds){assert(!s.draft);assert.equal(s.picks,0);assert(!s.pool.some(p=>p.source==='draft'));W.rollover(s);load(s);continue}
 assert.equal(s.draft.order.length,rules.rounds*s.teams.length)
 const copy=load(s)
 W.draftAdvance(copy,true);W.draftAdvance(s,true)
 assert.deepEqual(s.draft,copy.draft)
 s=load(copy)
 if(s.draft.order[s.draft.cursor]?.owner===s.teamId)assert(W.passDraft(s,true))
 W.rollover(s)
 const {order}=s.draftHistory[0]
 assert(order.every(x=>x.done))
 const ids=order.map(p=>p.player).filter(Boolean)
 assert.equal(new Set(ids).size,ids.length)
 const rosters=s.teams.flatMap(t=>t.id===s.teamId?s.roster:W.squad(t,l,s.year,true).players)
 assert.equal(rosters.length,new Set(rosters.map(x=>x.id)).size,l+' duplicate')
 for(const pick of order.filter(a=>a.player)){
  const t=s.teams.find(t=>t.id===pick.owner)
  const team=t===W.me(s)?s.roster:W.squad(t,l,s.year,true).players
  assert(team.some(p=>p.id===pick.player),l+' '+JSON.stringify(pick))
 }
 load(s)
}
console.log(edition,'full draft, swaps, rights, unique ownership and save reload passed')
for(const [out,n,extra] of [[1,2,false],[2,1,false],[1,1,true],[3,3,false]]){
 let s=W.create('US',0,'gm',true,192)
 for(let j=0;j<3;j++)W.advance(s)
 for(let p of s.roster)p.hurt=0
 const [a,b,c]=s.teams
 const give=s.roster.slice(0,out).map(p=>p.id)
 const take=W.squad(b,s.l,s.year).players.slice(0,n).map(p=>p.id)
 const send=W.squad(c,s.l,s.year).players[0].id
 const offer={give,take,peer:b.id,third:extra?c.id:'',send:extra?send:0}
 const total=s.roster.length
 assert.equal(W.proposeTrade(s,offer),'tradeDone')
 assert(!W.proposeTrade(s,offer))
 s=load(s)
 assert.equal(s.roster.length,total+n-out)
 assert(s.roster.some(p=>p.id===(extra?send:take[0])))
 assert(W.squad(s.teams[1],s.l,s.year).players.some(p=>p.id===give[0]))
 if(extra)assert(W.squad(s.teams[2],s.l,s.year).players.some(p=>p.id===take[0]))
 for(const t of s.teams)assert.equal(W.leaderboard(s).filter(r=>r.t===t).reduce((v,x)=>v+x.r[6],0),t.pf)
 end(s);W.rollover(s);load(s)
}
{
 const s=W.create('US',0,'gm',false,88)
 let counter
 for(const t of s.teams.slice(1)){
  const p=W.squad(t,s.l,s.year).players.sort((x,y)=>y.rating-x.rating)[0]
  const q=s.roster.slice().sort((x,y)=>x.rating-y.rating)[0]
  if(W.proposeTrade(s,{give:[q.id],peer:t.id,take:[p.id],picks:0})==='counter'){counter=p.id;break}
 }
 assert(counter)
 assert(W.answerTrade(s,0,true));assert(s.roster.some(p=>p.id===counter))
 assert(!W.answerTrade(s,0,true))
}
console.log(edition,'asymmetric, multi-club, counteroffer, budget and history passed')
{
 let s=W.create('US',0,'gm',true)
 for(let k=0;k<W.jobs.length;k++){
  const a=W.staffPool.find(a=>a.job===k)
  assert(W.hire(s,a.id));assert(!W.hire(s,a.id))
  assert.equal(W.employee(s,k).id,a.id)
 }
 s.delegate=4;s.limit=15;s.approval=true;s.roster[1].years=1
 W.delegate(s);assert(s.approvals.length);assert(W.decideRenewal(s,s.roster[1],true))
 assert.equal(s.approvals[0].decision,'approve')
 W.advance(s);assert(W.press(s,3,'A <test>'));assert(!W.press(s,2))
 assert(!s.media[0].detail.includes('<'))
 s=load(s)
 while(s.promise)W.advance(s)
 assert(['promiseWon','promiseLost'].includes(W.mediaTopic(s).key))
 W.rollover(end(s));assert(W.extendEmployee(s,7));assert(!W.extendEmployee(s,7))
 W.rollover(end(s));assert(W.employee(s,7));assert(!W.employee(s,9))
 assert(!s.delegate);assert(W.releaseEmployee(s,7));assert(!W.employee(s,7))
}
console.log(edition,'staff expiry, approval, media answers and follow-up passed')
import {frame,advertising} from './broadcast.mjs'
import {step} from './match.mjs'
{
 const s=W.create('KR',0,'gm',true),m=W.begin(s),ads=new Set()
 assert.equal(advertising(m).label,'공식 파트너')
 assert.equal(advertising({...m,nt:true}).label,'OFFICIAL PARTNER')
 for(let attack=0;attack<5;attack++)for(let defence=0;defence<4;defence++){
  for(const plan of m.plans)Object.assign(plan,{attack,def:defence})
  const e=step(m)
  const state=JSON.stringify(m)
  ads.add(advertising(m).left)
  for(let n=0;n<=20;n++){
   const {pts,ball}=frame(m,e,n/20)
   assert.equal(pts.length,10)
   assert([...pts.flat(),...ball].every(Number.isFinite))
   assert(pts.every(([x,y,z])=>Math.abs(x)<14&&Math.abs(z)<7.5&&y>=0))
  }
  assert.equal(state,JSON.stringify(m))
 }
 assert(ads.size>=4)
}
console.log(edition,'20 tactical combinations, 420 frames, ads and broadcast state integrity passed')
