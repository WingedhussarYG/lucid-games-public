import {z} from 'zod';
import type {Game} from './game.ts';
import {ports} from './world.ts';
import {tradeRouteKm,addLot,type CargoLot} from './trade.ts';
import {serviceCost} from './nations.ts';
const shipmentLot=z.object({port:z.number().int(),qty:z.number().int().positive(),paid:z.number().nonnegative()});
export const shippingFields={warehouseShipments:z.array(z.object({id:z.string(),good:z.number().int().nonnegative(),to:z.number().int(),lots:z.array(shipmentLot).max(ports.length*ports.length),cost:z.number().int().nonnegative(),startedAt:z.number().nonnegative(),readyAt:z.number().nonnegative()})).max(30).default([])};
export function warehouseTransferQuote(s:Game,good:number,qty:number){
 let left=Math.max(0,qty),cost=0,seconds=0,remote=0;const rows:CargoLot[]=[];
 for(const lot of s.warehouseLots[good]??[]){const n=Math.min(left,lot.qty);if(!n)break;left-=n;const from=lot.location??s.port;if(from===s.port)continue;
  const km=tradeRouteKm(from,s.port),paid=lot.paid*n/lot.qty,value=Math.max(paid,ports[from].goods[good]*n);
  cost+=Math.ceil(value*Math.min(.65,.04+km/100000));seconds=Math.max(seconds,Math.min(7200,Math.max(60,Math.ceil(km/300)*10)));remote+=n;rows.push({...lot,qty:n,paid});
 }
 return {remote,local:Math.max(0,qty-remote-left),cost:remote?serviceCost(s,cost):0,seconds,lots:rows};
}
export function orderWarehouseShipment(s:Game,good:number,qty:number,now:number){
 const q=warehouseTransferQuote(s,good,qty);if(!q.remote)return null;if(s.warehouseShipments.length>=30)throw Error('진행 중인 원격 운송은 최대 30건입니다.');if(s.gold<q.cost)throw Error('원격 운송료가 부족합니다.');
 for(const selected of q.lots){const source=(s.warehouseLots[good]??[]).find(l=>l.port===selected.port&&l.location===selected.location)!;source.qty-=selected.qty;source.paid=Math.max(0,source.paid-selected.paid);}
 s.warehouseLots[good]=(s.warehouseLots[good]??[]).filter(l=>l.qty>0);s.warehouse[good]-=q.remote;s.gold-=q.cost;
 s.warehouseShipments.push({id:crypto.randomUUID(),good,to:s.port,lots:q.lots.map(({port,qty,paid})=>({port,qty,paid})),cost:q.cost,startedAt:now,readyAt:now+q.seconds*1000});
 return q;
}
export function settleWarehouseShipments(s:Game,now:number){
 const arrived=s.warehouseShipments.filter(x=>x.readyAt<=now);s.warehouseShipments=s.warehouseShipments.filter(x=>x.readyAt>now);
 for(const shipment of arrived){const count=shipment.lots.reduce((n,l)=>n+l.qty,0);s.warehouse[shipment.good]+=count;for(const lot of shipment.lots)addLot(s.warehouseLots,shipment.good,lot.port,lot.qty,lot.paid,shipment.to);s.log=[`${s.day}일 · ${ports[shipment.to].name} 창고에 원격 화물 ${count}개 도착.`,...s.log].slice(0,40);}
}
