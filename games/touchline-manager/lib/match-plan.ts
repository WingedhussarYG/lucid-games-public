// Match rules v2: both sides play from the same kind of plan (a Tactics object), and shots, finishing and saves
// read the abilities of the players involved. Pure helpers; the tick itself stays in game.ts.
import type {Game,Match,Player,Tactics} from './game';
import {abilityValues} from './player-abilities';
import {groupExtra} from './player-growth';
import {aiShape} from './team-shape';
import {canonicalPosition} from './formations';
import {teamEffects} from './tactical-roles';

/** Bumped when match calculations change. A match in progress continues under the current rules from its next minute. */
export const MATCH_RULES=3;
export const MATCH_SKILLS=['shooting','passing','dribbling','defending','keeping'] as const;
export type MatchSkill=typeof MATCH_SKILLS[number];
export const MATCH_SKILL_LABEL:Record<MatchSkill,string>={shooting:'슈팅',passing:'패스',dribbling:'운반',defending:'수비',keeping:'골키핑'};
type Skills=Record<MatchSkill,number>;
const clamp=(n:number,lo=1,hi=99)=>Math.max(lo,Math.min(hi,n));
function fnv(s:string){let h=2166136261;for(let i=0;i<s.length;i++)h=Math.imul(h^s.charCodeAt(i),16777619);return h>>>0;}
// Typical profile of each position relative to overall rating; used when a player has no detailed ability data.
const PROFILE:Record<string,[number,number,number,number]>={ // shooting, passing, dribbling, defending
 GK:[-45,-22,-40,-40],CB:[-27,-9,-14,5],LB:[-22,-5,-5,1],RB:[-22,-5,-5,1],LWB:[-19,-4,-3,-2],RWB:[-19,-4,-3,-2],
 DM:[-14,2,-5,1],CM:[-8,4,-1,-7],AM:[-3,5,3,-20],LM:[-7,2,3,-13],RM:[-7,2,3,-13],LW:[-1,-1,6,-27],RW:[-1,-1,6,-27],SS:[2,1,3,-28],ST:[5,-7,0,-32]};
const cache=new WeakMap<Player,{rating:number;growth?:Player['growth'];skills:Skills}>();
/**
 * The five abilities the match engine reads, 1–99. Detailed ability data is used where the player has it;
 * otherwise the position profile plus a fixed personal trait (same player, same values, every time).
 */
export function matchSkills(p:Player):Skills{
 const hit=cache.get(p);if(hit&&hit.rating===p.rating&&hit.growth===p.growth)return hit.skills;
 const pos=canonicalPosition(p.pos),profile=PROFILE[pos]||PROFILE.CM,known=abilityValues(p),keeper=pos==='GK';
 const trait=(key:string)=>fnv(p.id+':'+key)%13-6;
 // Personal traits balance out: a better finisher of the same rating is a weaker passer or carrier.
 const traits=[trait('shooting'),trait('passing'),trait('dribbling'),trait('defending')],mean=traits.reduce((a,b)=>a+b,0)/4;
 const base=(i:number)=>p.rating+profile[i]+(keeper?0:traits[i]-mean);
 const skills:Skills={shooting:clamp(known?.shooting??base(0)),passing:clamp(known?.passing??base(1)),dribbling:clamp(known?.dribbling??base(2)),defending:clamp(known?.defending??base(3)),
  keeping:clamp(keeper?known?.keeping??p.rating+trait('keeping')/2:12)};
 // DV-02: ability groups grow and age apart (lib/player-growth.ts).
 if(!keeper){skills.shooting=clamp(skills.shooting+groupExtra(p,'attack'));skills.dribbling=clamp(skills.dribbling+groupExtra(p,'attack')*.7+groupExtra(p,'physical')*.3);skills.passing=clamp(skills.passing+groupExtra(p,'passing'));skills.defending=clamp(skills.defending+groupExtra(p,'defence'));}
 else skills.keeping=clamp(skills.keeping+groupExtra(p,'keeping'));
 for(const k of MATCH_SKILLS)skills[k]=Math.round(skills[k]);
 cache.set(p,{rating:p.rating,growth:p.growth,skills});return skills;
}
const mean=(a:number[])=>a.length?a.reduce((s,x)=>s+x,0)/a.length:0;
/**
 * Plan of a club the user does not manage, in the same fields as the user's tactics. It depends on the two
 * elevens' ratings and a club habit: the stronger side presses and attacks, the weaker one sits deeper and counters.
 * FB-03: when the rival's plan is known the club answers it with the same levers the user has: a long ball over a
 * hard press, a counter into the space behind a high line, a deeper line against an all-out attack.
 */
export function aiTactics(g:Game,team:string,ids:string[],rivalIds:string[],byId:Map<string,Player>,rivalPlan?:Tactics):Tactics{
 const rating=(list:string[])=>mean(list.map(id=>byId.get(id)?.rating||60)),gap=rating(ids)-rating(rivalIds),habit=fnv(team+':plan')%6;
 const mentality=gap>4?'공격':gap<-5?'수비':'균형',press=gap>2&&habit!==0?'강하게':'보통';let passing=habit<2?'짧게':habit===5||gap<-5?'길게':'혼합';
 let line=press==='강하게'?'high':gap<-5?'deep':'standard',transition=gap<-5?'counter':press==='강하게'&&habit>3?'counterpress':'hold';
 const rival=rivalPlan?{line:rivalPlan.team?.line||'standard',press:rivalPlan.press,mentality:rivalPlan.mentality}:undefined;
 if(rival){
  if(rival.press==='강하게'&&passing==='짧게')passing='혼합';
  if(rival.press==='강하게'&&gap<0)passing='길게';
  if(rival.line==='high'&&transition==='hold')transition='counter';
  if(rival.mentality==='공격'&&gap<2&&line==='high')line='standard';
 }
 return {formation:'4-3-3',mentality,press,passing,lineup:ids,team:{width:habit%3===1?'wide':'standard',tempo:press==='강하게'?'fast':gap<-6?'slow':'normal',line:line as 'high'|'standard'|'deep',
  transition:transition as 'hold'|'counter'|'counterpress',focus:habit===2?'central':habit===4?'wings':'mixed'}};
}
/** Which fields of the opponent's plan answer the rival's plan (shown in the match review as an observation). */
export function aiResponse(g:Game,team:string,ids:string[],rivalIds:string[],byId:Map<string,Player>,rivalPlan:Tactics){
 const plain=aiTactics(g,team,ids,rivalIds,byId),answer=aiTactics(g,team,ids,rivalIds,byId,rivalPlan);
 return (['passing','line','transition'] as const).filter(k=>(k==='passing'?plain.passing!==answer.passing:plain.team?.[k]!==answer.team?.[k]));
}
/** Tactics of both sides for this match: [home, away]. The user's side is the saved plan; the other is `aiTactics`. */
export function matchTactics(g:Game,m:Match,byId:Map<string,Player>):[Tactics,Tactics]{
 const userSide=(team:string)=>team===g.teamId&&g.career?.clubJob!==null,user=userSide(m.home)?g.tactics:userSide(m.away)?g.tactics:undefined;
 const side=(team:string,ids:string[],rival:string[])=>userSide(team)?g.tactics:aiShape(aiTactics(g,team,ids,rival,byId,user));
 return [side(m.home,m.homeXI,m.awayXI),side(m.away,m.awayXI,m.homeXI)];
}
/** Strength bonus and in-match fitness drain of a plan; identical for the user and the opponent. */
export function planStrength(t:Tactics,managerBonus=0){
 const press=t.press==='강하게';
 return {bonus:(press?2:0)+(t.passing==='짧게'?1:0)+teamEffects(t).control+managerBonus,drain:.2*(press?1.25:1)*teamEffects(t).fatigue};
}
/** Chance that a shot is on target: the shooter's shooting against the defending of the opposing outfield players. */
export function onTargetChance(shooter:Player|undefined,defenders:Player[]){
 if(!shooter)return .38;
 const wall=mean(defenders.map(p=>matchSkills(p).defending).sort((a,b)=>b-a).slice(0,5));
 // +10: an average shooter against an average back line is on target about 38% of the time.
 return clamp(.38+(matchSkills(shooter).shooting+10-(wall||matchSkills(shooter).shooting+10))/260,.2,.58);
}
/** Finishing against the goalkeeper: added to the goal chance of a shot. */
export function finishEdge(shooter:Player|undefined,keeper:Player|undefined){
 if(!shooter||!keeper)return 0;
 // +12: outfield shooting sits below a keeper's rating on average, so an even contest is neutral.
 return clamp((matchSkills(shooter).shooting+12-matchSkills(keeper).keeping)/300,-.09,.09);
}
