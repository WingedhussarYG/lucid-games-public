import {syncMedia} from './media-adapter';
import {managerFeaturesSchema} from './manager-features';
import {officeSchema} from './club-office';
import {migratePeople} from './office-adapter';
import {foundationSchema} from './team-design';
import {z} from 'zod';
import type {Game} from './types';
import {ensureBusiness} from './partnerships';
import {ensurePopulation,DRIVER_SKILLS} from './driver-development';
import {reviewDriverPool} from './retired-drivers';
const core=z.object({managerFeatures:managerFeaturesSchema.optional(),office:officeSchema.optional(),peopleAudit:z.object({revision:z.string().max(50),before:z.number().int().nonnegative(),retained:z.number().int().nonnegative(),removed:z.number().int().nonnegative(),date:z.string().max(20)}).optional(),schema:z.literal(1),id:z.string(),title:z.literal('피트 매니저'),manager:z.string().max(30),year:z.number().int().min(2026).max(9998),day:z.string().regex(/^\d{4}-\d{2}-\d{2}$/),teamId:z.string(),seed:z.number(),round:z.number().int().min(0).max(40),teams:z.array(z.object({crewDrill:z.object({mode:z.enum(['speed','precision','rest']),fatigue:z.number().min(0).max(100),date:z.string(),reserve:z.number().optional(),count:z.number().optional(),slow:z.number().optional(),sum:z.number().optional()}).optional(),foundation:foundationSchema.optional(),id:z.string(),drivers:z.array(z.string()).length(2),reserve:z.string()}).passthrough()).min(11).max(12),drivers:z.array(z.object({id:z.string(),team:z.string().nullable()}).passthrough()).min(22).max(5000),staff:z.array(z.object({id:z.string()}).passthrough()),calendar:z.array(z.object({track:z.string(),date:z.string()}).passthrough()).min(20).max(30),weekend:z.unknown().nullable(),career:z.object({mode:z.enum(['manager','owner']),sandbox:z.boolean()}).passthrough()}).passthrough();
// Save documents are created and changed only by authenticated server commands.
// Read validation also detects incomplete object writes or invalid schema versions.
/** Old saves: round money to cents and driver ratings to 3 decimals; retired drivers are cut down to name records by reviewDriverPool. */
function compactSave(g:Game){const cents=(n:number)=>Math.round(n*100)/100,b=g.managerFeatures?.accounts;if(b){for(const e of b.entries)e.amount=cents(e.amount);for(const m of b.months)for(const sums of [m.income,m.expenses])for(const [k,v] of Object.entries(sums))sums[k as keyof typeof sums]=cents(v);}for(const r of g.business.reports){r.budget=Math.round(r.budget);r.paid=Math.round(r.paid);r.received=Math.round(r.received);}for(const d of g.drivers)for(const k of [...DRIVER_SKILLS,'fitness','sharpness','morale'] as const)d[k]=Math.round(d[k]*1000)/1000;}
export function validateGame(value:unknown):Game{const g=core.parse((value)) as unknown as Game;const ids=new Set(g.drivers.map(d=>d.id));if(ids.size!==g.drivers.length||!g.teams.some(t=>t.id===g.teamId)||g.teams.some(t=>[...t.drivers,...(t.reserve?[t.reserve]:[])].some(id=>!ids.has(id))))throw Error('저장 데이터의 명단이 올바르지 않습니다.');for(const t of g.teams)t.facilities.medical??=1;ensurePopulation(g);ensureBusiness(g);compactSave(g);reviewDriverPool(g);return syncMedia(migratePeople(g));}
export function encodeGame(value:unknown){return JSON.stringify(value);}
