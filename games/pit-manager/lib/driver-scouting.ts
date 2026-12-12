// Backlog SC-01 (observation reports + full-information setting) and SC-02 (report-based search, price and
// recommendation) for Pit Manager, on the shared scout-reports module.
// - Observing never changes a driver. A report keeps its day, scope, observer, count, ranges and confidence; opening it
//   again shows the same numbers, only a new observation narrows them (deterministic noise from the career id).
// - 'reports' mode (new careers): every number about a driver of another team (or a free agent) that ranks, prices or
//   recommends comes from known(): the report estimate or nothing. Own drivers and teams that share data through an
//   active partnership are seen in full. 'full' keeps complete information (older saves start there).
// - AI teams use the same observe()/known() with their own reports (no direct access to true values for rivals' drivers).
import {observe,reportOf,reportAge,known,knownScore,priceRange,recommend,emptyReports,MODE_LABEL,SCOPE_LABEL,VERDICT_LABEL,type Known,type ReportBook,type Scope,type InfoMode,type Range} from './scout-reports';
import type {Driver,Game} from './types';
import {clamp,news,staffSkill,teamOf} from './common';
import {currentAbility,DRIVER_SKILLS} from './driver-development';
import {hasPartnerAccess} from './partnerships';
export {MODE_LABEL,SCOPE_LABEL,VERDICT_LABEL,reportAge,knownScore,priceRange};
export type {Known,InfoMode,Scope};
export type Scouting=ReportBook&{week?:string;used?:number};
/** Observation capacity of the user's team per calendar week; a scope costs 1 (video), 2 (live) or 3 (full). */
export const WEEKLY_CAPACITY=4;
export const SCOPE_COST:Record<Scope,number>={video:1,live:2,full:3};
export const SKILL_LABEL:Record<(typeof DRIVER_SKILLS)[number],string>={pace:'레이스 페이스',qualifying:'예선 페이스',racecraft:'레이스 기술',tyreManagement:'타이어 관리',wet:'우천 주행',consistency:'안정성'};
const mondayOf=(day:string)=>{const t=Date.parse(day+'T12:00:00Z'),w=(new Date(t).getUTCDay()+6)%7;return new Date(t-w*86400000).toISOString().slice(0,10);};
export const infoMode=(g:Game):InfoMode=>g.scouting?.mode||'full';
export function ensureScouting(g:Game,mode:InfoMode='full'){g.scouting??={...emptyReports(mode)};return g.scouting;}
export const usedThisWeek=(g:Game)=>g.scouting?.week===mondayOf(g.day)?g.scouting.used||0:0;
const truth=(d:Driver)=>({current:currentAbility(d),potential:d.potential,attrs:Object.fromEntries(DRIVER_SKILLS.map(k=>[k,d[k]])) as Record<string,number>});
/** Whose numbers a team sees in full: its own drivers and (for the user) teams that share data through a partnership. */
function sees(g:Game,club:string,d:Driver){return d.team===club||(club===g.teamId&&!!d.team&&hasPartnerAccess(g,d.team));}
export type DriverKnowledge=Known&{attrs?:Record<string,Range>;exact?:Record<string,number>;n?:number;scope?:Scope};
/** What `club` knows about a driver (SC-02: the only source for ranking, pricing and recommending other teams' drivers). */
export function driverKnown(g:Game,club:string,d:Driver):DriverKnowledge{
 const full=sees(g,club,d),k=known(g.scouting,club,{id:d.id,owner:full?club:(d.team??'FREE')},truth(d));
 if(k.source==='true')return {...k,exact:truth(d).attrs};
 const r=reportOf(g.scouting,club,d.id);return r?{...k,attrs:r.attrs,n:r.n,scope:r.scope}:k;
}
/** One observation by the user's team. Uses this week's capacity; never changes the driver. */
export function scoutDriver(g:Game,driverId:string,scope:Scope){
 if(!(scope in SCOPE_COST))throw Error('관찰 방식을 확인하세요.');
 const d=g.drivers.find(x=>x.id===driverId);if(!d||d.retiredYear)throw Error('드라이버를 찾을 수 없습니다.');
 if(sees(g,g.teamId,d))throw Error('이미 전체 정보를 볼 수 있는 드라이버입니다.');
 const s=ensureScouting(g),week=mondayOf(g.day),used=s.week===week?s.used||0:0;
 if(used+SCOPE_COST[scope]>WEEKLY_CAPACITY)throw Error(`이번 주 관찰 여력을 모두 썼습니다 (${used}/${WEEKLY_CAPACITY}).`);
 const t=teamOf(g),skill=staffSkill(g,t,'engineer');
 g.scouting={...observe(s,{club:t.id,player:d.id,observer:'engineer',skill,day:g.day,scope,seed:g.id},truth(d)),week,used:used+SCOPE_COST[scope]};
 news(g,`${d.name} 관찰 보고서를 받았습니다.`);
}
/** AI teams observe with the same function (their engineering staff skill); no capacity record is kept for them. */
export function aiObserve(g:Game,club:string,d:Driver){
 const s=ensureScouting(g);if(s.mode==='full'||sees(g,club,d))return;const r=reportOf(s,club,d.id);if(r&&reportAge(r,g.day).days<120)return;
 const keep={week:s.week,used:s.used};g.scouting={...observe(s,{club,player:d.id,observer:'engineer',skill:staffSkill(g,teamOf(g,club),'engineer'),day:g.day,scope:'live',seed:g.id},truth(d)),...keep};
}
export function setInfoMode(g:Game,mode:string){if(mode!=='full'&&mode!=='reports')throw Error('정보 방식을 확인하세요.');const s=ensureScouting(g);g.scouting={...s,mode};news(g,`선수 정보 방식: ${MODE_LABEL[mode]}`);}
/** Reports older than two seasons are dropped at the season change (the save stays small; the driver can be observed again). */
export function pruneReports(g:Game){const s=g.scouting;if(!s)return;const keep=Object.fromEntries(Object.entries(s.reports).filter(([,r])=>reportAge(r,g.day).days<=730));g.scouting={...s,reports:keep};}
/** Recommendation for the user against the weaker of the current race drivers. */
export function driverAdvice(g:Game,d:Driver){const t=teamOf(g),k=driverKnown(g,g.teamId,d),best=Math.min(...t.drivers.map(id=>g.drivers.find(x=>x.id===id)).filter(Boolean).map(x=>currentAbility(x!)),99);return {known:k,...recommend(k,best)};}
/** Estimated pace for pricing from what is known (falls back to the public salary scale when nothing is known). */
export function estimatedPace(k:DriverKnowledge,d:Driver){if(k.exact)return k.exact.pace;const r=k.attrs?.pace;return r?(r[0]+r[1])/2:k.current??clamp(55+d.salary/150000,40,99);}
/** SC-02 for shared roster screens: drivers of other teams carry only what the user knows (estimate or nothing), so
 * sorting and the ability column never use hidden true values. Own and data-sharing teams keep their real numbers. */
export function maskedDrivers(g:Game){
 if(infoMode(g)==='full')return g.drivers;
 return g.drivers.map(d=>{const k=driverKnown(g,g.teamId,d);if(k.source==='true')return d;const r=k.attrs;
  const mid=(key:string)=>r?.[key]?(r[key][0]+r[key][1])/2:undefined;
  return {...d,rating:k.current??-1,potential:k.potential??0,scouted:k.source!=='none',estimated:true,pace:mid('pace')??0,qualifying:mid('qualifying')??0,racecraft:mid('racecraft')??0,tyreManagement:mid('tyreManagement')??0,wet:mid('wet')??0,consistency:mid('consistency')??0} as Driver&{rating:number;scouted:boolean;estimated:boolean};});
}
