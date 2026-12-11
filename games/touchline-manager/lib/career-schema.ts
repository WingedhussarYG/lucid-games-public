import {tacticsSchema,formationSchema} from './tactics-schema';
import { z } from 'zod';

export function makeCareerSchema(match: z.ZodTypeAny) {
 const id=z.string().min(1).max(100),s=z.string().max(500),n=z.number().finite(),day=z.string().regex(/^\d{4}-\d{2}-\d{2}$/);
 const tactics=tacticsSchema;
 const job=z.enum(['club','national']),facility=z.enum(['stadium','training','academy','medical','scouting']);
 const level=n.int().min(0).max(5),goals=n.int().min(0).max(100),round=n.int().min(0).max(1000000),year=n.int().min(2026).max(9998);
 const staff=z.object({id,name:s,role:z.enum(['manager','coach','scout','operations']),rating:n.min(1).max(100),wage:n.min(0).max(1e9),fee:n.min(0).max(1e12),formation:formationSchema,philosophy:z.enum(['유망주 육성','즉시 전력'])});
 return z.object({
  version:z.literal(2),mode:z.enum(['manager','owner']),sandbox:z.boolean(),clubJob:id.nullable(),nationalJob:id.nullable(),
  national:z.object({country:id,squad:z.array(id).min(11).max(26),tactics,fixtures:z.array(z.object({id,competition:id.optional(),phase:id.optional(),decider:z.enum(['extra','penalties','seed','extra-seed']).optional(),pens:z.tuple([n,n]).optional(),date:day.optional(),delegated:z.boolean().optional(),home:id,away:id,round,year,hg:goals.nullable(),ag:goals.nullable()})).max(30),index:n.int().min(0).max(30),match:match.nullable(),confidence:n.min(0).max(100),results:z.array(z.object({year,home:id,away:id,hg:goals,ag:goals})).max(100)}).nullable(),
  clubArchive:z.record(id,z.object({tactics,budget:n,balance:n,wageLimit:n.min(0),confidence:n.min(0).max(100)})),
  offers:z.array(z.object({id,kind:job,target:id,name:s,offered:day,expires:day,salary:n.min(0)})).max(30),
  jobHistory:z.array(z.object({day,kind:job,target:id,action:z.enum(['appointed','resigned','dismissed'])})).max(10000),
  owner:z.object({style:z.enum(['property','corporate','royal','empire','consortium','socios']),wealth:n.int().min(1).max(5),reserve:n.min(0).max(1e15),invested:n.min(0),approval:n.min(0).max(100),staff:z.array(staff).max(4),facilities:z.object({stadium:level,training:level,academy:level,medical:level,scouting:level}),projects:z.array(z.object({kind:facility,finishRound:round,cost:n.min(0)})).max(5),priority:z.enum(['balanced','youth','immediate']),support:n.min(0),lastRecruitRound:n.int().min(-1).max(1000000),log:z.array(z.object({day,text:s})).max(60)}).nullable(),
 });
}
