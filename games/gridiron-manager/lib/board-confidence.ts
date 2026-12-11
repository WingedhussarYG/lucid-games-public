// Board confidence engine. Sport-agnostic, pure functions, no imports: copy this one file into another game.
//
// HOW A GAME USES IT (interface summary)
//  1. Keep one BoardState per job in the save (optional field; `createBoardState` gives the default,
//     `legacyBoardState` converts an old 0–100 confidence number and grants a grace period).
//  2. Before a season: `expectationFrom({teams,strengthRank,reputationRank,...})` → `setExpectation(state,exp,day)`.
//  3. After every result (and on quiet days if you like): `stepBoard(state,inputs)` → {state,events}.
//     It adds the new results, recomputes the four factors (performance 50, finance 20, fans 15, objectives 15),
//     moves the score a limited step towards the weighted target and, on review days, changes the stage.
//  4. At the end of a season: `closeSeason(state,{day,rank,teams,champion,promoted,relegated})`.
//  5. Show `boardOutlook(state)` on screen (stage, factor contributions, next review, what happens next) and
//     turn each returned event into news with `boardEventText(event)` (Korean source strings; translate by catalogue).
//  6. When an event of type 'dismissed' arrives, end the job in the game's own way (unemployed flow, job history).
//     Modes where the user cannot be sacked pass `dismissible:false`: the last stage is then 'crisis' and the game
//     applies its own financial-crisis measures while `state.stage==='crisis'`.
//
// GUARANTEES
//  - A stage only ever moves one step per review, and dismissal can only follow an expired ultimatum
//    whose deadline and target were announced. Nothing happens without a prior notice event.
//  - Difficulty 'off' keeps scoring for display but never leaves 'stable'.
//  - No randomness and no clock: same state + same inputs → same output.

export type BoardDifficulty='off'|'lenient'|'standard'|'strict';
export type BoardStage='stable'|'observe'|'vote'|'ultimatum'|'dismissed'|'crisis';
export type BoardFactor='performance'|'finance'|'fans'|'objectives';
export type BoardBand='title'|'contend'|'upper'|'mid'|'survive'|'promotion';
export type BoardGrace=''|'appointed'|'legacy'|'season'|'trophy'|'promotion'|'reprieve';
export type ObjectiveStatus='pending'|'on-track'|'at-risk'|'achieved'|'failed';

export const BOARD_DIFFICULTIES:BoardDifficulty[]=['off','lenient','standard','strict'];
export const BOARD_WEIGHTS:Record<BoardFactor,number>={performance:.5,finance:.2,fans:.15,objectives:.15};
export const BOARD_FACTORS:BoardFactor[]=['performance','finance','fans','objectives'];

/** Expected finish for the season. `season` is any stable label (year or id). */
export type BoardExpectation={season:string;teams:number;rank:number;band:BoardBand;setOn:string};
export type BoardObjective={id:string;weight:number;status:ObjectiveStatus;progress:number};
/** Earn `target` points in the next `matches` results, by `deadline` at the latest. */
export type BoardUltimatum={issued:string;deadline:string;matches:number;target:number;basePlayed:number;basePoints:number};
export type BoardEventType='stage'|'ultimatum-set'|'ultimatum-met'|'ultimatum-failed'|'dismissed'|'crisis'|'crisis-over'|'grace'|'expectation'|'difficulty'|'season';
export type BoardEvent={day:string;type:BoardEventType;from?:BoardStage;to?:BoardStage;score:number;
 /** Numbers and labels the news text needs (thresholds, dates, targets). */
 data?:Record<string,number|string>};
export type BoardState={
 version:1;difficulty:BoardDifficulty;
 /** 0–100, what the screen shows. */
 score:number;stage:BoardStage;stageSince:string;
 /** Reviews spent in the current stage. */
 reviews:number;
 factors:Record<BoardFactor,number>;
 expectation:BoardExpectation|null;objectives:BoardObjective[];
 graceUntil:string;grace:BoardGrace;
 lastReview:string;nextReview:string;
 ultimatum:BoardUltimatum|null;
 /** Results and points counted during this job (never reset by a new season). */
 played:number;points:number;
 /** Results of the current season only. */
 seasonPlayed:number;
 /** Last results, newest last, each 0–1. */
 recent:number[];
 log:BoardEvent[];
};
/** One result. `value` is 0–1 (football: win 1, draw 0.4, loss 0; win/loss sports: 1 or 0; racing: finish quality). */
export type BoardResult={value:number;points:number};
export type BoardFinance={
 /** Cash the club can spend now. */
 cash:number;
 /** Fixed outgoings for one month (wages, upkeep). */
 monthlyCosts:number;
 /** Profit or loss so far this season, if known. */
 seasonNet?:number;
 /** 0–1: how far the wage bill is over its budget (0 = within budget). */
 overBudget?:number};
export type BoardInputs={
 day:string;
 /** false in modes where the user cannot be sacked (owner): the last stage becomes 'crisis'. */
 dismissible:boolean;
 /** Results since the previous call. */
 results:BoardResult[];
 /** Current standing. `rank` 1 = first. Pass rank 0 when there is no table yet. */
 rank:number;teams:number;
 /** Results in one full season (38 for a 20-club double round robin). */
 seasonLength:number;
 /** Most points one result can give (football 3, win/loss sports 1). */
 maxPoints:number;
 /** Either raw money figures or a ready 0–100 score. */
 finance:BoardFinance|number;
 /** 0–100 if the game tracks supporters; omit to derive it from results. */
 fans?:number;
 objectives?:BoardObjective[];
 /** Average days between results; used for ultimatum deadlines. Default 7. */
 daysPerResult?:number;
 /** Days between reviews. Default 28. */
 reviewDays?:number;
};
export type BoardSeasonEnd={day:string;rank:number;teams:number;champion?:boolean;promoted?:boolean;relegated?:boolean;trophy?:boolean;objectives?:BoardObjective[];dismissible:boolean};

type Rules={observe:number;vote:number;ultimatum:number;recover:number;up:number;down:number;appointed:number;season:number;trophy:number;matches:number;target:number};
const RULES:Record<Exclude<BoardDifficulty,'off'>,Rules>={
 // observe/vote/ultimatum: score below which the stage may worsen. recover: margin above a threshold to improve.
 // up/down: largest score change per result. appointed/trophy: grace days. season: share of the season with no escalation.
 // matches: ultimatum length as a share of the season. target: share of the expected points that must be earned.
 lenient:{observe:42,vote:33,ultimatum:25,recover:6,up:4,down:3,appointed:150,season:.2,trophy:300,matches:.21,target:.75},
 standard:{observe:48,vote:40,ultimatum:32,recover:7,up:3.5,down:4,appointed:100,season:.15,trophy:240,matches:.16,target:.9},
 strict:{observe:54,vote:46,ultimatum:38,recover:8,up:3,down:5,appointed:60,season:.1,trophy:150,matches:.13,target:1},
};
const LEGACY_GRACE=90,REPRIEVE_GRACE=42,LOG_LIMIT=40,RECENT=8;
const clamp=(n:number,lo=0,hi=100)=>Math.max(lo,Math.min(hi,n));
const round1=(n:number)=>Math.round(n*10)/10;
const mean=(a:number[])=>a.length?a.reduce((s,x)=>s+x,0)/a.length:0;
/** Add days to a YYYY-MM-DD date (UTC, no local clock involved). */
export function boardAddDays(day:string,days:number){return new Date(Date.parse(day+'T12:00:00Z')+Math.round(days)*86400000).toISOString().slice(0,10);}
export const boardRules=(d:BoardDifficulty)=>d==='off'?null:RULES[d];
const later=(a:string,b:string)=>a>b?a:b;
const push=(s:BoardState,e:BoardEvent)=>{s.log=[...s.log,e].slice(-LOG_LIMIT);return e;};

/** New job. Appointment grace starts on `day`. */
export function createBoardState(day:string,difficulty:BoardDifficulty='standard',score=62):BoardState{
 const rules=boardRules(difficulty);
 return {version:1,difficulty,score:clamp(score),stage:'stable',stageSince:day,reviews:0,factors:{performance:60,finance:70,fans:60,objectives:60},expectation:null,objectives:[],
  graceUntil:rules?boardAddDays(day,rules.appointed):day,grace:rules?'appointed':'',lastReview:day,nextReview:boardAddDays(day,28),ultimatum:null,played:0,points:0,seasonPlayed:0,recent:[],log:[]};
}
/** Old save with only a 0–100 number: keep the number, start in 'stable', grant a 90-day grace period. */
export function legacyBoardState(day:string,confidence:number,difficulty:BoardDifficulty='standard'):BoardState{
 const s=createBoardState(day,difficulty,Number.isFinite(confidence)?confidence:62);
 s.graceUntil=difficulty==='off'?day:boardAddDays(day,LEGACY_GRACE);s.grace=difficulty==='off'?'':'legacy';
 push(s,{day,type:'grace',score:s.score,data:{reason:'legacy',until:s.graceUntil}});return s;
}
/**
 * Expected finish from squad strength and club standing. Ranks are 1-based positions among `teams` clubs.
 * `promoted` clubs are expected two places lower. `promotionSlots` > 0 marks a division with promotion.
 */
export function expectationFrom(o:{season:string;day:string;teams:number;strengthRank:number;reputationRank:number;promoted?:boolean;promotionSlots?:number;relegationSlots?:number}):BoardExpectation{
 const teams=Math.max(2,o.teams),raw=.6*o.strengthRank+.4*o.reputationRank+(o.promoted?2:0),rank=Math.round(clamp(raw,1,teams)),share=(rank-1)/(teams-1);
 const down=o.relegationSlots??Math.max(1,Math.round(teams*.15));
 const band:BoardBand=o.promotionSlots&&rank<=o.promotionSlots+2?'promotion':rank<=Math.max(1,Math.round(teams*.1))?'title':share<=.28?'contend':share<=.5?'upper':rank<=teams-down-2?'mid':'survive';
 return {season:o.season,teams,rank,band,setOn:o.day};
}
/** Mean result value a club with this expectation should produce (0.72 for the favourite, 0.28 for the weakest). */
export function expectedValue(e:BoardExpectation|null){return e?.72-.44*(e.rank-1)/Math.max(1,e.teams-1):.5;}
/** Start of a season: store the expectation, reset season counters and block escalation for the first part of it. */
export function setExpectation(state:BoardState,e:BoardExpectation,day:string):{state:BoardState;events:BoardEvent[]}{
 const s:BoardState={...state,expectation:e,seasonPlayed:0,log:[...state.log]};
 const ev=push(s,{day,type:'expectation',score:s.score,data:{rank:e.rank,teams:e.teams,band:e.band,season:e.season}});
 return {state:s,events:s.difficulty==='off'?[]:[ev]};
}
export function setBoardDifficulty(state:BoardState,difficulty:BoardDifficulty,day:string):{state:BoardState;events:BoardEvent[]}{
 if(state.difficulty===difficulty)return {state,events:[]};
 const s:BoardState={...state,difficulty,log:[...state.log]};
 if(difficulty==='off'){if(s.stage!=='dismissed'){s.stage='stable';s.stageSince=day;s.reviews=0;}s.ultimatum=null;s.grace='';s.graceUntil=day;}
 const ev=push(s,{day,type:'difficulty',score:s.score,data:{difficulty}});return {state:s,events:[ev]};
}

function financeScore(f:BoardFinance|number){
 if(typeof f==='number')return clamp(f);
 const costs=Math.max(1,f.monthlyCosts),runway=f.cash/costs;
 let score=f.cash<0?clamp(25+runway*10,0,25):clamp(40+runway*5,40,90);
 if(f.seasonNet!==undefined)score+=clamp(f.seasonNet/(costs*12)*40,-20,10);
 score-=clamp((f.overBudget||0),0,1)*60;
 return clamp(score);
}
function objectiveScore(list:BoardObjective[]){
 const value={achieved:100,'on-track':75,pending:60,'at-risk':35,failed:5} as const;
 const weight=list.reduce((n,o)=>n+Math.max(0,o.weight),0);
 return weight?list.reduce((n,o)=>n+Math.max(0,o.weight)*value[o.status],0)/weight:60;
}
/** The four factor scores (0–100) for the current inputs. Exported for previews and tests. */
export function boardFactors(state:BoardState,i:BoardInputs):Record<BoardFactor,number>{
 const e=state.expectation,expected=expectedValue(e),recent=state.recent,form=recent.length?mean(recent.slice(-RECENT)):expected;
 const gap=e&&i.rank>0?(e.rank-i.rank)/Math.max(1,i.teams-1):0;
 const rankScore=clamp(62+110*gap),formScore=clamp(62+130*(form-expected));
 const progress=state.seasonPlayed/Math.max(1,i.seasonLength),w=i.rank>0?clamp(progress*2.2,.15,.7):0;
 const performance=state.seasonPlayed<3&&recent.length<3?60*.5+(w*rankScore+(1-w)*formScore)*.5:w*rankScore+(1-w)*formScore;
 const fans=i.fans!==undefined?clamp(i.fans):clamp(55+90*(mean(recent.slice(-5).length?recent.slice(-5):[expected])-expected*.9)+25*gap);
 return {performance:round1(performance),finance:round1(financeScore(i.finance)),fans:round1(fans),objectives:round1(objectiveScore(i.objectives||state.objectives))};
}
export function boardTarget(f:Record<BoardFactor,number>){return BOARD_FACTORS.reduce((n,k)=>n+f[k]*BOARD_WEIGHTS[k],0);}

function setStage(s:BoardState,to:BoardStage,day:string,events:BoardEvent[],data?:Record<string,number|string>){
 const from=s.stage;s.stage=to;s.stageSince=day;s.reviews=0;
 events.push(push(s,{day,type:'stage',from,to,score:round1(s.score),data}));
}
function issueUltimatum(s:BoardState,i:BoardInputs,rules:Rules,events:BoardEvent[]){
 const matches=Math.max(4,Math.round(i.seasonLength*rules.matches)),perResult=expectedValue(s.expectation)*i.maxPoints;
 const target=Math.max(1,Math.ceil(matches*perResult*rules.target)),deadline=boardAddDays(i.day,matches*(i.daysPerResult||7)*1.6+14);
 s.ultimatum={issued:i.day,deadline,matches,target,basePlayed:s.played,basePoints:s.points};
 events.push(push(s,{day:i.day,type:'ultimatum-set',score:round1(s.score),data:{matches,target,deadline,final:i.dismissible?'dismissal':'crisis'}}));
}
function resolveUltimatum(s:BoardState,i:BoardInputs,rules:Rules,events:BoardEvent[]){
 const u=s.ultimatum;if(!u||s.stage!=='ultimatum')return;
 const played=s.played-u.basePlayed,points=s.points-u.basePoints;
 const full=played>=u.matches,expired=i.day>=u.deadline;
 if(points>=u.target){finish(true,played,points);return;}
 if(!full&&!expired)return;
 // The deadline passed with too few results (off-season): judge pro rata from half the matches, otherwise wait a month.
 if(!full&&played<Math.ceil(u.matches/2)){s.ultimatum={...u,deadline:boardAddDays(i.day,30)};return;}
 finish(points>=Math.ceil(u.target*Math.min(1,played/u.matches)),played,points);
 function finish(met:boolean,played:number,points:number){
  s.ultimatum=null;
  if(met){
   events.push(push(s,{day:i.day,type:'ultimatum-met',score:round1(s.score),data:{played,points,target:u!.target}}));
   s.score=Math.max(s.score,rules.vote+rules.recover);s.graceUntil=later(s.graceUntil,boardAddDays(i.day,REPRIEVE_GRACE));s.grace='reprieve';
   setStage(s,'observe',i.day,events,{until:s.graceUntil});return;
  }
  events.push(push(s,{day:i.day,type:'ultimatum-failed',score:round1(s.score),data:{played,points,target:u!.target}}));
  if(i.dismissible){setStage(s,'dismissed',i.day,events);events.push(push(s,{day:i.day,type:'dismissed',score:round1(s.score)}));}
  else{setStage(s,'crisis',i.day,events);events.push(push(s,{day:i.day,type:'crisis',score:round1(s.score)}));}
 }
}
function review(s:BoardState,i:BoardInputs,rules:Rules,events:BoardEvent[]){
 s.lastReview=i.day;s.nextReview=boardAddDays(i.day,i.reviewDays||28);s.reviews++;
 const early=s.seasonPlayed<Math.ceil(i.seasonLength*rules.season),grace=i.day<s.graceUntil||early;
 if(i.day>=s.graceUntil&&s.grace)s.grace='';
 const next={next:s.nextReview};
 if(s.stage==='stable'){if(s.score<rules.observe&&!grace)setStage(s,'observe',i.day,events,{...next,threshold:rules.vote});}
 else if(s.stage==='observe'){
  if(s.score>=rules.observe+rules.recover)setStage(s,'stable',i.day,events);
  else if(s.score<rules.vote&&!grace)setStage(s,'vote',i.day,events,{...next,threshold:rules.ultimatum});
 }else if(s.stage==='vote'){
  if(s.score>=rules.vote+rules.recover)setStage(s,'observe',i.day,events,{...next,threshold:rules.vote});
  // Two reviews in a row without recovering also lead to an ultimatum.
  else if((s.score<rules.ultimatum||s.reviews>=2&&s.score<rules.vote)&&!grace){setStage(s,'ultimatum',i.day,events);issueUltimatum(s,i,rules,events);}
 }else if(s.stage==='ultimatum'){
  if(s.score>=rules.observe){s.ultimatum=null;events.push(push(s,{day:i.day,type:'ultimatum-met',score:round1(s.score),data:{recovered:1}}));setStage(s,'observe',i.day,events,{...next,threshold:rules.vote});}
 }else if(s.stage==='crisis'){
  if(s.score>=rules.vote+rules.recover){events.push(push(s,{day:i.day,type:'crisis-over',score:round1(s.score)}));setStage(s,'observe',i.day,events,{...next,threshold:rules.vote});}
 }
}
/**
 * Main step. Call after each result (inputs.results holds the new ones) or on a quiet day with an empty list.
 * Returns the next state and the events that happened (stage changes, ultimatum, dismissal). Does not mutate `state`.
 */
export function stepBoard(state:BoardState,i:BoardInputs):{state:BoardState;events:BoardEvent[]}{
 if(state.stage==='dismissed')return {state,events:[]};
 const s:BoardState={...state,factors:{...state.factors},recent:[...state.recent],log:[...state.log],ultimatum:state.ultimatum?{...state.ultimatum}:null,objectives:i.objectives?i.objectives.map(o=>({...o})):state.objectives};
 const events:BoardEvent[]=[],rules=boardRules(s.difficulty)||RULES.standard;
 for(const r of i.results){s.played++;s.seasonPlayed++;s.points+=r.points;s.recent.push(clamp(r.value,0,1));}
 s.recent=s.recent.slice(-RECENT);
 s.factors=boardFactors(s,i);
 const target=boardTarget(s.factors),steps=i.results.length||(i.day>=s.nextReview?1:0);
 const delta=clamp(target-s.score,-rules.down*steps,rules.up*steps);
 s.score=round1(clamp(s.score+delta));
 if(s.difficulty==='off'){if(i.day>=s.nextReview){s.lastReview=i.day;s.nextReview=boardAddDays(i.day,i.reviewDays||28);}return {state:s,events};}
 resolveUltimatum(s,i,rules,events);
 if(s.stage!=='dismissed'&&i.day>=s.nextReview)review(s,i,rules,events);
 return {state:s,events};
}
/**
 * End of a season. A title, trophy or promotion restores 'stable' and protects the manager; otherwise the final
 * rank is judged like a review (one stage at most). Call before `setExpectation` for the next season.
 */
export function closeSeason(state:BoardState,e:BoardSeasonEnd):{state:BoardState;events:BoardEvent[]}{
 if(state.stage==='dismissed')return {state,events:[]};
 const s:BoardState={...state,factors:{...state.factors},log:[...state.log],ultimatum:state.ultimatum?{...state.ultimatum}:null,objectives:e.objectives?e.objectives.map(o=>({...o})):state.objectives},events:BoardEvent[]=[];
 const rules=boardRules(s.difficulty),exp=s.expectation,gap=exp?(exp.rank-e.rank)/Math.max(1,e.teams-1):0;
 const bonus=(e.champion?18:0)+(e.promoted?15:0)+(e.trophy&&!e.champion?8:0)+clamp(gap*40,-14,12)-(e.relegated?14:0);
 s.score=round1(clamp(s.score+bonus));
 events.push(push(s,{day:e.day,type:'season',score:s.score,data:{rank:e.rank,expected:exp?.rank||0,teams:e.teams,champion:e.champion?1:0,promoted:e.promoted?1:0,relegated:e.relegated?1:0}}));
 if(!rules)return {state:s,events:[]};
 if(e.champion||e.promoted||e.trophy){
  s.graceUntil=later(s.graceUntil,boardAddDays(e.day,rules.trophy));s.grace=e.promoted&&!e.champion?'promotion':'trophy';s.ultimatum=null;
  if(s.stage!=='stable')setStage(s,'stable',e.day,events);
  events.push(push(s,{day:e.day,type:'grace',score:s.score,data:{reason:s.grace,until:s.graceUntil}}));
 }else if(s.stage==='stable'&&s.score<rules.observe&&e.day>=s.graceUntil){
  // A poor season is announced now, so the first review of the new season is not a surprise.
  setStage(s,'observe',e.day,events,{next:s.nextReview,threshold:rules.vote});
 }
 return {state:s,events};
}

export type BoardOutlook={
 score:number;stage:BoardStage;difficulty:BoardDifficulty;
 /** Each factor's score, weight and contribution in points (the contributions sum to the target). */
 factors:{id:BoardFactor;score:number;weight:number;contribution:number}[];
 target:number;nextReview:string;
 /** Active protection, if any. */
 grace:BoardGrace;graceUntil:string;
 /** Score below which the next review may worsen the stage; null when it cannot (off, grace, ultimatum running). */
 riskBelow:number|null;riskStage:BoardStage|null;
 /** Score from which the next review improves the stage; null in 'stable'. */
 recoverAt:number|null;
 ultimatum:(BoardUltimatum&{played:number;points:number})|null;
 expectation:BoardExpectation|null;
};
/** Everything a screen needs: current stage, factor contributions, next review and what would change the stage. */
export function boardOutlook(state:BoardState,day=state.lastReview):BoardOutlook{
 const rules=boardRules(state.difficulty),factors=BOARD_FACTORS.map(id=>({id,score:state.factors[id],weight:BOARD_WEIGHTS[id],contribution:round1(state.factors[id]*BOARD_WEIGHTS[id])}));
 const grace=day<state.graceUntil?state.grace:'';
 let riskBelow:number|null=null,riskStage:BoardStage|null=null,recoverAt:number|null=null;
 if(rules){
  if(state.stage==='stable'){riskBelow=rules.observe;riskStage='observe';}
  if(state.stage==='observe'){riskBelow=rules.vote;riskStage='vote';recoverAt=rules.observe+rules.recover;}
  if(state.stage==='vote'){riskBelow=state.reviews>=1?rules.vote:rules.ultimatum;riskStage='ultimatum';recoverAt=rules.vote+rules.recover;}
  if(state.stage==='ultimatum')recoverAt=rules.observe;
  if(state.stage==='crisis')recoverAt=rules.vote+rules.recover;
 }
 return {score:state.score,stage:state.stage,difficulty:state.difficulty,factors,target:round1(boardTarget(state.factors)),nextReview:state.nextReview,grace,graceUntil:state.graceUntil,riskBelow,riskStage,recoverAt,
  ultimatum:state.ultimatum?{...state.ultimatum,played:state.played-state.ultimatum.basePlayed,points:state.points-state.ultimatum.basePoints}:null,expectation:state.expectation};
}

// Korean source strings (the games translate Korean through their catalogues; the templates are listed in
// board-confidence.locales.json next to the shared copy of this file).
export const BOARD_STAGE_LABEL:Record<BoardStage,string>={stable:'신임',observe:'관찰',vote:'신임 투표',ultimatum:'최후통첩',dismissed:'경질',crisis:'재정 위기'};
export const BOARD_DIFFICULTY_LABEL:Record<BoardDifficulty,string>={off:'끔',lenient:'관대',standard:'표준',strict:'엄격'};
export const BOARD_FACTOR_LABEL:Record<BoardFactor,string>={performance:'기대 대비 성적',finance:'재정',fans:'팬',objectives:'목표 달성'};
export const BOARD_BAND_LABEL:Record<BoardBand,string>={title:'우승 경쟁',contend:'상위권 진입',upper:'상위 절반',mid:'중위권 안착',survive:'잔류',promotion:'승격 도전'};
export const BOARD_GRACE_LABEL:Record<Exclude<BoardGrace,''>,string>={appointed:'부임 유예',legacy:'제도 도입 유예',season:'시즌 초 유예',trophy:'우승 보호',promotion:'승격 보호',reprieve:'목표 달성 유예'};
/**
 * News title and body for an event. Returns null for events that need no news.
 * `points` words a points total for the sport (default football: "승점 7점"; a win/loss sport passes n=>`${n}승`).
 */
export function boardEventText(e:BoardEvent,points:(n:number|string)=>string=n=>`승점 ${n}점`):{title:string;body:string}|null{
 const d=e.data||{},score=Math.round(e.score);
 if(e.type==='stage'&&e.to==='observe'&&e.from==='stable')return {title:'이사회 · 관찰 단계 진입',body:`이사회 신뢰도가 ${score}점으로 떨어져 이사회가 성적을 관찰하기 시작했습니다. 다음 평가는 ${d.next}입니다. 그때 신뢰도가 ${d.threshold}점 미만이면 신임 투표가 열립니다.`};
 if(e.type==='stage'&&e.to==='observe')return {title:'이사회 · 관찰 단계로 완화',body:`이사회 신뢰도가 ${score}점으로 회복되어 관찰 단계로 돌아왔습니다.`};
 if(e.type==='stage'&&e.to==='vote')return {title:'이사회 · 신임 투표 개최',body:`이사회가 신임 투표를 열었습니다. 현재 신뢰도는 ${score}점입니다. 다음 평가는 ${d.next}입니다. 그때까지 신뢰도가 회복되지 않으면 기한과 목표가 있는 최후통첩을 받습니다.`};
 if(e.type==='stage'&&e.to==='stable')return {title:'이사회 · 신임 회복',body:`이사회 신뢰도가 ${score}점으로 회복되어 이사회가 감독을 다시 신임합니다.`};
 if(e.type==='ultimatum-set')return {title:'이사회 · 최후통첩',body:`이사회가 최후통첩을 보냈습니다. 앞으로 ${d.matches}경기에서 ${points(d.target)} 이상을 얻어야 합니다. 기한은 ${d.deadline}입니다. ${d.final==='crisis'?'목표를 이루지 못하면 구단이 재정 위기 단계에 들어갑니다.':'목표를 이루지 못하면 감독직에서 경질됩니다.'}`};
 if(e.type==='ultimatum-met')return {title:'이사회 · 최후통첩 목표 달성',body:d.recovered?`신뢰도가 ${score}점으로 회복되어 이사회가 최후통첩을 거두었습니다.`:`${d.played}경기에서 ${points(d.points)}을 얻어 최후통첩 목표(${points(d.target)})를 달성했습니다. 이사회가 최후통첩을 거두었습니다.`};
 if(e.type==='ultimatum-failed')return {title:'이사회 · 최후통첩 목표 미달',body:`${d.played}경기에서 ${points(d.points)}에 그쳐 최후통첩 목표(${points(d.target)})를 이루지 못했습니다.`};
 if(e.type==='dismissed')return {title:'이사회 · 감독 경질',body:'이사회가 예고한 최후통첩의 목표를 이루지 못해 감독직에서 경질되었습니다. 직책·오퍼에서 새 감독직을 찾을 수 있습니다.'};
 if(e.type==='crisis')return {title:'구단 · 재정 위기 단계',body:'최후통첩의 목표를 이루지 못해 구단이 재정 위기 단계에 들어갔습니다. 신뢰도가 회복될 때까지 후원·팬 수입과 영입 예산이 제한됩니다.'};
 if(e.type==='crisis-over')return {title:'구단 · 재정 위기 단계 해제',body:`신뢰도가 ${score}점으로 회복되어 재정 위기 단계에서 벗어났습니다.`};
 if(e.type==='grace'&&d.reason==='legacy')return {title:'이사회 평가 제도 안내',body:`이사회가 성적·재정·팬·목표를 함께 평가하는 제도가 적용되었습니다. 현재 신뢰도 ${score}점에서 시작하며 ${d.until}까지는 단계가 나빠지지 않습니다.`};
 if(e.type==='grace')return {title:'이사회 · 성과 보호',body:`이번 성과로 ${d.until}까지 이사회 평가 단계가 나빠지지 않습니다.`};
 if(e.type==='expectation')return {title:'이사회 · 시즌 기대',body:`이사회는 이번 시즌 ${d.teams}팀 중 ${d.rank}위 안팎을 기대합니다. 시즌 초반에는 평가 단계가 나빠지지 않습니다.`};
 if(e.type==='season')return {title:'이사회 · 시즌 평가',body:`시즌을 ${d.rank}위로 마쳤습니다. 이사회의 기대는 ${d.expected}위였고 신뢰도는 ${score}점입니다.`};
 return null;
}
