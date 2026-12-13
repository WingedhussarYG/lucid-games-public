import fs from 'node:fs';
import {createGame,advanceCalendar,newSeason} from '@game/lib/game';
import {draftToUser} from '@game/lib/football-career';
import {seasonDate} from '@game/lib/football-season';
import {validateGame,encodeGame} from '@game/lib/saves';

const root=process.env.GAME_ROOT!;const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
const SEASONS=Number(process.argv[2]||10),mode=(process.argv[3]||'manager') as any;
const team=db.teams.filter((t:any)=>t.league==='AGL'&&t.playable)[Number(process.argv[4])*3].id;let g:any=createGame(db,{manager:"Series "+process.argv[4],team,mode,title:'t'});

const rep=(tag:string)=>{let v=validateGame(JSON.parse(JSON.stringify(g)))
for(const league of ['CFB','AGL']){
const teams=g.teams.filter(t=>t.playable&&t.league===league)
const levels=teams.map(t=>g.players.filter(p=>p.team===t.id).map(p=>p.rating).sort((a,b)=>b-a).slice(0,22).reduce((a,b)=>a+b,0)/22)
console.log(tag,g.year,league,teams.length,+Math.min(...levels).toFixed(2),+(levels.reduce((a,b)=>a+b,0)/levels.length).toFixed(2),+Math.max(...levels).toFixed(2))
}
}
let prev=rep('start');const t0=Date.now(),start=g.year;
for(let y=1;y<=SEASONS;y++){const end=`${g.year+1}-07-31`;while(g.day<end){const d=new Date(Date.parse(g.day+'T12:00:00Z')+14*86400000).toISOString().slice(0,10);g=advanceCalendar(g,d>end?end:d);if(!g.draft.complete&&g.day>=seasonDate.draft(g.draft.year))draftToUser(g,true);}
 g=newSeason(g);const b=rep(`season ${y} ${((Date.now()-t0)/1000).toFixed(0)}s`);}
