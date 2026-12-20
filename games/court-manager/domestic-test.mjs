import assert from 'node:assert/strict'
import * as W from './world.mjs'
import {profile,jpReview} from './domestic.mjs'
import {tr,langs} from './i18n.mjs'
import {domesticView} from './domestic-view.mjs'
const lookup=l=>k=>tr(k,l)
for(const l of Object.keys(W.leagues).filter(l=>l!=='U')){
 let s=W.create(l,0,'gm',false,113)
 const p=profile(l)
 let rounds=0,checkpoint=false
 while(s.phase!=='off'){
  assert(++rounds<330)
  W.advance(s)
  if(!checkpoint&&s.localEvents.some(e=>e.games.length)){
   s=W.upgrade(JSON.parse(JSON.stringify(s)))
   checkpoint=true
  }
 }
 assert.equal(s.localEvents.length,l==='US'?0:l==='PH'?3:p.cup?2:1,l)
 if(l!=='US')assert(checkpoint)
 for(const e of s.localEvents){
  assert(e.winner&&e.seeds.includes(e.winner))
  assert.equal(new Set(e.seeds).size,e.seeds.length)
  assert.equal(e.seeds.length,e.kind==='domesticCup'?8:p.entries)
  assert(e.games.every(g=>g[2]!==g[3]&&g[4]!==g[5]))
  if(e.kind==='domesticCup')assert.equal(e.games.length,7)
  if(e.kind==='title'&&p.gate)assert.equal(e.games.filter(g=>g[1]===-1).length,3)
 }
 if(l==='JP'){
  assert(s.history[0].licence)
  assert(!jpReview(s,W.cap(s)+1,W.cap(s)).ok)
  assert(!W.openPyramid(s))
 }
 if(l==='PH'){
  assert.equal(s.stages.length,3)
  for(const group of s.stages){
   assert.equal(Object.keys(group).length,12)
   assert(Object.values(group).every(t=>t.w+t.l===11))
  }
  assert(s.teams.every(t=>t.w+t.l===33))
  assert.equal(s.history[0].local.length,3)
 }
 for(const lang of langs){
  const out=domesticView(s,{T:lookup(lang),table:JSON.stringify,line:(a,b)=>a+' '+b,name:t=>t.name,panel:(a,b)=>a+b,cap:W.cap,esc:String})
  assert(!/undefined|NaN|dom[A-Z]|phStage/.test(out))
 }
 if(l==='PH'){
  W.rollover(s)
  assert.equal(s.localEvents.length,0)
  assert(s.stages.every(x=>!Object.keys(x).length))
 }
}
console.log('Domestic cups, stage rankings, series, byes, regional wild cards, reloads and 7 locales passed')
