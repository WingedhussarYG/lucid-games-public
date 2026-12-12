// Backlog MK-04 (football adapter of the shared player-valuation module): a player's trade price from his contract,
// the club's control over him and both clubs' needs. Football trades exchange players and picks, so prices are in the
// game's trade-value points (football-transactions valuePlayer), not money. The cap, roster limits, signing-bonus
// acceleration (dead cap stays with the old club) and the trade window are still checked by football-transactions:
// this module only prices. User offers, AI bids and AI-to-AI trades all call tradePrice().
import {valuePlayer as priceOf,roleNeed,type Valuation,type Factor} from './player-valuation';
import type {Game,Player} from './football-types';
import {capLimit,capYear,departureCharge} from './football-cap';
import {valuePlayer as basePoints} from './football-transactions';
import {PEAK,ROSTER_SHARE,STARTERS,marketSalary} from './football-roles';

const clamp=(n:number,a:number,b:number)=>Math.max(a,Math.min(b,n));
/** Years of control left: whole league years after this one plus the part of this league year still to run (to 11 March). */
export function controlYears(g:Game,p:Player){
 const y=capYear(g),end=Date.parse(`${y+1}-03-11T12:00:00Z`),now=Date.parse(g.day+'T12:00:00Z');
 return Math.max(0,p.contractEnd-y)+clamp((end-now)/31557600000,0,1);
}
/** A club's need for a player at his position: thin position or one of the best starters → positive (-1..1). */
export function sellerNeed(g:Game,p:Player){
 const mates=g.players.filter(x=>x.team===p.team&&x.pos===p.pos&&x.status!=='IR').sort((a,b)=>b.rating-a.rating);
 return roleNeed({count:mates.length,target:ROSTER_SHARE[p.pos],rank:mates.findIndex(x=>x.id===p.id),starters:STARTERS[p.pos]});
}
export function buyerNeed(g:Game,club:string,p:Player){
 const mates=g.players.filter(x=>x.team===club&&x.pos===p.pos&&x.status!=='IR'&&x.id!==p.id).sort((a,b)=>b.rating-a.rating);
 const weakest=mates[STARTERS[p.pos]-1]?.rating??0;
 return clamp((ROSTER_SHARE[p.pos]-mates.length)/ROSTER_SHARE[p.pos]+(p.rating>weakest?.4:-.2),-1,1);
}
export type TradePrice=Valuation&{years:number};
/**
 * Price of `p` for a trade. `buyer` adds the buyer's willingness (buyerMax). Football-specific factors on top of the
 * shared ones: a salary below the market rate for his rating is surplus value (and above it a burden), and the
 * selling club asks more when the trade would accelerate a large share of his signing bonus into dead cap.
 */
export function tradePrice(g:Game,p:Player,buyer?:string):TradePrice{
 const years=controlYears(g,p);
 const v=priceOf({base:basePoints(p),age:p.age,peak:PEAK[p.pos],yearsLeft:years,sellerNeed:sellerNeed(g,p),buyerNeed:buyer?buyerNeed(g,buyer,p):0});
 const market=marketSalary(p.rating),surplus=1+clamp((market-p.salary)/Math.max(market,1),-.4,.4)*.25;
 const dead=departureCharge(g,p).current,burden=1+Math.min(.15,dead/Math.max(1,capLimit(g,p.team))*5);
 const extra:Factor[]=[{key:'contract' as Factor['key'],label:'연봉 대비 가치',factor:surplus}];if(burden>1.005)extra.push({key:'clause' as Factor['key'],label:'데드캡 부담',factor:burden});
 const k=surplus,a=surplus*burden,r=(n:number)=>Math.round(n);
 return {...v,value:r(v.value*k),ask:r(v.ask*a),floor:r(v.floor*a),buyerMax:r(v.buyerMax*k),factors:[...v.factors,...extra],years};
}
/** What a package is worth to the club receiving it: each player at his price with the receiver's need, plus the pick. */
export function packageValue(g:Game,receiver:string,give:Player|undefined,pickRound:number|undefined,pickValue:(round:number)=>number){
 const player=give?Math.round(tradePrice(g,give).value*(1+buyerNeed(g,receiver,give)*.2)):0;
 return player+(pickRound?pickValue(pickRound):0);
}
