import {applyStaff} from './staff-desk';
import {dispatchReports} from './club-correspondence';
import {standingFacts} from './standing-facts';
import {standingBulletin} from './season-bulletin';
import {playerEventFacts} from './player-event-facts';
import {settleStandingAwards} from './standing-finance';
import {syncAccounts,cashTotals} from './accounting';
import {hydrateHealth} from './health-adapter';
import {managementReview} from './management-reviews';
import type {Game} from './types';
import {TRACKS} from './data';
import {refreshWorldMedia,mediaKey,type MediaSnapshot,type MediaMatch,type MediaCompetition} from './world-media';
const span=(fs:{date:string}[],fallback:string)=>{const dates=fs.map(f=>f.date).sort();return [dates[0]||fallback,dates.at(-1)||fallback];};

export function mediaSnapshot(g:Game):MediaSnapshot{
 const name=(id:string)=>g.teams.find(t=>t.id===id)?.name||id,driver=(id:string)=>g.drivers.find(p=>p.id===id)?.name||id;
 const races=g.calendar.flatMap(r=>(['sprint','race'] as const).flatMap(kind=>{const results=r.results[kind];if(!results?.length)return [];const ordered=[...results].sort((a,b)=>a.position-b.position),winner=ordered[0];return [{id:r.id+':'+kind,date:r.date,name:(TRACKS.find(t=>t.id===r.track)?.name||r.track)+(kind==='sprint'?' · Sprint':''),winner:driver(winner.driver),team:name(winner.team),winnerTeamId:winner.team,ownPosition:ordered.find(x=>x.team===g.teamId)?.position,podium:ordered.slice(0,3).map(x=>driver(x.driver))}];}));
 const complete=g.calendar.length>0&&g.calendar.every(r=>r.done),ds=[...g.drivers].sort((a,b)=>b.stats.points-a.stats.points||b.stats.wins-a.stats.wins),ts=[...g.teams].sort((a,b)=>b.stats.points-a.stats.points||b.stats.wins-a.stats.wins),start=g.calendar[0]?.date||g.year+'-03-01',end=g.calendar.at(-1)?.date||g.day;
 const competitions:MediaCompetition[]=[{championId:complete?ts[0]?.id:undefined,runnerUpId:complete?ts[1]?.id:undefined,runnerUpName:complete?ts[1]?.name:undefined,margin:complete&&ts[1]?ts[0].stats.points-ts[1].stats.points:undefined,id:'constructors',name:'컨스트럭터 챔피언십',season:g.year,start,end,national:false,complete,champion:complete?ts[0]?.name:undefined,leader:ts[0]?.name,played:g.calendar.filter(r=>r.done).length,scheduled:g.calendar.length},{championId:complete?ds[0]?.team||undefined:undefined,runnerUpId:complete&&ds[1]?.team!==ds[0]?.team?ds[1]?.team||undefined:undefined,runnerUpName:complete?ds[1]?.name:undefined,margin:complete&&ds[1]?ds[0].stats.points-ds[1].stats.points:undefined,id:'drivers',name:'드라이버 챔피언십',season:g.year,start,end,national:false,complete,champion:complete?ds[0]?.name:undefined,leader:ds[0]?.name,played:g.calendar.filter(r=>r.done).length,scheduled:g.calendar.length}];
 const next=g.calendar.find(c=>!c.done&&c.date>=g.day);
 return {nextRace:next?{id:next.id,date:next.date,name:TRACKS.find(t=>t.id===next.track)?.name||next.track}:undefined,sport:'racing',seasonStart:g.year+'-01-01',year:g.year,date:g.day,club:g.teamId,clubName:name(g.teamId),national:[],balance:g.teams.find(t=>t.id===g.teamId)?.budget||0,currency:'USD',matches:[],competitions,races,operations:g.news.filter(n=>n.day>=g.year+'-01-01').map(n=>({id:mediaKey(n.day+n.text),date:n.day,title:'팀 운영 보고',body:n.text}))};
}
export function syncMedia(g:Game){hydrateHealth(g);
 const facts=standingFacts(g);
 syncAccounts(g);settleStandingAwards(g,facts);
 const book=syncAccounts(g),snapshot=mediaSnapshot(g);
 snapshot.milestones=[...facts.map(standingBulletin),...playerEventFacts(g)];
 const totals=cashTotals(book,snapshot.date.slice(0,7)+'-01',snapshot.date);snapshot.finance={period:snapshot.date.slice(0,7),operating:totals.operating,business:totals.business};dispatchReports(g,refreshWorldMedia(g,snapshot),snapshot.date,snapshot.club);managementReview(g,snapshot);applyStaff(g);return g;}
