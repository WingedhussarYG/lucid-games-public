import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '@game/lib/game';
import {startCareer} from '@game/lib/career';
import {advanceCareerDays} from '@game/lib/career-calendar';
import {packGame} from '@game/lib/save-wire';
import {sizes,kb,breakdown,diffReport} from './size-util';
const root=process.env.GAME_ROOT!,SEASONS=Number(process.argv[2]||10),mode=process.argv[3]||'manager';
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')!,club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[3];
let g=startCareer(db,club.id,'Size','Seed',{mode,job:'club',nation:'KORS',style:'corporate',wealth:3} as any) as Game;
let prev=breakdown(packGame(g).game);const s0=sizes(packGame(g));console.log('start',kb(s0.raw),kb(s0.gz));
const t0=Date.now();
for(let y=1;y<=SEASONS;y++){for(let d=0;d<365;d+=61)g=advanceCareerDays(g,Math.min(61,365-d));
 const p=packGame(g),s=sizes(p),b=breakdown(p.game);console.log(`season ${y} day ${g.day} raw ${kb(s.raw)} gz ${kb(s.gz)} players ${g.players.length} ${((Date.now()-t0)/1000).toFixed(0)}s`);console.log(diffReport(prev,b));prev=b;
 if(process.env.DUMP&&(y===SEASONS||y===3))fs.writeFileSync(process.env.DUMP+"-"+y+".json",JSON.stringify(g));}
