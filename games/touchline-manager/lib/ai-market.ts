import {checkFinancialSigning,registerAsset,recordDisposal} from './financial-fairplay';
import {checkRecruitment,recordRecruitment} from './recruitment-policy';
import {type Game,type Player,type Team,hash,reputation,money,role,uuid} from './game';
import {windowOpen} from './competition-rules';
import {checkAfdSigning,attachAfdSigning} from './afd-budget';
import {freeAgencyAt,offeredWage,playingClub,primeEnd,veteranAge} from './football-career-market';
import {archiveRetirements} from './retired-footballers';
import {askingPrice} from './market-value';
import {ensurePlans,planFit} from './ai-plans';

type Review={week:number;league:string;window:number;visits:number;needs:number;priced:number;bids:number;signed:number;free:number;reason:string};
export type Economy={rotation?:Record<string,Review>;reviews?:number;week:number;year:number;lastFreeReview?:string;budgets:Record<string,number>;activity:{day:string;player:string;from:string;to:string;fee:number}[]};
const WEEK=604800000;
const targets={GK:3,DF:8,MF:8,FW:6};
type Role=keyof typeof targets;
type Squad={size:number;counts:Record<Role,number>;best:Record<Role,number>};
const emptySquad=():Squad=>({size:0,counts:{GK:0,DF:0,MF:0,FW:0},best:{GK:0,DF:0,MF:0,FW:0}});
export function economyOf(g:Game):Economy{return g.economy||{week:Math.floor(Date.parse(g.day)/WEEK),year:g.year,budgets:Object.fromEntries(g.teams.filter(playingClub).map(t=>[t.id,Math.max(1000000,(reputation(t)-38)**2*27000)])),activity:[]};}
export function rivalBids(g:Game,p:Player){
 if(p.rating<75&&p.potential<82)return [];
 const e=economyOf(g),week=Math.floor(Date.parse(g.day)/WEEK),free=p.teamId==='FREE';
 return g.teams.filter(t=>t.id!==g.teamId&&t.id!==p.teamId&&playingClub(t)&&windowOpen(g.day,t.league)&&(e.budgets[t.id]||0)>=(free?offeredWage(p)*12:p.value*1.15)&&Math.abs(reputation(t)-p.rating)<17)
  .sort((a,b)=>hash(p.id+a.id+week)-hash(p.id+b.id+week)).slice(0,1+hash(p.id+week)%3)
  .map(t=>({team:t,fee:free?0:Math.round(askingPrice(g,p,t.id).ask*(1.02+(hash(t.id+p.id+week)%12)/100)),wage:Math.ceil(offeredWage(p)*(1+(hash(p.id+t.id+week)%13)/100)),expires:new Date((week+1)*WEEK).toISOString().slice(0,10)}));
}
export function checkRivalBid(g:Game,p:Player,fee:number,wage:number){if(g.career?.sandbox)return;const bids=rivalBids(g,p),best=bids.sort((a,b)=>b.fee-a.fee||b.wage-a.wage)[0];if(best&&(fee<best.fee||wage<best.wage))throw Error(`${best.team.short}도 협상 중입니다. 이적료 ${money(best.fee)} · 주급 ${money(best.wage)} 이상 또는 다른 선수를 검토하세요.`);}

function canSign(g:Game,p:Player,t:Team,wage:number,fee:number,years:number,bonus:number){
 try{
  checkRecruitment(g,p,t.id);
  checkFinancialSigning(g,p,wage,fee+bonus,years,0,t.id);
  checkAfdSigning(g,p,wage,t.id);
  return true;
 }catch{return false;}
}
function reserveOnPitch(g:Game){
 const matches=[g.match,g.career?.national?.match];
 return new Set(matches.flatMap(m=>m?[...m.homeXI,...m.awayXI,...(m.bench||[]),...(m.startingXI||[])]:[]));
}
function acquire(g:Game,e:Economy,p:Player,t:Team,wage:number,fee:number,years:number,bonus=0):Game{
 const from=p.teamId;
 if(from!=='FREE')g=recordDisposal(g,p,fee,from);
 g=registerAsset(g,p,fee,0,bonus,years,0,t.id);
 g=recordRecruitment(g,p,t.id);
 const next:Player={...p,teamId:t.id,wage,morale:80};delete next.freeAgency;
 const f=g.finance||{contracts:[],payments:[],ledger:[]},prior=f.contracts.find(c=>c.player===p.id);
 const end=new Date(g.day+'T12:00:00Z');end.setUTCFullYear(end.getUTCFullYear()+years);
 const contract={id:uuid(),player:p.id,club:t.id,from,start:g.day,end:end.toISOString().slice(0,10),wage,fee,sellOn:0,extension:false,appearances:p.apps,goals:p.goals,appearance:0,appearanceTarget:30,goal:0,goalTarget:20,appearancePaid:false,goalPaid:false};
 const payments=prior?.sellOn&&fee?[...f.payments,{id:uuid(),club:from,to:prior.from,player:p.id,amount:Math.round(fee*prior.sellOn/100),due:g.day,paid:false}]:f.payments;
 const entry={day:g.day,player:p.name,from,to:t.id,fee};
 e.budgets[t.id]-=fee+bonus;
 if(from!=='FREE')e.budgets[from]=(e.budgets[from]||0)+fee;
 e.activity.unshift(entry);
 return attachAfdSigning({...g,players:g.players.map(v=>v.id===p.id?next:v),finance:{...f,payments,contracts:[...f.contracts.filter(c=>c.player!==p.id),contract]},transfers:[entry,...g.transfers].slice(0,10000)},next,t.id);
}
function squadSummary(players:Player[]){
 const map=new Map<string,Squad>();
 for(const p of players){const s=map.get(p.teamId)||emptySquad(),r=role(p.pos) as Role;s.size++;s.counts[r]++;s.best[r]=Math.max(s.best[r],p.rating);map.set(p.teamId,s);}
 return map;
}
function recruitingFit(p:Player,t:Team,s:Squad,e:Economy,wage:number){
 const rep=reputation(t),group=role(p.pos) as Role,prime=p.age>=22&&p.age<=primeEnd(p);
 const targetLevel=p.rating-Math.min(14,Math.max(0,p.age-primeEnd(p))*1.45);
 const available=e.budgets[t.id]||0,need=targets[group]-s.counts[group];
 const upgrade=p.rating>s.best[group]+1,limit=prime||p.rating>=78?42:34;
 const rich=available>=wage*90&&targetLevel>rep;
 if(s.size>=limit||available<wage*16||Math.abs(rep-targetLevel)>(rich?29:19)||rep-p.rating>13)return -Infinity;
 if(!prime&&p.rating<76&&need<=0&&!upgrade&&p.rating<rep-2)return -Infinity;
 return 35-Math.abs(rep-targetLevel)*1.6+Math.max(-6,Math.min(3,need))*3+(rich?2:0)+(upgrade?3:0);
}
// Count each buyer independently. Reserve a fourth place for free transfers.
function intake(g:Game,today:string){
 const since=new Date(Date.parse(today)-365*86400000).toISOString().slice(0,10);
 const n=new Map<string,number>();
 for(const x of g.transfers)if(x.day>since&&x.day<=today&&x.from!==g.teamId&&x.to!==g.teamId&&x.to!=='FREE')n.set(x.to,(n.get(x.to)||0)+1);
 return n;
}
const FREE_AGENT_DAYS=365;
function matchFreeAgents(g:Game,e:Economy){
 const free=g.players.filter(p=>p.teamId==='FREE');
 if(!free.length||e.lastFreeReview===g.day&&free.every(p=>p.freeAgency))return g;
 const protectedIds=reserveOnPitch(g),summary=squadSummary(g.players);
 const clubs=g.teams.filter(t=>t.id!==g.teamId&&playingClub(t));
 const retired=new Map<string,Player[]>(),shortlisted=new Set(g.shortlist);
 const today=g.day;
 // Strong and prime-age players receive the first available offers across all eligible buyers.
 free.sort((a,b)=>b.rating-a.rating||b.potential-a.potential||a.id.localeCompare(b.id));
 const metadata=new Map<string,Player>();
 const signed=intake(g,today);
 const eligible=new Map<string,Team[]>();
  for(const original of free){
  if(protectedIds.has(original.id))continue;
  const p=original.freeAgency?original:{...original,freeAgency:freeAgencyAt(g,original,today)};
  const fa=p.freeAgency!,day=today>fa.deadline?fa.deadline:today;
  if(!original.freeAgency)metadata.set(p.id,p);
  if(day<fa.since)continue;
  const wage=offeredWage(p),years=p.age>primeEnd(p)?1:3,bonus=wage*4;
  // On a long calendar jump review a missed window exactly once, up to its actual closing day.
  let buyer:Team|undefined;
  if((e.reviews??1)>=1&&!p.injury&&(!e.lastFreeReview||day>=e.lastFreeReview)){
   if(!eligible.has(day))eligible.set(day,clubs.filter(t=>windowOpen(day,t.league)));
   const options=eligible.get(day)!.filter(t=>(signed.get(t.id)||0)<4).map(t=>({t,score:recruitingFit(p,t,summary.get(t.id)||emptySquad(),e,wage)})).filter(v=>Number.isFinite(v.score))
    .sort((a,b)=>b.score-a.score||hash(a.t.id+p.id+day)-hash(b.t.id+p.id+day));
   const atDay={...g,day};
   buyer=options.find(({t})=>canSign(atDay,p,t,wage,0,years,bonus))?.t;
   if(buyer){
    e.reviews=Math.max(0,(e.reviews??1)-1);
    const record=e.rotation?.[buyer.id];if(record)record.free++;
    g={...acquire(atDay,e,p,buyer,wage,0,years,bonus),day:today};
    signed.set(buyer.id,(signed.get(buyer.id)||0)+1);metadata.delete(p.id);
    const group=role(p.pos) as Role,s=summary.get(buyer.id)||emptySquad();s.size++;s.counts[group]++;s.best[group]=Math.max(s.best[group],p.rating);summary.set(buyer.id,s);
   }
  }
  // A free agent who finds no club within a year leaves the game (see archiveRetirements: one in ten joins a club's staff).
  const yearOut=new Date(Date.parse(fa.since)+FREE_AGENT_DAYS*86400000).toISOString().slice(0,10);
  if(!buyer&&today>=yearOut&&!shortlisted.has(p.id)){
   const group=retired.get(yearOut)||[];group.push(p);retired.set(yearOut,group);metadata.delete(p.id);
  }
  else if(!buyer&&today>fa.deadline){
   if(p.age>=veteranAge(p)){
    const exitDay=new Date(Date.parse(fa.deadline)+86400000).toISOString().slice(0,10);
    const group=retired.get(exitDay)||[];group.push(p);retired.set(exitDay,group);metadata.delete(p.id);
   }
   else metadata.set(p.id,{...p,freeAgency:{...fa,deadline:freeAgencyAt(g,p,today,fa.previousClub).deadline}});
  }
 }
 if(metadata.size)g={...g,players:g.players.map(p=>metadata.get(p.id)||p)};
 e.lastFreeReview=today;
 for(const [exitDay,group] of [...retired].sort(([a],[b])=>a.localeCompare(b))){
  g=archiveRetirements({...g,day:exitDay},group,exitDay);
 }
 return {...g,day:today};
}
export function settleAiMarket(original:Game):Game{
 const e=structuredClone(economyOf(original)),target=Math.floor(Date.parse(original.day)/WEEK),protectedIds=reserveOnPitch(original);
 let g=original;
 let plans=ensurePlans(original,e.budgets);
 // Pace completed negotiations across windows. Unused opportunities carry over;
 // each club keeps its own intake and financial checks. No cutoff at season end.
 e.reviews=Math.max(0,Math.min(32,e.reviews??3));
 const waiting=g.players.some(p=>p.teamId==='FREE'&&!p.injury);
 for(let w=e.week+1;w<=target;w++){
  const day=new Date(w*WEEK).toISOString().slice(0,10),year=Number(day.slice(0,4));g={...g,day};
  if(year>e.year){
   for(const t of g.teams.filter(playingClub)){
    const staff=(g.lifecycle?.appointments?.[t.id]||[]).filter(a=>a.until>=year),operations=staff.find(a=>a.employee.role==='operations')?.employee;
    const allotment=Math.max(1e6,(reputation(t)-38)**2*18000)*(1+(operations?.rating||0)/2000);
    e.budgets[t.id]=Math.max(0,Math.min(5e8,(e.budgets[t.id]||0)+allotment-staff.reduce((sum,a)=>sum+a.employee.salary,0)));
   }
   e.year=year;
  }
  e.reviews=Math.min(32,e.reviews+65*7/365);
  const reserved=waiting&&w%4===0?1:0;
  const open=g.teams.filter(t=>t.id!==g.teamId&&playingClub(t)&&windowOpen(day,t.league));
  if(!open.length)continue;
  plans=ensurePlans({...g,clubPlans:plans},e.budgets);
  const rosters=squadSummary(g.players),clubsById=new Map(g.teams.map(t=>[t.id,t]));
  const signed=intake(g,day),rotation=e.rotation??={};
  // One scheduled review per club per window, with a second pass only after the first.
  // Capacity for reviewing needs is independent of the cash and completed-deal limits.
  const spans=new Map<string,[number,number]>();
  function span(l:string):[number,number]{
   if(!spans.has(l)){
    const active=(i:number)=>windowOpen(new Date(i*WEEK).toISOString().slice(0,10),l);
    let start=w,end=w;while(start>w-52&&active(start-1))start--;while(end<w+52&&active(end+1))end++;
    spans.set(l,[start,end]);
   }
   return spans.get(l)!;
  }
  let capacity=0;
  const queue=open.map(t=>{
   const [start,end]=span(t.league),last=rotation[t.id]?.week??-1,first=last<start;
   if(first)capacity+=1/(1+end-w);
   const gap=Object.values(rosters.get(t.id)?.counts??{}).some(x=>!x);
   return {t,start,end,first,last,gap,tie:hash(w+'/'+t.id)};
  }).sort((a,b)=>Number(b.first)-Number(a.first)||a.end-b.end||a.last-b.last||Number(b.gap)-Number(a.gap)||a.tie-b.tie);
  const contracts=new Map(g.finance?.contracts.map(c=>[c.player,c]));
  const byRole=new Map<Role,Player[]>();
  for(const p of g.players){const k=role(p.pos) as Role;if(!byRole.has(k))byRole.set(k,[]);byRole.get(k)!.push(p);}
  const moved=new Set<string>();
  for(const {t,start} of queue.slice(0,Math.max(11,Math.ceil(capacity)))){
   const row=rotation[t.id]??={week:w,league:t.league,window:start,visits:0,needs:0,priced:0,bids:0,signed:0,free:0,reason:''};
   row.week=w;row.window=start;row.visits++;
   if((signed.get(t.id)||0)>=3){row.reason='intake';continue;}
   const squad=rosters.get(t.id)||emptySquad();if(squad.size>32){row.reason='full';continue;}
   if(!(e.budgets[t.id]>0)){row.reason='budget';continue;}
   if(plans[t.id]?.needs.length)row.needs++;
   if(e.reviews<1+reserved){row.reason='capacity';continue;}
   row.reason='no-candidate';
   const plan=plans[t.id],thin=(Object.keys(targets) as Role[]).sort((a,b)=>squad.counts[a]/targets[a]-squad.counts[b]/targets[b])[0];
   // AI-01 + volume: the plan's needs in priority order first, then the thinnest role as an opportunistic signing that
   // still respects the plan's wage room and transfer budget (no plan: the old ranking).
   const roles=[...new Set([...(plan?.needs.filter(n=>n.role in targets).map(n=>n.role as Role)||[]),thin])].slice(0,3);

   let pick:{p:Player;fee:number}|undefined,need:Role=thin;
   for(const want of roles){need=want;
   const candidates=(byRole.get(need)||[]).filter(p=>{
    if(moved.has(p.id))return false;
    const old=contracts.get(p.id),past=p.age-primeEnd(p);
    if(p.teamId===g.teamId||p.teamId===t.id||['FREE','INT-POOL'].includes(p.teamId)||p.teamId.startsWith('NT:')||p.injury||protectedIds.has(p.id)||role(p.pos)!==need||(rosters.get(p.teamId)?.size||0)<=22||p.value*1.15>(e.budgets[t.id]||0)||old?.loan||old&&Date.parse(day)-Date.parse(old.start)<90*86400000)return false;
    const seller=clubsById.get(p.teamId);
    const veteranCeiling=seller?Math.max(62,reputation(seller)-Math.min(4,Math.floor(past/2))):p.rating;
    return p.rating>=reputation(t)-20&&(past<=1||reputation(t)<=Math.min(veteranCeiling,p.rating-Math.min(7,past*.7)));
   }).sort((a,b)=>(b.rating+(b.age<24?5:0))-(a.rating+(a.age<24?5:0))||hash(a.id+t.id+w)-hash(b.id+t.id+w));
   // AI-01: candidates ranked by the club's plan; MK-04: the fee is the seller's asking price, as for the user.
   const priced=candidates.slice(0,40).map(p=>({p,fee:askingPrice(g,p,t.id).ask})).filter(x=>x.fee<=(e.budgets[t.id]||0));
   row.priced+=priced.length;if(candidates.length&&!priced.length)row.reason="budget";
   const planned=!!plan?.needs.some(n=>n.role===need);
   const ranked=plan&&planned?priced.map(x=>({...x,s:planFit(plan,{role:need,age:x.p.age,ability:x.p.rating,potential:x.p.potential,wage:offeredWage(x.p),fee:x.fee})})).filter(x=>Number.isFinite(x.s)).sort((a,b)=>b.s-a.s).slice(0,15)
    :priced.filter(x=>!plan||offeredWage(x.p)<=Math.max(plan.wageRoom,0)*1.25&&x.fee<=Math.max(plan.transferBudget,(e.budgets[t.id]||0)*.35)).slice(0,15);
   if(ranked.length){row.reason='eligibility';row.bids++;}else if(priced.length)row.reason='wage-or-fit';
   pick=ranked.find(x=>canSign(g,x.p,t,offeredWage(x.p),x.fee,x.p.age>primeEnd(x.p)?1:3,0));
   if(pick)break;}
   if(!pick)continue;const p=pick.p;
   g=acquire(g,e,p,t,offeredWage(p),pick.fee,p.age>primeEnd(p)?1:3);
   row.signed++;row.reason='signed';moved.add(p.id);
   e.reviews-=1;
   squad.size++;squad.counts[need]++;rosters.set(t.id,squad);const seller=rosters.get(p.teamId)!;seller.size--;seller.counts[need]--;
  }
 }
 g=matchFreeAgents({...g,day:original.day},e);
 e.week=target;e.activity=e.activity.slice(0,100);
 return {...g,economy:e,clubPlans:plans};
}
