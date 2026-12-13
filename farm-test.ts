import {createGame} from '@game/lib/game'
import {syncMedia} from '@game/lib/media-adapter'
import {applyMediaAction,worldMediaSchema} from '@game/lib/world-media'
import {farmDay,farmSchema,farmLine} from '@game/lib/development-league'
import {nationalSelection} from '@game/lib/national-selection'
import {reserveLimit,rosterLimit} from '@game/lib/international-calendar'
import {recentSelectionScore} from '@game/lib/manager-features'
import {gzipSync} from 'node:zlib'
import assert from 'node:assert/strict'
import fs from 'node:fs'
const db=JSON.parse(fs.readFileSync(process.cwd()+'/public/data/baseball.json','utf8'))
const g=createGame(db,{manager:'User',title:'t',teamId:db.teams[0].id,mode:'manager',sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,909)
const roster=g.players.filter(p=>p.team===g.career.clubJob)
const before=JSON.stringify(roster.map(p=>p.stats))
for(let i=0;i<160;i++){g.day=new Date(Date.UTC(2026,3,1+i)).toISOString().slice(0,10);farmDay(g);farmDay(g);if(i%15===0)syncMedia(g)}
assert.equal(JSON.stringify(roster.map(p=>p.stats)),before)
const saved=farmSchema.parse(g.farm)
assert(saved.lines.some(a=>a.h>0&&a.pa>=a.h&&a.h>=a.hr))
assert(saved.lines.some(a=>a.outs&&a.k&&a.er))
assert.equal(new Set(saved.lines.map(a=>a.id+a.level)).size,saved.lines.length)
console.log('farm',saved.lines.length,'lines, gzip',gzipSync(JSON.stringify(saved)).length,'bytes')
const mail=g.managerFeatures!.media!;assert(mail.dispatch!.items.some(a=>a.kind==='farm'))
const id=mail.dispatch!.items[0].id;applyMediaAction(g,{type:'read',id});syncMedia(g)
assert(worldMediaSchema.parse(g.managerFeatures!.media).dispatch!.items.find(v=>v.id===id)?.read)
console.log('dispatch',mail.dispatch!.items.length,gzipSync(JSON.stringify(mail.dispatch)).length)
let n=0,total=0,full=0,limited=0
for(const tour of g.tournaments){
 for(const team of tour.teams.slice(0,3)){
  g.day=tour.date;g.career.nationalJob=team;const {selection,pool,tour:t}=nationalSelection(g,true)
  if(!t||!pool.length)continue;
  const wide=[...new Set([...selection.draft,...selection.recommended,...pool.map(p=>p.id)])]
  assert(selection.pool.length<=reserveLimit(t,g.day))
  assert(selection.draft.length<=rosterLimit(t))
  assert(selection.draft.every(v=>selection.pool.includes(v)))
  assert.deepEqual(wide.slice(0,selection.draft.length),selection.draft)
  n++;total+=selection.draft.length;full+=gzipSync(JSON.stringify(wide)).length;limited+=gzipSync(JSON.stringify(selection.pool)).length
 }
}
assert(n>0&&total>0&&full>=limited)
console.log('reserve A/B:',n,'selections',total,'identical draft places, gzip pool only',full,limited)

