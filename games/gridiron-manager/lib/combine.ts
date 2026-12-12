import type {Game,Match,Player,Pick,Stats} from './football-types';
import {reportFor} from './scouting';
import {capBreakdown,capYear} from './football-cap';
export const rookiePay=(rank:number)=>Math.round(900000+5500000/Math.sqrt(Math.max(1,rank)));
const clamp=(x:number)=>Math.max(1,Math.min(99,Math.round(x)));
export function combine(g:Game,p:Player){
 const report=reportFor(g,p.id),visits=report?.n||0;
 let n=0;for(const c of p.id+g.draft.year)n=Math.imul(n^c.charCodeAt(0),16777619);
 const noise=(scale:number)=>((Math.imul(n,scale)>>>0)%201-100)/100;
 const forty=Math.round((5.78-p.speed*.015+noise(17)*.09)*100)/100;
 const reps=Math.max(1,Math.round(p.power*.34+noise(31)*3));
 const risk=p.injuryUntil>g.day?2:p.fitness<65||noise(71)>.65?1:0;
 const spread=Math.max(3,10-Math.min(5,visits)-(report?.scope==='full'?3:0))+risk;
 const traits=['OL','DL','LB','TE'].includes(p.pos)?p.power:['QB','K','P'].includes(p.pos)?p.skill:p.speed;
 const grade=p.rating*.86+traits*.14+noise(353)*spread;
 return {forty,reps,risk,lo:clamp(grade-spread),hi:clamp(grade+spread),visits};
}
export type Review=ReturnType<typeof combine>&{id:string;name:string;pos:string;day:string;year:number;pick:number;available:number;played:number;snaps:number;result:number;games:number};
export function signCard(g:Game,p:Player,pick:Pick){
 if(pick.owner!==g.teamId)return;
 const card:Review={...combine(g,p),id:p.id,name:p.name,pos:p.pos,day:g.day,year:pick.year,pick:pick.overall,available:0,played:0,snaps:0,result:0,games:0};
 g.draftReviews=[card,...(g.draftReviews||[]).filter(x=>x.id!==p.id&&x.year>=pick.year-2)].slice(0,64);
}
function output(pos:string,s:Stats){
 if(pos==='QB')return s.passYds;
 if(pos==='RB'||pos==='FB')return s.rushYds+s.recYds;
 if(pos==='WR'||pos==='TE')return s.recYds;
 if(pos==='K')return s.fg;
 if(pos==='P')return s.puntYds;
 if(['OL','OT','OG','C'].includes(pos))return s.snaps;
 return s.tackles;
}
export function reviewMatch(g:Game,m:Match){
 if(m.preseason||!g.draftReviews?.length)return;
 for(const q of g.draftReviews){
  if(g.year<q.year||g.year>=q.year+2)continue;
  const p=g.players.find(p=>p.id===q.id);if(!p||p.team!==m.home&&p.team!==m.away)continue;
  q.games++;const s=m.box[q.id];
  if((p.injuryUntil<=g.day&&p.status==='active')||s?.snaps)q.available++;
  if(s?.snaps){q.played++;q.snaps+=s.snaps;q.result+=output(q.pos,s);}
 }
}
export function compareSlots(g:Game,slots:Pick[]){
 const ranked=g.players.filter(p=>p.team==='DRAFT').map(p=>({p,grade:combine(g,p)})).sort((a,b)=>b.grade.lo+b.grade.hi-a.grade.lo-a.grade.hi);
 const now=capBreakdown(g,g.teamId);
 return slots.map(pick=>{
  const offset=Math.max(0,pick.overall-1-g.draft.index),candidates=ranked.slice(offset,offset+5);
  const amount=rookiePay(pick.overall),player=candidates[0]?.p;
  const cost=player?capBreakdown(g,g.teamId,[],[{...player,salary:amount,bonus:amount,bonusAnnual:amount/4,contractEnd:capYear(g)+3}]).total-now.total:amount*1.25;
  return {pick,cost,next:amount*1.25,room:now.limit-now.total-cost,range:candidates.length?[Math.min(...candidates.map(x=>x.grade.lo)),Math.max(...candidates.map(x=>x.grade.hi))]:[],names:candidates.map(x=>x.p.name)};
 });
}
