'use client';
import {useEffect,useState,type ReactNode} from 'react';
import type {Game} from '@/lib/game';
import {hydrateCargoNavigation} from '@/lib/cargo-navigation';
import {hasTradeRoute} from '@/lib/trade';
import {requestTradeRoutes} from '@/lib/trade-route-client';
import {useUiLocale} from '@/components/i18n/locale-provider';
export function cargoRouteOrigins(s:Game){hydrateCargoNavigation(s);return [...new Set(Object.values(s.cargoLots).flatMap(lots=>lots.filter(l=>l.qty>0).map(l=>l.port)))].filter(origin=>origin!==s.port).sort((a,b)=>a-b);}
export function warehouseRouteOrigins(s:Game){hydrateCargoNavigation(s);return [...new Set(Object.values(s.warehouseLots).flatMap(lots=>lots.filter(l=>l.qty>0).map(l=>l.location??s.port)))].filter(origin=>origin!==s.port).sort((a,b)=>a-b);}
export function marketRouteOrigins(s:Game){return [...new Set([...cargoRouteOrigins(s),...warehouseRouteOrigins(s)])].sort((a,b)=>a-b);}
export function useTradeRoutes(destination:number,origins:number[],priority=0){
 const key=`${destination}:${origins.join(',')}`,[retry,setRetry]=useState(0),[,refresh]=useState(0),[failure,setFailure]=useState({key:'',message:''});
 const missing=origins.filter(origin=>!hasTradeRoute(origin,destination));
 useEffect(()=>{
  setFailure({key,message:''});if(!missing.length)return;
  return requestTradeRoutes(destination,missing,error=>{if(error)setFailure({key,message:error});refresh(v=>v+1);},priority);
 },[key,retry,priority]);
 return {ready:!missing.length,error:failure.key===key?failure.message:'',done:origins.length-missing.length,total:origins.length,retry:()=>setRetry(v=>v+1)};
}
export function TradeRouteStatus({state}:{state:ReturnType<typeof useTradeRoutes>}){
 const {t,m}=useUiLocale();return state.error?<div className="notice" role="alert"><p>{t(state.error)}</p><button onClick={state.retry}>{t('다시 시도')}</button></div>:<p className="notice" role="status" aria-live="polite">{m('화물 항로 계산 중 · {0}/{1}',[state.done,state.total])}</p>;
}
export function TradeRouteReady({s,origins=marketRouteOrigins(s),children}:{s:Game;origins?:number[];children:ReactNode}){
 const state=useTradeRoutes(s.port,origins);return state.ready?<>{children}</>:<TradeRouteStatus state={state}/>;
}
