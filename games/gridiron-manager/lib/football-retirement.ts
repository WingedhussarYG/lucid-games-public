import type {Game,Player,Tactics} from './football-types';
import type {Retirement} from './management-types';
import {OFFICE_ROLES,type Employee} from './club-office';
import {addDays,hash} from './football-common';
import {healthState} from './health-adapter';
import {ensureManagement} from './football-management';
// Retirement keeps a name only: id (never reused), name, season, day and, for about one in ten, the staff job taken.
// The last team stays while news of that season may cite it (this season and last). Older saves had team on every record.
export const STAFF_SHARE=10,FREE_AGENT_DAYS=365;
/** The game's existing retirement ages: 40, kickers and punters 46. */
export const retirementAge=(p:Player)=>['K','P'].includes(p.pos)?46:40;
export function slimRetirement(r:Retirement,year:number):Retirement{const out:Retirement={id:r.id,name:r.name,year:r.year};if(r.day)out.day=r.day;if(r.team&&r.year>=year-1)out.team=r.team;if(r.job)out.job=r.job;if(r.employer)out.employer=r.employer;return out;}
const strip=(t:Tactics,ids:Set<string>)=>{for(const [pos,list] of Object.entries(t.depth))t.depth[pos as keyof Tactics['depth']]=(list||[]).filter(id=>!ids.has(id));if(t.assignments)for(const id of Object.keys(t.assignments))if(ids.has(id))delete t.assignments[id];};
/** Take players out of the game with every reference to them: depth charts, assignments, offers, picks, captaincy and health tables. */
export function removePlayers(g:Game,ids:Set<string>){if(!ids.size)return g;g.players=g.players.filter(p=>!ids.has(p.id));for(const t of g.teams){strip(t.tactics,ids);for(const book of t.playbooks||[])strip(book.tactics,ids);}g.recruitOffers=g.recruitOffers.filter(o=>!ids.has(o.player));for(const pick of g.picks)if(pick.player&&ids.has(pick.player))pick.player=null;if(g.management)g.management.offers=g.management.offers.filter(o=>!ids.has(o.player)&&!(o.givePlayer&&ids.has(o.givePlayer)));
 const f=g.managerFeatures;if(f){for(const [team,id] of Object.entries(f.captains))if(ids.has(id))delete f.captains[team];for(const id of ids){delete f.leadership[id];delete f.form[id];if(f.health){delete f.health.records[id];delete f.health.loads[id];}}for(const n of Object.values(f.national))for(const key of ['pool','pinned','excluded','recommended','draft','confirmed'] as const)n[key]=n[key].filter(id=>!ids.has(id));}
 return g;}
/** About one retiring player in ten (a stable draw on the game's health seed and the player id) joins another club's staff as a coach or in operations. */
function staffRole(g:Game,p:Player,former:string,year:number):Pick<Retirement,'job'|'employer'>{const key=String(healthState(g).seed),draw=(label:string)=>hash(key+':'+p.id+label);if(draw(':staff')%100>=STAFF_SHARE)return {};
 const clubs=g.teams.filter(t=>t.playable&&t.id!==g.teamId);if(!clubs.length)return {};const team=clubs.find(t=>t.id===former)||clubs[draw(':club')%clubs.length];
 const m=ensureManagement(g),appointments=m.appointments??={},role=p.rating>=72&&draw(':role')%3===0?'operations':'coach',rating=Math.max(35,Math.min(92,Math.round(p.rating*.6+30+draw(':teaching')%11)));
 const employee:Employee={id:'alumni:'+p.id,name:p.name,role,job:OFFICE_ROLES[role],nationality:p.nation||'UNK',club:team.name,sport:'football-us',source:'선수 은퇴 후 선임',generated:p.generated,rating,potential:Math.min(99,rating+draw(':growth')%11),salary:Math.max(30000,rating*rating*(role==='operations'?60:25)),style:(['possession','press','counter','development'] as const)[draw(':style')%4]};
 appointments[team.id]=[...(appointments[team.id]||[]).filter(a=>a.until>=year),{employee,until:year+2+draw(':term')%3}].slice(-4);return {job:role,employer:team.id};}
/** Record the players as retired (name only) and remove them from the save. */
export function retirePlayers(g:Game,people:Player[],day=g.day){if(!people.length)return 0;const m=ensureManagement(g),seen=new Set(m.retired.map(r=>r.id)),year=g.year;
 if(m.appointments)for(const [club,list] of Object.entries(m.appointments)){m.appointments[club]=list.filter(a=>a.until>=year);if(!m.appointments[club].length)delete m.appointments[club];}
 for(const p of people){if(seen.has(p.id))continue;seen.add(p.id);m.retired.push({id:p.id,name:p.name,year,day,team:p.team,...staffRole(g,p,p.team==='FA'?p.sourceTeam||'':p.team,year)});}
 m.retired=m.retired.slice(-2000).map(r=>slimRetirement(r,year));removePlayers(g,new Set(people.map(p=>p.id)));return people.length;}
/** Daily: date when a player became an AGL free agent; one who has found no team for FREE_AGENT_DAYS retires (10% join a staff).
 *  Saves without the date start counting on the first review. Nothing runs during a live match; players in the saved match checkpoint or a pending trade offer are kept. */
export function reviewFreeAgents(g:Game){if(g.match)return 0;const limit=addDays(g.day,-FREE_AGENT_DAYS),held=new Set([...(g.management?.offers||[]).flatMap(o=>[o.player,o.givePlayer||'']),...(g.checkpoint?[...g.checkpoint.lineups.flat(),...g.checkpoint.defenses.flat()]:[])]);const leaving:Player[]=[];
 for(const p of g.players){if(p.team!=='FA'){if(p.freeSince)delete p.freeSince;continue;}if(!p.freeSince)p.freeSince=g.day;else if(p.freeSince<=limit&&!held.has(p.id))leaving.push(p);}
 return retirePlayers(g,leaving);}
