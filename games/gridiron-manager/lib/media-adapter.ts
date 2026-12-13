import {applyStaff} from './staff-desk';
import {dispatchReports} from './club-correspondence';
import {standingFacts} from './standing-facts';
import {standingBulletin} from './season-bulletin';
import {playerEventFacts} from './player-event-facts';
import {settleStandingAwards} from './standing-finance';
import {syncAccounts,cashTotals} from './accounting';
import {hydrateHealth} from './health-adapter';
import {managementReview} from './management-reviews';
import {stageName} from './competition-labels';
import type {Game} from './football-types';
import {refreshWorldMedia,mediaKey,type MediaSnapshot,type MediaMatch,type MediaCompetition} from './world-media';
const span=(fs:{date:string}[],fallback:string)=>{const dates=fs.map(f=>f.date).sort();return [dates[0]||fallback,dates.at(-1)||fallback];};

export function mediaSnapshot(g:Game):MediaSnapshot{
 const teams=new Map(g.teams.map(t=>[t.id,t])),players=new Map(g.players.map(p=>[p.id,p]));
 const name=(id:string)=>teams.get(id)?.name||id;
 const value=(s:Record<string,number>)=>s.passTD*4+s.rushTD*6+s.recTD*6+s.defInt*5+s.sacks*3+s.tackles*.3+s.passYds*.03+s.rushYds*.08+s.recYds*.08;
 const matches:MediaMatch[]=g.fixtures.filter(f=>f.done&&f.score).map(f=>{const mvp=Object.entries(f.box||{}).filter(([id])=>players.get(id)?.team===f.winner).sort((a,b)=>value(b[1])-value(a[1]))[0]?.[0];return {id:f.id,date:f.date,competition:f.league,home:f.home,away:f.away,homeName:name(f.home),awayName:name(f.away),score:f.score!,winner:f.winner,mvp:players.get(mvp)?.name,round:stageName(f.stage)};});
 const competitions:MediaCompetition[]=['AGL','CFB'].map(id=>{const fs=g.fixtures.filter(f=>f.league===id),played=matches.filter(f=>f.competition===id),winner=g.playoffs.find(p=>p.league===id)?.champion;const best=winner?g.players.filter(p=>p.team===winner&&p.stats.games>0).sort((a,b)=>value(b.stats)-value(a.stats))[0]:undefined;const final=fs.find(f=>f.done&&['crownbowl','cfp4'].includes(f.stage)),runner=final?[final.home,final.away].find(id=>id!==winner):undefined;const [start,end]=span(fs,g.year+'-08-01');return {championId:winner||undefined,runnerUpId:runner,runnerUpName:runner?name(runner):undefined,id,name:id,season:g.year,start,end,national:false,complete:!!winner,champion:winner?name(winner):undefined,mvp:best?.name,played:played.length,scheduled:fs.length};});
 return {fixtures:g.fixtures.map(f=>({id:f.id,date:f.date,home:f.home,away:f.away,homeName:name(f.home),awayName:name(f.away),competition:f.league})),sport:'football-us',seasonStart:g.year+'-03-01',year:g.year,date:g.day,club:g.teamId,clubName:name(g.teamId),national:[],balance:g.teams.find(t=>t.id===g.teamId)?.budget||0,currency:'USD',matches,competitions,operations:g.news.filter(n=>n.date>=g.year+'-03-01').map(n=>({id:mediaKey(n.date+n.text),date:n.date,title:'구단 운영 보고',body:n.text}))};
}
export function syncMedia(g:Game){hydrateHealth(g);
 const facts=standingFacts(g);
 syncAccounts(g);settleStandingAwards(g,facts);
 const book=syncAccounts(g),snapshot=mediaSnapshot(g);
 snapshot.milestones=[...facts.map(standingBulletin),...playerEventFacts(g)];
 const totals=cashTotals(book,snapshot.date.slice(0,7)+'-01',snapshot.date);snapshot.finance={period:snapshot.date.slice(0,7),operating:totals.operating,business:totals.business};dispatchReports(g,refreshWorldMedia(g,snapshot),snapshot.date,snapshot.club);managementReview(g,snapshot);applyStaff(g);return g;}
