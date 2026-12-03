import {ports} from '@/lib/world';
import {tradeRouteKm} from '@/lib/trade';
import {database} from '@/lib/storage';
import {prepareStoredTradeRoutes} from '@/lib/trade-route-store';
import {TRADE_ROUTE_API_VERSION,TRADE_ROUTE_BATCH_SIZE} from '@/lib/trade-route-protocol';

export const dynamic='force-dynamic';
const invalid=()=>Response.json({error:'INVALID_ROUTE_REQUEST'},{status:400,headers:{'Cache-Control':'no-store'}});
const portId=(value:string|null)=>value!==null&&/^(0|[1-9]\d*)$/.test(value)&&!!ports[Number(value)];

export async function GET(request:Request){
 const params=new URL(request.url).searchParams,destination=params.get('destination'),origins=params.get('origins')?.split(',')??[];
 if(params.get('v')!==String(TRADE_ROUTE_API_VERSION)||!portId(destination)||!origins.length||origins.length>TRADE_ROUTE_BATCH_SIZE||origins.some(origin=>!portId(origin)))return invalid();
 const to=Number(destination),from=[...new Set(origins.map(Number))];
 try{
  await prepareStoredTradeRoutes(database(),to,from,true);
  const distances=from.map(origin=>({origin,destination:to,km:tradeRouteKm(origin,to)}));
  return Response.json({version:TRADE_ROUTE_API_VERSION,distances},{headers:{'Cache-Control':'public, max-age=3600','X-Content-Type-Options':'nosniff'}});
 }catch(error){
  console.error('trade_route_request_failed',{destination:to,origins:from,message:error instanceof Error?error.message:String(error)});
  return Response.json({error:'ROUTE_CALCULATION_FAILED'},{status:503,headers:{'Cache-Control':'no-store'}});
 }
}
