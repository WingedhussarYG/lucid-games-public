// Backlog SC-01 / SC-02 (baseball adapter of the shared scout-reports module).
// Setting: 'full' (complete information, the old play and the default) or 'reports'. In 'reports' mode the true
// ratings, potential and price of players outside the user's club and its affiliated partners (who share their files)
// are not shown, sorted on or priced from: screens use knowledge()/ratingText()/sortKey()/priceRange()/advice(), which
// only read stored reports. Observing writes a report (day, scope, observer, count, ranges, confidence) and never
// changes a player; opening it again shows the same numbers, only a new observation narrows them.
// Weekly capacity comes from the club's scouting: 3 + scouting facility level + scouts in the club office (max 10);
// a video review costs 1, a game visit 2, an in-depth look 3.
import {observe,reportOf,reportAge,known,recommend,knownScore,priceRange as range,emptyReports,SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,type InfoMode,type Scope,type Known} from './scout-reports';
import type {Game,Player} from './baseball-types';
import {overall,isPitcher,money} from './rules';
import {desk} from './club-desk';
import {groupOf,GROUP_STARTERS} from './player-market-value';
export {SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,reportAge};
export type {InfoMode,Scope};
export const SCOPE_COST:Record<Scope,number>={video:1,live:2,full:3};
const weekOf=(day:string)=>{const d=new Date(day+'T12:00:00Z');d.setUTCDate(d.getUTCDate()-((d.getUTCDay()+6)%7));return d.toISOString().slice(0,10);};
export const infoMode=(g:Game):InfoMode=>g.desk?.scouting?.book.mode||'full';
const scouts=(g:Game)=>(g.office?.staff||[]).filter(s=>s.role==='scout'||s.role==='scout_head');
const clubOf=(g:Game)=>g.teams.find(t=>t.id===g.career.clubJob);
export const scoutSkill=(g:Game)=>Math.max(40,(clubOf(g)?.staff.scout||50),...scouts(g).map(s=>s.rating));
export const weeklyAllowance=(g:Game)=>Math.min(10,3+(clubOf(g)?.facilities.scouting||1)+scouts(g).length);
export const usedThisWeek=(g:Game)=>{const s=g.desk?.scouting;return s&&s.week===weekOf(g.day)?s.used:0;};
export function setInfoMode(g:Game,mode:InfoMode):Game{
 if(mode!=='full'&&mode!=='reports')throw Error('정보 방식을 확인하세요.');
 const d=desk(g),s=d.scouting||{book:emptyReports(mode),week:weekOf(g.day),used:0};d.scouting={...s,book:{...s.book,mode}};return g;
}
/** Clubs whose files the user's club reads in full: its own and affiliated partners (same rule as the directory). */
export function sharesInfo(g:Game,team:string){
 const own=g.career.clubJob||g.teamId;if(team===own)return true;
 return (g.world?.affiliations||[]).some(a=>[a.from,a.to].includes(own)&&[a.from,a.to].includes(team)&&a.end>=g.day);
}
const truth=(p:Player)=>({current:overall(p),potential:Math.round(p.potential)});
/** What the user's club knows about a player. */
export function knowledge(g:Game,p:Player):Known{
 if(infoMode(g)==='full'||sharesInfo(g,p.team))return {source:'true',...truth(p)};
 return known(g.desk?.scouting?.book,g.career.clubJob||g.teamId,{id:p.id,owner:p.team},truth(p));
}
export const hidden=(g:Game,p:Player)=>knowledge(g,p).source!=='true';
export function ratingText(g:Game,p:Player){const k=knowledge(g,p);return k.source==='true'?String(k.current):k.range?`${k.range[0]}–${k.range[1]}`:'?';}
export function potentialText(g:Game,p:Player){const k=knowledge(g,p);return k.source==='true'?String(k.potential):k.potentialRange?`${k.potentialRange[0]}–${k.potentialRange[1]}`:'?';}
/** Sort key that only uses what is known; unknown players sort last. */
export const sortKey=(g:Game,p:Player,weight={current:1,potential:0})=>knownScore(knowledge(g,p),weight);
/** The game's price curve for a rating, used to turn a report range into a price range. */
const priceFor=(p:Player)=>(r:number)=>Math.round(Math.max(10,r-32)**2*11000*(p.age<25?1.35:p.age>34?.65:1));
export function priceRange(g:Game,p:Player){const k=knowledge(g,p);return range(k,priceFor(p));}
export function priceText(g:Game,p:Player){const r=priceRange(g,p);if(!r)return '관찰 필요';return r[0]===r[1]?money(r[0]):`${money(r[0])}–${money(r[1])}`;}
/** Recommendation from what is known against the weakest regular of the user's club in that role group. */
export function advice(g:Game,p:Player){
 const group=groupOf(p.pos),own=g.career.clubJob||g.teamId,mine=g.players.filter(x=>x.team===own&&groupOf(x.pos)===group).map(overall).sort((a,b)=>b-a);
 const bar=mine[GROUP_STARTERS[group]-1]??mine.at(-1)??50,r=recommend(knowledge(g,p),bar);return {...r,label:VERDICT_LABEL[r.verdict]};
}
export function scoutPlayer(g:Game,pid:string,scope:Scope):Game{
 const club=g.career.clubJob;if(!club)throw Error('구단에 소속된 뒤 관찰할 수 있습니다.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 스카우트진이 관찰 업무를 맡습니다.');
 const p=g.players.find(x=>x.id===pid);if(!p||p.team===club)throw Error('다른 구단 선수를 선택하세요.');
 if(!SCOPE_COST[scope])throw Error('관찰 방식을 확인하세요.');
 const week=weekOf(g.day),used=usedThisWeek(g),allow=weeklyAllowance(g);
 if(used+SCOPE_COST[scope]>allow)throw Error(`이번 주 관찰 여력을 모두 썼습니다 (${used}/${allow}).`);
 const d=desk(g),s=d.scouting||{book:emptyReports('full'),week,used:0};
 const observer=scouts(g).sort((a,b)=>b.rating-a.rating)[0]?.name||'스카우트';
 const attrs:Record<string,number>=isPitcher(p)?{stuff:p.stuff,control:p.control,stamina:p.stamina}:{contact:p.contact,power:p.power,eye:p.eye,speed:p.speed,fielding:p.fielding};
 const book=observe(s.book,{club,player:p.id,observer,skill:scoutSkill(g),day:g.day,scope,seed:g.seed},{...truth(p),attrs});
 d.scouting={book:{...book,mode:s.book.mode},week,used:used+SCOPE_COST[scope]};
 const r=reportOf(d.scouting.book,club,p.id)!;
 // trim the oldest reports beyond 400 so long careers stay small
 const rs=d.scouting.book.reports,keys=Object.keys(rs);if(keys.length>400){keys.sort((a,b)=>rs[a].day.localeCompare(rs[b].day));for(const k of keys.slice(0,keys.length-400))delete rs[k];}
 g.news.unshift({date:g.day,text:`관찰 보고서 · ${p.name} · ${SCOPE_LABEL[scope]} · 현재 ${r.current[0]}–${r.current[1]} · 확신 ${r.confidence}%`});return g;
}
export const reportFor=(g:Game,pid:string)=>reportOf(g.desk?.scouting?.book,g.career.clubJob||g.teamId,pid);
export const ATTR_LABEL:Record<string,string>={contact:'컨택',power:'파워',eye:'선구안',speed:'주력',fielding:'수비',stuff:'구위',control:'제구',stamina:'체력'};
