import {teamRanking} from './common';
import {resultCounts,scoreOutcome,type SimSummary} from './simulation-types';
import {type Game,advanceDays,nextWeekend,applyCommand,newSeason,autoMaintainCars} from './game';
import {addDay,periodTarget,type SimPeriod,type SimResult} from './simulation-types';
export type SimGame=Game;
export const simulationBusy=(g:Game)=>!!g.weekend?.race&&!g.weekend.race.applied;
export const simulationTarget=(g:Game,p:SimPeriod)=>periodTarget(g.day,p,`${g.year+1}-02-16`);
function results(g:Game):SimResult[]{return g.calendar.flatMap(f=>Object.entries(f.results).map(([kind,rows])=>({id:f.id+':'+kind,date:kind==='sprint'?addDay(f.date,-1):f.date,competition:kind==='sprint'?'GP1 스프린트':'GP1 그랑프리',home:f.track,away:'',outcome:rows.some(r=>r.team===g.teamId&&r.position===1)?'win':undefined,points:rows.filter(r=>r.team===g.teamId).reduce((n,r)=>n+r.points,0),podiums:rows.filter(r=>r.team===g.teamId&&r.position<=3&&r.classified).length,score:rows.filter(r=>r.team===g.teamId).map(r=>(g.drivers.find(d=>d.id===r.driver)?.name||r.driver)+` P${r.position} · ${r.points}점`).join(' / ')})));}
export function simulationStep(g:Game,target:string,developer=false){const before=new Set(results(g).map(r=>r.id)),end=addDay(g.day);const f=g.calendar[g.round];autoMaintainCars(g);advanceDays(g,1,true);autoMaintainCars(g);
 // Resolve sessions on their actual calendar dates; never run Sunday's GP on Friday.
 if(f&&addDay(f.date,-2)<=end){if(!g.weekend||g.weekend.stage==='complete')nextWeekend(g);for(let guard=0;guard<8;guard++){const stage=g.weekend!.stage;let date=stage==='practice'||stage==='sprintQualifying'?addDay(f.date,-2):stage==='qualifying'||stage==='sprint'?addDay(f.date,-1):f.date;if(stage==='complete'||date>end)break;
 if(stage==='practice'){applyCommand(g,{type:'practice'},developer,Date.now(),true);g.day=end;}
 else if(stage==='qualifying'||stage==='sprintQualifying'){applyCommand(g,{type:'qualify'},developer,Date.now(),true);g.day=end;}
 else {applyCommand(g,{type:'instant'},developer,Date.now(),true);applyCommand(g,{type:'confirm'},developer,Date.now(),true);}
 }}
 // Session commands set display dates; daily financial/training settlement uses the day actually traversed.
 if(g.day<end)advanceDays(g,Math.round((Date.parse(end)-Date.parse(g.day))/86400000),true);
 const completed=results(g).filter(r=>!before.has(r.id));
 if(g.round>=g.calendar.length&&end>=`${g.year+1}-02-16`&&target>=`${g.year+1}-02-16`)newSeason(g);
 autoMaintainCars(g);
 return {game:g,results:completed};}

export function simulationSummary(g:Game,rows:SimResult[]):SimSummary{return {...resultCounts(rows),rank:teamRanking(g).findIndex(t=>t.id===g.teamId)+1,racing:true,points:rows.reduce((n,r)=>n+(r.points||0),0)};}
