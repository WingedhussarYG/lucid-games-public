// Backlog SC-01 / SC-02 (football adapter of the shared scout-reports module).
// Setting: 'full' (complete information, the old play and the default for existing saves) or 'reports'.
// In 'reports' mode the true rating, potential and value of players outside the user's club, the national squad
// and affiliated clubs (which share their information) are hidden; screens use marketKnowledge()/ratingText()/
// priceText()/sortValue(), which only read the stored reports. Observing writes a report and never changes a player.
// Observations are limited per week by the scouting staff (4 + scouts in the club office, at most 10 units; a video
// review costs 1, a match visit 2, an in-depth study 3).
import {observe,reportOf,reportAge,known,recommend,emptyReports,SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,type InfoMode,type Scope,type Known,type ReportBook,type ScoutReport} from './scout-reports';
import {money,role,notify,type Game,type Player} from './game';
export {SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,reportAge};
export type {InfoMode,Scope,ScoutReport};
export type Scouting={book:ReportBook;week:number;used:number};
const COST:Record<Scope,number>={video:1,live:2,full:3};
const WEEK=604800000;
export const infoMode=(g:Game):InfoMode=>g.scouting?.book.mode||'full';
const weekOf=(day:string)=>Math.floor(Date.parse(day)/WEEK);
const scouts=(g:Game)=>(g.office?.staff||[]).filter(s=>s.role==='scout'||s.role==='scout_head');
export const scoutSkill=(g:Game)=>Math.max(45,...scouts(g).map(s=>s.rating));
export const weeklyAllowance=(g:Game)=>Math.min(10,4+scouts(g).length);
export const usedThisWeek=(g:Game)=>g.scouting&&g.scouting.week===weekOf(g.day)?g.scouting.used:0;
export function setInfoMode(g:Game,mode:InfoMode):Game{
 if(mode!=='full'&&mode!=='reports')throw Error('정보 방식을 확인하세요.');
 const s=g.scouting||{book:emptyReports(mode),week:weekOf(g.day),used:0};
 return {...g,scouting:{...s,book:{...s.book,mode}}};
}
/** Clubs whose players the user's club sees in full: its own, and partners that share information (same rule as the
 * people screen's affiliation check). */
function sharesInfo(g:Game,id:string){
 const own=g.teamId,day=g.day,x=g as unknown as Record<string,any>;if(id===own)return true;
 return (x.business?.links||[]).some((l:any)=>[l.a,l.b].includes(own)&&[l.a,l.b].includes(id)&&l.end>=day)||(x.world?.affiliations||[]).some((l:any)=>[l.from,l.to].includes(own)&&[l.from,l.to].includes(id)&&l.end>=day)||(x.scoutingAffiliations||[]).includes(id);
}
export function marketKnowledge(g:Game,p:Player):Known{
 const truth={current:p.rating,potential:p.potential};
 if(infoMode(g)==='full'||sharesInfo(g,p.teamId)||g.career?.national?.squad.includes(p.id))return {source:'true',...truth};
 return known(g.scouting?.book,g.teamId,{id:p.id,owner:p.teamId},truth);
}
export const hiddenFor=(g:Game,p:Player)=>marketKnowledge(g,p).source!=='true';
/** Value scale used for estimates (the same curve the world uses to price a player of that rating). */
export const valueForRating=(r:number)=>Math.max(100000,Math.round(Math.max(0,r-38)**3*300/100000)*100000);
export function ratingText(g:Game,p:Player){const k=marketKnowledge(g,p);return k.source==='true'?String(p.rating):k.range?`${k.range[0]}–${k.range[1]}`:'?';}
export function potentialText(g:Game,p:Player){const k=marketKnowledge(g,p);return k.source==='true'?String(p.potential):k.potentialRange?`${k.potentialRange[0]}–${k.potentialRange[1]}`:'?';}
export function priceText(g:Game,p:Player){const k=marketKnowledge(g,p);if(k.source==='true')return money(p.value);if(!k.range)return '관찰 필요';return `${money(valueForRating(k.range[0]))}–${money(valueForRating(k.range[1]))}`;}
/** Sort value for list screens: what is known, -Infinity when nothing is (callers put those last). */
export function sortValue(g:Game,p:Player,key:string):number|string|undefined{
 if(key!=='rating'&&key!=='potential'&&key!=='value')return undefined;
 const k=marketKnowledge(g,p);if(k.source==='true')return key==='rating'?p.rating:key==='potential'?p.potential:p.value;
 if(k.source==='none')return -Infinity;return key==='rating'?k.current!:key==='potential'?k.potential!:valueForRating(k.current!);
}
/** Recommendation from what is known against the weakest regular starter of the user's club in that role group. */
export function advice(g:Game,p:Player){
 const group=role(p.pos),mine=g.players.filter(x=>x.teamId===g.teamId&&role(x.pos)===group).sort((a,b)=>b.rating-a.rating);
 const bar=mine[({GK:0,DF:3,MF:2,FW:2} as Record<string,number>)[group]??2]?.rating??mine.at(-1)?.rating??50;
 const r=recommend(marketKnowledge(g,p),bar);return {...r,label:VERDICT_LABEL[r.verdict]};
}
export function scoutPlayer(g:Game,pid:string,scope:Scope):Game{
 if(g.career?.clubJob===null)throw Error('구단에 소속된 뒤 관찰할 수 있습니다.');
 const p=g.players.find(x=>x.id===pid);if(!p||p.teamId===g.teamId)throw Error('다른 구단 선수를 선택하세요.');
 if(!COST[scope])throw Error('관찰 방식을 확인하세요.');
 const week=weekOf(g.day),used=usedThisWeek(g),allow=weeklyAllowance(g);
 if(used+COST[scope]>allow)throw Error(`이번 주 관찰 여력을 모두 썼습니다 (${used}/${allow}).`);
 const s=g.scouting||{book:emptyReports('full'),week,used:0};
 const observer=scouts(g).sort((a,b)=>b.rating-a.rating)[0]?.name||'스카우트';
 const attrs=p.generatedSkills?Object.fromEntries(Object.entries(p.generatedSkills).filter(([,v])=>typeof v==='number')) as Record<string,number>:undefined;
 const book=observe(s.book,{club:g.teamId,player:p.id,observer,skill:scoutSkill(g),day:g.day,scope,seed:g.id||g.teamId},{current:p.rating,potential:p.potential,attrs});
 const r=reportOf(book,g.teamId,p.id)!;
 return notify({...g,scouting:{book:{...book,mode:s.book.mode},week,used:used+COST[scope]}},'관찰 보고서',`${p.name} · ${SCOPE_LABEL[scope]} · 현재 ${r.current[0]}–${r.current[1]} · 확신 ${r.confidence}%`);
}
export const reportFor=(g:Game,pid:string)=>reportOf(g.scouting?.book,g.teamId,pid);
export const scopeCost=COST;
/** Estimator for generic list filters: undefined in full mode (lists keep their own ordering). */
export function knownEstimate(g:Game):((p:any)=>{current:number;potential:number}|undefined)|undefined{
 if(infoMode(g)==='full')return undefined;
 return (p:any)=>{if(!p||p.rating===undefined||!p.id)return undefined;const k=marketKnowledge(g,p as Player);return k.source==='none'?undefined:{current:k.current!,potential:k.potential!};};
}
