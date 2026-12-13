import {z} from 'zod';
import type {Game,Player,Team} from './baseball-types';
import {overall} from './rules';
import {recordCash} from './accounting';
const id=z.string().max(220),right=z.object({player:id,from:id,salary:z.number().nonnegative(),grade:z.enum(['A','B','C']),year:z.number().int()});
const claim=right.extend({to:id,until:z.string().max(12),paid:z.number().nonnegative(),closed:z.boolean(),pick:id.optional()});
export const rightsSchema=z.object({history:z.array(z.tuple([id,z.number().nonnegative(),z.number().nonnegative()])).max(2000).optional(),rights:z.array(right).max(1400),claims:z.array(claim).max(1400)});
export type Rights=z.infer<typeof rightsSchema>;
export type Claim=z.infer<typeof claim>;
export const domestic='KDL';
// Rank by the last three available season salaries. Cash compensation still uses final pay.
export function snapshotRights(g:Game){
 const teams=new Set(g.teams.filter(t=>t.league===domestic).map(t=>t.id)),nation=g.teams.find(t=>t.league===domestic)?.nation;
 const history=new Map((g.faRights?.history||[]).map(([id,a,b])=>[id,[a,b]]));
 const mean=(p:Player)=>{const prior=(history.get(p.id)||[]).filter(v=>v>0);return (p.salary+prior.reduce((a,b)=>a+b,0))/(1+prior.length);};
 const ranked=g.players.filter(p=>teams.has(p.team)&&p.nation===nation&&!p.internationalOnly).sort((a,b)=>mean(b)-mean(a)||a.id.localeCompare(b.id));
 const counts=new Map<string,number>();
 const grades=new Map<string,'A'|'B'|'C'>();
 for(const [i,p] of ranked.entries()){
  const n=(counts.get(p.team)||0)+1;counts.set(p.team,n);
  grades.set(p.id,n<=3&&i<30?'A':n<=10&&i<60?'B':'C');
 }
 g.faRights={history:ranked.slice(0,2000).map(p=>[p.id,p.salary,history.get(p.id)?.[0]||0]),claims:(g.faRights?.claims||[]).filter(r=>!r.closed||r.year>=g.year-1),rights:[]};
 return (p:Player)=>{
  const grade=grades.get(p.id);
  if(grade&&p.salary>0&&p.service>=7)g.faRights!.rights.push({from:p.team,player:p.id,grade,salary:p.salary,year:g.year});
 };
}
export const rightOf=(g:Game,id:string)=>g.faRights?.rights.find(r=>r.player===id&&r.year===g.year);
export function feeFor(g:Game,id:string,t:Team){
 const r=rightOf(g,id);
 return r&&t.league===domestic&&t.id!==r.from?Math.round(r.salary*(r.grade==='A'?3:r.grade==='B'?2:1.5)):0;
}
export function eligible(g:Game,c:Claim){
 if(c.closed||c.grade==='C')return [];
 const t=g.teams.find(t=>t.id===c.to);
 const history=new Map((g.faRights?.history||[]).map(([id,a,b])=>[id,[a,b]]));
 const mean=(p:Player)=>{const prior=(history.get(p.id)||[]).filter(v=>v>0);return (p.salary+prior.reduce((a,b)=>a+b,0))/(1+prior.length);};
 const ranked=g.players.filter(p=>p.team===c.to&&!p.internationalOnly&&p.nation===t?.nation&&p.id!==c.player)
 .sort((a,b)=>(overall(b)*3+b.potential-b.age)-(overall(a)*3+a.potential-a.age)||a.id.localeCompare(b.id));
 return ranked.slice(c.grade==='A'?20:25).filter(p=>p.level==='reserve'&&p.contractEnd>=g.year&&!p.returnDate&&(!p.contract||p.contract.status==='normal')&&(!p.contract?.second||p.contract.second.complete)&&(!p.contract?.rule5||p.contract.rule5.complete));
}
export function settle(g:Game,id:string,pick?:string,auto=false){
 const c=g.faRights?.claims.find(r=>!r.closed&&r.player===id);
 if(!c||!auto&&(c.from!==g.career.clubJob||g.match||g.career.mode==='owner'))throw Error('FA');
 const buyer=g.teams.find(t=>t.id===c.to)!,seller=g.teams.find(t=>t.id===c.from)!;
 const p=pick?eligible(g,c).find(p=>p.id===pick):undefined;
 if(pick&&(!p||g.day>c.until))throw Error('FA');
 if(p){
  const refund=c.salary;
  if(!g.career.sandbox||buyer.id!==g.career.clubJob){buyer.budget+=refund;recordCash(g,refund,'playerSales',p.name,true,buyer.id);}
  p.team=seller.id;p.level='reserve';p.forty=false;c.pick=p.id;c.paid-=refund;
 }
 seller.budget+=c.paid;recordCash(g,c.paid,'playerSales','FA · '+buyer.short,true,seller.id);c.closed=true;
 if([buyer.id,seller.id].includes(g.career.clubJob||''))g.news.unshift({date:g.day,text:'FA · '+buyer.short+' → '+seller.short+' · $'+c.paid+(p?' + '+p.name:'')});
 return g;
}
export function expireClaims(g:Game){
 for(const c of g.faRights?.claims||[])if(!c.closed&&g.day>c.until)settle(g,c.player,undefined,true);
}
export function onSigned(g:Game,p:Player,t:Team){
 const r=rightOf(g,p.id),paid=feeFor(g,p.id,t);
 if(!r||!g.faRights)return;
 g.faRights.rights=g.faRights.rights.filter(v=>v!==r);
 if(!paid)return;
 const c={...r,paid,to:t.id,until:new Date(Date.parse(g.day)+3*86400000).toISOString().slice(0,10),closed:false};
 if(!g.career.sandbox||t.id!==g.career.clubJob){t.budget-=paid;recordCash(g,-paid,'playerPurchases','FA · '+p.name,true,t.id);}
 g.faRights.claims.unshift(c);
 if(c.grade==='C'||c.from!==g.career.clubJob||g.career.mode==='owner')settle(g,p.id,undefined,true);
 else g.news.unshift({date:g.day,text:'FA · '+p.name+' → '+t.short+' · '+c.grade+' · '+c.until});
}
