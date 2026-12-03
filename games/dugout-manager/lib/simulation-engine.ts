import {standings,firstLeagueGameDate} from './schedule';
import {firstNationalFixtureDate} from './national';
import {resultCounts,scoreOutcome,type SimSummary} from './simulation-types';
import {ensureRedistribution,advanceRedistribution} from './redistribution';
import {type Game,nextDay,nextSeason,afterResult} from './game';
import {createMatch,finishMatch,commitResult} from './match';
import {advanceDraft,ensureDrafts} from './draft';
import {addDay,periodTarget,type SimPeriod,type SimResult} from './simulation-types';
export type SimGame=Game;
export const simulationBusy=(g:Game)=>!!g.match;
export function nextSeasonOpening(g:Game,year=g.year+1) {
 const preseason=`${year}-03-01`;
 if(year===g.year){
  const jobs=[g.career.clubJob,g.career.nationalJob];
  return g.fixtures.filter(f=>f.date>=preseason&&(jobs.includes(f.home)||jobs.includes(f.away))).map(f=>f.date).sort()[0]||preseason;
 }
 const club=g.teams.find(t=>t.id===g.career.clubJob);
 const league=club&&club.league!=='NAT'?firstLeagueGameDate(year,club.league):undefined;
 const national=g.career.nationalJob?firstNationalFixtureDate(g,year,g.career.nationalJob):undefined;
 if(league&&national)return league<national?league:national;
 return league||national||preseason;
}
export function simulationTarget(g:Game,p:SimPeriod){
 return p==='season'?nextSeasonOpening(g):periodTarget(g.day,p,'');
}
function results(g:Game):SimResult[]{return g.fixtures.filter(f=>f.done&&(f.home===g.career.clubJob||f.away===g.career.clubJob||f.home===g.career.nationalJob||f.away===g.career.nationalJob)).map(f=>({id:f.id,date:f.date,competition:f.league+' · '+f.stage,home:g.teams.find(t=>t.id===f.home)?.name||f.home,away:g.teams.find(t=>t.id===f.away)?.name||f.away,score:f.score?.join(' : ')||'종료',outcome:scoreOutcome(f.home===g.career.clubJob||f.home===g.career.nationalJob,f.score)}));}
export function simulationStep(g:Game,target:string,_developer=false){const before=new Set(results(g).map(r=>r.id));const focus=g.scheduleFocus;g.scheduleFocus='both';
 const settle=()=>{for(const d of ensureRedistribution(g))if(!d.complete&&d.date<=g.day)advanceRedistribution(g,d.kind,undefined,true);for(const d of ensureDrafts(g))if(!d.complete&&d.date<=g.day)advanceDraft(g,d.league,undefined,true);for(let i=0;i<20;i++){afterResult(g);const f=g.fixtures.find(f=>!f.done&&f.date<=g.day&&(f.home===g.career.clubJob||f.away===g.career.clubJob||f.home===g.career.nationalJob||f.away===g.career.nationalJob));if(!f)break;const m=createMatch(g,f,0,true);finishMatch(g,m);commitResult(g,m);f.managedBy='assistant';afterResult(g,f);}};
 settle();const completed=results(g).filter(r=>!before.has(r.id));
 if(addDay(g.day)>=`${g.year+1}-03-01`&&target>=`${g.year+1}-03-01`)nextSeason(g);else nextDay(g);
 settle();
 completed.push(...results(g).filter(r=>!before.has(r.id)&&!completed.some(x=>x.id===r.id)));
 g.scheduleFocus=focus;return {game:g,results:completed};}

export function simulationSummary(g:Game,rows:SimResult[]):SimSummary{const id=g.career.clubJob||g.career.nationalJob,t=g.teams.find(t=>t.id===id),table=t?standings(g,t.league):[],rank=table.findIndex(r=>r.team===id),r=table[rank];return {...resultCounts(rows),rank:rank<0?undefined:rank+1,record:r?`${r.w} · ${r.t} · ${r.l}`:undefined};}
