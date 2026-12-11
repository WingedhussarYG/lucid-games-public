// Auto progress keeps its working copy in memory in the desktop build and writes it in batches.
// Checks: same results as writing every step, fewer whole-career writes, nothing lost on pause, reload or another action.
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '../lib/game';
import {startCareer} from '../lib/career';
import {SimulationStore,IDLE_SAVE_MS} from '../lib/simulation-store';
import {packGame,unpackGame} from '../lib/save-wire';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[5];
const base=startCareer(db,club.id,'Tester','Auto',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any);
const baseText=JSON.stringify(packGame(base));
function fakeStore(){
 const objects=new Map<string,string>();let row:any=null,puts=0,bytes=0,gets=0;let slot={slot:1,revision:'r1'};let game:Game=unpackGame(JSON.parse(baseText)) as Game;
 const stmt=(sql:string)=>{let a:any[]=[];const run=()=>{
   if(sql.startsWith('SELECT'))return row?{...row}:null;
   if(sql.startsWith('INSERT')){if(row)return null;row={owner_id:a[0],slot:a[1],id:a[2],revision:a[3],base_revision:a[4],base_key:a[5],work_key:a[6],meta:a[7]};return {id:row.id};}
   if(sql.startsWith('UPDATE')){const want=a[a.length-1];if(!row||row.revision!==want)return null;if(sql.includes('work_key=?')){row.revision=a[0];row.work_key=a[1];row.meta=a[2];}else{row.revision=a[0];row.meta=a[1];}return {id:row.id};}
   if(sql.startsWith('DELETE')){const want=a[a.length-1];if(!row||row.revision!==want)return null;const id=row.id;row=null;return {id};}
   throw Error('sql '+sql);};
  return {bind(...x:any[]){a=x;return this;},async first(){return run();},async run(){return run();}};};
 const saves:any={db:{prepare:stmt},bucket:{async get(k:string){gets++;const v=objects.get(k);return v===undefined?null:{json:async()=>JSON.parse(v)};},async put(k:string,v:string){puts++;bytes+=v.length;objects.set(k,v);},async delete(k:string[]){for(const x of k)objects.delete(x);}},
  async load(){return {game,slot};},async list(){return [slot];},async update(_o:string,_s:number,_r:string,g:Game,op:string){game=g;slot={slot:1,revision:op};return slot;}};
 return {saves,stats:()=>({puts,bytes,gets,objects:objects.size}),game:()=>game,row:()=>row};
}
const canon=(v:any):any=>Array.isArray(v)?v.map(canon):v&&typeof v==='object'?Object.fromEntries(Object.keys(v).sort().filter(k=>v[k]!==undefined).map(k=>[k,canon(v[k])])):v;
// Record ids are random per call; everything the rules produce must match.
const strip=(g:Game)=>JSON.stringify(canon({...JSON.parse(JSON.stringify(packGame(g))).game,updated:undefined})).replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/g,'#');
async function runAll(memory:boolean,interrupt=false){
 (globalThis as any).__portableContext=memory?{}:undefined;
 const f=fakeStore(),sim=()=>new SimulationStore(f.saves,'owner',1,false);
 let job:any=await sim().start('week'),steps=0;const t0=Date.now();
 while(!job.done){job=await sim().action('step',job.id,job.revision);steps++;
  if(interrupt&&steps===2){
   // page reload: the client asks for the stored state and continues from it
   const stored=await sim().status();check('reload sees a consistent stored run',!!stored&&stored.id===job.id&&stored.day<=job.day,stored!.day+' ≤ '+job.day);job=stored;
  }
  if(interrupt&&steps===4){await new Promise(r=>setTimeout(r,IDLE_SAVE_MS+400));const stored=await sim().status();check('a pause writes the working copy by itself',stored!.revision===job.revision&&stored!.day===job.day,stored!.day);}
 }
 const stats=f.stats(),ms=Date.now()-t0;const stored=await sim().status();
 check((memory?'memory':'every step')+': finished run is stored',stored!.done&&stored!.revision===job.revision);
 await sim().action('confirm',job.id,job.revision);
 return {text:strip(f.game()),results:job.results.map((r:any)=>r.id+':'+JSON.stringify(r)).join('|'),steps,stats,ms,day:f.game().day,left:f.stats().objects};
}
const every=await runAll(false),memory=await runAll(true),broken=await runAll(true,true);
(globalThis as any).__portableContext=undefined;
const where=(a:any,b:any,at=''):string[]=>a===b?[]:a&&b&&typeof a==='object'&&typeof b==='object'?[...new Set([...Object.keys(a),...Object.keys(b)])].flatMap(k=>where(a[k],b[k],at+'/'+k)).slice(0,8):[at+' '+JSON.stringify(a)?.slice(0,60)+' ≠ '+JSON.stringify(b)?.slice(0,60)];
check('same career after the run',every.text===memory.text,every.text===memory.text?every.day:where(JSON.parse(every.text),JSON.parse(memory.text)).join(' ; '));
check('same match results',every.results===memory.results);
check('same career after reload and pause',every.text===broken.text&&every.results===broken.results);
check('fewer whole-career writes',memory.stats.puts<every.stats.puts,`${every.stats.puts} writes (${(every.stats.bytes/1048576).toFixed(0)}MB), ${every.stats.gets} reads → ${memory.stats.puts} writes (${(memory.stats.bytes/1048576).toFixed(0)}MB), ${memory.stats.gets} reads over ${every.steps} steps`);
check('time',true,`${every.ms}ms → ${memory.ms}ms`);
check('no working objects left behind',every.left===0&&memory.left===0&&broken.left===0);
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
