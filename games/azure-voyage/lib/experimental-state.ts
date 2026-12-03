import {z} from 'zod';
import {combatChanceBonusSchema,combatOddsSchema} from './combat-bonuses.ts';
import {ports} from './world.ts';
import {raidBoss} from './raid-data.ts';
const time=z.number().int().nonnegative(),money=z.number().int().nonnegative().max(9e12),port=z.number().int().min(0).max(ports.length-1);
const bossId=z.string().refine(id=>!!raidBoss(id));
const combatShip=z.object({id:z.string(),name:z.string(),hp:z.number().nonnegative(),crew:z.number().int().nonnegative(),maxHP:z.number().positive(),maxCrew:z.number().positive()});
const raidFrame=z.object({at:time,damage:money,total:money,ships:z.array(combatShip).max(10)});
const raidResult=z.object({id:z.string(),bossId,week:z.number().int(),rewardEligible:z.boolean().default(true),damage:money,finishedAt:time,rounds:z.number().int().nonnegative(),ships:z.array(combatShip).max(10)});
const reward=z.object({port,nation:z.string(),gold:money,good:z.number().int().nonnegative(),quantity:z.number().int().nonnegative(),part:z.string(),gear:z.string(),claimed:z.boolean()});
export const experimentalFields={
 raidWeek:z.number().int().default(-1),raidAttempts:z.number().int().min(0).max(3).default(0),raidDamage:z.record(bossId,money).default({}),
 raidEntries:z.array(z.object({id:z.string(),bossId,week:z.number().int(),attempt:z.number().int().min(1).max(3),startedAt:time,finishedAt:time.nullable(),damage:money})).max(3).default([]),
 raid:z.object({id:z.string(),bossId,week:z.number().int(),rewardEligible:z.boolean().default(true),port,fleetId:z.string(),startedAt:time,endsAt:time,initial:z.array(combatShip).max(10),frames:z.array(raidFrame).max(24)}).nullable().default(null),
 lastRaid:raidResult.nullable().default(null),raidSettlements:z.array(z.object({week:z.number().int(),gold:money,damage:money,items:z.array(z.object({good:z.number().int().nonnegative(),quantity:z.number().int().nonnegative()}))})).max(12).default([]),
 occupations:z.array(z.object({port,nation:z.string(),originalNation:z.string(),capturedAt:time,expiresAt:time,lastDividendDay:z.number().int(),nextRebellionAt:time,rebellionAt:time.nullable()})).max(3).default([]),
 occupationCooldowns:z.record(time).default({}),invasionHostilities:z.array(z.string()).max(12).default([]),occupationRewards:z.array(reward).max(100).default([]),
 siege:z.object({supportFleetIds:z.array(z.string()).max(4).optional(),commandCost:money.optional(),id:z.string(),port,fleetId:z.string(),nation:z.string(),startedAt:time,endsAt:time,chance:z.number().min(0).max(1),reputationProtected:z.boolean().optional(),equipmentBonus:combatChanceBonusSchema.optional(),odds:combatOddsSchema.optional(),supportCount:z.number().int().min(0).max(4).optional(),roll:z.number().min(0).lt(1),command:z.boolean(),rebellion:z.boolean(),ships:z.array(z.string()).max(10)}).nullable().default(null),
 lastSiege:z.object({port,success:z.boolean(),rebellion:z.boolean(),chance:z.number(),finishedAt:time,gold:money,quantity:z.number().int().nonnegative(),insurancePayout:money.optional(),reputationProtected:z.boolean().optional(),equipmentBonus:combatChanceBonusSchema.optional(),odds:combatOddsSchema.optional(),supportCount:z.number().int().min(0).max(4).optional()}).nullable().default(null),
};
