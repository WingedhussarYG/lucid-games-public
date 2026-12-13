import fs from 'node:fs';
import {createGame} from '@game/lib/game';
import {simulationStep} from '@game/lib/simulation-engine';
import {validateGame} from '@game/lib/saves';
import {overall} from '@game/lib/rules';
import {sizes,kb,breakdown,diffReport} from './size-util';
const root=process.env.GAME_ROOT!;const db=JSON.parse(fs.readFileSync(root+'/public/data/baseball.json','utf8'));
const SEASONS=Number(process.argv[2]||10),mode=process.argv[3]||'manager';
const g:any=createGame(db,{manager:'Size',title:'t',teamId:db.teams[0].id,mode,sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,777);
const mean=(a:number[])=>a.length?a.reduce((x,y)=>x+y,0)/a.length:0;
const strength=()=>{const team=new Map(g.teams.map((t:any)=>[t.id,t]));const by=new Map<string,number[]>();for(const p of g.players)(by.get(p.team)||by.set(p.team,[]).get(p.team))!.push(overall(p));
 const out:string[]=[],count=new Map<string,number>();for(const p of g.players){const t:any=team.get(p.team);const k=t?t.league+(t.league==='NAT'?(p.generated?'g':'r')+(p.age>=24?'A':'Y'):''):p.team;count.set(k,(count.get(k)||0)+1);}
 for(const lg of ['GLB','KDL','JDL','NAT']){const ts=g.teams.filter((t:any)=>t.league===lg&&(lg!=='NAT'||!t.squad||t.squad==='SENIOR'));const v=ts.map((t:any)=>{const s=(by.get(t.id)||[]).sort((a,b)=>b-a).slice(0,26);return mean(s);}).filter(Boolean);out.push(`${lg} top26 ${mean(v).toFixed(2)} sd ${Math.sqrt(mean(v.map(x=>(x-mean(v))**2))).toFixed(2)}`);}
 return out.join(' | ')+'\n   counts '+[...count].sort().map(([k,n])=>k+':'+n).join(' ');};
const rep=(tag:string)=>{const v=validateGame(JSON.parse(JSON.stringify(g)));const z=sizes(v);const b=breakdown(v,5000);console.log(`${tag} ${g.day} raw ${kb(z.raw)} gz ${kb(z.gz)} players ${g.players.length}`);console.log('   '+strength());return b;};
let prev=rep('start');const t0=Date.now(),y0=g.year;let last=g.year;
while(g.year<y0+SEASONS){simulationStep(g,`${g.year+1}-03-05`);if(g.year!==last){last=g.year;const b=rep(`season ${g.year-y0} ${((Date.now()-t0)/1000).toFixed(0)}s`);console.log(diffReport(prev,b));prev=b;const y=g.year-y0;if(process.env.DUMP&&(y===3||y===SEASONS))fs.writeFileSync(process.env.DUMP+"-"+y+".json",JSON.stringify(g));}}

