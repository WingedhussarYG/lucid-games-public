import {employeeSchema} from './club-office';
import {readinessSchema} from './tactical-readiness';
import {delegationSchema} from './delegation';
import {matchReviewSchema} from './match-review';
import {parentSupportSchema} from './parent-support';
import {z} from 'zod';
const id=z.string().max(100),s=z.string().max(500),num=z.number().finite(),cash=num.min(0).max(1e15),day=z.string().regex(/^\d{4}-\d{2}-\d{2}$/);
const pct=num.min(0).max(100),stageName=z.enum(['stable','observe','vote','ultimatum','dismissed','crisis']);
export const expansionSchema={
 delegation:delegationSchema.optional(),
 readiness:readinessSchema.optional(),
 matchReview:matchReviewSchema.optional(),
 parentSupport:parentSupportSchema.optional(),
 rules:z.number().int().min(1).max(999).optional(),
 boardConfidence:z.object({version:z.literal(1),difficulty:z.enum(['off','lenient','standard','strict']),score:pct,stage:stageName,stageSince:day,reviews:num.int().min(0).max(100000),factors:z.object({performance:pct,finance:pct,fans:pct,objectives:pct}),
  expectation:z.object({season:s,teams:num.int().min(2).max(1000),rank:num.int().min(1).max(1000),band:z.enum(['title','contend','upper','mid','survive','promotion']),setOn:day}).nullable(),
  objectives:z.array(z.object({id,weight:num.min(0).max(10),status:z.enum(['pending','on-track','at-risk','achieved','failed']),progress:num.min(0).max(1)})).max(12),
  graceUntil:day,grace:z.enum(['','appointed','legacy','season','trophy','promotion','reprieve']),lastReview:day,nextReview:day,
  ultimatum:z.object({issued:day,deadline:day,matches:num.int().min(1).max(500),target:num.min(0).max(5000),basePlayed:num.int().min(0),basePoints:num.min(0)}).nullable(),
  played:num.int().min(0),points:num.min(0),seasonPlayed:num.int().min(0),recent:z.array(num.min(0).max(1)).max(12),
  log:z.array(z.object({day,type:z.enum(['stage','ultimatum-set','ultimatum-met','ultimatum-failed','dismissed','crisis','crisis-over','grace','expectation','difficulty','season']),from:stageName.optional(),to:stageName.optional(),score:num,data:z.record(z.string().max(40),z.union([num,s])).optional()})).max(40),
  seenSeason:s,seenPlayed:num.int().min(0),barred:z.object({club:id,until:day}).optional(),crisisCharged:num.int().min(0).optional()}).optional(),
 fairplay:z.object({clubs:z.record(id,z.object({since:day,lastDay:day,baseRevenue:cash,periods:z.array(z.object({year:num,revenue:num,wages:num,amortisation:num,agents:num,other:num,disposals:num,contributions:num})).max(6),assets:z.array(z.object({player:id,cost:cash,start:day,end:day})).max(500)}))}).optional(),
 recruitment:z.object({basque:z.array(id).max(50000),mexican:z.array(id).max(50000),military:z.record(id,z.object({parent:id,until:day,served:z.boolean(),active:z.boolean()})),imports:z.array(z.object({club:id,player:id,season:num})).max(10000)}).optional(),
 lifecycle:z.object({year:num,created:num,retired:z.array(z.object({id,name:s,team:id.optional(),year:num,age:num.optional(),apps:num.optional(),goals:num.optional(),day:day.optional(),pos:id.optional(),nation:id.optional(),generated:z.boolean().optional(),job:z.enum(['coach','operations']).optional(),employer:id.optional(),offeredBy:id.optional()})),skills:z.array(z.object({key:z.enum(['pace','shooting','passing','defending','physical','goalkeeping','rating','potential']),value:num.min(1).max(100)})).max(512).optional(),appointments:z.record(id,z.array(z.object({employee:employeeSchema,until:num})).max(4)).optional()}).optional(),
 economy:z.object({lastFreeReview:day.optional(),week:num,year:num,budgets:z.record(id,num),activity:z.array(z.object({day,player:s,from:id,to:id,fee:cash})).max(100)}).optional(),
 afdBudget:z.object({initialized:z.boolean(),designated:z.record(id,z.array(id).max(3))}).optional(),
 business:z.object({version:z.literal(1),lastMonth:z.string().regex(/^\d{4}-\d{2}$/),commercialTotal:num,supportTotal:num,links:z.array(z.object({id,a:id,b:id,kind:z.enum(['cooperation','funding','feeder','board']),start:day,end:day,payer:id,annual:cash,commercial:cash,source:s.optional()})).max(500),reports:z.array(z.object({id,day,club:id,partner:id,text:z.string().max(1500),income:num,expense:num,balance:num,wages:num,prospects:z.array(id).max(5)})).max(120)}).optional(),
};
