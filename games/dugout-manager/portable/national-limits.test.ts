import fs from 'node:fs';
import assert from 'node:assert/strict';
import {createGame} from '../lib/game';
import {isPitcher} from '../lib/rules';
import {automaticNationalRoster,ensureNationalRoster,tournamentCalendar} from '../lib/national';
import {ensureTournamentTeams} from '../lib/national-squads';
import {rosterLimit,pitcherQuota,reserveLimit} from '../lib/international-calendar';
const db=JSON.parse(fs.readFileSync(process.env.GAME_ROOT!+'/public/data/baseball.json','utf8'));
const g:any=createGame(db,{manager:'QA',title:'t',teamId:db.teams[0].id,mode:'manager',sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,777);
const done=new Set();
for(let y=2026;y<=2029;y++){
 g.year=y;g.tournaments=tournamentCalendar(y,g);ensureTournamentTeams(g,g.tournaments);
 for(const t of g.tournaments){
  if(done.has(t.kind))continue;done.add(t.kind);g.day=t.date;
  for(const team of t.teams){
   automaticNationalRoster(g,t,team);const check=()=>{const ids=t.rosters[team],selected=g.players.filter(p=>ids.includes(p.id));assert.equal(ids.length,rosterLimit(t),t.kind+' '+team);assert.equal(new Set(ids).size,ids.length);assert.equal(selected.length,ids.length);assert(selected.filter(isPitcher).length>=pitcherQuota(t));assert(selected.filter(p=>p.pos==='C').length>=2,t.kind+' '+team+' catchers');};check();
   t.rosters[team].pop();ensureNationalRoster(g,t,team);check();
  }
  console.log(t.kind,t.teams.length,reserveLimit(t,t.date),rosterLimit(t));
 }
}
assert.equal(done.size,20);
