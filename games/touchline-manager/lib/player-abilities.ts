import data from './data/abilities.json';
import type {Player,RawPlayer,Team} from './game';
import {canonicalPosition} from './formations';
import {attributeGroup,groupExtra} from './player-growth';
type Reference={previousRating?:number;attributes?:Record<string,number>;rating:number;potential:number;positions:string[];source:string;reference:string;value:number;wage:number};
export const ABILITY_REVISION='2026-09-30.2';
const references=data as Record<string,Reference>;
const level:Record<string,number>={eng:74,esp:72,ger:72,ita:72,fra:70,por:67,ned:67,sco:64,bel:65,tur:67,bra:68,arg:66,usa:65,jpn:63,kor:62,ksa:63,mex:65,chn:58,rsa:58,egy:61,ind:52,aus:59};
export function abilityFor(p:RawPlayer,t:Team){
 const r=references[p.id];
 if(r)return {rating:r.rating,potential:Math.max(r.rating,r.potential),pos:canonicalPosition(r.positions[0]),positions:r.positions.map(canonicalPosition),abilitySource:r.source,abilityReference:r.reference,abilityBasis:'reference' as const,abilityRevision:ABILITY_REVISION,abilityBase:r.rating};
 const age=p.age,base=(level[t.league.split('.')[0]]||60)-(t.league.endsWith('.2')?8:0),rating=Math.max(25,Math.min(85,base-(age<21?(21-age)*2:age>31?(age-31)*1.5:0)));
 const pos=canonicalPosition(p.pos),broad=['D','DF','M','MF','F','FW'].includes(p.pos);
 const positions=p.positions?.length?p.positions.map(canonicalPosition):[pos];
 return {rating:Math.round(rating),potential:Math.min(100,Math.round(rating+(age<25?(25-age)*1.2:0))),pos,positions,abilitySource:'연령·리그 수준 기반 추정 · 세부 능력 자료 없음',abilityBasis:'estimated' as const,abilityRevision:ABILITY_REVISION,abilityBase:Math.round(rating),positionEstimated:broad};
}
export function enrichLegacyPlayer(p:Player,t:Team):Player {
 if(p.generated||p.abilityRevision===ABILITY_REVISION)return p;
 const ref=abilityFor(p,t),reference=references[p.id];
 if(reference){const growth=p.abilityBase!==undefined?p.rating-p.abilityBase:p.abilityBasis==='reference'?p.rating-(reference.previousRating??reference.rating):0;const rating=Math.max(1,Math.min(100,ref.rating+growth));const trained=p.positionSkills?Object.keys(p.positionSkills).filter(k=>(p.positionSkills?.[k]||0)>=65):[];const pos=(p.positionSkills||p.individualTraining?.focus==='position')&&p.pos!==ref.pos?p.pos:ref.pos;return {...p,...ref,pos,positions:[...new Set([pos,...ref.positions,...trained])],rating,potential:Math.max(rating,ref.potential),positionSkills:p.positionSkills,positionEstimated:false};}
 // Preserve developed ability in ongoing careers; remove guessed extra positions.
 return {...p,abilityRevision:ABILITY_REVISION,abilityBase:p.abilityBase??p.rating,positions:p.positionEstimated?[canonicalPosition(p.pos),...Object.keys(p.positionSkills||{}).filter(k=>(p.positionSkills?.[k]||0)>=65)]:p.positions||ref.positions,abilitySource:p.abilitySource||ref.abilitySource,abilityBasis:p.abilityBasis||'estimated',pos:canonicalPosition(p.pos)};
}

const attributeNames:Record<string,string>={pace:'속도',shooting:'슈팅',passing:'패스',dribbling:'드리블',defending:'수비',physic:'피지컬',goalkeeping_diving:'다이빙',goalkeeping_handling:'핸들링',goalkeeping_kicking:'킥',goalkeeping_positioning:'위치 선정',goalkeeping_reflexes:'반사 신경'};
const youthLabels:Record<string,string>={pace:'속도',shooting:'슈팅',passing:'패스',defending:'수비',physical:'피지컬',goalkeeping:'골키핑'};
export function retiringSkill(p:Player,pick:number):{key:string;value:number}|undefined{
 let values=Object.entries(p.generatedSkills||{}).filter(([k])=>k in youthLabels);
 if(!values.length){
  const r=references[p.id];
  if(r?.attributes){
   values=Object.entries(r.attributes).flatMap(([key,v])=>{
    const k=key==='physic'?'physical':key.startsWith('goalkeeping_')?'goalkeeping':key;
    return k in youthLabels?[[k,Math.max(1,Math.min(100,v+p.rating-r.rating))] as [string,number]]:[];
   });
  }
 }
 // Older estimated players have an observed overall and potential even without skill-level source data.
 if(!values.length)values=[['rating',p.rating],['potential',p.potential]];
 const [key,value]=values[pick%values.length];return {key,value};
}
// DV-02: each value also carries its group's own growth or ageing (lib/player-growth.ts).
const groupAdj=(p:Player,key:string)=>{const g=attributeGroup(key);return g?groupExtra(p,g):0;};
export function playerAttributes(p:Player){if(p.generatedSkills)return Object.entries(p.generatedSkills).map(([key,value])=>({name:youthLabels[key]||key,value:Math.round(Math.max(1,Math.min(100,value+groupAdj(p,key))))}));const r=references[p.id];return r?.attributes?Object.entries(r.attributes).map(([key,value])=>({name:attributeNames[key]||key,value:Math.round(Math.max(1,Math.min(100,value+p.rating-r.rating+groupAdj(p,key))))})):[];}

/** Raw detailed abilities for the match engine (same adjustment as the profile screen); undefined when there is no data. */
export function abilityValues(p:Player):{shooting?:number;passing?:number;dribbling?:number;defending?:number;keeping?:number}|undefined{
 const fit=(v:number|undefined)=>v===undefined?undefined:Math.max(1,Math.min(100,v));
 if(p.generatedSkills){const s=p.generatedSkills;return {shooting:fit(s.shooting),passing:fit(s.passing),defending:fit(s.defending),keeping:fit(s.goalkeeping)};}
 const r=references[p.id],a=r?.attributes;if(!a)return undefined;
 const d=p.rating-r.rating,goal=['goalkeeping_diving','goalkeeping_handling','goalkeeping_positioning','goalkeeping_reflexes'].map(k=>a[k]).filter(v=>typeof v==='number');
 return {shooting:fit(a.shooting===undefined?undefined:a.shooting+d),passing:fit(a.passing===undefined?undefined:a.passing+d),dribbling:fit(a.dribbling===undefined?undefined:a.dribbling+d),defending:fit(a.defending===undefined?undefined:a.defending+d),keeping:goal.length?fit(goal.reduce((x,y)=>x+y,0)/goal.length+d):undefined};
}
