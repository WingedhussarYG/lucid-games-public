import {recordFootballRetirement,formerPlayerJob} from './player-event-facts';
import type {NativeClub} from './empire-game';
import {FOOTBALL_RULES,RETIREMENT_AGE,FREE_AGENT_WEEKS,clamp,r4,seededRandom,type FreeAgent,type FootballLeague,type FootballPlayer,type FootballTeam,type FootballSeason,type FootballPolicy,type DraftPick} from './football-rules';

const FIRST=['Liam','Noah','Oliver','William','James','Lucas','Jack','Ethan','Thomas','Samuel','Alex','Ben','Henry','Leo','Daniel','Mason','Oscar','Nathan','Max','Isaac'];
const LAST=['Wilson','Thompson','Brown','Martin','Anderson','Taylor','Clark','Walker','Harris','White','Campbell','Young','Mitchell','Scott','King','Wright','Hill','Green','Baker','Adams'];
function player(league:FootballLeague,club:NativeClub,index:number,season:number,rookie=false):FootballPlayer{
 const random=seededRandom(`${club.id}:${season}:${index}:player`),isCGL=league==='CGL';
 const eligibility=isCGL?(index<22||index>=45&&index<50?'National':index===43||index===44||index===51?'Global':'American'):'Open';
 const role=isCGL?(index>=22&&index<25?'QB':index===43?'K':index===44?'P':(eligibility==='National'?['OL','WR','DB','DL','LB']:['WR','RB','DL','DB','LB'])[index%5]):['FW','MID','DEF','MID','RUCK','DEF','FW','MID'][index%8];
 const rating=r4(clamp(club.strength+(random()-.5)*(rookie?40:24)-(rookie?10:0),35,94));
 return {id:`${club.id}:p:${season}:${index}`,name:`${FIRST[Math.floor(random()*FIRST.length)]} ${LAST[Math.floor(random()*LAST.length)]}`,age:rookie?18+Math.floor(random()*5):20+Math.floor(random()*13),nationality:eligibility==='National'?'CAN':eligibility==='American'?'USA':eligibility==='Global'?['JPN','MEX','GER'][index%3]:index>=42?'IRL':'AUS',role,rating,potential:r4(clamp(rating+random()*15,40,99)),eligibility,nationalizedAmerican:eligibility==='American'&&index%5===0,list:isCGL?(index>=45?'practice':'active'):(index<38?'primary':index<42?'rookieA':'rookieB'),route:isCGL?(eligibility==='National'?'Canadian Draft':eligibility==='Global'?'Global Draft':'미국 FA·협상권'):(index<38?'National Draft':index<42?'Rookie Draft':'국제·타 종목'),salary:0,capCharge:0,asa:0,contractEnd:season+(rookie?1:Math.floor(random()*3)),injuryWeeks:0,fatigue:0,generated:true};
}
export function createFootballTeam(league:FootballLeague,club:NativeClub,season:number):FootballTeam{
 const rules=FOOTBALL_RULES[league],players=Array.from({length:league==='CGL'?52:44},(_,i)=>player(league,club,i,season));
 const floor=league==='CGL'?70000:265000,budget=Math.floor(rules.playerCap*.97),weights=players.map(p=>Math.max(1,p.rating-48)*(p.role==='QB'?2:1)),sum=weights.reduce((a,b)=>a+b,0);
 players.forEach((p,i)=>{p.salary=Math.floor(floor+(budget-players.length*floor)*weights[i]/sum);p.capCharge=p.salary;});
 return {id:club.id,players,policy:{playerBudget:rules.playerCap,departmentBudget:league==='CGL'?2400000:rules.softCap*.85,asaBudget:0,recruitment:'balanced',membershipPrice:league==='CGL'?480:420,headCoach:65,generalManager:65},members:Math.round(club.fans*(league==='CGL'?.22:.48)),seasonTicketHolders:Math.round(club.fans*(league==='CGL'?.16:.18)),memberRetention:.9,memberNew:0,memberLost:0,fatigue:0,cashFloorWeeks:0,footballDebt:0,footballDebtInterest:0,priorRank:0,draftRights:[],transactions:[],titles:0,authority:'empire'};
}
export function capSummary(t:FootballTeam,league:FootballLeague){
 const r=FOOTBALL_RULES[league],salary=t.players.reduce((n,p)=>n+p.salary,0),charge=t.players.reduce((n,p)=>n+p.capCharge,0),asa=t.players.reduce((n,p)=>n+p.asa,0);
 const departmentExcess=Math.max(0,t.policy.departmentBudget-r.softCap);
 return {salary,charge,asa,limit:r.playerCap,room:r.playerCap-charge,department:t.policy.departmentBudget,softCap:r.softCap,levy:league==='ARF'?Math.round(departmentExcess*.75):0,compliant:charge<=r.playerCap&&asa<=r.asaCap};
}
export function rosterSummary(t:FootballTeam,league:FootballLeague){
 const count=(pred:(p:FootballPlayer)=>boolean)=>t.players.filter(pred).length;
 const national=count(p=>p.eligibility==='National'),global=count(p=>p.eligibility==='Global'),primary=count(p=>p.list==='primary'),rookieA=count(p=>p.list==='rookieA'),rookieB=count(p=>p.list==='rookieB');
 return {total:t.players.length,injured:count(p=>p.injuryWeeks>0),national,global,american:count(p=>p.eligibility==='American'),primary,rookieA,rookieB,practice:count(p=>p.list==='practice'),eligible:count(p=>p.injuryWeeks===0&&p.list!=='rookieB'),compliant:league==='CGL'?national>=22&&global>=2&&t.players.filter(p=>p.list==='active').length===45:primary>=36&&primary<=38&&primary+rookieA<=42&&rookieB<=2&&t.players.length<=44};
}
export function teamPower(t:FootballTeam,league:FootballLeague,club?:NativeClub){
 const ready=t.players.filter(p=>!p.injuryWeeks&&p.list!=='rookieB');
 const average=(roles:string[])=>{const list=ready.filter(p=>roles.includes(p.role)).sort((a,b)=>b.rating-a.rating).slice(0,league==='CGL'?8:10);return list.length?list.reduce((n,p)=>n+p.rating-p.fatigue*.12,0)/list.length:30;};
 const staff=(t.policy.headCoach-65)*.07+(club?club.staff-1:0)*.7-Math.min(6,t.cashFloorWeeks*.5),training=(club?club.facilities-1:0)*.4;
 const depth=clamp(ready.length/(league==='CGL'?45:23),.5,1);
 if(league==='CGL')return {attack:(average(['QB'])*.32+average(['WR','RB','OL'])*.68+staff+training)*depth,defense:(average(['DL','LB','DB'])+staff+training)*depth,special:average(['K','P']),midfield:average(['QB']),ruck:0,depth};
 return {attack:(average(['FW'])+staff+training)*depth,defense:(average(['DEF'])+staff+training)*depth,special:average(['FW']),midfield:average(['MID']),ruck:average(['RUCK']),depth};
}
export function footballPicks(league:FootballLeague,season:number,ids:string[]):DraftPick[]{
 const kinds:DraftPick['kind'][]=league==='CGL'?['Canadian','Global']:['National','Rookie'];
 return kinds.flatMap(kind=>Array.from({length:kind==='Canadian'?8:kind==='National'?4:2},(_,r)=>ids.map(id=>({id:`${league}:${season}:${kind}:${r+1}:${id}`,league,season,round:r+1,originalClub:id,owner:id,kind}))).flat());
}
export function rosterWeek(t:FootballTeam,club?:NativeClub){
 for(const p of t.players){p.injuryWeeks=Math.max(0,p.injuryWeeks-1);p.fatigue=Math.max(0,p.fatigue-14-(club?.facilities??1));
  if(p.age<28)p.rating=r4(Math.min(p.potential,p.rating+.006*(club?.academy??1)*(t.policy.recruitment==='youth'?1.4:1)));
  else if(p.age>31)p.rating=r4(Math.max(30,p.rating-.025));
 }
 t.fatigue=Math.max(0,t.fatigue-12);
 t.policy.headCoach=r4(t.policy.headCoach+(Math.min(90,59+(club?.staff??1)*4+Math.log2(Math.max(1,t.policy.departmentBudget/1200000))*3)-t.policy.headCoach)*.035);
 t.policy.generalManager=r4(t.policy.generalManager+(Math.min(90,59+(club?.staff??1)*4+Math.log2(Math.max(1,t.policy.departmentBudget/1200000))*3)-t.policy.generalManager)*.035);
}
export function matchWear(t:FootballTeam,league:FootballLeague,key:string,club?:NativeClub){
 const random=seededRandom(key+':injury'),injuries:{playerId:string;teamId:string;weeks:number}[]=[];
 const participants=t.players.filter(p=>!p.injuryWeeks&&p.list!=='rookieB').sort((a,b)=>b.rating-a.rating).slice(0,FOOTBALL_RULES[league].matchRoster);
 for(const p of participants){p.fatigue=r4(clamp(p.fatigue+20+random()*12,0,100));if(random()<.008*(1+p.fatigue/100)/(1+(club?.facilities??1)*.08)){p.injuryWeeks=1+Math.floor(random()*5);injuries.push({playerId:p.id,teamId:t.id,weeks:p.injuryWeeks});}}
 t.fatigue=clamp(t.fatigue+24,0,100);return injuries;
}
function log(t:FootballTeam,week:number,text:string){t.transactions.unshift({week,text});t.transactions=t.transactions.slice(0,40);}
/** Take players out of the league together with every reference to them: rosters, draft rights and the free-agent list. */
export function removeFootballPlayers(season:FootballSeason,ids:Set<string>){
 if(!ids.size)return;
 for(const t of Object.values(season.teams)){t.players=t.players.filter(p=>!ids.has(p.id));t.draftRights=t.draftRights.filter(r=>!ids.has(r.playerId));}
 if(season.freeAgents)season.freeAgents=season.freeAgents.filter(f=>!ids.has(f.id));
}
/** Released players who found no club within FREE_AGENT_WEEKS leave the game: about 10% join their former club's staff, the rest retire.
 *  Only id, name, week and job stay, on the former club's retirement records. Old saves have no list, so nobody leaves at once on upgrade. */
export function reviewFreeAgents(season:FootballSeason,week:number,game:string){
 const due=(season.freeAgents||[]).filter(f=>f.since<=week-FREE_AGENT_WEEKS);if(!due.length)return;
 for(const f of due){const t=season.teams[f.team];if(!t)continue;const job=formerPlayerJob(game,f.id);recordFootballRetirement(t,week,f,job);log(t,week,`${f.name} · ${job?job+' 전환':'은퇴'} (FA ${FREE_AGENT_WEEKS}주 미계약)`);}
 removeFootballPlayers(season,new Set(due.map(f=>f.id)));
}

// Draft/FA is delegated to the GM. Rights survive even when the player cannot be signed under the cap.
export function runFootballOffseason(season:FootballSeason,catalog:NativeClub[],week:number,order:string[],game=''){
 const league=season.league,rules=FOOTBALL_RULES[league],entrySeason=season.season+(league==='ARF'?1:0),random=seededRandom(`${league}:${season.season}:offseason`);
 const reverse=[...order].reverse(),expiring=new Map<string,FootballPlayer[]>(),released:FreeAgent[]=[],gone=new Set<string>();
 for(const [rank,id] of order.entries()){
  const t=season.teams[id];t.priorRank=rank+1;const leaving:FootballPlayer[]=[];
  for(const p of t.players){if(league==='ARF'||season.season>2026)p.age++;if(p.contractEnd<entrySeason){
    // Aged players retire (about 10% join the staff); the others are released and wait FREE_AGENT_WEEKS for the free-agent review.
    if(p.age>=RETIREMENT_AGE||random()<.15){if(p.age>=RETIREMENT_AGE){const job=formerPlayerJob(game,p.id);recordFootballRetirement(t,week,p,job);log(t,week,`${p.name} · 은퇴`+(job?` · ${job} 전환`:''));}else{released.push({id:p.id,name:p.name,team:t.id,since:week});log(t,week,`${p.name} · 계약 만료·FA 전환`);}leaving.push(p);gone.add(p.id);}
    else {
     const draw=random(),assigned=t.authority==='empire'&&t.renewBy;
     const term=assigned?(assigned==='coach'?(p.rating>=70?2:1):(p.age<27&&p.potential>=75?2:1)):1+Math.floor(draw*2);
     p.contractEnd=entrySeason+term-1;
     if(assigned)log(t,week,p.name+' · '+(assigned==='coach'?'HC':'GM')+' · '+p.contractEnd);
    }
  }}
  // Vacancies are filled by like-for-like qualification/list, not by buying roster exceptions.
  expiring.set(id,leaving);const priceRatio=t.policy.membershipPrice/(league==='CGL'?480:420);t.memberLost=Math.round(t.members*clamp(.08+(rank/order.length)*.045+Math.max(0,priceRatio-1)*.13,.04,.38));
  t.memberNew=Math.round(t.members*(.04+(1-rank/order.length)*.09)*clamp(1/priceRatio,.4,1.5));t.memberRetention=r4(1-t.memberLost/Math.max(1,t.members));t.members=Math.max(500,t.members-t.memberLost+t.memberNew);
  t.seasonTicketHolders=Math.min(t.members,Math.round(t.members*(league==='CGL'?.7:.4)));
 }
 let pickNumber=0;
 for(const kind of (league==='CGL'?['Canadian','Global']:['National','Rookie']) as DraftPick['kind'][]){
  const picks=season.picks.filter(p=>p.season===season.season&&p.kind===kind&&!p.used).sort((a,b)=>a.round-b.round||reverse.indexOf(a.originalClub)-reverse.indexOf(b.originalClub));
  for(const pick of picks){
   const team=season.teams[pick.owner],club=catalog.find(c=>c.id===pick.owner)!;if(!team||!club)continue;
   const serial=++pickNumber,candidate=player(league,club,1000+serial,entrySeason,true);
   candidate.role=league==='CGL'?['OL','WR','DB','DL','LB'][serial%5]:['FW','MID','DEF','RUCK'][serial%4];
   candidate.eligibility=kind==='Canadian'?'National':kind==='Global'?'Global':league==='ARF'?'Open':'American';candidate.nationality=kind==='Canadian'?'CAN':kind==='Global'?'GER':'AUS';
   candidate.route=kind+' Draft';candidate.nationalizedAmerican=false;
   if(league==='ARF'&&kind==='National'&&serial<=20)candidate.contractEnd=season.season+3;
   if(league==='ARF'&&random()<.14){candidate.academyRight=team.id;candidate.route=serial%2?'Father–Son 우선권':'Academy 우선권';log(team,week,`${candidate.name} · ${candidate.route} 행사 (보유 지명권 사용)`);}
   pick.used=true;pick.playerId=candidate.id;team.draftRights.push({playerId:candidate.id,kind: candidate.route,season:season.season});
   const vacancies=expiring.get(team.id)!,old=vacancies.find(p=>league==='CGL'?p.eligibility===candidate.eligibility:p.list!=='rookieB');
   if(old){
    candidate.role=old.role;candidate.list=old.list;candidate.salary=Math.max(league==='CGL'?70000:265000,Math.min(old.salary,league==='CGL'?95000:320000));candidate.capCharge=candidate.salary;
    if(capSummary(team,league).charge-old.capCharge+candidate.capCharge<=Math.min(rules.playerCap,team.policy.playerBudget)){
     team.players[team.players.indexOf(old)]=candidate;vacancies.splice(vacancies.indexOf(old),1);log(team,week,`${kind} ${pick.round}R · ${candidate.name} 계약`);
    }else log(team,week,`${candidate.name} 지명권 보유 · 선수 예산 부족으로 미계약`);
   }
  }
 }
 // Free agents, global players and Category B entrants fill the remaining slots.
 for(const id of order){
  const t=season.teams[id],club=catalog.find(c=>c.id===id)!;
  for(const old of expiring.get(id)!){
   const replacement=player(league,club,2000+pickNumber++,entrySeason,true);
   Object.assign(replacement,{role:old.role,list:old.list,eligibility:old.eligibility,nationality:old.nationality,nationalizedAmerican:false,salary:old.salary,capCharge:old.capCharge,route:old.list==='rookieB'?'국제·타 종목 등록':'FA·단장 영입'});
   t.players[t.players.indexOf(old)]=replacement;log(t,week,`${replacement.name} · ${replacement.route}`);
  }
 }
 for(const id of order){
  const t=season.teams[id];
  // A consensual AI trade transfers players, not cash. Same qualifications preserve both rosters.
  const other=season.teams[order[(order.indexOf(id)+1)%order.length]];
  if(t.policy.recruitment==='contend'&&other!==t){
   const a=t.players.find(p=>p.age<=25&&p.list!=='rookieB'),b=other.players.find(p=>a&&p.role===a.role&&p.list===a.list&&p.eligibility===a.eligibility&&p.rating>a.rating&&p.age>=28);
   const pick=season.picks.find(p=>p.owner===id&&p.season===season.season+1&&!p.used&&p.round===2);
   if(a&&b&&pick&&random()<.6&&capSummary(t,league).charge-a.capCharge+b.capCharge<=t.policy.playerBudget&&capSummary(other,league).charge-b.capCharge+a.capCharge<=other.policy.playerBudget){
    t.players[t.players.indexOf(a)]=b;other.players[other.players.indexOf(b)]=a;pick.owner=other.id;
    log(t,week,`${b.name} 트레이드 영입 · ${a.name} + 차기 2R 지명권 · ${league==='ARF'?'선수 동의 완료':'단장 합의'}`);
    log(other,week,`${a.name} 및 차기 2R 지명권 확보 · ${b.name} 트레이드`);
   }
  }
  t.draftRights=t.draftRights.filter(p=>p.season>=season.season-2).slice(-50);
  const terms=league==='CGL'?'Canadian·Global 별도 드래프트 / 미국 FA':'National·Rookie 드래프트 / FA·Academy';
  log(t,week,`${season.season} 선수단 결산 · ${terms} · 캡 잔여 ${Math.floor(capSummary(t,league).room).toLocaleString()}`);
 }
 removeFootballPlayers(season,gone);season.freeAgents=[...season.freeAgents||[],...released];
 season.offseasonDone=true;
}
export function setFootballPolicy(t:FootballTeam,league:FootballLeague,input:unknown){
 if(!input||typeof input!=='object')throw Error('구단 운영 정책을 확인하세요.');
 const raw=input as FootballPolicy,rules=FOOTBALL_RULES[league];
 if(!Number.isFinite(raw.playerBudget)||raw.playerBudget<rules.playerCap*.95||raw.playerBudget>rules.playerCap||raw.playerBudget<capSummary(t,league).charge)throw Error('선수 예산은 기존 계약 이상, 선수 캡의 95~100%여야 합니다.');
 if(!Number.isFinite(raw.departmentBudget)||raw.departmentBudget<(league==='CGL'?1200000:rules.softCap*.5)||raw.departmentBudget>(league==='CGL'?5000000:rules.softCap*1.2))throw Error('경기부서 예산 범위를 확인하세요.');
 if(!Number.isFinite(raw.asaBudget)||raw.asaBudget<0||raw.asaBudget>rules.asaCap)throw Error('ASA 한도를 초과했습니다.');
 if(!Number.isFinite(raw.membershipPrice)||raw.membershipPrice<100||raw.membershipPrice>1000)throw Error('회원·시즌권 가격은 현지 통화 100~1,000입니다.');
 if(!['balanced','youth','contend'].includes(raw.recruitment))throw Error('단장 영입 방향을 선택하세요.');
 t.policy={...t.policy,playerBudget:Math.round(raw.playerBudget),departmentBudget:Math.round(raw.departmentBudget),asaBudget:Math.round(raw.asaBudget),membershipPrice:Math.round(raw.membershipPrice),recruitment:raw.recruitment};
 // Paid additional services are separate cash and ASA cap charges, never added to player ability.
 t.players.forEach((p,i)=>{p.asa=Math.floor(raw.asaBudget/t.players.length)+(i<Math.round(raw.asaBudget)%t.players.length?1:0);});
}
