import {serviceCost} from './nations.ts';
import {z} from 'zod';
import type {Game} from './game.ts';
import {hullById} from './ships.ts';
import {canonicalPort,ports} from './world.ts';
import {courtRank} from './courts.ts';
import {geoKm} from './sea-route.ts';

export const constructionSchema=z.object({id:z.string().min(1).max(100),hullId:z.string().refine(id=>!!hullById(id)),port:z.number().int().min(0).max(ports.length-1),startedAt:z.number().int().nonnegative(),readyAt:z.number().int().nonnegative(),durationMs:z.number().int().nonnegative(),pricePaid:z.number().int().nonnegative()});
export type Construction=z.infer<typeof constructionSchema>;
export const constructionFields={scrapCredits:z.number().int().nonnegative().default(0),constructionVersion:z.literal(2).default(2),constructions:z.array(constructionSchema).max(50).default([]),shipNames:z.record(z.string().trim().min(1).max(24)).default({})};
export function migrateConstruction(v:Record<string,any>){
 if(v.constructionVersion!==2){
  const c=v.construction;
  v.constructions=c?[{...c,id:`legacy-${c.startedAt}-${c.port}`,port:canonicalPort(c.port),durationMs:Math.max(1,c.readyAt-c.startedAt),pricePaid:hullById(c.hullId)?.price??0}]:v.constructions??[];
  v.constructionVersion=2;
 }
 delete v.construction;return v;
}
export const constructionSlots=(s:Pick<Game,'royalMerit'>)=>Math.min(4,1+Math.floor(Math.max(0,courtRank(s)-1)/3));
export const buildingCount=(s:Pick<Game,'constructions'>,now:number)=>s.constructions.filter(c=>c.readyAt>now).length;
export function deliveryFee(c:Construction,to:number,s?:Game){
 if(c.port===to)return 0;
 const a=ports[c.port],b=ports[to],km=geoKm([a.lon,a.lat],[b.lon,b.lat]);
 const base=Math.max(100,Math.ceil((hullById(c.hullId)?.price??c.pricePaid)*Math.min(.30,.02+km/100000)));return s?serviceCost(s,base,to):base;
}
export function expediteQuote(c:Construction,now:number,mode:'half'|'finish'='half',s?:Game){
 const remaining=Math.max(0,c.readyAt-now),savedMs=mode==='finish'?remaining:Math.ceil(remaining/2);
 const base=remaining?Math.max(100,Math.ceil(c.pricePaid*.6*savedMs/Math.max(1,c.durationMs))):0;return {savedMs,cost:s?serviceCost(s,base):base};
}
