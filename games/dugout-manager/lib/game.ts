import {recordCash} from './accounting';
import {paySponsors} from './support-ledger';
import {mirrorHealth} from './health-adapter';
import {squadTeamId,ensureSquadTeam,type NationalSquad} from './national-squads';
import contractRosters from './data/contract-rosters.json';
import {ensureContracts,processContractDay,canRegister,contractOf} from './contracts';
import {ensureRedistribution,processRedistributionDay,pendingRedistribution} from './redistribution';
import {migrateCareerRatings} from './player-career';
import {ownerBudgetMultiplier} from './owner-profile';
import {migratePeople,officeDay,ensureGameOffice,officePort} from './office-adapter';
import {officeEntry} from './club-office';
import {supportContext} from './parent-support';
import {seasonDividend} from './parent-dividend';
import {EDITION as SUPPORT_EDITION} from './support-edition';
import {SUPPORT_GAME} from './support-ledger';
import {foundClub} from './club-founding';
import type {TeamDesign} from './team-design';
import type {Game,Database,Player,Team,Position,Fixture,LeagueId,Stats} from './baseball-types';
export type * from './baseball-types';
import {RULES,ZERO,DEFAULT_STRATEGY,random,clamp,isPitcher,overall,addDays,NATIONS,WEALTH,OWNER_STYLES} from './rules';
import {seedTeams} from './teams';
import {autoLineup,repairLineup,roster,maintainAIRoster,registrationIssues,refreshContractRoster,carryPlan} from './roster';
import {makeSchedule,progressPlayoffs,standings} from './schedule';
import {seedTournaments,progressNationals,prepareNationalTeam,awaitingNationalRound} from './national';
import {advancePlayerDay,recordAppearance,selectionScore} from './training';
import {createMatch,finishMatch,commitResult} from './match';
import {initializeWorld,recordFixture,world} from './world';
import {ensureDrafts,processDraftDay,pendingDraft,rolloverPlayers} from './draft';
import {accruePayroll,settleTax,monthlyOperations} from './finances';
import {processFreeAgentOffers} from './fa-offers';
import {ensureAffiliations,affiliateMonthly} from './affiliates';
import {processAIMarket} from './ai-market';
import {reviewFreeAgents} from './retirements';
import {processTalks} from './trade-talks';
import {promiseDay} from './role-promises';
import {aiRenewals} from './ai-plans';

export type Setup={nationalSquad?:NationalSquad;founding?:TeamDesign;manager:string;title:string;teamId:string;mode:'manager'|'owner';sandbox:boolean;job:'club'|'national'|'both';nation:string;wealth:number;ownerStyle:string};
import {generatePlayer,positions} from './generation';
export {generatePlayer} from './generation';
export function activateRoster(g:Game,t:Team){
 if(g.contracts&&t.league!=='NAT'){refreshContractRoster(g,t);return;}
 const all=g.players.filter(p=>p.team===t.id);for(const p of all){if(p.level==='active'||p.level==='IL')p.level=t.league==='GLB'?'AAA':'reserve';if(!p.contract)p.forty=false;}
 const healthy=all.filter(p=>canRegister(p)&&!((t.league==='JDL'||t.league==='KDL')&&!p.contract&&((contractRosters as Record<string,{kind:string}>)[p.id]?.kind==='development'||p.number>=100))&&p.injuryUntil<=g.day);const chosen=autoLineup(healthy);const priorities=[...healthy.filter(p=>p.contract?.rule5&&!p.contract.rule5.complete).map(p=>p.id),...chosen.order,...healthy.filter(isPitcher).sort((a,b)=>overall(b)-overall(a)).slice(0,t.league==='GLB'?13:14).map(p=>p.id),...healthy.sort((a,b)=>overall(b)-overall(a)).map(p=>p.id)];
 for(const id of new Set(priorities)){const p=all.find(p=>p.id===id);if(!p)continue;const old=p.level,oldForty=p.forty;p.level='active';if(t.league==='GLB')p.forty=true;if(registrationIssues(g,t.id).length){p.level=old;p.forty=oldForty;}}
 if(t.league==='GLB'&&!g.contracts)for(const p of all.filter(p=>!p.forty).sort((a,b)=>overall(b)-overall(a)).slice(0,40-all.filter(p=>p.forty).length))p.forty=true;t.lineup=autoLineup(all.filter(p=>p.level==='active'),t.lineup.strategy);
}
export function createGame(db:Database,setup:Setup,seed=Date.now()>>>0):Game{
 const source=seedTeams(db);if(!source.some(t=>t.id===setup.teamId))throw Error('구단을 선택하세요.');if(!setup.manager.trim())throw Error('감독 이름을 입력하세요.');if(!NATIONS[setup.nation])throw Error('국가대표팀을 선택하세요.');
 const teams:Team[]=source.map(t=>({...t,training:'recovery',lineup:{order:[],positions:[],rotation:[],strategy:DEFAULT_STRATEGY()},facilities:{training:2,medical:2,scouting:2,stadium:2},staff:{manager:65,coach:60,scout:60}}));for(const [code,name]of Object.entries(NATIONS))teams.push({id:'NAT_'+code,name:name+' 국가대표',short:name,league:'NAT',nation:code,division:'국가대표',color:['KOR','JPN','USA'].includes(code)?'#ca6655':'#679cc0',stadium:'국제대회 구장',budget:0,strength:['KOR','JPN','USA','DOM','VEN','TPE'].includes(code)?73:60,manager:'대표팀 감독',training:'recovery',lineup:{order:[],positions:[],rotation:[],strategy:DEFAULT_STRATEGY()},facilities:{training:2,medical:2,scouting:2,stadium:2},staff:{manager:65,coach:60,scout:60}});
 const g:Game={schemaVersion:1,scheduleFocus:'both',title:setup.title.trim()||'나의 야구 일지',manager:setup.manager.trim(),teamId:setup.teamId,year:2026,day:'2026-03-01',round:0,updated:new Date().toISOString(),seed,players:[],teams,leagues:RULES,fixtures:[],playoffs:[],tournaments:[],career:{mode:setup.mode,sandbox:setup.sandbox,clubJob:setup.job==='national'?null:setup.teamId,nationalJob:setup.job==='club'?null:squadTeamId(setup.nation,setup.nationalSquad),ownerStyle:setup.ownerStyle,wealth:setup.wealth,reputation:60,history:[],investedYear:0},match:null,checkpoint:null,postings:[],trophies:[],history:[],news:[],offers:[]};
 for(const t of teams){const real=db.players.filter(p=>p.team===t.id);const unique=[...new Map(real.map(p=>[p.id,p])).values()];unique.forEach((p,i)=>g.players.push(generatePlayer(g,t,i,2026,false,p)));const count=t.league==='NAT'?36:Math.max(0,40-unique.length);for(let i=0;i<count;i++)g.players.push(generatePlayer(g,t,i+unique.length,2026,t.league!=='NAT'&&i+unique.length>=29));
  // An official snapshot may lack a position. Academy players make each squad playable.
  if(t.league!=='NAT'){let n=100;for(const pos of positions.slice(0,23)){const need=pos==='SP'?5:pos==='RP'?7:pos==='C'?2:1;if(g.players.filter(p=>p.team===t.id&&p.pos===pos).length<need)g.players.push(generatePlayer(g,t,n++,2026,true,{pos}));}activateRoster(g,t);}}
 for(const t of teams.filter(t=>t.league==='NAT'))t.lineup=autoLineup(g.players.filter(p=>p.nation===t.nation));
 if(setup.job!=='club')ensureSquadTeam(g,setup.nation,setup.nationalSquad||'SENIOR');
 for(const [role,team]of [['club',g.career.clubJob],['national',g.career.nationalJob]] as const)if(team){g.career.history.push({team,role,name:g.manager,from:g.day,to:null,w:0,l:0,t:0});if(role==='club')g.teams.find(t=>t.id===team)!.manager=g.manager;}
 if(setup.mode==='owner'){const team=teams.find(t=>t.id===setup.teamId)!;team.budget*=ownerBudgetMultiplier(setup.wealth);team.manager='이도윤';const record=g.career.history.find(r=>r.role==='club'&&r.to===null);if(record)record.name=team.manager;}
 g.fixtures=makeSchedule(teams,2026,(db as Database&{schedule?:{date:string;home:string;away:string}[]}).schedule);seedTournaments(g);g.fixtures.sort((a,b)=>a.date.localeCompare(b.date));initializeWorld(g);migratePeople(g);migrateCareerRatings(g);ensureContracts(g);ensureRedistribution(g);ensureDrafts(g);ensureAffiliations(g);processAIMarket(g);if(g.career.nationalJob)prepareNationalTeam(g,g.career.nationalJob);refreshOffers(g);g.news=[{date:g.day,text:`${g.manager}의 ${setup.mode==='owner'?'구단주':'감독'} 커리어가 시작되었습니다.`}];if(setup.founding)foundClub(g,setup.founding);appointBoard(g);return g;
}
export function userFixture(g:Game,f:Fixture){return [f.home,f.away].some(id=>id===g.career.clubJob||id===g.career.nationalJob);}
export function focusedFixture(g:Game,f:Fixture,focus=g.scheduleFocus||'both'){
 const role=focus==='club'?g.career.clubJob:focus==='national'?g.career.nationalJob:null;
 return role?f.home===role||f.away===role:userFixture(g,f);
}
export function nextFixture(g:Game,focus=g.scheduleFocus||'both'){
 return g.fixtures.filter(f=>!f.done&&focusedFixture(g,f,focus)).sort((a,b)=>a.date.localeCompare(b.date)||Number(b.league==='NAT')-Number(a.league==='NAT')||a.id.localeCompare(b.id))[0];
}
export function awaitingPostseason(g:Game,next=nextFixture(g)){
 const club=g.career.clubJob;
 if(g.match||!club||g.scheduleFocus==='national')return false;
 if(g.fixtures.some(f=>!f.done&&[f.home,f.away].includes(club)))return false;
 if(next&&next.date<=g.day)return false;
 const league=g.teams.find(t=>t.id===club)?.league,p=g.playoffs.find(p=>p.league===league);
 if(!p)return g.fixtures.some(f=>f.league===league&&f.stage==='정규시즌'&&f.done&&(f.home===club||f.away===club));
 if(p.champion)return false;
 const places={GLB:6,KDL:5,JDL:3,TDL:3}[p.league];
 if(!p.seeds.some(seed=>seed.slice(0,places).includes(club)))return false;
 // A bye or an early series win can leave no fixture until the other series finish.
 const last=[...p.series].reverse().find(s=>s.home===club||s.away===club);
 return !last||!last.winner||last.winner===club;
}
export function pendingMatchup(g:Game,next=nextFixture(g)):'club'|'national'|undefined{
 if(g.match||next&&next.date<=g.day)return;
 if(awaitingPostseason(g,next))return 'club';
 if(g.career.nationalJob&&g.scheduleFocus!=='club'&&awaitingNationalRound(g,g.career.nationalJob))return 'national';
}
export function setScheduleFocus(g:Game,focus:Game['scheduleFocus']){
 if(g.match)throw Error('경기를 확정한 후 지휘 일정을 변경하세요.');
 if(!['both','club','national'].includes(focus))throw Error('직접 지휘할 일정을 선택하세요.');
 if(focus==='club'&&!g.career.clubJob||focus==='national'&&!g.career.nationalJob)throw Error('해당 감독직이 없습니다.');
 g.scheduleFocus=focus;return g;
}
function poisson(g:Game,lambda:number){let k=0,p=1;const l=Math.exp(-lambda);do{k++;p*=random(g);}while(p>l);return k-1;}
// Every professional game runs on the match engine, so a club's runs always equal its players' box-score lines (BB-01).
// engineStats.fallbacks counts the games that could not be staged and were settled as a bare score instead.
import {appointBoard,settleBoard,closeBoardSeason,boardBarred} from './board-trust';
export const engineStats={fallbacks:0};
function quickResult(g:Game,f:Fixture){if(f.done)return;try{const m=createMatch(g,f,0);finishMatch(g,m);commitResult(g,m,true);return;}catch{engineStats.fallbacks++;}for(const id of [f.home,f.away]){maintainAIRoster(g,id);repairLineup(g,id);}const h=g.teams.find(t=>t.id===f.home)!,a=g.teams.find(t=>t.id===f.away)!;const strength=(id:string)=>{const ps=roster(g,id);return ps.length?ps.reduce((s,p)=>s+selectionScore(p),0)/ps.length:60;};const diff=strength(h.id)-strength(a.id);let hs=poisson(g,clamp(4.3+diff*.045,1.5,7.5)),as=poisson(g,clamp(4.05-diff*.045,1.5,7.5));if(hs===as&&(f.league==='GLB'||f.league==='NAT'||random(g)<.84)){if(random(g)<.52)hs++;else as++;}f.done=true;f.score=[hs,as];f.winner=hs===as?undefined:hs>as?h.id:a.id;
 recordFixture(g,f);
}
export function refreshOffers(g:Game){const club=g.teams.filter(t=>t.league!=='NAT'&&t.id!==g.career.clubJob&&!boardBarred(g,t.id));const nationals=g.teams.filter(t=>t.league==='NAT'&&t.id!==g.career.nationalJob);g.offers=[...club.sort(()=>0).filter((_,i)=>i%6===Math.floor(random(g)*6)).slice(0,8).map(t=>({id:`club_${t.id}_${g.day}`,team:t.id,role:'club' as const,expires:addDays(g.day,30)})),...nationals.filter((_,i)=>i%4===0).map(t=>({id:`national_${t.id}_${g.day}`,team:t.id,role:'national' as const,expires:addDays(g.day,30)}))];}
function coachResult(g:Game,f:Fixture){
 const owned=[f.home,f.away].filter(id=>id===g.career.clubJob||id===g.career.nationalJob);
 const saved=owned.map(id=>({team:g.teams.find(t=>t.id===id)!,lineup:structuredClone(g.teams.find(t=>t.id===id)!.lineup)}));
 for(const {team,lineup} of saved){const ps=roster(g,team.id);team.lineup=carryPlan(lineup,autoLineup(ps,team.lineup.strategy),new Set(ps.map(p=>p.id)));}
 const m=createMatch(g,f,undefined,true);finishMatch(g,m);commitResult(g,m);
 // The assistant's game still uses up the manager's rotation turn.
 for(const {team,lineup} of saved){const used=team.lineup;team.lineup=lineup;if(used.nextStarter)team.lineup.nextStarter=used.nextStarter;if(used.starterNote)team.lineup.starterNote=used.starterNote;}
 f.managedBy='assistant';
 g.news.unshift({date:f.date,text:`${owned.map(id=>g.teams.find(t=>t.id===id)!.short).join(' · ')} 수석코치 대행 · ${g.teams.find(t=>t.id===f.away)!.short} ${f.score![1]} : ${f.score![0]} ${g.teams.find(t=>t.id===f.home)!.short}`});
}
export function afterResult(g:Game,attended?:Fixture){
 if(g.match)return;
 progressNationals(g);
 const focus=g.scheduleFocus||'both';const focusJob=focus==='club'?g.career.clubJob:focus==='national'?g.career.nationalJob:null;
 const pending=g.fixtures.filter(f=>!f.done&&f.date<=g.day).sort((a,b)=>a.date.localeCompare(b.date)||Number(b.league==='NAT')-Number(a.league==='NAT'));
 for(const f of pending){
  const own=userFixture(g,f);
  const opposite=!!attended&&f.date===attended.date&&(f.league==='NAT')!==(attended.league==='NAT');
  if(own&&(f.date<g.day||opposite||!!focusJob&&![f.home,f.away].includes(focusJob)))coachResult(g,f);
  else if(!own){if(f.league==='NAT'){const m=createMatch(g,f);finishMatch(g,m);commitResult(g,m);}else quickResult(g,f);}
 }
 progressNationals(g);progressPlayoffs(g);settleBoard(g);g.news=g.news.slice(0,80);
}
export function nextDay(g:Game){initializeWorld(g);migrateCareerRatings(g);processContractDay(g);processRedistributionDay(g);if(pendingRedistribution(g))throw Error('이적 시장의 재분배 드래프트에서 지명하거나 위임하세요.');processDraftDay(g);if(pendingDraft(g))throw Error('신인 드래프트에서 지명을 완료하거나 스카우트에게 위임하세요.');if(g.match)throw Error('진행 중인 경기 결과부터 확정하세요.');const own=nextFixture(g);if(own&&own.date<=g.day)throw Error('오늘 배정된 경기를 먼저 진행하세요.');afterResult(g);accruePayroll(g);advancePlayerDay(g,g.day);g.day=addDays(g.day,1);processFreeAgentOffers(g);processTalks(g);promiseDay(g);for(const p of g.players)mirrorHealth(g,p);progressNationals(g);/* DV-02: growth is the weekly development (player-development.ts) */
 if(g.day.endsWith('-01')){refreshOffers(g);monthlyOperations(g);affiliateMonthly(g);}
 processContractDay(g);processRedistributionDay(g);processAIMarket(g);processDraftDay(g);if(g.day===`${g.year}-12-01`)settleTax(g);
 for(const p of g.postings)if(p.status==='open'&&p.expires<g.day){p.status='expired';g.news.unshift({date:g.day,text:'포스팅 협상 기간이 종료되어 원소속팀에 잔류합니다.'});}reviewFreeAgents(g);officeDay(g);settleBoard(g);return g;}
export function advanceToNext(g:Game,maxDays=370,throughOffseason=false){
 if(g.match)return g;
 const first=nextFixture(g),waiting=pendingMatchup(g,first);
 for(let days=0;days<=maxDays;days++){
  processRedistributionDay(g);if(pendingRedistribution(g))break;
  processDraftDay(g);if(pendingDraft(g))break;
  progressNationals(g);progressPlayoffs(g);
  const next=nextFixture(g);
  if(next&&next.date<=g.day){
   for(const team of [next.home,next.away]){maintainAIRoster(g,team);repairLineup(g,team);}
   break;
  }
  if(!throughOffseason&&waiting&&next?.id===first?.id&&!pendingMatchup(g,next))break;
  if(throughOffseason&&!next&&!pendingMatchup(g,next)){
   if(days===maxDays)break;
   // Settle the rest of the current season before generating the next schedule.
   if(g.day>=addDays(`${g.year+1}-03-01`,-1)){
    nextSeason(g);
    break;
   }
   nextDay(g);
   continue;
  }
  if(!next&&g.playoffs.length===4&&g.playoffs.every(p=>p.champion)&&g.tournaments.every(t=>t.champion))break;
  if(days===maxDays||!next&&g.day>=`${g.year}-12-20`&&!pendingMatchup(g,next))break;
  nextDay(g);
 }
 return g;
}
export function nextSeason(g:Game){if(g.match||g.fixtures.some(f=>!f.done&&f.date<=`${g.year}-12-31`))throw Error('남은 시즌 경기를 먼저 마치세요.');processDraftDay(g,true);settleTax(g);const opening=`${g.year+1}-03-01`;for(let day=g.day;day<opening;day=addDays(day,1)){g.day=day;processContractDay(g);processRedistributionDay(g);if(pendingRedistribution(g))return g;advancePlayerDay(g,day);if(day.endsWith('-01')){g.day=day;monthlyOperations(g);affiliateMonthly(g);officeDay(g);}}closeBoardSeason(g);payParentDividend(g);for(const lid of ['GLB','KDL','JDL','TDL'] as LeagueId[])for(const r of standings(g,lid))g.history.push({year:g.year,...r});aiRenewals(g);g.year++;g.day=opening;g.round=0;processFreeAgentOffers(g);processTalks(g);paySponsors(g);const outgoingClubs=new Map(g.players.map(p=>[p.id,p.team]));for(const p of g.players){mirrorHealth(g,p);p.age++;p.stats=ZERO();p.demotions=0;p.fatigue=0;const c=contractOf(g,p);if(c.league!=='GLB')p.service+=p.level==='active'?1:0;if(c.proDays>=90)c.fullSeasons++;if(!p.internationalOnly&&p.contractEnd<g.year&&c.status!=='restricted'&&!(c.rule5&&!c.rule5.complete)&&!(c.second&&!c.second.complete)){p.team='FA';p.level='reserve';p.forty=false;}}
 rolloverPlayers(g,outgoingClubs);ensureDrafts(g);for(const t of g.teams.filter(t=>t.league!=='NAT')){activateRoster(g,t);}
 g.playoffs=[];g.fixtures=makeSchedule(g.teams,g.year);seedTournaments(g);refreshOffers(g);g.news.unshift({date:g.day,text:`${g.year} 시즌 개막. 계약 만료·은퇴와 선수 육성을 반영했습니다. 새 신인은 리그별 드래프트에서 지명하세요.`});g.news=g.news.slice(0,80);officeDay(g);settleBoard(g);return g;}
/** Season settlement: the parent dividend to the group that supports this owner career (parent-dividend.ts). Season = Mar–Feb. */
function payParentDividend(g:Game){const y=g.year,p=officePort(g);
 const r=seasonDividend(g,{edition:SUPPORT_EDITION,game:SUPPORT_GAME,mode:g.career?.sandbox?'sandbox':'player',clubId:g.teamId,owned:supportContext(g,0).owned,career:String(g.seed)},{season:y,from:`${y}-03-01`,to:`${y+1}-02-28`,cash:p.balance,day:g.day},(amount,label)=>officeEntry(ensureGameOffice(g),officePort(g),-amount,'모기업 배당',label));
 if(r){g.news.unshift({date:g.day,text:`모기업 배당 지급 · ${y} 시즌 · ${r.amount.toLocaleString('en-US')} ${r.currency}`});g.news=g.news.slice(0,80);}}
