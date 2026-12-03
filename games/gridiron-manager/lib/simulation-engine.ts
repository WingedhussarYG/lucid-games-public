import {rankTeams,collegeRanking,record} from './football-season';
import {resultCounts,scoreOutcome,type SimSummary} from './simulation-types';
import {type Game,advanceCalendar,newSeason} from './game';
import {draftToUser} from './football-career';
import {seasonDate} from './football-season';
import {addDay,periodTarget,type SimPeriod,type SimResult} from './simulation-types';
export type SimGame=Game;
export const simulationBusy=(g:Game)=>!!g.match;
export const simulationTarget=(g:Game,p:SimPeriod)=>periodTarget(g.day,p,`${g.year+1}-08-01`);
function results(g:Game):SimResult[]{return g.fixtures.filter(f=>f.done&&(f.home===g.career.job||f.away===g.career.job)).map(f=>({id:f.id,date:f.date,competition:f.league+' · '+f.stage,home:g.teams.find(t=>t.id===f.home)?.name||f.home,away:g.teams.find(t=>t.id===f.away)?.name||f.away,score:f.score?.join(' : ')||'종료',outcome:scoreOutcome(f.home===g.career.job,f.score)}));}
export function simulationStep(game:Game,target:string,_developer=false){const before=new Set(results(game).map(r=>r.id));let g=advanceCalendar(game,addDay(game.day));if(!g.draft.complete&&g.day>=seasonDate.draft(g.draft.year))draftToUser(g,true);const completed=results(g).filter(r=>!before.has(r.id));if(g.day>=`${g.year+1}-07-31`&&target>=`${g.year+1}-08-01`)g=newSeason(g);return {game:g,results:completed};}

export function simulationSummary(g:Game,rows:SimResult[]):SimSummary{const t=g.teams.find(t=>t.id===g.career.job),table=t?.league==='CFB'?collegeRanking(g).map(r=>r.team):rankTeams(g,g.teams.filter(x=>x.league===t?.league)),rank=table.findIndex(r=>r.id===t?.id),r=t?record(g,t.id):null;return {...resultCounts(rows),rank:rank<0?undefined:rank+1,record:r?`${r.w} · ${r.t} · ${r.l}`:undefined};}
