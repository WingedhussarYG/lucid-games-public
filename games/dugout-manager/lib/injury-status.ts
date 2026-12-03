import {absoluteDay,recovering,type Injury} from './health';
import {realPersonId} from './player-nationality';
const SPORT:string='baseball';
export const injuryDay=(g:any)=>absoluteDay(g.day,g.year);
const athleteId=(p:any):string=>realPersonId(p);
/** Read-only: opening a medical report must never advance recovery or roll an event. */
export function injuryFor(g:any,p:any):Injury|undefined{
 if(!g||!p)return;const day=injuryDay(g),id=athleteId(p);
 const pending=[...(g.match?.healthEvents||[]),...(g.career?.national?.match?.healthEvents||[])].filter((r:Injury)=>r.athlete===id&&recovering(r,day));
 const saved=g.managerFeatures?.health?.records[id] as Injury|undefined;
 const records=[...pending,...(recovering(saved,day)?[saved!]:[])].sort((a,b)=>b.onset-a.onset||b.until-a.until);
 if(records.length)return records[0];
 // Old saves may only contain a duration/date. Do not invent a diagnosis or body area.
 const until=SPORT==='football'?day+(Number(p.injury)||0):SPORT==='esports'?(p.injuredUntil>10000?p.injuredUntil:p.injuredUntil>g.day?absoluteDay(p.injuredUntil,g.year):0):p.injuryUntil?absoluteDay(p.injuryUntil):0;
 if(until>day)return {event:'legacy:'+id,athlete:id,diagnosis:'legacy',area:'unspecified',severity:'moderate',restriction:'out',onset:day,baseDays:until-day,minimum:day,until,progress:0,lastRecovery:day,attentionUntil:until,protected:false,clearance:0};
}
/** Automatic selection rests every recovering athlete, including reduced-workload cases. */
export const selectionHealthy=(g:any,p:any)=>!!p&&!injuryFor(g,p);
export function injuredRoster(g:any,athletes?:any[]):any[]{
 if(!g)return [];const own=g.career?.clubJob||g.career?.job||g.club||g.teamId,called=new Set<string>(g.career?.national?.squad||[]);
 for(const id of g.managerFeatures?.national?.['national:'+g.national]?.confirmed||[])called.add(id);
 const national=g.career?.nationalJob;
 if(national){const tours=(g.tournaments||[]).filter((t:any)=>t.teams.includes(national)&&t.end>=g.day).sort((a:any,b:any)=>a.date.localeCompare(b.date));for(const id of tours[0]?.rosters?.[national]||[])called.add(id);}
 const seen=new Set<string>();return (athletes||(g.players||g.drivers||[]).filter((p:any)=>(p.teamId||p.team)===own||called.has(p.id))).filter((p:any)=>{const id=athleteId(p);if(seen.has(id)||!injuryFor(g,p))return false;seen.add(id);return true;});
}
