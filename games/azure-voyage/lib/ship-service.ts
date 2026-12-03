import {provisionCapacity} from './provisions.ts';
import {shipComplement} from './ships.ts';
import {serviceCost} from './nations.ts';
import {fleetLockReason} from './fleet-availability.ts';
import {equipmentById} from './equipment.ts';
import type {Game} from './game.ts';
import {fleetOfShip,vessel,hullHP,allShipIds,activeFleet,fleetCargo,fleetHas} from './fleets.ts';
import {nationBonus} from './nations.ts';
export function serviceRestriction(s:Game,id:string){if(!allShipIds(s).includes(id))return '보유하지 않은 선박';const f=fleetOfShip(s,id);const lock=fleetLockReason(s,f);if(lock)return lock;if(s.voyage||s.battle||s.exploration)return '입항 후 이용';return '';}
export function hullMaterialCost(s:Game,id:string,damage:number){const h=vessel(s,id);return Math.ceil(Math.max(0,damage)*Math.max(5,h.price*.04/h.hp));}
export function hullRecoveryCost(s:Game,id:string,damage:number){return serviceCost(s,hullMaterialCost(s,id,damage)*(fleetOfShip(s,id)&&fleetHas(s,fleetOfShip(s,id)!,7)?.7:1)*(1-nationBonus(s).repair));}
export const shipRepairQuote=(s:Game,id:string)=>hullRecoveryCost(s,id,vessel(s,id).hp-hullHP(s,id));
// Insurance uses a conservative material basis, excluding avoidable local taxes.
// A player can rearrange mechanics after a loss, so the best crew discount is
// applied to the insurance basis even when that crew member is in reserve.
export function insurableRepairCost(s:Game,id:string){return Math.floor(hullMaterialCost(s,id,vessel(s,id).hp-hullHP(s,id))*.7*(1-nationBonus(s).repair));}
export const provisionUnitCost=(s:Game)=>Math.max(2,Math.round(activeFleet(s).ships.reduce((n,id)=>n+2+Math.max(0,vessel(s,id).tier-1)*.5+(s.shipCrew[id]??shipComplement(vessel(s,id)))/100,0)));
export function innRecoveryQuote(s:Game){
 const f=activeFleet(s),heal=Math.min(vessel(s,s.flagship).hp-s.hp,fleetHas(s,f,4)?vessel(s,s.flagship).hp:20);
 const supply=(Math.min(15,Math.max(0,provisionCapacity(s)-s.food))+Math.min(15,Math.max(0,provisionCapacity(s)-s.water)))*provisionUnitCost(s);return {heal,cost:100+hullRecoveryCost(s,s.flagship,heal)+serviceCost(s,supply)};
}
export function medicineUseQuote(s:Game,pirate:boolean){
 const heal=Math.min(vessel(s,s.flagship).hp-s.hp,pirate?100:50),units=Math.max(1,Math.ceil(hullMaterialCost(s,s.flagship,heal)/(pirate?1200:600)));
 return {heal,units};
}
export const scrapCreditQuote=(s:Game,id:string)=>Math.floor(Math.min(s.shipCosts[id]??vessel(s,id).price,vessel(s,id).price)*.2*hullHP(s,id)/vessel(s,id).hp);

export function disposalRestriction(s:Game,id:string){const reason=serviceRestriction(s,id);if(reason)return reason;if(id===s.flagship)return '기함 변경 후 처분 가능';const f=fleetOfShip(s,id);if(f?.id===s.activeFleet&&s.cargo.reduce((a,b)=>a+b,0)>fleetCargo(s,{...f,ships:f.ships.filter(x=>x!==id)}))return '처분 후 적재 공간 부족';return '';}
export function disposalQuote(s:Game,id:string,scrap=false){const h=vessel(s,id),condition=hullHP(s,id)/h.hp,sale=Math.floor(Math.min(s.shipCosts[id]??h.price,h.price)*.55*(.4+.6*condition));return scrap?Math.floor(sale*.3):sale;}
export function disposeShip(s:Game,id:string,scrap:boolean){const reason=disposalRestriction(s,id);if(reason)throw Error(reason);if(scrap)s.scrapCreditDucats=Math.min(9e12,s.scrapCreditDucats+scrapCreditQuote(s,id));const refund=disposalQuote(s,id,scrap),f=fleetOfShip(s,id);if(f){f.ships=f.ships.filter(x=>x!==id);if(f.flagship===id)f.flagship=f.ships[0]??null;}for(const sailor of s.crew)if(s.crewPosts[sailor]===id)s.crewPosts[sailor]='reserve';if(id==='legacy')s.legacyRetired=true;else s.ownedHulls=s.ownedHulls.filter(x=>x!==id);delete s.shipHP[id];delete s.shipCrew[id];delete s.shipPorts[id];delete s.shipNames[id];delete s.shipCosts[id];for(const part of Object.values(s.shipParts[id]??{}))s.partLocker[part]=(s.partLocker[part]||0)+1;delete s.shipParts[id];delete s.shipCommanders[id];for(const admiral of s.ownedAdmirals)if(s.admiralPosts[admiral]===id)s.admiralPosts[admiral]='reserve';s.gold=Math.min(9e12,s.gold+refund);return refund;}
