import {recordNationalCallups} from './player-event-facts';
import {ensureTournamentTeams,setSquadPlayer,advanceDevelopmentCohorts} from './national-squads';
import {recentSelectionScore} from './manager-features';
import seeds from './competition-seeds.json';
import type {Game,Tournament,Fixture,Player,Position} from './baseball-types';
import {addDays,isPitcher,nationalId} from './rules';
import {roundRobin,standings} from './schedule';
import {nationalPool,autoLineup} from './roster';
import {generatePlayer} from './generation';
import {worldId} from './world';
import {selectionScore} from './training';

export {tournamentCalendar} from './international-calendar';
import {tournamentCalendar,ensureNationalTeams,INTERNATIONAL_REVISION,rosterLimit,pitcherQuota} from './international-calendar';
const overAge=(g:Game,p:Player)=>p.age>24&&(p.draft?g.year-p.draft.year>=3:p.service>3);
const minimumPitchers=(tour:Tournament)=>tour.squad&&tour.squad!=='SENIOR'?pitcherQuota(tour):tour.kind==='WDC'?14:3;
function selectionPool(g:Game,tour:Tournament,team:string,preferred:string[]=[]){
 const rank=(p:Player)=>(selectionScore(p)*.5+recentSelectionScore(g,p)*.5)+(preferred.includes(p.id)?1000:0);
 const pool=nationalPool(g,team,tour).sort((a,b)=>rank(b)-rank(a)||a.id.localeCompare(b.id));
 if(tour.kind!=='APDC')return pool;
 const young=pool.filter(p=>!overAge(g,p)),over=pool.filter(p=>overAge(g,p));
 // Spend wildcard slots on missing fielders before filling an already deep bullpen.
 const chosen=[...young];for(let i=0;i<3&&over.length;i++){
  const needC=chosen.filter(p=>p.pos==='C').length<2,needB=chosen.filter(p=>!isPitcher(p)).length<rosterLimit(tour)-pitcherQuota(tour),needP=chosen.filter(isPitcher).length<pitcherQuota(tour);
  const index=over.findIndex(p=>needC?p.pos==='C':needB?!isPitcher(p):needP?isPitcher(p):true);
  chosen.push(over.splice(index<0?0:index,1)[0]);
 }
 return chosen.sort((a,b)=>rank(b)-rank(a)||a.id.localeCompare(b.id));
}
export function ensureNationalDepth(g:Game,tour:Tournament,team:string,preferred:string[]){
 const t=g.teams.find(t=>t.id===team)!;let pool=selectionPool(g,tour,team,preferred);
 const add=(pos:Position)=>{const before=pool.length,p=generatePlayer(g,t,0,g.year,true,{id:worldId(g,'national-cover'),pos,age:20,source:'게임 진행용 대표팀 예비 선수'});setSquadPlayer(p,tour.squad||'SENIOR');g.players.push(p);pool=selectionPool(g,tour,team,preferred);if(pool.length<=before)throw Error('국가대표 예비 선수의 출전 자격을 확인하세요.');};
 // Fill missing positions only. The federation can draw on professional
 // players without creating a separate national copy of each player.
 const quota=pitcherQuota(tour),batters=rosterLimit(tour)-quota;
 while(pool.filter(p=>p.pos==='C').length<2)add('C');
 while(pool.filter(p=>!isPitcher(p)).length<batters){
  const spots:Position[]=['SS','CF','2B','3B','1B','LF','RF','DH'];
  add(spots.find(pos=>!pool.some(p=>p.pos===pos))||spots[pool.length%spots.length]);
 }
 while(pool.filter(isPitcher).length<quota)add(pool.filter(p=>p.pos==='SP').length<Math.min(5,quota)?'SP':'RP');
 return pool;
}
export function prepareNationalTeam(g:Game,team:string){
 const t=g.teams.find(t=>t.id===team);if(!t||t.league!=='NAT')return;
 const tour=g.tournaments.filter(x=>x.teams.includes(team)&&x.end>=g.day&&!x.champion).sort((a,b)=>a.date.localeCompare(b.date))[0];
 if(tour){automaticNationalRoster(g,tour,team,tour.rosters[team]||[]);return;}
 const squad=t.squad||'SENIOR',template=tournamentCalendar(g.year+1,g).find(x=>(x.squad||'SENIOR')===squad);
 if(template){const reserve={...template,date:g.day,end:g.day,rosters:{}};const pool=ensureNationalDepth(g,reserve,team,[]);t.lineup=autoLineup(pool,t.lineup.strategy);}
}
export function automaticNationalRoster(g:Game,tour:Tournament,team:string,preferred:string[]=[]){
 const pool=ensureNationalDepth(g,tour,team,preferred);
 const count=rosterLimit(tour),pitcherCount=pitcherQuota(tour);
 const pitchers=pool.filter(isPitcher).slice(0,Math.min(pitcherCount,count-9)),catchers=pool.filter(p=>p.pos==='C').slice(0,2),used=new Set([...pitchers,...catchers].map(p=>p.id));
 const coverage=autoLineup(pool).order.map(id=>pool.find(p=>p.id===id)!).filter(p=>p&&!used.has(p.id));
 const fielders=[...new Map([...coverage,...pool.filter(p=>!isPitcher(p)&&!used.has(p.id))].map(p=>[p.id,p])).values()].slice(0,count-used.size);
 const selected=[...pitchers,...catchers,...fielders];recordNationalCallups(g,tour,team,selected);tour.rosters[team]=selected.map(p=>p.id);
 const t=g.teams.find(t=>t.id===team)!;if(team!==g.career.nationalJob||!t.lineup.order.length||[...t.lineup.order,...t.lineup.rotation].some(id=>!tour.rosters[team].includes(id)))t.lineup=autoLineup(selected,t.lineup.strategy);
}
export function ensureNationalRoster(g:Game,tour:Tournament,team:string){
 const ids=tour.rosters[team]||[],pool=nationalPool(g,team,tour),selected=pool.filter(p=>ids.includes(p.id));
 const max=rosterLimit(tour);
 const playable=selected.filter(p=>!isPitcher(p)).length>=9&&selected.filter(isPitcher).length>=minimumPitchers(tour);
 if(playable&&selected.filter(isPitcher).length>=pitcherQuota(tour)&&selected.filter(p=>p.pos==='C').length>=2&&new Set(ids).size===ids.length&&selected.length===ids.length&&ids.length===max&&(tour.kind!=='APDC'||selected.filter(p=>overAge(g,p)).length<=3))return;
 // Repair legacy rosters and injury vacancies, retaining valid picks where possible.
 automaticNationalRoster(g,tour,team,selected.map(p=>p.id));
}
function queueGroups(g:Pick<Game,'fixtures'>,t:Tournament,groups:string[][],date:string,stage:string,carry=false){
 groups.forEach((group,index)=>{
  let rounds=roundRobin(group);
  if(carry&&t.groups.length===2){const sides=t.groups.map(ids=>group.filter(id=>ids.includes(id)));if(sides[0].length===sides[1].length)rounds=sides[0].map((_,day)=>sides[0].map((id,i)=>[id,sides[1][(i+day)%sides[1].length]] as [string,string]));}
  rounds.forEach((pairs,day)=>pairs.forEach(([home,away],p)=>{
   if(carry&&g.fixtures.some(f=>f.tournament===t.id&&f.done&&f.stage!==stage&&[f.home,f.away].includes(home)&&[f.home,f.away].includes(away)))return;
   g.fixtures.push({id:`${t.id}_${stage}_${index}_${day}_${p}`,date:addDays(date,day),home,away,league:'NAT',stage,group:String(index),tournament:t.id,half:1,done:false});
  }));
 });
}
function seedTournament(g:Pick<Game,'year'|'fixtures'>,t:Tournament){if(t.kind==='WDC'&&g.year===2026){seeds.wbc2026.forEach((f,i)=>g.fixtures.push({id:t.id+'_조별리그_'+i,...f,league:'NAT',stage:'조별리그',group:String(t.groups.findIndex(ids=>ids.includes(f.home))),tournament:t.id,half:1,done:false}));}else if(t.kind==='APDC'&&g.year===2026){[['KOR','AUS'],['TPE','JPN'],['AUS','TPE'],['JPN','KOR'],['AUS','JPN'],['KOR','TPE']].forEach(([away,home],i)=>g.fixtures.push({id:t.id+'_조별리그_'+i,date:addDays(t.date,Math.floor(i/2)),home:nationalId(home),away:nationalId(away),league:'NAT',stage:'조별리그',group:'0',tournament:t.id,half:1,done:false}));}else queueGroups(g,t,t.groups,t.date,'조별리그');}
export function firstNationalFixtureDate(g:Game,year:number,team:string){
 const calendar={year,fixtures:[] as Fixture[]};
 for(const tournament of tournamentCalendar(year,g))if(tournament.teams.includes(team))seedTournament(calendar,tournament);
 return calendar.fixtures.filter(f=>f.home===team||f.away===team).map(f=>f.date).sort()[0];
}
export function seedTournaments(g:Game){
 ensureNationalTeams(g);g.international??={revision:INTERNATIONAL_REVISION,results:[]};g.international.revision=INTERNATIONAL_REVISION;
 advanceDevelopmentCohorts(g);g.tournaments=tournamentCalendar(g.year,g);ensureTournamentTeams(g,g.tournaments);for(const t of g.tournaments)seedTournament(g,t);
}
export function ensureInternationalCalendar(g:Game){
 if(g.international?.revision===INTERNATIONAL_REVISION)return;
 ensureNationalTeams(g);g.international??={revision:0,results:[]};
 for(const t of g.tournaments)if(t.champion)recordInternationalResult(g,t);
 // Never backfill past fixtures, reset a live tournament or overwrite a result.
 const calendar=tournamentCalendar(g.year,g);ensureTournamentTeams(g,calendar);
 for(const t of calendar)if(t.date>=g.day&&!g.tournaments.some(x=>x.id===t.id)){g.tournaments.push(t);seedTournament(g,t);}
 g.tournaments.sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
 g.fixtures.sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
 g.international.revision=INTERNATIONAL_REVISION;
}
function recordInternationalResult(g:Game,t:Tournament){
 const state=g.international??={revision:INTERNATIONAL_REVISION,results:[]};
 const fs=g.fixtures.filter(f=>f.tournament===t.id&&f.done),final=fs.find(f=>f.stage==='결승'),bronze=fs.find(f=>f.stage==='동메달전');
 const medal=(f:Fixture|undefined)=>f?.winner?[f.winner,f.home===f.winner?f.away:f.home]:[];
 const round=(id:string)=>Math.max(0,...fs.filter(f=>[f.home,f.away].includes(id)).map(f=>f.stage==='4강'?3:f.stage==='8강'?2:f.stage==='슈퍼라운드'?2:f.stage==='2라운드'?1:0));
 const standingsIds=standings(g,'NAT',{ids:t.teams,tournament:t.id}).sort((a,b)=>round(b.team)-round(a.team)).map(r=>r.team);
 const ranking=[...new Set([...medal(final),...medal(bronze),...standingsIds])];
 state.results=state.results.filter(x=>x.id!==t.id);state.results.push({id:t.id,kind:t.kind,year:g.year,ranking});state.results=state.results.filter(x=>x.year>=g.year-8);
}
function refreshGlobalGamesField(g:Game){
 if(g.year!==2028)return;
 const expected=tournamentCalendar(g.year,g).find(t=>t.kind==='GLOBALGAMES'),tour=g.tournaments.find(t=>t.kind==='GLOBALGAMES');
 if(!expected||!tour||tour.stage||tour.date<=g.day||g.fixtures.some(f=>f.tournament===tour.id&&f.done)||g.match&&g.match.fixture.startsWith(tour.id))return;
 if(expected.teams.join()===tour.teams.join())return;
 tour.teams=expected.teams;tour.groups=expected.groups;tour.rosters=Object.fromEntries(Object.entries(tour.rosters).filter(([team])=>tour.teams.includes(team)));
 g.fixtures=g.fixtures.filter(f=>f.tournament!==tour.id);seedTournament(g,tour);
}
function completeTournament(g:Game,t:Tournament,winner:string){
 t.champion=winner;
 if(t.format==='qualifier')t.qualified=standings(g,'NAT',{ids:t.teams,tournament:t.id}).slice(0,t.qualifyCount||1).map(r=>r.team);
 else g.trophies.push({year:g.year,team:winner,name:t.name});
 recordInternationalResult(g,t);refreshGlobalGamesField(g);
}
function knockout(g:Game,t:Tournament,pairs:[string,string][],date:string,stage:string){pairs.forEach(([h,a],i)=>g.fixtures.push({id:`${t.id}_${stage}_${i}`,date,home:h,away:a,league:'NAT',stage,tournament:t.id,half:2,done:false}));}
function currentStage(t:Tournament){
 if(t.format)return formatStage(t);
 if(t.stage===0)return '조별리그';
 if(t.kind==='APDC')return '결승';
 if(t.kind==='WDC')return ['조별리그','8강','4강','결승'][t.stage];
 if(t.kind==='TOP12')return ['조별리그','2라운드','슈퍼라운드','결승'][t.stage];
 return t.stage===1?'슈퍼라운드':'결승';
}
export function awaitingNationalRound(g:Game,team:string){
 return g.tournaments.some(t=>{
  if(t.champion||t.format==='qualifier'||t.date>g.day||!t.teams.includes(team))return false;
  const stage=currentStage(t);
  if(stage==='결승')return false;
  const own=g.fixtures.filter(f=>f.tournament===t.id&&(f.home===team||f.away===team));
  if(own.some(f=>!f.done))return false;
  const played=own.filter(f=>f.stage===stage&&f.done);
  if(stage==='8강'||stage==='4강'&&t.kind==='WDC')return played.some(f=>f.winner===team);
  return played.length>0;
 });
}
export function progressNationals(g:Game){const before=g.fixtures.length;for(const t of g.tournaments){if(t.champion)continue;if(g.day>=addDays(t.date,-10))for(const team of t.teams)if(!t.rosters[team])automaticNationalRoster(g,t,team);
 const stage=currentStage(t);const fs=g.fixtures.filter(f=>f.tournament===t.id&&f.stage===stage);if(!fs.length||fs.some(f=>!f.done))continue;
 if(stage==='결승'){const medals=g.fixtures.filter(f=>f.tournament===t.id&&['결승','동메달전'].includes(f.stage));if(medals.some(f=>!f.done))continue;completeTournament(g,t,fs[0].winner!);continue;}
 if(t.format){progressFormat(g,t,fs,stage);continue;}
 const leaders=(groups:string[][],from:string)=>groups.map((ids,i)=>standings(g,'NAT',{ids,tournament:t.id,stage:from,group:String(i)}).slice(0,t.advancePerGroup||2).map(r=>r.team));const date=addDays(g.day,(t.kind==='ASIAN'||t.kind==='ASIA_CHAMP'||t.kind==='AMERICAS'||t.kind==='CAC'||['U23','U18','U15','U12'].includes(t.kind))&&t.stage===1?1:2);
 if(t.kind==='APDC'){const rows=standings(g,'NAT',{ids:t.teams,tournament:t.id,stage});knockout(g,t,[[rows[0].team,rows[1].team]],addDays(g.day,1),'결승');knockout(g,t,[[rows[2].team,rows[3].team]],addDays(g.day,1),'동메달전');}
 else if(t.kind==='WDC'){
  // Preserve the published March dates unless a restored calendar finishes a prerequisite late.
  const dayAfterRound=addDays(g.day,1);
  const schedule=(pairs:[string,string][],official:string,offsets:number[],stage:string)=>{
   const start=official>dayAfterRound?official:dayAfterRound;
   knockout(g,t,pairs,start,stage);
   g.fixtures.filter(f=>f.tournament===t.id&&f.stage===stage).forEach((f,i)=>{f.date=addDays(start,offsets[i]);if(f.date>t.end)t.end=f.date;});
  };
  if(t.stage===0){
   const q=leaders(t.groups,stage);
   schedule([[q[0][0],q[1][1]],[q[1][0],q[0][1]],[q[2][0],q[3][1]],[q[3][0],q[2][1]]],g.year+'-03-13',[0,1,1,0],'8강');
  }else if(t.stage===1){
   const w=[...fs].sort((a,b)=>a.id.localeCompare(b.id)).map(f=>f.winner!);
   schedule([[w[0],w[3]],[w[1],w[2]]],g.year+'-03-15',[0,1],'4강');
  }else schedule([[fs[0].winner!,fs[1].winner!]],g.year+'-03-17',[0],'결승');
 }
 else if(t.kind==='TOP12'){if(t.stage===0){const q=leaders(t.groups,stage);queueGroups(g,t,[[...q[0],...q[1]],[...q[2],...q[3]]],date,'2라운드');}else if(t.stage===1){const ids=[...new Set(fs.map(f=>f.group!))].map(group=>[...new Set(fs.filter(f=>f.group===group).flatMap(f=>[f.home,f.away]))]);const q=leaders(ids,stage).flat();queueGroups(g,t,[q],date,'슈퍼라운드');}else{const ids=[...new Set(fs.flatMap(f=>[f.home,f.away]))];const rows=standings(g,'NAT',{ids,tournament:t.id,stage});knockout(g,t,[[rows[0].team,rows[1].team]],date,'결승');knockout(g,t,[[rows[2].team,rows[3].team]],date,'동메달전');}}
 else{if(t.stage===0){const q=leaders(t.groups,stage).flat();queueGroups(g,t,[q],date,'슈퍼라운드',true);if(['U23','U18','U15','U12'].includes(t.kind)){const lower=t.teams.filter(id=>!q.includes(id));queueGroups(g,t,[lower],date,'순위결정전',true);}}else{const ids=[...new Set(fs.flatMap(f=>[f.home,f.away]))];const rows=standings(g,'NAT',{ids,tournament:t.id,stage:undefined}),finalDate=t.kind==='AMERICAS'&&date<t.end?t.end:date;knockout(g,t,[[rows[0].team,rows[1].team]],finalDate,'결승');knockout(g,t,[[rows[2].team,rows[3].team]],finalDate,'동메달전');}}
 t.stage++;if(date>t.end)t.end=addDays(date,3);
 }if(g.fixtures.length!==before)g.fixtures.sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));}

function formatStage(t:Tournament){return t.stage===0?'조별리그':t.format==='quarterfinal'?t.stage===1?'8강':t.stage===2?'4강':'결승':t.format==='semifinal'?t.stage===1?'4강':'결승':'결승';}
function progressFormat(g:Game,t:Tournament,fs:Fixture[],stage:string){
 const rows=standings(g,'NAT',{ids:t.teams,tournament:t.id});
 if(t.format==='qualifier'){completeTournament(g,t,rows[0].team);return;}
 const date=addDays(g.day,1),finalDate=date<t.end?t.end:date;
 if(t.format==='round-final'){knockout(g,t,[[rows[0].team,rows[1].team]],finalDate,'결승');if(rows.length>=4)knockout(g,t,[[rows[2].team,rows[3].team]],finalDate,'동메달전');}
 else if(stage==='조별리그'){
  const q=t.groups.map(ids=>standings(g,'NAT',{ids,tournament:t.id,stage}).slice(0,2).map(r=>r.team));
  if(t.format==='quarterfinal')knockout(g,t,[[q[0][0],q[1][1]],[q[1][0],q[0][1]],[q[2][0],q[3][1]],[q[3][0],q[2][1]]],date,'8강');
  else knockout(g,t,[[q[0][0],q[1][1]],[q[1][0],q[0][1]]],date,'4강');
 }else if(stage==='8강'){knockout(g,t,[[fs[0].winner!,fs[1].winner!],[fs[2].winner!,fs[3].winner!]],date,'4강');}
 else{knockout(g,t,[[fs[0].winner!,fs[1].winner!]],finalDate,'결승');knockout(g,t,fs.length>=2?[[fs[0].home===fs[0].winner?fs[0].away:fs[0].home,fs[1].home===fs[1].winner?fs[1].away:fs[1].home]]:[],finalDate,'동메달전');}
 t.stage++;if(finalDate>t.end)t.end=finalDate;
}
