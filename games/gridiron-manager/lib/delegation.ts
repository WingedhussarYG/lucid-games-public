// Backlog CM-05: the user's delegation scope for auto-progress (kept apart from work-items so the save schema has no game imports).
import {z} from 'zod';
export type Delegation={v:1;stopOn:{injury:boolean;contract:boolean;window:boolean;job:boolean};cashFloor:number};
export const DEFAULT_DELEGATION:Delegation={v:1,stopOn:{injury:true,contract:true,window:false,job:true},cashFloor:0};
export const delegationSchema=z.object({v:z.literal(1),stopOn:z.object({injury:z.boolean(),contract:z.boolean(),window:z.boolean(),job:z.boolean()}),cashFloor:z.number().finite().min(0).max(1e15)});
