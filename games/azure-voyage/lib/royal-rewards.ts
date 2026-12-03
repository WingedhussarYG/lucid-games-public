import {z} from 'zod';
import type {Game} from './game.ts';
import {weekNumber} from './weekly-reset.ts';
import {rankThresholds} from './court-data.ts';

export const ROYAL_DAY=86400000;
export const rewardKinds=['investment','remote','privateer','tariff','guarantee'] as const;
export type RewardKind=typeof rewardKinds[number];
export const royalRewardRules={
 investment:{name:'왕실 공동 투자 어음',days:14,cap:2,description:'본인 투자금에 1:1 지원 · 최대 1,000만 D · 주 1회 · 지원금은 배당·평판·칙령 실적 제외'},
 remote:{name:'원격 투자권',days:14,cap:3,description:'2시간 · 본인 자금 3,000만 D까지 · 대행 수수료 0.5% · 종료 후 12시간 대기'},
 privateer:{name:'사략 허가장',days:7,cap:2,description:'30분 · 평판 보호 3회 또는 전투 지원 10회 선택 · 종료 후 24시간 대기'},
 tariff:{name:'교역 관세 면제 칙령',days:7,cap:2,description:'30분 · 실제 교역 관세 최대 300만 D 절감 · 종료 후 24시간 대기'},
 guarantee:{name:'국왕 보증 칙령',days:28,cap:1,description:'공관 처리비 100만 D · 적대 국가 1곳 중립 복구 · 선단 14일 / 같은 국가 28일 대기'},
} as const;
const time=z.number().nonnegative(),count=z.number().int().nonnegative();
const activeBudget=z.object({until:time,remaining:count});
export const royalRewardFields={
 royalInvestmentCredits:z.record(count).default({}),
 royalRewards:z.object({
  originWeek:z.number().int().default(-1),week:z.number().int().default(-1),completedWeek:z.number().int().default(-1),completedNation:z.string().default(''),
  issued:z.record(count).default({}),claimedWeeks:count.default(0),countedWeek:z.number().int().default(-1),voucherWeek:z.number().int().default(-1),
  inventory:z.array(z.object({id:z.string(),kind:z.enum(rewardKinds),issuedAt:time,expiresAt:time})).max(10).default([]),
  cooldowns:z.record(time).default({}),guaranteeTargets:z.record(time).default({}),guaranteeAt:time.default(0),protectionUntil:time.default(0),
  remote:activeBudget.nullable().default(null),tariff:activeBudget.nullable().default(null),
  permit:z.object({kind:z.enum(['combat','reputation']),until:time,remaining:count,fleetId:z.string(),nation:z.string()}).nullable().default(null),
  stats:z.object({matched:count.default(0),grant:count.default(0),remoteFees:count.default(0),tariffSaved:count.default(0),guaranteeFees:count.default(0),permitUses:count.default(0)}).default({}),
 }).default({}),
};
export function royalAllocation(rank:number,cycle=1):Record<RewardKind,number>{return {
 investment:rank>=1?1:0,remote:rank>=9?3:rank>=3?2:rank>=2?1:0,privateer:rank>=6?2:rank>=4?1:0,
 tariff:rank>=7?2:rank>=5?1:0,guarantee:rank>=8&&cycle%(rank>=10?2:4)===0?1:0,
};}
export function refreshRoyalRewards(s:Game,now:number){
 const r=s.royalRewards,w=weekNumber(now);
 if(r.week!==w){r.week=w;r.issued={};}
 r.inventory=r.inventory.filter(i=>i.expiresAt>now);
 for(const key of ['remote','tariff'] as const){const a=r[key];if(a&&(a.until<=now||a.remaining<=0))r[key]=null;}
 if(r.permit&&(r.permit.until<=now||r.permit.remaining<=0))r.permit=null;
}
export function recordRoyalCompletion(s:Game,now:number){const r=s.royalRewards;refreshRoyalRewards(s,now);if(r.originWeek<0)r.originWeek=weekNumber(now);r.completedWeek=weekNumber(now);r.completedNation=s.nationality;}
export function royalWeekStatus(s:Game,now:number){
 const r=s.royalRewards,w=weekNumber(now),cycle=r.originWeek<0?1:w-r.originWeek+1,rank=rankThresholds.filter(t=>s.royalMerit>=t).length;
 const allocation=royalAllocation(rank,cycle),eligible=rank>0&&r.completedWeek===w&&r.completedNation===s.nationality;
 const rows=rewardKinds.map(kind=>{const held=r.inventory.filter(i=>i.kind===kind&&i.expiresAt>now).length,issued=r.week===w?r.issued[kind]||0:0;return {kind,held,total:allocation[kind],issued,available:eligible?Math.max(0,Math.min(allocation[kind]-issued,royalRewardRules[kind].cap-held)):0};});
 return {rank,cycle,eligible,rows};
}
export function royalHonor(weeks:number){return weeks>=52?'왕실의 살아 있는 전설':weeks>=26?'대양의 공로자':weeks>=12?'왕실 항로 개척자':weeks>=4?'왕실의 신뢰받는 항해자':'왕실 항해 수첩';}
export const paidInvestment=(s:Game,id:number)=>Math.max(0,(s.invested[id]||0)-(s.royalInvestmentCredits[id]||0));
export function privateerBonus(s:Game,base:number,now:number,command=false,enemyNation?:string){const p=s.royalRewards.permit;return !command&&enemyNation!==s.nationality&&p?.kind==='combat'&&p.fleetId===s.activeFleet&&p.until>now&&p.remaining>0?Math.max(0,Math.min(.03,.95-base)):0;}
export function consumePrivateer(s:Game,now:number,kind:'combat'|'reputation',nation?:string){
 const r=s.royalRewards,p=r.permit;
 if(!p||p.kind!==kind||p.until<=now||p.remaining<=0||p.fleetId!==s.activeFleet||nation===s.nationality||kind==='reputation'&&p.nation!==nation)return false;
 p.remaining--;r.stats.permitUses++;
 if(!p.remaining){p.until=now;r.cooldowns.privateer=now+ROYAL_DAY;if(kind==='reputation')r.protectionUntil=now;}
 return true;
}
export function tariffAllowance(s:Game,now:number){const a=s.royalRewards.tariff;return a&&a.until>now?a.remaining:0;}
export function consumeTariffAllowance(s:Game,amount:number,now:number){const r=s.royalRewards;if(!r.tariff||amount<=0)return;r.tariff.remaining-=amount;r.stats.tariffSaved+=amount;if(!r.tariff.remaining){r.tariff.until=now;r.cooldowns.tariff=now+ROYAL_DAY;}}
