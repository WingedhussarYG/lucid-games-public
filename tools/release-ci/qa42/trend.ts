// Backlog AI-03: several seeds (different user clubs and career ids) over several seasons with no user action.
// Prints per season: players, free agents, mean and top-50 rating, mean wage, players improving/declining, AI moves,
// AI clubs below zero cash, clubs missing a role, and the user's share of the top 50. Fails on collapse (the pool or a
// squad empties, many clubs broke), runaway (ratings or wages climbing beyond limits) or user bias (the user's idle
// club gathering top players). usage: node portable/run-tests.mjs balance-seasons -- [seeds=2] [seasons=2]
import {createCareer,newSeason,validateSave} from '@game/lib/engine';
import {CLUBS} from '@game/lib/catalog';
import {ROLES} from '@game/lib/heroes';
import type {GameState} from '@game/lib/types';
const args=process.argv.slice(2),SEEDS=Number(args[0]||2),SEASONS=Number(args[1]||2);
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const mean=(a:number[])=>a.length?a.reduce((x,y)=>x+y,0)/a.length:0;
function snap(s:GameState,prev?:Map<string,number>){
 const signed=s.players.filter(p=>p.team&&CLUBS.some(c=>c.id===p.team)),top=[...signed].sort((a,b)=>b.rating-a.rating).slice(0,50);
 const cash=Object.values(s.aiClubs?.cash||{}),moves=(s.aiClubs?.moves||[]).filter(m=>m.y===s.year-1);
 // the user's idle club is left out: with no manager action its contracts simply run out
 const ai=CLUBS.filter(c=>c.id!==s.club),missing=ai.filter(c=>!ROLES.every(r=>s.players.some(p=>p.team===c.id&&p.role===r))).length;
 let up=0,down=0;if(prev)for(const p of s.players){const r=prev.get(p.id);if(r===undefined)continue;if(p.rating>r+.5)up++;else if(p.rating<r-.5)down++;}
 return {year:s.year,players:s.players.length,free:s.players.filter(p=>!p.team).length,mean:mean(signed.map(p=>p.rating)),top50:mean(top.map(p=>p.rating)),wage:mean(signed.map(p=>p.salary)),up,down,
  signings:moves.filter(m=>m.kind==='sign').length,releases:moves.filter(m=>m.kind==='release').length,negative:cash.filter(v=>v<0).length,missing,minSquad:Math.min(...ai.map(c=>s.players.filter(p=>p.team===c.id).length)),userTop:top.filter(p=>p.team===s.club).length};
}
const fmt=(r:ReturnType<typeof snap>)=>`${r.year} players ${r.players} free ${r.free} mean ${r.mean.toFixed(1)} top50 ${r.top50.toFixed(1)} wage ${Math.round(r.wage/1000)}k up ${r.up} down ${r.down} signings ${r.signings} releases ${r.releases} negative ${r.negative} missing ${r.missing} minSquad ${r.minSquad} userTop ${r.userTop}`;

const src=[0,0,0,0];
(globalThis as any).__growthTest42=(year,list)=>{
 src[0]+=list.training;src[1]+=list.match;src[2]+=list.ageing;src[3]++;
};
for(let k=Number(process.argv[2]);k<Number(process.argv[2])+1;k++){
 const c=CLUBS[(k*17+5)%CLUBS.length];let s=createCareer({club:c.id,mode:'manager',manager:'Balance',national:null,sandbox:false,slot:1});s.id='career-balance-'+k;
 const t0=Date.now(),first=snap(s);console.log(`seed ${k} start ${fmt(first)}`);
 for(let y=0;y<SEASONS;y++){const prev=new Map(s.players.map(p=>[p.id,p.rating]));src.fill(0);s=newSeason(s);
 const now=new Set(s.players.map(p=>p.id));
 const born=s.players.filter(p=>!prev.has(p.id)).length,exits=Array.from(prev.keys()).filter(id=>!now.has(id)).length;
 const signed=s.players.filter(p=>p.team);
 const quantile=(a:number[])=>{a.sort((a,b)=>a-b);return [0,.1,.5,.9,1].map(p=>+a[Math.floor(p*(a.length-1))].toFixed(2))};
 const range=quantile(signed.map(p=>p.rating)),salaries=quantile(signed.map(p=>p.salary));
 const from=src.map(n=>Math.round(n*100)/100);
 console.log('G1',JSON.stringify({k,y:y+1,born,exits,from,range,salaries}));
 check('growth, matches and ageing',from[0]>0&&from[1]>=0&&from[2]<0&&from[3]>0&&s.players.length===prev.size+born-exits);
 const r=snap(s,prev);console.log(`seed ${k} season ${y+1} ${fmt(r)} (${((Date.now()-t0)/1000).toFixed(0)}s)`);
  check(`seed ${k} y${y+1}: save is valid`,validateSave(JSON.parse(JSON.stringify(s))));
  check(`seed ${k} y${y+1}: no collapse of the player pool`,r.players>=300&&r.players<1500,`${r.players}`);
  check(`seed ${k} y${y+1}: every AI club keeps five roles and five players`,r.missing===0&&r.minSquad>=5,`missing ${r.missing}, smallest ${r.minSquad}`);
  check(`seed ${k} y${y+1}: ratings neither collapse nor run away`,r.mean>first.mean-5&&r.mean<first.mean+5&&r.top50<first.top50+6&&r.top50>first.top50-6,`mean ${first.mean.toFixed(1)}→${r.mean.toFixed(1)}, top50 ${first.top50.toFixed(1)}→${r.top50.toFixed(1)}`);
  check(`seed ${k} y${y+1}: players both improve and decline`,r.up>20&&r.down>20,`up ${r.up}, down ${r.down}`);
  check(`seed ${k} y${y+1}: wages do not run away`,r.wage<first.wage*1.6,`${Math.round(first.wage)}→${Math.round(r.wage)}`);
  check(`seed ${k} y${y+1}: AI clubs keep trading`,r.signings>=5,`${r.signings} signings, ${r.releases} releases`);
  check(`seed ${k} y${y+1}: AI clubs stay solvent`,r.negative<=Math.ceil(CLUBS.length*.1),`${r.negative} below zero`);
  check(`seed ${k} y${y+1}: no user bias (idle club does not gather top players)`,r.userTop<=Math.max(5,first.userTop+1),`${first.userTop}→${r.userTop}`);
 }
}
console.log(failed?failed+' check(s) failed':'all checks passed');if(failed)process.exit(1);
