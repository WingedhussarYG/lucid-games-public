// Racing adapter for the shared board confidence engine (lib/board-confidence.ts).
// It turns finished Grand Prix rounds, the constructors' table, money and objectives into engine inputs and applies
// what the engine decides: paddock news, dismissal into the job search (team principal careers), or the financial
// crisis stage for owners. The team is fixed in this game, so a dismissed principal continues through job offers.
import {type BoardState,type BoardDifficulty,type BoardEvent,type BoardInputs,type BoardObjective,type BoardExpectation,type BoardResult,
 createBoardState,legacyBoardState,expectationFrom,setExpectation,stepBoard,closeSeason,setBoardDifficulty,boardOutlook,boardEventText,BOARD_DIFFICULTIES} from './board-confidence';
import type {Game,Team} from './types';
import {CAP} from './data';
import {news,teamOf,teamRanking,money} from './common';

export type JobOffer={team:string;reputation:number;rank:number};
/** Between jobs: offers stay open for the season, the old team runs under a caretaker and time may pass. */
export type JobSearch={since:string;from:string;season:number;offers:JobOffer[];rested:boolean};
export type PastJob={team:string;from:string;to:string;reason:'dismissed'};
export type BoardTrust=BoardState&{
 /** Season the counters belong to and how many of its rounds were already counted. */
 seenYear:number;seenRound:number;
 job?:JobSearch;jobs?:PastJob[];
 /** The team that dismissed the principal makes no offer until this season. */
 barred?:{team:string;until:number};
};
export const OBJECTIVE_LABEL:Record<string,string>={standing:'컨스트럭터 순위',cap:'비용 상한 준수',cash:'운영 자금 유지'};
export const pointsText=(n:number|string)=>`평가 점수 ${n}점`;
const dismissible=(g:Game)=>g.career.mode==='manager';
export const jobSearch=(g:Game)=>g.boardTrust?.job;
const carScore=(t:Team)=>t.car.aero*.32+t.car.chassis*.25+t.car.power*.3+t.car.reliability*.13;
const pace=(g:Game,t:Team)=>{const ds=t.drivers.map(id=>g.drivers.find(d=>d.id===id)).filter(Boolean);return ds.length?ds.reduce((n,d)=>n+d!.pace,0)/ds.length:60;};
const rankBy=(g:Game,team:string,score:(t:Team)=>number)=>{const own=score(g.teams.find(t=>t.id===team)!);return 1+g.teams.filter(t=>t.id!==team&&score(t)>own).length;};

/** Pre-season expectation from car and driver strength and the team's standing in the paddock. */
export function boardExpectation(g:Game):BoardExpectation{
 return expectationFrom({season:String(g.year),day:g.day,teams:g.teams.length,strengthRank:rankBy(g,g.teamId,t=>carScore(t)*.8+pace(g,t)*.2),reputationRank:rankBy(g,g.teamId,t=>t.reputation),relegationSlots:1});
}
const standing=(g:Game)=>teamRanking(g).findIndex(t=>t.id===g.teamId)+1;
const monthlyCosts=(g:Game)=>{const t=teamOf(g);return Math.max(1,(g.drivers.filter(d=>d.team===t.id).reduce((n,d)=>n+d.salary,0)+t.hiredResearch*135000+12e6)/12);};
export function boardObjectives(g:Game,trust:BoardState,final?:{rank:number}):BoardObjective[]{
 const exp=trust.expectation,rank=final?.rank??(g.round>0?standing(g):0),t=teamOf(g);
 const place:BoardObjective={id:'standing',weight:.6,progress:0,status:'pending'};
 if(exp&&rank>0){place.progress=Math.max(0,Math.min(1,1-(rank-exp.rank)/Math.max(1,exp.teams-exp.rank)));
  place.status=final?(rank<=exp.rank+1?'achieved':'failed'):trust.seasonPlayed<3?'pending':rank<=exp.rank?'on-track':rank<=exp.rank+1?'pending':'at-risk';}
 const sandbox=g.career.sandbox;
 return [place,
  {id:'cap',weight:.2,progress:Math.min(1,CAP/Math.max(1,t.capSpent)),status:sandbox||t.capSpent<=CAP*.97?'on-track':t.capSpent<=CAP?'at-risk':'failed'},
  {id:'cash',weight:.2,progress:t.budget>=0?1:0,status:sandbox||t.budget>=monthlyCosts(g)?'on-track':'at-risk'}];
}
/** One finished round as a board result: the team's place among the teams on that weekend (race and sprint points, then best finish). */
export function roundResult(g:Game,index:number,team=g.teamId):BoardResult|null{
 const round=g.calendar[index];if(!round?.results?.race)return null;
 const rows=g.teams.map(t=>{let points=0,best=99;for(const list of [round.results.race,round.results.sprint])for(const r of list||[])if(r.team===t.id){points+=r.points;if(r.classified)best=Math.min(best,r.position);}return {id:t.id,points,best};}).sort((a,b)=>b.points-a.points||a.best-b.best);
 const place=rows.findIndex(r=>r.id===team);if(place<0)return null;
 const value=.72-.44*place/Math.max(1,rows.length-1);
 return {value,points:Math.round(value*100)/10};
}
function inputs(g:Game,trust:BoardTrust,results:BoardResult[]):BoardInputs{
 const t=teamOf(g);
 return {day:g.day,dismissible:dismissible(g),results,rank:g.round>0?standing(g):0,teams:g.teams.length,seasonLength:Math.max(10,g.calendar.length),maxPoints:10,
  finance:g.career.sandbox?75:{cash:t.budget,monthlyCosts:monthlyCosts(g),overBudget:Math.max(0,(t.capSpent-CAP)/CAP)},objectives:boardObjectives(g,trust),daysPerResult:14,reviewDays:28};
}
export const CRISIS_NOTE='재정 위기 단계입니다. 신뢰도를 회복할 때까지 시설 확충과 차세대 차량 제작이 동결됩니다.';
/** Notice text. The dismissal and crisis notices say what happens in this game (job offers, what is frozen). */
export function boardNotice(e:BoardEvent){
 if(e.type==='dismissed')return {title:'이사회 · 감독 경질',body:'이사회가 예고한 최후통첩의 목표를 이루지 못해 감독직에서 경질되었습니다. 평판에 맞는 다른 팀의 제안으로 커리어를 이어 갈 수 있습니다.'};
 if(e.type==='crisis')return {title:'구단 · 재정 위기 단계',body:'최후통첩의 목표를 이루지 못해 구단이 재정 위기 단계에 들어갔습니다. '+CRISIS_NOTE.replace('재정 위기 단계입니다. ','')};
 const text=boardEventText(e,pointsText);return text&&{title:text.title,body:text.body.replace(/(\d+)경기에서/,'$1라운드에서')};
}
function report(g:Game,events:BoardEvent[]){for(const e of events){const text=boardNotice(e);if(text)news(g,text.body);}}
function open(g:Game,base:BoardState,extra:Partial<BoardTrust>={}):BoardTrust{
 const next=setExpectation(base,boardExpectation(g),g.day),state={...(next.state as BoardTrust),...extra,seenYear:g.year,seenRound:g.round,seasonPlayed:g.round};
 state.objectives=boardObjectives(g,state);report(g,next.events);return state;
}
/** New careers start with a fresh board; saves from before the system keep playing with a 90-day grace period. */
export function ensureBoardTrust(g:Game):BoardTrust{
 if(g.boardTrust)return g.boardTrust;
 const level:BoardDifficulty=g.career.sandbox?'off':'standard',fresh=g.career.joined===g.day&&g.round===0&&!g.career.history.length;
 const base=fresh?createBoardState(g.day,level):legacyBoardState(g.day,62,level);
 if(!fresh&&level!=='off')news(g,'이사회 신뢰 평가 도입 · '+base.graceUntil+'까지는 단계가 나빠지지 않습니다. 인사·사업실에서 난이도를 바꿀 수 있습니다.');
 return g.boardTrust=open(g,base);
}
/** Count rounds finished since the last call, let the engine review, and act on a dismissal. Safe to call any number of times a day. */
export function boardDay(g:Game){
 const trust=ensureBoardTrust(g);if(trust.job||trust.stage==='dismissed')return;
 if(trust.seenYear!==g.year){g.boardTrust=open(g,trust);return;}
 const results:BoardResult[]=[];let seen=trust.seenRound;
 while(seen<g.round){const r=roundResult(g,seen);if(r)results.push(r);seen++;}
 if(!results.length&&g.day<trust.nextReview)return;
 const next=stepBoard(trust,inputs(g,trust,results));g.boardTrust={...(next.state as BoardTrust),seenRound:seen};report(g,next.events);
 if(next.events.some(e=>e.type==='dismissed'))startJobSearch(g);
}
/** End of the season, before the year changes. */
export function boardSeasonClose(g:Game,rank:number){
 const trust=ensureBoardTrust(g);if(trust.job)return;boardDay(g);const now=g.boardTrust!;if(now.job)return;
 const next=closeSeason(now,{day:g.day,rank,teams:g.teams.length,champion:rank===1,objectives:boardObjectives(g,now,{rank}),dismissible:dismissible(g)});
 g.boardTrust={...(next.state as BoardTrust)};report(g,next.events);
}
/** Start of the new season: new expectation, or fresh offers for a principal who is still between jobs. */
export function boardSeasonOpen(g:Game){
 const trust=ensureBoardTrust(g);
 if(trust.job){trust.job={...trust.job,season:g.year,rested:true,offers:jobOffers(g,true)};news(g,trust.job.offers.length?`새 시즌 감독 제안 ${trust.job.offers.length}건이 도착했습니다. 인사·사업실에서 확인하세요.`:'이번 시즌에도 감독 제안이 없습니다.');return;}
 g.boardTrust=open(g,trust);
}
export function setBoardTrustDifficulty(g:Game,value:string){
 if(!BOARD_DIFFICULTIES.includes(value as BoardDifficulty))throw Error('이사회 평가 난이도를 선택하세요.');
 const trust=ensureBoardTrust(g);if(trust.job)throw Error('새 팀에 부임한 뒤 변경할 수 있습니다.');
 const next=setBoardDifficulty(trust,value as BoardDifficulty,g.day);g.boardTrust=next.state as BoardTrust;report(g,next.events);
}
/** Standing of the principal on the job market, 0–100: recent finishes against the field, experience, minus dismissals. */
export function principalReputation(g:Game){
 const seasons=g.career.history.slice(0,3),teams=g.teams.length;
 const finish=seasons.length?seasons.reduce((n,h)=>n+(teams-h.position)/Math.max(1,teams-1),0)/seasons.length:.4;
 const titles=g.career.history.filter(h=>h.position===1).length,sacked=g.boardTrust?.jobs?.length||0;
 return Math.round(Math.max(40,Math.min(98,62+finish*30+Math.min(6,g.career.history.length*1.5)+titles*3-sacked*4)));
}
/** Two or three offers from teams whose standing matches the principal's. After a season out the two lowest teams always ask. */
export function jobOffers(g:Game,rested=false):JobOffer[]{
 const trust=g.boardTrust,reputation=principalReputation(g),table=teamRanking(g);
 const open=g.teams.filter(t=>t.id!==g.teamId&&!(trust?.barred&&trust.barred.team===t.id&&g.year<trust.barred.until)).map(t=>({team:t.id,reputation:t.reputation,rank:table.findIndex(x=>x.id===t.id)+1})).sort((a,b)=>b.reputation-a.reputation);
 let offers=open.filter(o=>o.reputation<=reputation+4).slice(0,3);
 if(offers.length<2)offers=rested?open.slice(-2):[];
 return offers;
}
function startJobSearch(g:Game){
 const trust=g.boardTrust!,old=teamOf(g);
 trust.jobs=[...(trust.jobs||[]),{team:old.id,from:g.career.joined,to:g.day,reason:'dismissed' as const}].slice(-20);
 trust.barred={team:old.id,until:g.year+2};
 trust.job={since:g.day,from:old.id,season:g.year,rested:false,offers:[]};trust.job.offers=jobOffers(g);
 news(g,trust.job.offers.length?`${old.name} 감독직에서 물러났습니다. 감독 제안 ${trust.job.offers.length}건이 도착했습니다. 인사·사업실에서 새 팀을 선택하세요.`:`${old.name} 감독직에서 물러났습니다. 지금은 제안이 없어 이번 시즌은 쉬고, 다음 시즌 개막 전에 새 제안을 받습니다.`);
}
/** Take one of the open offers: the career continues at that team with a fresh board and the appointment grace period. */
export function acceptJobOffer(g:Game,team:string,rebuild:(g:Game)=>void){
 const trust=g.boardTrust,job=trust?.job;if(!trust||!job)throw Error('받은 감독 제안이 없습니다.');
 if(g.weekend&&g.weekend.stage!=='complete')throw Error('레이스 주말을 마친 뒤 부임하세요.');
 const offer=job.offers.find(o=>o.team===team),next=g.teams.find(t=>t.id===team);if(!offer||!next)throw Error('유효한 감독 제안을 선택하세요.');
 const old=g.teams.find(t=>t.id===job.from);
 g.teamId=team;g.career.joined=g.day;g.career.principal=g.staff.find(s=>s.team===team&&s.role==='principal')?.id??'';
 g.ledger=[];g.training={focus:'recovery',lastDay:g.day};
 rebuild(g);
 const base=createBoardState(g.day,trust.difficulty);
 g.boardTrust=open(g,base,{jobs:trust.jobs,barred:trust.barred});
 news(g,`${next.name} 감독으로 부임했습니다.${old?` 이전 팀: ${old.name}.`:''} 드라이버 운영 예산 ${money(next.managementBudget)}.`);
}
export type BoardTrustView=ReturnType<typeof boardOutlook>&{owner:boolean;objectives:BoardObjective[];log:BoardEvent[];legacy:boolean;
 job?:{since:string;rested:boolean;offers:(JobOffer&{name:string})[];from:string};reputation:number;jobs:(PastJob&{name:string})[]};
export function boardTrustView(g:Game):BoardTrustView|null{
 const trust=g.boardTrust;if(!trust)return null;
 const name=(id:string)=>g.teams.find(t=>t.id===id)?.name||id;
 return {...boardOutlook(trust,g.day),owner:!dismissible(g),objectives:trust.objectives,log:trust.log,legacy:trust.grace==='legacy'&&g.day<trust.graceUntil,
  job:trust.job?{since:trust.job.since,rested:trust.job.rested,from:name(trust.job.from),offers:trust.job.offers.map(o=>({...o,name:name(o.team)}))}:undefined,
  reputation:principalReputation(g),jobs:(trust.jobs||[]).map(j=>({...j,name:name(j.team)}))};
}
/** Owner careers are never dismissed: while the board is in the crisis stage, lenders freeze new buildings and the next car. */
export const financialCrisis=(g:Game)=>g.boardTrust?.stage==='crisis';

/** View for the screen; a save from before the system shows what its first step will set up, without changing the save. */
export function boardTrustPreview(g:Game):BoardTrustView|null{if(g.boardTrust)return boardTrustView(g);const copy=JSON.parse(JSON.stringify(g)) as Game;ensureBoardTrust(copy);return boardTrustView(copy);}
