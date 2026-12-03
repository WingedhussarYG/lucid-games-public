import type {NativeClub,State} from './empire-game';
import {linkedOwnership} from './enterprise';
import {FOOTBALL_RULES,footballLeague,footballCalendar,footballDivision,seededRandom,clamp,r4,type FootballState,type FootballLeague,type FootballSeason,type FootballMatch,type FootballScore,type FootballStanding,type ScoreEvent,type ScoreKind} from './football-rules';
import {createFootballTeam,teamPower,rosterWeek,matchWear,footballPicks,runFootballOffseason,reviewFreeAgents} from './football-roster';

function roundRobin(ids:string[]){
 const rotation=[...ids];if(rotation.length%2)rotation.push('');const rounds:{home:string;away:string}[][]=[];
 for(let r=0;r<rotation.length-1;r++){
  const games:{home:string;away:string}[]=[];
  for(let i=0;i<rotation.length/2;i++){let a=rotation[i],b=rotation[rotation.length-1-i];if((r+i)%2)[a,b]=[b,a];if(a&&b)games.push({home:a,away:b});}
  rounds.push(games);rotation.splice(1,0,rotation.pop()!);
 }
 return rounds;
}
function balancedHomes(fixtures:FootballMatch[],ids:string[]){
 // Orient an Euler tour after adding a dummy edge at each odd-degree club.
 const edges=fixtures.map((m,i)=>({a:m.home,b:m.away,index:i}));
 for(const id of ids)if(edges.filter(e=>e.a===id||e.b===id).length%2)edges.push({a:id,b:'__bye',index:-1});
 const adj=new Map<string,number[]>();edges.forEach((e,i)=>{for(const id of [e.a,e.b]){if(!adj.has(id))adj.set(id,[]);adj.get(id)!.push(i);}});
 const used=new Set<number>();
 function walk(start:string){const stack=[start];while(stack.length){const a=stack.at(-1)!,list=adj.get(a)!;while(list.length&&used.has(list.at(-1)!))list.pop();if(!list.length){stack.pop();continue;}const ei=list.pop()!,e=edges[ei],b=e.a===a?e.b:e.a;used.add(ei);if(e.index>=0){fixtures[e.index].home=a;fixtures[e.index].away=b;}stack.push(b);}}
 for(const id of ids)walk(id);
}
export function createFootballFixtures(league:FootballLeague,season:number,ids:string[]):FootballMatch[]{
 const rules=FOOTBALL_RULES[league],base=roundRobin(ids),rounds=base.map(r=>r.map(x=>({...x})));
 if(league==='CGL'){
  rounds.push(...base.map(r=>r.map(m=>({home:m.away,away:m.home}))));
  // Nine extra cycle games: every club has one additional home and away game.
  for(let slot=0;slot<3;slot++)rounds.push(ids.flatMap((id,i)=>i%3===slot?[{home:id,away:ids[(i+1)%ids.length]}]:[]));
 }else{
  rounds.push(...base.slice(0,6).map(r=>r.map(m=>({home:m.away,away:m.home}))));
  // Partial Opening Round and staggered return fixtures give each club two bye weeks.
  rounds.push(rounds[0].splice(4));rounds.push(rounds[1].splice(5));
 }
 const fixtures=rounds.flatMap((games,r)=>games.map((m,i)=>({...m,id:`${league}:${season}:R${r}:${i}`,week:rules.startWeek+r,round:league==='ARF'?(r===0?'Opening Round':`Round ${r}`):`Week ${r+1}`,phase:'regular' as const})));
 if(league==='ARF')balancedHomes(fixtures,ids);
 return fixtures;
}
export function createFootballSeason(league:FootballLeague,season:number,catalog:NativeClub[]):FootballSeason{
 const clubs=catalog.filter(c=>footballLeague(c)===league),ids=clubs.map(c=>c.id);
 return {league,season,rulesVersion:FOOTBALL_RULES[league].version,lastWeek:0,teams:Object.fromEntries(clubs.map(c=>[c.id,createFootballTeam(league,c,season)])),fixtures:createFootballFixtures(league,season,ids),picks:[...footballPicks(league,season,ids),...footballPicks(league,season+1,ids)],history:[]};
}
const POINTS:Record<ScoreKind,number>={TD:6,FG:3,S:2,R:1,C1:1,C2:2,G:6,B:1,MISS:0,TURNOVER:0};
export function scoreEvents(events:ScoreEvent[],side:0|1):FootballScore{
 const quarters=[0,0,0,0];let goals=0,behinds=0;
 for(const [quarter,team,kind] of events){if(team!==side)continue;quarters[quarter-1]=(quarters[quarter-1]??0)+POINTS[kind];if(kind==='G')goals++;if(kind==='B')behinds++;}
 return {points:quarters.reduce((a,b)=>a+b,0),goals,behinds,quarters};
}
export function footballScoreLabel(m:FootballMatch,league:FootballLeague,clubId?:string){
 if(!m.result)return '경기 예정';const home=scoreSide(m.result.home,league),away=scoreSide(m.result.away,league);
 return (clubId===m.away?`${away} – ${home}`:`${home} – ${away}`)+(m.result.overtime?` · 연장 ${m.result.overtime}`:'');
}
export const scoreSide=(s:FootballScore,league:FootballLeague)=>league==='ARF'?`${s.goals}.${s.behinds} (${s.points})`:String(s.points);
export function footballCapacity(club:NativeClub){return Math.round(clamp(club.fans*.42,footballLeague(club)==='CGL'?18000:22000,footballLeague(club)==='CGL'?54000:100000)*(1+(club.facilities-1)*.04));}
export function playFootballMatch(season:FootballSeason,match:FootballMatch,clubs:NativeClub[]){
 if(match.result)return;
 const {league}=season,home=season.teams[match.home],away=season.teams[match.away];
 if(home.authority!=='empire'||away.authority!=='empire')return;
 const hc=clubs.find(c=>c.id===home.id)!,ac=clubs.find(c=>c.id===away.id)!,powers=[teamPower(home,league,hc),teamPower(away,league,ac)],random=seededRandom(match.id+':match'),events:ScoreEvent[]=[];
 const weather=random(),edge=match.neutral?0:2.2;
 const add=(q:number,side:0|1,kind:ScoreKind)=>events.push([q,side,kind]);
 function cglDrive(q:number,side:0|1,ot=false){
  const us=powers[side],them=powers[1-side],adv=(us.attack-them.defense+(side===0?edge:-edge))*.003,roll=random();
  if(roll<clamp((ot?.36:.18)+adv,.06,.58)){add(q,side,'TD');if(ot){if(random()<.48+adv)add(q,side,'C2');}else if(random()<.96)add(q,side,'C1');}
  else if(roll<clamp((ot?.61:.34)+adv,.15,.8)){if(random()<clamp(.8+(us.special-65)*.005-weather*.07,.45,.95))add(q,side,'FG');else if(!ot&&random()<.22)add(q,side,'R');else add(q,side,'MISS');}
  else if(!ot&&roll>.985)add(q,(1-side) as 0|1,'S');
  else if(!ot&&roll>.955)add(q,side,'R'); // Dead in the end zone; never a kick straight out of bounds.
  else add(q,side,roll>.8?'TURNOVER':'MISS');
 }
 function arfQuarter(q:number,side:0|1,short=false){
  const us=powers[side],them=powers[1-side],control=(us.midfield-them.midfield)*.06+(us.ruck-them.ruck)*.025,attack=(us.attack-them.defense)*.065+(side===0?edge:-edge)*.12;
  const shots=Math.max(1,Math.round((short?2:8)+control+attack+(random()-.5)*(short?2:6)));
  for(let i=0;i<shots;i++){const accuracy=clamp(.48+(us.special-65)*.003-weather*.04,.28,.7),roll=random();add(q,side,roll<accuracy?'G':roll<.88?'B':'MISS');}
 }
 for(let q=1;q<=4;q++)for(const side of [0,1] as const){if(league==='CGL'){const drives=3+(random()<.5?1:0);for(let d=0;d<drives;d++)cglDrive(q,side);}else arfQuarter(q,side);}
 const tied=()=>scoreEvents(events,0).points===scoreEvents(events,1).points;
 let overtime=0;
 if(tied()&&(league==='CGL'||match.phase==='playoff')){
  do{overtime++;const q=4+overtime;
   if(league==='CGL'&&(overtime<=2||match.phase==='playoff')){cglDrive(q,0,true);cglDrive(q,1,true);}
   else if(league==='CGL'){for(const side of [0,1] as const)if(random()<.48)add(q,side,'C2');}
   else{for(let half=0;half<2;half++){arfQuarter(q,0,true);arfQuarter(q,1,true);}}
  }while(tied());
 }
 const hs=scoreEvents(events,0),as=scoreEvents(events,1),winner=hs.points===as.points?null:hs.points>as.points?home.id:away.id;
 const demand=clamp(.63+(hc.strength+ac.strength-130)/180+(match.phase==='playoff'?.22:0)-Math.max(0,hc.ticket-50)/230,.25,1);
 const attendance=Math.round(footballCapacity(hc)*demand*(.8+.2*(hc.brand?.awareness??100)/100));
 match.result={home:hs,away:as,events,overtime,winner,attendance,injuries:[...matchWear(home,league,match.id+':home',hc),...matchWear(away,league,match.id+':away',ac)],authority:'empire'};
}
function rows(season:FootballSeason){
 const table=Object.keys(season.teams).map(id=>({id,played:0,wins:0,draws:0,losses:0,for:0,against:0,points:0,percentage:0}));
 for(const m of season.fixtures){if(m.phase!=='regular'||!m.result)continue;for(const id of [m.home,m.away]){const r=table.find(r=>r.id===id)!,home=id===m.home,scored=(home?m.result.home:m.result.away).points,conceded=(home?m.result.away:m.result.home).points;r.played++;r.for+=scored;r.against+=conceded;if(scored>conceded)r.wins++;else if(scored===conceded)r.draws++;else r.losses++;}}
 return table.map(r=>({...r,points:r.wins*(season.league==='CGL'?2:4)+r.draws*(season.league==='CGL'?1:2),percentage:r.against?r.for/r.against*100:r.for?10000:0}));
}
function subsetStats(season:FootballSeason,id:string,others:string[]){
 let played=0,wins=0,forPoints=0,against=0;
 for(const m of season.fixtures){if(m.phase!=='regular'||!m.result||m.home!==id&&m.away!==id)continue;const opp=m.home===id?m.away:m.home;if(!others.includes(opp))continue;played++;if(m.result.winner===id)wins++;forPoints+=(m.home===id?m.result.home:m.result.away).points;against+=(m.home===id?m.result.away:m.result.home).points;}
 return [played?wins/played:0,forPoints-against,against?forPoints/against:forPoints?10000:0];
}
export function footballStandings(season:FootballSeason):FootballStanding[]{
 const table=rows(season);
 if(season.league==='ARF')return table.sort((a,b)=>b.points-a.points||b.percentage-a.percentage||b.for-a.for||a.id.localeCompare(b.id));
 function resolve(group:FootballStanding[],step=0):FootballStanding[]{
  if(group.length<2)return group;
  if(step>=10)return group.sort((a,b)=>seededRandom(`${season.season}:coin:${a.id}`)()-seededRandom(`${season.season}:coin:${b.id}`)());
  const values=group.map(r=>{const tied=subsetStats(season,r.id,group.map(x=>x.id)),division=subsetStats(season,r.id,table.filter(x=>footballDivision(x.id)===footballDivision(r.id)).map(x=>x.id));return {r,value:[r.wins,...tied,...division,r.for-r.against,r.percentage,0][step]};});
  values.sort((a,b)=>b.value-a.value);const partitions:typeof values[]=[];
  for(const v of values){if(!partitions.length||partitions.at(-1)![0].value!==v.value)partitions.push([]);partitions.at(-1)!.push(v);}
  return partitions.flatMap(p=>resolve(p.map(x=>x.r),p.length===2&&group.length>2?0:step+1));
 }
 const groups=new Map<number,FootballStanding[]>();for(const r of table){if(!groups.has(r.points))groups.set(r.points,[]);groups.get(r.points)!.push(r);}return [...groups.entries()].sort((a,b)=>b[0]-a[0]).flatMap(([,g])=>resolve(g));
}
export function footballPlayoffSeeds(season:FootballSeason){
 const table=footballStandings(season);if(season.league==='ARF')return table.slice(0,10).map(r=>r.id);
 const east=table.filter(r=>footballDivision(r.id)==='동부'),west=table.filter(r=>footballDivision(r.id)==='서부'),e=east.slice(0,3),w=west.slice(0,3);
 if(west[3]&&west[3].points>east[2].points)e[2]=west[3];else if(east[3]&&east[3].points>west[2].points)w[2]=east[3];
 return [...e,...w].map(r=>r.id);
}
export function scheduleFootballPlayoffs(season:FootballSeason,week:number){
 const rules=FOOTBALL_RULES[season.league];if(week<rules.startWeek+rules.rounds||season.fixtures.some(m=>m.phase==='regular'&&!m.result))return;
 const seeds=season.playoffSeeds??=footballPlayoffSeeds(season),prefix=`${season.league}:${season.season}:`;
 const game=(key:string,round:string,w:number,home:string|undefined,away:string|undefined,neutral=false)=>{if(home&&away&&!season.fixtures.some(m=>m.id===prefix+key))season.fixtures.push({id:prefix+key,week:w,round,home,away,phase:'playoff',neutral});};
 const winner=(key:string)=>season.fixtures.find(m=>m.id===prefix+key)?.result?.winner||undefined;
 const loser=(key:string)=>{const m=season.fixtures.find(m=>m.id===prefix+key);return m?.result?.winner?m.result.winner===m.home?m.away:m.home:undefined;};
 if(season.league==='CGL'){
  game('ES','동부 준결승',44,seeds[1],seeds[2]);game('WS','서부 준결승',44,seeds[4],seeds[5]);
  game('EF','동부 결승',45,seeds[0],winner('ES'));game('WF','서부 결승',45,seeds[3],winner('WS'));
  game('FINAL','Grey Cup',46,winner('EF'),winner('WF'),true);
 }else{
  game('WC1','와일드카드 7–10',35,seeds[6],seeds[9]);game('WC2','와일드카드 8–9',35,seeds[7],seeds[8]);
  game('QF1','퀄리파잉 파이널 1–4',36,seeds[0],seeds[3]);game('QF2','퀄리파잉 파이널 2–3',36,seeds[1],seeds[2]);
  const wc=[winner('WC1'),winner('WC2')].filter((x):x is string=>!!x).sort((a,b)=>seeds.indexOf(a)-seeds.indexOf(b));
  if(wc.length===2){game('EF1','엘리미네이션 파이널',36,seeds[4],wc[1]);game('EF2','엘리미네이션 파이널',36,seeds[5],wc[0]);}
  game('SF1','세미 파이널',37,loser('QF1'),winner('EF1'));game('SF2','세미 파이널',37,loser('QF2'),winner('EF2'));
  game('PF1','프리리미너리 파이널',38,winner('QF1'),winner('SF2'));game('PF2','프리리미너리 파이널',38,winner('QF2'),winner('SF1'));
  game('FINAL','Grand Final',39,winner('PF1'),winner('PF2'),true);
 }
 const champion=winner('FINAL');if(champion&&!season.champion){season.champion=champion;season.teams[champion].titles++;}
}
export function footballDraftOrder(season:FootballSeason){
 const ranking=footballStandings(season).map(r=>r.id);
 const lastStage=(id:string)=>Math.max(0,...season.fixtures.filter(m=>m.phase==='playoff'&&m.result&&(m.home===id||m.away===id)).map(m=>m.week));
 return [...ranking].sort((a,b)=>Number(b===season.champion)-Number(a===season.champion)||lastStage(b)-lastStage(a)||ranking.indexOf(a)-ranking.indexOf(b));
}
function advanceSeasonWeek(season:FootballSeason,week:number,s:State,catalog:NativeClub[]){
 const clubs=catalog.map(c=>s.clubs.find(owned=>owned.id===c.id)??c);
 for(const team of Object.values(season.teams)){
  const club=clubs.find(c=>c.id===team.id)!;team.authority=linkedOwnership(s,club)?'linked-manager':'empire';if(team.authority==='empire')rosterWeek(team,club);
 }
 reviewFreeAgents(season,(season.season-2026)*52+week,s.runId||'');
 scheduleFootballPlayoffs(season,week);
 for(const match of season.fixtures.filter(m=>m.week===week))playFootballMatch(season,match,clubs);
 scheduleFootballPlayoffs(season,week);
 const draftWeek=season.league==='CGL'?18:45;
 if(week===draftWeek&&!season.offseasonDone&&!Object.values(season.teams).some(t=>t.authority==='linked-manager'))runFootballOffseason(season,clubs,(season.season-2026)*52+week,season.league==='CGL'?(season.history.at(-1)?.draftOrder??Object.keys(season.teams).sort((a,b)=>(clubs.find(c=>c.id===b)?.strength??0)-(clubs.find(c=>c.id===a)?.strength??0))):footballDraftOrder(season),s.runId||'');
 season.lastWeek=week;
}
// Old saves: history kept a full final table per season that nothing reads (only the latest draftOrder is used), and floats had ~16 digits.
function compactFootball(f:FootballState){
 for(const season of Object.values(f.leagues)){
  if(!season)continue;
  season.history=season.history.map((h,i,all)=>i===all.length-1&&h.draftOrder?{season:h.season,champion:h.champion,draftOrder:h.draftOrder}:{season:h.season,champion:h.champion});
  for(const t of Object.values(season.teams)){t.memberRetention=r4(t.memberRetention);t.policy.headCoach=r4(t.policy.headCoach);t.policy.generalManager=r4(t.policy.generalManager);for(const p of t.players){p.rating=r4(p.rating);p.potential=r4(p.potential);p.fatigue=r4(p.fatigue);}}
 }
}
export function ensureFootball(s:State,catalog:NativeClub[]){
 const needed=new Set(s.clubs.map(footballLeague).filter((x):x is FootballLeague=>!!x));if(!needed.size&&!s.football)return;
 s.football??={version:1,leagues:{}};compactFootball(s.football);const calendar=footballCalendar(s.week);
 for(const league of needed){
  let season=s.football.leagues[league];
  if(!season){season=createFootballSeason(league,calendar.season,catalog);s.football.leagues[league]=season;for(let w=1;w<=calendar.week;w++)advanceSeasonWeek(season,w,s,catalog);}
 }
}
export function advanceFootball(s:State,catalog:NativeClub[]){
 ensureFootball(s,catalog);if(!s.football)return;const calendar=footballCalendar(s.week);
 for(const league of ['CGL','ARF'] as const){
  let season=s.football.leagues[league];if(!season)continue;
  if(season.season<calendar.season){
   const old=season,next=createFootballSeason(league,calendar.season,catalog);
   next.teams=old.teams;next.freeAgents=old.freeAgents;next.history=old.champion?[...old.history.map(({season,champion})=>({season,champion})),{season:old.season,champion:old.champion,draftOrder:footballDraftOrder(old)}].slice(-20):old.history;
   next.picks=[...old.picks.filter(p=>p.season>=calendar.season),...footballPicks(league,calendar.season+1,Object.keys(next.teams))];
   // Contract and draft identities survive the season rollover; match IDs never repeat.
   s.football.leagues[league]=season=next;
  }
  for(let w=season.lastWeek+1;w<=calendar.week;w++)advanceSeasonWeek(season,w,s,catalog);
 }
}
export function footballClubContext(s:State,c:NativeClub){
 const league=footballLeague(c),season=league?s.football?.leagues[league]:undefined,team=season?.teams[c.id];
 return league&&season&&team?{league,season,team}:undefined;
}
