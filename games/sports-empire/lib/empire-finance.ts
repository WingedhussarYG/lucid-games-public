import type {State} from './empire-game';
import {enterpriseValue,linkedOwnership} from './enterprise';
import {holdingValue,distributionRate} from './empire-sandbox';

import {footballAssetShare} from './football-rules';
import {supportValue} from './parent-support';
export const FINANCE_RULES={liquidityWeeks:4,insolvencyWeeks:8,lossWeeks:12,distressDebtRatio:.85,loanStep:20e6,maxCredit:500e6};
export type Finance={version:1;liquidityWeeks:number;insolvencyWeeks:number;lossWeeks:number;lastInterest:number;gameOver?:{week:number;reason:string;assets:number;liabilities:number;equity:number}};
export function ensureFinance(s:State):Finance{return s.finance??={version:1,liquidityWeeks:0,insolvencyWeeks:0,lossWeeks:0,lastInterest:0};}
export function financeSnapshot(s:State){
 const native=s.clubs.filter(c=>!linkedOwnership(s,c)),investments=enterpriseValue(s)+native.reduce((n,c)=>n+holdingValue(c),0)+supportValue(s);
 const clubCash=native.reduce((n,c)=>n+Math.max(0,c.treasury??0)*footballAssetShare(c),0);
 const clubShortfall=native.reduce((n,c)=>n+Math.max(0,-(c.treasury??0))*(c.acquisition?.kind==='management'?0:c.acquisition?.kind==='foundation'?1:distributionRate(c)),0);
 const pending=s.pending.reduce((n,p)=>n+p.cost,0),assets=Math.max(0,s.cash)+investments+clubCash+pending;
 const liabilities=s.debt+Math.max(0,-s.cash)+clubShortfall,equity=assets-liabilities,debtRatio=assets>0?liabilities/assets:liabilities>0?1:0;
 const creditLimit=equity<=0?0:Math.floor(Math.min(FINANCE_RULES.maxCredit,20e6+equity*.5)/1e6)*1e6;
 const remainingCredit=Math.max(0,creditLimit-s.debt),loanAmount=Math.min(FINANCE_RULES.loanStep,remainingCredit);
 const weeklyRate=.0015+(debtRatio>=.65?.0015:debtRatio>=.45?.00075:0)+((s.finance?.lossWeeks??0)>=4?.0005:0);
 return {assets,liabilities,equity,investments,clubCash,clubShortfall,pending,debtRatio,creditLimit,remainingCredit,loanAmount,weeklyRate,interest:Math.round(s.debt*weeklyRate),liquidity:s.cash-clubShortfall};
}
export function assertOperating(s:State){if(!s.sandbox&&s.finance?.gameOver)throw Error('파산으로 게임이 종료되었습니다. 새 게임을 시작하세요.');}
export function reconcileFinance(s:State){const f=ensureFinance(s);if(f.gameOver)return;const b=financeSnapshot(s);if(b.liquidity>=0)f.liquidityWeeks=0;if(b.equity>=0)f.insolvencyWeeks=0;}
export function settleSolvency(s:State,profit:number){
 const f=ensureFinance(s);if(s.sandbox){f.liquidityWeeks=0;f.insolvencyWeeks=0;f.lossWeeks=0;return;}
 const b=financeSnapshot(s);f.liquidityWeeks=b.liquidity<0?f.liquidityWeeks+1:0;f.insolvencyWeeks=b.equity<0?f.insolvencyWeeks+1:0;f.lossWeeks=profit<0?f.lossWeeks+1:0;
 const reason=f.liquidityWeeks>=FINANCE_RULES.liquidityWeeks?'지급불능 4주 지속: 본사 현금으로 구단을 포함한 부족 자금을 충당하지 못했습니다.':f.insolvencyWeeks>=FINANCE_RULES.insolvencyWeeks?'자본잠식 8주 지속: 총부채가 평가 자산을 초과했습니다.':f.lossWeeks>=FINANCE_RULES.lossWeeks&&b.debtRatio>=FINANCE_RULES.distressDebtRatio&&b.liabilities>0?'12주 연속 적자·부채 비중 85% 이상: 채권단이 추가 운영을 중단했습니다.':'';
 if(reason){f.gameOver={week:s.week,reason,assets:b.assets,liabilities:b.liabilities,equity:b.equity};s.reports.unshift({week:s.week,text:'파산 · 게임 오버 — '+reason});}
 else if(f.liquidityWeeks||f.insolvencyWeeks||f.lossWeeks>=4)s.reports.unshift({week:s.week,text:`재무 경고 · 지급불능 ${f.liquidityWeeks}/4주 · 자본잠식 ${f.insolvencyWeeks}/8주 · 연속 적자 ${f.lossWeeks}주. 구단 수익 회수·자산 매각·대출·지출 축소로 개선하세요.`});
}
