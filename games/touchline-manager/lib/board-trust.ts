// Football adapter for the shared board confidence engine (lib/board-confidence.ts).
// It reads league results, table, money and objectives from the career and applies what the engine decides:
// news, the shown 0–100 number, dismissal into the unemployed flow, or the financial crisis stage for owners.
import {type BoardState,type BoardDifficulty,type BoardEvent,type BoardInputs,type BoardObjective,type BoardExpectation,type BoardResult,
 createBoardState,legacyBoardState,expectationFrom,setExpectation,stepBoard,closeSeason,setBoardDifficulty,boardOutlook,boardEventText,boardAddDays,BOARD_DIFFICULTIES} from './board-confidence';
import {type Game,type Fixture,myTeam,mySquad,standings,notify,reputation,hash} from './game';
import {careerOf,requestOffer} from './career';
import {recordCash} from './accounting';

/** Engine state plus what the adapter needs to stay idempotent. */
export type BoardTrust=BoardState&{
 /** League season the counters belong to ("eng.1:2026") and how many of its results were already counted. */
 seenSeason:string;seenPlayed:number;
 /** The club that dismissed the manager does not take him back before this day. */
 barred?:{club:string;until:string};
 /** Home fixtures already charged during the crisis stage. */
 crisisCharged?:number;
};
const HOME_INCOME=650000,CRISIS_SHARE=.3;
const active=(g:Game)=>careerOf(g).clubJob!==null;
const league=(g:Game)=>myTeam(g).league;
const competition=(g:Game)=>g.world?.competitions[league(g)];
const label=(g:Game)=>league(g)+':'+(competition(g)?.season??g.year);
/** Own league fixtures of the current season that count for the table, oldest first. */
function leagueFixtures(g:Game):Fixture[]{
 return (g.schedules[league(g)]||[]).flat().filter(f=>(f.h===g.teamId||f.a===g.teamId)&&f.counts!==false&&!f.stage).sort((a,b)=>(a.date||'').localeCompare(b.date||''));
}
const played=(fs:Fixture[])=>fs.filter(f=>f.hg!==null&&f.ag!==null);
function result(g:Game,f:Fixture):BoardResult{const diff=(f.h===g.teamId?1:-1)*((f.hg||0)-(f.ag||0));return diff>0?{value:1,points:3}:diff<0?{value:0,points:0}:{value:.4,points:1};}

/** Pre-season expectation from squad strength (best 16) and club standing among the league's clubs. */
export function boardExpectation(g:Game):BoardExpectation{
 const id=league(g),ids=competition(g)?.teams||g.teams.filter(t=>t.league===id).map(t=>t.id),teams=ids.map(x=>g.teams.find(t=>t.id===x)!).filter(Boolean);
 const ratings=new Map<string,number[]>();for(const p of g.players){const list=ratings.get(p.teamId);if(list)list.push(p.rating);else ratings.set(p.teamId,[p.rating]);}
 const strength=(team:string)=>{const top=(ratings.get(team)||[]).sort((a,b)=>b-a).slice(0,16);return top.length?top.reduce((a,b)=>a+b,0)/top.length:0;};
 const rankBy=(score:(team:string)=>number)=>1+teams.filter(t=>t.id!==g.teamId&&score(t.id)>score(g.teamId)).length;
 const season=competition(g)?.season??g.year;
 const promoted=!!g.world?.archive.some(a=>a.year===season-1&&a.competition!==id&&a.promoted.includes(g.teamId));
 return expectationFrom({season:label(g),day:g.day,teams:Math.max(2,teams.length),strengthRank:rankBy(strength),reputationRank:rankBy(team=>reputation(g.teams.find(t=>t.id===team)!)),promoted,promotionSlots:/\.2$/.test(id)?2:0});
}
const payroll=(g:Game)=>mySquad(g).reduce((n,p)=>n+p.wage,0);
/** League place, wage budget and cash: what the board asked for this season. */
export function boardObjectives(g:Game,trust:BoardState,final?:{rank:number}):BoardObjective[]{
 const exp=trust.expectation,table=standings(g,league(g)),rank=final?.rank??table.findIndex(r=>r.team.id===g.teamId)+1,wages=payroll(g);
 const place:BoardObjective={id:'league',weight:.6,progress:0,status:'pending'};
 if(exp&&rank>0){place.progress=Math.max(0,Math.min(1,1-(rank-exp.rank)/Math.max(1,exp.teams-exp.rank)));
  place.status=final?(rank<=exp.rank+1?'achieved':'failed'):trust.seasonPlayed<4?'pending':rank<=exp.rank?'on-track':rank<=exp.rank+2?'pending':'at-risk';}
 const sandbox=careerOf(g).sandbox;
 return [place,
  {id:'wages',weight:.2,progress:g.wageLimit?Math.min(1,g.wageLimit/Math.max(1,wages)):1,status:sandbox||wages<=g.wageLimit?'on-track':wages<=g.wageLimit*1.1?'at-risk':'failed'},
  {id:'cash',weight:.2,progress:g.balance>=0?1:0,status:sandbox||g.balance>=0?'on-track':'at-risk'}];
}
function inputs(g:Game,trust:BoardTrust,results:BoardResult[]):BoardInputs{
 const table=standings(g,league(g)),c=careerOf(g),wages=payroll(g),fixtures=leagueFixtures(g);
 return {day:g.day,dismissible:c.mode==='manager',results,rank:table.findIndex(r=>r.team.id===g.teamId)+1,teams:Math.max(2,table.length),seasonLength:Math.max(10,fixtures.length),maxPoints:3,
  finance:c.sandbox?75:{cash:g.balance,monthlyCosts:Math.max(1,wages*52/12),overBudget:g.wageLimit?Math.max(0,(wages-g.wageLimit)/g.wageLimit):0},
  fans:c.owner?c.owner.approval:undefined,objectives:boardObjectives(g,trust),daysPerResult:7,reviewDays:28};
}
function withTrust(g:Game,trust:BoardTrust):Game{return {...g,boardConfidence:trust,confidence:Math.round(trust.score)};}
function news(g:Game,events:BoardEvent[]):Game{for(const e of events){const text=boardEventText(e);if(text)g=notify(g,text.title,text.body);}return g;}
function counters(g:Game){return {seenSeason:label(g),seenPlayed:played(leagueFixtures(g)).length};}
function startSeason(g:Game,trust:BoardTrust):Game{
 const next=setExpectation(trust,boardExpectation(g),g.day),seen=counters(g);
 // Taking over mid-season: the played results belong to the predecessor but still count for the season-start rule.
 const state:BoardTrust={...next.state as BoardTrust,...seen,seasonPlayed:seen.seenPlayed};
 state.objectives=boardObjectives(g,state);
 return news(withTrust(g,state),next.events);
}
/** A fresh board for a new job. Sandbox careers default to 'off'. */
export function appointBoardTrust(g:Game,difficulty?:BoardDifficulty):Game{
 if(!active(g))return g;
 const previous=g.boardConfidence,level=difficulty||previous?.difficulty||(careerOf(g).sandbox?'off':'standard');
 return startSeason(g,{...createBoardState(g.day,level),seenSeason:'',seenPlayed:0,barred:previous?.barred});
}
/** Saves from before the engine keep their number and get the announced grace period. */
export function ensureBoardTrust(g:Game):Game{
 if(g.boardConfidence||!active(g))return g;
 const state=legacyBoardState(g.day,g.confidence,careerOf(g).sandbox?'off':'standard');
 return startSeason(news(g,state.difficulty==='off'?[]:state.log),{...state,seenSeason:'',seenPlayed:0});
}
/** End the club job after a failed ultimatum: job history, archive, immediate offers. */
export function dismissManager(g:Game):Game{
 const c=careerOf(g),club=c.clubJob;if(c.mode!=='manager'||!club||g.match)return g;
 const trust=g.boardConfidence!,barred={club,until:boardAddDays(g.day,365)};
 let out:Game={...g,boardConfidence:{...trust,barred},career:{...c,clubJob:null,clubArchive:{...c.clubArchive,[g.teamId]:{tactics:g.tactics,budget:g.budget,balance:g.balance,wageLimit:g.wageLimit,confidence:g.confidence}},
  jobHistory:[...c.jobHistory,{day:g.day,kind:'club' as const,target:club,action:'dismissed' as const}].slice(-200)}};
 // Two clubs of lower standing approach at once, so the unemployed flow never starts empty.
 const own=reputation(g.teams.find(t=>t.id===club)!),sizes=new Map<string,number>();for(const p of g.players)sizes.set(p.teamId,(sizes.get(p.teamId)||0)+1);
 const pool=g.teams.filter(t=>t.id!==club&&!t.inactive&&!['international','external'].includes(t.league)&&!t.id.startsWith('NT:')&&(sizes.get(t.id)||0)>=11&&reputation(t)<=own).sort((a,b)=>reputation(b)-reputation(a)||a.id.localeCompare(b.id));
 const picks=pool.length?[pool[hash(g.id+g.day+'a')%Math.min(pool.length,12)],pool[hash(g.id+g.day+'b')%pool.length]].filter((t,i,a)=>a.indexOf(t)===i):[];
 for(const t of picks)out=requestOffer(out,'club',t.id);
 return out;
}
/**
 * After a round: count new league results, move the score, run due reviews and apply their outcome.
 * Safe to call again without new results.
 */
export function settleBoardTrust(g:Game):Game{
 if(!active(g))return g;
 g=boardSeasonDay(ensureBoardTrust(g));
 let trust=g.boardConfidence!;if(trust.stage==='dismissed')return g;
 const done=played(leagueFixtures(g)),fresh=trust.seenSeason===label(g)?done.slice(trust.seenPlayed):[];
 if(!fresh.length&&g.day<trust.nextReview&&!trust.ultimatum)return g;
 const step=stepBoard(trust,inputs(g,trust,fresh.map(f=>result(g,f))));
 trust={...step.state as BoardTrust,seenSeason:label(g),seenPlayed:done.length};
 g=news(withTrust(g,trust),step.events);
 const c=careerOf(g);
 if(c.owner&&step.events.some(e=>e.type==='crisis')){
  // Owners cannot be sacked: the transfer budget is halved and supporters turn away.
  g={...g,budget:c.sandbox?g.budget:Math.round(g.budget/2),boardConfidence:{...trust,crisisCharged:done.filter(f=>f.h===g.teamId).length},career:{...c,owner:{...c.owner,approval:Math.max(0,c.owner.approval-8)}}};
 }else if(c.owner&&trust.stage==='crisis'&&!c.sandbox){
  const homes=done.filter(f=>f.h===g.teamId).length,due=Math.max(0,homes-(trust.crisisCharged??homes)),cost=Math.round(due*HOME_INCOME*CRISIS_SHARE);
  if(cost){g={...g,balance:g.balance-cost,boardConfidence:{...trust,crisisCharged:homes}};recordCash(g,-cost,'tickets','재정 위기 · 관중 수입 감소',true);}
 }
 if(step.events.some(e=>e.type==='dismissed'))g=dismissManager(g);
 return g;
}
/** Daily: close a finished league season (final rank, title, promotion) and open the next one with a new expectation. */
export function boardSeasonDay(g:Game):Game{
 const trust=g.boardConfidence;if(!trust||!active(g)||trust.stage==='dismissed')return g;
 const current=label(g);if(trust.seenSeason===current)return g;
 const [oldLeague,oldSeason]=[trust.seenSeason.slice(0,trust.seenSeason.lastIndexOf(':')),Number(trust.seenSeason.slice(trust.seenSeason.lastIndexOf(':')+1))];
 const row=[...g.history].reverse().find(h=>h.league===oldLeague&&h.year===oldSeason),archive=g.world?.archive.find(a=>a.competition===oldLeague&&a.year===oldSeason);
 if(row&&trust.expectation?.season===trust.seenSeason){
  const teams=archive?.ranking.length||trust.expectation.teams;
  const end=closeSeason(trust,{day:g.day,rank:row.rank,teams,champion:archive?archive.champion===g.teamId:row.rank===1,promoted:!!archive?.promoted.includes(g.teamId),relegated:!!archive?.relegated.includes(g.teamId),
   objectives:boardObjectives(g,trust,{rank:row.rank}),dismissible:careerOf(g).mode==='manager'});
  g=news(withTrust(g,end.state as BoardTrust),end.events);
 }
 return startSeason(g,g.boardConfidence!);
}
export function setBoardTrustDifficulty(g:Game,difficulty:BoardDifficulty):Game{
 if(!BOARD_DIFFICULTIES.includes(difficulty))throw Error('이사회 평가 난이도를 선택하세요.');
 g=ensureBoardTrust(g);const trust=g.boardConfidence;if(!trust)throw Error('프로팀 직책이 있어야 이사회 평가를 설정할 수 있습니다.');
 if(trust.stage==='dismissed')throw Error('새 감독직에 부임한 뒤 설정할 수 있습니다.');
 const next=setBoardDifficulty(trust,difficulty,g.day);
 return withTrust(g,next.state as BoardTrust);
}
export const OBJECTIVE_LABEL:Record<string,string>={league:'리그 순위',wages:'주급 한도 준수',cash:'구단 잔고 유지'};
/** Read-only view for the screen. Old saves get a preview of the state they will start from. */
export function boardTrustView(g:Game){
 const stored=g.boardConfidence,trust=stored||(active(g)?legacyBoardState(g.day,g.confidence,careerOf(g).sandbox?'off':'standard'):null);
 if(!trust)return null;
 return {...boardOutlook(trust,g.day),objectives:trust.objectives,log:trust.log,stored:!!stored,owner:careerOf(g).mode==='owner',seasonPlayed:trust.seasonPlayed,barred:(trust as BoardTrust).barred};
}
