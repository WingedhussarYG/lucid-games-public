import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import * as W from './world.mjs'
import {campusCalendar} from './campus-calendar.mjs'
import {tr,langs} from './i18n.mjs'
import {validatePortableState} from './portable/routes.mjs'
const edition=JSON.parse(readFileSync('portable/config.json')).edition
const teams=W.list('U'), n=teams.length
function load(s){
 const copy=JSON.parse(JSON.stringify({...s,edition}))
 validatePortableState(copy)
 return W.upgrade(copy)
}
for(const id of ['confGame','nonconfGame','confTable','collegeBye','confSeed','campusOpp','campusProjection','campusTip'])
 for(const lang of langs)assert.notEqual(tr(id,lang),id)
assert.deepEqual(campusCalendar(2026),W.schedule('U'))
assert.notDeepEqual(campusCalendar(2027),W.schedule('U'))
const grouped=new Map()
for(const [i,t] of teams.entries()){
 if(!grouped.has(t.conf))grouped.set(t.conf,[])
 grouped.get(t.conf).push(i)
}
assert.equal(grouped.size,32)
let min=30,max=0,games=0
for(let y=2026;y<2036;y++){
 const calendar=campusCalendar(y),rows=teams.map(()=>({seen:new Map(),league:false,home:0,away:0,confHome:0,confAway:0}))
 assert.equal(calendar.length,33)
 for(const day of calendar){
  const today=new Set()
  for(const [a,b] of day){
   games++
   for(const [i,j] of [[a,b],[b,a]]){
    assert(i>=0&&i<n&&!today.has(i));today.add(i)
    const row=rows[i],conf=teams[i].conf===teams[j].conf
    row[i===a?'home':'away']++
    if(conf){row.league=true;row[i===a?'confHome':'confAway']++}
    else assert(!row.league)
    if(row.seen.has(j)){assert(conf);assert.equal(row.seen.get(j),i!==a);row.seen.set(j,null)}
    else row.seen.set(j,i===a)
   }
  }
 }
 for(const [i,row] of rows.entries()){
  assert.equal(row.home,15);assert.equal(row.away,15)
  const total=row.confAway+row.confHome
  assert(total>=14&&total<=18)
  min=Math.min(min,total);max=Math.max(max,total)
  assert.equal(row.confAway,row.confHome)
  for(const j of grouped.get(teams[i].conf))if(j!==i)assert(row.seen.has(j))
 }
}
assert.equal(games,54750)
console.log(edition,n,'schools, 32 conferences, 10 schedules,',games,'games,',min,'to',max,'conference games, 15H / 15A')
let s=W.create('U',0,'coach',false,111)
const ownCalendar=W.agenda(s).filter(q=>q.kind==='regular')
assert.equal(ownCalendar.filter(q=>!q.team).length,3)
const schedule=W.schedule('U')
while(s.phase==='regular'){
 const n=W.next(s)
 if(n.q.kind==='league'){
  const game=schedule[n.q.d].find(pair=>pair.includes(0))
  assert.deepEqual(n.pair?.map(t=>t.id),game?.map(i=>teams[i].id))
 }
 if(n.q.kind==='league'&&n.q.d===7){if(n.pair)W.begin(s);s=load(s)}
 W.advance(s)
}
for(const group of W.conferenceTables(s)){
 assert.equal(group.reduce((v,t)=>v+t.cw-t.cl,0),0)
 assert.equal(group.reduce((v,t)=>v+t.cpf-t.cpa,0),0)
 for(const t of group){
  assert.equal(t.w+t.l,30)
  assert.equal(t.cw+t.cl,Math.min(18,2*(group.length-1)))
 }
}
const comp=s.cups.find(c=>c.confRound)
assert(comp&&comp.confRound.length===32)
for(const group of comp.confRound)for(let j=1;j<group.length;j++)assert(group[j-1].cw>=group[j].cw)
const byes=comp.confRound.flatMap(group=>group.slice(0,2*2**Math.floor(Math.log2(group.length-1))-group.length))
W.advance(s)
for(const t of byes)assert(comp.confRound.flat().some(x=>x.id===t.id))
s=load(s)
while(!s.selection)W.advance(s)
const {mainIds,nitIds,automatic}=s.selection
assert.equal(new Set(automatic.map(id=>teams.find(t=>t.id===id).conf)).size,32)
assert(automatic.every(id=>mainIds.includes(id)))
assert.equal(new Set([...mainIds,...nitIds]).size,100)
while(s.queue.length)W.advance(s)
W.rollover(s);s=load(s)
assert.equal(s.conferenceSeason,2027);assert(s.teams.every(t=>!t.cw&&!t.cl))

// A v2.6 queue was indexed against the old calendar. Its opponents, played
// days and home/away assignment cannot be switched during a saved season.
const old=W.create('U',0,'coach',false,111)
delete old.conferenceSeason
old.rounds=30;old.queue=old.queue.filter(q=>q.kind!=='league'||q.d<30)
const legacy=load(old)
assert.equal(W.next(legacy).pair,undefined)
assert.equal(W.agenda(legacy).filter(q=>q.kind==='regular').length,30)
W.advance(legacy)
assert.equal(W.next(legacy).pair.find(t=>t.id!==legacy.teamId).id,teams[n-1].id)
assert.equal(W.agenda(legacy).filter(q=>q.kind==='regular').length,29)
while(legacy.queue.length)W.advance(legacy)
W.rollover(legacy);assert.equal(legacy.rounds,33);assert.equal(legacy.conferenceSeason,2027)
const pro=W.create('US',0,'gm',false,111)
while(pro.phase==='regular')W.advance(pro)
const campus=W.pathwayTable(load(pro),'campus')
assert(campus.length===365&&campus.every(t=>t.w+t.l===30))
console.log(edition,'direct and background standings, saved tournament byes, automatic bids, selection and v2.6 rollover passed')
