// Long careers: old seasons collapse so the save stops growing with history. A fresh career is given ten seasons of synthetic
// history (archive, retirements, cash-book and office lines, affiliate reports), saved and loaded.
// Checks: older detail is gone after a load, the recent windows and the summaries are kept, the result is idempotent and
// still validates, and the simulation reads (latest archive per competition, four-year champion window) are unchanged.
// Usage: run-test.mjs <game> portable/save-compaction.test.ts
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '../lib/game';
import {startCareer} from '../lib/career';
import {packGame} from '../lib/save-wire';
import {validateGame} from '../lib/saves';
import {compactHistory,detailCutoff,ARCHIVE_PER_COMPETITION} from '../lib/save-compaction';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[2];
const g=startCareer(db,club.id,'Tester','Compact',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any) as Game;
check('cutoff is the start of the previous season',detailCutoff('2036-09-10')==='2035-08-01'&&detailCutoff('2036-03-01')==='2034-08-01');
// Ten seasons of history, as a 2036/37 save would hold it.
const day='2036-09-10',year=2036;g.day=day;g.year=year;
const comps=['eng.1','eng.cup','eufc.masters'];const archive:any[]=[];
for(let y=2026;y<2036;y++)for(const c of comps)archive.push({competition:c,name:c,year:y,champion:club.id,ranking:[club.id,'x'],promoted:[],relegated:[]});
if(g.world)g.world.archive=archive;
g.lifecycle={year,created:0,retired:Array.from({length:10},(_,i)=>2027+i).flatMap(y=>[{id:'real'+y,name:'R'+y,year:y,day:y+'-06-30'},{id:'gen:x:'+y+':1',name:'G'+y,year:y},{id:'coach'+y,name:'C'+y,year:y,job:'coach' as const,employer:club.id}])};
const accounts=(g.managerFeatures as any)?.accounts;
if(accounts)accounts.entries=Array.from({length:120},(_,i)=>({id:i+1,date:new Date(Date.parse('2036-09-01')-i*30*864e5).toISOString().slice(0,10),category:'other',label:'t',amount:1}));
if(g.office)g.office.entries=Array.from({length:120},(_,i)=>({id:'o'+i,day:new Date(Date.parse('2036-09-01')-i*30*864e5).toISOString().slice(0,10),category:'other',label:'t',amount:1}));
const freeAgent={name:'Free Agent'};
g.transfers=Array.from({length:40},(_,i)=>{const d=new Date(Date.parse('2036-09-01')-i*90*864e5).toISOString().slice(0,10);return i%10===0?{player:'Own'+i,from:'x',to:g.teamId,fee:5,day:d}:{player:'P'+i,from:'a',to:'b',fee:1,day:d};});
g.transfers.push({player:freeAgent.name,from:'old-club',to:'FREE',fee:0,day:'2030-07-01'});
const before=JSON.stringify(packGame(g)).length;
const loaded=validateGame(JSON.parse(JSON.stringify(packGame(g))));
const after=JSON.stringify(packGame(loaded)).length;
check('load compacts the save',after<before,`${before} → ${after} bytes`);
if(loaded.world){
 const per=new Map<string,number[]>();for(const a of loaded.world.archive)per.set(a.competition,[...(per.get(a.competition)||[]),a.year]);
 check('archive keeps the newest seasons of each competition',[...per.values()].every(ys=>ys.length===ARCHIVE_PER_COMPETITION&&ys.at(-1)===2035&&ys[0]===2036-ARCHIVE_PER_COMPETITION),JSON.stringify([...per]));
 const latest=(id:string)=>[...loaded.world!.archive].reverse().find(a=>a.competition===id),old=(id:string)=>[...archive].reverse().find(a=>a.competition===id);
 check('latest final per competition unchanged',comps.every(c=>JSON.stringify(latest(c))===JSON.stringify(old(c))));
 check('four-year champion window unchanged',loaded.world.archive.filter(a=>a.year>=year-4).length===archive.filter(a=>a.year>=year-4).length);
}else console.log('skip archive checks (no world in this career)');
const r=loaded.lifecycle!.retired;
check('retirements: last two years kept',r.filter(x=>x.year>=year-1).length===6,String(r.length));
check('retirements: older ones only if they joined a staff',r.filter(x=>x.year<year-1).every(x=>x.job)&&r.filter(x=>x.job).length===10);
const cutoff=detailCutoff(day);
if(accounts){const e=(loaded.managerFeatures as any).accounts.entries;check('cash book lines: this and last season only',e.length>0&&e.every((x:any)=>x.date>=cutoff),String(e.length));check('monthly totals kept',(loaded.managerFeatures as any).accounts.months.length===accounts.months.length);}
if(loaded.office)check('office lines: this and last season only',loaded.office.entries.length>0&&loaded.office.entries.every(x=>x.day>=cutoff),String(loaded.office.entries.length));
{const withFree={...loaded,transfers:g.transfers,players:[...loaded.players,{...loaded.players[0],id:'free-test',name:freeAgent.name,teamId:'FREE'}]};
const t=compactHistory(withFree).transfers,cut=detailCutoff(day);
check('load drops old transfer lines',loaded.transfers.length<g.transfers.length,String(loaded.transfers.length));
check('transfers: other clubs\' old moves dropped, own club and recent kept',t.every(x=>x.day>=cut||x.to===g.teamId||x.to==='FREE')&&t.filter(x=>x.to===g.teamId).length===4&&t.length<g.transfers.length,String(t.length));
check('transfers: a free agent keeps his last club',t.find(x=>x.player===freeAgent.name&&x.to==='FREE')?.from==='old-club');}
check('records and season history untouched',JSON.stringify(loaded.records)===JSON.stringify(g.records)&&JSON.stringify(loaded.history)===JSON.stringify(g.history));
const again=compactHistory(loaded);
const reloaded=validateGame(JSON.parse(JSON.stringify(packGame(loaded))));
check('idempotent',again===loaded&&reloaded.lifecycle!.retired.length===r.length&&reloaded.world?.archive.length===loaded.world?.archive.length);
const fresh=startCareer(db,club.id,'Tester','Fresh',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any) as Game;
check('a new career is left as it is',compactHistory(fresh)===fresh);
console.log(failed?`${failed} FAILED`:'all checks passed');process.exitCode=failed?1:0;
