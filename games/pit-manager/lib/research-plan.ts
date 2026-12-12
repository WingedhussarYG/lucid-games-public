// Backlog GP-06 for Pit Manager: this season's upgrade against next season's research for one area, side by side, from
// the same quote the order uses (projectQuote): schedule (the summer shutdown pauses vehicle work), completion date,
// whether it finishes before the season's last Grand Prix (unfinished vehicle work is dropped at the season change),
// how many rounds an upgrade would still race, money left after the order and after open offer reservations, cost-cap
// room and the expected effect (current car now, or the next car through the 96% carry-over plus research).
import type {Component,Game,Project} from './types';
import {addDays,teamOf} from './common';
import {CAP} from './data';
import {projectQuote,occupiedSlots,RESEARCH_SLOTS} from './game';
import {reservedTotals} from './offer-ledger';
import type {DevelopmentOption} from './development-options';

const shutdown=(day:string)=>day.slice(5)>='08-03'&&day.slice(5)<='08-16';
/** Day a project of `days` working days started today completes (vehicle work does not progress in the shutdown). */
export function completionDay(today:string,days:number,vehicle=true){let d=today,left=days;while(left>0){d=addDays(d,1);if(!(vehicle&&shutdown(d)))left--;}return d;}
export type PlanColumn={type:Project['type'];name:string;cost:number;days:number;done:string;beforeSeasonEnd:boolean;racesAfter:number;gain:number;effectOn:'current'|'next';nextCarValue:number;budgetAfter:number;capAfter:number;slotFree:boolean;duplicate:boolean};
export function researchComparison(g:Game,area:Component,variant:DevelopmentOption='standard'){
 const t=teamOf(g),last=g.calendar[g.calendar.length-1]?.date||`${g.year}-12-31`,reserved=reservedTotals(g.offers,t.id).cash;
 const col=(type:'upgrade'|'research'):PlanColumn=>{const q=projectQuote(g,type,area,variant),done=completionDay(g.day,q.days);
  const racesAfter=g.calendar.filter((r,i)=>i>=g.round&&r.date>done).length,carry=t.car[area]*.96+t.research[area];
  return {type,name:q.name,cost:q.cost,days:q.days,done,beforeSeasonEnd:done<=last,racesAfter,gain:q.gain,effectOn:type==='upgrade'?'current':'next',
   nextCarValue:Math.round((type==='upgrade'?(t.car[area]+q.gain)*.96+t.research[area]:carry+q.gain)*10)/10,budgetAfter:t.budget-reserved-q.cost,capAfter:CAP-t.capSpent-q.cost,
   slotFree:occupiedSlots(t.projects,type)<RESEARCH_SLOTS,duplicate:t.projects.some(p=>p.type===type&&p.area===area)};};
 const schedule=t.projects.filter(p=>p.type!=='facility').map(p=>({id:p.id,name:p.name,type:p.type,done:completionDay(g.day,p.remaining),lost:completionDay(g.day,p.remaining)>last}));
 return {area,lastRace:last,reserved,budget:t.budget,capLeft:CAP-t.capSpent,nextCarBase:Math.round((t.car[area]*.96+t.research[area])*10)/10,columns:[col('upgrade'),col('research')],schedule};
}
