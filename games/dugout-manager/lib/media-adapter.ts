import {applyStaff} from './staff-desk';
import {dispatchReports} from './club-correspondence';
import {standingFacts} from './standing-facts';
import {standingBulletin} from './season-bulletin';
import {playerEventFacts} from './player-event-facts';
import {settleStandingAwards} from './standing-finance';
import {syncAccounts,cashTotals} from './accounting';
import {hydrateHealth} from './health-adapter';
import {managementReview} from './management-reviews';
import type {Game} from './baseball-types';
import {refreshWorldMedia,mediaKey,type MediaSnapshot,type MediaMatch,type MediaCompetition} from './world-media';
const span=(fs:{date:string}[],fallback:string)=>{const dates=fs.map(f=>f.date).sort();return [dates[0]||fallback,dates.at(-1)||fallback];};

export function mediaSnapshot(g:Game):MediaSnapshot{
 const name=(id:string)=>g.teams.find(t=>t.id===id)?.name||id,competition=(f:Game['fixtures'][number])=>f.tournament||f.league;
 const matches:MediaMatch[]=g.fixtures.filter(f=>f.done&&f.score).map(f=>({id:f.id,date:f.date,competition:competition(f),home:f.home,away:f.away,homeName:name(f.home),awayName:name(f.away),score:f.score!,winner:f.winner,round:f.stage}));
 const competitions:MediaCompetition[]=g.leagues.map(c=>{const fs=g.fixtures.filter(f=>f.league===c.id&&!f.tournament),played=matches.filter(f=>f.competition===c.id),winner=g.playoffs.find(p=>p.league===c.id)?.champion;const best=winner?g.players.filter(p=>p.team===winner).sort((a,b)=>(b.stats.h+b.stats.hr*3+b.stats.rbi*.4+b.stats.ks*.3-b.stats.er*.5)-(a.stats.h+a.stats.hr*3+a.stats.rbi*.4+a.stats.ks*.3-a.stats.er*.5))[0]:undefined;const final=g.playoffs.find(p=>p.league===c.id)?.series.filter(x=>x.winner===winner).at(-1),runner=final?[final.home,final.away].find(id=>id!==winner):undefined;const [start,end]=span(fs,g.year+'-03-01');return {championId:winner||undefined,runnerUpId:runner,runnerUpName:runner?name(runner):undefined,id:c.id,name:c.name,season:g.year,start,end,national:false,complete:!!winner,champion:winner?name(winner):undefined,mvp:best?.name,played:played.length,scheduled:fs.length};});
 for(const c of g.tournaments.filter(c=>c.date.slice(0,4)===String(g.year))){const fs=g.fixtures.filter(f=>f.tournament===c.id),played=matches.filter(f=>f.competition===c.id);const roster=c.champion?new Set(c.rosters[c.champion]||[]):new Set<string>();const best=g.players.filter(p=>roster.has(p.id)).sort((a,b)=>(b.stats.h+b.stats.hr*3+b.stats.ks*.3+b.contact*.03+b.stuff*.03)-(a.stats.h+a.stats.hr*3+a.stats.ks*.3+a.contact*.03+a.stuff*.03))[0];const final=fs.filter(f=>f.done&&/결승|final/i.test(f.stage)&&[f.home,f.away].includes(c.champion||'')).at(-1),runner=final?[final.home,final.away].find(id=>id!==c.champion):undefined;competitions.push({championId:c.champion||undefined,runnerUpId:runner,runnerUpName:runner?name(runner):undefined,international:true,id:c.id,name:c.name,season:g.year,start:c.date,end:c.end,national:true,complete:!!c.champion,champion:c.champion?name(c.champion):undefined,mvp:best?.name,played:played.length,scheduled:fs.length});}
 const own=g.career.clubJob||g.teamId;
 return {fixtures:g.fixtures.map(f=>({id:f.id,date:f.date,home:f.home,away:f.away,homeName:name(f.home),awayName:name(f.away),competition:competition(f)})),sport:'baseball',seasonStart:g.year+'-01-01',year:g.year,date:g.day,club:own,clubName:name(own),national:g.career.nationalJob?[g.career.nationalJob]:[],balance:g.teams.find(t=>t.id===own)?.budget||0,currency:'USD',matches,competitions,operations:g.news.filter(n=>n.date>=g.year+'-01-01').map(n=>({id:mediaKey(n.date+n.text),date:n.date,title:'구단 운영 보고',body:n.text}))};
}
export function syncMedia(g:Game){hydrateHealth(g);
 const facts=standingFacts(g);
 syncAccounts(g);settleStandingAwards(g,facts);
 const book=syncAccounts(g),snapshot=mediaSnapshot(g);
 snapshot.milestones=[...facts.map(standingBulletin),...playerEventFacts(g)];
 const totals=cashTotals(book,snapshot.date.slice(0,7)+'-01',snapshot.date);snapshot.finance={period:snapshot.date.slice(0,7),operating:totals.operating,business:totals.business};dispatchReports(g,refreshWorldMedia(g,snapshot),snapshot.date,snapshot.club);managementReview(g,snapshot);applyStaff(g);return g;}
