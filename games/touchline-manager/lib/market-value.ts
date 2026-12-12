// Backlog MK-04 (football adapter): the selling club's asking price from the shared player-valuation module.
// Inputs from the save: the player's market value (Player.value), recorded contract (years left, extension option,
// sell-on owed to a former club), and the seller's need in the player's role group. The same function prices user offers,
// rival bids and AI-to-AI transfers. Registration, financial fair play, AFD and recruitment rules stay where they were
// (transfers.ts / ai-market.ts); this only sets the price.
import {valuePlayer,roleNeed,type Valuation} from './player-valuation';
import {primeEnd} from './football-career-market';
import {role,hash,type Game,type Player} from './game';

const TARGETS:Record<string,number>={GK:3,DF:8,MF:8,FW:6};
const STARTERS:Record<string,number>={GK:1,DF:4,MF:3,FW:3};
const years=(from:string,to:string)=>Math.max(0,(Date.parse(to)-Date.parse(from))/31557600000);
/** Years left on the player's contract. Without a recorded contract the game never stored one, so the estimate is
 * a fixed function of age and player id (stable across reloads), marked `estimated`. */
export function contractYears(g:Game,p:Player){
 const c=g.finance?.contracts.find(x=>x.player===p.id&&x.club===p.teamId);
 if(c)return {years:c.loan?0:years(g.day,c.end),option:!!c.extension,sellOn:c.sellOn||0,estimated:false,end:c.end};
 const base=p.age<=23?3:p.age<=29?2:1;return {years:base+(hash(p.id+':contract')%2)+0.5,option:false,sellOn:0,estimated:true,end:undefined as string|undefined};
}
/** Seller's need for the player in his role group: thin squad or one of the best `starters` → positive. */
export function sellerNeed(g:Game,p:Player){
 const group=role(p.pos),mates=g.players.filter(x=>x.teamId===p.teamId&&role(x.pos)===group).sort((a,b)=>b.rating-a.rating);
 return roleNeed({count:mates.length,target:TARGETS[group]||6,rank:mates.findIndex(x=>x.id===p.id),starters:STARTERS[group]||2});
}
export function buyerNeed(g:Game,club:string,p:Player){
 const group=role(p.pos),mates=g.players.filter(x=>x.teamId===club&&role(x.pos)===group).sort((a,b)=>b.rating-a.rating);
 const weakest=mates[(STARTERS[group]||2)-1]?.rating??0;
 return Math.max(-1,Math.min(1,((TARGETS[group]||6)-mates.length)/(TARGETS[group]||6)+(p.rating>weakest?.4:-.2)));
}
export type Price=Valuation&{years:number;estimated:boolean;end?:string};
/** Asking price of the player's current club (free agents: 0). `buyer` adds the buyer's willingness (buyerMax). */
export function askingPrice(g:Game,p:Player,buyer?:string):Price{
 if(p.teamId==='FREE'){const v=valuePlayer({base:p.value,age:p.age,peak:[22,primeEnd(p)],yearsLeft:0,free:true,buyerNeed:buyer?buyerNeed(g,buyer,p):0});return {...v,years:0,estimated:false};}
 const c=contractYears(g,p);
 const v=valuePlayer({base:p.value,age:p.age,peak:[22,primeEnd(p)],yearsLeft:c.years,option:c.option,sellOnPct:c.sellOn,sellerNeed:sellerNeed(g,p),buyerNeed:buyer?buyerNeed(g,buyer,p):0});
 return {...v,years:c.years,estimated:c.estimated,end:c.end};
}
