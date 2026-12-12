// Long careers: old seasons collapse so the save stops growing with history. A fresh career is given ten seasons of synthetic
// history (affiliate reports, trades, retirements, cash-book and office lines), saved and loaded.
// Usage: run-test.mjs <game> portable/save-compaction.test.ts
import fs from 'node:fs';import path from 'node:path';
import {createGame} from '../lib/game';
import {validateGame} from '../lib/saves';
import {compactHistory,detailCutoff} from '../lib/save-compaction';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8'));
const team=db.teams.find((t:any)=>t.league!=='CFB'&&t.playable).id;
const g:any=validateGame(JSON.parse(JSON.stringify(createGame(db,{manager:'테스트',team,mode:'manager',title:'t'}))));
check('a new career is left as it is',JSON.stringify(compactHistory(structuredClone(g)))===JSON.stringify(g));
check('cutoff is the start of the previous season',detailCutoff('2036-09-10')==='2035-08-01'&&detailCutoff('2036-07-31')==='2034-08-01');
const day='2036-09-10',year=2036;g.day=day;g.year=year;
const months=(n:number)=>Array.from({length:n},(_,i)=>new Date(Date.parse('2036-09-01')-i*30*864e5).toISOString().slice(0,10));
const m=g.management;const report=m.reports[0];
m.reports=months(120).map((date,i)=>({...(report||{}),id:'r'+i,affiliation:'a',date,club:team,partner:team,cash:0,payroll:0,manager:'',board:'',revenue:0,cost:0,players:[]}));
m.trades=months(120).map((date,i)=>({date,buyer:team,seller:team,player:'p'+i,playerName:'P',exchange:'',value:1,ai:true}));
m.retired=Array.from({length:10},(_,i)=>2027+i).flatMap(y=>[{id:'a'+y,name:'A',year:y},{id:'c'+y,name:'C',year:y,job:'coach',employer:team}]);
if(g.managerFeatures?.accounts)g.managerFeatures.accounts.entries=months(120).map((date,i)=>({id:i+1,date,category:'other',label:'t',amount:1}));
if(g.office)g.office.entries=months(120).map((d,i)=>({id:'o'+i,day:d,category:'other',label:'t',amount:1}));
const history=JSON.stringify([g.history,m.records,g.career]);const before=JSON.stringify(g).length;
const loaded:any=validateGame(JSON.parse(JSON.stringify(g)));const after=JSON.stringify(loaded).length;const cutoff=detailCutoff(day);
check('load compacts the save',after<before,`${before} → ${after} bytes`);
check('affiliate reports and trades: this and last season',loaded.management.reports.length>0&&loaded.management.reports.every((r:any)=>r.date>=cutoff)&&loaded.management.trades.length>0&&loaded.management.trades.every((t:any)=>t.date>=cutoff));
check('retirements: last two years, staff hires kept',loaded.management.retired.filter((r:any)=>r.year>=year-1).length===4&&loaded.management.retired.filter((r:any)=>r.year<year-1).every((r:any)=>r.job)&&loaded.management.retired.filter((r:any)=>r.job).length===10);
if(loaded.managerFeatures?.accounts)check('cash book lines: this and last season; months kept',loaded.managerFeatures.accounts.entries.every((e:any)=>e.date>=cutoff)&&loaded.managerFeatures.accounts.months.length===g.managerFeatures.accounts.months.length);
if(loaded.office)check('office lines: this and last season',loaded.office.entries.length>0&&loaded.office.entries.every((e:any)=>e.day>=cutoff));
check('season history, team records and career untouched',JSON.stringify([loaded.history,loaded.management.records,loaded.career])===history);
const again=JSON.stringify(loaded);check('idempotent',JSON.stringify(compactHistory(JSON.parse(again)))===again);
console.log(failed?`${failed} FAILED`:'all checks passed');process.exitCode=failed?1:0;
