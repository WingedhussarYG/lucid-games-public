// Parent dividend at the club's season settlement (spec section 9; rules in parent-support-client.ts DIVIDEND_RULES).
// Same file in the five club games. The season's net profit comes from the club's own cash book (accounting.ts): operating
// plus trading cash flow over the season's months. Owner funding (parent capital, loans) and the dividend itself are
// funding, not profit. The reserve is `reserveMonths` of the season's operating costs.
import {cashTotals,accountGroup,ACCOUNT_KEYS,cashContext} from './accounting';
import {payDividend,DIVIDEND_RULES,type DividendContext,type DividendReceipt} from './parent-support-client';
export const dividendLabel=(season:number)=>`모기업 배당 · ${season} 시즌`;
export function seasonResult(g:unknown,from:string,to:string){
 const b=(g as {managerFeatures?:{accounts?:{team?:string;months?:unknown}}}).managerFeatures?.accounts;
 if(!b||!Array.isArray(b.months)||b.team!==cashContext(g).team)return null;
 const t=cashTotals(b as Parameters<typeof cashTotals>[0],from,to),costs=ACCOUNT_KEYS.filter(k=>accountGroup(k)==='operating').reduce((n,k)=>n+(t.expenses[k]||0),0);
 return {net:t.operating+t.trading,reserve:costs*DIVIDEND_RULES.reserveMonths/12,currency:typeof (b as {currency?:unknown}).currency==='string'?String((b as {currency:string}).currency):''};
}
/** No dividend while the board holds the owner in the financial crisis stage (boardTrust or, in Touchline, boardConfidence). */
export const inCrisis=(g:unknown)=>{const a=g as {boardTrust?:{stage?:string};boardConfidence?:{stage?:string}};return a.boardTrust?.stage==='crisis'||a.boardConfidence?.stage==='crisis';};
/** Pays the season's dividend once (the receipt id is per career and season): `debit` takes the amount from the club's cash. */
export function seasonDividend(g:{parentSupport?:unknown},ctx:DividendContext,o:{season:number;from:string;to:string;cash:number;currency?:string;day?:string;blocked?:boolean},debit:(amount:number,label:string)=>void):DividendReceipt|null{
 const res=seasonResult(g,o.from,o.to);if(!res)return null;
 const r=payDividend(g,ctx,{season:o.season,net:res.net,cash:o.cash,reserve:res.reserve,currency:o.currency||res.currency||'USD',day:o.day,blocked:o.blocked||inCrisis(g)});
 if(r)debit(r.amount,dividendLabel(o.season));
 return r;
}
