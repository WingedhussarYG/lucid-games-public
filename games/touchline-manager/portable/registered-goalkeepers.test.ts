import {coverToday} from '../lib/lineup-plan';
import {CUP_RULES} from '../lib/cup-rules';
import fs from 'node:fs';
import assert from 'node:assert/strict';
import {beginMatch,nextFixture} from '../lib/game';
import {startCareer} from '../lib/career';
import {eligibleXI,validateLineup} from '../lib/registration';
import {autoTournamentList,tournamentListKey,validateTournamentList,nextClubCompetition} from '../lib/tournament-registration';
const db=JSON.parse(fs.readFileSync(process.env.GAME_ROOT+'/public/data/football.json','utf8'));
const team=db.leagues.find((l:any)=>l.id==='eng.1').teams.find((t:any)=>db.rosters[t.id]?.filter((p:any)=>p.pos==='G').length>=2&&db.rosters[t.id].length>=20)
let g=startCareer(db,team.id,'Bench','Test',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3} as any)
// A tired last keeper may play. Never substitute a fresh centre-back for him.
{
 const test=structuredClone(g);
 const pool=test.players.filter(p=>p.teamId===test.teamId);
 const byId=new Map(pool.map(p=>[p.id,p]));
 for(const p of pool)p.fitness=p.pos==='GK'?40:99;
 const xi=eligibleXI(test);
 assert.equal(xi.length,11);
 test.tactics.lineup=xi;
 const covered=coverToday(test);
 if(covered.ok)assert.equal(byId.get(covered.game.tactics.lineup[0])?.pos,'GK');
 // Legacy saves can already have a misplaced field player in a complete XI.
 test.tactics.lineup=[xi[1],xi[0],...xi.slice(2)];
 const before=[...test.tactics.lineup];
 const repaired=beginMatch(test,false);
 assert.equal(byId.get(repaired.tactics.lineup[0])?.pos,'GK');
 assert.equal(new Set(repaired.tactics.lineup).size,11);
 assert.deepEqual(test.tactics.lineup,before);
}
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
