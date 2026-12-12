import type {Game} from './game';
// Long careers: detailed history is kept for the current and the previous season only; older seasons stay as summaries
// (club records and trophies, the user's season history, each competition's latest finals). Pure, deterministic and
// idempotent: it runs at each year rollover (settleLifecycle) and on every load (validateGame), and never touches
// anything the simulation reads beyond the windows below.
/** Finished competitions kept per competition: the season-records panel shows six; cups and qualification read four years back. */
export const ARCHIVE_PER_COMPETITION=6;
/** First day of the season before the current one (seasons run August–July). */
export function detailCutoff(day:string){
 const y=Number(day.slice(0,4)),start=day.slice(5)>='08-01'?y:y-1;
 return `${start-1}-08-01`;
}
export function compactHistory(g:Game):Game{
 if(!g||typeof g.day!=='string'||!/^\d{4}-\d{2}-\d{2}/.test(g.day))return g;
 const cutoff=detailCutoff(g.day),year=Number(g.day.slice(0,4));let out=g;
 // Retirements: this year's and last year's (news and the retired-players panel) plus everyone who joined a club's staff.
 // Ids need no record beyond that: generated ids carry their year, and database players are only added when the world is
 // created (createWorld), so a retired id is never issued again.
 const retired=g.lifecycle?.retired;
 if(retired?.some(r=>r.year<year-1&&!r.job))out={...out,lifecycle:{...g.lifecycle!,retired:retired.filter(r=>r.year>=year-1||!!r.job)}};
 // Finished competitions: the newest ARCHIVE_PER_COMPETITION of each (the archive is appended season by season).
 const archive=g.world?.archive;
 if(archive?.length){
  const seen=new Map<string,number>(),keep=new Array<boolean>(archive.length);
  for(let i=archive.length-1;i>=0;i--){const n=(seen.get(archive[i].competition)||0)+1;seen.set(archive[i].competition,n);keep[i]=n<=ARCHIVE_PER_COMPETITION;}
  if(keep.some(k=>!k))out={...out,world:{...out.world!,archive:archive.filter((_,i)=>keep[i])}};
 }
 // Cash book and office lines: this season and the last (monthly totals stay in accounts.months).
 const accounts=g.managerFeatures?.accounts;
 if(accounts?.entries.some(e=>e.date<cutoff))out={...out,managerFeatures:{...out.managerFeatures!,accounts:{...accounts,entries:accounts.entries.filter(e=>e.date>=cutoff)}}};
 const office=g.office;
 if(office?.entries.some(e=>e.day<cutoff))out={...out,office:{...office,entries:office.entries.filter(e=>e.day>=cutoff)}};
 const business=g.business;
 if(business?.reports.some(r=>r.day<cutoff))out={...out,business:{...business,reports:business.reports.filter(r=>r.day>=cutoff)}};
 // Transfer log (capped at 10,000 by the AI market): this season and the last, every move of the user's club (the board
 // reads its all-time spending), and each current free agent's latest release (the market reads the former club from it).
 const transfers=g.transfers;
 if(transfers?.some(t=>t.day<cutoff)){
  const free=new Set(g.players.filter(p=>p.teamId==='FREE').map(p=>p.name)),released=new Set<string>();
  const kept=transfers.filter(t=>{
   if(t.day>=cutoff||t.to===g.teamId||t.from===g.teamId)return true;
   if(t.to==='FREE'&&free.has(t.player)&&!released.has(t.player)){released.add(t.player);return true;}
   return false;
  });
  if(kept.length!==transfers.length)out={...out,transfers:kept};
 }
 return out;
}
