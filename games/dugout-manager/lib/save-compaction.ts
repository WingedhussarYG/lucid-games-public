import type {Game} from './baseball-types';
// Long careers: detailed history is kept for the current and the previous season only; older seasons stay as summaries
// (game.history, world.records, the career history). Deterministic and idempotent; runs at each year rollover (draft.ts,
// next to compactRetirements) and on every load (validateGame). Nothing here is read by the simulation: retirements are
// diffed for news within the same day, reports and transactions are front-office lists (postings are kept for the
// history centre's record fee).
/** First day of the season before the current one (seasons run March–February). */
export function detailCutoff(day:string){
 const y=Number(day.slice(0,4)),start=day.slice(5)>='03-01'?y:y-1;
 return `${start-1}-03-01`;
}
export function compactHistory(g:Game):Game{
 if(!g||typeof g.day!=='string'||!/^\d{4}-\d{2}-\d{2}/.test(g.day))return g;
 const cutoff=detailCutoff(g.day),year=Number(g.day.slice(0,4)),w=g.world;
 if(w){
  if(w.retired.some(r=>r.year<year-1&&!r.job))w.retired=w.retired.filter(r=>r.year>=year-1||!!r.job);
  if(w.reports.some(r=>r.date<cutoff))w.reports=w.reports.filter(r=>r.date>=cutoff);
  // Postings stay: the history centre shows each club's record posting fee.
  if(w.transactions.some(t=>t.date<cutoff&&t.kind!=='posting'))w.transactions=w.transactions.filter(t=>t.date>=cutoff||t.kind==='posting');
 }
 const accounts=g.managerFeatures?.accounts;
 if(accounts?.entries.some(e=>e.date<cutoff))accounts.entries=accounts.entries.filter(e=>e.date>=cutoff);
 const office=g.office;
 if(office?.entries.some(e=>e.day<cutoff))office.entries=office.entries.filter(e=>e.day>=cutoff);
 if(g.desk?.coverage)g.desk.coverage.picks=g.desk.coverage.picks.filter(p=>p.year>=g.year-2).slice(0,72);
 return g;
}
