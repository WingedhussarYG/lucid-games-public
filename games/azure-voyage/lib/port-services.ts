import {z} from 'zod';
import {sailors} from './world.ts';

export const INN_REFRESH_MS=60*60*1000;
export const INN_REFRESH_COST=500;
export const PORT_WORK_COOLDOWN_MS=24*60*60*1000;
export const portServiceFields={
 lastWorkAt:z.number().int().nonnegative().nullable().default(null),
 innVisitors:z.record(z.object({
  epoch:z.number().int().nonnegative(),
  indices:z.array(z.number().int().min(0).max(sailors.length-1)).max(sailors.length)
 })).default({})
};
export const nextInnRefresh=(now:number)=>(Math.floor(now/INN_REFRESH_MS)+1)*INN_REFRESH_MS;
export const workReadyAt=(s:{lastWorkAt:number|null})=>s.lastWorkAt===null?0:s.lastWorkAt+PORT_WORK_COOLDOWN_MS;
