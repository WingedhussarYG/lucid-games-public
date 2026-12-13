import {respond} from './staff-desk';
// Backlog CM-05: the user's delegation scope for auto-progress (kept apart from work-items so the save check has no game imports).
import {rulesOf,type Mandate} from './mandate';
export type Delegation=Mandate&{v:1;stopOn:{injury:boolean;contract:boolean;research:boolean;cap:boolean};cashFloor:number};
export const DEFAULT_DELEGATION:Delegation={v:1,stopOn:{injury:true,contract:true,research:false,cap:false},cashFloor:0};
const flag=(v:unknown,d:boolean)=>typeof v==='boolean'?v:d;
/** A stored delegation with every field present and in range (old saves have none). */
export function readDelegation(raw:unknown):Delegation{
 const r=(raw&&typeof raw==='object'?raw:{}) as {stopOn?:Record<string,unknown>;cashFloor?:unknown},s=r.stopOn||{},d=DEFAULT_DELEGATION.stopOn;
 const floor=typeof r.cashFloor==='number'&&Number.isFinite(r.cashFloor)?Math.min(1e12,Math.max(0,r.cashFloor)):0;
 return {...(gates(raw)),v:1,stopOn:{injury:flag(s.injury,d.injury),contract:flag(s.contract,d.contract),research:flag(s.research,d.research),cap:flag(s.cap,d.cap)},cashFloor:floor};
}
/** Change the scope from a command (only known flags and a finite floor are taken). */
export function setDelegation<G extends {delegation?:Delegation}>(g:G,patch:Record<string,unknown>):G{
 if('response' in patch){respond(g,patch.response);return g;}
 const d=readDelegation(g.delegation),stop={...d.stopOn};for(const k of Object.keys(stop) as (keyof Delegation['stopOn'])[])if(typeof patch[k]==='boolean')stop[k]=patch[k] as boolean;
 let floor=d.cashFloor;if(patch.cashFloor!==undefined){const v=Number(patch.cashFloor);if(!Number.isFinite(v)||v<0||v>1e12)throw Error('최소 잔고를 확인하세요.');floor=Math.round(v);}
 g.delegation={...d,...(patch.rules?{rules:rulesOf(patch.rules)}:{}),v:1,stopOn:stop,cashFloor:floor};return g;
}

function gates(raw:unknown):Mandate{
 const d=raw as Mandate;
 if(!d?.rules&&!d?.decisions)return {};
 return {rules:rulesOf(d.rules),decisions:Array.isArray(d.decisions)?d.decisions.filter(a=>a&&typeof a.person==='string'&&typeof a.cost==='number'&&typeof a.date==='string'&&typeof a.until==='string').slice(0,30):[]};
}
