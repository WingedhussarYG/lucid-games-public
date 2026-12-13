import fs from 'node:fs';
import {createGame,advanceCalendar,newSeason} from '@game/lib/game';
import {draftToUser} from '@game/lib/football-career';
import {seasonDate} from '@game/lib/football-season';
import {validateGame,encodeGame} from '@game/lib/saves';
import {sizes,kb,breakdown,diffReport} from './size-util';
const root=process.env.GAME_ROOT!;const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
const SEASONS=Number(process.argv[2]||10),mode=(process.argv[3]||'manager') as any;
const team=db.teams.filter((t:any)=>t.league==='AGL'&&t.playable)[0].id;let g:any=createGame(db,{manager:'Size',team,mode,title:'t'});
const rep=(tag:string)=>{const v=validateGame(JSON.parse(JSON.stringify(g)));const enc=encodeGame(v);const z=sizes(v);const b=breakdown(v,5000);console.log(`${tag} ${g.day} raw ${kb(z.raw)} gz ${kb(z.gz)} encoded ${kb(Buffer.byteLength(enc))} players ${g.players.length}`);return b;};
let prev=rep('start');const t0=Date.now(),start=g.year;
for(let y=1;y<=SEASONS;y++){const end=`${g.year+1}-07-31`;while(g.day<end){const d=new Date(Date.parse(g.day+'T12:00:00Z')+14*86400000).toISOString().slice(0,10);g=advanceCalendar(g,d>end?end:d);if(!g.draft.complete&&g.day>=seasonDate.draft(g.draft.year))draftToUser(g,true);}
 g=newSeason(g);const b=rep(`season ${y} ${((Date.now()-t0)/1000).toFixed(0)}s`);console.log(diffReport(prev,b));prev=b;if(process.env.DUMP&&(y===3||y===SEASONS))fs.writeFileSync(process.env.DUMP+"-"+y+".json",JSON.stringify(g));}

