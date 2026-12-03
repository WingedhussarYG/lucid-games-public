import scouting from './data/public-scouting.json';
import data from './data/player-careers.json';
import type {Game,Player} from './baseball-types';
import {clamp,isPitcher,overall} from './rules';

export type CareerRow={year:number;league:string;team:string;kind:string;g?:number;pa?:number;ab?:number;h?:number;hr?:number;bb?:number;so?:number;sb?:number;tb?:number;gs?:number;outs?:number;er?:number};
export type CareerEvidence={rows:CareerRow[];sources:string[];verified:boolean;birthYear:number};
export const CAREER_REVISION='career-2026-10-03.1';
export const CAREER_AS_OF=data.asOf;
const records=data.players as Record<string,CareerEvidence>;
export const careerEvidence=(p:Pick<Player,'id'>)=>records[p.id];
const keys=['contact','power','eye','speed','fielding','stuff','control','stamina'] as const;
const score=(n:number)=>Math.round(clamp(n,15,98));
function sum(rows:CareerRow[],key:keyof CareerRow,weighted=false,last=0){return rows.reduce((n,r)=>n+Number(r[key]||0)*(weighted?[5,3,2][Math.min(2,last-r.year)]:1),0);}
export function careerRatings(p:Player,evidence=careerEvidence(p)){
 const kind=isPitcher(p)?'pitching':'hitting',rows=(evidence?.rows||[]).filter(r=>r.kind===kind&&(kind==='pitching'?(r.outs||0)>0:(r.ab||0)>0));
 // Unknown evidence is a neutral scouting estimate, never a reserve-team penalty.
 const result={contact:isPitcher(p)?25:55,power:isPitcher(p)?20:50,eye:isPitcher(p)?30:55,speed:55,fielding:60,stuff:isPitcher(p)?55:25,control:isPitcher(p)?55:25,stamina:p.pos==='SP'?65:p.pos==='RP'?45:60};
 const report=(scouting as Record<string,Partial<typeof result>>)[p.id];if(report)return {...result,...report};if(!rows.length)return result;
 const last=Math.max(...rows.map(r=>r.year)),recent=rows.filter(r=>r.year>=last-2);
 const total=(k:keyof CareerRow)=>sum(rows,k),now=(k:keyof CareerRow)=>sum(recent,k,true,last);
 const exposure=kind==='pitching'?'outs':'ab',sample=kind==='pitching'?450:500;
 // Blend every career season with the last three played seasons. A short rehab
 // year cannot erase a long major-league career; affiliation is never an input.
 const rate=(k:keyof CareerRow,den:keyof CareerRow,prior:number)=>{
  const historical=(total(k)+prior*sample)/(total(den)+sample);
  const latest=(now(k)+historical*sample*3)/(now(den)+sample*3);
  return historical*.3+latest*.7;
 };
 const league=rows[rows.length-1].league;
 // Run environments differ. These are explicit game calibration parameters,
 // not official scouting grades or a claim of cross-league equivalence.
 const avg=league==='JDL'?.245:league==='KDL'?.27:league==='TDL'?.265:.25;
 if(kind==='hitting'){
  result.contact=score(64+(rate('h','ab',avg)-avg)*330);
  result.power=score(62+(rate('tb','ab',.4)-rate('h','ab',avg)-.15)*150+(rate('hr','ab',.03)-.03)*140);
  result.eye=score(62+(rate('bb','pa',.085)-.085)*190-(rate('so','pa',.21)-.21)*80);
  result.speed=score(55+(rate('sb','pa',.015)-.015)*450);
 }else{
  const k9=rate('so','outs',.31)*27,bb9=rate('bb','outs',.12)*27,era=rate('er','outs',.15)*27;
  result.stuff=score(63+(k9-8)*3+(4.1-era)*4);
  result.control=score(66+(3.2-bb9)*9);
  result.stamina=score(30+Math.min(7,rate('outs','g',p.pos==='SP'?15:3)/3)*9);
 }
 return result;
}
export function applyCareerRatings(p:Player,year=2026){
 if(p.generated||p.careerRatingRevision===CAREER_REVISION)return;
 const e=careerEvidence(p),ratings=careerRatings(p,e),elapsed=Math.max(0,year-2026);
 for(const k of keys){const progression=p.careerRatingBase?.[keys.indexOf(k)];p[k]=score(ratings[k]+(progression===undefined?-Math.max(0,p.age-30)*elapsed*.2:p[k]-progression));}
 p.careerRatingBase=keys.map(k=>ratings[k]);p.careerRatingRevision=CAREER_REVISION;
 // Potential remains an estimate. It cannot undercut measured current ability.
 if(e?.birthYear&&p.ageEstimated){p.age=year-e.birthYear;p.ageEstimated=false;}
 p.potential=Math.round(clamp(overall(p)+(p.age<24?15:p.age<28?8:2),1,100));
 if(e?.birthYear&&p.ageEstimated){p.age=year-e.birthYear;p.ageEstimated=false;}
}
export function migrateCareerRatings(g:Game){if(g.match)return g;for(const p of g.players)applyCareerRatings(p,g.year);return g;}
