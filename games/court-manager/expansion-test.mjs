import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {frame,advertising,reaction} from './broadcast.mjs'
import {step} from './match.mjs'
import {validatePortableState} from './portable/routes.mjs'
const {edition}=JSON.parse(readFileSync('portable/config.json'))
const end=s=>{while(s.queue.length)W.advance(s)}
function load(s){
 s.edition=edition
 const copy=JSON.parse(JSON.stringify(s))
 validatePortableState(copy)
 return W.upgrade(copy)
}
const pick=(from,to,year,round=1,protect=[])=>({kind:'pick',origin:from,from,to,year,round,protect})
const cash=(from,to,amount=.25)=>({kind:'cash',from,to,amount})
for(const l of Object.keys(W.leagues)){
 if(l==='U')continue
 let s=W.create(l,0,'owner',false,11)
 for(let d=0;d<2;d++)W.advance(s)
 assert(s.offers.length,l)
 const o=s.offers[0]
 assert(!s.bargains?.length)
 const snap=JSON.stringify(s)
 assert.equal(W.packageDeal(s,o.legs,false),'tradeDone')
 assert.equal(JSON.stringify(s),snap)
 s=load(s)
 assert(W.decideOffer(s,o.uid,true),l)
 assert(!W.decideOffer(s,o.uid,true))
 assert(s.roster.some(p=>p.id===o.legs[1].id))
 assert(!s.roster.some(p=>p.id===o.legs[0].id))
}
console.log(edition,'independent offers, dry runs, acceptance and replay in all 21 pro leagues')
{
 let s=W.create('US',0,'owner',true,25)
 const [a,b,c,d]=s.teams.map(t=>t.id),year=s.year,players=s.teams.slice(0,4).map(t=>W.packageRoster(s,t)[0])
 const legs=[a,b,c,d].map((id,i)=>({kind:'player',id:players[i].id,from:id,to:[b,c,d,a][i]}))
 legs.push(pick(a,c,year+1,1,[10,5]),pick(d,b,year,2),cash(c,a),cash(b,d))
 const snapshot=JSON.stringify(s)
 assert.equal(W.packageDeal(s,legs.concat(legs[0])),'ineligible')
 assert.equal(W.packageDeal(s,legs.concat(pick(a,b,year+2))),'protection')
 assert.equal(W.packageDeal(s,[pick(a,b,year),pick(a,b,year+1),cash(b,a)]),'protection')
 assert.equal(JSON.stringify(s),snapshot)
 const balance=W.cash(s)
 assert.equal(W.packageDeal(s,legs),'tradeDone')
 assert.equal(W.cash(s),balance+.25)
 assert.equal(s.roster.at(-1).id,players[3].id)
 assert.equal(W.packageDeal(s,[{...pick(a,d,year+1),from:c},cash(d,c),cash(a,d),cash(c,a)]),'tradeDone')
 s=load(s)
 end(s)
 assert.equal(s.draft.order.find(x=>x.origin===d&&x.round===2).owner,b)
 W.rollover(s)
 let delivered=0
 for(let j=0;j<3;j++){
  end(s)
  const r=s.draft.order.find(x=>x.origin===a&&x.round===1)
  if(r.owner===d)delivered++
  if(!delivered)assert(r.retained)
  W.rollover(s)
  s=load(s)
 }
 assert.equal(delivered,1)
}
console.log(edition,'four-team package, cash, conditional picks, resale, rollover and no double spending')
{
 const s=W.create('US',0,'gm',true,17,'US')
 const p=s.roster[1],q=s.roster[3];p.nation='KR'
 const before=W.fluency(s,p)
 assert(W.teamAction(s,p,null,'language'));W.advance(s)
 assert(W.fluency(s,p)>before)
 const old=W.bond(s,p,q)
 assert(W.teamAction(s,p,q,'mediate'));assert(W.bond(s,p,q)>old)
 for(const site of ['ankle','knee','back','wrist','hamstring']){
  assert(W.injury(s,p,site,1))
  assert(W.rehabPlan(s,p,W.recommended(site)))
  assert(W.recover(s,p,false))
  while(p.hurt)W.advance(s)
  assert.equal(p.priorInjury.site,site)
 }
 assert.equal(p.medicalLog.length,5)
 assert(W.press(s,3,'My responsibility'))
 while(s.promise)W.advance(s)
 assert.equal(s.fanBase.kept+s.fanBase.broken,1)
 end(s);const history=structuredClone(s.fanBase)
 W.rollover(s)
 assert.deepEqual(load(s).fanBase,history)
 assert(W.passport(s,p).games.length)
}
{
 const s=W.create('US',0,'national',false,55,'KR')
 end(s)
 const b=Object.values(s.passports).filter(b=>b.caps)
 assert(b.length>=5)
 for(const x of b)assert.equal(x.caps,x.games.filter(r=>r[1]==='N').reduce((n,r)=>n+r[3],0))
 const id=Object.keys(s.passports)[0]
 W.rollover(s);assert(load(s).passports[id].caps)
}
console.log(edition,'language, mediation, five rehab sites, fan memory and international careers')
{
 const s=W.create('US',0,'owner',false,15);s.slot=1;s.edition=edition
 const c={id:(edition==='public'?'sc-pub-':'sc-prv-')+'live',status:'pending',edition,mode:'player',slot:s.slot,game:s.gameId,clubId:s.teamId,currency:'USD',purpose:'sponsor',amount:900002,years:2,issuedWeek:5,expiresWeek:57}
 const live={edition,issuer:{runId:'acme',company:'Updated Group'}}
 assert(W.paySupport(s,c,7,true,'Initial Group','acme'))
 const m=W.begin(s)
 assert.equal(advertising(m).left,'Initial Group')
 m.partners=W.activePartners(s,live)
 assert.equal(advertising(m).left,'Updated Group')
 assert.notEqual(advertising({...m,nt:true}).left,'Updated Group')
 let contacts=0
 for(let i=0;i<42;i++){
  const e=step(m)
  const snap=JSON.stringify(m)
  for(let n=0;n<=108;n+=3){
   const {pts,ball}=frame(m,e,n/108)
   assert(pts.flat().concat(ball).every(Number.isFinite))
   assert(ball[1]>=0&&ball[1]<9)
   for(let j=0;j<10;j++)for(let k=0;k<j;k++)if(Math.hypot(pts[j][0]-pts[k][0],pts[j][2]-pts[k][2])<.65)contacts++
  }
  if(e.pts){const crowd=new Set(Array.from({length:600},(_,j)=>reaction(m,e,1,j)));assert(crowd.size>30)}
  assert.equal(JSON.stringify(m),snap)
 }
 assert(contacts<12,'overlaps '+contacts)
 end(s);W.rollover(s)
 assert.deepEqual(W.activePartners(s),['Initial Group'])
 end(s);W.rollover(s)
 assert.deepEqual(W.activePartners(s),[])
}
console.log(edition,'signed board rotation, sponsor expiry, collisions, shot trajectories and independent spectators')
