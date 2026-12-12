import type {State,NativeClub} from './empire-game';
import {enterpriseValue,linkedOwnership} from './enterprise';
import {holdingValue,distributionRate} from './empire-sandbox';

import {footballAssetShare} from './football-rules';
import {supportValue} from './parent-support';
export const FINANCE_RULES={liquidityWeeks:4,insolvencyWeeks:8,lossWeeks:12,distressDebtRatio:.85,loanStep:20e6,maxCredit:500e6};
// Staged insolvency. A group no longer ends the moment a limit is reached; it moves through the stages a real company
// does, and the first three can be recovered from:
//  1 covenant breach  -> 2 creditor workout -> 3 court rehabilitation -> liquidation (game over)
export const STAGE_RULES={
 covenant:{liquidityWeeks:2,insolvencyWeeks:4,lossWeeks:8,lossDebtRatio:.65,debtRatio:.8,deadline:12,cureWeeks:4,cureDebtRatio:.75},
 workout:{repayShare:.25,repayWeeks:12,deadline:26,cureWeeks:4,cureDebtRatio:.75,liquidityFail:8,insolvencyFail:16},
 rehab:{swapShare:.3,saleDiscount:.7,saleDebtShare:.25,planWeeks:52,checkpoint:13,maxMisses:1,liquidityFail:4,insolvencyFail:8,minorityPayout:.3,exitDebtRatio:.5},
 sale:{voluntary:.9},
};
export type Stage=0|1|2|3;
export type Distress={stage:1|2|3;since:number;deadline:number;cure:number;entryDebt:number;cause?:string;repayTarget?:number;repaid?:number;repayDue?:number;misses?:number;passes?:number;nextCheck?:number;liq?:number;ins?:number;sold?:string[];swap?:number};
export type Finance={version:1;liquidityWeeks:number;insolvencyWeeks:number;lossWeeks:number;lastInterest:number;distress?:Distress;ownerShare?:number;stageLog?:{week:number;stage:number;event:'enter'|'graduate'|'liquidate'}[];gameOver?:{week:number;reason:string;assets:number;liabilities:number;equity:number}};
type Book=(label:string,amount:number)=>void;
export function ensureFinance(s:State):Finance{return s.finance??={version:1,liquidityWeeks:0,insolvencyWeeks:0,lossWeeks:0,lastInterest:0};}
export const distressStage=(s:State):Stage=>s.sandbox?0:(s.finance?.distress?.stage??0);
export const ownerShare=(s:State)=>{const n=s.finance?.ownerShare;return typeof n==='number'&&n>0&&n<=1?n:1;};
export const couponEscrow=(s:State)=>(s.coupons?.list||[]).reduce((n,c)=>n+(c.status==='pending'&&Number.isFinite(c.amount)?c.amount:0),0);
export function financeSnapshot(s:State){
 const native=s.clubs.filter(c=>!linkedOwnership(s,c)),investments=enterpriseValue(s)+native.reduce((n,c)=>n+holdingValue(c),0)+supportValue(s);
 const clubCash=native.reduce((n,c)=>n+Math.max(0,c.treasury??0)*footballAssetShare(c),0);
 const clubShortfall=native.reduce((n,c)=>n+Math.max(0,-(c.treasury??0))*(c.acquisition?.kind==='management'?0:c.acquisition?.kind==='foundation'?1:distributionRate(c)),0);
 // The sandbox never takes committed amounts out of cash (its cash does not move), so they are not added to its assets either.
 const escrow=s.sandbox?0:couponEscrow(s),pending=s.pending.reduce((n,p)=>n+p.cost,0)+escrow,assets=Math.max(0,s.cash)+investments+clubCash+pending;
 const liabilities=s.debt+Math.max(0,-s.cash)+clubShortfall,equity=assets-liabilities,debtRatio=assets>0?liabilities/assets:liabilities>0?1:0;
 const stage=distressStage(s),creditLimit=equity<=0?0:Math.floor(Math.min(FINANCE_RULES.maxCredit,20e6+equity*.5)/1e6)*1e6;
 const remainingCredit=Math.max(0,creditLimit-s.debt),loanAmount=stage?0:Math.min(FINANCE_RULES.loanStep,remainingCredit);
 // Creditors freeze the rate while they run the workout or the court runs the plan.
 const weeklyRate=stage>=2?.0015:.0015+(debtRatio>=.65?.0015:debtRatio>=.45?.00075:0)+((s.finance?.lossWeeks??0)>=4?.0005:0);
 return {assets,liabilities,equity,investments,clubCash,clubShortfall,pending,escrow,debtRatio,creditLimit,remainingCredit,loanAmount,weeklyRate,interest:Math.round(s.debt*weeklyRate),liquidity:s.cash-clubShortfall,stage};
}
export function assertOperating(s:State){
 if(!s.sandbox&&s.finance?.gameOver)throw Error('파산으로 게임이 종료되었습니다. 새 게임을 시작하세요.');
 if(!s.sandbox&&s.governance?.dismissed)throw Error('주주총회에서 해임되었습니다. 다른 회사의 CEO 제안을 수락하거나 새 게임을 시작하세요.');
}
export function reconcileFinance(s:State){const f=ensureFinance(s);if(f.gameOver)return;const b=financeSnapshot(s);if(b.liquidity>=0)f.liquidityWeeks=0;if(b.equity>=0)f.insolvencyWeeks=0;}
// What a stage forbids. Stage 1: new borrowing, acquisitions and new investments, support to affiliates. Stage 2 and 3: every discretionary spend as well.
export function stageBlocks(s:State,a:{type:string;command?:string;side?:string}):string{
 const stage=distressStage(s);if(!stage)return '';
 const name=['','재무 약정 위반','채권단 관리(워크아웃)','회생 절차'][stage];
 // Cancelling a commitment or releasing one in 'check needed' returns money to the group and stays allowed.
 const grow=a.type==='loan'||a.type==='acquire'||a.type==='coupon'&&a.command!=='cancel'&&a.command!=='release'||a.type==='enterprise'&&(a.command==='project'||(a.command==='stock'||a.command==='trade')&&a.side==='buy');
 if(grow)return name+' 중에는 신규 차입·인수·신규 투자·계열 지원을 할 수 없습니다.';
 const spend=a.type==='upgrade'||a.type==='brandPromotion'||a.type==='rebrand'||a.type==='investorRelations'||a.type==='enterprise'&&['research','alliance','campaign','pr','respond'].includes(a.command||'');
 if(stage>=2&&spend)return name+' 중에는 채권단 지출 통제로 재량 지출(시설·홍보·연구·제휴·마케팅)을 할 수 없습니다.';
 return '';
}
export function guardAction(s:State,a:unknown){if(!a||typeof a!=='object')return;const why=stageBlocks(s,a as {type:string});if(why)throw Error(why);}
// What a native club would fetch if sold: its holding value and the group's share of its cash, less its shortfall.
export function clubSaleValue(c:NativeClub,discount:number){
 const short=Math.max(0,-(c.treasury??0))*(c.acquisition?.kind==='management'?0:c.acquisition?.kind==='foundation'?1:distributionRate(c));
 return Math.max(0,Math.round(holdingValue(c)*discount+Math.max(0,c.treasury??0)*footballAssetShare(c)-short));
}
export const sellableClubs=(s:State)=>s.clubs.filter(c=>!linkedOwnership(s,c)&&!c.expired&&clubSaleValue(c,1)>0);
export function divestClub(s:State,c:NativeClub,discount:number,book:Book,label:string){
 const price=clubSaleValue(c,discount);s.clubs=s.clubs.filter(x=>x.id!==c.id);book(c.name+' '+label,price);return price;
}
const fallbackBook=(s:State):Book=>(label,amount)=>{if(!s.sandbox)s.cash=Math.round(s.cash+amount);s.ledger.unshift({week:s.week,label,amount:Math.round(amount)});s.ledger=s.ledger.slice(0,300);};
const log=(s:State,stage:number,event:'enter'|'graduate'|'liquidate')=>{const f=s.finance!;(f.stageLog??=[]).unshift({week:s.week,stage,event});f.stageLog=f.stageLog.slice(0,30);};
const say=(s:State,text:string)=>s.reports.unshift({week:s.week,text});
type Snap=ReturnType<typeof financeSnapshot>;
function covenantBreach(s:State,f:Finance,b:Snap){const R=STAGE_RULES.covenant;
 return f.liquidityWeeks>=R.liquidityWeeks?'지급불능 2주':f.insolvencyWeeks>=R.insolvencyWeeks?'자본잠식 4주':f.lossWeeks>=R.lossWeeks&&b.debtRatio>=R.lossDebtRatio&&b.liabilities>0?'8주 연속 적자·부채 비중 65% 이상':b.debtRatio>=R.debtRatio&&s.debt>0?'부채 비중 80% 이상':'';}
function workoutTrigger(f:Finance,b:Snap){const R=FINANCE_RULES;
 return f.liquidityWeeks>=R.liquidityWeeks?'지급불능 4주':f.insolvencyWeeks>=R.insolvencyWeeks?'자본잠식 8주':f.lossWeeks>=R.lossWeeks&&b.debtRatio>=R.distressDebtRatio&&b.liabilities>0?'12주 연속 적자·부채 비중 85% 이상':'';}
const healthy=(f:Finance,b:Snap,ratio:number)=>b.liquidity>=0&&b.equity>=0&&b.debtRatio<ratio&&!(f.lossWeeks>=STAGE_RULES.covenant.lossWeeks&&b.debtRatio>=STAGE_RULES.covenant.lossDebtRatio);
function graduate(s:State,text:string){const f=s.finance!;log(s,f.distress!.stage,'graduate');delete f.distress;say(s,text);}
function liquidate(s:State,why:string){const f=s.finance!,b=financeSnapshot(s),reason='청산 — '+why;log(s,4,'liquidate');
 f.gameOver={week:s.week,reason,assets:b.assets,liabilities:b.liabilities,equity:b.equity};say(s,'파산 · 게임 오버 — '+reason);}
function enterCovenant(s:State,cause:string){const f=s.finance!,R=STAGE_RULES.covenant;
 f.distress={stage:1,since:s.week,deadline:s.week+R.deadline,cure:0,entryDebt:s.debt,cause};log(s,1,'enter');
 say(s,`재무 약정 위반 · ${cause}. 신규 차입·인수·신규 투자·계열 지원이 정지됩니다. W${f.distress.deadline}까지 4주 연속 정상 지표를 회복하지 못하면 채권단 관리로 넘어갑니다.`);}
function enterWorkout(s:State,cause:string){const f=s.finance!,R=STAGE_RULES.workout,target=Math.round(s.debt*R.repayShare);
 f.distress={stage:2,since:s.week,deadline:s.week+R.deadline,cure:0,entryDebt:s.debt,cause,repayTarget:target,repaid:0,repayDue:s.week+R.repayWeeks};log(s,2,'enter');
 say(s,`채권단 관리(워크아웃) 개시 · ${cause}. 재량 지출이 통제되고 금리가 동결됩니다. W${f.distress.repayDue}까지 자산 매각 등으로 ${usd(target)} 상환, W${f.distress.deadline}까지 지표 회복 시 졸업합니다.`);}
const usd=(n:number)=>'$'+(Math.abs(n)>=1e9?(n/1e9).toFixed(2)+'B':Math.abs(n)>=1e6?(n/1e6).toFixed(2)+'M':Math.abs(n)>=1000?(n/1000).toFixed(0)+'K':n.toFixed(0));
// Court rehabilitation: debt for equity, a forced sale of part of the clubs, bridge financing for what is still short, then a 52-week plan.
function enterRehab(s:State,cause:string,book:Book){const f=s.finance!,R=STAGE_RULES.rehab;
 const swap=Math.round(s.debt*R.swapShare);s.debt-=swap;const before=ownerShare(s);f.ownerShare=before*(1-R.swapShare);
 const pool=sellableClubs(s).sort((a,b)=>clubSaleValue(b,1)-clubSaleValue(a,1)),limit=pool.length>=2?Math.max(1,Math.floor(pool.length/2)):0,sold:string[]=[];let proceeds=0;
 const need=()=>Math.max(s.debt*R.saleDebtShare,-financeSnapshot(s).liquidity);const goal=need();
 for(const c of pool){if(sold.length>=limit||proceeds>=goal)break;proceeds+=divestClub(s,c,R.saleDiscount,book,'회생 계획 강제 매각');sold.push(c.name);}
 let b=financeSnapshot(s);const repay=Math.min(s.debt,Math.max(0,Math.min(proceeds,b.liquidity)));
 if(repay>0){book('회생 계획 채무 변제',-repay);s.debt-=repay;}
 b=financeSnapshot(s);if(b.liquidity<0){const dip=Math.ceil(-b.liquidity/1e6)*1e6;s.debt+=dip;book('회생 절차 신규 운영자금(DIP) 조달',dip);}
 f.liquidityWeeks=0;f.distress={stage:3,since:s.week,deadline:s.week+R.planWeeks,cure:0,entryDebt:s.debt,cause,misses:0,passes:0,nextCheck:s.week+R.checkpoint,liq:0,ins:0,sold,swap};log(s,3,'enter');
 say(s,`회생 절차 개시 · ${cause}. 부채 ${usd(swap)} 출자전환으로 지배 지분 ${(before*100).toFixed(0)}% → ${(f.ownerShare*100).toFixed(0)}%, 강제 매각 ${sold.length}개 구단(${sold.join(', ')||'없음'}) ${usd(proceeds)}. 52주 경영 계획을 이행하세요.`);}
export function settleSolvency(s:State,profit:number,bookWith?:Book){
 const f=ensureFinance(s);if(s.sandbox){f.liquidityWeeks=0;f.insolvencyWeeks=0;f.lossWeeks=0;delete f.distress;return;}
 const book=bookWith??fallbackBook(s);
 // Shareholders who came in through the debt swap take their part of a profitable week.
 if(ownerShare(s)<1&&profit>0){const pay=Math.round(profit*(1-ownerShare(s))*STAGE_RULES.rehab.minorityPayout);if(pay>0){book('소수주주 배당',-pay);profit-=pay;const h=s.history.at(-1);if(h&&h.week===s.week){h.profit-=pay;h.cash=s.cash;}}}
 let b=financeSnapshot(s);f.liquidityWeeks=b.liquidity<0?f.liquidityWeeks+1:0;f.insolvencyWeeks=b.equity<0?f.insolvencyWeeks+1:0;f.lossWeeks=profit<0?f.lossWeeks+1:0;
 const d=f.distress;
 if(!d){const cause=covenantBreach(s,f,b);if(cause)enterCovenant(s,cause);
  else if(f.liquidityWeeks||f.insolvencyWeeks||f.lossWeeks>=4)say(s,`재무 경고 · 지급불능 ${f.liquidityWeeks}/2주 · 자본잠식 ${f.insolvencyWeeks}/4주 · 연속 적자 ${f.lossWeeks}주. 기준에 닿으면 재무 약정 위반 단계가 시작됩니다. 구단 수익 회수·자산 매각·지출 축소로 개선하세요.`);
  return;}
 if(d.stage===1){const R=STAGE_RULES.covenant;d.cure=healthy(f,b,R.cureDebtRatio)?d.cure+1:0;
  if(d.cure>=R.cureWeeks)return graduate(s,'재무 약정 위반 해소 · 4주 연속 정상 지표를 회복했습니다. 제한이 풀렸습니다.');
  const worse=workoutTrigger(f,b);if(worse)return enterWorkout(s,worse);if(s.week>=d.deadline)return enterWorkout(s,'약정 위반 12주 미해소');
  return;}
 if(d.stage===2){const R=STAGE_RULES.workout;d.repaid=Math.max(d.repaid||0,d.entryDebt-s.debt);d.cure=healthy(f,b,R.cureDebtRatio)?d.cure+1:0;const met=(d.repaid||0)>=(d.repayTarget||0);
  if(met&&d.cure>=R.cureWeeks)return graduate(s,'워크아웃 졸업 · 상환 요구를 이행하고 4주 연속 정상 지표를 회복했습니다.');
  const fail=f.liquidityWeeks>=R.liquidityFail?'지급불능 8주':f.insolvencyWeeks>=R.insolvencyFail?'자본잠식 16주':!met&&s.week>=(d.repayDue||0)?'채권단 상환 요구 미이행':s.week>=d.deadline?'워크아웃 26주 내 미회복':'';
  if(fail)enterRehab(s,fail,book);
  return;}
 const R=STAGE_RULES.rehab;d.liq=b.liquidity<0?(d.liq||0)+1:0;d.ins=b.equity<0?(d.ins||0)+1:0;
 if((d.liq||0)>=R.liquidityFail)return liquidate(s,'회생 절차 중 지급불능 4주 지속: 법원이 회생 계획을 폐지했습니다.');
 if((d.ins||0)>=R.insolvencyFail)return liquidate(s,'회생 절차 중 자본잠식 8주 지속: 법원이 회생 계획을 폐지했습니다.');
 if(s.week>=(d.nextCheck||0)){const quarter=s.history.slice(-R.checkpoint).reduce((n,h)=>n+h.profit,0),pass=quarter>=0&&b.liquidity>=0;
  if(pass)d.passes=(d.passes||0)+1;else{d.misses=(d.misses||0)+1;d.passes=0;}d.nextCheck=s.week+R.checkpoint;
  say(s,`회생 계획 분기 점검 · 13주 손익 ${usd(quarter)} · ${pass?'이행':'미이행'} (미이행 ${d.misses||0}/${R.maxMisses+1}회)`);
  if((d.misses||0)>R.maxMisses)return liquidate(s,'회생 계획 분기 점검 2회 미이행: 법원이 회생 계획을 폐지했습니다.');
  b=financeSnapshot(s);
  if((d.passes||0)>=2&&b.equity>=0&&b.liquidity>=0&&b.debtRatio<R.exitDebtRatio)return graduate(s,'회생 절차 조기 종결 · 2분기 연속 계획을 이행하고 부채 비중을 50% 아래로 낮췄습니다.');
  if(s.week>=d.deadline){if(b.equity>=0&&b.liquidity>=0)return graduate(s,'회생 절차 종결 · 52주 경영 계획을 이행했습니다.');return liquidate(s,'52주 회생 계획 종료 시 지급능력·자기자본 미회복.');}
 }
}
