// Match rules v3 (backlog FB-02, FB-03, FB-06): each minute of possession is a pass or a carry contested by a named
// opponent. A completed action can become a chance; a failed one is a ball loss that the other side can punish.
// Pure helpers: the minute itself stays in game.ts (tickMatch). Both sides use exactly the same functions.
import {z} from 'zod';
import type {Match,Player,Tactics} from './game';
import {matchSkills} from './match-plan';
import {DEFAULT_TEAM,tacticalRole} from './tactical-roles';
import {shapeChance,shapeExposure} from './team-shape';

export type Zone='def'|'mid'|'att';
export type Route='pass'|'carry'|'counter'|'press';
export type LossKind='pass'|'carry';
/** Per-player counts: passes tried, passes completed, carries tried, carries won, balls won, chances created, shots, saves, balls lost. */
export type PlayerLine=[number,number,number,number,number,number,number,number,number];
export type LossRecord={minute:number;side:0|1;zone:Zone;kind:LossKind;player:string;by:string;punished?:boolean};
export type ChanceRecord={minute:number;side:0|1;route:Route;player:string;assist?:string;result:'goal'|'saved'|'wide';fromLoss?:boolean};
export type MatchDetail={v:1;passes:[number,number,number,number];carries:[number,number,number,number];recoveries:[number,number];highRecoveries:[number,number];
 players:Record<string,PlayerLine>;losses:LossRecord[];chances:ChanceRecord[]};
const LIMIT={losses:90,chances:70};
const side01=z.union([z.literal(0),z.literal(1)]),id=z.string().max(100),cnt=z.number().int().min(0).max(100000);
export const matchDetailSchema=z.object({v:z.literal(1),passes:z.tuple([cnt,cnt,cnt,cnt]),carries:z.tuple([cnt,cnt,cnt,cnt]),recoveries:z.tuple([cnt,cnt]),highRecoveries:z.tuple([cnt,cnt]),
 players:z.record(id,z.tuple([cnt,cnt,cnt,cnt,cnt,cnt,cnt,cnt,cnt])),
 losses:z.array(z.object({minute:z.number().min(0).max(130),side:side01,zone:z.enum(['def','mid','att']),kind:z.enum(['pass','carry']),player:id,by:id,punished:z.boolean().optional()})).max(LIMIT.losses),
 chances:z.array(z.object({minute:z.number().min(0).max(130),side:side01,route:z.enum(['pass','carry','counter','press']),player:id,assist:id.optional(),result:z.enum(['goal','saved','wide']),fromLoss:z.boolean().optional()})).max(LIMIT.chances)});

export function emptyDetail():MatchDetail{return {v:1,passes:[0,0,0,0],carries:[0,0,0,0],recoveries:[0,0],highRecoveries:[0,0],players:{},losses:[],chances:[]};}
/** A copy that the current minute may change (the previous minute's object is never mutated). */
export function nextDetail(m:Match):MatchDetail{
 const d=m.detail;if(!d)return emptyDetail();
 return {...d,passes:[...d.passes],carries:[...d.carries],recoveries:[...d.recoveries],highRecoveries:[...d.highRecoveries],players:{...d.players},losses:d.losses,chances:d.chances} as MatchDetail;
}
export function bump(d:MatchDetail,pid:string|undefined,field:number,by=1){if(!pid)return;const line=(d.players[pid]?[...d.players[pid]]:[0,0,0,0,0,0,0,0,0]) as PlayerLine;line[field]+=by;d.players[pid]=line;}
export const F={passAtt:0,passCmp:1,carryAtt:2,carryWon:3,won:4,created:5,shots:6,saves:7,lost:8} as const;
export function addLoss(d:MatchDetail,l:LossRecord){d.losses=[...d.losses,l].slice(-LIMIT.losses);}
export function addChance(d:MatchDetail,c:ChanceRecord){d.chances=[...d.chances,c].slice(-LIMIT.chances);}

const clamp=(n:number,lo:number,hi:number)=>Math.max(lo,Math.min(hi,n));
const orders=(t:Tactics)=>({...DEFAULT_TEAM,...t.team});
export function zoneOf(x:number):Zone{return x<35?'def':x>65?'att':'mid';}
/** How hard a plan presses the ball: the same number whichever side uses it. */
export function pressLevel(t:Tactics){const o=orders(t);return (t.press==='강하게'?.06:t.press==='약하게'?-.03:0)+(o.transition==='counterpress'?.02:0)+(o.line==='high'?.015:o.line==='deep'?-.015:0);}
/**
 * Pass or carry for the player on the ball. Players with the same overall rating but a different profile choose and
 * succeed differently: a passer passes more and completes more, a dribbler carries more and wins more duels.
 */
export function chooseAction(t:Tactics,p:Player|undefined,slot:number,id:string,roll:number):'pass'|'carry'{
 if(!p||slot===0)return 'pass';
 const s=matchSkills(p),role=tacticalRole(t,id,slot),o=orders(t);
 const lean=.32+(s.dribbling-s.passing)/80+(role.roam-1)*.07+(o.tempo==='fast'?.04:o.tempo==='slow'?-.05:0)+(o.focus==='wings'?.02:0)+(t.passing==='짧게'?-.03:t.passing==='길게'?-.02:0);
 return roll<clamp(lean,.06,.66)?'carry':'pass';
}
/** Chance that the action beats the nearest opponent. */
export function actionSuccess(kind:'pass'|'carry',plan:Tactics,rival:Tactics,p:Player|undefined,defender:Player|undefined,defenderRole=1,fit=1){
 const s=p?matchSkills(p):undefined,dsk=defender?matchSkills(defender).defending*fit:55,press=pressLevel(rival)+(defenderRole-1)*.025;
 if(kind==='pass'){
  const style=plan.passing==='짧게'?.05:plan.passing==='길게'?-.1:0;
  return clamp(.8+((s?.passing??60)-dsk)/150+style-press,.42,.96);
 }
 return clamp(.53+((s?.dribbling??55)-dsk)/105-press*.6,.18,.86);
}
/**
 * After a completed action: how likely the possession becomes a shot. `base` is the plan's shot rate
 * (mentality and tempo); long passes and carries reach better places, especially behind a high line.
 */
export function chanceAfter(kind:'pass'|'carry',plan:Tactics,rival:Tactics,base:number,p:Player|undefined,defender:Player|undefined){
 const o=orders(plan),line=orders(rival).line,s=p?matchSkills(p):undefined,dsk=defender?matchSkills(defender).defending:55;
 let mult=kind==='carry'?1.02+((s?.dribbling??55)-dsk)/320:plan.passing==='짧게'?.9:plan.passing==='길게'?1.12:1;
 // Space behind the line: a long ball or a counter against a high line is a better chance, against a deep block a worse one.
 if(line==='high'&&(plan.passing==='길게'||o.transition==='counter'))mult+=.14;
 if(line==='deep')mult-=.06;
 // FB-05: more attackers in the shape with the ball help; a deeper opposing block without it hurts.
 mult+=shapeChance(plan,rival);
 return clamp(base*mult/.8,.05,.8);
}
/** After a ball loss in `zone` (of the side that lost it): chance the other side shoots in the same move. */
export function punishChance(lost:Tactics,won:Tactics,zone:Zone){
 const a=orders(lost),b=orders(won);
 let q=.055+(b.transition==='counter'?.05:0)+(a.line==='high'?.04:a.line==='deep'?-.02:0)-(a.transition==='counterpress'?.025:0);
 // A ball won high up the pitch is close to goal: pressing teams create chances from it.
 if(zone==='def')q+=.04+pressLevel(won)*1.2;else if(zone==='att')q-=.03;
 // FB-05: the further the losing side moves between its two shapes, the more open it is on the counter.
 q+=shapeExposure(lost);
 return clamp(q,.01,.3);
}
/** Teammate who receives a completed pass and finishes the move (never the passer, rarely the keeper). */
export function receiverWeights(t:Tactics,ids:string[],passer:number,coords:number[][]){
 return ids.map((id,i)=>i===passer||i===0?0:tacticalRole(t,id,i).shoot*(.6+(coords[i]?.[0]||50)/100));
}
/** The opponent who contests the ball: the closest outfield player, weighted by how actively his role presses. */
export function defenderWeights(t:Tactics,ids:string[],coords:number[][],bx:number,by:number){
 return ids.map((id,i)=>i===0?.02:tacticalRole(t,id,i).press/(10+Math.hypot((coords[i]?.[0]||50)-bx,(coords[i]?.[1]||50)-by)));
}
export function pickWeighted(weights:number[],roll:number){const total=weights.reduce((s,x)=>s+x,0);if(!(total>0))return 0;let pick=roll*total;for(let i=0;i<weights.length;i++){pick-=weights[i];if(pick<=0)return i;}return weights.length-1;}
