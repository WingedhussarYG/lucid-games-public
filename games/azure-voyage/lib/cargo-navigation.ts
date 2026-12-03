import {z} from 'zod';
import type {Game} from './game.ts';
import {SEA_ROUTE_VERSION} from './sea-route.ts';
import {ports} from './world.ts';
import {primeTradeRoute,cachedTradeRouteKm} from './trade.ts';

export const cargoNavigationFields={cargoNavigation:z.object({version:z.number().int(),destinations:z.record(z.record(z.number().int().nonnegative()))}).optional()};
export function cargoNavigationOrigins(s:Game){return [...new Set([
 ...Object.values(s.cargoLots).flatMap(rows=>rows.filter(l=>l.qty>0).map(l=>l.port)),
 ...Object.values(s.warehouseLots).flatMap(rows=>rows.filter(l=>l.qty>0).map(l=>l.location??s.port)),
])].filter(id=>!!ports[id]);}
/** Carry already verified distances, without doing geography work during a
 * save. A warehouse can contain goods from every port in the world. Missing
 * routes are prepared by the bounded route endpoint and stored separately. */
export function prepareCargoNavigation(s:Game){
 const old=s.cargoNavigation?.version===SEA_ROUTE_VERSION?s.cargoNavigation.destinations:{};
 const destinations:Record<string,Record<string,number>>={};
 for(const to of new Set([s.port,...(s.voyage?[s.voyage.to]:[])])){
  const rows:Record<string,number>={};
  for(const from of cargoNavigationOrigins(s)){
   const km=old[to]?.[from]??cachedTradeRouteKm(from,to);
   if(km!==undefined)rows[from]=km;
  }
  destinations[to]=rows;
 }
 s.cargoNavigation={version:SEA_ROUTE_VERSION,destinations};
}
/** Hydrate before React sees the new destination; no effect/render race. */
export function hydrateCargoNavigation(s:Game){
 if(s.cargoNavigation?.version!==SEA_ROUTE_VERSION)return;
 for(const [to,rows] of Object.entries(s.cargoNavigation.destinations))for(const [from,km] of Object.entries(rows))primeTradeRoute(+from,+to,km);
}
