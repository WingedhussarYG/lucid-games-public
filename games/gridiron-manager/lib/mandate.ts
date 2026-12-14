export type Scope='renew'|'sign'|'move'|'press'|'digest';
export type Rule={agent?:'scout'|'director';mode:'manual'|'approve'|'auto';years:number;raise:number;total:number};
export type Rules=Partial<Record<Scope,Rule>>;
export type Decision={task:Scope;id:string;date:string;cost:number;reason:string;until:string;person:string};
export type Mandate={rules?:Rules;decisions?:Decision[]};
export function rulesOf(value:unknown):Rules{
 const rules:Rules={};
 for(const k of ['renew','sign','move','press','digest'] as const){
  const r=(value as Rules)?.[k];
  if(r&&['manual','approve','auto'].includes(r.mode)&&[r.years,r.raise,r.total].every(n=>Number.isFinite(n)&&n>=0&&n<=1e15)&&Number.isInteger(r.years))
   rules[k]={...(k==='renew'?{agent:r.agent==='director'?'director' as const:'scout' as const}:{}),mode:r.mode,years:r.years,raise:r.raise,total:r.total};
 }
 return rules;
}
type Check={id:string;date:string;until:string;person:string;cash:number;due:number;other:number;wage:number;old:number;years:number;total:number;eligible:boolean};
export function evaluate(d:Mandate&{cashFloor:number},task:Scope,x:Check){
 const r=rulesOf(d.rules)[task];if(!r||r.mode==='manual')return 'manual';
 if(!x.eligible||!x.until||x.date>x.until||![x.cash,x.due,x.other,x.wage,x.old,x.years,x.total,d.cashFloor].every(n=>Number.isFinite(n)&&n>=0))return 'status';
 if(r.mode==='approve')return 'approve';
 if(x.years>r.years||x.wage*100>x.old*(100+r.raise)||x.total>r.total)return 'limit';
 if(x.cash-x.other-x.due<d.cashFloor)return 'funds';
 return 'auto';
}
export function record(d:Mandate,task:Scope,x:Check,reason:string){
 const prior=d.decisions||[],{id,date,total:cost,until,person}=x;
 if(prior.some(a=>a.id===id&&a.task===task&&a.reason===reason&&a.cost===cost&&a.until===until))return;
 d.decisions=[{id,date,task,cost,until,reason,person},...prior].slice(0,30);
}
