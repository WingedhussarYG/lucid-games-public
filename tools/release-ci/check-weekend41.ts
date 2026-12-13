import assert from 'node:assert/strict';
import {createGame,startProject,advanceDays} from '@game/lib/game';
import {TEAM_CHOICES} from '@game/lib/data';
import {teamOf} from '@game/lib/common';
import {researchComparison} from '@game/lib/research-plan';
import {simulationStep} from '@game/lib/simulation-engine';
import {prepareWeekend,practice,qualify,startRace,instantRace,confirmRace} from '@game/lib/race';
for(const v of ['quick','standard','focus'] as const)for(const day of ['07-29','12-24']){
 const g=createGame({manager:'Test',team:TEAM_CHOICES[0].id,mode:'owner'},481);
 g.day=g.year+'-'+day;g.round=g.calendar.length;
 const end=researchComparison(g,'aero',v).columns[1].done;
 startProject(g,'research','aero',v);
 let s=JSON.parse(JSON.stringify(g)),n=0;
 while(g.day<end&&n++<90){
   advanceDays(g,1,true);
   simulationStep(s,end);
   assert.equal(g.day,s.day);
   for(const k of ['projects','car','research','budget','capSpent'] as const)assert.deepEqual(teamOf(g)[k],teamOf(s)[k],k);
   assert.equal(teamOf(g).projects.some(p=>p.type==='research'&&p.area==='aero'),g.day<end);
 }
 assert.equal(g.day,end);console.log('PASS',v,day,end)
}
const g=createGame({manager:'Test',team:TEAM_CHOICES[0].id,mode:'manager'},55);
g.calendar[0].sprint=false;prepareWeekend(g);practice(g);qualify(g);startRace(g,0,55);
const s=JSON.parse(JSON.stringify(g));instantRace(g);instantRace(s);
assert.deepEqual(g.weekend!.race!.results,s.weekend.race.results);
confirmRace(g);confirmRace(s);
assert.deepEqual(teamOf(g).stats,teamOf(s).stats);assert.equal(teamOf(g).budget,teamOf(s).budget);
const saved=JSON.stringify(s);for(let i=0;i<2;i++){assert.throws(()=>confirmRace(s));assert.equal(JSON.stringify(s),saved)}
console.log('PASS Race reload and replay twice');
