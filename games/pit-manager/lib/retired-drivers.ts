import type {Driver,Game,Retirement,Staff} from './types';
import {personHash,countryCode} from './people-policy';
import {addDays,news} from './common';

type FormerDriver=Driver&{retiredTeamId?:string};
/** A free agent who goes this long without a seat leaves the driver pool. */
export const FREE_AGENT_DAYS=365;
const draw=(g:Game,d:{id:string},label:string)=>personHash(g.id+':'+d.id+':'+label);
/** Drivers still in use: every seat, the user's own drivers, signed next-season contracts, the live weekend and this season's results. */
function heldDrivers(g:Game){
 const held=new Set<string>();for(const t of g.teams){for(const id of t.drivers)held.add(id);if(t.reserve)held.add(t.reserve);}
 for(const d of g.drivers)if(d.team===g.teamId||d.nextContract)held.add(d.id);
 const w=g.weekend;if(w){for(const id of [...Object.keys(w.strategies),...Object.keys(w.tyres)])held.add(id);for(const q of [...w.grid,...w.sprintGrid])held.add(q.driver);for(const c of [...w.race?.cars??[],...w.race?.results??[]])held.add(c.driver);}
 for(const r of g.calendar)for(const rows of Object.values(r.results))for(const row of rows??[])held.add(row.driver);
 for(const id of Object.values(g.managerFeatures?.captains??{}))held.add(id);return held;
}
/** Take drivers out of the save together with every reference to them (reserve seats, captaincy, leadership, form, health, weekend tables, national lists). */
export function removeDrivers(g:Game,ids:Set<string>){
 if(!ids.size)return;const others=(list:string[])=>list.filter(id=>!ids.has(id)),remaining=<T,>(table:Record<string,T>)=>Object.fromEntries(Object.entries(table).filter(([id])=>!ids.has(id)));
 g.drivers=g.drivers.filter(d=>!ids.has(d.id));for(const t of g.teams)if(ids.has(t.reserve))t.reserve='';
 const f=g.managerFeatures;if(f){f.leadership=remaining(f.leadership);f.form=remaining(f.form);f.captains=Object.fromEntries(Object.entries(f.captains).filter(([,id])=>!ids.has(id)));f.national=Object.fromEntries(Object.entries(f.national).map(([k,n])=>[k,{...n,pool:others(n.pool),pinned:others(n.pinned),excluded:others(n.excluded),recommended:others(n.recommended),draft:others(n.draft),confirmed:others(n.confirmed)}]));if(f.health){f.health.records=remaining(f.health.records);f.health.loads=remaining(f.health.loads);}}
 if(g.weekend){g.weekend.tyres=remaining(g.weekend.tyres);g.weekend.strategies=remaining(g.weekend.strategies);}
}
/** About 10% (deterministic on game id + driver id) join a rival team's staff as a coach (race engineer) or operations (pit) hire. */
function offerRole(g:Game,d:FormerDriver):Pick<Retirement,'job'|'employer'>{
 if(draw(g,d,'staff')%100>=10)return {};const clubs=g.teams.filter(t=>t.id!==g.teamId);if(!clubs.length)return {};
 const former=d.retiredTeamId||d.team,team=clubs.find(t=>t.id===former)??clubs[draw(g,d,'club')%clubs.length];
 const ability=Math.round((d.pace+d.qualifying+d.racecraft+d.tyreManagement+d.wet+d.consistency)/6),job=ability>=75&&draw(g,d,'role')%3===0?'operations':'coach';
 const skill=Math.max(40,Math.min(92,Math.round(ability*.6+25+draw(g,d,'skill')%11)));
 const s:Staff={id:'alumni:'+d.id,name:d.name,role:job==='operations'?'pit':'engineer',skill,potential:Math.min(99,skill+draw(g,d,'growth')%8),salary:Math.round((400000+skill*skill*120)/10000)*10000,team:team.id,end:g.year+2+draw(g,d,'term')%3,nationality:countryCode(d.country),generated:d.generated,...(d.fictional?{fictional:true}:{})};
 g.staff=[...g.staff.filter(x=>x.id!==s.id),s];team.staff=[...team.staff.filter(id=>id!==s.id),s.id];return {job,employer:team.id};
}
/** Keep only id, name, year/day and any staff job; delete everything else. */
export function retireDrivers(g:Game,people:FormerDriver[],convert=true){
 if(!people.length)return;const pop=g.population,list=pop.retired??=[],seen=new Set(list.map(r=>r.id));
 for(const d of people){if(seen.has(d.id))continue;seen.add(d.id);if(!d.retiredYear)pop.retiredCount++;list.push(convert?{id:d.id,name:d.name,year:d.retiredYear||g.year,day:g.day,...offerRole(g,d)}:{id:d.id,name:d.name,year:d.retiredYear||g.year});}
 removeDrivers(g,new Set(people.map(d=>d.id)));
}
/** Daily/seasonal review: free agents without a seat for FREE_AGENT_DAYS and drivers retired by age (ageDrivers thresholds) leave the pool. The user's own retirees keep their record. */
export function reviewDriverPool(g:Game){
 const held=heldDrivers(g),day=g.day,limit=addDays(day,-FREE_AGENT_DAYS),aged:FormerDriver[]=[],past:FormerDriver[]=[],free:FormerDriver[]=[];
 for(const d of g.drivers as FormerDriver[]){
  if(d.retiredYear){if(d.retiredTeamId!==g.teamId&&!held.has(d.id))(d.retiredYear===g.year?aged:past).push(d);continue;}
  if(d.team||d.nextContract){delete d.freeSince;continue;}
  // Old saves have no date: count from the first review, never retire the whole pool at once.
  d.freeSince??=day;if(d.freeSince<=limit&&!held.has(d.id))free.push(d);
 }
 retireDrivers(g,past,false);retireDrivers(g,[...aged,...free]);
 const expired=new Set(g.staff.filter(s=>s.id.startsWith('alumni:')&&s.end<g.year&&s.team!==g.teamId).map(s=>s.id));
 if(expired.size){g.staff=g.staff.filter(s=>!expired.has(s.id));for(const t of g.teams)t.staff=t.staff.filter(id=>!expired.has(id));}
 if(free.length){const ids=new Set(free.map(d=>d.id)),hired=g.population.retired!.filter(r=>ids.has(r.id)&&r.job).length;news(g,`자유계약 드라이버 ${free.length}명이 1년 넘게 팀을 찾지 못해 현역에서 물러났습니다.${hired?` ${hired}명은 팀 인력으로 전환했습니다.`:''}`);}
}
