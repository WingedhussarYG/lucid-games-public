import type {Game} from './football-types';
// Long careers: detailed history is kept for the current and the previous season only; older seasons stay as summaries
// (game.history per team and season, management.records, the user's career history). Deterministic and idempotent; runs at
// each season rollover (newSeason) and on every load (validateGame). Nothing here is read by the simulation beyond the
// windows below (affiliate reports read 31 days of the ledger; retirements are diffed for news within the same day).
/** First day of the season before the current one (seasons run August–July). */
export function detailCutoff(day:string){
 const y=Number(day.slice(0,4)),start=day.slice(5)>='08-01'?y:y-1;
 return `${start-1}-08-01`;
}
export function compactHistory(g:Game):Game{
 if(g.draftReviews)g.draftReviews=g.draftReviews.filter(x=>x.year>=g.year-2).slice(0,64);
 if(!g||typeof g.day!=='string'||!/^\d{4}-\d{2}-\d{2}/.test(g.day))return g;
 const cutoff=detailCutoff(g.day),year=Number(g.day.slice(0,4)),m=g.management;
 if(m){
  // Retired players have no list screen: keep this year's and last year's (news) and anyone who joined a club's staff.
  if(m.retired.some(r=>r.year<year-1&&!r.job))m.retired=m.retired.filter(r=>r.year>=year-1||!!r.job);
  if(m.reports.some(r=>r.date<cutoff))m.reports=m.reports.filter(r=>r.date>=cutoff);
  if(m.trades.some(t=>t.date<cutoff))m.trades=m.trades.filter(t=>t.date>=cutoff);
 }
 const accounts=g.managerFeatures?.accounts;
 if(accounts?.entries.some(e=>e.date<cutoff))accounts.entries=accounts.entries.filter(e=>e.date>=cutoff);
 const office=g.office;
 if(office?.entries.some(e=>e.day<cutoff))office.entries=office.entries.filter(e=>e.day>=cutoff);
 return g;
}
