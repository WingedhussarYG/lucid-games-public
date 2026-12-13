import {employeeSchema} from './club-office';
import {readinessSchema} from './tactical-readiness';
import {delegationSchema} from './delegation';
import {matchReviewSchema} from './match-review';
import {parentSupportSchema} from './parent-support';
import {z} from 'zod';
const id=z.string().max(100),s=z.string().max(500),num=z.number().finite(),cash=num.min(0).max(1e15),day=z.string().regex(/^\d{4}-\d{2}-\d{2}$/);
const programme=z.object({id,player:id,kind:z.enum(['finishing','playmaking','defending','athletic','keeping']),start:day,end:day,weekly:num.min(0).max(1e9),done:num.int().min(0),missed:num.int().min(0),paid:num.min(0),last:day,reports:z.array(z.object({day,week:num.int().min(0).max(60),progress:num.min(0).max(100),note:z.enum(['ok','injured','away'])})).max(20),outcome:z.enum(['success','partial','none']).optional(),closed:day.optional(),gain:num.optional()});
const pct=num.min(0).max(100),stageName=z.enum(['stable','observe','vote','ultimatum','dismissed','crisis']);
const terms=z.object({fee:num.min(0).max(1e13),wage:num.min(0).max(1e13),years:num.min(0).max(20),bonus:num.min(0).max(1e13),extra:z.record(z.string().max(40),num).optional()});
const reason=z.enum(['below-ask','wage-low','rival-better','no-rounds','squad-thin','window-closed','signed-elsewhere','budget','player-unwilling','target-gone','deadline','user','rules']);
const range=z.tuple([num,num]);
export const expansionSchema={
 offers:z.object({v:z.literal(1),seq:num.int().min(0),offers:z.array(z.object({id,target:id,seller:id,club:id,created:day,stages:z.array(z.string().max(20)).max(4),stage:z.string().max(20),round:num.int().min(1).max(20),status:z.enum(['pending','countered','agreed','completed','rejected','withdrawn','expired']),deadline:day,expires:day.optional(),terms,counter:terms.optional(),reserve:z.object({budget:num.min(0),cash:num.min(0)}),reason:reason.optional(),rival:id.optional(),
  history:z.array(z.object({day,stage:z.string().max(20),event:z.enum(['submitted','revised','accepted','countered','rejected','agreed','completed','withdrawn','expired']),terms:terms.optional(),reason:reason.optional(),note:s.optional()})).max(40)})).max(400)}).optional(),
 scouting:z.object({book:z.object({v:z.literal(1),mode:z.enum(['full','reports']),reports:z.record(z.string().max(220),z.object({player:id,club:id,observer:s,day,scope:z.enum(['video','live','full']),n:num.int().min(1).max(1000),current:range,potential:range,mid:z.object({current:num,potential:num}),confidence:num,attrs:z.record(z.string().max(40),range).optional()}))}),week:num,used:num.min(0).max(100)}).optional(),
 lineupPlan:z.object({v:z.literal(1),formation:z.string().max(60),xi:z.array(id).max(11),exceptions:z.array(z.object({slot:num.int().min(0).max(10),planned:id,sub:id,reason:z.enum(['injury','unavailable','fatigue']),day})).max(11)}).optional(),
 programmes:z.object({v:z.literal(1),seq:num.int().min(0),active:z.array(z.lazy(()=>programme)).max(10),history:z.array(z.lazy(()=>programme)).max(30)}).optional(),
 promises:z.object({v:z.literal(1),seq:num.int().min(0),list:z.array(z.object({id,player:id,kind:z.enum(['starts','apps']),target:num.min(0).max(100),from:day,to:day,checkpoint:day,checked:z.boolean().optional(),matches:num.int().min(0),excused:num.int().min(0),starts:num.int().min(0),apps:num.int().min(0),state:z.enum(['active','grace','kept','broken','cancelled']),graceUntil:day.optional(),renegotiated:num.int().min(0).max(5),log:z.array(z.object({day,event:z.enum(['made','excused','grace','recovered','renegotiated','kept','broken','cancelled']),note:z.string().max(80).optional()})).max(30)})).max(40)}).optional(),
 clubPlans:z.record(id,z.object({club:id,made:day,years:num,goal:z.enum(['title','contend','mid','survive','develop']),targetLevel:num,needs:z.array(z.object({role:z.string().max(10),when:z.union([z.literal(0),z.literal(1),z.literal(2)]),why:z.enum(['age','contract','quality','depth']),priority:num})).max(8),sell:z.array(id).max(4),renew:z.array(id).max(6),wageRoom:num,transferBudget:num,minAge:num,maxAge:num})).optional(),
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
 economy:z.object({reviews:z.number().finite().min(0).max(32).optional(),lastFreeReview:day.optional(),week:num,year:num,budgets:z.record(id,num),activity:z.array(z.object({day,player:s,from:id,to:id,fee:cash})).max(100)}).optional(),
 afdBudget:z.object({initialized:z.boolean(),designated:z.record(id,z.array(id).max(3))}).optional(),
 business:z.object({version:z.literal(1),lastMonth:z.string().regex(/^\d{4}-\d{2}$/),commercialTotal:num,supportTotal:num,links:z.array(z.object({id,a:id,b:id,kind:z.enum(['cooperation','funding','feeder','board']),start:day,end:day,payer:id,annual:cash,commercial:cash,source:s.optional()})).max(500),reports:z.array(z.object({id,day,club:id,partner:id,text:z.string().max(1500),income:num,expense:num,balance:num,wages:num,prospects:z.array(id).max(5)})).max(120)}).optional(),
};
