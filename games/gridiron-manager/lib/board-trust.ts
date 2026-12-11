// American-football adapter for the shared board confidence engine (lib/board-confidence.ts).
// Football boards rarely change a head coach during the season: the club is reviewed after its 6th and 12th
// regular-season games and on the day after the last one ("Black Monday"). An ultimatum issued during the season
// runs to the end of the regular season, so a dismissal falls on Black Monday.
import {type BoardState,type BoardDifficulty,type BoardEvent,type BoardInputs,type BoardObjective,type BoardExpectation,type BoardResult,
 createBoardState,legacyBoardState,expectationFrom,expectedValue,boardRules,setExpectation,stepBoard,closeSeason,setBoardDifficulty,boardOutlook,boardEventText,boardAddDays,BOARD_DIFFICULTIES} from './board-confidence';
import type {Game,Team,Fixture} from './football-types';
import {news as post,hash} from './football-common';
import {capLimit,capUsed} from './football-cap';
import {rankTeams} from './football-season';
import {recordCash} from './accounting';

/** Engine state plus what the adapter needs to stay idempotent. */
export type BoardTrust=BoardState&{
 /** Club the state belongs to, the season year its counters belong to and how many of its results were counted. */
 club:string;seenYear:number;seen:number;
 /** The club that dismissed the coach does not take him back before this day. */
 barred?:{club:string;until:string};
 /** Month ("2027-10") already charged during the crisis stage. */
 crisisMonth?:string;
};
const REVIEW_AFTER=[6,12],CRISIS_SHARE=.05,FAR='9999-12-31';
export const boardWins=(n:number|string)=>`${n}승`;
const clamp=(n:number,lo:number,hi:number)=>Math.max(lo,Math.min(hi,n));
/** The job the board judges. */
export function boardClub(g:Game):Team|undefined{const id=g.career.job;return id?g.teams.find(t=>t.id===id):undefined;}
const rivals=(g:Game,t:Team)=>g.teams.filter(x=>x.league===t.league&&(t.league==='AGL'||x.playable));
function seasonGames(g:Game,t:Team):Fixture[]{return g.fixtures.filter(f=>f.league===t.league&&f.stage==='regular'&&(f.home===t.id||f.away===t.id)).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));}
const finished=(fs:Fixture[])=>fs.filter(f=>f.done&&f.score);
const result=(f:Fixture,id:string):BoardResult=>f.winner===id?{value:1,points:1}:f.winner?{value:0,points:0}:{value:.5,points:0};
/** Review days of the season in order: the day after the 6th and 12th games (when later games remain) and Black Monday. */
export function boardReviewDays(all:Fixture[]):string[]{
 if(!all.length)return [];
 const days=REVIEW_AFTER.filter(n=>n<=all.length-3).map(n=>boardAddDays(all[n-1].date,1));
 return [...days,boardAddDays(all[all.length-1].date,1)];
}
const nextReviewDay=(all:Fixture[],after:string)=>boardReviewDays(all).find(d=>d>after)||FAR;
const payroll=(g:Game,t:Team)=>g.players.reduce((n,p)=>p.team===t.id?n+p.salary:n,0);
const rankOf=(g:Game,t:Team)=>rankTeams(g,rivals(g,t)).findIndex(x=>x.id===t.id)+1;
/** Pre-season expectation from roster strength (best 22) and last season's record among the league's clubs. */
export function boardExpectation(g:Game,t:Team):BoardExpectation{
 const clubs=rivals(g,t),ratings=new Map<string,number[]>(clubs.map(c=>[c.id,[]]));
 for(const p of g.players)ratings.get(p.team)?.push(p.rating);
 const strength=(id:string)=>{const top=(ratings.get(id)||[]).sort((a,b)=>b-a).slice(0,22);return top.length?top.reduce((a,b)=>a+b,0)/top.length:0;};
 const last=new Map(g.history.filter(h=>h.year===g.year-1).map(h=>[h.team,(h.w+h.t*.5)/Math.max(1,h.w+h.l+h.t)]));
 const standing=(id:string)=>last.has(t.id)?last.get(id)??.5:clubs.find(c=>c.id===id)!.strength;
 const rankBy=(score:(id:string)=>number)=>1+clubs.filter(c=>c.id!==t.id&&score(c.id)>score(t.id)).length;
 return expectationFrom({season:t.league+':'+g.year,day:g.day,teams:Math.max(2,clubs.length),strengthRank:rankBy(strength),reputationRank:rankBy(standing),relegationSlots:0});
}
/** League place, salary cap (AGL) and cash: what the board asked for this season. */
export function boardObjectives(g:Game,t:Team,trust:BoardState,final?:{rank:number}):BoardObjective[]{
 const exp=trust.expectation,rank=final?.rank??rankOf(g,t),sandbox=g.career.sandbox;
 const place:BoardObjective={id:'league',weight:.6,progress:0,status:'pending'};
 if(exp&&rank>0){const slack=Math.max(1,Math.round(exp.teams/10));place.progress=clamp(1-(rank-exp.rank)/Math.max(1,exp.teams-exp.rank),0,1);
  place.status=final?(rank<=exp.rank+slack?'achieved':'failed'):trust.seasonPlayed<4?'pending':rank<=exp.rank?'on-track':rank<=exp.rank+slack*2?'pending':'at-risk';}
 const list=[place,{id:'cash',weight:.2,progress:t.budget>=0?1:0,status:sandbox||t.budget>=0?'on-track':'at-risk'} as BoardObjective];
 if(t.league==='AGL'){const used=capUsed(g,t.id),limit=capLimit(g,t.id);list.push({id:'cap',weight:.2,progress:limit?Math.min(1,limit/Math.max(1,used)):1,status:sandbox||used<=limit?'on-track':used<=limit*1.05?'at-risk':'failed'});}
 return list;
}
function inputs(g:Game,t:Team,trust:BoardTrust,fresh:BoardResult[],all:Fixture[]):BoardInputs{
 const wages=payroll(g,t),limit=t.league==='AGL'?capLimit(g,t.id):0,fans=g.management?.policies[t.id]?.fans;
 return {day:g.day,dismissible:g.career.mode==='manager',results:fresh,rank:trust.seasonPlayed+fresh.length>=3?rankOf(g,t):0,teams:Math.max(2,rivals(g,t).length),seasonLength:Math.max(8,all.length),maxPoints:1,
  finance:g.career.sandbox?75:{cash:t.budget,monthlyCosts:Math.max(1,wages/12),overBudget:limit?Math.max(0,(capUsed(g,t.id)-limit)/limit):0},
  fans:typeof fans==='number'?fans:undefined,objectives:boardObjectives(g,t,trust),daysPerResult:7,reviewDays:400};
}
export const DISMISSED_NEWS='이사회가 예고한 최후통첩의 목표를 이루지 못해 감독직에서 경질되었습니다. 커리어의 감독직 오퍼에서 새 팀을 찾을 수 있습니다.';
/** Board notices go to the news list as one line each (the catalogue translates the sentence templates). */
function news(g:Game,events:BoardEvent[]){
 for(const e of events){const text=boardEventText(e,boardWins);if(text)post(g,e.type==='dismissed'?DISMISSED_NEWS:text.body);}
}
function startSeason(g:Game,t:Team,trust:BoardTrust){
 const next=setExpectation(trust,boardExpectation(g,t),g.day),all=seasonGames(g,t),seen=finished(all).length;
 // Taking over mid-season: the played games belong to the predecessor but still count for the season-start rule.
 const state:BoardTrust={...next.state as BoardTrust,club:t.id,seenYear:g.year,seen,seasonPlayed:seen,nextReview:nextReviewDay(all,g.day)};
 state.objectives=boardObjectives(g,t,state);g.boardTrust=state;news(g,next.events);
}
/** A fresh board for a new job. Sandbox careers default to 'off'. */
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
/** True while the club that dismissed the coach still refuses him. */
export const boardBarred=(g:Game,team:string)=>!!g.boardTrust?.barred&&g.boardTrust.barred.club===team&&g.day<g.boardTrust.barred.until;
/** Offers after a dismissal: the usual reputation-based list without the old club, never fewer than two. */
export function dismissalOffers(g:Game,from:Team){
 const open=g.teams.filter(t=>t.playable&&t.id!==from.id).sort((a,b)=>hash(a.id+g.day)-hash(b.id+g.day));
 const fit=open.filter(t=>t.strength<=g.career.reputation+35),weakest=[...open].sort((a,b)=>a.strength-b.strength||a.id.localeCompare(b.id));
 const picks=[...fit.slice(0,8)];for(const t of weakest)if(picks.length<2&&!picks.includes(t))picks.push(t);
 g.offers=picks.map(t=>({team:t.id,expires:boardAddDays(g.day,60)}));
}
/** End the job after a failed ultimatum: job history, reputation, immediate offers by reputation. */
export function dismissManager(g:Game){
 const t=boardClub(g),trust=g.boardTrust;if(g.career.mode!=='manager'||!t||!trust||g.match)return g;
 g.career.history.filter(h=>!h.to).forEach(h=>h.to=g.day);
 g.career.job=null;g.career.reputation=clamp(g.career.reputation-6,0,100);
 trust.barred={club:t.id,until:boardAddDays(g.day,365)};dismissalOffers(g,t);
 return g;
}
/**
 * An in-season ultimatum runs over the rest of the regular season and is judged on Black Monday. One issued with
 * fewer than four games left also covers the first half of the next season.
 */
function stretchUltimatum(trust:BoardTrust,events:BoardEvent[],all:Fixture[],done:number,day:string){
 const u=trust.ultimatum,set=events.find(e=>e.type==='ultimatum-set'),rules=boardRules(trust.difficulty);if(!u||!set||!rules)return;
 const left=all.length-done,matches=left>=4?left:left+Math.ceil(all.length/2);
 const target=Math.max(1,Math.ceil(matches*expectedValue(trust.expectation)*rules.target));
 const deadline=left>=4?boardAddDays(all[all.length-1].date,1):boardAddDays(day,365);
 trust.ultimatum={...u,matches,target,deadline};
 const data={...set.data,matches,target,deadline};set.data=data;
 trust.log=trust.log.map(e=>e.type==='ultimatum-set'&&e.day===set.day?{...e,data}:e);
}
/**
 * After results and once a day: count new regular-season results, move the score, run due reviews and apply their outcome.
 * Safe to call again without new results.
 */
export function settleBoard(g:Game){
 const t=boardClub(g);if(!t||g.match)return g;
 let trust=ensureBoard(g,t);if(trust.stage==='dismissed')return g;
 if(trust.seenYear!==g.year){startSeason(g,t,trust);trust=g.boardTrust!;}
 const all=seasonGames(g,t),done=finished(all),fresh=done.length>trust.seen?done.slice(trust.seen).map(f=>result(f,t.id)):[];
 if(!fresh.length&&g.day<trust.nextReview)return g;
 const step=stepBoard(trust,inputs(g,t,trust,fresh,all));
 trust={...step.state as BoardTrust,seen:done.length};
 // The engine plans its next review by a fixed interval; football reviews follow the schedule instead.
 trust.nextReview=nextReviewDay(all,trust.lastReview);
 stretchUltimatum(trust,step.events,all,done.length,g.day);
 g.boardTrust=trust;news(g,step.events);
 if(g.career.mode==='owner'){
  const policy=g.management?.policies[t.id],month=g.day.slice(0,7);
  // Owners and athletic directors cannot be sacked: supporters turn away and sponsors hold back part of their payments.
  if(step.events.some(e=>e.type==='crisis')){if(policy)policy.fans=clamp(policy.fans-8,0,100);trust.crisisMonth=month;}
  else if(trust.stage==='crisis'&&!g.career.sandbox&&trust.crisisMonth!==month){
   const cost=Math.round((t.league==='AGL'?capLimit(g,t.id):Math.max(2e6,t.nilBudget))/12*CRISIS_SHARE);trust.crisisMonth=month;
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
 const rank=rankOf(g,t);if(rank<1||!finished(seasonGames(g,t)).length)return g;
 const champion=g.playoffs.some(p=>p.league===t.league&&p.champion===t.id);
 const end=closeSeason(trust,{day:g.day,rank,teams:rivals(g,t).length,champion,trophy:champion||g.trophies.some(x=>x.year===g.year&&x.team===t.id),
  objectives:boardObjectives(g,t,trust,{rank}),dismissible:g.career.mode==='manager'});
 g.boardTrust=end.state as BoardTrust;news(g,end.events);return g;
}
export function setBoardTrustDifficulty(g:Game,difficulty:BoardDifficulty){
 if(!BOARD_DIFFICULTIES.includes(difficulty))throw Error('이사회 평가 난이도를 선택하세요.');
 const t=boardClub(g);if(!t)throw Error('프로팀 직책이 있어야 이사회 평가를 설정할 수 있습니다.');
 const trust=ensureBoard(g,t);if(trust.stage==='dismissed')throw Error('새 감독직에 부임한 뒤 설정할 수 있습니다.');
 g.boardTrust=setBoardDifficulty(trust,difficulty,g.day).state as BoardTrust;return g;
}
export const OBJECTIVE_LABEL:Record<string,string>={league:'리그 순위',cap:'연봉 상한 준수',cash:'구단 잔고 유지'};
/** Read-only view for the screen. Old saves get a preview of the state they will start from. */
export function boardTrustView(g:Game){
 const t=boardClub(g),stored=g.boardTrust&&(!t||g.boardTrust.club===t.id)?g.boardTrust:undefined;
 // Without a job only a dismissal is worth showing.
 if(!t&&stored?.stage!=='dismissed')return null;
 const trust=stored||legacyBoardState(g.day,62,g.career.sandbox?'off':'standard');
 const next=stored?trust.nextReview:t?nextReviewDay(seasonGames(g,t),g.day):FAR;
 return {...boardOutlook(trust,g.day),nextReview:next===FAR?'':next,objectives:trust.objectives,log:trust.log,stored:!!stored,owner:g.career.mode==='owner',seasonPlayed:trust.seasonPlayed,barred:g.boardTrust?.barred};
}
