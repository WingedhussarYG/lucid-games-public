// Backlog DV-02 (football): growth by ability group, finite weekly training time with recovery, and a season record that
// keeps training, match play and ageing apart.
// - Ability groups: a player's detailed abilities (shooting, passing, ...) no longer move as one number. Ageing and
//   maturing follow a position curve (a forward matures in attack, a centre back in defending; past 29 the body goes
//   first), and focused technique training adds to one chosen group. Only trained offsets are stored (`growth.a`); the
//   curve part is derived from the rating change, so computer-run players carry nothing extra in the save.
// - Finite time: each player has WEEK_HOURS of training a week; sessions cost hours, a session past the limit becomes rest.
// - One rule for every club: at the season turn every player who is young and a regular gains from match play, and every
//   player gets the coaching staff's baseline minus what his own sessions already gave. The user's club is measured by
//   real appearances, a computer-run club by its coach's selection (the best-rated players play), the same rule.
import type {Game,Player} from './game';
import {canonicalPosition} from './formations';

export type GrowthGroup='attack'|'passing'|'defence'|'physical'|'keeping';
export const GROWTH_GROUPS:GrowthGroup[]=['attack','passing','defence','physical','keeping'];
export const GROUP_LABEL:Record<GrowthGroup,string>={attack:'공격(슈팅·드리블)',passing:'패스·연계',defence:'수비',physical:'신체(속도·힘)',keeping:'골키핑'};
/** Season totals in rating points: t training, m match play, a ageing/maturing. */
export type SeasonGrowth={t:number;m:number;a:number};
export type Growth={a?:Partial<Record<GrowthGroup,number>>;s?:SeasonGrowth;last?:SeasonGrowth&{y:number};h?:{w:string;u:number};ap?:number};
export const WEEK_HOURS=10;
export const SESSION_HOURS:Record<string,number>={technique:2,position:2,'기술':2,'전술':1.5,'경기 준비':1,sharpness:1.5,'실전':1.5,'체력':1.5,recovery:.5,'회복':.5};
const r1=(n:number)=>Math.round(n*10)/10;
const clamp=(n:number)=>Math.round(Math.max(0,Math.min(100,n))*10)/10;
type Line='GK'|'DF'|'MF'|'FW';
export function lineOf(p:Player):Line{const c=canonicalPosition(p.pos);return c==='GK'?'GK':['CB','LB','RB','LWB','RWB'].includes(c)?'DF':['ST','SS','LW','RW'].includes(c)?'FW':'MF';}
const GROW:Record<Line,Record<GrowthGroup,number>>={
 GK:{attack:.3,passing:.7,defence:.5,physical:.8,keeping:1.4},
 DF:{attack:.5,passing:.9,defence:1.5,physical:1.1,keeping:0},
 MF:{attack:1,passing:1.3,defence:.9,physical:.8,keeping:0},
 FW:{attack:1.45,passing:.95,defence:.5,physical:1.1,keeping:0}};
const DECLINE:Record<GrowthGroup,number>={attack:1,passing:.55,defence:.85,physical:1.6,keeping:.9};
/** How much of an overall change lands on one group: the position's maturing curve, or the ageing curve past 29. */
export function groupShare(p:Player,group:GrowthGroup,delta:number){return delta<0&&p.age>=29?DECLINE[group]:GROW[lineOf(p)][group];}
const shift=(p:Player)=>p.generated?0:p.rating-(p.abilityBase??p.rating);
/** Extra change of one group on top of the uniform rating shift that the detailed abilities already include. */
export function groupExtra(p:Player,group:GrowthGroup){const d=shift(p);return d*(groupShare(p,group,d)-1)+(p.growth?.a?.[group]||0);}
/** Change of one group since the reference ability (shown on the training screen). */
export function groupChange(p:Player,group:GrowthGroup){const d=shift(p);return r1(d*groupShare(p,group,d)+(p.growth?.a?.[group]||0));}
export function attributeGroup(key:string):GrowthGroup|undefined{
 if(key==='shooting'||key==='dribbling')return 'attack';if(key==='passing')return 'passing';if(key==='defending')return 'defence';
 if(key==='pace'||key==='physic'||key==='physical')return 'physical';if(key.startsWith('goalkeeping'))return 'keeping';return undefined;
}
export function defaultGroup(p:Player):GrowthGroup{const l=lineOf(p);return l==='GK'?'keeping':l==='DF'?'defence':l==='MF'?'passing':'attack';}
/** Groups that count toward the player's overall rating in his position. */
export const relevantGroup=(p:Player,group:GrowthGroup)=>GROW[lineOf(p)][group]>=.9;
/** Football curve: how many overall points training can add in one season at this age. */
export function trainingCap(age:number){return age<=20?5:age<=23?4:age<=26?3:age<=29?2:1;}
/** Coaching staff baseline per season (every club, the user's included). */
export function coachBaseline(age:number){return age<=21?1:0;}
export function weekKey(day:string){const t=Date.parse(day.slice(0,10)+'T00:00:00Z'),dow=(new Date(t).getUTCDay()+6)%7;return new Date(t-dow*86400000).toISOString().slice(0,10);}
export function hoursUsed(p:Player,day:string){return p.growth?.h&&p.growth.h.w===weekKey(day)?p.growth.h.u:0;}
export function sessionHours(kind:string){return SESSION_HOURS[kind]??2;}
export function season(p:Player):SeasonGrowth{return p.growth?.s||{t:0,m:0,a:0};}
/**
 * One training session's time budget. Returns the player with the hours spent, or `rest` when the week is full:
 * the session becomes rest (fitness +3, nothing learned).
 */
export function spendSession(p:Player,kind:string,day:string):{player:Player;rest:boolean}{
 const cost=sessionHours(kind),used=hoursUsed(p,day);
 if(used+cost>WEEK_HOURS&&cost>.5)return {player:{...p,fitness:clamp(p.fitness+3)},rest:true};
 return {player:{...p,growth:{...p.growth,h:{w:weekKey(day),u:r1(used+cost)}}},rest:false};
}
/** A technique session: eight make a block; a block adds to the focused group and, if it counts in his position, one overall point. */
export function techniqueSession(p:Player,out:Player,focus?:GrowthGroup):Player{
 const xp=p.xp+1,base={...out,fitness:clamp(p.fitness-3),morale:clamp(p.morale+2)};
 if(xp<8)return {...base,xp};
 const group=focus||defaultGroup(p),s=season(p),a={...(out.growth?.a||{})};
 if(s.t>=trainingCap(p.age)||p.rating>=p.potential)return {...base,xp:0};
 let rating=p.rating,t=s.t;
 if(relevantGroup(p,group)){rating=p.rating+1;t+=1;a[group]=r1(Math.min(15,(a[group]||0)+2-groupShare(p,group,1)));}
 else {t+=.5;a[group]=r1(Math.min(15,(a[group]||0)+2.5));}
 return {...base,xp:0,rating,growth:{...out.growth,a,s:{...s,t:r1(t)}}};
}
function regularsByRating(players:Player[]){
 const by=new Map<string,Player[]>();for(const p of players){const l=by.get(p.teamId);if(l)l.push(p);else by.set(p.teamId,[p]);}
 const out=new Set<string>();for(const [,list] of by)for(const p of [...list].sort((a,b)=>b.rating-a.rating).slice(0,13))out.add(p.id);
 return out;
}
const yearOf=(g:Game)=>g.lifecycle?.year;
/**
 * Season turn (called right after the yearly lifecycle step). `before` is the game before that step, `after` the result.
 * Records ageing (the lifecycle's change), adds match-play growth for young regulars and the coaching baseline, and
 * closes the user's season record.
 */
export function settleGrowth(before:Game,after:Game):Game{
 const y0=yearOf(before),y1=yearOf(after);
 if(y0===undefined||y1===undefined||y1<=y0)return after;
 const prior=new Map(before.players.map(p=>[p.id,p.rating])),mine=after.teamId,club=after.career?.clubJob!==null;
 const regular=regularsByRating(after.players.filter(p=>p.teamId!==mine&&p.teamId!=='FREE'));
 const players=after.players.map(p=>{
  const was=prior.get(p.id);if(was===undefined||p.teamId==='FREE')return p;
  const own=club&&p.teamId===mine,s=season(p),ageing=p.rating-was;
  const plays=own?p.apps-(p.growth?.ap??0)>=15:regular.has(p.id);
  const match=p.age<=23&&plays?1:0,coach=Math.max(0,coachBaseline(p.age)-s.t);
  const rating=Math.min(p.potential,p.rating+match+coach),gained=rating-p.rating;
  if(!own)return gained?{...p,rating}:p;
  const m=Math.min(match,gained),t=r1(s.t+Math.max(0,gained-m));
  return {...p,rating,growth:{...p.growth,s:{t:0,m:0,a:0},last:{t,m,a:r1(s.a+ageing),y:y1-1},ap:p.apps}};
 });
 return {...after,players};
}
/** Short weekly view for the training screen. */
export function growthView(p:Player,day:string){
 const groups=GROWTH_GROUPS.filter(g=>g!=='keeping'||lineOf(p)==='GK').map(g=>({group:g,change:groupChange(p,g),trained:r1(p.growth?.a?.[g]||0)}));
 return {hours:hoursUsed(p,day),cap:trainingCap(p.age),season:season(p),last:p.growth?.last,groups,focus:(p.individualTraining as {group?:GrowthGroup}|undefined)?.group||defaultGroup(p)};
}
