import {CUP_RULES} from '@game/lib/cup-rules';
import fs from 'node:fs';
import assert from 'node:assert/strict';
import {beginMatch,nextFixture} from '@game/lib/game';
import {startCareer} from '@game/lib/career';
import {eligibleXI,validateLineup} from '@game/lib/registration';
import {autoTournamentList,tournamentListKey,validateTournamentList,nextClubCompetition} from '@game/lib/tournament-registration';
const db=JSON.parse(fs.readFileSync(process.env.GAME_ROOT+'/public/data/football.json','utf8'));
const team=db.leagues.find((l:any)=>l.id==='eng.1').teams.find((t:any)=>db.rosters[t.id]?.filter((p:any)=>p.pos==='G').length>=2&&db.rosters[t.id].length>=20)
let g=startCareer(db,team.id,'Bench','Test',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3} as any)
const f=nextFixture(g)!;
const comp=CUP_RULES.find(r=>r.size===36&&r.matches===8&&!r.national)!.id;
f.competition=comp;
const c={...g.world!.competitions[comp],id:comp,phase:'league',category:'club',season:Number(f.date!.slice(0,4)),start:f.date,end:f.date,teams:[f.h,f.a],complete:false} as any;
g.world!.competitions[comp]=c
g.day=f.date!
assert.equal(nextClubCompetition(g)?.id,comp)
const list=autoTournamentList(g,c)
const key=tournamentListKey(c,g.teamId)
const keepers=new Set(g.players.filter(p=>p.teamId===g.teamId&&p.pos==='GK').map(p=>p.id))
const two=list.listA.filter(x=>keepers.has(x));assert.equal(two.length,2)
list.listA=list.listA.filter(x=>x!==two[1]);list.locked=true
g.world!.tournamentLists={...g.world!.tournamentLists,[key]:list}
g.tactics.lineup=eligibleXI(g)
assert.equal(g.tactics.lineup.length,11)
assert.throws(()=>validateLineup(g),/골키퍼 2명/)
const repaired=beginMatch(g,false)
assert.ok(repaired.match)
validateTournamentList(repaired,c,repaired.world!.tournamentLists![key])
assert.equal(repaired.world!.tournamentLists![key].listA.filter(x=>keepers.has(x)).length,2)
console.log('Delegated fixture repairs a missing second goalkeeper with 11 fit starters; registration limits pass')
