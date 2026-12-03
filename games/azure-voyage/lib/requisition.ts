import {z} from 'zod';
import type {Game} from './game.ts';
import {courtRank} from './courts.ts';
import {citySize} from './port-culture.ts';
import {ports} from './world.ts';
import {weekNumber,nextWeeklyReset} from './weekly-reset.ts';

export const REQUISITION_WEEKLY_LIMIT=3;
export const REQUISITION_COOLDOWN=86400000;
export const ASSAULT_CHANCE_CAP=.95;
export const requisitionFields={
 requisition:z.object({week:z.number().int().default(-1),used:z.number().int().min(0).max(REQUISITION_WEEKLY_LIMIT).default(0),lastUsedAt:z.number().int().nonnegative().default(0)}).default({}),
 occupationRewardWeeks:z.record(z.number().int()).default({}),
 conquestEconomyVersion:z.union([z.literal(0),z.literal(1)]).default(0),
};

export function requisitionStatus(s:Game,port:number,now:number){
 const cost=citySize(ports[port])<3?1_000_000:0,week=weekNumber(now);
 const used=s.requisition.week===week?s.requisition.used:0,remaining=REQUISITION_WEEKLY_LIMIT-used;
 const readyAt=s.requisition.lastUsedAt?s.requisition.lastUsedAt+REQUISITION_COOLDOWN:0,resetAt=nextWeeklyReset(now);
 const reason=courtRank(s)<5?'인근 자국 함대 징발은 작위 5등급 이상만 사용할 수 있습니다.':!cost?'이 항구에서는 징발 명령을 사용할 수 없습니다.':!remaining?'이번 주 징발 명령 3회를 모두 사용했습니다.':now<readyAt?'징발 명령 사용 후 현실 24시간이 지나야 합니다.':'';
 return {cost,week,used,remaining,readyAt,resetAt,reason,available:!reason};
}

export function consumeRequisition(s:Game,port:number,now:number){
 const q=requisitionStatus(s,port,now);
 if(q.reason)throw Error(q.reason);
 if(s.gold<q.cost)throw Error('인근 자국 함대 징발 비용이 부족합니다.');
 s.gold-=q.cost;s.requisition={week:q.week,used:q.used+1,lastUsedAt:now};
}

// Existing captures retain their rewards and terms. Seed the ledger so that
// losing and recapturing a live legacy occupation cannot mint another reward.
export function migrateConquestEconomy(s:Game,now:number){
 if(s.conquestEconomyVersion===1)return;
 for(const o of s.occupations)s.occupationRewardWeeks[o.port]=weekNumber(o.capturedAt);
 if(s.lastSiege?.success&&!s.lastSiege.rebellion&&weekNumber(s.lastSiege.finishedAt)===weekNumber(now))s.occupationRewardWeeks[s.lastSiege.port]=weekNumber(now);
 s.conquestEconomyVersion=1;
}
