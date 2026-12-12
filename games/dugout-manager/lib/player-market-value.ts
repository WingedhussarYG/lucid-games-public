// Backlog MK-04 (baseball adapter of the shared player-valuation module): a player's price from his contract, the
// rights the club keeps after it (reserve rights until free-agent service time), and the need of the selling and the
// buying club in his role group. The same functions price the user's trade proposals, the answers of AI clubs, AI-to-AI
// trade bids and AI renewals; no club gets a hidden discount. League rules stay where they are: registration (40-man,
// active limits, signing freezes), the competitive-balance tax, payroll budgets and draft bonus pools are still checked
// by market.ts / ai-market.ts / contracts.ts; this module only prices.
import {valuePlayer,roleNeed,type Valuation} from './player-valuation';
import type {Game,Player,Position} from './baseball-types';
import {overall,clamp} from './rules';

export type RoleGroup='SP'|'RP'|'C'|'IF'|'OF';
export const ROLE_GROUPS:RoleGroup[]=['SP','RP','C','IF','OF'];
export const GROUP_LABEL:Record<RoleGroup,string>={SP:'선발 투수',RP:'구원 투수',C:'포수',IF:'내야수·지명타자',OF:'외야수'};
/** Players a club wants in each group among its usable 30 (target) and how many of them play regularly (starters). */
export const GROUP_TARGET:Record<RoleGroup,number>={SP:7,RP:9,C:3,IF:7,OF:5};
export const GROUP_STARTERS:Record<RoleGroup,number>={SP:5,RP:4,C:1,IF:5,OF:3};
export const groupOf=(pos:Position):RoleGroup=>pos==='SP'?'SP':pos==='RP'?'RP':pos==='C'?'C':['LF','CF','RF'].includes(pos)?'OF':'IF';
/** Service seasons after which a player may leave as a free agent, by league (game rule of thumb). */
export const FREE_AGENCY_SERVICE:Record<string,number>={GLB:6,KDL:8,JDL:8,TDL:9};
/** Last age of the prime window by group (catchers and power arms decline earlier). */
export const peakEnd=(p:Player)=>p.pos==='C'?30:p.pos==='RP'?32:31;

/** The game's own price scale (the same curve market.ts and ai-market.ts use). */
export function baseValue(p:Player){return Math.round((Math.max(10,overall(p)-32)**2*11000+Math.max(0,p.potential-overall(p))*80000)*(p.age<25?1.35:p.age>34?.65:1));}
/** Years left on the contract: whole contract years after this one plus the part of the current season still to play. */
export function contractYears(g:Game,p:Player){
 if(p.team==='FA'||p.contractEnd<g.year)return 0;
 const end=Date.parse(`${g.year+1}-03-01`),left=Math.max(0,(end-Date.parse(g.day))/31557600000);
 return Math.max(0,p.contractEnd-g.year)+Math.min(1,left);
}
/** Seasons of club control left after the contract (reserve rights until free-agent service). */
export function controlYears(g:Game,p:Player){const t=g.teams.find(t=>t.id===p.team),need=FREE_AGENCY_SERVICE[t?.league||'GLB']??6;return Math.max(0,Math.ceil(need-p.service)-Math.max(0,p.contractEnd-g.year+1));}
const usable=(g:Game,team:string)=>g.players.filter(p=>p.team===team&&p.contract?.status!=='restricted').sort((a,b)=>overall(b)-overall(a)||a.id.localeCompare(b.id)).slice(0,30);
function groupMates(g:Game,team:string,group:RoleGroup){return usable(g,team).filter(p=>groupOf(p.pos)===group);}
/** Seller's need for the player (-1 surplus … 1 irreplaceable starter). */
export function sellerNeed(g:Game,p:Player){
 const group=groupOf(p.pos),mates=groupMates(g,p.team,group),rank=mates.findIndex(x=>x.id===p.id);
 return roleNeed({count:mates.length,target:GROUP_TARGET[group],rank:rank<0?mates.length:rank,starters:GROUP_STARTERS[group]});
}
/** Buyer's need: thin group and a player better than its weakest regular → positive. */
export function buyerNeed(g:Game,club:string,p:Player){
 const group=groupOf(p.pos),mates=groupMates(g,club,group),weakest=mates[GROUP_STARTERS[group]-1]?overall(mates[GROUP_STARTERS[group]-1]):0;
 return clamp((GROUP_TARGET[group]-mates.length)/GROUP_TARGET[group]+(overall(p)>weakest?.4:-.2),-1,1);
}
export type Price=Valuation&{years:number;control:number;need:number};
/** Price of a player at his current club (ask) and, with `buyer`, the most that club would pay (buyerMax). */
export function askingPrice(g:Game,p:Player,buyer?:string):Price{
 const years=contractYears(g,p),control=controlYears(g,p);
 if(p.team==='FA'){const v=valuePlayer({base:baseValue(p),age:p.age,peak:[24,peakEnd(p)],yearsLeft:0,free:true,buyerNeed:buyer?buyerNeed(g,buyer,p):0});return {...v,years:0,control:0,need:0};}
 const need=sellerNeed(g,p);
 const v=valuePlayer({base:baseValue(p),age:p.age,peak:[24,peakEnd(p)],yearsLeft:years,option:control>0,sellerNeed:need,buyerNeed:buyer?buyerNeed(g,buyer,p):0});
 return {...v,years,control,need};
}
/** What a player is worth to `club`: its own players at their asking price, others at value × the club's need. */
export function valueToClub(g:Game,club:string,p:Player){
 if(p.team===club)return askingPrice(g,p).ask;
 const v=askingPrice(g,p,club),need=buyerNeed(g,club,p);return Math.round(v.value*(1+need*.2));
}
/** Yearly salary a player asks to extend (HR-01 mood: a broken promise raises it, a kept one lowers it). */
export function extensionAsk(g:Game,p:Player,years:number){
 const ov=overall(p),form=clamp((ov-60)/40,-.1,.4),age=p.age>=34?.82:p.age>=31?.92:1,long=p.age>=31?1+Math.max(0,years-2)*.04:1;
 const promised=(g.desk?.promises||[]).some(x=>x.player===p.id&&(x.status==='active'||x.status==='grace')),mood=(g.desk?.mood?.[p.id]||0)+(promised?1:0),floor=g.teams.find(t=>t.id===p.team)?.league==='GLB'?780000:45000;
 return Math.max(floor,Math.round(p.salary*(1.05+form)*age*long*(1-mood*.05)/1000)*1000);
}
export const FACTOR_KEYS=['contract','option','age','seller-need','buyer-need'] as const;
