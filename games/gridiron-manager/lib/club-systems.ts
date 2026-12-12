// One place where the save schema and the calendar meet the market / scouting / development / AI planning systems
// (MK-02 trade talks, SC-01/02 reports, DV-02/03 development, HR-01 promises, AI-01 club plans). saves.ts spreads
// clubSystemsShape into its schema; game.ts calls clubSystemsDay once per calendar day.
import {z} from 'zod';
import type {Game} from './football-types';
import {tradeTalksSchema,processTradeTalks} from './trade-talks';
import {scoutingSchema} from './scouting';
import {developmentSchema,developmentDay,resetSeason} from './development';
import {promisesSchema,promisesDay} from './promises';
import {aiExtensions,ensurePlans} from './ai-plans';
const range=z.number().finite();
const plan=z.object({club:z.string().max(150),made:z.string().max(10),years:z.number().int().min(1).max(5),goal:z.enum(['title','contend','mid','survive','develop']),targetLevel:range,
 needs:z.array(z.object({role:z.string().max(10),when:z.union([z.literal(0),z.literal(1),z.literal(2)]),why:z.enum(['age','contract','quality','depth']),priority:range})).max(8),
 sell:z.array(z.string().max(150)).max(4),renew:z.array(z.string().max(150)).max(6),wageRoom:range,transferBudget:range,minAge:range,maxAge:range});
export const clubSystemsShape={tradeTalks:tradeTalksSchema.optional(),scouting:scoutingSchema.optional(),development:developmentSchema.optional(),promises:promisesSchema.optional(),clubPlans:z.record(plan).optional(),aiRenewed:z.number().int().min(0).max(9999).optional()};
/** Calendar day: after the free-agent answers and before games are simulated. */
export function clubSystemsDay(g:Game){
 processTradeTalks(g);
 developmentDay(g);
 promisesDay(g);
 if(g.teams.some(t=>t.league==='AGL')){ensurePlans(g);aiExtensions(g);}
}
/** Season rollover (newSeason): fresh per-season growth totals; plans are rebuilt for the new roster. */
export function clubSystemsSeason(g:Game){resetSeason(g);g.clubPlans={};ensurePlans(g);}
