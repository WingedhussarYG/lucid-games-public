// Long careers: old seasons collapse so the save stops growing with history. A fresh career is given ten seasons of synthetic
// history (affiliate reports, transactions, retirements, cash-book and office lines), saved and loaded.
// Usage: run-test.mjs <game> portable/save-compaction.test.ts
import fs from 'node:fs';import path from 'node:path';
import {createGame} from '../lib/game';
import {validateGame} from '../lib/saves';
import {compactHistory,detailCutoff} from '../lib/save-compaction';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','baseball.json'),'utf8'));
const g:any=validateGame(JSON.parse(JSON.stringify(createGame(db,{manager:'테스트',title:'t',teamId:db.teams[0].id,mode:'manager',sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,777))));
check('a new career is left as it is',JSON.stringify(compactHistory(structuredClone(g)))===JSON.stringify(g));
check('cutoff is the start of the previous season',detailCutoff('2036-05-10')==='2035-03-01'&&detailCutoff('2036-02-20')==='2034-03-01');
const day='2036-05-10',year=2036;g.day=day;g.year=year;const team=g.teams[0].id;
const months=(n:number)=>Array.from({length:n},(_,i)=>new Date(Date.parse('2036-05-01')-i*30*864e5).toISOString().slice(0,10));
const w=g.world;
w.reports=months(120).map((date,i)=>({id:'r'+i,date,affiliation:'a',team,partner:team,income:0,cost:0,cash:0,payroll:0,board:'',players:[]}));
w.transactions=months(120).map((date,i)=>({id:'t'+i,date,kind:'fa',from:team,to:team,players:[],names:[],cash:0,ai:true}));
w.retired=Array.from({length:10},(_,i)=>2027+i).flatMap(y=>[{id:'a'+y,name:'A',year:y},{id:'c'+y,name:'C',year:y,job:'coach',employer:team}]);
if(g.managerFeatures?.accounts)g.managerFeatures.accounts.entries=months(120).map((date,i)=>({id:i+1,date,category:'other',label:'t',amount:1}));
if(g.office)g.office.entries=months(120).map((d,i)=>({id:'o'+i,day:d,category:'other',label:'t',amount:1}));
const kept=JSON.stringify([g.history,w.records,g.career]);const detail=(x:any)=>JSON.stringify([x.world.reports,x.world.transactions,x.world.retired,x.managerFeatures?.accounts?.entries,x.office?.entries]).length;const before=detail(g);
const loaded:any=validateGame(JSON.parse(JSON.stringify(g)));const after=detail(loaded);const cutoff=detailCutoff(day);
check('load compacts the history lists',after<before,`${before} → ${after} bytes`);
check('affiliate reports and transactions: this and last season',loaded.world.reports.length>0&&loaded.world.reports.every((r:any)=>r.date>=cutoff)&&loaded.world.transactions.length>0&&loaded.world.transactions.every((t:any)=>t.date>=cutoff));
check('retirements: last two years, staff hires kept',loaded.world.retired.filter((r:any)=>r.year>=year-1).length===4&&loaded.world.retired.filter((r:any)=>r.year<year-1).every((r:any)=>r.job)&&loaded.world.retired.filter((r:any)=>r.job).length===10);
if(loaded.managerFeatures?.accounts)check('cash book lines: this and last season; months kept',loaded.managerFeatures.accounts.entries.every((e:any)=>e.date>=cutoff)&&loaded.managerFeatures.accounts.months.length===g.managerFeatures.accounts.months.length);
if(loaded.office)check('office lines: this and last season',loaded.office.entries.length>0&&loaded.office.entries.every((e:any)=>e.day>=cutoff));
check('season history, records and career untouched',JSON.stringify([loaded.history,loaded.world.records,loaded.career])===kept);
const again=JSON.stringify(loaded);check('idempotent',JSON.stringify(compactHistory(JSON.parse(again)))===again);
console.log(failed?`${failed} FAILED`:'all checks passed');process.exitCode=failed?1:0;
