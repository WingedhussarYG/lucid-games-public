import {z} from 'zod';
import {activePorts} from './world.ts';
import {ensureInvestmentClock,aiInvestmentBalance,portAutomaticCap} from './investment-decay.ts';
import {ports} from './world.ts';
import {competitors,sovereigns,portNation,changeReputation} from './nations.ts';
import type {Game} from './game.ts';
import {WEEK_MS,weekNumber,weekStartAt} from './weekly-reset.ts';
export function hash(value:number){let x=Math.imul(value^(value>>>16),0x45d9f3b);x=Math.imul(x^(x>>>16),0x45d9f3b);return (x^(x>>>16))>>>0;}
function rankPlayerContributions<T extends {player:number}>(rows:T[]){return rows.map(r=>({...r,playerRank:r.player?1+rows.filter(other=>other.player>r.player).length:0}));}
export function investmentBoard(s:Game,port:number,now:number){
 const player=s.invested[port]||0,minute=Math.floor(now/60000);
 const cap=portAutomaticCap(s,port),budget=Math.min(cap,aiInvestmentBalance(s,port,now));
 const rows=sovereigns.map((nation,i)=>({nation,player:s.nationalInvestments[port]?.[nation]||0,ai:0,activity:20+hash(s.seed+port*1009+i*131+minute*7)%81}));
 const weights=rows.reduce((n,r)=>n+r.activity,0);let allocated=0;
 rows.forEach((r,i)=>{r.ai=i===rows.length-1?budget-allocated:Math.floor(budget*r.activity/weights);allocated+=r.ai;});
 for(const r of rows)r.ai+=s.aiSurges[port]?.[r.nation]||0;
 return {port,cap,budget,player,rows:rankPlayerContributions(rows.sort((a,b)=>(b.player+b.ai)-(a.player+a.ai)||b.activity-a.activity))};
}
export function investmentLeader(s:Game,port:number,now:number){
 const first=investmentBoard(s,port,now).rows[0];
 return first&&first.player+first.ai>0?{nation:first.nation,total:first.player+first.ai}:null;
}
export function globalInvestmentBoard(s:Game,now:number){
 const rows=sovereigns.map(nation=>({nation,player:0,ai:0,ports:0}));
 for(const p of activePorts){for(const r of investmentBoard(s,p.id,now).rows){const total=rows.find(t=>t.nation===r.nation)!;total.player+=r.player;total.ai+=r.ai;if(r.player>0)total.ports++;}}
 return rankPlayerContributions(rows.sort((a,b)=>(b.player+b.ai)-(a.player+a.ai)));
}
// Player contributions alone determine every investment unlock and dividend.
// The AI ledger is a deterministic spectator simulation, never a player score.
export function recordNationalInvestment(s:Game,amount:number,now:number,port=s.port){
 ensureInvestmentClock(s,port,now);s.investmentTurnover+=amount;
 const n=portNation(port,s,now),board=investmentBoard(s,port,now),total=s.invested[port]||0;
 if(n==='독립')changeReputation(s,s.nationality,Math.floor(amount/200000),'자국 명의 자유항 투자');
 if(n==='독립'&&total>=1e7){for(const nation of sovereigns.filter(nation=>nation!==s.nationality&&nation!=='해적')){const invested=(s.nationalInvestments[port]?.[nation]||0)+(board.rows.find(r=>r.nation===nation)?.ai||0);if(invested>=1e8)changeReputation(s,nation,-2*Math.floor(amount/200000),'자유항 전체 투자국 경쟁 투자');}}
 if(n==='집행 전단'||n!=='독립'&&total+amount>=1e8)changeReputation(s,n,Math.floor(amount/200000),'영지 항만 투자');
 s.nationalInvestments[port]??={};s.nationalInvestments[port][s.nationality]=(s.nationalInvestments[port][s.nationality]||0)+amount;
}
export function migrateNationalInvestments(v:Record<string,any>){
 if(v.investmentTurnover===undefined)v.investmentTurnover=Object.values(v.invested??{}).reduce((n:number,x)=>n+Number(x),0);
 if(v.nationalInvestments===undefined)v.nationalInvestments=Object.fromEntries(Object.entries(v.invested??{}).map(([id,amount])=>[id,{'독립':amount}]));
 // Independent is a contribution bucket, never a reputation-bearing nation.
 if(v.reputations?.['독립']!==undefined){v.reputations={...v.reputations};delete v.reputations['독립'];}
 if(v.admiralXp===undefined)v.admiralXp=typeof v.admiral==='number'?{[v.admiral]:v.xp??0}:{};
 return v;
}

export const aiSurgeFields={aiSurges:z.record(z.record(z.number().int().nonnegative())).default({}),aiSurgeHour:z.number().int().default(-1),lastAISurgeAt:z.number().nonnegative().default(0)};
function decaySurges(s:Game,weeks=1){for(const ledger of Object.values(s.aiSurges))for(const n of Object.keys(ledger))for(let i=0;i<weeks&&ledger[n]>0;i++)ledger[n]=Math.floor(ledger[n]*9/10);}
// One deterministic check per real hour, with a shared 24-hour cooldown.
export function refreshAISurges(s:Game,now:number){
 const hour=Math.floor(now/3600000),first=s.aiSurgeHour<0?hour:s.aiSurgeHour+1;
 if(hour<s.aiSurgeHour)return;
 const holdings=Object.keys(s.invested).map(Number).filter(p=>s.invested[p]>0).sort((a,b)=>a-b);
 const replayStart=Math.max(first,hour-24*365);
 // Keep the bounded surge replay, but still depreciate every offline week.
 if(replayStart>first)decaySurges(s,weekNumber(replayStart*3600000-1)-weekNumber(first*3600000-1));
 for(let h=replayStart;h<=hour;h++){
  const at=h*3600000;if(at===weekStartAt(at))decaySurges(s);if(!holdings.length||at-s.lastAISurgeAt<86400000||hash(s.seed+h*7919)%1000>=125)continue;
  const port=holdings[hash(s.seed+h*3571)%holdings.length],rivals=sovereigns.filter(n=>n!==s.nationality),nation=rivals[hash(s.seed+h*131)%rivals.length];
  let principal=s.invested[port];const c=s.investmentClocks[port];for(let week=c?.weeks??0;c&&week<Math.floor((at-c.epoch)/WEEK_MS);week++)principal=Math.floor(principal*9/10);s.aiSurges[port]??={};s.aiSurges[port][nation]=Math.max(s.aiSurges[port][nation]||0,Math.ceil(principal*(1.01+(hash(h+s.seed)%15)/100))+1);s.lastAISurgeAt=at;
 }
 s.aiSurgeHour=hour;
}
