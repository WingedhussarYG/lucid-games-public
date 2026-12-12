// Backlog SC-01 / SC-02 (football adapter of the shared scout-reports module).
// Setting: 'full' (complete information — the old play and the default for existing saves) or 'reports'.
// In 'reports' mode the true rating, potential and trade price of every player outside the user's club and its
// active affiliates (who share their reports) are hidden: other AGL rosters, free agents, draft prospects, high-school
// recruits and portal transfers. Screens read marketKnowledge()/ratingText()/potentialText()/priceText() and sort with
// knownEstimate(), which only use stored reports. Observing writes a report and never changes a player.
// Weekly capacity: 2 + scouting facility level + scout staff rating / 30 (at most 10 units). A film review costs 1,
// a game visit 2, an in-depth study (workout and interviews) 3. The scout staff rating sets the accuracy.
import {z} from 'zod';
import {observe,reportOf,reportAge,known,recommend,emptyReports,SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,type InfoMode,type Scope,type Known,type ScoutReport} from './scout-reports';
import type {Game,Player} from './football-types';
import {news,teamOf} from './football-common';
import {activeAffiliations} from './football-management';
import {STARTERS} from './football-roles';
import {tradePrice} from './trade-value';
export {SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,reportAge};
export type {InfoMode,Scope,ScoutReport};
export type Scouting={book:{v:1;mode:InfoMode;reports:Record<string,ScoutReport>};week:number;used:number};
const range=z.tuple([z.number().finite(),z.number().finite()]);
export const scoutingSchema=z.object({book:z.object({v:z.literal(1),mode:z.enum(['full','reports']),reports:z.record(z.object({player:z.string().max(150),club:z.string().max(150),observer:z.string().max(100),day:z.string().max(10),scope:z.enum(['video','live','full']),n:z.number().int().min(0).max(1000),current:range,potential:range,mid:z.object({current:z.number(),potential:z.number()}),confidence:z.number().min(0).max(100),attrs:z.record(range).optional()}))}),week:z.number().int(),used:z.number().int().min(0).max(100)});
export const SCOPE_NAME:Record<Scope,string>={video:'경기 영상 분석',live:'경기장 관찰',full:'집중 관찰(테스트·면담)'};
const COST:Record<Scope,number>={video:1,live:2,full:3};
const WEEK=604800000,weekOf=(day:string)=>Math.floor(Date.parse(day+'T12:00:00Z')/WEEK);
export const infoMode=(g:Game):InfoMode=>g.scouting?.book.mode||'full';
export const scoutSkill=(g:Game)=>Math.max(35,teamOf(g).staff.scout);
export const weeklyAllowance=(g:Game)=>{const t=teamOf(g);return Math.min(10,2+t.facilities.scouting+Math.floor(t.staff.scout/30));};
export const usedThisWeek=(g:Game)=>g.scouting&&g.scouting.week===weekOf(g.day)?g.scouting.used:0;
export const scopeCost=COST;
export function setInfoMode(g:Game,mode:InfoMode):Game{
 if(mode!=='full'&&mode!=='reports')throw Error('정보 방식을 확인하세요.');
 const s=g.scouting||{book:emptyReports(mode),week:weekOf(g.day),used:0};
 return {...g,scouting:{...s,book:{...s.book,mode}}};
}
/** Clubs whose players the user sees in full: his own and active affiliates (they share reports). */
const sharesInfo=(g:Game,team:string)=>team===g.teamId||activeAffiliations(g).some(a=>a.partner===team);
export function marketKnowledge(g:Game,p:Player):Known{
 const truth={current:Math.round(p.rating),potential:p.potential};
 if(infoMode(g)==='full'||sharesInfo(g,p.team))return {source:'true',...truth};
 return known(g.scouting?.book,g.teamId,{id:p.id,owner:p.team},truth);
}
export const hiddenFor=(g:Game,p:Player)=>marketKnowledge(g,p).source!=='true';
export function ratingText(g:Game,p:Player){const k=marketKnowledge(g,p);return k.source==='true'?String(Math.round(p.rating)):k.range?`${k.range[0]}–${k.range[1]}`:'?';}
export function potentialText(g:Game,p:Player){const k=marketKnowledge(g,p);return k.source==='true'?String(p.potential):k.potentialRange?`${k.potentialRange[0]}–${k.potentialRange[1]}`:'?';}
/** Trade price as the user can know it: exact with full information, a range from the report's estimate otherwise. */
export function priceText(g:Game,p:Player){
 const k=marketKnowledge(g,p);if(k.source==='true')return `${tradePrice(g,p,g.teamId).ask}점`;if(!k.range)return '관찰 필요';
 const at=(r:number)=>tradePrice(g,{...p,rating:r,potential:Math.max(r,k.potential||r)},g.teamId).ask;return `${at(k.range[0])}–${at(k.range[1])}점`;
}
/** Estimator for list sorting: undefined with full information (lists keep their own ordering). */
export function knownEstimate(g:Game):((p:any)=>{current:number;potential:number}|undefined)|undefined{
 if(infoMode(g)==='full')return undefined;
 return (p:any)=>{if(!p||p.rating===undefined||!p.id)return undefined;const k=marketKnowledge(g,p as Player);return k.source==='none'?undefined:{current:k.current!,potential:k.potential!};};
}
/** Recommendation from what is known, against the user's weakest starter at the position. */
export function advice(g:Game,p:Player){
 const mine=g.players.filter(x=>x.team===g.teamId&&x.pos===p.pos).sort((a,b)=>b.rating-a.rating),bar=mine[STARTERS[p.pos]-1]?.rating??mine.at(-1)?.rating??45;
 const r=recommend(marketKnowledge(g,p),Math.round(bar));return {...r,label:VERDICT_LABEL[r.verdict]};
}
export function scoutPlayer(g:Game,pid:string,scope:Scope):Game{
 if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');
 if(!g.career.job||g.career.job!==g.teamId)throw Error('구단에 소속된 뒤 관찰할 수 있습니다.');
 const p=g.players.find(x=>x.id===pid);if(!p||p.team===g.teamId)throw Error('다른 구단 선수를 선택하세요.');
 if(!COST[scope])throw Error('관찰 방식을 확인하세요.');
 const week=weekOf(g.day),used=usedThisWeek(g),allow=weeklyAllowance(g);
 if(used+COST[scope]>allow)throw Error(`이번 주 관찰 여력을 모두 썼습니다 (${used}/${allow}).`);
 const s=g.scouting||{book:emptyReports('full'),week,used:0};
 const observer=g.office?.staff.find(x=>x.role==='scout')?.name||'스카우트진';
 const book=observe(s.book,{club:g.teamId,player:p.id,observer,skill:scoutSkill(g),day:g.day,scope,seed:g.seed},{current:Math.round(p.rating),potential:p.potential,attrs:{speed:p.speed,power:p.power,skill:p.skill}});
 const r=reportOf(book,g.teamId,p.id)!;
 g.scouting={book:{...book,mode:s.book.mode},week,used:used+COST[scope]};
 news(g,`관찰 보고서 · ${p.name} · ${SCOPE_NAME[scope]} · 현재 ${r.current[0]}–${r.current[1]} · 확신 ${r.confidence}%`);
 return g;
}
export const reportFor=(g:Game,pid:string)=>reportOf(g.scouting?.book,g.teamId,pid);
