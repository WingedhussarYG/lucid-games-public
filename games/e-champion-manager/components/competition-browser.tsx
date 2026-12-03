'use client';
import {StandingNotices} from './standing-notices';
import {participatingCompetitions,competitionFamily} from '@/lib/competition-access';
import {competitionRule} from '@/lib/competition-rules';
import type {GameState as Game} from '@/lib/types';
import {nameOf} from '@/lib/catalog';
import {TournamentBrowser,type TournamentView} from './tournament-browser';
const date=(year:number,day:number)=>new Date(Date.UTC(year,0,1+day)).toISOString().slice(0,10);
export function CompetitionBrowser({g,national=false}:{g:Game;national?:boolean}){
 const fromMatch=(source:[string,'winner'|'loser']|undefined)=>{if(!source)return undefined;const match=g.fixtures.find(f=>f.id===source[0]);return (match?.round||'이전 경기')+' · '+(source[1]==='winner'?'승자':'패자');};
 const competitions:TournamentView[]=participatingCompetitions(g,national).map(c=>({id:c.id,name:c.name,detail:competitionRule(competitionFamily(c))?.detail,source:competitionRule(competitionFamily(c))?.source,start:date(g.year,c.start),end:date(g.year,c.end),national:!!c.meta?.national,knockout:c.kind==='bracket'||c.kind==='groups',champion:c.finished&&c.ranking[0]?nameOf(c.ranking[0]):undefined,matches:g.fixtures.filter(f=>f.comp===c.id).map(f=>({id:f.id,date:date(g.year,f.day),stage:f.round,home:f.home?nameOf(f.home):'',away:f.away?nameOf(f.away):'',score:f.result?.score.join(' : '),winner:f.result?nameOf(f.result.winner):undefined,fromHome:fromMatch(f.fromHome),fromAway:fromMatch(f.fromAway)}))}));
 return <><StandingNotices media={g.managerFeatures?.media} competitions={competitions.map(c=>c.id)}/><TournamentBrowser competitions={competitions} onlyNational={national}/></>;
}
