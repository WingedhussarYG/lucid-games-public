// Backlog CM-05 (delegation scope for auto-progress) and CM-06 (match-day rest rule).
// Kept apart from work-items so the save check and the engine can read it without importing the screens' logic.
import {z} from 'zod';
import type {GameState,Player} from './types';
/** stopOn: optional conditions that stop auto-progress (required work always stops it).
 * cashFloor: stop when cash falls below this amount (0 = off). rest: rest a planned starter whose condition is below
 * this percentage on match day when a fitter player of the same position is available (0 = off). The plan is kept. */
import {rulesOf,type Mandate} from './mandate';
export type Delegation=Mandate&{v:1;stopOn:{injury:boolean;contract:boolean;window:boolean;offers:boolean;match:boolean};cashFloor:number;rest:number};
export const DEFAULT_DELEGATION:Delegation={v:1,stopOn:{injury:true,contract:true,window:false,offers:true,match:false},cashFloor:0,rest:0};
export const REST_LEVELS=[0,50,60,70] as const;
export const delegationSchema=z.object({rules:z.unknown().optional().transform(v=>v===undefined?undefined:rulesOf(v)),decisions:z.array(z.object({id:z.string(),task:z.enum(["renew","sign","move","press","digest"]),date:z.string(),until:z.string(),cost:z.number().finite(),reason:z.string(),person:z.string()})).max(30).optional(),v:z.literal(1),stopOn:z.object({injury:z.boolean(),contract:z.boolean(),window:z.boolean(),offers:z.boolean(),match:z.boolean()}),cashFloor:z.number().finite().min(0).max(1e12),rest:z.number().int().min(0).max(90)});
export function delegationOf(s:Pick<GameState,'delegation'>):Delegation{const d=s.delegation;return {...DEFAULT_DELEGATION,...d,stopOn:{...DEFAULT_DELEGATION.stopOn,...d?.stopOn},v:1};}
/** CM-06: true when the rest rule takes this planned starter out for today only. `pool` are the other players of the
 * same position who could play today. */
export function restsToday(s:GameState,p:Player,team:string,pool:Player[]){const rest=team===s.club&&s.mode==='manager'?delegationOf(s).rest:0;return rest>0&&p.fitness<rest&&pool.some(q=>q.id!==p.id&&q.role===p.role&&q.fitness>=rest);}
/** MK-01 save check of the offer book (lib/market-offers.ts). */
const money=z.number().finite().min(0).max(1e12),day=z.number().int().min(0).max(366),text=z.string().max(300);
export const offersSchema=z.object({v:z.literal(1),list:z.array(z.object({id:text,player:text,handle:text,from:z.string().max(120),kind:z.enum(['transfer','loan','renew']),salary:money,years:z.number().int().min(1).max(4),fee:money,wage:money,made:day,respondBy:day,year:z.number().int().min(2026).max(2500),round:z.number().int().min(1).max(3),status:z.enum(['pending','accepted','rejected','withdrawn','expired']),reason:text.optional(),ask:money.optional(),closed:day.optional(),seen:z.boolean().optional(),rival:z.string().max(120).optional()})).max(60)});
