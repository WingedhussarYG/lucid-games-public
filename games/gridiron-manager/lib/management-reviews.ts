import {OFFICE_ROLES} from './club-office';
import type {MediaSnapshot,NewsArticle} from './world-media';
import {absoluteDay,unavailable} from './health';

/** One immutable internal report per game month; never posted to the fan feed. */
export function managementReview(g:any,s:MediaSnapshot){
 const m=g.managerFeatures?.media;if(!m)return;const mode=g.mode||g.career?.mode||'manager',month=s.date.slice(0,7),id=s.year+':review:'+mode+':'+month;
 if(m.articles.some((a:NewsArticle)=>a.id===id))return;
 const cutoff=Date.parse(s.date)-31*86400000,own=s.club,results=s.matches.filter(f=>(f.home===own||f.away===own)&&Date.parse(f.date)>=cutoff&&f.date<=s.date);let played=results.length,wins=results.filter(f=>f.winner===own).length;const draws=results.filter(f=>!f.winner).length;
 const team=g.teams?.find((t:any)=>t.id===own),board=g.office?.board||g.board,pool=(g.players||g.drivers||[]).filter((p:any)=>(p.teamId||p.team)===own),day=absoluteDay(s.date);
 const available=pool.filter((p:any)=>!unavailable(g.managerFeatures?.health?.records[p.id],day)&&!(p.injury>0)&&(!p.injuryUntil||p.injuryUntil<=s.date)&&(!p.injuredUntil||p.injuredUntil<=day)).length,availability=Math.round(100*available/Math.max(1,pool.length));
 const morale=pool.length?pool.reduce((n:number,p:any)=>n+(p.morale??75),0)/pool.length:75;
 const payroll=pool.reduce((n:number,p:any)=>n+(p.salary||p.wage*52||0),0),finance=Math.max(0,Math.min(100,50+s.balance/Math.max(1,payroll/4)*25));
 let performance=results.length?100*(wins+draws*.5)/results.length:60;
 // Racing uses actual recent finishing positions instead of invented match results.
 if(g.drivers&&g.calendar){const rounds=g.calendar.filter((r:any)=>r.date<=s.date&&Date.parse(r.date)>=cutoff&&r.results?.race?.some((x:any)=>x.team===own)),rows=rounds.flatMap((r:any)=>r.results.race).filter((r:any)=>r.team===own);played=rounds.length;wins=rows.filter((r:any)=>r.position===1).length;if(rows.length)performance=rows.reduce((n:number,r:any)=>n+Math.max(0,100-(r.position-1)*5),0)/rows.length;}
 const score=Math.round(performance*.6+finance*.15+morale*.15+availability*.1),trust=Math.round(g.confidence??Math.max(0,Math.min(100,score)));
 const staff=g.office?.staff||(g.staff||[]).filter((p:any)=>p.team===own),coach=staff.find((p:any)=>p.role==='manager'||p.job==='감독'||p.role==='principal'),manager=mode==='manager'?g.manager:coach?.name||team?.manager||board?.managerName||'—';
 const lines=mode==='owner'?staff.slice(0,60).map((p:any)=>{const role=p.role||'',medical=['medical_head','medic'].includes(role),coaching=['manager','assistant','coach','principal'].includes(role)||['감독','수석코치','코치'].includes(p.job),metric=medical?availability:coaching?performance:finance;return {left:p.name||p.handle,right:OFFICE_ROLES[role as keyof typeof OFFICE_ROLES]||p.job||role,score:String(Math.round((p.rating??p.skill??60)*.6+metric*.4))+'/100',note:medical?'reviewMedical':coaching?'reviewCoaching':'reviewOperations'};}):[];
 const a:NewsArticle={id,season:s.year,date:s.date,category:'operations',template:mode==='owner'?'ownerReview':'managerReview',fields:[s.clubName,month,String(score),String(trust),String(played),String(wins),String(availability),String(Math.round(s.balance)),manager,s.currency],lines,read:false};
 m.articles.unshift(a);m.articles.sort((a:NewsArticle,b:NewsArticle)=>b.date.localeCompare(a.date)||a.id.localeCompare(b.id));
}
