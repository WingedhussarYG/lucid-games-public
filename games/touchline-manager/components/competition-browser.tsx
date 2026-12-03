'use client';
import {StandingNotices} from './standing-notices';
import {participatingCompetitions} from '@/lib/competition-access';
import type {Game} from '@/lib/game';
import {teamName} from '@/lib/game';
import {nationName} from '@/lib/career';
import {competitionStage} from '@/lib/competition-labels';
import {TournamentBrowser,type TournamentView} from './tournament-browser';
export function CompetitionBrowser({g,national=false}:{g:Game;national?:boolean}){
 const label=(id:string)=>id.startsWith('NT:')?nationName(id.slice(3)):teamName(g.teams.find(t=>t.id===id));
 const competitions:TournamentView[]=participatingCompetitions(g,national?'national':'all').map(c=>({id:c.id,name:c.name,start:c.start,end:c.end,national:c.category==='national'||c.teams.some(t=>t.startsWith('NT:')),knockout:(g.schedules[c.id]||[]).flat().some(f=>!!f.decider||!!f.tie||!!f.stage),champion:c.champion?label(c.champion):undefined,matches:(g.schedules[c.id]||[]).flat().map((f,i)=>({id:f.id||c.id+':'+i,date:f.date||c.start,stage:competitionStage(f),home:label(f.h),away:label(f.a),score:f.hg===null?undefined:f.hg+' : '+f.ag+(f.pens?' (PK '+f.pens.join(':')+')':''),winner:f.winner?label(f.winner):undefined}))}));
 return <><StandingNotices media={g.managerFeatures?.media} competitions={competitions.map(c=>c.id)}/><TournamentBrowser competitions={competitions} onlyNational={national}/></>;
}
