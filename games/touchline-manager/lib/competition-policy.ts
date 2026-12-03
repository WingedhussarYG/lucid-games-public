import {licensingDebt} from './confederation-finance';
import {z} from 'zod';
import {type Game,type Team,reputation} from './game';
import {cupRule} from './cup-rules';
import {competitionTable} from './world';
export const associationOf=(t?:Team)=>t?.association||t?.league.replace('reserve:','').split('.')[0]||'';
const INITIAL_ORDER='eng ita esp ger fra ned por bel cze tur nor aut sco gre den sui pol srb ukr cro cyp swe hun rou svk svn bul aze isr'.split(' ');
const id=z.string().max(100),points=z.number().finite().min(0).max(10000);
export const policySchema=z.object({version:z.literal(1),since:z.string(),seasons:z.record(id,z.record(id,z.object({conf:id,clubs:z.record(id,z.object({association:id,points,clubPoints:points}))}))),audits:z.array(z.object({competition:id,season:z.number(),team:id,eligible:z.boolean(),reasons:z.array(z.string().max(500)).max(10)})).max(2000)});
export type CompetitionPolicy=z.infer<typeof policySchema>;
export function ensurePolicy(g:Game){if(g.world&&!g.world.policy)g.world.policy={version:1,since:g.day,seasons:{},audits:[]};return g;}
export function collectCoefficients(g:Game){
 if(!g.world)return g;ensurePolicy(g);const state=g.world.policy!;
 for(const c of Object.values(g.world.competitions)){
  const rule=cupRule(c.qualification?.target||c.id);if(!rule||rule.national||rule.conf==='WORLD'||c.phase==='qualification-wait')continue;
  const fs=(g.schedules[c.id]||[]).flat(),clubs:Record<string,{association:string;points:number;clubPoints:number}>={};
  for(const tid of c.teams)clubs[tid]={association:associationOf(g.teams.find(t=>t.id===tid)),points:0,clubPoints:0};
  for(const f of fs)if(f.hg!==null&&f.ag!==null)for(const [tid,a,b]of [[f.h,f.hg,f.ag],[f.a,f.ag,f.hg]]as const){const row=clubs[tid];if(!row)continue;const p=a>b?2:a===b?1:0;row.points+=c.qualification?p/2:p;row.clubPoints+=c.qualification?0:p;}
  if(!c.qualification){
   const main=fs.filter(f=>['league','groups'].includes(f.phase||''));
   if(main.length&&main.every(f=>f.hg!==null)){
    const rows=competitionTable(g,c.id,main[0].phase);rows.forEach((row,i)=>{const bonus=c.id==='eufc.masters'?Math.max(6,12-i*.25):c.id==='eufc.continental'?Math.max(0,6-i*.25):c.id==='eufc.frontier'?Math.max(0,4-i*.125):0;if(clubs[row.team.id]){clubs[row.team.id].points+=bonus;clubs[row.team.id].clubPoints+=bonus;}});
   }
   for(const phase of ['round16','quarter','semi','final'])for(const tid of new Set(fs.filter(f=>f.phase===phase).flatMap(f=>[f.h,f.a]))){const bonus=c.id==='eufc.masters'?1.5:c.id==='eufc.continental'?1:c.id==='eufc.frontier'?.5:0;if(clubs[tid]){clubs[tid].points+=bonus;clubs[tid].clubPoints+=bonus;}}
   if(main.length&&(c.id==='eufc.continental'||c.id==='eufc.frontier'))for(const row of Object.values(clubs))row.clubPoints=Math.max(row.clubPoints,c.id==='eufc.continental'?3:2.5);
  }
  (state.seasons[String(c.season)]||={})[c.id]={conf:rule.conf,clubs};
 }
 const latest=Math.max(g.year,...Object.keys(state.seasons).map(Number));for(const year of Object.keys(state.seasons))if(Number(year)<latest-6)delete state.seasons[year];
 state.audits=state.audits.filter(a=>a.season>=latest-2).slice(-2000);return g;
}
export function associationRanking(g:Game,conf:string,through=g.year-1){
 const result=new Map<string,{association:string;total:number;seasons:Record<string,number>}>();
 for(const [year,competitions]of Object.entries(g.world?.policy?.seasons||{}))if(+year<=through&&+year>through-5){
  const rows=new Map<string,{points:number;clubs:Set<string>}>();
  for(const c of Object.values(competitions))if(c.conf===conf)for(const [tid,r]of Object.entries(c.clubs)){const row=rows.get(r.association)||{points:0,clubs:new Set<string>()};row.points+=r.points;row.clubs.add(tid);rows.set(r.association,row);}
  for(const [a,r]of rows){const value=Math.floor(r.points/Math.max(1,r.clubs.size)*1000)/1000,row=result.get(a)||{association:a,total:0,seasons:{}};row.seasons[year]=value;row.total+=value;result.set(a,row);}
 }
 const fallback=conf==='EUFC'?INITIAL_ORDER:[];for(const a of fallback)if(!result.has(a))result.set(a,{association:a,total:0,seasons:{}});
 return [...result.values()].sort((a,b)=>b.total-a.total||Object.keys({...a.seasons,...b.seasons}).sort().reverse().reduce((d,y)=>d||(b.seasons[y]||0)-(a.seasons[y]||0),0)||(fallback.indexOf(a.association)<0?999:fallback.indexOf(a.association))-(fallback.indexOf(b.association)<0?999:fallback.indexOf(b.association))||a.association.localeCompare(b.association));
}
export function clubCoefficient(g:Game,tid:string,through=g.year-1){let value=0;for(const [y,cs]of Object.entries(g.world?.policy?.seasons||{}))if(+y<=through&&+y>through-5)for(const c of Object.values(cs))value+=c.clubs[tid]?.clubPoints||0;const t=g.teams.find(t=>t.id===tid),a=associationRanking(g,'EUFC',through).find(r=>r.association===associationOf(t));return Math.max(value,(a?.total||0)*.2);}
export function licenseReview(g:Game,tid:string,date=g.day){
 const reasons:string[]=[];const t=g.teams.find(t=>t.id===tid);if(!t||t.id.startsWith('NT:')||t.id==='FREE')reasons.push('구단 자격 없음');
 const debt=licensingDebt(g,tid,date);if(debt.assessable>0&&!(tid===g.teamId&&g.career?.sandbox))reasons.push(debt.conf+' · 연체 지급금 '+Math.round(debt.assessable));
 if(g.players.filter(p=>p.teamId===tid).length<11)reasons.push('계약 선수 11명 미만');
 return {eligible:!reasons.length,reasons};
}
export function auditCandidates(g:Game,competition:string,season:number,ids:string[],limit=Infinity){
 // Game rule: shared ownership never disqualifies an otherwise eligible club.
 ensurePolicy(g);const out:string[]=[];
 for(const team of new Set(ids)){if(out.length>=limit)break;const review=licenseReview(g,team,g.day);g.world!.policy!.audits.push({competition,season,team,...review});if(review.eligible)out.push(team);}
 return out;
}
export function orderByCoefficient(g:Game,ids:string[],year:number){const scores=new Map(ids.map(id=>[id,clubCoefficient(g,id,year-1)]));return [...ids].sort((a,b)=>scores.get(b)!-scores.get(a)!||reputation(g.teams.find(t=>t.id===b)!)-reputation(g.teams.find(t=>t.id===a)!)||a.localeCompare(b));}
