import {hullById,hullDesignId,legacyHull,priorShipStats,shipComplement} from './ships.ts';
export const SHIP_CATALOG_VERSION=3;
const oldestHP:Record<string,number>={'legendary-copper-meridian':560,'legendary-ivory-delta':680,'legendary-queen-annes-revenge':620,'legendary-saffron-ferry':710,'legendary-cedar-basin':760};
export function migrateShipCatalog(v:Record<string,any>){
 if(v.shipCatalogVersion===SHIP_CATALOG_VERSION)return v;
 v.shipHP??={};v.shipCrew??={};
 for(const id of [...(v.legacyRetired?[]:['legacy']),...(v.ownedHulls??[])]){
  const h=id==='legacy'?legacyHull(v.level??1):hullById(id);if(!h)continue;
  const prior=id==='legacy'?{hp:80+(v.level??1)*20,crew:[0,24,32,120,180,210][v.level??1]}:priorShipStats[hullDesignId(id)];if(!prior)continue;
  const oldHP=v.shipCatalogVersion!==2&&oldestHP[hullDesignId(id)]||prior.hp,saved=id===v.flagship?v.hp:v.shipHP[id];
  v.shipHP[id]=Math.max(1,Math.round(h.hp*Math.min(1,Math.max(0,(typeof saved==='number'?saved:oldHP)/oldHP))));if(id===v.flagship)v.hp=v.shipHP[id];
  if(typeof v.shipCrew[id]==='number')v.shipCrew[id]=Math.round(shipComplement(h)*Math.min(1,v.shipCrew[id]/prior.crew));
 }
 if(v.voyage)v.voyage.provisionGrace=true;v.shipCatalogVersion=SHIP_CATALOG_VERSION;return v;
}
