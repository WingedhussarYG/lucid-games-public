// Backlog DV-02/DV-03/HR-01 (football): ability-group growth, finite training time, season record, special programmes,
// measurable promises. Usage: run-test.mjs <game> portable/player-growth.test.ts
import fs from 'node:fs';import path from 'node:path';
import {type Database,type Game,type Player} from '../lib/game';
import {startCareer} from '../lib/career';
import {trainPlayer,setIndividualTraining} from '../lib/player-development';
import {matchSkills} from '../lib/match-plan';
import {settleGrowth,groupChange,hoursUsed,WEEK_HOURS,trainingCap} from '../lib/player-growth';
import {enrolProgramme,settleProgrammes,PROGRAMME_SLOTS,programmeView} from '../lib/development-programmes';
import {makePromise,recordPromiseMatch,settlePromises,renegotiatePromise} from '../lib/playing-promises';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','football.json'),'utf8')) as Database;
const league=db.leagues.find(l=>l.id==='eng.1')||db.leagues[0],club=league.teams.filter(t=>(db.rosters[t.id]?.length||0)>=18)[2];
const g0=startCareer(db,club.id,'Growth','Test',{mode:'manager',job:'club',nation:'KORS',style:'corporate',wealth:3,sandbox:false} as any) as Game;
const addDays=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
// --- DV-02: same player, two different technique focuses
const young=g0.players.filter(p=>p.teamId===g0.teamId&&p.pos!=='GK'&&p.potential-p.rating>=6&&p.age<=23).sort((a,b)=>a.age-b.age)[0]
 ||({...g0.players.find(p=>p.teamId===g0.teamId&&p.pos==='CM')!,age:19,potential:90,rating:70} as Player);
function drill(p:Player,group:'attack'|'defence',days:number){let day=g0.day;p={...p,individualTraining:{focus:'technique',group}};for(let i=0;i<days;i++){day=addDays(day,1);p=trainPlayer({...p,fitness:90},'기술',day);}return p;}
const a=drill(young,'attack',70),d=drill(young,'defence',70);
const sa=matchSkills(a),sd=matchSkills(d);
check('DV-02: focus decides which ability grows (same player, attack vs defence focus)',sa.shooting>sd.shooting&&sd.defending>sa.defending,`shoot ${sa.shooting}/${sd.shooting} def ${sa.defending}/${sd.defending}`);
check('DV-02: the season training gain is capped by age',(a.growth?.s?.t||0)<=trainingCap(young.age),`${a.growth?.s?.t} ≤ ${trainingCap(young.age)}`);
// finite weekly time: a Monday-to-Sunday week allows WEEK_HOURS/2 technique sessions
{let p:Player={...young,individualTraining:{focus:'technique'}};const monday=(()=>{let x=g0.day;while(new Date(x+'T00:00:00Z').getUTCDay()!==1)x=addDays(x,1);return x;})();let xpGain=0;
 for(let i=0;i<7;i++){const before=p.xp;p=trainPlayer({...p,fitness:90},'기술',addDays(monday,i));if(p.xp!==before||p.rating!==young.rating)xpGain++;}
 check('DV-02: a week holds only the weekly hours (rest after that)',hoursUsed(p,addDays(monday,6))<=WEEK_HOURS&&xpGain<=WEEK_HOURS/2,`${hoursUsed(p,addDays(monday,6))}h, ${xpGain} sessions`);}
check('DV-02: setIndividualTraining stores the chosen group',setIndividualTraining(g0,young.id,'technique',undefined,'physical').players.find(p=>p.id===young.id)!.individualTraining?.group==='physical');
// ageing: a 33-year-old losing 4 points loses more in the body than in passing
{const old={...young,age:33,rating:70,abilityBase:74,generated:false} as Player;check('DV-02: ageing hits the body before passing',groupChange(old,'physical')<groupChange(old,'passing'),`${groupChange(old,'physical')} < ${groupChange(old,'passing')}`);}
// season turn: same rule for the user's club and a computer-run club
{const before={...g0,lifecycle:{year:2026,created:0,retired:[]}} as Game;
 const ai=g0.players.find(p=>p.teamId!==g0.teamId&&p.teamId!=='FREE'&&p.age<=21&&p.potential-p.rating>=3)!;
 const aiClub=g0.players.filter(p=>p.teamId===ai.teamId).sort((x,y)=>y.rating-x.rating),rank=aiClub.findIndex(p=>p.id===ai.id);
 const mine={...young,apps:20,growth:{s:{t:0,m:0,a:0}}} as Player;
 const after={...before,lifecycle:{year:2027,created:0,retired:[]},players:before.players.map(p=>p.id===mine.id?{...mine,rating:mine.rating+2}:p)} as Game;
 const out=settleGrowth({...before,players:before.players.map(p=>p.id===mine.id?mine:p)},after);
 const me=out.players.find(p=>p.id===mine.id)!,them=out.players.find(p=>p.id===ai.id)!;
 check('DV-02: season record keeps training, match play and ageing apart',me.growth?.last?.a===2&&me.growth?.last?.m===(young.age<=23?1:0)&&me.growth.last.y===2026,JSON.stringify(me.growth?.last));
 check('DV-02: a computer-run club gets the same season rule (regular ≤23 → match growth)',rank<13?them.rating>ai.rating:them.rating>=ai.rating,`${ai.rating}→${them.rating} rank ${rank}`);}
// --- DV-03: limited programme with capacity, duration, cost, report, outcome
{let g:Game={...g0,balance:5e7};const squad=g.players.filter(p=>p.teamId===g.teamId&&!p.injury&&p.pos!=='GK');
 for(let i=0;i<PROGRAMME_SLOTS;i++)g=enrolProgramme(g,squad[i].id,'finishing');
 let refused=false;try{enrolProgramme(g,squad[PROGRAMME_SLOTS].id,'finishing');}catch{refused=true;}
 check('DV-03: places are limited',refused);
 const cash=g.balance;let day=g.day;for(let i=0;i<70;i++){day=addDays(day,1);g=settleProgrammes({...g,day});}
 const v=programmeView(g);
 check('DV-03: programmes finish with a recorded outcome (success or no change possible)',v.active.length===0&&v.history.length>=PROGRAMME_SLOTS&&v.history.every(h=>['success','partial','none'].includes(h.outcome!)),v.history.map(h=>h.outcome).join(','));
 check('DV-03: weekly reports and a cost',v.history.every(h=>h.reports.length>=4)&&g.balance<cash,`${cash}→${g.balance}`);}
// --- HR-01: measurable promise with exceptions, grace and renegotiation
{let g:Game=g0;const p=g.players.find(x=>x.teamId===g.teamId&&x.pos!=='GK')!;
 g=makePromise(g,p.id,'starts',50,10);
 const fake=(started:boolean,injured=false)=>({home:g.teamId,away:'x',homeXI:started?[p.id]:[],awayXI:[],startingXI:started?[p.id]:[],off:[]} as any);
 for(let i=0;i<3;i++)g=recordPromiseMatch(g,fake(false));
 g={...g,players:g.players.map(x=>x.id===p.id?{...x,injury:5}:x)};g=recordPromiseMatch(g,fake(false));
 const pr=g.promises!.list[0];
 check('HR-01: injury is an exception, not a broken match',pr.matches===3&&pr.excused===1,JSON.stringify({m:pr.matches,e:pr.excused}));
 g=settlePromises({...g,day:addDays(g.day,40)});
 check('HR-01: behind at the checkpoint gives a grace period first',g.promises!.list[0].state==='grace',g.promises!.list[0].state);
 g=renegotiatePromise(g,g.promises!.list[0].id,30,6);
 check('HR-01: renegotiation is recorded',g.promises!.list[0].log.some(l=>l.event==='renegotiated')&&g.promises!.list[0].target===30);
 g={...g,players:g.players.map(x=>x.id===p.id?{...x,injury:0}:x)};for(let i=0;i<8;i++)g=recordPromiseMatch(g,fake(true));
 g=settlePromises({...g,day:addDays(g.day,200)});
 check('HR-01: kept at the end once the measured share reaches the target',g.promises!.list[0].state==='kept',g.promises!.list[0].state);}
console.log(failed?`${failed} FAILED`:'all checks passed');process.exitCode=failed?1:0;
