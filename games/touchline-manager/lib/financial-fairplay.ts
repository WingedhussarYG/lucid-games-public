import {type Game,type Player,money} from './game';
import {licensingDebt} from './confederation-finance';
export type FinancialPeriod={year:number;revenue:number;wages:number;amortisation:number;agents:number;other:number;disposals:number;contributions:number};
export type FinancialAccount={since:string;lastDay:string;baseRevenue:number;periods:FinancialPeriod[];assets:{player:string;cost:number;start:string;end:string}[]};
export type FinancialFairplay={clubs:Record<string,FinancialAccount>};
const elapsed=(a:string,b:string)=>Math.max(0,(Date.parse(b)-Date.parse(a))/86400000);
const zero=(year:number):FinancialPeriod=>({year,revenue:0,wages:0,amortisation:0,agents:0,other:0,disposals:0,contributions:0});
const yearlyWages=(g:Game,club:string)=>g.players.filter(p=>p.teamId===club).reduce((n,p)=>n+p.wage*52,0)+(club===g.teamId?(g.career?.owner?.staff.reduce((n,s)=>n+s.wage*52,0)||0):0);
export function financialAccount(g:Game,club=g.teamId):FinancialAccount{
 return g.fairplay?.clubs[club]||{since:g.day,lastDay:g.day,baseRevenue:Math.max(1000000,yearlyWages(g,club)/.55),periods:[zero(Number(g.day.slice(0,4)))],assets:(g.finance?.contracts||[]).filter(c=>c.club===club&&c.end>g.day).map(c=>({player:c.player,cost:c.fee,start:c.start,end:c.loan?.until||c.end}))};
}
function edit(g:Game,club:string,fn:(a:FinancialAccount,p:FinancialPeriod)=>void):Game{
 const a=structuredClone(financialAccount(g,club)),year=Number(g.day.slice(0,4));let p=a.periods.find(p=>p.year===year);if(!p){p=zero(year);a.periods.push(p);}fn(a,p);a.periods=a.periods.filter(p=>p.year>=year-4);a.assets=a.assets.filter(x=>x.end>g.day);return {...g,fairplay:{clubs:{...g.fairplay?.clubs,[club]:a}}};
}
export function financialEntry(g:Game,kind:'revenue'|'agents'|'other'|'disposals'|'contributions',amount:number,club=g.teamId){return edit(g,club,(_,p)=>{p[kind]+=amount;});}
export function ensureFairplay(g:Game):Game{return g.fairplay?.clubs[g.teamId]?g:edit(g,g.teamId,()=>{});}
export function accrueFinance(game:Game,from:string,to:string):Game{
 if(game.career?.clubJob===null||to<=from)return game;
 let g=ensureFairplay({...game,day:from}),cursor=from,credited=0;const annual=yearlyWages(game,game.teamId);
 while(cursor<to){const boundary=`${Number(cursor.slice(0,4))+1}-01-01`,end=boundary<to?boundary:to,days=elapsed(cursor,end);g={...g,day:cursor};g=edit(g,g.teamId,(a,p)=>{const income=game.office?0:a.baseRevenue*days/365,other=income*.2;p.revenue+=income;p.other+=other;p.wages+=annual*days/365;p.amortisation+=a.assets.reduce((n,x)=>n+x.cost/Math.max(1,elapsed(x.start,x.end))*elapsed(cursor>x.start?cursor:x.start,end<x.end?end:x.end),0);a.lastDay=end;credited+=income-other;});cursor=end;}
 return {...g,day:to,balance:game.career?.sandbox?game.balance:game.balance+credited};
}
export function bookValue(g:Game,player:string,club=g.teamId){const asset=financialAccount(g,club).assets.find(a=>a.player===player);return asset?asset.cost*Math.min(1,elapsed(g.day,asset.end)/Math.max(1,elapsed(asset.start,asset.end))):0;}
export function registerAsset(g:Game,p:Player,fee:number,agent:number,signing:number,years:number,loanMonths=0,club=g.teamId){return edit(g,club,(a)=>{const end=new Date(g.day+'T12:00:00Z');end.setUTCMonth(end.getUTCMonth()+(loanMonths||Math.min(5,Math.max(1,years))*12));a.assets=a.assets.filter(x=>x.player!==p.id);a.assets.push({player:p.id,cost:fee+agent+signing,start:g.day,end:end.toISOString().slice(0,10)});});}
export function recordDisposal(g:Game,p:Player,proceeds:number,club=g.teamId){const profit=proceeds-bookValue(g,p.id,club);return edit(g,club,(a,year)=>{year.disposals+=profit;a.assets=a.assets.filter(x=>x.player!==p.id);});}
export function fairplayReport(g:Game,club=g.teamId,extra={wage:0,cost:0,years:1,agents:0}){
 const a=financialAccount(g,club),year=Number(g.day.slice(0,4)),periods=a.periods.filter(p=>p.year>=year-2),current=periods.find(p=>p.year===year)||zero(year),annualWages=yearlyWages(g,club)+extra.wage*52;
 const amortisation=a.assets.filter(x=>x.end>g.day).reduce((n,x)=>n+x.cost*365/Math.max(365/12,elapsed(x.start,x.end)),0)+extra.cost/Math.max(1/12,Math.min(5,extra.years));
 const disposalAverage=periods.reduce((n,p)=>n+p.disposals,0)/3;
 const revenue=Math.max(a.baseRevenue,current.revenue),denominator=Math.max(1,revenue+disposalAverage),cost=annualWages+amortisation+current.agents+extra.agents,ratio=cost/denominator;
 const contribution=periods.reduce((n,p)=>n+p.contributions,0),allowedLoss=5000000+Math.min(55000000,contribution);
 const footballEarnings=periods.reduce((n,p)=>n+p.revenue+p.disposals-p.wages-p.amortisation-p.agents-p.other,0),loss=Math.max(0,-footballEarnings),overdue=(g.finance?.payments||[]).filter(p=>p.club===club&&!p.paid&&p.due<g.day).reduce((n,p)=>n+p.amount,0);
 const debt=licensingDebt(g,club),{conf,policy}=debt,european=conf==='EUFC',cups=Object.values(g.world?.competitions||{}).filter(c=>c.id.startsWith(conf.toLowerCase()+'.')&&c.category!=='national'&&c.teams.includes(club)&&c.season>=g.year-1&&!c.complete);
 const monitored=conf!=='UNASSIGNED'&&cups.length>0,leaguePhase=cups.some(c=>!c.id.includes('qual'));
 const prior=a.periods.find(p=>p.year===year-1),costExempt=annualWages<30000000&&(!prior||prior.wages<30000000),stabilityExempt=annualWages<5000000&&(!prior||prior.wages<5000000);
 const violations:string[]=[];if(european&&!costExempt&&ratio>.7)violations.push(`선수단 비용 비율 ${(ratio*100).toFixed(1)}% · 70% 초과`);if(european&&!stabilityExempt&&loss>allowedLoss)violations.push(`3년 손실 허용액 ${money(allowedLoss)} 초과 ${money(loss-allowedLoss)}`);if(debt.assessable>0)violations.push(`연체 지급금 ${money(debt.assessable)}`);
 const blocked=monitored&&(debt.assessable>0||european&&(!stabilityExempt&&loss>allowedLoss||leaguePhase&&!costExempt&&ratio>.7));
 const otherCosts=Math.max(current.other,revenue*.2),forecast=Array.from({length:policy.budgetYears},(_,i)=>({year:year+i,revenue,wages:annualWages,other:otherCosts,net:revenue-annualWages-otherCosts}));
 return {a,year,periods,annualWages,amortisation,revenue,disposalAverage,cost,ratio,allowedLoss,loss,overdue,contribution,european,monitored,leaguePhase,costExempt,stabilityExempt,violations,blocked,sandbox:!!g.career?.sandbox&&club===g.teamId,conf,policy,debt,forecast};
}
export function checkFinancialSigning(g:Game,p:Player,wage:number,cost:number,years:number,agents=0,club=g.teamId){if(g.career?.sandbox&&club===g.teamId)return;const before=fairplayReport(g,club),after=fairplayReport(g,club,{wage:wage-(p.teamId===club?p.wage:0),cost,years,agents});if(after.blocked&&(after.ratio>before.ratio||cost>0||after.overdue>0))throw Error('재정 규정: '+after.violations.join(' / ')+'. 매각·주급 조정·채무 정산 후 제안하세요.');}
