import type {GrandStrategy} from './grand-strategy-state.ts';
import {ports} from './world.ts';
import {citySize} from './port-culture.ts';
import {weekNumber} from './weekly-reset.ts';

// Every amount of the national economy. The first national ledger was a hundred times smaller.
export const STRATEGY_SCALE=100,START_TREASURY=6e7,INDEPENDENT_TREASURY=1.5e7,COURT_POLICY=1e6,MAX_REPARATIONS=1e7;
// Above this the homeland sends less than half of its usual revenue.
export const FULL_TREASURY=1.5e8;
export const strategyCosts={policy:5e6,improve:1e6,treaty:2e6,war:3e6,recruit:1.5e6,blockade:8e5,supply:1e6,order:1.5e6,outpost:5e5,lease:1.5e6,independence:1e8} as const;
export const developmentCost=(level:number)=>level*1e7,colonyCost=(stage:number)=>(stage+1)*1e7;
// Share of the money put into a port or an outpost that returns as revenue every month.
export const WORKS_RETURN=.005;
export const WEEKLY_GIFT=3e7;
// Trading companies stay a private business: these are personal ducats.
export const COMPANY_LICENCE=5000,officeCosts=[1e7,3e7,1e8] as const,officeVolumes=[1,1.25,1.5,2] as const;

// Later additions live in `raids`, the one open record of the strategy save. Earlier releases read past
// unknown keys there and write them back, where they would drop a new field. A save that visits an older
// launcher therefore keeps its offices and gifts, and its treasuries are never converted twice.
type Marks=Pick<GrandStrategy,'raids'>;
const mark=(g:Marks,key:string)=>g.raids[key]??0;
export const newMarks=()=>({scale:STRATEGY_SCALE});
type Older={raids?:Record<string,number>|null;nations?:Record<string,unknown>[];colonies?:Record<string,unknown>[]}|null|undefined;
export function convertStrategyEconomy(g:Older){
 if(!g||typeof g!=='object'||!g.raids||typeof g.raids!=='object'||g.raids.scale>=STRATEGY_SCALE)return;
 const up=(n:unknown)=>typeof n==='number'?Math.max(-9e12,Math.min(9e12,Math.round(n*STRATEGY_SCALE))):n;
 for(const n of Array.isArray(g.nations)?g.nations:[])for(const key of ['treasury','tradeIncome','income','expense'])if(n?.[key]!==undefined)n[key]=up(n[key]);
 for(const c of Array.isArray(g.colonies)?g.colonies:[])if(c?.investment!==undefined)c.investment=up(c.investment);
 g.raids.scale=STRATEGY_SCALE;
}

export const giftLeft=(g:Marks,now:number)=>Math.max(0,WEEKLY_GIFT-(mark(g,'giftWeek')===weekNumber(now)?mark(g,'gift'):0));
export function recordGift(g:Marks,amount:number,now:number){const given=WEEKLY_GIFT-giftLeft(g,now)+amount;g.raids.giftWeek=weekNumber(now);g.raids.gift=given;}

// Levels bought before this ledger existed count at the price paid for them then, on today's scale.
export function worksIn(g:Marks,t:{port:number;development:number}){
 let old=0;for(let level=citySize(ports[t.port])+1;level<t.development;level++)old+=level*20000*STRATEGY_SCALE;
 return Math.max(old,mark(g,`works:${t.port}`));
}
export function recordWorks(g:Marks,t:{port:number;development:number},cost:number){g.raids[`works:${t.port}`]=Math.min(9e12,worksIn(g,t)+cost);}
export const worksRevenue=(g:Marks,t:{port:number;development:number;unrest:number})=>t.unrest>=90?0:Math.floor(worksIn(g,t)*WORKS_RETURN);
export const outpostRevenue=(c:{stage:number;investment:number},development:number)=>c.stage<3?0:c.stage*development*500*STRATEGY_SCALE+Math.floor(c.investment*WORKS_RETURN);
export const outpostUpkeep=(stage:number)=>stage*800*STRATEGY_SCALE;

export const officeLevel=(g:Marks,company:string)=>Math.min(officeCosts.length,mark(g,`office:${company}`));
export function raiseOffice(g:Marks,company:string){g.raids[`office:${company}`]=officeLevel(g,company)+1;}
export function closeOffice(g:Marks,company:string){delete g.raids[`office:${company}`];}
