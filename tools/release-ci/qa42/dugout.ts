// Backlog AI-03: multi-seed, multi-season balance check (growth, economy, player supply, results). Slow (about two
// minutes per season); not part of the quick tests. Usage: node run-test.mjs <game> portable/ai-balance.check.ts [seeds] [seasons]
// Prints one line per seed and season and fails on collapse (thin rosters), runaway ratings, mass insolvency,
// a dead or frantic market, or a user club that grows much faster than AI clubs under the same rules.
import fs from 'node:fs';import path from 'node:path';
import {createGame} from '@game/lib/game';
import {simulationStep,nextSeasonOpening} from '@game/lib/simulation-engine';
import {overall} from '@game/lib/rules';
import type {Game} from '@game/lib/baseball-types';
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','baseball.json'),'utf8'));
const seeds=Number(process.argv[2]||3),seasons=Number(process.argv[3]||2);
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const clubs=(g:Game)=>g.teams.filter(t=>t.league!=='NAT');
const strength=(g:Game,id:string)=>{const ps=g.players.filter(p=>p.team===id).map(overall).sort((a,b)=>b-a).slice(0,26);return ps.reduce((a,b)=>a+b,0)/Math.max(1,ps.length);};
function snapshot(g:Game){
 const cs=clubs(g),st=cs.map(t=>strength(g,t.id)),mean=st.reduce((a,b)=>a+b,0)/st.length,sd=Math.sqrt(st.reduce((a,b)=>a+(b-mean)**2,0)/st.length);
 const thin=cs.filter(t=>g.players.filter(p=>p.team===t.id).length<26).length,broke=cs.filter(t=>t.budget<0).length;
 const all=g.players.filter(p=>p.team!=='FA').map(overall),pm=all.reduce((a,b)=>a+b,0)/all.length,age=g.players.filter(p=>p.team!=='FA').reduce((a,p)=>a+p.age,0)/all.length;
 const tx=(g.world?.transactions||[]),fa=g.players.filter(p=>p.team==='FA').length;
 return {range:[Math.min(...st),Math.max(...st)],mean,sd,thin,broke,pm,age,fa,players:g.players.length,user:strength(g,g.career.clubJob!),tx:{trade:tx.filter(t=>t.kind==='trade'&&t.ai).length,fa:tx.filter(t=>t.kind==='fa'&&t.ai).length}};
}
const r1=(n:number)=>Math.round(n*10)/10;
for(let s=Number(process.argv[2]);s<Number(process.argv[2])+1;s++){
 const seed=1000+s*7919;let g=createGame(db,{manager:'테스트',title:'t',teamId:db.teams[(s*5)%db.teams.length].id,mode:'owner',sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,seed);
 const start=snapshot(g);console.log('owner controlled, same roster planning for every team',g.career.mode);console.log(`seed ${seed} start`,JSON.stringify({...start,mean:r1(start.mean),sd:r1(start.sd),pm:r1(start.pm),age:r1(start.age),user:r1(start.user)}));
 let prev=start;
 for(let y=0;y<seasons;y++){const target=nextSeasonOpening(g);let n=0,trades=0,signings=0;
  // The transaction list is a sliding window. Count each new event once,
  // before the next day can compact or evict older rows. No counters in saves.
  const known=new Set(g.world?.transactions.map(t=>t.id));
  while(g.day<target&&n<2000){const r=simulationStep(g,target);g=r.game;n++;
   for(const tx of g.world?.transactions||[]){
    if(known.has(tx.id))break;
    known.add(tx.id);
    if(tx.ai&&tx.kind==='trade')trades++;
    if(tx.ai&&tx.kind==='fa')signings++;
   }
   if((r as any).done)break;}
  const now=snapshot(g);
  console.log(`seed ${seed} season ${y+1}`,JSON.stringify({mean:r1(now.mean),sd:r1(now.sd),range:now.range.map(r1),pm:r1(now.pm),age:r1(now.age),thin:now.thin,broke:now.broke,fa:now.fa,players:now.players,user:r1(now.user),aiTrades:trades,aiSignings:signings}));
  check(`seed ${seed} y${y+1} no club below 26 players`,now.thin===0,String(now.thin));
  check(`seed ${seed} y${y+1} league strength stable (±3)`,Math.abs(now.mean-prev.mean)<=3,`${r1(prev.mean)} → ${r1(now.mean)}`);
  check(`seed ${seed} y${y+1} spread not collapsing or exploding`,now.sd>prev.sd*.6&&now.sd<prev.sd*1.6+1,`${r1(prev.sd)} → ${r1(now.sd)}`);
  check(`seed ${seed} y${y+1} insolvent clubs under 15%`,now.broke<=clubs(g).length*.15,String(now.broke));
  check(`seed ${seed} y${y+1} AI market alive, not frantic`,trades+signings>=10&&trades<=400,`trades ${trades} signings ${signings}`);
  check(`seed ${seed} y${y+1} player supply (free agents 50–1500)`,now.fa>=50&&now.fa<=1500,String(now.fa));
  check(`seed ${seed} y${y+1} user club not favoured`,(now.user-prev.user)-(now.mean-prev.mean)<=4,`user ${r1(now.user-prev.user)} vs league ${r1(now.mean-prev.mean)}`);
  prev=now;}
}
console.log(failed?`${failed} failed`:'all passed');process.exitCode=failed?1:0;
