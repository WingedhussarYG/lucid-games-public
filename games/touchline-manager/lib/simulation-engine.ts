import {standings} from './game';
import {resultCounts,scoreOutcome,type SimSummary} from './simulation-types';
import {type Game,nextSeason,seasonEnded,teamName} from './game';
import {advanceCareerDays} from './career-calendar';
import {periodTarget,type SimPeriod,type SimResult} from './simulation-types';
export type SimGame=Game;
export const simulationBusy=(g:Game)=>!!(g.match||g.career?.national?.match);
export function simulationTarget(g:Game,p:SimPeriod){const league=g.teams.find(t=>t.id===g.teamId)?.league;let season=g.world?.competitions[league||'']?.renewal||`${g.year+1}-08-01`;if(season<=g.day)season=`${Number(g.day.slice(0,4))+1}${season.slice(4)}`;return periodTarget(g.day,p,season);}
function results(g:Game):SimResult[]{const rows:SimResult[]=[];for(const [key,rounds] of Object.entries(g.schedules))for(const f of rounds.flat())if(typeof f.hg==='number'&&typeof f.ag==='number'&&(f.h===g.teamId||f.a===g.teamId))rows.push({id:`${g.world?.competitions[key]?.season||g.year}:${key}:${f.id||f.date+f.h+f.a}`,date:f.date||g.day,competition:g.world?.competitions[key]?.name||key,home:teamName(g.teams.find(t=>t.id===f.h)),away:teamName(g.teams.find(t=>t.id===f.a)),score:`${f.hg} : ${f.ag}`,outcome:scoreOutcome(f.h===g.teamId,[f.hg,f.ag])});for(const f of g.career?.national?.fixtures||[])if(typeof f.hg==='number'&&typeof f.ag==='number')rows.push({id:`national:${f.id}`,date:f.date||g.day,competition:'국가대표',home:f.home,away:f.away,score:`${f.hg} : ${f.ag}`,outcome:scoreOutcome(f.home===g.career?.national?.country,[f.hg,f.ag])});return rows;}
export function simulationStep(game:Game,target:string,_developer=false){const before=new Set(results(game).map(r=>r.id));let g=advanceCareerDays(game,1);const completed=results(g).filter(r=>!before.has(r.id));if(!g.world&&seasonEnded(g)&&target>=`${g.year+1}-08-01`&&g.day>=`${g.year+1}-07-31`)g=nextSeason(g);return {game:g,results:completed};}

export function simulationSummary(g:Game,rows:SimResult[]):SimSummary{const t=g.teams.find(t=>t.id===g.teamId),table=t?standings(g,t.league):[],rank=table.findIndex(r=>r.team.id===g.teamId),r=table[rank];return {...resultCounts(rows),rank:rank<0?undefined:rank+1,record:r?`${r.w} · ${r.d} · ${r.l}`:undefined};}
