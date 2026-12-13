// Backlog MK-04 (e-Champion): what a selling club asks for a player, from his contract and the club's need.
// The buyout clause is the club's right and the ceiling: no club asks more than it. Below it the price falls as the
// contract runs out (a player in his last months can leave for less), and a club with little depth in the position
// asks the full clause. Free agents cost no fee. The same function prices the AI clubs' signings (engine.transfer).
import type {GameState,Player} from './types';

const DAY=86400000;
/** Days left on the player's contract (a year when the contract date is unknown). */
export function contractDaysLeft(s:Pick<GameState,'year'|'day'>,p:Player){if(!p.contractEnd)return 365;const today=Date.UTC(s.year,0,1+s.day);return Math.max(0,Math.round((Date.parse(p.contractEnd)-today)/DAY));}
export function contractFactor(days:number){return days<120?.5:days<240?.7:days<365?.85:1;}
/** Same-position players the selling club keeps besides him. */
export const depthWithout=(s:GameState,p:Player)=>s.players.filter(q=>q.team===p.team&&q.role===p.role&&q.id!==p.id).length;
export function needFactor(depth:number){return depth<=1?1:depth===2?.9:.8;}
/** Asking fee for a permanent transfer from his club (0 for a free agent). */
export function askingFee(s:GameState,p:Player){if(!p.team)return 0;return Math.round(p.buyout*Math.min(1,contractFactor(contractDaysLeft(s,p))*needFactor(depthWithout(s,p)))/1000)*1000;}
/** Why the price is what it is, for the contract screen. */
export function feeBasis(s:GameState,p:Player){const days=contractDaysLeft(s,p),depth=depthWithout(s,p);return {buyout:p.buyout,days,contract:contractFactor(days),depth,need:needFactor(depth),fee:askingFee(s,p)};}
const hasGm=(s:GameState,buyer:string)=>s.staff.some(x=>x.team===buyer&&x.job==='단장');
/** Fee of a contract: what engine.transfer charges and what an open offer reserves. */
export function contractCost(s:GameState,p:Player,kind:'transfer'|'loan'|'renew'|'release',salary:number,buyer=s.club){if(kind==='release')return 0;return Math.round((kind==='renew'?salary*.1:kind==='loan'?p.salary*.25:p.team?askingFee(s,p):salary*.15)*(hasGm(s,buyer)?.95:1));}
