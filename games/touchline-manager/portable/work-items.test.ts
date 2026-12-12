// Checks for backlog CM-04 (work home: deadline, owner, impact and action on one item; duplicates grouped) and CM-05
// (delegation scope: a new required decision or a chosen condition stops auto-progress on that day; limits kept).
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game} from '../lib/game';
import {startCareer} from '../lib/career';
import {validateGame} from '../lib/saves';
import {packGame,unpackGame} from '../lib/save-wire';
import {workItems,groupedMessages,stopKeys,newStops,setDelegation,delegation} from '../lib/work-items';
import {SimulationStore} from '../lib/simulation-store';
import {cashOutlook,contractBurden,lastMonthCheck} from '../lib/cash-outlook';
import {advanceCareerDays} from '../lib/career-calendar';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[5];
const career=(mode:'manager'|'owner',sandbox=false)=>startCareer(db,club.id,'Tester','Work',{mode,job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox} as any) as Game;
const base=career('manager');const baseText=JSON.stringify(packGame(base));
const addDays=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
const contract=(g:Game,player:string,end:string)=>({id:'c-'+player,player,club:g.teamId,from:g.teamId,start:g.day,end,wage:1000,fee:0,sellOn:0,extension:false,appearances:0,goals:0,appearance:0,appearanceTarget:0,goal:0,goalTarget:0,appearancePaid:false,goalPaid:false});
const withContracts=(g:Game,list:any[])=>({...g,finance:{...(g.finance||{contracts:[],payments:[],ledger:[]}),contracts:[...(g.finance?.contracts||[]),...list]}}) as Game;

// every item carries deadline (when it has one), owner, impact and an action view
const items0=workItems(base);
check('fresh career: no required work',!items0.some(x=>x.required),items0.map(x=>x.id).join(','));
const injuredIds=base.tactics.lineup.slice(0,3);
const hurt={...base,players:base.players.map(p=>injuredIds.includes(p.id)?{...p,injury:21}:p)} as Game;
const items1=workItems(hurt),lineup=items1.find(x=>x.kind==='lineup'),inj=items1.filter(x=>x.kind==='injury');
check('injured starters → required line-up item with deadline, owner, impact, action',!!lineup&&lineup.required&&!!lineup.due&&!!lineup.assignee&&!!lineup.impact&&lineup.action.view==='tactics',JSON.stringify(lineup));
check('three injuries are one grouped item with a count',inj.length===1&&inj[0].count===3+(workItems(base).find(x=>x.kind==='injury')?.count||0)&&inj[0].detail.includes('주전 3명'),inj.map(x=>x.detail).join('|'));
check('required items sort first',items1[0].required);
const msgs={...base,messages:[...Array(4)].map((_,i)=>({...base.messages[0],id:'m'+i,title:'같은 알림'})).concat(base.messages)} as Game;
const grouped=groupedMessages(msgs);
check('duplicate notices are folded into one line',grouped.filter(m=>m.title==='같은 알림').length===1&&grouped.find(m=>m.title==='같은 알림')!.count===4);
const broke={...base,balance:-5000000} as Game;
check('negative balance → required cash item for the finance view',workItems(broke).some(x=>x.kind==='cash'&&x.required&&x.action.view==='finance'));
const sandboxBroke={...career('manager',true),balance:-5} as Game;
check('sandbox career: no cash item',!workItems(sandboxBroke).some(x=>x.kind==='cash'));
const squadIds=base.players.filter(p=>p.teamId===base.teamId).map(p=>p.id);
const expiring=withContracts(base,[contract(base,squadIds[5],addDays(base.day,20)),contract(base,squadIds[6],addDays(base.day,60)),contract(base,squadIds[7],addDays(base.day,400))]);
const ci=workItems(expiring).find(x=>x.kind==='contract');
check('contracts ending within 90 days are one item with the soonest end',!!ci&&ci.count===2&&ci.due===addDays(base.day,20),JSON.stringify(ci));
const owner=career('owner');
check('owner career: work list builds',Array.isArray(workItems(owner)));

// CM-05 rules
const known=stopKeys(base);
check('known decisions do not stop a run',newStops(base,known).length===0);
check('a new required decision stops it',newStops(broke,known).some(x=>x.kind==='cash'));
check('line-up is left to the staff during delegation',!newStops(hurt,known).some(x=>x.kind==='lineup'));
check('long injury of a starter stops by default',newStops(hurt,known).some(x=>x.kind==='injury'));
const noInjury=setDelegation(hurt,{injury:false});
check('…and not when that condition is switched off',!newStops(noInjury,stopKeys(setDelegation(base,{injury:false}))).some(x=>x.kind==='injury'));
const floor=setDelegation(base,{cashFloor:base.balance+1});
check('a balance under the chosen floor stops it',newStops(floor,known).some(x=>x.kind==='cash-floor'));
let threw=false;try{setDelegation(base,{cashFloor:-1});}catch{threw=true;}
check('a negative floor is refused',threw);
check('defaults when the save has no setting',delegation(base).stopOn.injury===true&&delegation(base).cashFloor===0);
// saves
const saved=setDelegation(base,{window:true,cashFloor:1234});
const back=validateGame(unpackGame(JSON.parse(JSON.stringify(packGame(saved)))));
check('delegation survives save round trip',back.delegation?.cashFloor===1234&&back.delegation?.stopOn.window===true);
const old=JSON.parse(JSON.stringify(packGame(base)));delete old.game?.delegation;
check('older saves without the setting still load',!validateGame(unpackGame(old)).delegation);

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
 return {saves,stats:()=>({puts,bytes,gets,objects:objects.size}),game:()=>game,row:()=>row,setGame:(x:Game)=>{game=unpackGame(JSON.parse(JSON.stringify(packGame(x)))) as Game;}};
}

// End to end through the auto-progress store: a contract crosses the 30-day line during a week run.
(globalThis as any).__portableContext=undefined;
{
 const squad=base.players.filter(p=>p.teamId===base.teamId).map(p=>p.id);
 const g=withContracts(base,[contract(base,squad[8],addDays(base.day,33))]);
 const f=fakeStore();f.setGame(g);
 const sim=()=>new SimulationStore(f.saves,'owner',1,false);
 let job:any=await sim().start('week');
 check('run start records the decisions already known',Array.isArray(job.known));
 while(!job.done)job=await sim().action('step',job.id,job.revision);
 check('the run stops early on the day the contract enters the 30-day window',!!job.stopped&&job.day<job.target&&job.stopped.items.some((x:any)=>x.kind==='contract'),job.day+' / '+job.target+' '+JSON.stringify(job.stopped));
 await sim().action('confirm',job.id,job.revision);
 check('confirming keeps the career at the stop day',f.game().day===job.day);
 const f2=fakeStore();f2.setGame(setDelegation(g,{contract:false}));const sim2=()=>new SimulationStore(f2.saves,'owner',1,false);
 let j2:any=await sim2().start('week');while(!j2.done)j2=await sim2().action('step',j2.id,j2.revision);
 check('with that condition off the run is not stopped by the contract',!(j2.stopped?.items||[]).some((x:any)=>x.kind==='contract'),j2.day+' / '+j2.target+' '+JSON.stringify(j2.stopped));
}

// CM-07 / MK-03 cash outlook
{
 const g0=career('owner');const squad=g0.players.filter(p=>p.teamId===g0.teamId);
 const sp=(id:string,status:string,annual:number)=>({id,brand:'B'+id,kind:(g0.office?.sponsors[0]?.kind||'shirt'),annual,years:2,start:g0.day,end:addDays(g0.day,730),status,naming:'',exposure:1,fit:1});
 const g1={...withContracts(g0,[contract(g0,squad[0].id,addDays(g0.day,100))]),office:g0.office&&{...g0.office,sponsors:[sp('a','active',1200000),sp('o','offer',9900000)]},finance:{...withContracts(g0,[contract(g0,squad[0].id,addDays(g0.day,100))]).finance!,payments:[{id:'pay1',club:g0.teamId,to:'x',player:squad[1].id,amount:500000,due:addDays(g0.day,45),paid:false}]}} as any as Game;
 const o=cashOutlook(g1),line=(id:string)=>o.lines.find(l=>l.id===id);
 check('office exists in owner career (sponsor lines testable)',!!g0.office);
 check('active sponsor counted as confirmed, offers not counted',line('sponsors')?.kind==='confirmed'&&Math.abs(line('sponsors')!.months[2]-100000)<=1&&line('sponsors')!.total<1300000,JSON.stringify(line('sponsors')?.months));
 check('scheduled transfer payment is confirmed in its month',line('payments')?.kind==='confirmed'&&line('payments')!.total===-500000);
 const w=line('wages'),wa=line('wages-assumed');
 check('a recorded contract is confirmed only until it ends',!!w&&w.months[5]===0&&w.months[1]<0,JSON.stringify(w?.months));
 check('players without a contract record are an assumption, not confirmed',!!wa&&wa.kind==='assumed'&&wa.months[11]===0,JSON.stringify(wa?.months));
 check('no closed ledger month: no projection with estimates (cost side only would mislead)',o.confirmedEnd.length===12&&o.projectedEnd===null);
 const b=contractBurden(g1);
 check('three seasons of contract burden; later seasons count recorded contracts only',b.length===3&&b[0].assumed>0&&b[1].assumed===0&&b[1].players===0,JSON.stringify(b));
 let g2=g1;for(let i=0;i<40;i++)g2=advanceCareerDays(g2,1);
 const chk=lastMonthCheck(g2),srow=chk?.rows.find(r=>r.id==='sponsor');
 check('after a closed month the projection with estimates appears',cashOutlook(g2).projectedEnd?.length===12&&cashOutlook(g2).lines.some(l=>l.kind==='estimated'));
 check('after a month: forecast vs cash book check for the closed month',!!chk&&!!srow&&Math.abs(srow.actual-srow.expected)<=Math.max(2,srow.expected*.05),JSON.stringify(chk));
}
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
