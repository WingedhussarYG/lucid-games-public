import type {Game,Action} from './game.ts';
import type {database} from './storage.ts';
import {SEA_ROUTE_VERSION} from './sea-route.ts';
import {hasTradeRoute,primeTradeRoute,tradeRouteKm} from './trade.ts';
import {ports} from './world.ts';
import {products,culturalTradeBan} from './commodities.ts';
import {marketItem} from './market-stock.ts';
import {TRADE_ROUTE_BATCH_SIZE} from './trade-route-protocol.ts';

type Database=ReturnType<typeof database>;
type RouteRow={origin:number;destination:number;km:number};

/** Distances survive Worker restarts. Never accept a client-supplied distance. */
export async function prepareStoredTradeRoutes(db:Database,destination:number,origins:number[],persistRequested=false){
 const unique=[...new Set(origins)];
 if(unique.some(origin=>!hasTradeRoute(origin,destination))){
  const saved=await db.prepare('SELECT origin,destination,km FROM trade_routes WHERE version=? AND (origin=? OR destination=?)').bind(SEA_ROUTE_VERSION,destination,destination).all<RouteRow>();
  for(const row of saved.results)primeTradeRoute(row.origin,row.destination,row.km);
 }
 const missing=unique.filter(origin=>!hasTradeRoute(origin,destination));
 const preparing=missing.slice(0,TRADE_ROUTE_BATCH_SIZE);
 for(const origin of preparing)tradeRouteKm(origin,destination);
 // The public endpoint persists even warm-cache hits. A different Worker can
 // then settle the sale without calculating these same routes again.
 for(const origin of persistRequested?unique.filter(origin=>hasTradeRoute(origin,destination)):preparing){
  const km=tradeRouteKm(origin,destination),a=Math.min(origin,destination),b=Math.max(origin,destination);
  await db.prepare('INSERT INTO trade_routes (version,origin,destination,km) VALUES (?,?,?,?) ON CONFLICT(version,origin,destination) DO NOTHING').bind(SEA_ROUTE_VERSION,a,b,km).run();
 }
 return unique.every(origin=>hasTradeRoute(origin,destination));
}

/** Only routes used by this transaction may delay it. Supplies, recruitment,
 * sailing, investments and ordinary reads never price the whole warehouse. */
export function actionTradeRouteOrigins(s:Game,a:Action){
 const origins=new Set<number>();
 const collect=(rows:{port:number;qty:number;location?:number}[],left:number,warehouse=false)=>{
  for(const row of rows){if(left<=0)break;const qty=Math.min(left,row.qty);if(qty<=0)continue;left-=qty;const origin=warehouse?row.location??s.port:row.port;if(origin!==s.port)origins.add(origin);}
 };
 if(a.type==='sellCargo'){
  for(const [good,qty] of s.cargo.entries()){
   if(!qty||culturalTradeBan(ports[s.port],good)||products[good].sandboxOnly&&!s.sandbox)continue;
   collect(s.cargoLots[good]??[],Math.min(qty,marketItem(s,good).demand));
  }
 }else if(a.type==='trade'&&a.mode==='sell')collect(s.cargoLots[a.index??0]??[],a.qty??1);
 else if(a.type==='negotiate'&&a.mode==='accept'&&s.negotiation?.sell)collect(s.cargoLots[s.negotiation.good]??[],s.negotiation.qty);
 else if(a.type==='warehouse'&&a.mode!=='deposit')collect(s.warehouseLots[a.index??0]??[],a.qty??1,true);
 return [...origins];
}
