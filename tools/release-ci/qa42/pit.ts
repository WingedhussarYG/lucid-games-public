import {createGame,settleAiReserve,startProject} from '@game/lib/game';
import {simulationStep} from '@game/lib/simulation-engine';
import {TEAM_CHOICES} from '@game/lib/data';
import {teamOf} from '@game/lib/common';
import assert from 'node:assert/strict';
const n=Number(process.argv[2]||3),aggressive=process.argv[3]==='spend',seed=Number(process.argv[4]||17);
const g=createGame({manager:'QA',team:TEAM_CHOICES[0].id,mode:'owner'},seed);
for(let i=0;i<n;i++){
 const year=g.year,target=(year+1)+'-02-16';let spent=0,days=0;
 while(g.year===year){
  if(aggressive&&(!g.weekend||g.weekend.stage==='complete')&&teamOf(g).projects.length===0&&teamOf(g).budget>2e7){
    const old=teamOf(g).budget;
    try{startProject(g,'research','aero','focus');spent+=old-teamOf(g).budget}catch(e){if(!/예산|상한|한도|시즌|연구|개발|완료|주말/.test(String(e)))throw e;}
  }
  simulationStep(g,target);assert(++days<=400);
 }
 const b=g.teams.map(t=>t.budget).sort((a,b)=>a-b);assert(b.every(Number.isFinite));
 console.log(year,seed,aggressive,days,Math.round(spent),Math.round(teamOf(g).budget),JSON.stringify(b.map(Math.round)),b.filter(x=>x<0).length)
}
