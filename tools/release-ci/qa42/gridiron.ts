import fs from 'node:fs';
import {createGame,advanceCalendar,newSeason} from '@game/lib/game';
import {draftToUser} from '@game/lib/football-career';
import {seasonDate} from '@game/lib/football-season';
import {validateGame,encodeGame} from '@game/lib/saves';
import {sizes,kb,breakdown,diffReport} from './size-util';
const root=process.env.GAME_ROOT!;const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
const SEASONS=Number(process.argv[2]||10),mode=(process.argv[3]||'manager') as any;
const team=db.teams.filter((t:any)=>['AGL','NFL'].includes(t.league)&&t.playable)[Number(process.argv[4])*5].id;let g:any=createGame(db,{manager:'Balance'+process.argv[4],team,mode,title:'t'});
const rep=(tag:string)=>{const pro=g.teams.filter((t:any)=>['NFL','AGL'].includes(t.league)&&t.playable);
const rosters=pro.map((t:any)=>g.players.filter((p:any)=>p.team===t.id));
const squads=rosters.map((ps:any[])=>ps.length),b=pro.map((t:any)=>t.budget);
const stats=(arr:number[])=>{if(!arr.length||!arr.every(Number.isFinite))throw Error('nonfinite sample');return [Math.min(...arr),Math.round(10*arr.reduce((a,x)=>a+x,0)/arr.length)/10,Math.max(...arr)]};
console.log('pro',process.argv[4], tag,JSON.stringify({squads:stats(squads),age:stats(rosters.flat().map((p:any)=>p.age)),rating:stats(rosters.flat().map((p:any)=>p.rating)),budget:stats(b),negative:b.filter((n:number)=>n<0).length}));
const v=validateGame(JSON.parse(JSON.stringify(g)));const enc=encodeGame(v);const z=sizes(v);const report=breakdown(v,5000);console.log(`${tag} ${g.day} raw ${kb(z.raw)} gz ${kb(z.gz)} encoded ${kb(Buffer.byteLength(enc))} players ${g.players.length}`);return report;};
let prev=rep('start');const t0=Date.now(),start=g.year;
for(let y=1;y<=SEASONS;y++){const end=`${g.year+1}-07-31`;while(g.day<end){const d=new Date(Date.parse(g.day+'T12:00:00Z')+14*86400000).toISOString().slice(0,10);g=advanceCalendar(g,d>end?end:d);if(!g.draft.complete&&g.day>=seasonDate.draft(g.draft.year))draftToUser(g,true);}
 g=newSeason(g);const b=rep(`season ${y} ${((Date.now()-t0)/1000).toFixed(0)}s`);prev=b;if(process.env.DUMP&&(y===3||y===SEASONS))fs.writeFileSync(process.env.DUMP+"-"+y+".json",JSON.stringify(g));}

