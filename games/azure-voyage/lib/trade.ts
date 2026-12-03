import {strategyPriceFactor,recordStrategyTrade} from './grand-strategy-effects.ts';
import {tariffAllowance,consumeTariffAllowance} from './royal-rewards.ts';
import {tradeRegion} from './trade-regions.ts';
import {marketItem,settleMarket} from './market-stock.ts';
import {z} from 'zod';
import {goods,products,baseValues,marketGoods,culturalTradeBan} from './commodities.ts';
import {ports,sailors,admirals} from './world.ts';
import {oceanRoute} from './sea-route.ts';
import {tariffs,changeReputation,portNation,nationBonus} from './nations.ts';
import {activeFleet,fleetCargo} from './fleets.ts';
import {aboardPeople,personData} from './personnel.ts';
import {fleetLanguage} from './languages.ts';
import {fleetEquipmentBonus} from './equipment.ts';
import {availableGoods} from './economy.ts';
import type {Game,Action} from './game.ts';
const lot=z.object({location:z.number().int().min(0).max(ports.length-1).optional(),port:z.number().int().min(0).max(ports.length-1),qty:z.number().int().positive().max(Number.MAX_SAFE_INTEGER),paid:z.number().nonnegative().max(Number.MAX_SAFE_INTEGER)});
export type CargoLot=z.infer<typeof lot>;
export const tradeFields={tradeVersion:z.literal(1).default(1),cargoLots:z.record(z.array(lot).max(ports.length)).default({}),warehouseLots:z.record(z.array(lot).max(ports.length*ports.length)).default({}),negotiation:z.object({id:z.string().max(80),port:z.number().int(),good:z.number().int().min(0).max(goods.length-1),qty:z.number().int().min(1).max(100000),sell:z.boolean(),baseTotal:z.number().int().positive(),taxFreeBase:z.number().int().positive().optional(),discount:z.number().min(0).max(.12),round:z.number().int().min(0).max(4),limit:z.number().int().min(1).max(4),success:z.number().min(0).max(1),repeat:z.number().min(0).max(1),canTry:z.boolean(),message:z.string().max(200)}).nullable().default(null)};
export function addLot(lots:Record<string,CargoLot[]>,i:number,port:number,qty:number,paid=0,location?:number){if(qty<=0)return;const list=lots[i]??=[],same=list.find(l=>l.port===port&&l.location===location);if(same){same.qty+=qty;same.paid+=paid;}else list.push({port,qty,paid,...(location!==undefined?{location}:{})});lots[i]=list;}
export function takeLots(lots:Record<string,CargoLot[]>,i:number,qty:number){const out:CargoLot[]=[],left:CargoLot[]=[];for(const l of lots[i]??[]){const n=Math.min(qty,l.qty);if(n>0){out.push({...l,qty:n,paid:l.paid*n/l.qty});qty-=n;}if(l.qty>n)left.push({...l,qty:l.qty-n,paid:l.paid*(l.qty-n)/l.qty});}lots[i]=left;return out;}
export function reconcileLots(v:Record<string,any>){v.tradeVersion=1;v.cargoLots??={};v.warehouseLots??={};for(const [key,listKey,costKey]of [['cargo','cargoLots','costs'],['warehouse','warehouseLots','']] as const){for(let i=0;i<goods.length;i++){const count=v[key]?.[i]??0,rows=v[listKey][i]??[],total=rows.reduce((n:number,l:CargoLot)=>n+l.qty,0);if(total>count)takeLots(v[listKey],i,total-count);else if(total<count)addLot(v[listKey],i,v.port??0,count-total,costKey?Math.max(0,(v[costKey]?.[i]??0)-rows.reduce((n:number,l:CargoLot)=>n+l.paid,0)):0);}}return v;}
const distances=new Map<string,number>();
const distanceKey=(a:number,b:number)=>[a,b].sort((x,y)=>x-y).join(':');
export const hasTradeRoute=(origin:number,destination:number)=>origin===destination||distances.has(distanceKey(origin,destination));
export const cachedTradeRouteKm=(origin:number,destination:number)=>origin===destination?0:distances.get(distanceKey(origin,destination));
export function primeTradeRoute(origin:number,destination:number,km:number){if(ports[origin]&&ports[destination]&&Number.isFinite(km)&&km>=0){if(distances.size>=2000)distances.delete(distances.keys().next().value!);distances.set(distanceKey(origin,destination),km);}}
export function tradeRouteKm(origin:number,destination:number){if(origin===destination)return 0;const key=[origin,destination].sort((a,b)=>a-b).join(':');if(distances.has(key))return distances.get(key)!;const a=ports[origin],b=ports[destination],km=oceanRoute([a.lon,a.lat],[b.lon,b.lat],false).km;primeTradeRoute(origin,destination,km);return km;}
function standardQuote(s:Game,i:number,sell:boolean,taxRate=tariffs(s).rate){const officers=s.crew.filter(id=>activeFleet(s).ships.includes(s.crewPosts[id]??s.flagship)),merchant=officers.some(id=>sailors[id]?.effect===1),discount=admirals[s.admiral??-1]?.buyDiscount??0;return Math.max(1,Math.round(ports[s.port].goods[i]*strategyPriceFactor(s,s.port)*(1+Math.sin(Math.floor(s.day/5)+s.port+i)*.08)*(sell?(.9+(merchant?.03:0))*(1-taxRate):1.05*(1+taxRate)*(1-discount))));}
export function saleUnit(s:Game,i:number,origin:number,paid:number,discount=0,taxRate=tariffs(s).rate){const km=tradeRouteKm(origin,s.port),a=tradeRegion(ports[origin]),b=tradeRegion(ports[s.port]),pacific=(a==='카리브'&&['중국','일본','조선','해양 동남아','대륙 동남아'].includes(b))||(b==='카리브'&&['중국','일본','조선','해양 동남아','대륙 동남아'].includes(a));let value=standardQuote(s,i,true,taxRate)*(1+km/14000)*(pacific?1.35:1);if(a!==b&&['중국','일본','조선'].includes(a)&&['중국','일본','조선'].includes(b)&&paid>0)value=paid*(1.015+Math.min(.015,km/150000));value*=1+nationBonus(s).trade;if(origin===s.port&&paid>0)value=Math.min(value,paid*.9);value*=1+discount;if(origin===s.port&&paid>0)value=Math.min(value,paid*.9);return Math.max(0,Math.floor(value));}
export function saleTotal(s:Game,i:number,qty:number,discount=0,taxRate=tariffs(s).rate){let left=qty,total=0;for(const l of s.cargoLots[i]??[]){const n=Math.min(left,l.qty);total+=n*saleUnit(s,i,l.port,l.paid/l.qty,discount,taxRate);left-=n;if(!left)break;}return total+left*saleUnit(s,i,s.port,s.cargo[i]?s.costs[i]/s.cargo[i]:0,discount,taxRate);}
export function marketPrice(s:Game,i:number,sell=false){return sell?s.cargo[i]?Math.floor(saleTotal(s,i,s.cargo[i])/s.cargo[i]):saleUnit(s,i,s.port,standardQuote(s,i,false)):standardQuote(s,i,false);}
export function tradeSettlementQuote(s:Game,i:number,qty:number,sell:boolean,discount=0,now=Date.now(),base?:number,taxFreeBase?:number){
 const taxable=base??(sell?saleTotal(s,i,qty):standardQuote(s,i,false)*qty),free=taxFreeBase??(sell?saleTotal(s,i,qty,0,0):standardQuote(s,i,false,0)*qty);
 const discounted=(n:number)=>sell?Math.floor(n*(1+discount)):qty?Math.max(1,Math.ceil(n*(1-discount))):0;
 const gross=discounted(taxable),difference=Math.max(0,sell?discounted(free)-gross:gross-discounted(free));
 const allowance=Math.min(difference,tariffAllowance(s,now));let total=gross+(sell?allowance:-allowance);if(sell){const finalCap=saleTotal(s,i,qty,discount,0);total=Math.min(total,finalCap);}const waived=sell?Math.max(0,total-Math.min(gross,total)):allowance;return {total,waived,taxable:gross,freeBase:free};
}
export function affordableTradeQuantity(s:Game,i:number,limit:number,now=Date.now()){
 let low=0,high=Math.max(0,Math.floor(limit));while(low<high){const mid=Math.ceil((low+high)/2);if(tradeSettlementQuote(s,i,mid,false,0,now).total<=s.gold)low=mid;else high=mid-1;}return low;
}
export function negotiationSkills(ref:string){const p=personData(ref);if(!p)return {general:0,categories:{} as Record<string,number>,goods:{} as Record<string,number>};const merchant=/교역|상인|회계|보급|협상/.test(p.role),home='start' in p?Number(p.start):ports.find(x=>('ports' in p?p.ports:[]).includes(x.name))?.id??0,local=marketGoods(ports[home]),categories:Record<string,number>={},items:Record<string,number>={};if(merchant||p.kind==='admiral'||p.index%3===0){const first=products[local[p.index%local.length]].category;categories[first]=merchant?38:18;if(merchant)categories[products[local[(p.index+2)%local.length]].category]=28;}if(p.kind==='sailor'&&p.index%4===0||merchant)items[local[(p.index+1)%local.length]]=merchant?34:20;const general=p.kind==='admiral'?[0,1,12].includes(p.index)?26:0:[1,17,43,56].includes(p.index)?24:0;return {general,categories,goods:items};}
export function negotiationOdds(s:Game,i:number){const people=aboardPeople(s,activeFleet(s).ships),skills=people.map(negotiationSkills),total=skills.reduce((n,x)=>n+x.general+(x.categories[products[i].category]||0)*.8+(x.goods[i]||0),0),language=fleetLanguage(s).level,gear=fleetEquipmentBonus(s).negotiation;return {offer:Math.min(.65,.1+language*.025+total/1500+gear),success:Math.min(.92,.35+language*.08+total/1800+gear),repeat:Math.min(.6,.12+language*.025+total/2500),contributors:people.filter(ref=>{const x=negotiationSkills(ref);return x.general||x.categories[products[i].category]||x.goods[i];}),language};}
function validateTrade(s:Game,i:number,qty:number,sell:boolean){if(!products[i]||!Number.isInteger(qty)||qty<1||qty>100000)throw Error('교역품과 거래 수량을 확인하세요.');if(products[i].sandboxOnly&&!s.sandbox)throw Error('샌드박스 전용 교역품입니다.');const ban=culturalTradeBan(ports[s.port],i);if(ban)throw Error(ban);const inventory=marketItem(s,i);if(!sell&&qty>inventory.stock)throw Error('교역소 재고가 부족합니다. 재입고를 기다리세요.');if(sell){if(qty>inventory.demand)throw Error('교역소 매입 가능 수량을 초과했습니다. 시장 갱신을 기다리세요.');if(s.cargo[i]<qty)throw Error('보유 수량이 부족합니다.');}else{if(!availableGoods(s).includes(i))throw Error('현지 미생산 또는 해금되지 않은 교역품입니다.');if(s.cargo.reduce((a,b)=>a+b,0)+qty>fleetCargo(s))throw Error('함대 적재 공간이 부족합니다.');}}
function executeTrade(s:Game,i:number,qty:number,sell:boolean,base:number,discount=0,now=Date.now(),taxFreeBase?:number){validateTrade(s,i,qty,sell);const quote=tradeSettlementQuote(s,i,qty,sell,discount,now,base,taxFreeBase),total=quote.total;if(!sell&&s.gold<total)throw Error('두카트가 부족합니다.');consumeTariffAllowance(s,quote.waived,now);if(sell){const lots=takeLots(s.cargoLots,i,qty),basis=lots.reduce((n,l)=>n+l.paid,0);s.cargo[i]-=qty;s.costs[i]=s.cargo[i]?Math.max(0,s.costs[i]-basis):0;s.gold=Math.min(9e12,s.gold+total);s.profit=Math.min(1e9,s.profit+Math.max(0,Math.floor(total-basis)));s.xp=Math.min(1e9,s.xp+qty);}else{s.gold-=total;s.cargo[i]+=qty;s.costs[i]+=total;addLot(s.cargoLots,i,s.port,qty,total);}settleMarket(s,i,qty,sell,now);recordStrategyTrade(s,s.port,qty,sell,Math.max(0,sell?Math.floor(quote.freeBase*(1+discount))-total:total-Math.ceil(quote.freeBase*(1-discount))));s.tradeVolume=Math.min(1e9,s.tradeVolume+total);changeReputation(s,portNation(s.port,s),Math.max(1,Math.min(40,Math.floor(total/500))),'항구 교역');return `${goods[i]} ${qty}개 ${sell?'판매':'구매'} · ${total.toLocaleString()} D${discount?` · 협상 ${Number((discount*100).toFixed(2))}% 반영`:''}${quote.waived?` · 관세 ${quote.waived.toLocaleString()} D 면제`:''}.`;}
export function beginTrade(s:Game,a:Action,rng:()=>number,now:number){if(s.negotiation)throw Error('진행 중인 협상을 먼저 마치세요.');const i=a.index??0,qty=a.qty??1;if(a.mode&&a.mode!=='buy'&&a.mode!=='sell')throw Error('거래 방식을 확인하세요.');const sell=a.mode==='sell';validateTrade(s,i,qty,sell);const odds=negotiationOdds(s,i),base=sell?saleTotal(s,i,qty):standardQuote(s,i,false)*qty,quote=tradeSettlementQuote(s,i,qty,sell,0,now,base);if(!sell&&s.gold<quote.total)throw Error('두카트가 부족합니다.');const item=marketItem(s,i),talkKey=sell?'sellTalk':'buyTalk',canOffer=!item[talkKey];item[talkKey]=true;if(canOffer&&rng()<odds.offer){s.negotiation={id:`deal-${now}`,port:s.port,good:i,qty,sell,baseTotal:base,taxFreeBase:quote.freeBase,discount:0,round:0,limit:1+Math.min(3,Math.floor(rng()*4)),success:odds.success,repeat:odds.repeat,canTry:true,message:'상인이 가격 협상을 제안했습니다. 현재 가격에 거래하거나 조건을 더 제안할 수 있습니다.'};return `${goods[i]} 거래 · 가격 협상 제안.`;}return executeTrade(s,i,qty,sell,base,0,now);}
function settleBulkSale(s:Game,now:number){
 const items:{good:number;qty:number;total:number}[]=[];
 for(let good=0;good<goods.length;good++){
  if(!s.cargo[good]||culturalTradeBan(ports[s.port],good)||products[good].sandboxOnly&&!s.sandbox)continue;
  const qty=Math.min(s.cargo[good],marketItem(s,good).demand);if(qty<=0)continue;
  const total=tradeSettlementQuote(s,good,qty,true,0,now).total;
  // Use the normal settlement path in stable item order. This consumes shared
  // tariff allowances once and preserves lot costs, demand and reputation.
  marketItem(s,good).sellTalk=true;executeTrade(s,good,qty,true,saleTotal(s,good,qty),0,now);
  items.push({good,qty,total});
 }
 return {items,quantity:items.reduce((n,x)=>n+x.qty,0),total:items.reduce((n,x)=>n+x.total,0),remaining:s.cargo.reduce((n,x)=>n+x,0)};
}
export function bulkSaleQuote(s:Game,now=Date.now()){
 return settleBulkSale(structuredClone(s),now);
}
export function sellAllCargo(s:Game,a:Action,now:number){
 if(s.negotiation)throw Error('진행 중인 협상을 먼저 마치세요.');
 if(a.index!==undefined&&a.index!==s.port||a.fleetId!==undefined&&a.fleetId!==s.activeFleet)throw Error('판매 대상 함대나 항구가 변경되었습니다. 다시 확인하세요.');
 const sale=settleBulkSale(s,now);if(!sale.quantity)throw Error('현재 교역소에서 판매 가능한 화물이 없습니다.');
 return `화물 일괄 판매 · ${sale.items.length}종 ${sale.quantity}개 · ${sale.total.toLocaleString()} D · 남은 화물 ${sale.remaining}개.`;
}
export function negotiate(s:Game,a:Action,rng:()=>number,now=Date.now()){const n=s.negotiation;if(!n||n.port!==s.port)throw Error('진행 중인 협상이 없습니다.');if(a.mode==='cancel'){s.negotiation=null;return '교역을 취소했습니다. 해당 품목의 같은 방향 협상 기회는 다음 30분 자연 갱신 때 돌아옵니다.';}if(a.mode==='accept'){const message=executeTrade(s,n.good,n.qty,n.sell,n.baseTotal,n.discount,now,n.taxFreeBase);s.negotiation=null;return message;}if(a.mode!=='try'||!n.canTry)throw Error('더 이상 협상할 수 없습니다. 현재 조건에 거래하거나 취소하세요.');n.round++;const success=rng()<n.success;if(success)n.discount=Math.min(.12,n.discount+.03);else n.discount/=2;n.canTry=success&&n.round<n.limit&&rng()<n.repeat;n.message=success?`조건 개선 성공 · 누적 ${Math.round(n.discount*100)}%. ${n.canTry?'상인이 추가 협상에 응합니다.':'최종 조건을 확정하세요.'}`:`협상 실패 · 이전 개선율의 절반인 ${Number((n.discount*100).toFixed(2))}%로 협상을 마칩니다.`;return n.message;}
