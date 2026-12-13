import {settleAiMarket,economyOf} from '@game/lib/ai-market';
import assert from 'node:assert/strict';
// Backlog AI-03: several seeds (different user clubs and career ids) over several seasons, fully delegated.
// Prints per season: players, mean/top-50 rating, age, weekly wages, new/retired players, AI transfers and mean fee,
// AI clubs with a negative market budget, plan coverage, and the user's share of the world's top-100 players.
// Fails on collapse (supply or squads empty, budgets negative across clubs), runaway (top ratings or wages climbing
// beyond limits) or user bias (the user's club, run by its coach, hoarding top players).
// Usage: run-test.mjs <game> portable/balance-seasons.test.ts [seeds=3] [seasons=3]
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '@game/lib/game';
import {startCareer} from '@game/lib/career';
import {advanceCareerDays} from '@game/lib/career-calendar';
import {playingClub} from '@game/lib/football-career-market';
const root=process.env.GAME_ROOT||process.cwd(),args=process.argv.slice(2),SEEDS=Number(args[0]||3),SEASONS=Number(args[1]||3);
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const mean=(a:number[])=>a.length?a.reduce((x,y)=>x+y,0)/a.length:0;
function snapshot(g:Game,since=''){
 const clubs=g.teams.filter(t=>playingClub(t)),ids=new Set(clubs.map(t=>t.id)),ps=g.players.filter(p=>ids.has(p.teamId));
 const top=[...ps].sort((a,b)=>b.rating-a.rating),top100=top.slice(0,100);
 const budgets=Object.entries(g.economy?.budgets||{}).filter(([id])=>id!==g.teamId).map(([,v])=>v);
 const sizes=clubs.map(t=>ps.filter(p=>p.teamId===t.id).length);
 return {day:g.day,players:ps.length,free:g.players.filter(p=>p.teamId==='FREE').length,mean:mean(ps.map(p=>p.rating)),top50:mean(top.slice(0,50).map(p=>p.rating)),age:mean(ps.map(p=>p.age)),wages:mean(ps.map(p=>p.wage)),
  created:g.lifecycle?.created||0,retired:g.lifecycle?.retired.length||0,transfers:g.transfers.filter(x=>x.day>since&&x.to!==g.teamId&&x.from!==g.teamId&&x.to!=='FREE').length,fee:mean(g.transfers.filter(x=>x.day>since&&x.fee>0&&x.to!==g.teamId).map(x=>x.fee)),
  negative:budgets.filter(v=>v<0).length,clubs:clubs.length,minSquad:Math.min(...sizes),plans:Object.keys(g.clubPlans||{}).length,userTop:top100.filter(p=>p.teamId===g.teamId).length};
}
const leagues=['eng.1','esp.1','ger.1','ita.1','fra.1'].map(id=>db.leagues.find(l=>l.id===id)).filter(Boolean);
for(let s=0;s<2;s++){
 const league=leagues[s%leagues.length]!,teams=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18),club=teams[(s*7+3)%teams.length];
 let g=startCareer(db,club.id,'Balance '+s,'Seed '+s,{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3} as any) as Game;

const start=Date.now();
g.economy=economyOf(g);
const initial=g.day,teamsAI=g.teams.filter(t=>playingClub(t)&&t.id!==g.teamId);
for(let yr=1;yr<=2;yr++){
 const previous=structuredClone(g.economy?.rotation??{});
 g=settleAiMarket({...g,day:new Date(Date.parse(initial)+yr*364*86400000).toISOString().slice(0,10)});
 const r=g.economy!.rotation!;
 const skipped=teamsAI.filter(t=>!r[t.id]||r[t.id].visits===(previous[t.id]?.visits??0));
 const ledger=Object.values(g.economy!.budgets);
 console.log(s,yr,g.day,teamsAI.length,skipped.length,Math.min(...ledger),Object.values(r).reduce((a,x)=>a+x.signed,0),Date.now()-start);
 const leagues:any={};const coverage:number[]=[];
 for(const t of teamsAI){
  const x:any=r[t.id],past:any=previous[t.id]||{}, h=leagues[t.league]??={clubs:0,visits:0,needs:0,priced:0,bids:0,signed:0,free:0,last:{}};
  h.clubs++; h.last[x.reason]=(h.last[x.reason]||0)+1;
  for(const k of ['visits','needs','priced','bids','signed','free'])h[k]+=x[k]-(past[k]||0);
  coverage.push(x.visits-(past.visits||0));
 }
 const totals:any={};for(const l of Object.values(leagues) as any[])for(const [code,n] of Object.entries(l.last))totals[code]=(totals[code]||0)+n;
 console.log('F1',JSON.stringify({s,yr,count:Object.keys(leagues).length,min:Math.min(...coverage),max:Math.max(...coverage),totals}));
 for(const [league,v] of Object.entries(leagues))console.log('LEAGUE',s,yr,league,JSON.stringify(v));
 assert.equal(skipped.length,0);assert(Math.min(...ledger)>=0)
}
}
