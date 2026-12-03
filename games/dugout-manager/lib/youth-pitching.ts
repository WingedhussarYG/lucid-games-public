import type {Player} from './baseball-types';
import {addDays,daysBetween} from './rules';
export type YouthPitchRule='U12'|'U15'|'U18';
export const YOUTH_PITCH_LIMITS:Record<YouthPitchRule,number[]>={U12:[30,45,60,75,85],U15:[35,50,65,80,95],U18:[40,55,75,90,105]};
export function youthPitchAllowance(p:Player,day:string,rule:YouthPitchRule){
 const bands=YOUTH_PITCH_LIMITS[rule],usage=new Map((p.pitchUsage||[]).filter(x=>x.date<=day).map(x=>[x.date,x.count]));
 if(!usage.size&&p.lastPitch)usage.set(p.lastPitch,p.lastPitchCount);
 const last=[...usage.keys()].sort().at(-1);if(!last)return bands[4];
 let total=0,streak=0,cursor=last;
 while(usage.has(cursor)){total+=usage.get(cursor)!;streak++;cursor=addDays(cursor,-1);}
 const rest=daysBetween(last,day),required=bands.findIndex(x=>total<=x),days=required<0?4:required;
 if(last<day){if(rest<=days||rest===1&&streak>=3)return 0;return rest===1?Math.max(0,bands[4]-total):bands[4];}
 // A second appearance on the same date shares that date's limit; consecutive
 // previous dates are accumulated too. The current batter may still finish.
 return Math.max(0,bands[4]-total);
}
