import {hash,reputation,notify,autoXI,type Game,type Player,type Team} from './game';
import type {Employee} from './club-office';
import {OFFICE_ROLES} from './club-office';
import {playingClub} from './football-career-market';
import {retiringSkill} from './player-abilities';

export type SkillSample={key:string;value:number};
// A retired player keeps only a name: id (so it is never reused), retirement date and, for those who joined a club's staff,
// the job. The last club stays for a year so news can name it. Older saves carried the full career line; those fields are optional.
export type Retirement={id:string;name:string;team?:string;year:number;age?:number;apps?:number;goals?:number;day?:string;pos?:string;nation?:string;generated?:boolean;job?:'coach'|'operations';employer?:string;offeredBy?:string};
/** The stored form of a retirement record: the last club only while news may still cite it (this year and last). */
export function slimRetirement(r:Retirement,year:number):Retirement{
 const out:Retirement={id:r.id,name:r.name,year:r.year};
 if(r.day)out.day=r.day;if(r.team&&r.year>=year-1)out.team=r.team;if(r.job)out.job=r.job;if(r.employer)out.employer=r.employer;
 return out;
}
/** About one retiring player in ten joins a club's staff; the rest leave football. */
export const STAFF_SHARE=10;
export type Appointment={employee:Employee;until:number};
export type Lifecycle={year:number;created:number;retired:Retirement[];skills?:SkillSample[];appointments?:Record<string,Appointment[]>};
export function inheritOneSkill(g:Game,p:Player):Player{
 const pool=g.lifecycle?.skills;
 if(!p.generatedSkills||!pool?.length||hash(g.id+p.id+':inherit')%5!==0)return p;
 const start=hash(g.id+p.id+':donor')%pool.length;
 // Both inherited and native profiles retain the game's current/potential constraints.
 const eligible=(s:SkillSample)=>s.key==='rating'?s.value<=p.potential:s.key==='potential'?s.value>=p.rating:true;
 const sample=eligible(pool[start])?pool[start]:pool.find(eligible);
 if(!sample)return p;
 if(sample.key==='rating')return {...p,rating:sample.value,abilityBase:sample.value};
 if(sample.key==='potential')return {...p,potential:sample.value};
 return {...p,generatedSkills:{...p.generatedSkills,[sample.key]:sample.value}};
}
function offerRole(g:Game,life:Lifecycle,p:Player,clubs:Team[],former:string,year:number):Pick<Retirement,'job'|'employer'>{
 const draw=(label:string)=>hash(g.id+p.id+label);
 if(!clubs.length||draw(':staff')%100>=STAFF_SHARE)return {};
 const appointments=life.appointments??={};
 const formerTeam=clubs.find(t=>t.id===former);
 const options:Team[]=[];
 if(formerTeam)options.push(formerTeam);
 const start=draw(':scouts')%clubs.length;
 for(let i=0;i<Math.min(9,clubs.length);i++){
  const team=clubs[(start+i)%clubs.length];
  if(team!==formerTeam)options.push(team);
 }
 const leadership=g.managerFeatures?.leadership[p.id]??(45+draw(':leadership')%46);
 const role=p.rating>=72&&leadership>=70&&draw(':role')%3===0?'operations':'coach';
 const threshold=role==='operations'?1:3;
 const selected=options.filter(team=>(appointments[team.id]||[]).filter(a=>a.until>=year&&a.employee.role===role).length<threshold)
  .sort((a,b)=>Number(b.id===former)-Number(a.id===former)||Math.abs(reputation(a)-p.rating)-Math.abs(reputation(b)-p.rating))[0];
 if(!selected)return {};
 const rating=Math.max(35,Math.min(92,Math.round(p.rating*.54+leadership*.36+draw(':teaching')%11)));
 const employee:Employee={id:'alumni:'+p.id,name:p.name,role,job:OFFICE_ROLES[role],nationality:p.nation,club:selected.name,sport:'football',source:'선수 은퇴 후 선임',generated:!!p.generated,rating,potential:Math.min(99,rating+draw(':growth')%11),salary:Math.max(24000,rating*rating*(role==='operations'?62:24)),style:(['possession','press','counter','development'] as const)[draw(':style')%4]};
 appointments[selected.id]=[...(appointments[selected.id]||[]).filter(a=>a.until>=year),{employee,until:year+2+draw(':term')%3}];
 return {job:role,employer:selected.id};
}
/** Take players out of the game together with every reference to them (contracts, registrations, lists, health, national squads). */
export function removePlayers(g:Game,ids:Set<string>):Game{
 if(!ids.size)return g;
 const others=(list:string[])=>list.filter(id=>!ids.has(id));
 const remaining=<T,>(table:Record<string,T>)=>Object.fromEntries(Object.entries(table).filter(([id])=>!ids.has(id)));
 const out:Game={...g,players:g.players.filter(p=>!ids.has(p.id)),shortlist:others(g.shortlist)};
 if(g.finance)out.finance={...g.finance,contracts:g.finance.contracts.filter(c=>!ids.has(c.player))};
 if(g.fairplay)out.fairplay={clubs:Object.fromEntries(Object.entries(g.fairplay.clubs).map(([id,a])=>[id,{...a,assets:a.assets.filter(x=>!ids.has(x.player))}]))};
 if(g.registrations)out.registrations=Object.fromEntries(Object.entries(g.registrations).map(([id,r])=>[id,{players:others(r.players),exempt:others(r.exempt),trained:others(r.trained),clubTrained:others(r.clubTrained)}]));
 if(g.world){
  out.world={...g.world,pools:Object.fromEntries(Object.entries(g.world.pools).map(([id,entries])=>[id,entries.map(e=>({...e,players:e.players.filter(p=>!ids.has(p.id))}))]))};
  if(g.world.tenure)out.world.tenure=remaining(g.world.tenure);
  if(g.world.tournamentLists)out.world.tournamentLists=Object.fromEntries(Object.entries(g.world.tournamentLists).map(([key,l])=>[key,{...l,listA:others(l.listA),listB:others(l.listB)}]));
 }
 if(g.managerFeatures){
  const f=g.managerFeatures;
  out.managerFeatures={...f,leadership:remaining(f.leadership),form:remaining(f.form),captains:Object.fromEntries(Object.entries(f.captains).filter(([,p])=>!ids.has(p))),
   national:Object.fromEntries(Object.entries(f.national).map(([k,n])=>[k,{...n,pool:others(n.pool),pinned:others(n.pinned),excluded:others(n.excluded),recommended:others(n.recommended),draft:others(n.draft),confirmed:others(n.confirmed)}]))};
  if(f.health)out.managerFeatures.health={...f.health,loads:remaining(f.health.loads),records:remaining(f.health.records)};
 }
 if(g.thames)out.thames={...g.thames,academy:others(g.thames.academy),original:{...g.thames.original,players:g.thames.original.players.filter(p=>!ids.has(p.id)),contracts:g.thames.original.contracts?.filter(c=>!ids.has(c.player))}};
 if(g.afdBudget)out.afdBudget={...g.afdBudget,designated:Object.fromEntries(Object.entries(g.afdBudget.designated).map(([club,list])=>[club,others(list)]))};
 if(g.recruitment)out.recruitment={...g.recruitment,basque:others(g.recruitment.basque),mexican:others(g.recruitment.mexican),military:remaining(g.recruitment.military),imports:g.recruitment.imports.filter(i=>!ids.has(i.player))};
 if(g.career?.national&&g.career.national.squad.some(id=>ids.has(id))){
  const n=g.career.national,pool=out.players.filter(p=>p.nation===n.country);
  const remaining=others(n.squad),needed=autoXI(pool,n.tactics.formation);
  const squad=[...new Set([...needed,...remaining,...pool.sort((a,b)=>b.rating-a.rating).map(p=>p.id)])].slice(0,Math.max(23,n.squad.length));
  const lineup=autoXI(pool.filter(p=>squad.includes(p.id)),n.tactics.formation);
  out.career={...g.career,national:{...n,squad,tactics:{...n.tactics,lineup}}};
 }
 return out;
}
export function archiveRetirements(g:Game,people:Player[],day=g.day):Game{
 if(!people.length)return g;
 const year=Number(day.slice(0,4)),life:Lifecycle=structuredClone(g.lifecycle||{year,created:0,retired:[]});
 const ids=new Set(people.map(p=>p.id)),clubs=g.teams.filter(t=>playingClub(t)&&t.id!==g.teamId);
 const seen=new Set(life.retired.map(r=>r.id)),news:Retirement[]=[];

 const samples=life.skills??=[];
 for(const p of people){
  if(seen.has(p.id))continue;
  seen.add(p.id);
  const team=p.teamId==='FREE'?p.freeAgency?.previousClub||'FREE':p.teamId;
  const skill=retiringSkill(p,hash(g.id+p.id+':skill'));
  if(skill)samples.push(skill);
  const result:Retirement={id:p.id,name:p.name,team,day,year,apps:(p.pastApps||0)+p.apps,goals:(p.pastGoals||0)+p.goals,...offerRole(g,life,p,clubs,team,year)};life.retired.push(slimRetirement(result,year));news.push(result);
 }
 life.skills=samples.slice(-512);
 let out:Game=removePlayers({...g,lifecycle:life},ids);
 if(news.length){
  const own=news.filter(r=>r.team===g.teamId||g.career?.national?.squad.includes(r.id));
  const highlights=news.filter(r=>!own.includes(r)).sort((a,b)=>(b.apps||0)-(a.apps||0)||(b.goals||0)-(a.goals||0));
  if(news.length>own.length+3)out=notify(out,'선수 은퇴 소식',news.length+'명이 현역 생활을 마쳤습니다. 선수 기록에서 전체 명단을 확인할 수 있습니다.');
  for(const r of [...highlights.slice(0,3),...own].slice(-15)){
   const employer=g.teams.find(t=>t.id===r.employer)?.short||'';
   const text=r.job==='operations'?r.name+' · '+employer+' 운영진으로 부임했습니다.':r.job==='coach'?r.name+' · '+employer+' 코치로 부임했습니다.':r.name+' · 축구계를 떠납니다.';
   out=notify(out,'선수 은퇴 소식',text);
  }
 }
 return out;
}
