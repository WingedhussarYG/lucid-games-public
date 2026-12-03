import {hasTradeRoute,primeTradeRoute} from './trade';
import {TRADE_ROUTE_API_VERSION,TRADE_ROUTE_BATCH_SIZE,type TradeRouteDistance} from './trade-route-protocol';

type Listener=(error?:string)=>void;
type Job={origin:number;destination:number;priority:number;listeners:Set<Listener>};
type Loader=(destination:number,origins:number[],signal:AbortSignal)=>Promise<TradeRouteDistance[]>;
type Batch={entries:[string,Job][];controller:AbortController;timer?:ReturnType<typeof setTimeout>};
export const TRADE_ROUTE_TIMEOUT=15000;
export const TRADE_ROUTE_ERROR='화물 항로를 계산하지 못했습니다. 다시 시도하세요.';

// Use the same HTTP transport as the rest of the game. Market access must not
// depend on a browser Worker constructor, separate script download or worker CSP.
export async function loadTradeRoutes(destination:number,origins:number[],signal:AbortSignal):Promise<TradeRouteDistance[]>{
 const params=new URLSearchParams({v:String(TRADE_ROUTE_API_VERSION),destination:String(destination),origins:origins.join(',')});
 const response=await fetch(`/api/trade-routes?${params}`,{signal,credentials:'same-origin',headers:{Accept:'application/json'}});
 if(!response.ok)throw Error(`Trade routes HTTP ${response.status}`);
 const result=await response.json() as {version?:unknown;distances?:unknown}|null;
 if(!result||result.version!==TRADE_ROUTE_API_VERSION||!Array.isArray(result.distances))throw Error('Invalid trade route response');
 return result.distances;
}

export function createTradeRouteQueue(loadRoutes:Loader=loadTradeRoutes,timeoutMs=TRADE_ROUTE_TIMEOUT){
 const jobs=new Map<string,Job>();let active:Batch|undefined;
 const stop=(batch:Batch)=>{if(batch.timer)clearTimeout(batch.timer);batch.controller.abort();if(active===batch)active=undefined;};
 function fail(batch:Batch){
  if(active!==batch)return;
  stop(batch);const listeners=new Set<Listener>();
  // A warehouse failure must not discard an unrelated pending cargo sale.
  for(const [key,job] of batch.entries){if(jobs.get(key)!==job)continue;jobs.delete(key);for(const notify of job.listeners)listeners.add(notify);}
  // Stop the rest of a failed subscriber's batch instead of sending hundreds
  // of doomed warehouse requests. Other subscribers keep their pending work.
  for(const [key,job] of jobs){for(const notify of listeners)job.listeners.delete(notify);if(!job.listeners.size)jobs.delete(key);}
  for(const notify of listeners)notify(TRADE_ROUTE_ERROR);pump();
 }
 function pump(){
  if(active||!jobs.size)return;
  const pending=[...jobs.entries()].sort((a,b)=>b[1].priority-a[1].priority),first=pending[0][1];
  const entries=pending.filter(([,job])=>job.destination===first.destination&&job.priority===first.priority).slice(0,TRADE_ROUTE_BATCH_SIZE);
  const batch:Batch={entries,controller:new AbortController()};active=batch;
  batch.timer=setTimeout(()=>fail(batch),timeoutMs);
  Promise.resolve().then(()=>loadRoutes(first.destination,entries.map(([,job])=>job.origin),batch.controller.signal)).then(routes=>{
   if(active!==batch)return;
   if(!Array.isArray(routes)||routes.length!==entries.length||routes.some(route=>!route||typeof route!=='object')){fail(batch);return;}
   const matches=entries.map(([,job])=>routes.find(route=>route.origin===job.origin&&route.destination===job.destination));
   if(matches.some(route=>!route||!Number.isFinite(route.km)||route.km<0)){fail(batch);return;}
   for(const route of matches)primeTradeRoute(route!.origin,route!.destination,route!.km);
   if(entries.some(([,job])=>!hasTradeRoute(job.origin,job.destination))){fail(batch);return;}
   if(batch.timer)clearTimeout(batch.timer);active=undefined;
   for(const [key,job] of entries){if(jobs.get(key)!==job)continue;jobs.delete(key);for(const notify of job.listeners)notify();}
   pump();
  },()=>fail(batch));
 }
 return {
  request(destination:number,origins:readonly number[],notify:Listener,priority=0){
   const keys:string[]=[];
   for(const origin of new Set(origins)){
    if(hasTradeRoute(origin,destination))continue;
    const key=[origin,destination].sort((a,b)=>a-b).join(':');let job=jobs.get(key);
    if(!job){job={origin,destination,priority,listeners:new Set()};jobs.set(key,job);}
    job.priority=Math.max(job.priority,priority);job.listeners.add(notify);keys.push(key);
   }
   if(!keys.length){notify();return()=>{};}
   pump();return()=>{
    for(const key of keys){const job=jobs.get(key);if(!job)continue;job.listeners.delete(notify);if(!job.listeners.size)jobs.delete(key);}
    if(active&&active.entries.every(([key])=>!jobs.has(key)))stop(active);pump();
   };
  },
  dispose(){jobs.clear();if(active)stop(active);},
 };
}
let shared:ReturnType<typeof createTradeRouteQueue>|undefined;
export function requestTradeRoutes(destination:number,origins:readonly number[],notify:Listener,priority=0){shared??=createTradeRouteQueue();return shared.request(destination,origins,notify,priority);}
