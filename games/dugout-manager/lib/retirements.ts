import type {Game,Player} from './baseball-types';
import type {Retirement} from './world-types';
import {OFFICE_ROLES,type Employee} from './club-office';
import {personHash} from './people-policy';
import {realPersonId} from './player-nationality';
import {autoLineup,repairLineup} from './roster';
import {overall,addDays} from './rules';
import {world} from './world';
/** About one leaving player in ten joins a club's coaching staff or front office; the rest retire. */
export const STAFF_SHARE=10;
/** A free agent who finds no club for this long leaves the player pool. */
export const FREE_AGENT_DAYS=365;
/** The stored form of a retirement record: id (never reused), name, date and any staff job. The last club stays while news may still cite it. */
export function slimRetirement(r:Retirement,year:number):Retirement{const out:Retirement={id:r.id,name:r.name,year:r.year};if(r.day)out.day=r.day;if(r.team&&r.year>=year-1)out.team=r.team;if(r.job)out.job=r.job;if(r.employer)out.employer=r.employer;return out;}
/** Shrink retirement records from older saves and drop staff appointments whose term has ended. */
export function compactRetirements(g:Game){const w=g.world;if(!w)return g;w.retired=w.retired.map(r=>slimRetirement(r,g.year));if(w.appointments)for(const [club,list]of Object.entries(w.appointments)){w.appointments[club]=list.filter(a=>a.until>=g.year);if(!w.appointments[club].length)delete w.appointments[club];}return g;}
/** Players the user holds or who are in play: excluded from the free-agent and staff rules. */
export function protectedPlayers(g:Game){const ids=new Set<string>();for(const m of [g.match,g.checkpoint])if(m)for(const id of [...m.orders.flat(),...m.used.flat(),...m.pitchers])ids.add(id);
 for(const s of Object.values(g.managerFeatures?.national||{}))for(const id of [...s.pinned,...s.draft,...s.confirmed])ids.add(id);
 for(const t of g.tournaments)if(!t.champion&&t.end>=g.day)for(const list of Object.values(t.rosters))for(const id of list)ids.add(id);
 for(const w of g.contracts?.waivers||[])if(w.status==='open')ids.add(w.player);for(const p of g.postings)if(p.status==='open')ids.add(p.player);return ids;}
/** Take players out of the game together with every reference to them (postings, lineups, rosters, waivers, offers, form, health). */
export function removePlayers(g:Game,ids:Set<string>){if(!ids.size)return g;const gone=g.players.filter(p=>ids.has(p.id)),health=new Set(gone.map(p=>realPersonId(p)));
 g.players=g.players.filter(p=>!ids.has(p.id));g.postings=g.postings.filter(p=>!ids.has(p.player));const keep=(list:string[])=>list.filter(id=>!ids.has(id));
 for(const t of g.tournaments)for(const [k,list]of Object.entries(t.rosters))t.rosters[k]=keep(list);
 for(const t of g.teams)if([...t.lineup.order,...t.lineup.rotation].some(id=>ids.has(id))){if(t.league==='NAT')t.lineup=autoLineup(g.players.filter(p=>p.nation===t.nation),t.lineup.strategy);else repairLineup(g,t.id);}
 if(g.contracts)g.contracts.waivers=g.contracts.waivers.filter(w=>!ids.has(w.player));
 if(g.world)g.world.offers=g.world.offers.filter(o=>!ids.has(o.target)&&!o.offer.some(id=>ids.has(id)));
 const f=g.managerFeatures;if(f){for(const id of ids){delete f.form[id];delete f.leadership[id];}for(const [team,id]of Object.entries(f.captains))if(ids.has(id))delete f.captains[team];
  for(const s of Object.values(f.national)){s.pool=keep(s.pool);s.recommended=keep(s.recommended);s.excluded=keep(s.excluded);}
  if(f.health){for(const id of health){delete f.health.records[id];delete f.health.loads[id];}}}
 return g;}
/** About STAFF_SHARE% of leaving players, drawn from the game seed and player id, take a coaching, scouting or front-office job at a club. */
function offerRole(g:Game,p:Player,former:string):Pick<Retirement,'job'|'employer'>{const draw=(label:string)=>personHash(g.seed+':'+p.id+label);if(draw(':staff')%100>=STAFF_SHARE)return {};
 const clubs=g.teams.filter(t=>t.league!=='NAT'&&t.id!==g.teamId);if(!clubs.length)return {};const w=world(g),appointments=w.appointments??={},year=g.year;
 const rating=overall(p),role:'coach'|'scout'|'operations'=rating>=70&&draw(':role')%3===0?'operations':draw(':role')%2?'coach':'scout',limit=role==='operations'?1:3;
 const start=draw(':club')%clubs.length,options=[...clubs.filter(t=>t.id===former),...Array.from({length:Math.min(9,clubs.length)},(_,i)=>clubs[(start+i)%clubs.length]).filter(t=>t.id!==former)];
 const selected=options.find(t=>(appointments[t.id]||[]).filter(a=>a.until>=year&&a.employee.role===role).length<limit);if(!selected)return {};
 const skill=Math.max(35,Math.min(92,Math.round(rating*.6+30+draw(':teaching')%11-5)));
 const employee:Employee={id:'alumni:'+p.id,name:p.name,role,job:OFFICE_ROLES[role],nationality:p.nation,club:selected.name,sport:'baseball',source:'선수 은퇴 후 선임',generated:p.generated,rating:skill,potential:Math.min(99,skill+draw(':growth')%11),salary:Math.max(24000,skill*skill*(role==='operations'?62:24)),style:(['possession','press','counter','development'] as const)[draw(':style')%4]};
 appointments[selected.id]=[...(appointments[selected.id]||[]).filter(a=>a.until>=year),{employee,until:year+2+draw(':term')%3}];return {job:role,employer:selected.id};}
/** Retire players: keep only a name record (plus the staff job for those who joined a club) and delete everything else. */
export function retirePlayers(g:Game,people:Player[],former:(p:Player)=>string=p=>p.team){if(!people.length)return {retired:0,staff:0};const w=world(g),seen=new Set(w.retired.map(r=>r.id));let staff=0;
 for(const p of people){if(seen.has(p.id))continue;seen.add(p.id);const team=former(p),role=offerRole(g,p,team);if(role.job)staff++;w.retired.unshift({id:p.id,name:p.name,team,year:g.year,day:g.day,...role});}
 w.retired=w.retired.slice(0,3000);removePlayers(g,new Set(people.map(p=>p.id)));return {retired:people.length-staff,staff};}
/** Daily: date new free agents, and move those unsigned for FREE_AGENT_DAYS out of the pool (staff or retirement). Saves without a date start counting today. */
export function reviewFreeAgents(g:Game){if(g.match)return g;const cutoff=addDays(g.day,-FREE_AGENT_DAYS),held=protectedPlayers(g),leaving:Player[]=[];
 for(const p of g.players){if(p.team!=='FA'){if(p.freeSince)delete p.freeSince;continue;}if(!p.freeSince)p.freeSince=g.day;else if(p.freeSince<=cutoff&&!p.internationalOnly&&!held.has(p.id))leaving.push(p);}
 if(!leaving.length)return g;const r=retirePlayers(g,leaving);g.news.unshift({date:g.day,text:`${FREE_AGENT_DAYS}일 넘게 소속팀을 찾지 못한 자유계약 선수 ${leaving.length}명이 선수 생활을 마쳤습니다.`+(r.staff?` 그중 ${r.staff}명은 구단 코치·스카우트·프런트로 전환했습니다.`:'')});g.news=g.news.slice(0,80);return g;}
