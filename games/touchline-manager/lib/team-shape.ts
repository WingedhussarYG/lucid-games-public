// Backlog FB-05 (football): a minimum in- and out-of-possession shape. The formation is the shape with the ball; an
// optional defensive shape (`tactics.defShape`) is where the same eleven stand when the opponent has it. Each starter
// keeps his slot and moves to the nearest slot of the defensive shape, so a winger in a 4-3-3 defends as a wide
// midfielder in a 4-5-1. The match engine (lib/game.ts tickMatch → lib/tactical-roles.ts roleMovement,
// lib/match-events.ts) uses it for both sides alike:
// - positions: out of possession the players start from the defensive shape (who meets the ball changes);
// - role execution: a defender playing a defensive role he is not trained for wins fewer duels;
// - trade-off: a deeper block (more players behind the ball) gives fewer chances away, but the further the side has to
//   move between its two shapes, the more a ball loss is punished on the counter.
// Computer-run clubs use the same rule: they defend in the standard deeper shape of their formation unless attacking.
import type {Player,Tactics} from './game';
import {FORMATIONS,POSITIONS,tacticPositions,tacticRoles} from './formations';
import {proficiency} from './player-development';

export const DEFAULT_DEF_SHAPE:Record<string,string>={'4-3-3':'4-5-1','4-3-3 공격':'4-1-4-1','4-3-3 홀딩':'4-1-4-1','4-2-3-1':'4-4-1-1','4-2-3-1 좁게':'4-4-1-1',
 '3-4-3':'5-4-1','3-4-2-1':'5-4-1','3-4-1-2':'5-3-2','3-5-2':'5-3-2','4-2-4':'4-4-2','3-3-3-1':'5-4-1','3-2-4-1':'5-4-1','3-2-2-3 WM':'5-4-1'};
export function defShapeOf(t:Tactics){return t.defShape&&FORMATIONS[t.defShape]&&POSITIONS[t.defShape]?t.defShape:t.formation;}
export const hasDefShape=(t:Tactics)=>defShapeOf(t)!==t.formation;
/** A computer-run club's plan: the same input as the user's, filled by the same rule. */
export function aiShape(t:Tactics):Tactics{if(t.defShape)return t;const d=DEFAULT_DEF_SHAPE[t.formation];return d&&t.mentality!=='공격'?{...t,defShape:d}:t;}
const maps=new Map<string,number[]>();
/** Base slot → defensive slot: the goalkeeper stays, the rest go to the nearest free slot (closest pairs first). */
export function shapeMap(base:string,def:string):number[]{
 const key=base+'>'+def,hit=maps.get(key);if(hit)return hit;
 const a=POSITIONS[base]||POSITIONS['4-3-3'],b=POSITIONS[def]||a,out=new Array(a.length).fill(-1);out[0]=0;
 const pairs:[number,number,number][]=[];for(let i=1;i<a.length;i++)for(let j=1;j<b.length;j++)pairs.push([Math.hypot(a[i][0]-b[j][0],(a[i][1]-b[j][1])*1.3),i,j]);
 pairs.sort((x,y)=>x[0]-y[0]||x[1]-y[1]||x[2]-y[2]);const used=new Set<number>();
 for(const [,i,j] of pairs){if(out[i]>=0||used.has(j))continue;out[i]=j;used.add(j);}
 maps.set(key,out);return out;
}
/** Where slot `slot` stands without the ball (own goal at x=0). */
export function defencePoint(t:Tactics,slot:number):[number,number]{
 const d=defShapeOf(t);if(d===t.formation){const p=tacticPositions(t)[slot]||[50,50];return [p[0],p[1]];}
 const j=shapeMap(t.formation,d)[slot],p=POSITIONS[d][j]||[50,50];return [p[0],p[1]];
}
/** The position slot `slot` plays without the ball. */
export function defenceRole(t:Tactics,slot:number){const d=defShapeOf(t);if(d===t.formation)return tacticRoles(t)[slot]||'CM';return FORMATIONS[d][shapeMap(t.formation,d)[slot]]||tacticRoles(t)[slot]||'CM';}
/** Mean distance the outfield players travel between the two shapes (pitch units). */
export function transitionDistance(t:Tactics){
 if(!hasDefShape(t))return 0;const base=tacticPositions(t);let sum=0;
 for(let i=1;i<11;i++){const [x,y]=defencePoint(t,i),[bx,by]=base[i]||[50,50];sum+=Math.hypot(x-bx,y-by);}
 return sum/10;
}
/** Outfield players behind the ball line in the defensive shape (a 4-5-1 has nine, a 4-3-3 seven). */
export function blockSize(t:Tactics){let n=0;for(let i=1;i<11;i++)if(defencePoint(t,i)[0]<=55)n++;return n;}
/** Players in the attacking line of the shape with the ball. */
export function attackLine(t:Tactics){return tacticPositions(t).slice(1).filter(p=>p[0]>=70).length;}
/** How well a defender carries out the defensive role of his slot: 1 when trained for it, less when not. */
export function shapeFit(t:Tactics,p:Player|undefined,slot:number){
 if(!p||slot<=0)return 1;const v=proficiency(p,defenceRole(t,slot));return v>=85?1:v>=60?.95:.88;
}
/** Extra shot chance after a completed action: more attackers help, a deeper opposing block hurts. */
export function shapeChance(plan:Tactics,rival:Tactics){return (attackLine(plan)-2.5)*.03-(blockSize(rival)-8)*.03;}
/** Extra counter chance after a ball loss: the losing side has to get back into its defensive shape. */
export function shapeExposure(lost:Tactics){return Math.min(.04,Math.max(0,transitionDistance(lost)-6)*.004);}
export function shapeSummary(t:Tactics){return {attack:t.formation,defence:defShapeOf(t),distance:Math.round(transitionDistance(t)*10)/10,block:blockSize(t),front:attackLine(t)};}
