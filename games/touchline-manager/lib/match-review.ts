// Backlog FB-06: ball losses, chance routes and a tactical review built only from what the match recorded.
// Observations are counts from lib/match-events.ts; anything that explains them is marked as an estimate and names the
// counts it rests on. A result is never attributed to a single cause.
import {z} from 'zod';
import type {Game,Match,Tactics} from './game';
import type {MatchDetail,Route,Zone} from './match-events';
import {matchTactics,aiResponse} from './match-plan';
import {matchPlayers} from './game';

export type ReviewSide={passes:[number,number];carries:[number,number];recoveries:number;highRecoveries:number;
 losses:Record<Zone,number>;punished:number;routes:Record<Route,number>;goalsBy:Record<Route,number>;shots:number;onTarget:number;goals:number;saves:number};
export type ReviewMoment={minute:number;type:'goal'|'punished-loss';side:0|1;route?:Route;player:string;other?:string;zone?:Zone;kind?:'pass'|'carry'};
export type CauseId='own-half-losses'|'line-exposed'|'press-paid'|'press-beaten'|'duels-lost'|'passing-under-pressure'|'keeper-stood-out'|'finishing-low';
export type ReviewCause={id:CauseId;side:0|1;values:number[]};
export type MatchReview={v:1;day:string;home:string;away:string;hg:number;ag:number;own:0|1;sides:[ReviewSide,ReviewSide];moments:ReviewMoment[];
 causes:ReviewCause[];topLosses:{player:string;count:number;zone:Zone}[];opponent:{mentality:string;press:string;passing:string;line:string;transition:string;answered:string[]};recorded:boolean};

const cnt=z.number().int().min(0).max(100000),id=z.string().max(100),zoneE=z.enum(['def','mid','att']),routeE=z.enum(['pass','carry','counter','press']);
const rec=<T extends z.ZodTypeAny>(keys:readonly [string,...string[]],v:T)=>z.object(Object.fromEntries(keys.map(k=>[k,v])) as Record<string,T>);
const sideSchema=z.object({passes:z.tuple([cnt,cnt]),carries:z.tuple([cnt,cnt]),recoveries:cnt,highRecoveries:cnt,losses:rec(['def','mid','att'],cnt),punished:cnt,
 routes:rec(['pass','carry','counter','press'],cnt),goalsBy:rec(['pass','carry','counter','press'],cnt),shots:cnt,onTarget:cnt,goals:cnt,saves:cnt});
export const matchReviewSchema=z.object({v:z.literal(1),day:z.string().max(10),home:id,away:id,hg:cnt,ag:cnt,own:z.union([z.literal(0),z.literal(1)]),sides:z.tuple([sideSchema,sideSchema]),
 moments:z.array(z.object({minute:z.number().min(0).max(130),type:z.enum(['goal','punished-loss']),side:z.union([z.literal(0),z.literal(1)]),route:routeE.optional(),player:id,other:id.optional(),zone:zoneE.optional(),kind:z.enum(['pass','carry']).optional()})).max(16),
 causes:z.array(z.object({id:z.enum(['own-half-losses','line-exposed','press-paid','press-beaten','duels-lost','passing-under-pressure','keeper-stood-out','finishing-low']),side:z.union([z.literal(0),z.literal(1)]),values:z.array(z.number().finite()).max(6)})).max(8),
 topLosses:z.array(z.object({player:id,count:cnt,zone:zoneE})).max(5),
 opponent:z.object({mentality:z.string().max(20),press:z.string().max(20),passing:z.string().max(20),line:z.string().max(20),transition:z.string().max(20),answered:z.array(z.string().max(20)).max(3)}),recorded:z.boolean()});

const pct=(a:number,b:number)=>b?Math.round(a/b*100):0;
function side(d:MatchDetail|undefined,m:Match,s:0|1):ReviewSide{
 const losses={def:0,mid:0,att:0},routes={pass:0,carry:0,counter:0,press:0},goalsBy={pass:0,carry:0,counter:0,press:0};let punished=0,saves=0;
 for(const l of d?.losses||[])if(l.side===s){losses[l.zone]++;if(l.punished)punished++;}
 for(const c of d?.chances||[])if(c.side===s){routes[c.route]++;if(c.result==='goal')goalsBy[c.route]++;}
 const keeper=(s===0?m.homeXI:m.awayXI)[0];saves=d?.players[keeper]?.[7]||0;
 return {passes:[d?.passes[s*2]||0,d?.passes[s*2+1]||0],carries:[d?.carries[s*2]||0,d?.carries[s*2+1]||0],recoveries:d?.recoveries[s]||0,highRecoveries:d?.highRecoveries[s]||0,
  losses,punished,routes,goalsBy,shots:m.shots[s],onTarget:m.onTarget[s],goals:s===0?m.hg:m.ag,saves};
}
/**
 * Review of a finished (or running) match from the user's point of view. Pure: the same match gives the same review.
 * `recorded` is false for a match played before rules v3, which has no event detail; only the score lines are then shown.
 */
export function buildMatchReview(g:Game,m:Match):MatchReview{
 const d=m.detail,own:0|1=m.away===g.teamId&&m.home!==g.teamId?1:0,rival=(1-own) as 0|1,sides:[ReviewSide,ReviewSide]=[side(d,m,0),side(d,m,1)];
 const moments:ReviewMoment[]=[];
 for(const c of d?.chances||[])if(c.result==='goal')moments.push({minute:c.minute,type:'goal',side:c.side,route:c.route,player:c.player,...(c.assist?{other:c.assist}:{})});
 for(const l of d?.losses||[])if(l.punished)moments.push({minute:l.minute,type:'punished-loss',side:l.side,player:l.player,other:l.by,zone:l.zone,kind:l.kind});
 moments.sort((a,b)=>a.minute-b.minute||(a.type==='punished-loss'?-1:1));
 const lossCount=new Map<string,{count:number;zones:Record<Zone,number>}>();
 for(const l of d?.losses||[])if(l.side===own&&l.player){const e=lossCount.get(l.player)||{count:0,zones:{def:0,mid:0,att:0}};e.count++;e.zones[l.zone]++;lossCount.set(l.player,e);}
 const topLosses=[...lossCount].sort((a,b)=>b[1].count-a[1].count||a[0].localeCompare(b[0])).slice(0,3).map(([player,e])=>({player,count:e.count,zone:(Object.entries(e.zones).sort((a,b)=>b[1]-a[1])[0][0]) as Zone}));
 const byId=matchPlayers(g).byId,tacs=matchTactics(g,m,byId),mine=tacs[own],theirs=tacs[rival],o=(t:Tactics)=>({line:t.team?.line||'standard',transition:t.team?.transition||'hold'});
 const userRuns=g.career?.clubJob!==null&&(m.home===g.teamId||m.away===g.teamId);
 const answered=userRuns?aiResponse(g,own===0?m.away:m.home,own===0?m.awayXI:m.homeXI,own===0?m.homeXI:m.awayXI,byId,mine):[];
 const causes:ReviewCause[]=[];
 if(d){
  for(const s of [own,rival] as (0|1)[]){
   const me=sides[s],them=sides[(1-s) as 0|1],plan=tacs[s],other=tacs[(1-s) as 0|1];
   // Thresholds are deliberately high: a cause is only suggested when the counts behind it are clear.
   if(me.losses.def>=6&&me.punished>=2)causes.push({id:'own-half-losses',side:s,values:[me.losses.def,me.punished]});
   if(o(plan).line==='high'&&them.routes.counter>=3)causes.push({id:'line-exposed',side:s,values:[them.routes.counter,them.goalsBy.counter]});
   if(me.highRecoveries>=6&&me.routes.press>=2)causes.push({id:'press-paid',side:s,values:[me.highRecoveries,me.routes.press,me.goalsBy.press]});
   if(plan.press==='강하게'&&me.highRecoveries<3&&them.passes[0]>=25&&pct(them.passes[1],them.passes[0])>=82)causes.push({id:'press-beaten',side:s,values:[me.highRecoveries,pct(them.passes[1],them.passes[0])]});
   if(me.carries[0]>=10&&pct(me.carries[1],me.carries[0])<40)causes.push({id:'duels-lost',side:s,values:[me.carries[0],pct(me.carries[1],me.carries[0])]});
   if(me.passes[0]>=25&&pct(me.passes[1],me.passes[0])<70&&other.press==='강하게')causes.push({id:'passing-under-pressure',side:s,values:[pct(me.passes[1],me.passes[0])]});
   if(me.onTarget>=5&&them.saves>=me.onTarget-1&&me.goals<=1||them.saves>=6)causes.push({id:'keeper-stood-out',side:s,values:[them.saves,me.onTarget]});
   if(me.shots>=14&&me.goals<=1&&pct(me.onTarget,me.shots)<35)causes.push({id:'finishing-low',side:s,values:[me.shots,me.onTarget,me.goals]});
  }
 }
 return {v:1,day:g.day,home:m.home,away:m.away,hg:m.hg,ag:m.ag,own,sides,moments:moments.slice(-16),causes:causes.slice(0,8),topLosses,
  opponent:{mentality:theirs.mentality,press:theirs.press,passing:theirs.passing,line:o(theirs).line,transition:o(theirs).transition,answered},recorded:!!d};
}
export const ZONE_LABEL:Record<Zone,string>={def:'자기 진영',mid:'중앙',att:'상대 진영'};
export const ROUTE_LABEL:Record<Route,string>={pass:'패스 연결',carry:'드리블 돌파',counter:'역습',press:'전방 탈취'};
