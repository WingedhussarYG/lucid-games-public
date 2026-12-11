// Baseball adapter for the shared board confidence engine (lib/board-confidence.ts).
// Baseball boards change managers during the season, so the club is reviewed every four weeks while games are
// being played and once more when the season is closed. Nothing is reviewed in the winter.
import {type BoardState,type BoardDifficulty,type BoardEvent,type BoardInputs,type BoardObjective,type BoardExpectation,type BoardResult,
 createBoardState,legacyBoardState,expectationFrom,setExpectation,stepBoard,closeSeason,setBoardDifficulty,boardOutlook,boardEventText,boardAddDays,BOARD_DIFFICULTIES} from './board-confidence';
import type {Game,Team,Fixture} from './baseball-types';
import {standings} from './schedule';
import {finance} from './world';
import {overall} from './rules';
import {recordCash} from './accounting';

/** Engine state plus what the adapter needs to stay idempotent. */
export type BoardTrust=BoardState&{
 /** Club the state belongs to, the season year its counters belong to and how many of its results were counted. */
 club:string;seenYear:number;seen:number;
 /** The club that dismissed the manager does not take him back before this day. */
 barred?:{club:string;until:string};
 /** Month ("2027-06") already charged during the crisis stage. */
 crisisMonth?:string;
 /** Payroll at the start of the season plus 8%: the board never asks for less than the roster it handed over. */
 payrollRef?:number;
};
const REGULAR='정규시즌',FORM_SPAN=20,DAYS_PER_GAME=1.15,CRISIS_SHARE=.05;
export const boardWins=(n:number|string)=>`${n}승`;
const clamp=(n:number,lo:number,hi:number)=>Math.max(lo,Math.min(hi,n));
/** The club job the board judges. National teams have no board. */
export function boardClub(g:Game):Team|undefined{const id=g.career.clubJob,t=id?g.teams.find(t=>t.id===id):undefined;return t&&t.league!=='NAT'?t:undefined;}
function seasonGames(g:Game,t:Team):Fixture[]{return g.fixtures.filter(f=>f.league===t.league&&f.stage===REGULAR&&(f.home===t.id||f.away===t.id)).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));}
const finished=(fs:Fixture[])=>fs.filter(f=>f.done&&f.score);
const won=(f:Fixture,id:string)=>f.winner===id?1:f.winner?0:.5;
/**
 * One engine result per game. A single baseball game says little, so the value is the club's winning rate over its
 * last 20 games, stretched so that a .620 club reads like the engine's favourite (0.72) and a .380 club like its weakest (0.28).
 */
function results(done:Fixture[],from:number,id:string):BoardResult[]{
 return done.slice(from).map((f,k)=>{const i=from+k,span=done.slice(Math.max(0,i-FORM_SPAN+1),i+1),rate=span.reduce((n,x)=>n+won(x,id),0)/span.length;
  return {value:clamp(.5+(rate-.5)*1.8*Math.min(1,span.length/10),0,1),points:f.winner===id?1:0};});
}
const payroll=(g:Game,t:Team)=>g.players.reduce((n,p)=>p.team===t.id?n+p.salary:n,0);
const payrollLimit=(g:Game,t:Team,trust:BoardState)=>Math.max(finance(g,t).payrollBudget,(trust as BoardTrust).payrollRef||0);
/** Pre-season expectation from roster strength (best 26) and last season's record among the league's clubs. */
export function boardExpectation(g:Game,t:Team):BoardExpectation{
 const clubs=g.teams.filter(x=>x.league===t.league),ratings=new Map<string,number[]>(clubs.map(c=>[c.id,[]]));
 for(const p of g.players)ratings.get(p.team)?.push(overall(p));
 const strength=(id:string)=>{const top=(ratings.get(id)||[]).sort((a,b)=>b-a).slice(0,26);return top.length?top.reduce((a,b)=>a+b,0)/top.length:0;};
 const last=new Map(g.history.filter(h=>h.year===g.year-1).map(h=>[h.team,h.w/Math.max(1,h.w+h.l)]));
 const standing=(id:string)=>last.size?last.get(id)??.5:clubs.find(c=>c.id===id)!.strength;
 const rankBy=(score:(id:string)=>number)=>1+clubs.filter(c=>c.id!==t.id&&score(c.id)>score(t.id)).length;
 return expectationFrom({season:t.league+':'+g.year,day:g.day,teams:Math.max(2,clubs.length),strengthRank:rankBy(strength),reputationRank:rankBy(standing),relegationSlots:0});
}
/** League place, payroll budget and cash: what the board asked for this season. */
export function boardObjectives(g:Game,t:Team,trust:BoardState,final?:{rank:number}):BoardObjective[]{
 const exp=trust.expectation,rank=final?.rank??standings(g,t.league).findIndex(r=>r.team===t.id)+1,wages=payroll(g,t),budget=payrollLimit(g,t,trust),sandbox=g.career.sandbox;
 const place:BoardObjective={id:'league',weight:.6,progress:0,status:'pending'};
 if(exp&&rank>0){const slack=Math.max(1,Math.round(exp.teams/10));place.progress=clamp(1-(rank-exp.rank)/Math.max(1,exp.teams-exp.rank),0,1);
  place.status=final?(rank<=exp.rank+slack?'achieved':'failed'):trust.seasonPlayed<20?'pending':rank<=exp.rank?'on-track':rank<=exp.rank+slack*2?'pending':'at-risk';}
 return [place,
  {id:'payroll',weight:.2,progress:budget?Math.min(1,budget/Math.max(1,wages)):1,status:sandbox||wages<=budget?'on-track':wages<=budget*1.1?'at-risk':'failed'},
  {id:'cash',weight:.2,progress:t.budget>=0?1:0,status:sandbox||t.budget>=0?'on-track':'at-risk'}];
}
function inputs(g:Game,t:Team,trust:BoardTrust,fresh:BoardResult[],games:number):BoardInputs{
 const table=standings(g,t.league),wages=payroll(g,t),f=finance(g,t),limit=payrollLimit(g,t,trust);
 return {day:g.day,dismissible:g.career.mode==='manager',results:fresh,rank:trust.seasonPlayed+fresh.length>=10?table.findIndex(r=>r.team===t.id)+1:0,teams:Math.max(2,table.length),seasonLength:Math.max(40,games),maxPoints:1,
  finance:g.career.sandbox?75:{cash:t.budget,monthlyCosts:Math.max(1,wages/12),overBudget:limit?Math.max(0,(wages-limit)/limit):0},
  fans:f.fanTrust,objectives:boardObjectives(g,t,trust),daysPerResult:DAYS_PER_GAME,reviewDays:28};
}
/** Board notices go to the news list as one line each (the catalogue translates the sentence templates). */
function news(g:Game,events:BoardEvent[]){
 for(const e of events){const text=boardEventText(e,boardWins);if(!text)continue;
  g.news.unshift({date:g.day,text:e.type==='dismissed'?DISMISSED_NEWS:text.body});}
 if(events.length)g.news=g.news.slice(0,80);
}
export const DISMISSED_NEWS='이사회가 예고한 최후통첩의 목표를 이루지 못해 감독직에서 경질되었습니다. 커리어 · 오퍼에서 새 감독직을 찾을 수 있습니다.';
function startSeason(g:Game,t:Team,trust:BoardTrust){
 const next=setExpectation(trust,boardExpectation(g,t),g.day),seen=finished(seasonGames(g,t)).length;
 // Taking over mid-season: the played games belong to the predecessor but still count for the season-start rule.
 const state:BoardTrust={...next.state as BoardTrust,club:t.id,seenYear:g.year,seen,seasonPlayed:seen,payrollRef:Math.round(payroll(g,t)*1.08)};
 state.objectives=boardObjectives(g,t,state);g.boardTrust=state;news(g,next.events);
}
/** A fresh board for a new club job. Sandbox careers default to 'off'. */
export function appointBoard(g:Game,difficulty?:BoardDifficulty){
 const t=boardClub(g);if(!t)return g;
 const previous=g.boardTrust,level=difficulty||previous?.difficulty||(g.career.sandbox?'off':'standard');
 startSeason(g,t,{...createBoardState(g.day,level),club:t.id,seenYear:g.year,seen:0,barred:previous?.barred});return g;
}
/** Saves from before the engine start in 'stable' with the announced 90-day grace period. */
function ensureBoard(g:Game,t:Team):BoardTrust{
 const trust=g.boardTrust;
 if(trust&&trust.club===t.id&&trust.stage!=='dismissed')return trust;
 if(trust){appointBoard(g);return g.boardTrust!;}
 const state=legacyBoardState(g.day,62,g.career.sandbox?'off':'standard');
 if(state.difficulty!=='off')news(g,state.log);
 startSeason(g,t,{...state,club:t.id,seenYear:g.year,seen:0});return g.boardTrust!;
}
/** End the club job after a failed ultimatum: job history, reputation, immediate offers from clubs of lower standing. */
export function dismissManager(g:Game){
 const t=boardClub(g),trust=g.boardTrust;if(g.career.mode!=='manager'||!t||!trust||g.match)return g;
 const record=g.career.history.find(r=>r.role==='club'&&r.to===null);if(record)record.to=g.day;
 g.career.clubJob=null;g.career.reputation=Math.max(0,g.career.reputation-6);if(g.scheduleFocus==='club')g.scheduleFocus='both';
 trust.barred={club:t.id,until:boardAddDays(g.day,365)};
 // Two clubs from the same league and one from another approach at once, so the unemployed flow never starts empty.
 const clubs=g.teams.filter(c=>c.league!=='NAT'&&c.id!==t.id).sort((a,b)=>a.strength-b.strength||a.id.localeCompare(b.id));
 const weaker=(list:Team[])=>{const below=list.filter(c=>c.strength<=t.strength);return (below.length?below.reverse():list);};
 const picks=[...weaker(clubs.filter(c=>c.league===t.league)).slice(0,2),...weaker(clubs.filter(c=>c.league!==t.league)).slice(0,1)];
 g.offers=[...picks.map(c=>({id:`club_${c.id}_${g.day}`,team:c.id,role:'club' as const,expires:boardAddDays(g.day,45)})),...g.offers.filter(o=>o.role==='national')];
 return g;
}
/** True while the club that dismissed the manager still refuses him. */
export const boardBarred=(g:Game,team:string)=>!!g.boardTrust?.barred&&g.boardTrust.barred.club===team&&g.day<g.boardTrust.barred.until;
/**
 * After results and once a day: count new regular-season results, move the score, run due reviews and apply their outcome.
 * Safe to call again without new results.
 */
export function settleBoard(g:Game){
 const t=boardClub(g);if(!t||g.match)return g;
 let trust=ensureBoard(g,t);if(trust.stage==='dismissed')return g;
 if(trust.seenYear!==g.year){startSeason(g,t,trust);trust=g.boardTrust!;}
 const all=seasonGames(g,t),done=finished(all),fresh=done.length>trust.seen?results(done,trust.seen,t.id):[];
 // Reviews run only while the season is being played; the winter has no results to judge.
 const playing=done.length>0&&done.length<all.length;
 if(!fresh.length&&!(playing&&g.day>=trust.nextReview))return g;
 const step=stepBoard(trust,inputs(g,t,trust,fresh,all.length));
 trust={...step.state as BoardTrust,seen:done.length};g.boardTrust=trust;news(g,step.events);
 if(g.career.mode==='owner'){
  const f=finance(g,t),month=g.day.slice(0,7);
  // Owners cannot be sacked: supporters turn away and sponsors hold back part of their payments until confidence recovers.
  if(step.events.some(e=>e.type==='crisis')){f.fanTrust=Math.max(0,f.fanTrust-8);trust.crisisMonth=month;}
  else if(trust.stage==='crisis'&&!g.career.sandbox&&trust.crisisMonth!==month){
   const cost=Math.round(f.payrollBudget/12*CRISIS_SHARE);trust.crisisMonth=month;
   if(cost>0){t.budget-=cost;recordCash(g,-cost,'sponsor','재정 위기 · 후원 수입 감소',true);}
  }
 }
 if(step.events.some(e=>e.type==='dismissed'))dismissManager(g);
 return g;
}
/** Season rollover, before the year changes: final rank, title and trophies. */
export function closeBoardSeason(g:Game){
 const t=boardClub(g);if(!t||g.match)return g;
 settleBoard(g);const trust=g.boardTrust;
 if(!trust||trust.club!==t.id||trust.stage==='dismissed'||trust.seenYear!==g.year||trust.expectation?.season!==t.league+':'+g.year)return g;
 const table=standings(g,t.league),rank=table.findIndex(r=>r.team===t.id)+1;if(rank<1||!table[rank-1].gp)return g;
 const champion=g.playoffs.some(p=>p.league===t.league&&p.champion===t.id);
 const end=closeSeason(trust,{day:g.day,rank,teams:table.length,champion,trophy:champion||g.trophies.some(x=>x.year===g.year&&x.team===t.id),
  objectives:boardObjectives(g,t,trust,{rank}),dismissible:g.career.mode==='manager'});
 g.boardTrust=end.state as BoardTrust;news(g,end.events);return g;
}
export function setBoardTrustDifficulty(g:Game,difficulty:BoardDifficulty){
 if(!BOARD_DIFFICULTIES.includes(difficulty))throw Error('이사회 평가 난이도를 선택하세요.');
 const t=boardClub(g);if(!t)throw Error('프로팀 직책이 있어야 이사회 평가를 설정할 수 있습니다.');
 const trust=ensureBoard(g,t);if(trust.stage==='dismissed')throw Error('새 감독직에 부임한 뒤 설정할 수 있습니다.');
 g.boardTrust=setBoardDifficulty(trust,difficulty,g.day).state as BoardTrust;return g;
}
export const OBJECTIVE_LABEL:Record<string,string>={league:'리그 순위',payroll:'연봉 예산 준수',cash:'구단 잔고 유지'};
/** Read-only view for the screen. Old saves get a preview of the state they will start from. */
export function boardTrustView(g:Game){
 const t=boardClub(g),stored=g.boardTrust&&(!t||g.boardTrust.club===t.id)?g.boardTrust:undefined;
 // Without a club job only a dismissal is worth showing.
 if(!t&&stored?.stage!=='dismissed')return null;
 const trust=stored||legacyBoardState(g.day,62,g.career.sandbox?'off':'standard');
 return {...boardOutlook(trust,g.day),objectives:trust.objectives,log:trust.log,stored:!!stored,owner:g.career.mode==='owner',seasonPlayed:trust.seasonPlayed,barred:g.boardTrust?.barred};
}
