export type SimPeriod='week'|'month'|'halfYear'|'season';
export type SimResult={id:string;date:string;competition:string;home:string;away:string;score:string;outcome?:'win'|'draw'|'loss';points?:number;podiums?:number};
export type SimSummary={wins:number;draws:number;losses:number;rank?:number;record?:string;points?:number;racing?:boolean};
export type Simulation={id:string;revision:string;period:SimPeriod;from:string;target:string;day:string;attempt:number;done:boolean;confirming?:boolean;results:SimResult[];summary?:SimSummary;/** CM-05: stop keys present when the run started, and why it stopped early. */known?:string[];stopped?:{day:string;items:{kind:string;title:string;detail:string}[]}};
export const PERIODS=[{id:'week',label:'7일 진행'},{id:'month',label:'1개월 진행'},{id:'halfYear',label:'6개월 진행'},{id:'season',label:'다음 시즌'}] as const;
export function addDay(day:string,n=1){return new Date(Date.parse(day+'T12:00:00Z')+n*86400000).toISOString().slice(0,10);}
export function periodTarget(day:string,period:SimPeriod,season:string){if(period==='season')return season;if(period==='week')return addDay(day,7);const d=new Date(day+'T12:00:00Z'),n=d.getUTCDate();d.setUTCDate(1);d.setUTCMonth(d.getUTCMonth()+(period==='month'?1:6));const last=new Date(Date.UTC(d.getUTCFullYear(),d.getUTCMonth()+1,0)).getUTCDate();d.setUTCDate(Math.min(n,last));return d.toISOString().slice(0,10);}

export function resultCounts(rows:SimResult[]){return {wins:rows.filter(r=>r.outcome==='win').length,draws:rows.filter(r=>r.outcome==='draw').length,losses:rows.filter(r=>r.outcome==='loss').length};}
export function scoreOutcome(home:boolean,score:readonly number[]|undefined):'win'|'draw'|'loss'|undefined{if(!score)return;const diff=(score[0]-score[1])*(home?1:-1);return diff>0?'win':diff<0?'loss':'draw';}
