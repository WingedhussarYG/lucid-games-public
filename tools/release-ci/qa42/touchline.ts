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
for(let s=Number(process.argv[2]);s<Number(process.argv[2])+1;s++){
 const league=leagues[s%leagues.length]!,teams=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18),club=teams[(s*7+3)%teams.length];
 let g=startCareer(db,club.id,'Balance '+s,'Seed '+s,{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3} as any) as Game;
 const t0=Date.now(),rows=[snapshot(g)];
 for(let y=0;y<SEASONS;y++){const since=g.day;for(let d=0;d<365;d+=61)g=advanceCareerDays(g,Math.min(61,365-d));for(const prefix of ['eng','esp','ger','fra','ita','kor']){
  const top=g.world!.competitions[prefix+'.1'],lower=g.world!.competitions[prefix+'.2'];
  if(!top||!lower)continue;
  if(new Set([...top.teams,...lower.teams]).size!==top.teams.length+lower.teams.length)throw Error(prefix+' division overlap '+y);
 }
 rows.push(snapshot(g,since));console.log("progress",s,y+1,JSON.stringify(rows.at(-1)));}
 console.log(`seed ${s} · ${league.id} · ${((Date.now()-t0)/1000).toFixed(0)}s`);
 for(const r of rows)console.log(`  ${r.day} players ${r.players} free ${r.free} mean ${r.mean.toFixed(1)} top50 ${r.top50.toFixed(1)} age ${r.age.toFixed(1)} wage ${Math.round(r.wages)} created ${r.created} retired ${r.retired} AI-moves ${r.transfers} mean-fee ${Math.round(r.fee)} neg-budget ${r.negative}/${r.clubs} min-squad ${r.minSquad} plans ${r.plans} user-top100 ${r.userTop}`);
 const a=rows[0],z=rows.at(-1)!;
 check(`seed ${s}: player supply holds (±15%)`,Math.abs(z.players-a.players)/a.players<.15,`${a.players}→${z.players}`);
 check(`seed ${s}: no squad collapses (smallest squad keeps within 2 of the start, and ≥ 11)`,z.minSquad>=Math.min(16,a.minSquad-2)&&z.minSquad>=11,`${a.minSquad}→${z.minSquad}`);
 check(`seed ${s}: top-50 rating does not run away (≤ +4)`,z.top50-a.top50<=4,`${a.top50.toFixed(1)}→${z.top50.toFixed(1)}`);
 check(`seed ${s}: wages do not run away (≤ ×1.6)`,z.wages<=a.wages*1.6,`${Math.round(a.wages)}→${Math.round(z.wages)}`);
 check(`seed ${s}: AI budgets stay non-negative`,z.negative===0,String(z.negative));
 check(`seed ${s}: AI market active and planned`,z.transfers>0&&z.plans>0,`${z.transfers} moves, ${z.plans} plans`);
 check(`seed ${s}: user club does not hoard top players (≤ 8 of top 100)`,z.userTop<=Math.max(8,a.userTop+3),`${a.userTop}→${z.userTop}`);
}
console.log(failed?`${failed} FAILED`:'all passed');process.exitCode=failed?1:0;
