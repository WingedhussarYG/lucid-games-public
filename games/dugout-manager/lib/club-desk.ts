// State of the front-office desk added in the 2026-12-12 backlog round (baseball): trade packages (MK-02), observation
// reports (SC-01), AI club plans (AI-01), weekly development (DV-02), special programmes (DV-03), role promises (HR-01)
// and the forecast-vs-actual log of executed deals (MK-03). One optional save key (`desk`) so old saves load unchanged
// and the save schema stays one line; every list is capped so long careers do not grow the save.
import {z} from 'zod';
import type {Game} from './baseball-types';
import type {ReportBook} from './scout-reports';
import type {ClubPlan} from './club-plan';

export type TradePackage={out:string[];in:string[];cash:number};
export type DevWeek={hours:Record<string,number>;recovery:number};
/** Last week's growth of one of the user's players, split by source (DV-02 report). */
export type DevLine={week:string;training:number;match:number;ageing:number;program:number;hours:number;recovery:number};
export type ProgramKind='swing'|'power'|'pitch'|'command'|'speed';
export type Program={id:string;player:string;kind:ProgramKind;started:string;weeks:number;done:number;cost:number;hours:number;status:'active'|'success'|'partial'|'none'|'cancelled';result?:Record<string,number>;reports:{week:string;text:string}[]};
export type PromiseKind='regular'|'rotation'|'closer'|'roster';
export type PromiseEvent={day:string;event:'made'|'exempt'|'grace'|'renegotiated'|'kept'|'broken'|'cancelled';note?:string};
export type RolePromise={id:string;player:string;kind:PromiseKind;made:string;until:string;share:number;days:number;met:number;exempt:number;pa0:number;games0:number;status:'active'|'grace'|'kept'|'broken'|'cancelled';renegotiated:number;history:PromiseEvent[]};
export type DealCheck={id:string;day:string;label:string;expected:number;actual:number;salary:number};
export type Desk={v:1;coverage?:import('./scouting').Coverage;deals?:Record<string,TradePackage>;scouting?:{book:ReportBook;week:string;used:number};plans?:Record<string,ClubPlan>;
 dev?:{week:string;plans:Record<string,DevWeek>;last:Record<string,DevLine>};programs?:Program[];promises?:RolePromise[];checks?:DealCheck[];mood?:Record<string,number>};

export function desk(g:Game):Desk{return g.desk??=({v:1});}

const id=z.string().max(140),day=z.string().max(25),n=z.number().finite(),txt=z.string().max(300);
const range=z.tuple([n,n]);
const report=z.object({player:id,club:id,observer:z.string().max(120),day,scope:z.enum(['video','live','full']),n:n.int().min(0).max(999),current:range,potential:range,mid:z.object({current:n,potential:n}),confidence:n,attrs:z.record(z.string().max(30),range).optional()});
const plan=z.object({club:id,made:day,years:n,goal:z.enum(['title','contend','mid','survive','develop']),targetLevel:n,needs:z.array(z.object({role:z.string().max(10),when:z.union([z.literal(0),z.literal(1),z.literal(2)]),why:z.enum(['age','contract','quality','depth']),priority:n})).max(12),sell:z.array(id).max(8),renew:z.array(id).max(8),wageRoom:n,transferBudget:n,minAge:n,maxAge:n});
const week=z.object({hours:z.record(z.string().max(20),n.min(0).max(12)),recovery:n.min(0).max(12)});
export const deskSchema=z.object({v:z.literal(1),
 coverage:z.object({shares:z.array(z.number().int().min(0).max(100)).length(4).refine(a=>a.reduce((x,y)=>x+y,0)===100),week:z.string(),checked:z.string().optional(),
 picks:z.array(z.object({year:z.number().int(),id:z.string(),name:z.string(),now:z.number(),ceiling:z.number()})).max(72)}).optional(),
 deals:z.record(id,z.object({out:z.array(id).max(3),in:z.array(id).max(3),cash:n.min(0)})).optional(),
 scouting:z.object({book:z.object({v:z.literal(1),mode:z.enum(['full','reports']),reports:z.record(z.string().max(300),report)}),week:day,used:n.min(0).max(100)}).optional(),
 plans:z.record(id,plan).optional(),
 dev:z.object({week:day,plans:z.record(id,week),last:z.record(id,z.object({week:day,training:n,match:n,ageing:n,program:n,hours:n,recovery:n}))}).optional(),
 programs:z.array(z.object({id,player:id,kind:z.enum(['swing','power','pitch','command','speed']),started:day,weeks:n.int().min(1).max(30),done:n.int().min(0).max(30),cost:n.min(0),hours:n.min(0).max(12),status:z.enum(['active','success','partial','none','cancelled']),result:z.record(z.string().max(20),n).optional(),reports:z.array(z.object({week:day,text:txt})).max(30)})).max(40).optional(),
 promises:z.array(z.object({id,player:id,kind:z.enum(['regular','rotation','closer','roster']),made:day,until:day,share:n.min(0).max(1),days:n.int().min(0),met:n.int().min(0),exempt:n.int().min(0),pa0:n.min(0),games0:n.min(0),status:z.enum(['active','grace','kept','broken','cancelled']),renegotiated:n.int().min(0).max(5),history:z.array(z.object({day,event:z.enum(['made','exempt','grace','renegotiated','kept','broken','cancelled']),note:txt.optional()})).max(20)})).max(40).optional(),
 checks:z.array(z.object({id,day,label:txt,expected:n,actual:n,salary:n})).max(40).optional(),
 mood:z.record(id,n.min(-3).max(3)).optional(),
});
/** Keeps the desk bounded: closed programmes / promises and checks beyond the newest few, reports beyond 400. */
export function trimDesk(d:Desk){
 if(d.programs&&d.programs.length>30)d.programs=[...d.programs.filter(p=>p.status==='active'),...d.programs.filter(p=>p.status!=='active').slice(-(30-d.programs.filter(p=>p.status==='active').length))];
 if(d.promises&&d.promises.length>30){const open=d.promises.filter(p=>p.status==='active'||p.status==='grace');d.promises=[...open,...d.promises.filter(p=>!open.includes(p)).slice(-Math.max(0,30-open.length))];}
 if(d.checks)d.checks=d.checks.slice(-30);
 const r=d.scouting?.book.reports;if(r){const keys=Object.keys(r);if(keys.length>400){keys.sort((a,b)=>r[a].day.localeCompare(r[b].day));for(const k of keys.slice(0,keys.length-400))delete r[k];}}
 return d;
}
