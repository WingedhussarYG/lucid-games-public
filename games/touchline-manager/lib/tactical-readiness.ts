// Backlog FB-04: tactical understanding, technical growth and match preparation are three separate things.
// - Tactical understanding is kept per part of the plan (shape, style, team orders, player roles). Changing one part
//   costs adaptation for that part only; the others keep what the squad has learned.
// - Technical growth (player experience / rating) comes from technical training, not from tactical sessions.
// - Match preparation is aimed at the next opponent and is used up by that match.
import {z} from 'zod';
import type {Game,Tactics} from './game';
import {DEFAULT_TEAM} from './tactical-roles';

export const READINESS_PARTS=['shape','style','orders','roles'] as const;
export type ReadinessPart=typeof READINESS_PARTS[number];
export const READINESS_LABEL:Record<ReadinessPart,string>={shape:'포메이션·위치',style:'경기 운영(성향·압박·패스)',orders:'팀 지시',roles:'선수 역할·개별 지시'};
const WEIGHT:Record<ReadinessPart,number>={shape:.35,style:.25,orders:.25,roles:.15};
/** Strength lost at zero understanding (the whole plan new); about 4% of a typical side's strength. */
export const MAX_PENALTY=3;
/** Understanding a part falls to when it is changed, unless it was already lower. */
export const CHANGED_FLOOR=40;
export const TACTICAL_SESSION=8,MATCH_EXPOSURE=5,PREP_STEP=.6,PREP_MAX=3;
export type Readiness={v:1;parts:Record<ReadinessPart,{key:string;value:number}>;prep?:{opponent:string;level:number;day:string}};
const part=z.object({key:z.string().max(4000),value:z.number().min(0).max(100)});
export const readinessSchema=z.object({v:z.literal(1),parts:z.object({shape:part,style:part,orders:part,roles:part}),prep:z.object({opponent:z.string().max(100),level:z.number().int().min(1).max(PREP_MAX),day:z.string().max(10)}).optional()});

const sorted=(o:Record<string,unknown>|undefined)=>JSON.stringify(Object.keys(o||{}).sort().map(k=>[k,o![k]]));
export function partKeys(t:Tactics):Record<ReadinessPart,string>{
 return {shape:t.formation+'|'+JSON.stringify(t.positions||[]),style:[t.mentality,t.press,t.passing].join('|'),orders:sorted({...DEFAULT_TEAM,...t.team}),roles:sorted(t.playerRoles)+'|'+sorted(t.instructions as Record<string,unknown>|undefined)};
}
const managed=(g:Game)=>g.career?.mode!=='owner'&&g.career?.clubJob!==null;
/** Understanding of each part of the plan as it stands now (a changed part reads at its post-change value). */
export function readinessView(g:Game){
 const r=g.readiness,keys=partKeys(g.tactics);
 const parts=READINESS_PARTS.map(id=>{const stored=r?.parts[id];const changed=!!stored&&stored.key!==keys[id];const value=!stored?100:changed?Math.min(stored.value,CHANGED_FLOOR):stored.value;return {id,value:Math.round(value*10)/10,changed};});
 const penalty=r?parts.reduce((s,p)=>s+WEIGHT[p.id]*(100-p.value)/100*MAX_PENALTY,0):0;
 return {parts,penalty,prep:r?.prep,tracked:!!r};
}
/** Records the current plan: changed parts drop to the adaptation floor, unchanged ones are untouched. */
export function syncReadiness(g:Game,start=90):Game{
 if(!managed(g))return g;
 const keys=partKeys(g.tactics),r=g.readiness;
 if(!r)return {...g,readiness:{v:1,parts:Object.fromEntries(READINESS_PARTS.map(id=>[id,{key:keys[id],value:start}])) as Readiness['parts']}};
 if(READINESS_PARTS.every(id=>r.parts[id].key===keys[id]))return g;
 return {...g,readiness:{...r,parts:Object.fromEntries(READINESS_PARTS.map(id=>[id,r.parts[id].key===keys[id]?r.parts[id]:{key:keys[id],value:Math.min(r.parts[id].value,CHANGED_FLOOR)}])) as Readiness['parts']}};
}
function gain(g:Game,amount:number):Game{
 g=syncReadiness(g);const r=g.readiness;if(!r)return g;
 // Lower parts improve faster: the squad spends the session on what it knows least.
 return {...g,readiness:{...r,parts:Object.fromEntries(READINESS_PARTS.map(id=>{const p=r.parts[id];return [id,{key:p.key,value:Math.min(100,Math.round((p.value+amount*(1.5-p.value/200))*10)/10)}];})) as Readiness['parts']}};
}
/** Team tactical session: understanding of every part of the current plan rises. */
export const tacticalSession=(g:Game)=>gain(g,TACTICAL_SESSION);
/** Playing a match with the plan also teaches it, a little. */
export const matchExposure=(g:Game)=>managed(g)?gain(g,MATCH_EXPOSURE):g;
/** Preparation for a named opponent; another opponent replaces it, the same one builds up to PREP_MAX sessions. */
export function prepareFor(g:Game,opponent:string|undefined):Game{
 if(!opponent||!managed(g))return g;g=syncReadiness(g);const r=g.readiness!;
 const level=r.prep?.opponent===opponent?Math.min(PREP_MAX,r.prep.level+1):1;
 return {...g,readiness:{...r,prep:{opponent,level,day:g.day}}};
}
/** Strength change for the user's side in a match against `opponent`: preparation minus adaptation. */
export function readinessEdge(g:Game,opponent:string|undefined){
 if(!managed(g))return 0;const v=readinessView(g);
 return (v.prep&&opponent&&v.prep.opponent===opponent?v.prep.level*PREP_STEP:0)-v.penalty;
}
/** After the match: preparation is used up whoever the opponent was, and the plan gains match exposure. */
export function afterMatch(g:Game):Game{
 const out=matchExposure(g);if(!out.readiness?.prep)return out;
 const {prep:_used,...rest}=out.readiness;return {...out,readiness:rest as Readiness};
}
