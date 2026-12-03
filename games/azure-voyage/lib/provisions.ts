import {shipPartBonuses} from './equipment.ts';
import {hullById,legacyHull,shipComplement} from './ships.ts';
import type {Game} from './game.ts';

export const PROVISION_VERSION=3;
type SupplyState=Pick<Game,'level'|'flagship'|'activeFleet'|'fleets'|'shipCrew'> & Partial<Pick<Game,'shipParts'>>;
// Supplies are fleet-days, not cargo units: each ship must support the whole voyage.
// Reserve/dispatched ships never add endurance to the fleet under direct command.
export function provisionCapacity(s:SupplyState){
 const ships=s.fleets?.find(f=>f.id===s.activeFleet)?.ships??[s.flagship??'legacy'];
 return Math.floor((ships.length?ships:['legacy']).reduce((n,id)=>n+shipProvisionCapacity(s,id),0)/Math.max(1,ships.length));
}
export function normalizeProvisions(v:Record<string,any>){
 if(v.provisionVersion!==PROVISION_VERSION&&v.voyage)v.voyage={...v.voyage,provisionGrace:true};
 v.provisionVersion=PROVISION_VERSION;
 const limit=provisionCapacity(v as Game);
 if(!v.voyage?.provisionGrace){
  if(typeof v.food==='number')v.food=Math.min(limit,v.food);
  if(typeof v.water==='number')v.water=Math.min(limit,v.water);
 }
 v.supplies=Math.min(v.food,v.water);
 return v;
}

// Berths vacated by ordinary crew become extra provision storage. One fleet-day
// still consumes one food and one water; officers do not consume crew berths.
export function shipProvisionCapacity(s:Pick<Game,'level'|'shipCrew'> & Partial<Pick<Game,'shipParts'>>,id:string){
 const h=id==='legacy'?legacyHull(s.level??1):hullById(id);if(!h)return 8;
 const full=shipComplement(h),aboard=Math.min(full,s.shipCrew?.[id]??full);
 const base=Math.ceil(h.provisions*(1+shipPartBonuses(s,id).provisions));return Math.min(100,base+Math.floor(base*(1-aboard/full)));
}
