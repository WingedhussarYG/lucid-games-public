import type {Game,Player} from './football-types';

export const AGL_CAP=301200000;
export const capYear=(g:Game)=>g.processed.aglContracts;
/** Future caps are a career projection, not announced AGL figures. */
export const baseCap=(g:Game)=>Math.round(AGL_CAP*Math.pow(1.05,Math.max(0,capYear(g)-2026)));
export const capLimit=(g:Game,id:string)=>baseCap(g)+(g.teams.find(t=>t.id===id)?.capCarry??0);
export const bonusCharge=(g:Game,p:Player)=>Math.min(p.bonus,p.bonusAnnual??p.bonus/Math.max(1,Math.min(5,p.contractEnd-capYear(g)+1)));
export function top51Applies(g:Game){const y=Number(g.day.slice(0,4));return g.day>=`${y}-03-11`&&g.day<`${y}-09-01`;}
export function capBreakdown(g:Game,id:string,remove:string[]=[],add:Player[]=[],extraDead=0){
 const team=g.teams.find(t=>t.id===id)!;
 const roster=g.players.filter(p=>p.team===id&&!remove.includes(p.id)).concat(add);
 const sorted=[...roster].sort((a,b)=>b.salary-a.salary),counted=top51Applies(g)?sorted.slice(0,51):sorted;
 const salary=counted.reduce((s,p)=>s+p.salary,0),bonus=roster.reduce((s,p)=>s+bonusCharge(g,p),0),dead=team.deadCap+extraDead;
 return {salary,bonus,dead,total:salary+bonus+dead,limit:capLimit(g,id),carry:team.capCarry??0,deadNext:team.deadCapNext??0,top51:top51Applies(g)};
}
export function capUsed(g:Game,id:string){return capBreakdown(g,id).total;}
export function departureCharge(g:Game,p:Player,released=false){
 const annual=bonusCharge(g,p),afterJune=g.day>=`${capYear(g)}-06-01`;
 return {current:(afterJune?annual:p.bonus)+(released?p.guarantee:0),next:afterJune?Math.max(0,p.bonus-annual):0};
}
export function applyDeparture(g:Game,p:Player,released=false){const t=g.teams.find(t=>t.id===p.team)!;const d=departureCharge(g,p,released);t.deadCap+=d.current;t.deadCapNext=(t.deadCapNext??0)+d.next;p.bonus=0;p.bonusAnnual=0;if(released)p.guarantee=0;}
export function startContract(g:Game,p:Player,years:number,bonus:number){p.contractStart=capYear(g);p.contractEnd=capYear(g)+years-1;p.bonus=bonus;p.bonusAnnual=bonus/Math.min(5,years);}
export function rolloverCap(g:Game,next:number){
 for(const t of g.teams.filter(t=>t.league==='AGL')){t.capCarry=Math.max(0,capLimit(g,t.id)-capUsed(g,t.id));t.deadCap=t.deadCapNext??0;t.deadCapNext=0;}
 for(const p of g.players.filter(p=>p.team.startsWith('agl-'))){const annual=bonusCharge(g,p);p.bonus=Math.max(0,p.bonus-annual);if(p.contractEnd<next){p.team='FA';p.bonus=0;p.bonusAnnual=0;p.guarantee=0;}}
}
