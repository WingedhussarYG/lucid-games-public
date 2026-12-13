import {createGame,startProject,projectQuote,nextWeekend,advanceDays,applyCommand} from '@game/lib/game';
import {initialWorld} from '@game/lib/data';
import {simulationStep} from '@game/lib/simulation-engine';
import {completionDay} from '@game/lib/research-plan';
import {teamOf,addDays} from '@game/lib/common';
import assert from 'node:assert/strict';
for(const v of ['quick','standard','focus'] as const){
 const w=initialWorld();const base=createGame({team:w.teams[0].id,manager:'Test',mode:'owner',sandbox:false},872)
 const t=teamOf(base),q=projectQuote(base,'upgrade','aero',v),due=completionDay(base.day,q.days),before=t.budget
 startProject(base,'upgrade','aero',v);assert.equal(before-teamOf(base).budget,q.cost);
 const results=[]
 for(const manual of [false,true]){
 let g=structuredClone(base),done='';
 const observe=()=>{if(!done&&!teamOf(g).projects.some(p=>p.area==='aero'&&p.type==='upgrade'))done=g.day}
 for(let n=0;n<90&&g.day<due;n++){
 if(!manual){g=simulationStep(g,due).game;observe();continue}
 if(!g.weekend||g.weekend.stage==='complete'){
 const fri=addDays(g.calendar[g.round].date,-2);
 if(g.day<fri){advanceDays(g,1);observe();continue}
 nextWeekend(g)
 }
 const s=g.weekend!.stage
 if(s==='practice')applyCommand(g,{type:'practice'})
 else if(s==='qualifying'||s==='sprintQualifying')applyCommand(g,{type:'qualify'})
 else {applyCommand(g,{type:'instant'});applyCommand(g,{type:'confirm'});}
 observe()
 }
 console.log('GP06',v,manual?'manual':'auto',due,done,g.day,teamOf(g).car.aero,teamOf(g).budget)
 assert.equal(done,due);results.push(teamOf(g).car.aero)
 }
 assert.equal(results[0],results[1])
}
assert.equal(completionDay('2026-08-02',1),'2026-08-17');
