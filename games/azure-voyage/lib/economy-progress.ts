import {z} from 'zod';
import type {Game} from './game.ts';
import {investmentLevel,investmentThresholds} from './investment-rules.ts';
import {hullById,legacyHull} from './ships.ts';
import {weekNumber} from './weekly-reset.ts';

const money=z.number().int().nonnegative().max(9e12);
export const refitKinds=['balanced','merchant','survey','escort'] as const;
export const refitRules={balanced:{name:'표준형',cargo:1,speed:1,power:1,description:'기본 성능'},merchant:{name:'교역형',cargo:1.15,speed:.95,power:1,description:'적재 +15% · 항해 속도 -5%'},survey:{name:'탐사형',cargo:.9,speed:1.1,power:1,description:'항해 속도 +10% · 적재 -10%'},escort:{name:'호위형',cargo:.9,speed:1,power:1.08,description:'함대 전투력 +8% · 적재 -10%'}} as const;
export const economyProgressFields={
 economyBalanceVersion:z.literal(1).default(1),scrapCreditDucats:money.default(0),shipCosts:z.record(money).default({}),
 investmentPeaks:z.record(money).default({}),investmentPaidPeaks:z.record(money).default({}),
 investmentOperations:z.record(z.object({level:z.number().int().min(1).max(5),until:z.number().nonnegative(),paid:money})).default({}),
 fleetRefits:z.record(z.enum(refitKinds)).default({}),fleetRefitBasis:z.record(money).default({}),
 patronage:z.object({total:money.default(0),projects:z.record(z.number().int().min(0).max(5)).default({}),weekly:z.record(z.number().int()).default({}),activeTitle:z.string().max(60).default(''),history:z.array(z.object({at:z.number().nonnegative(),label:z.string().max(100),amount:money})).max(30).default([])}).default({}),
 economyHistory:z.array(z.object({day:z.number().int(),activity:z.string().max(40),received:money,spent:money,count:z.number().int().nonnegative()})).max(300).default([]),
};
export function migrateEconomyProgress(v:Record<string,any>){
 if(v.economyBalanceVersion===1)return;
 v.scrapCreditDucats=(v.scrapCreditDucats||0)+(v.scrapCredits||0)*170;v.scrapCredits=0;
 v.shipCosts??={};for(const id of [...(v.legacyRetired?[]:['legacy']),...(v.ownedHulls??[])])v.shipCosts[id]??=(id==='legacy'?legacyHull(v.level||1):hullById(id))?.price??0;
 v.investmentPeaks={...v.invested,...v.investmentPeaks};v.investmentPaidPeaks??={};
 for(const [id,balance] of Object.entries(v.invested??{}))v.investmentPaidPeaks[id]??=Math.max(0,Number(balance)-(v.royalInvestmentCredits?.[id]||0));
 for(const rows of Object.values(v.warehouseLots??{}) as any[][])for(const lot of rows)lot.location??=v.port??0;
 v.economyBalanceVersion=1;
}
export function rememberInvestment(s:Game,id:number){
 s.investmentPeaks[id]=Math.max(s.investmentPeaks[id]||0,s.invested[id]||0);
 s.investmentPaidPeaks[id]=Math.max(s.investmentPaidPeaks[id]||0,Math.max(0,(s.invested[id]||0)-(s.royalInvestmentCredits[id]||0)));
}
export const unlockedInvestmentLevel=(s:Pick<Game,'invested'>&Partial<Pick<Game,'investmentPeaks'>>,id:number)=>investmentLevel(Math.max(s.invested[id]||0,s.investmentPeaks?.[id]||0));
export function operatingInvestment(s:Game,id:number,now=Date.now(),paidOnly=false){
 const current=Math.max(0,(s.invested[id]||0)-(paidOnly?(s.royalInvestmentCredits[id]||0):0)),pass=s.investmentOperations[id];
 const covered=pass&&pass.until>now?Math.min(investmentThresholds[pass.level],paidOnly?s.investmentPaidPeaks[id]||0:s.investmentPeaks[id]||0):0;
 return Math.max(current,covered);
}
/** Smooth between the existing tier discounts; no Monday tier cliff. */
export function operatingInvestmentScale(amount:number){
 const level=investmentLevel(amount);if(level>=5)return 1;
 return (level+(amount-investmentThresholds[level])/(investmentThresholds[level+1]-investmentThresholds[level]))/5;
}
export function investmentSupportQuote(s:Game,id:number,now=Date.now()){
 const level=unlockedInvestmentLevel(s,id),cost=level?Math.ceil(investmentThresholds[level]*.01):0;
 const old=s.investmentOperations[id],active=!!old&&old.until>now;
 return {level,cost,until:now+7*86400000,blocked:active&&old!.level>=level,active};
}
export function maintainInvestment(s:Game,id:number,now:number){
 const q=investmentSupportQuote(s,id,now);if(!q.level)throw Error('먼저 현지 투자 1단계를 달성하세요.');if(q.blocked)throw Error('현재 단계의 운영 지원이 아직 유효합니다. 만료 후 다시 선택하세요.');
 if(s.gold<q.cost)throw Error('운영 지원비가 부족합니다.');s.gold-=q.cost;s.investmentOperations[id]={level:q.level,until:q.until,paid:q.cost};return q;
}
export function fleetRefitValue(s:Game,fleetId:string,ships?:string[]){return (ships??s.fleets.find(f=>f.id===fleetId)?.ships??[]).reduce((n,id)=>n+(id==='legacy'?legacyHull(s.level):hullById(id))!.price,0);}
export function refitOf(s:Game,id=s.activeFleet,ships?:string[]){const rule=refitRules[s.fleetRefits[id]??'balanced'],factor=Math.min(1,(s.fleetRefitBasis[id]||0)/Math.max(1,fleetRefitValue(s,id,ships)));return {...rule,factor,cargo:1+(rule.cargo-1)*factor,speed:1+(rule.speed-1)*factor,power:1+(rule.power-1)*factor};}
export function refitQuote(s:Game,fleetId:string,kind?:string){const value=fleetRefitValue(s,fleetId);if(kind==='balanced'&&(s.fleetRefits[fleetId]??'balanced')==='balanced')return 0;return kind===(s.fleetRefits[fleetId]??'balanced')?Math.ceil(Math.max(0,value-(s.fleetRefitBasis[fleetId]||0))*.02):Math.max(25_000,Math.ceil(value*.02));}
export const patronProjects=[{id:'library',name:'항구 도서관',title:'바다의 기록 보존자'},{id:'rescue',name:'해상 구조 기금',title:'항로의 수호 후원자'},{id:'artisans',name:'조선 장인 회관',title:'명선의 후원자'}] as const;
export const patronCosts=[100_000,1_000_000,10_000_000,30_000_000,100_000_000];
export function patronAction(s:Game,index:number,weekly:boolean,now:number){
 const project=patronProjects[index];if(!project)throw Error('후원 사업을 선택하세요.');
 const key=String(s.port)+':'+project.id,level=s.patronage.projects[key]||0;
 if(weekly&&level<1)throw Error('첫 후원을 완료한 사업에 주간 후원을 할 수 있습니다.');
 if(weekly&&s.patronage.weekly[key]===weekNumber(now))throw Error('이번 주 후원을 이미 마쳤습니다.');
 if(!weekly&&level>=5)throw Error('이 사업의 모든 기념 단계를 달성했습니다.');
 const cost=weekly?patronCosts[Math.min(2,Math.max(0,level-1))]:patronCosts[level];if(s.gold<cost)throw Error('후원금이 부족합니다.');
 s.gold-=cost;s.patronage.total=Math.min(9e12,s.patronage.total+cost);
 if(weekly)s.patronage.weekly[key]=weekNumber(now);else s.patronage.projects[key]=level+1;
 s.patronage.activeTitle=`${project.title} ${weekly?level:level+1}`;
 s.patronage.history=[{at:now,label:`${project.name} · ${weekly?'주간 후원':`${level+1}단계 기념사업`}`,amount:cost},...s.patronage.history].slice(0,30);
 return `${project.name} 후원 ${cost.toLocaleString()} D · 칭호와 항해 일지에 영구 기록됩니다.`;
}
const categories:Record<string,string>={trade:'교역',sellCargo:'교역',negotiate:'교역',dispatch:'파견',redispatch:'파견',claimDispatch:'파견',expediteDispatch:'파견',cancelDispatch:'파견',insure:'보험',endorseInsurance:'보험',build:'선박',launch:'선박',sellShip:'선박',scrapShip:'선박',expedite:'선박',invest:'투자',maintainInvestment:'투자',royalRemoteInvest:'투자',dividend:'배당',warehouse:'운송',supply:'보급·정비',rest:'보급·정비',repair:'보급·정비',repairShip:'보급·정비',repairFleet:'보급·정비',refillCrew:'보급·정비',patronage:'후원',refitFleet:'개장'};
export function recordEconomyChange(s:Game,before:Pick<Game,'gold'|'bank'>,action:string,now:number){
 if(s.sandbox||['restore','reset','backupCreate'].includes(action))return;
 const day=Math.floor((now+9*3600000)/86400000);s.economyHistory=s.economyHistory.filter(x=>x.day>=day-27);
 const delta=s.gold+s.bank-before.gold-before.bank;if(!delta)return;
 const activity=categories[action]??(action==='clock'?'항해·자동 정산':action==='combat'||action==='raidFinish'||action==='attackPort'?'전투':'기타');
 let row=s.economyHistory.find(x=>x.day===day&&x.activity===activity);if(!row){row={day,activity,received:0,spent:0,count:0};s.economyHistory.push(row);}
 row.received=Math.min(9e12,row.received+Math.max(0,delta));row.spent=Math.min(9e12,row.spent+Math.max(0,-delta));row.count++;
 s.economyHistory=s.economyHistory.slice(-300);
}
