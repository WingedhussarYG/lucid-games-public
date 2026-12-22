import {strategyOf,type StrategyState,type GrandStrategy} from './grand-strategy-state.ts';
export const strategicTerritory=(s:StrategyState,port:number)=>strategyOf(s)?.territories[port];
export const strategicSovereign=(s:StrategyState,port:number)=>strategicTerritory(s,port)?.owner;
export const strategicController=(s:StrategyState,port:number)=>{const t=strategicTerritory(s,port);return t?.controller??t?.owner;};
export const strategyAffiliation=(s:StrategyState)=>strategyOf(s)?.commission.nation??s.nationality??'독립';
export const strategyRelation=(g:GrandStrategy,a:string,b:string)=>g.relations.find(r=>r.a===a&&r.b===b||r.a===b&&r.b===a);
export const strategyWar=(g:GrandStrategy,a:string,b:string)=>g.wars.find(w=>w.a===a&&w.b===b||w.a===b&&w.b===a);
// National war never touches `reputations`. A captain on good personal terms with the enemy
// ('약간우호적' or better) keeps a private merchant's passage there.
export const STRATEGY_PASS=1000;
export function strategyPass(s:StrategyState,nation:string){const legacy=strategyOf(s)?.nations.find(n=>n.id===nation)?.legacy??nation;return legacy!=='독립'&&(s.reputations?.[legacy]??0)>=STRATEGY_PASS;}
export const strategyAtWar=(s:StrategyState,nation:string)=>{const g=strategyOf(s);return !!g&&!!strategyWar(g,strategyAffiliation(s),nation);};
export const strategyHostile=(s:StrategyState,nation:string)=>strategyAtWar(s,nation)&&!strategyPass(s,nation);
const runsBlockade=(g:GrandStrategy,own:string,port:number)=>!!g.warMissions?.some(m=>m.kind==='runner'&&m.nation===own&&m.port===port&&!m.claimed&&m.expires>g.month);
export function strategyEntryRestriction(s:StrategyState,port:number){
 const g=strategyOf(s),t=g?.territories[port];if(!g||!t)return '';
 const own=strategyAffiliation(s),controller=t.controller??t.owner;
 if(strategyWar(g,own,controller)&&!strategyPass(s,controller))return '국가 간 전쟁으로 입항과 교역이 중단되었습니다.';
 if(t.blockade&&t.blockade!==own&&strategyWar(g,own,t.blockade)&&!strategyPass(s,t.blockade)&&!runsBlockade(g,own,port))return '적국의 해상 봉쇄로 입항과 교역이 중단되었습니다.';
 if(t.unrest>=90)return '지역 반란으로 입항과 교역이 중단되었습니다.';
 return '';
}
export function strategyTariffModifier(s:StrategyState,port:number){
 const g=strategyOf(s),t=g?.territories[port];if(!g||!t)return 0;
 const own=strategyAffiliation(s),n=g.nations.find(n=>n.id===(t.controller??t.owner)),r=strategyRelation(g,own,n?.id??t.owner),colony=g.colonies.find(c=>c.port===port&&c.nation===own&&c.stage>=2&&c.leaseUntil>g.month);
 return (n?.policy==='protection'?.08:n?.policy==='commerce'?-.04:0)+(n?.id===own?-.02:0)-(r?.treaty==='trade'?.08:r?.treaty==='alliance'?.04:0)-(colony?.stage===4?.08:colony?.stage===3?.05:colony?.stage===2?.03:0);
}
export function strategyPriceFactor(s:StrategyState,port:number){
 const t=strategicTerritory(s,port);return t?Math.max(.7,Math.min(1.8,1+(60-t.supply)/200+(t.blockade?.18:0)+(t.controller?.1:0)+t.unrest/500)):1;
}
export function strategySupplyFactor(s:StrategyState,port:number){const t=strategicTerritory(s,port);return t?Math.max(.2,Math.min(1.4,(.5+t.supply/100)*(t.blockade?.5:1))):1;}
export function strategyRisk(s:StrategyState,port:number){const g=strategyOf(s),t=g?.territories[port];if(!g||!t)return 0;const n=g.nations.find(n=>n.id===(t.controller??t.owner));return Math.max(0,Math.min(.3,(t.blockade?.15:0)+(g.wars.some(w=>w.a===t.owner||w.b===t.owner)?.08:0)+t.unrest/1000-(n?.policy==='naval'?.04:0)));}
export function companyFleetLocked(s:StrategyState,fleetId:string){return !!strategyOf(s)?.companies.some(c=>c.fleetId===fleetId);}

export function strategyPrivateerProtection(s:StrategyState,nation:string){const g=strategyOf(s);return !!g&&g.commission.role!=='merchant'&&strategyAtWar(s,nation);}

// Goods bought in the same port do not count as a delivery to it.
function recordDelivery(g:GrandStrategy,port:number,qty:number,sell:boolean){
 for(const m of g.warMissions??[]){
  if(m.port!==port||m.kind==='escort'||m.claimed||m.expires<=g.month||m.nation!==g.commission.nation)continue;
  if(!sell){m.bought+=qty;continue;}
  const local=Math.min(m.bought,qty);m.bought-=local;m.progress=Math.min(m.goal,m.progress+qty-local);
 }
}
export function recordStrategyTrade(s:StrategyState,port:number,qty:number,sell:boolean,tax:number){const g=strategyOf(s),t=g?.territories[port];if(!g||!t)return;recordDelivery(g,port,qty,sell);const nation=g.nations.find(n=>n.id===(t.controller??t.owner));const paid=Math.max(0,Math.floor(tax));if(nation){nation.treasury=Math.min(9e12,nation.treasury+paid);nation.tradeIncome=Math.min(9e12,nation.tradeIncome+paid);}t.supply=Math.max(0,Math.min(100,t.supply+(sell?1:-1)*Math.min(5,Math.floor(qty/(20*t.development)))));}
