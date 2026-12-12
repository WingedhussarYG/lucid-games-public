// Position facts shared by the market, scouting, development and AI planning adapters (MK-04, DV-01/02, AI-01).
// No game imports, so any adapter can use it without import cycles.
import type {Position} from './football-types';
/** Starters per position in the base sets (same as the work list's depth check). */
export const STARTERS:Record<Position,number>={QB:1,RB:1,WR:3,TE:1,OT:2,OG:2,C:1,DL:4,LB:3,CB:2,S:2,K:1,P:1};
/** Players per position on a 53-man active roster (the yearly intake uses the same shares). */
export const ROSTER_SHARE:Record<Position,number>={QB:3,RB:4,WR:7,TE:3,OT:4,OG:4,C:2,DL:8,LB:6,CB:6,S:4,K:1,P:1};
/** Prime window by position: running backs and corners fade first, quarterbacks and kickers last. */
export const PEAK:Record<Position,[number,number]>={QB:[25,34],RB:[22,27],WR:[23,29],TE:[24,30],OT:[25,31],OG:[25,31],C:[25,31],DL:[24,30],LB:[23,29],CB:[23,28],S:[24,29],K:[25,36],P:[25,36]};
export const peakEnd=(pos:Position)=>PEAK[pos][1];
/** How much each ability counts toward a position's overall rating (DV-02). Sums to 1. */
export const ABILITY_WEIGHT:Record<Position,{speed:number;power:number;skill:number;iq:number}>={
 QB:{speed:.1,power:.1,skill:.45,iq:.35},RB:{speed:.35,power:.25,skill:.25,iq:.15},WR:{speed:.35,power:.1,skill:.4,iq:.15},TE:{speed:.2,power:.3,skill:.35,iq:.15},
 OT:{speed:.1,power:.45,skill:.3,iq:.15},OG:{speed:.1,power:.45,skill:.3,iq:.15},C:{speed:.1,power:.4,skill:.3,iq:.2},DL:{speed:.2,power:.4,skill:.25,iq:.15},
 LB:{speed:.25,power:.3,skill:.2,iq:.25},CB:{speed:.4,power:.1,skill:.3,iq:.2},S:{speed:.3,power:.15,skill:.25,iq:.3},K:{speed:0,power:.35,skill:.5,iq:.15},P:{speed:0,power:.35,skill:.5,iq:.15}};
/** Market salary for a rating (the free-agent pool uses the same curve). */
export const marketSalary=(rating:number)=>Math.round(900000+Math.pow(Math.max(0,rating-58),2)*28000);
