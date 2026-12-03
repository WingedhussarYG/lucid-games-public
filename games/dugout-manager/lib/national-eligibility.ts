import {squadEligible} from './national-squads';
import verified from './data/national-eligibility.json';
import type {Game} from './baseball-types';
import {applyRealNationality,eligibleForNationalTeam,realPersonId} from './player-nationality';
import {nationalPool,repairLineup} from './roster';
const byId=new Map(verified.map(p=>[p.id,p]));
// Run independently of population migrations, including during a saved match.
// Match orders, box scores and rollback checkpoints remain historical snapshots.
export function reconcileNationalEligibility(g:Game){
 for(const p of g.players){if(p.generated)continue;applyRealNationality(p);const fact=byId.get(p.id);
  if(fact&&(p.ageEstimated||p.age===27+g.year-2026)){p.age=g.year-fact.birthYear;p.ageEstimated=false;}
 }
 const players=new Map(g.players.map(p=>[p.id,p])),teams=new Map(g.teams.map(t=>[t.id,t]));
 const tournaments=g.tournaments.filter(t=>!t.champion&&t.end>=g.day).sort((a,b)=>a.date.localeCompare(b.date));let released=0;
 for(const tour of tournaments){const seen=new Set<string>();for(const [id,ids]of Object.entries(tour.rosters)){
  const team=teams.get(id);tour.rosters[id]=ids.filter(id=>{const p=players.get(id),key=p&&realPersonId(p);if(!p||!team||!tour.teams.includes(team.id)||!eligibleForNationalTeam(p,team.nation,tour.kind)||!squadEligible(p,tour.squad||team.squad||'SENIOR')||seen.has(key!)){released++;return false;}seen.add(key!);return true;});
 }}
 for(const team of g.teams.filter(t=>t.league==='NAT')){
  const tour=tournaments.find(t=>t.teams.includes(team.id)),selected=tour?.rosters[team.id];
  const references=[...new Set([...team.lineup.order,...team.lineup.rotation])].filter(Boolean);
  if(!references.length)continue;
  // Check the existing lineup first; scanning every country's entire player pool
  // for every background match made the opening calendar exceed the CPU limit.
  const candidates=references.map(id=>players.get(id)).filter((p):p is NonNullable<typeof p>=>!!p);
  const allowed=new Set(nationalPool(g,team.id,tour,candidates).filter(p=>!selected||selected.includes(p.id)).map(p=>p.id));
  if(references.some(id=>!allowed.has(id)))repairLineup(g,team.id,nationalPool(g,team.id,tour).filter(p=>!selected||selected.includes(p.id)));
 }
 if(released){g.news.unshift({date:g.day,text:`국가대표 자격 재검증 · 부적격·중복 차출 ${released}건 해제. 소속 구단 계약과 개인 기록은 유지됩니다.`});g.news=g.news.slice(0,300);}
}
