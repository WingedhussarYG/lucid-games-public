// Backlog SC-01 (observation reports and the full-information setting) and SC-02 (report-based search, sorting and
// recommendation), e-Champion adapter of the shared scout-reports module.
// 'full' (the default, also for older saves) keeps the old complete-information play. In 'reports' mode the abilities
// of other clubs' players (rating and the six skills) are known only through reports: the market sorts, shows and
// recommends them from the report, never from the true value. Observing never changes a player, and opening a report
// again never re-rolls it; only a new observation refines it. Public facts (stats, contract, wage) stay visible.
import {z} from 'zod';
import type {GameState,Player} from './types';
import {observe,known,knownScore,reportOf,reportAge,recommend,emptyReports,SCOPE_DAYS,type InfoMode,type Scope,type Known,type ReportBook} from './scout-reports';

export const SKILL_KEYS=['laning','mechanics','teamfight','vision','macro','pool'] as const;
const today=(s:Pick<GameState,'year'|'day'>)=>new Date(Date.UTC(s.year,0,1+s.day)).toISOString().slice(0,10);
/** What a report estimates: current rating, the rating he can reach (rating plus the growth room the engine allows) and the skills. */
export const truthOf=(p:Player)=>({current:Math.round(p.rating),potential:Number.isFinite(p.potential)?Math.round(p.potential!):Math.min(99,Math.round(p.rating+Math.max(0,7-p.growth))),attrs:Object.fromEntries(SKILL_KEYS.map(k=>[k,Math.round(p.skills[k])]))});
export const infoMode=(s:GameState):InfoMode=>s.scouting?.mode||'full';
export function setInfoMode(s:GameState,mode:InfoMode){if(mode!=='full'&&mode!=='reports')throw Error('정보 방식을 선택하세요.');s.scouting={...(s.scouting||emptyReports(mode)),mode};}
/** True when this player's abilities are hidden behind reports for the user. */
export const hidden=(s:GameState,p:Player)=>infoMode(s)==='reports'&&p.team!==s.club;
export const knownOf=(s:GameState,p:Player):Known=>known(s.scouting,s.club,{id:p.id,owner:p.team},truthOf(p));
export const reportFor=(s:GameState,p:Player)=>reportOf(s.scouting,s.club,p.id);
export function observerOf(s:GameState){const scout=s.staff.filter(x=>x.team===s.club&&/스카우트|분석/.test(x.job)).sort((a,b)=>b.rating-a.rating)[0];return scout?{name:scout.handle,skill:scout.rating,staff:true}:{name:s.manager,skill:45,staff:false};}
/** Observations per 7 days: four, plus three for each scout or analyst on the staff. */
export function scoutCapacity(s:GameState){const staff=s.staff.filter(x=>x.team===s.club&&/스카우트|분석/.test(x.job)).length,now=Date.parse(today(s));
 const used=Object.values(s.scouting?.reports||{}).filter(r=>r.club===s.club&&now-Date.parse(r.day)<7*86400000).length;return {total:4+3*staff,used};}
export function nextObservation(s:GameState,p:Player,scope:Scope){const r=reportFor(s,p);if(!r)return;const d=new Date(Date.parse(r.day)+SCOPE_DAYS[scope]*86400000).toISOString().slice(0,10);return d>today(s)?d:undefined;}
export function observePlayer(s:GameState,id:string,scope:Scope){
 if(infoMode(s)!=='reports')throw Error('완전 정보 설정에서는 관찰 보고서가 필요 없습니다.');
 const p=s.players.find(x=>x.id===id);if(!p)throw Error('선수를 찾지 못했습니다.');if(p.team===s.club)throw Error('우리 구단 선수는 관찰할 필요가 없습니다.');
 const wait=nextObservation(s,p,scope);if(wait)throw Error(`이 선수의 다음 관찰은 ${wait}부터 가능합니다.`);
 const cap=scoutCapacity(s);if(cap.used>=cap.total)throw Error(`이번 주 관찰 가능 횟수(${cap.total}회)를 모두 썼습니다.`);
 const o=observerOf(s);s.scouting=observe(s.scouting||emptyReports('reports'),{club:s.club,player:id,observer:o.name,skill:o.skill,day:today(s),scope,seed:s.id},truthOf(p));
 // keep the book bounded: the oldest reports go first
 const list=Object.entries(s.scouting.reports);if(list.length>600){list.sort((a,b)=>a[1].day.localeCompare(b[1].day));for(const [k] of list.slice(0,list.length-600))delete s.scouting.reports[k];}
}
/** Sort value from what the user knows (undefined = the key is public, sort as before). Unknown players go last. */
export function knownSortValue(s:GameState,p:Player,key:string):number|undefined{
 if(!hidden(s,p))return;const k=knownOf(s,p);
 if(key==='rating')return knownScore(k);
 if((SKILL_KEYS as readonly string[]).includes(key)){const r=reportFor(s,p)?.attrs?.[key];return r?(r[0]+r[1])/2:-Infinity;}
}
/** Recommendation against the best player we have in his position (SC-02). */
export function adviceFor(s:GameState,p:Player){const best=Math.max(0,...s.players.filter(q=>q.team===s.club&&q.role===p.role).map(q=>q.rating));return recommend(knownOf(s,p),Math.round(best));}
export function reportView(s:GameState,p:Player){const r=reportFor(s,p);return r?{report:r,age:reportAge(r,today(s))}:undefined;}
const range=z.tuple([z.number().finite(),z.number().finite()]);
export const scoutingSchema=z.object({v:z.literal(1),mode:z.enum(['full','reports']),reports:z.record(z.string().max(200),z.object({player:z.string().max(120),club:z.string().max(120),observer:z.string().max(120),day:z.string().max(10),scope:z.enum(['video','live','full']),n:z.number().int().min(1).max(10000),current:range,potential:range,mid:z.object({current:z.number().finite(),potential:z.number().finite()}),confidence:z.number().finite(),attrs:z.record(z.string().max(20),range).optional()})).refine(r=>Object.keys(r).length<=600)});
export type {ReportBook,InfoMode,Scope,Known};
/** Market comparator in report mode (undefined when the key is public or nothing is hidden). Unknown players last. */
export function compareKnown(s:GameState,a:Player,b:Player,key:string,dir:'asc'|'desc'):number|undefined{
 const x=knownSortValue(s,a,key),y=knownSortValue(s,b,key);if(x===undefined&&y===undefined)return;
 const own=(p:Player)=>key==='rating'?p.rating:(p.skills as Record<string,number>)[key]??0,av=x??own(a),bv=y??own(b);
 if(av===bv)return 0;if(av===-Infinity)return 1;if(bv===-Infinity)return -1;return dir==='asc'?av-bv:bv-av;
}
