import {applyStaff} from './staff-desk';
import {dispatchReports} from './club-correspondence';
import {standingFacts} from './standing-facts';
import {standingBulletin} from './season-bulletin';
import {playerEventFacts} from './player-event-facts';
import {settleStandingAwards} from './standing-finance';
import {trophy} from './records';
import {competitionTable} from './world';
import {syncAccounts,cashTotals} from './accounting';
import {hydrateHealth} from './health-adapter';
import {managementReview} from './management-reviews';
import {competitionStage} from './competition-labels';
import type {Fixture,Game,Player} from './game';
import {KR} from './game';
import {nationName} from './career';
import {refreshWorldMedia,type MediaSnapshot,type MediaMatch,type MediaCompetition} from './world-media';

/** Game.year is a calendar year; the club's competition owns its season year. */
function mediaPeriod(g:Game,club:string){
 const league=g.teams.find(t=>t.id===club)?.league,primary=league?g.world?.competitions[league]:undefined;
 const year=primary?.season??g.year;
 let seasonStart=primary?primary.start.slice(0,4)+(primary.start.slice(5,7)>='07'?'-07-01':'-01-01'):year+'-01-01';
 // Include preseason appointments and earlier cups (including Brazilian state leagues).
 const starts=Object.values(g.world?.competitions||{}).filter(c=>club&&c.season===year&&c.teams.includes(club)).map(c=>c.start);
 if(g.records?.since?.startsWith(year+'-'))starts.push(g.records.since);
 for(const start of starts)if(start&&start<seasonStart)seasonStart=start;
 if(seasonStart>g.day)seasonStart=g.day.slice(0,4)+'-01-01';
 return {year,seasonStart};
}

export function mediaSnapshot(g:Game):MediaSnapshot{
 const club=g.career?.clubJob===null?'':g.career?.clubJob||g.teamId,{year,seasonStart}=mediaPeriod(g,club);
 const names=new Map(g.teams.map(t=>[t.id,t.foundation?.design.name||KR[t.name]||t.short]));
 const nationalNames=new Map<string,string>();
 const name=(id:string)=>{
  if(!id.startsWith('NT:'))return names.get(id)||id;
  let value=nationalNames.get(id);
  if(!value){value=nationName(id.slice(3));nationalNames.set(id,value);}
  return value;
 };
 const fixtures:NonNullable<MediaSnapshot['fixtures']>=[],matches:MediaMatch[]=[];
 const counts=new Map<string,{scheduled:number;played:number;lastFinal?:Fixture}>();
 for(const [scheduleId,rounds] of Object.entries(g.schedules)){
  let index=0;
  for(const round of rounds)for(const f of round){
   const competition=f.competition||scheduleId,entry={id:f.id||scheduleId+':'+index,date:f.date||g.day,home:f.h,away:f.a,homeName:name(f.h),awayName:name(f.a),competition};
   index++;
   fixtures.push(entry);
   let count=counts.get(competition);
   if(!count){count={scheduled:0,played:0};counts.set(competition,count);}
   count.scheduled++;
   if(f.phase==='final'||f.phase==='italy-title'||f.stage==='cup')count.lastFinal=f;
   if(f.hg===null||f.ag===null)continue;
   count.played++;
   const winner=f.winner||(f.pens?(f.pens[0]>f.pens[1]?f.h:f.a):f.hg>f.ag?f.h:f.ag>f.hg?f.a:undefined);
   matches.push({...entry,score:[f.hg,f.ag],winner,round:competitionStage(f)});
  }
 }
 const world=Object.values(g.world?.competitions||{}),champions=new Set(world.map(c=>c.champion).filter(Boolean));
 const top=new Map<string,{player:Player;score:number}>();
 if(champions.size)for(const p of g.players){
  const score=p.goals*4+p.apps*.1+p.rating*.05;
  for(const id of [p.teamId,'NT:'+p.nation]){
   if(champions.has(id)&&(!top.has(id)||score>top.get(id)!.score))top.set(id,{player:p,score});
  }
 }
 const competitions:MediaCompetition[]=world.map(c=>{
  const count=counts.get(c.id),last=count?.lastFinal;
  const table=c.complete&&c.champion&&!last?competitionTable(g,c.id):[];
  const fromTable=!!c.champion&&table[0]?.team.id===c.champion&&!!table[1];
  const runner=last&&c.champion?[last.h,last.a].find(id=>id!==c.champion):fromTable?table[1].team.id:undefined;
  return {id:c.id,name:c.name,season:c.season,start:c.start,end:c.end,
   championId:c.champion||undefined,champion:c.champion?name(c.champion):undefined,mvp:c.champion?top.get(c.champion)?.player.name:undefined,
   runnerUpId:runner,runnerUpName:runner?name(runner):undefined,margin:fromTable?table[0].points-table[1].points:undefined,
   international:c.category==='national'||/^(eufc|afc|caf|nafc|safc|ocfc|wfa)\./.test(c.id),
   national:c.category==='national'||c.teams.some(t=>t.startsWith('NT:')),complete:c.complete,
   played:count?.played||0,scheduled:count?.scheduled||0};
 });
 return {fixtures,sport:'football',seasonStart,year,date:g.day,club,clubName:club?name(club):g.career?.nationalJob?nationName(g.career.nationalJob):g.manager,national:g.career?.nationalJob?['NT:'+g.career.nationalJob]:[],balance:g.balance,currency:'EUR',matches,competitions,operations:g.messages.filter(n=>n.day>=seasonStart).map(n=>({id:n.id,date:n.day,title:n.title,body:n.body}))};
}
export function syncMedia(g:Game){hydrateHealth(g);
 const facts=standingFacts(g);
 syncAccounts(g);settleStandingAwards(g,facts);
 for(const f of facts){
  if(f.kind!=='clinch'||f.award!=='league'||f.date>g.day)continue;
  const current=g.records?.teams[f.teamId]?.trophies.find(t=>t.competition===f.competitionId&&t.year===f.season);
  if(current){if(current.day>f.date)current.day=f.date;}
  else g.records=trophy({...g,day:f.date},f.teamId,f.competitionId,f.fields[1],f.season).records;
 }
 const book=syncAccounts(g),snapshot=mediaSnapshot(g);
 snapshot.milestones=[...facts.map(standingBulletin),...playerEventFacts(g)];
 const totals=cashTotals(book,snapshot.date.slice(0,7)+'-01',snapshot.date);snapshot.finance={period:snapshot.date.slice(0,7),operating:totals.operating,business:totals.business};dispatchReports(g,refreshWorldMedia(g,snapshot),snapshot.date,snapshot.club);managementReview(g,snapshot);applyStaff(g);return g;}
