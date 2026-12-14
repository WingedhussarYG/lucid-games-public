// Backlog CM-05: the user's delegation scope for auto-progress (kept apart from work-items so the save schema has no game imports).
import {z} from 'zod';
import {rulesOf,type Mandate} from './mandate';
export type Delegation=Mandate&{v:1;stopOn:{injury:boolean;contract:boolean;window:boolean;readiness:boolean};cashFloor:number};
export const DEFAULT_DELEGATION:Delegation={v:1,stopOn:{injury:true,contract:true,window:false,readiness:false},cashFloor:0};
export const delegationSchema=z.object({rules:z.unknown().optional().transform(v=>v===undefined?undefined:rulesOf(v)),decisions:z.array(z.object({id:z.string(),task:z.enum(["renew","sign","move","press","digest"]),date:z.string(),until:z.string(),cost:z.number().finite(),reason:z.string(),person:z.string()})).max(30).optional(),v:z.literal(1),stopOn:z.object({injury:z.boolean(),contract:z.boolean(),window:z.boolean(),readiness:z.boolean()}),cashFloor:z.number().finite().min(0).max(1e13)});
