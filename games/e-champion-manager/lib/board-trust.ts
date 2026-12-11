// Esports adapter for the shared board confidence engine (lib/board-confidence.ts).
// It turns the club's series results, league table, money, supporters and objectives into engine inputs and applies
// what the engine decides: news, dismissal into the job search (head coach careers), or the financial crisis stage
// for owners. The club is fixed in this game, so a dismissed coach continues through job offers from other clubs.
import {type BoardState,type BoardDifficulty,type BoardEvent,type BoardInputs,type BoardObjective,type BoardExpectation,type BoardResult,
 createBoardState,legacyBoardState,expectationFrom,setExpectation,stepBoard,closeSeason,setBoardDifficulty,boardOutlook,boardEventText,BOARD_DIFFICULTIES} from './board-confidence';
import type {GameState,Fixture} from './types';
import {table,dateLabel,log,autoLineup,coachTactics,strength,clone,DEFAULT_TACTICS} from './engine';
import {CLUBS,club,nameOf} from './catalog';
import {ensureFinance} from './finance';

export type JobOffer={team:string;reputation:number;rank:number};
/** Between jobs: offers stay open for the season, the old club plays on under a caretaker and time may pass. */
export type JobSearch={since:string;from:string;season:number;offers:JobOffer[];rested:boolean};
export type PastJob={team:string;from:string;to:string;reason:'dismissed'};
export type BoardTrust=BoardState&{
 /** Season the counters belong to and how many of the club's results were already counted. */
 seenYear:number;seenPlayed:number;
 /** Supporters at the start of the season, the base for the fan factor. */
 fansBase:number;appointed:string;
 /** Final league places of the seasons coached, newest first. */
 seasons:{year:number;rank:number;teams:number}[];
 job?:JobSearch;jobs?:PastJob[];barred?:{team:string;until:number};
};
export const OBJECTIVE_LABEL:Record<string,string>={league:'리그 순위',cash:'운영 자금 유지'};
export const pointsText=(n:number|string)=>`${n}승`;
const dismissible=(s:GameState)=>s.mode==='manager';
export const jobSearch=(s:GameState)=>s.boardTrust?.job;
const mine=(s:GameState,f:Fixture)=>f.home===s.club||f.away===s.club;
const played=(s:GameState)=>s.fixtures.filter(f=>f.result&&mine(s,f)).sort((a,b)=>a.day-b.day);
/** The club's current league stage (not a knockout bracket). */
function league(s:GameState,team=s.club){return s.competitions.filter(c=>c.kind!=='bracket'&&c.teams.includes(team)&&c.league===club(team)?.league).sort((a,b)=>b.start-a.start)[0];}
function standing(s:GameState,team=s.club){const c=league(s,team);if(!c)return {rank:0,teams:10};const rows=table(s,c);return {rank:rows.some(r=>r.w+r.l>0)?rows.findIndex(r=>r.team===team)+1:0,teams:Math.max(2,c.teams.length)};}
const rankBy=(ids:string[],team:string,score:(id:string)=>number)=>{const own=score(team);return 1+ids.filter(id=>id!==team&&score(id)>own).length;};
export function boardExpectation(s:GameState):BoardExpectation{
 const c=league(s),ids=c?.teams||CLUBS.filter(x=>x.league===club(s.club)?.league&&!x.guest).map(x=>x.id);
 return expectationFrom({season:String(s.year),day:dateLabel(s),teams:Math.max(2,ids.length),strengthRank:rankBy(ids,s.club,id=>strength(s,id,DEFAULT_TACTICS)),reputationRank:rankBy(ids,s.club,id=>club(id)?.rating||0),relegationSlots:1});
}
const payroll=(s:GameState)=>s.players.filter(p=>p.team===s.club).reduce((n,p)=>n+p.salary,0)+s.staff.filter(p=>p.team===s.club).reduce((n,p)=>n+p.salary,0);
export function boardObjectives(s:GameState,trust:BoardState,final?:{rank:number}):BoardObjective[]{
 const exp=trust.expectation,rank=final?.rank??standing(s).rank;
 const place:BoardObjective={id:'league',weight:.7,progress:0,status:'pending'};
 if(exp&&rank>0){place.progress=Math.max(0,Math.min(1,1-(rank-exp.rank)/Math.max(1,exp.teams-exp.rank)));
  place.status=final?(rank<=exp.rank+1?'achieved':'failed'):trust.seasonPlayed<3?'pending':rank<=exp.rank?'on-track':rank<=exp.rank+1?'pending':'at-risk';}
 return [place,{id:'cash',weight:.3,progress:s.cash>=0?1:0,status:s.sandbox||s.cash>=payroll(s)/12?'on-track':'at-risk'}];
}
/** A series as a board result: a win counts in full, a lost series that went the distance keeps a little credit. */
export function seriesResult(s:GameState,f:Fixture):BoardResult{
 const r=f.result!,won=r.winner===s.club,sets=f.home===s.club?r.score[0]:r.score[1];
 return won?{value:1,points:1}:{value:sets>0?.15:0,points:0};
}
function inputs(s:GameState,trust:BoardTrust,results:BoardResult[]):BoardInputs{
 const place=standing(s),season=s.fixtures.filter(f=>mine(s,f)).length;
 return {day:dateLabel(s),dismissible:dismissible(s),results,rank:place.rank,teams:place.teams,seasonLength:Math.max(18,season),maxPoints:1,
  finance:s.sandbox?75:{cash:s.cash,monthlyCosts:Math.max(1,payroll(s)/12)},fans:Math.max(0,Math.min(100,60+(s.fans-trust.fansBase)/Math.max(1,trust.fansBase)*250)),
  objectives:boardObjectives(s,trust),daysPerResult:6,reviewDays:28};
}
export const CRISIS_NOTE='재정 위기 단계입니다. 신뢰도를 회복할 때까지 신규 영입과 임대가 동결됩니다.';
/** Notice text. The dismissal and crisis notices say what happens in this game (job offers, what is frozen). */
export function boardNotice(e:BoardEvent){
 if(e.type==='dismissed')return {title:'이사회 · 감독 경질',body:'이사회가 예고한 최후통첩의 목표를 이루지 못해 감독직에서 경질되었습니다. 평판에 맞는 다른 팀의 제안으로 커리어를 이어 갈 수 있습니다.'};
 if(e.type==='crisis')return {title:'구단 · 재정 위기 단계',body:'최후통첩의 목표를 이루지 못해 구단이 재정 위기 단계에 들어갔습니다. '+CRISIS_NOTE.replace('재정 위기 단계입니다. ','')};
 return boardEventText(e,pointsText);
}
function report(s:GameState,events:BoardEvent[]){for(const e of events){const text=boardNotice(e);if(text)log(s,text.body);}}
function open(s:GameState,base:BoardState,extra:Partial<BoardTrust>={}):BoardTrust{
 const next=setExpectation(base,boardExpectation(s),dateLabel(s)),count=played(s).length;
 const prior=next.state as BoardTrust,state:BoardTrust={...prior,seasons:prior.seasons||[],appointed:prior.appointed||dateLabel(s),...extra,seenYear:s.year,seenPlayed:count,seasonPlayed:count,fansBase:Math.max(1,s.fans)};
 state.objectives=boardObjectives(s,state);report(s,next.events);return state;
}
/** New careers start with a fresh board; saves from before the system keep playing with a 90-day grace period. */
export function ensureBoardTrust(s:GameState):BoardTrust{
 if(s.boardTrust)return s.boardTrust;
 const level:BoardDifficulty=s.sandbox?'off':'standard',fresh=s.year===2026&&s.day===0&&!played(s).length;
 const base=fresh?createBoardState(dateLabel(s),level):legacyBoardState(dateLabel(s),62,level);
 if(!fresh&&level!=='off')log(s,'이사회 신뢰 평가 도입 · '+base.graceUntil+'까지는 단계가 나빠지지 않습니다. 홈 화면에서 난이도를 바꿀 수 있습니다.');
 return s.boardTrust=open(s,base);
}
/** Count the club's results since the last call, let the engine review, and act on a dismissal. Safe to call repeatedly. */
export function boardDay(s:GameState){
 const trust=ensureBoardTrust(s);if(trust.job||trust.stage==='dismissed')return;
 if(trust.seenYear!==s.year){s.boardTrust=open(s,trust,{appointed:trust.appointed,seasons:trust.seasons});return;}
 const all=played(s),fresh=all.slice(trust.seenPlayed).map(f=>seriesResult(s,f));
 if(!fresh.length&&dateLabel(s)<trust.nextReview)return;
 const next=stepBoard(trust,inputs(s,trust,fresh));s.boardTrust={...(next.state as BoardTrust),seenPlayed:all.length};report(s,next.events);
 if(next.events.some(e=>e.type==='dismissed'))startJobSearch(s);
}
/** End of the season, before fixtures and competitions are cleared. */
export function boardSeasonClose(s:GameState){
 const trust=ensureBoardTrust(s);if(trust.job)return;boardDay(s);const now=s.boardTrust!;if(now.job)return;
 const place=standing(s),rank=place.rank||now.expectation?.rank||Math.ceil(place.teams/2),titles=s.history.filter(h=>h.year===s.year&&h.winner===s.club);
 const domestic=titles.some(h=>s.competitions.some(c=>c.name===h.competition&&c.league===club(s.club)?.league));
 const next=closeSeason(now,{day:dateLabel(s),rank,teams:place.teams,champion:domestic,trophy:titles.length>0,objectives:boardObjectives(s,now,{rank}),dismissible:dismissible(s)});
 s.boardTrust={...(next.state as BoardTrust),seasons:[{year:s.year,rank,teams:place.teams},...now.seasons].slice(0,30)};report(s,next.events);
}
/** Start of the new season: new expectation, or fresh offers for a coach who is still between jobs. */
export function boardSeasonOpen(s:GameState){
 const trust=ensureBoardTrust(s);
 if(trust.job){trust.job={...trust.job,season:s.year,rested:true,offers:jobOffers(s,true)};log(s,trust.job.offers.length?`새 시즌 감독 제안 ${trust.job.offers.length}건이 도착했습니다. 홈 화면에서 확인하세요.`:'이번 시즌에도 감독 제안이 없습니다.');return;}
 s.boardTrust=open(s,trust,{appointed:trust.appointed,seasons:trust.seasons});
}
export function setBoardTrustDifficulty(s:GameState,value:string){
 if(!BOARD_DIFFICULTIES.includes(value as BoardDifficulty))throw Error('이사회 평가 난이도를 선택하세요.');
 const trust=ensureBoardTrust(s);if(trust.job)throw Error('새 팀에 부임한 뒤 변경할 수 있습니다.');
 const next=setBoardDifficulty(trust,value as BoardDifficulty,dateLabel(s));s.boardTrust=next.state as BoardTrust;report(s,next.events);
}
/** Standing of the coach on the job market on the clubs' rating scale: recent league places, experience, titles, minus dismissals. */
export function coachReputation(s:GameState){
 const trust=s.boardTrust,seasons=(trust?.seasons||[]).slice(0,3);
 const finish=seasons.length?seasons.reduce((n,x)=>n+(x.teams-x.rank)/Math.max(1,x.teams-1),0)/seasons.length:.4;
 const titles=s.history.filter(h=>h.winner===trust?.job?.from||h.winner===s.club).length,sacked=trust?.jobs?.length||0;
 return Math.round(Math.max(55,Math.min(80,62+finish*12+Math.min(3,(trust?.seasons.length||0))+Math.min(4,titles)-sacked*2)));
}
/** Two or three offers from clubs whose rating matches the coach's standing. After a season out the two lowest clubs always ask. */
export function jobOffers(s:GameState,rested=false):JobOffer[]{
 const trust=s.boardTrust,reputation=coachReputation(s);
 const open=CLUBS.filter(c=>!c.guest&&c.id!==s.club&&!(trust?.barred&&trust.barred.team===c.id&&s.year<trust.barred.until)&&!!league(s,c.id)).map(c=>({team:c.id,reputation:c.rating,rank:standing(s,c.id).rank})).sort((a,b)=>b.reputation-a.reputation);
 let offers=open.filter(o=>o.reputation<=reputation+1).slice(0,3);
 if(offers.length<2)offers=rested?open.slice(-2):[];
 return offers;
}
function startJobSearch(s:GameState){
 const trust=s.boardTrust!,day=dateLabel(s);
 trust.jobs=[...(trust.jobs||[]),{team:s.club,from:trust.appointed,to:day,reason:'dismissed' as const}].slice(-20);
 trust.barred={team:s.club,until:s.year+2};
 trust.job={since:day,from:s.club,season:s.year,rested:false,offers:[]};trust.job.offers=jobOffers(s);
 caretaker(s);
 log(s,trust.job.offers.length?`${nameOf(s.club)} 감독직에서 물러났습니다. 감독 제안 ${trust.job.offers.length}건이 도착했습니다. 홈 화면에서 새 팀을 선택하세요.`:`${nameOf(s.club)} 감독직에서 물러났습니다. 지금은 제안이 없어 이번 시즌은 쉬고, 다음 시즌에 새 제안을 받습니다.`);
}
/** While the coach is between jobs the old club picks its own line-up and tactics. */
export function caretaker(s:GameState){if(!s.boardTrust?.job)return;s.lineup=autoLineup(s);s.tactics=coachTactics(s);}
/** Take one of the open offers: the career continues at that club with a fresh board and the appointment grace period. */
export function acceptJobOffer(s:GameState,team:string){
 const trust=s.boardTrust,job=trust?.job;if(!trust||!job)throw Error('받은 감독 제안이 없습니다.');
 const offer=job.offers.find(o=>o.team===team),next=club(team);if(!offer||!next)throw Error('유효한 감독 제안을 선택하세요.');
 const old=job.from;delete s.matchUndo;
 // The office, money, facilities, sponsor and supporters belong to the club, not to the coach.
 s.club=team;s.cash=next.cash;s.facilities={training:1,analysis:1,academy:1,wellness:1};s.sponsor=null;s.fame=50;s.fans=70000;s.transactions=[];s.loanRequests=[];
 delete s.board;delete s.stadium;delete s.finance;delete s.staffPolicy;s.scoutingAffiliations=[];s.empireCapitalBasis=s.cash;if(s.managerFeatures)s.managerFeatures.affiliations=[];
 ensureFinance(s);s.tactics=clone(DEFAULT_TACTICS);s.lineup=autoLineup(s);
 s.boardTrust=open(s,createBoardState(dateLabel(s),trust.difficulty),{jobs:trust.jobs,barred:trust.barred,seasons:trust.seasons,appointed:dateLabel(s)});
 log(s,`${next.name} 감독으로 부임했습니다. 이전 팀: ${nameOf(old)}.`);
}
export function boardTrustView(s:GameState){
 const trust=s.boardTrust;if(!trust)return null;
 return {...boardOutlook(trust,dateLabel(s)),owner:!dismissible(s),objectives:trust.objectives,log:trust.log,legacy:trust.grace==='legacy'&&dateLabel(s)<trust.graceUntil,
  job:trust.job?{since:trust.job.since,rested:trust.job.rested,from:nameOf(trust.job.from),offers:trust.job.offers.map(o=>({...o,name:nameOf(o.team)}))}:undefined,
  reputation:coachReputation(s),jobs:(trust.jobs||[]).map(j=>({...j,name:nameOf(j.team)}))};
}
/** Owner careers are never dismissed: while the board is in the crisis stage, lenders freeze new signings. */
export const financialCrisis=(s:GameState)=>s.boardTrust?.stage==='crisis'&&!s.sandbox;
