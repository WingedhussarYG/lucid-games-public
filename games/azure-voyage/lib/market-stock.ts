import {strategySupplyFactor} from './grand-strategy-effects.ts';
import {z} from 'zod';
import {ports} from './world.ts';
import {products,marketGoods} from './commodities.ts';
import {citySize} from './port-culture.ts';
import type {Game} from './game.ts';
export const MARKET_TICK_MS=30*60*1000,MARKET_REFILL_MS=MARKET_TICK_MS,MARKET_RESET_COST=500;
const itemSchema=z.object({stock:z.number().int().min(0).max(100000),demand:z.number().int().min(0).max(100000),stockAt:z.number().nonnegative().default(0),demandAt:z.number().nonnegative().default(0),buyTalk:z.boolean().default(false),sellTalk:z.boolean().default(false)});
export const marketFields={markets:z.record(z.object({epoch:z.number().int().nonnegative(),nonce:z.number().int().nonnegative().default(0),refreshes:z.number().int().nonnegative().default(0),items:z.record(itemSchema)})).default({})};
function random(port:number,good:number,tick:number,salt:number){let n=(Math.imul(port+1,374761393)^Math.imul(good+1,668265263)^Math.imul(tick,1274126177)^salt)>>>0;n=Math.imul(n^(n>>>13),1274126177)>>>0;return ((n^(n>>>16))>>>0)/4294967296;}
export function marketCapacity(port:number,good:number){const scale=citySize(ports[port])+1,rare=products[good].specialty?.55:1;return Math.round((90+scale*65)*rare*(.8+random(port,good,0,13)*.6));}
function quantity(port:number,good:number,epoch:number,nonce:number,demand=false){return Math.max(1,Math.round(marketCapacity(port,good)*(demand?1.5:1)*(.5+random(port,good,epoch+nonce*7919,demand?71:31)*.5)));}
export function marketItem(s:Game,good:number){return s.markets[s.port]?.items[good]??{stock:0,demand:0,stockAt:0,demandAt:0,buyTalk:false,sellTalk:false};}
export const nextMarketAt=(now:number)=>(Math.floor(now/MARKET_TICK_MS)+1)*MARKET_TICK_MS;
export function refreshMarket(s:Game,now:number){
 if(s.voyage)return;
 const epoch=Math.floor(now/MARKET_TICK_MS),port=s.port,local=new Set(marketGoods(ports[port]));
 let m=s.markets[port];if(!m){m={epoch,nonce:0,refreshes:0,items:{}};s.markets[port]=m;}
 const reset=m.epoch!==epoch;m.epoch=epoch;if(reset)m.refreshes=0;
 const ids=Array.from(new Set([...local,...s.cargo.map((n,i)=>n>0?i:-1).filter(i=>i>=0),...Object.keys(m.items).map(Number)]));
 for(const i of ids)if(reset||!m.items[i])m.items[i]={stock:local.has(i)?Math.max(1,Math.round(quantity(port,i,epoch,m.nonce)*strategySupplyFactor(s,port))):0,demand:quantity(port,i,epoch,m.nonce,true),stockAt:0,demandAt:0,buyTalk:false,sellTalk:false};
 // Preserve the reserved lot across the scheduled market reset.
 const n=s.negotiation;if(n&&n.port===port){const x=m.items[n.good];if(n.sell)x.demand=Math.max(x.demand,n.qty);else x.stock=Math.max(x.stock,n.qty);}
}
export const MARKET_MANUAL_LIMIT=3;
export function marketRefreshQuote(s:Game,now=Date.now()){
 const m=s.markets[s.port],used=m?.epoch===Math.floor(now/MARKET_TICK_MS)?m.refreshes:0;
 return {used,cost:MARKET_RESET_COST*2**used,remaining:Math.max(0,MARKET_MANUAL_LIMIT-used),nextAt:nextMarketAt(now)};
}
export function resetMarket(s:Game,now:number){
 if(s.negotiation)throw Error('진행 중인 협상을 먼저 마치세요.');
 const q=marketRefreshQuote(s,now);if(!q.remaining)throw Error('이번 30분 동안 시장 갱신을 3회 이용했습니다. 다음 자연 갱신을 기다리세요.');
 const old=s.markets[s.port],nonce=(old?.nonce??0)+1;
 s.markets[s.port]={epoch:Math.floor(now/MARKET_TICK_MS),nonce,refreshes:q.used+1,items:{}};refreshMarket(s,now);
 for(const [id,item] of Object.entries(s.markets[s.port].items)){item.buyTalk=old?.items[id]?.buyTalk??false;item.sellTalk=old?.items[id]?.sellTalk??false;}
}
export function settleMarket(s:Game,good:number,qty:number,sell:boolean,now:number){
 const x=marketItem(s,good),local=marketGoods(ports[s.port]).includes(good),cap=marketCapacity(s.port,good);
 if(sell){x.demand-=qty;if(!x.demand)x.demandAt=nextMarketAt(now);if(local){x.stock=Math.min(cap,x.stock+qty);x.stockAt=0;}}
 else {x.stock-=qty;if(!x.stock)x.stockAt=nextMarketAt(now);x.demand=Math.min(Math.round(cap*1.5),x.demand+qty);x.demandAt=0;}
}
