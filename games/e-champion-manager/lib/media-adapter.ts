import {applyStaff} from './staff-desk';
import {dispatchReports} from './club-correspondence';
import {standingFacts} from './standing-facts';
import {standingBulletin} from './season-bulletin';
import {playerEventFacts} from './player-event-facts';
import {syncAccounts,cashTotals} from './accounting';
import {hydrateHealth} from './health-adapter';
import {managementReview} from './management-reviews';
import type {GameState as Game} from './types';
import {nameOf} from './catalog';
import {refreshWorldMedia,mediaKey,type MediaSnapshot,type MediaMatch,type MediaCompetition} from './world-media';
const span=(fs:{date:string}[],fallback:string)=>{const dates=fs.map(f=>f.date).sort();return [dates[0]||fallback,dates.at(-1)||fallback];};

const dateOf=(year:number,day:number)=>new Date(Date.UTC(year,0,1+day)).toISOString().slice(0,10);
export function mediaSnapshot(g:Game):MediaSnapshot{
 const best=(fs:Game['fixtures'])=>{const counts=new Map<string,number>();for(const f of fs)for(const r of f.result?.games||[])if(r.mvp)counts.set(r.mvp,(counts.get(r.mvp)||0)+1);const id=[...counts].sort((a,b)=>b[1]-a[1]||a[0].localeCompare(b[0]))[0]?.[0];const p=g.players.find(p=>p.id===id);return p?p.handle+' ('+p.name+')':undefined;};
 const matches:MediaMatch[]=g.fixtures.filter(f=>f.result).map(f=>({id:f.id,date:dateOf(g.year,f.day),competition:f.comp,home:f.home,away:f.away,homeName:nameOf(f.home),awayName:nameOf(f.away),score:f.result!.score,winner:f.result!.winner,mvp:best([f]),round:f.round}));
 const competitions:MediaCompetition[]=g.competitions.map(c=>{const fs=g.fixtures.filter(f=>f.comp===c.id),titleEvent=c.finished&&!!(c.meta?.finalOf||c.meta?.globalFinal);return {championId:titleEvent?c.ranking[0]:undefined,runnerUpId:titleEvent?c.ranking[1]:undefined,runnerUpName:titleEvent&&c.ranking[1]?nameOf(c.ranking[1]):undefined,international:c.league==='국제',id:c.id,name:c.name,season:g.year,start:dateOf(g.year,c.start),end:dateOf(g.year,c.end),national:!!c.meta?.national,complete:titleEvent,champion:titleEvent&&c.ranking[0]?nameOf(c.ranking[0]):undefined,mvp:c.finished?best(fs):undefined,leader:c.ranking[0]?nameOf(c.ranking[0]):undefined,played:fs.filter(f=>f.result).length,scheduled:fs.length};});
 return {fixtures:g.fixtures.map(f=>({id:f.id,date:dateOf(g.year,f.day),home:f.home,away:f.away,homeName:nameOf(f.home),awayName:nameOf(f.away),competition:f.comp})),sport:'esports',seasonStart:g.year+'-01-01',year:g.year,date:dateOf(g.year,g.day),club:g.club,clubName:nameOf(g.club),national:g.national?['national:'+g.national]:[],balance:g.cash,currency:'USD',matches,competitions,operations:g.news.map(n=>({id:mediaKey(g.year+':'+n.day+n.text),date:dateOf(g.year,n.day),title:'구단 운영 보고',body:n.text}))};
}
export function syncMedia(g:Game){hydrateHealth(g);
 const facts=standingFacts(g);
 const book=syncAccounts(g),snapshot=mediaSnapshot(g);
 snapshot.milestones=[...facts.map(standingBulletin),...playerEventFacts(g)];
 const totals=cashTotals(book,snapshot.date.slice(0,7)+'-01',snapshot.date);snapshot.finance={period:snapshot.date.slice(0,7),operating:totals.operating,business:totals.business};dispatchReports(g,refreshWorldMedia(g,snapshot),snapshot.date,snapshot.club);managementReview(g,snapshot);applyStaff(g);return g;}
