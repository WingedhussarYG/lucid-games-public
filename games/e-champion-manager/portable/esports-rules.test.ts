// Rule tests shared by both editions (synthetic careers, no account data):
// DV-02 growth and training hours, DV-03 programmes, HR-01 promises, AI-01 AI club plans and market, AI-02 patches,
// meta report and scrims, and the save round trip with the new fields (and without them, for older saves).
// usage: node portable/run-tests.mjs esports-rules
import {createCareer,advanceDays,validateSave,createBattle,nextMap,aiDraftPick,startBattle,tickBattle,finishBattle,clone,lineupFor} from '../lib/engine';
import {CLUBS} from '../lib/catalog';
import {TRAINING_WEEKS,WEEKLY_HOURS,developPlayer,developmentWeek,weekFor,startProgram,cancelProgram,programSeats,activePrograms,devAge} from '../lib/player-growth';
import {validateWeek} from '../lib/development-plan';
import {makePromise,promisesAfterSeries,promisesDay,renegotiatePromise,shareOf,PROMISE_DAYS} from '../lib/role-promises';
import {makeOffer,marketDay,wageDemand} from '../lib/market-offers';
import {aiClubs,aiMarketDay,aiContractEnd,planFor} from '../lib/ai-plans';
import {ensurePatch,metaReport,runScrim,canScrim,patchNumber,patchId} from '../lib/meta-patch';
import type {GameState,Player} from '../lib/types';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const fresh=(over:Partial<Parameters<typeof createCareer>[0]>={})=>createCareer({club:CLUBS[3].id,mode:'manager',manager:'QA',national:null,sandbox:false,slot:1,...over});
const mean=(a:number[])=>a.reduce((x,y)=>x+y,0)/Math.max(1,a.length);
const copy=<T,>(v:T):T=>JSON.parse(JSON.stringify(v));

/* ---------- DV-02 ---------- */
{
 check('every training plan fits the weekly hours',Object.values(TRAINING_WEEKS).every(w=>validateWeek(w)<=WEEKLY_HOURS+1e-9));
 let threw=false;try{validateWeek({hours:{laning:10},recovery:3});}catch{threw=true;}check('a 13-hour week is refused',threw);
 const s=fresh(),base=s.players.find(p=>p.team===s.club)!;
 const young:Player={...copy(base),id:'t-young',birthDate:`${s.year-18}-01-01`,rating:62,skills:{laning:62,mechanics:62,teamfight:62,vision:62,macro:62,pool:62},potential:80,fitness:100};
 const old:Player={...copy(base),id:'t-old',birthDate:`${s.year-30}-01-01`,rating:80,skills:{laning:80,mechanics:80,teamfight:80,vision:80,macro:80,pool:80},potential:80,fitness:100};
 const y=copy(young);for(let w=0;w<20;w++){y.fitness=100;developPlayer(s,y,TRAINING_WEEKS.laning);}
 check('trained skills grow more than untrained ones',y.skills.laning-young.skills.laning>y.skills.vision-young.skills.vision+.5,`laning +${(y.skills.laning-62).toFixed(2)}, vision +${(y.skills.vision-62).toFixed(2)}`);
 const o=copy(old);for(let w=0;w<52;w++){o.fitness=100;developPlayer(s,o,TRAINING_WEEKS.rest);}
 check('past the peak, mechanics declines before game knowledge',old.skills.mechanics-o.skills.mechanics>old.skills.macro-o.skills.macro+.5,`mechanics ${(o.skills.mechanics-80).toFixed(2)}, macro ${(o.skills.macro-80).toFixed(2)}`);
 const m1=copy(young),m0=copy(young);m1.dvMin=90;developPlayer(s,m1,TRAINING_WEEKS.rest);developPlayer(s,m0,TRAINING_WEEKS.rest);
 check('match minutes add to mental skills only',m1.skills.macro>m0.skills.macro&&m1.skills.mechanics===m0.skills.mechanics);
 const tired=copy(young),rested=copy(young);tired.fitness=40;developPlayer(s,tired,TRAINING_WEEKS.balanced);developPlayer(s,rested,TRAINING_WEEKS.balanced);
 check('tiredness lowers training gains',mean(Object.values(tired.skills))<mean(Object.values(rested.skills)));
 const r=copy(young);r.fitness=50;developPlayer(s,r,TRAINING_WEEKS.rest);check('a rest week recovers fitness',r.fitness>58,`fitness ${r.fitness.toFixed(1)}`);
 // AI clubs: same function, same result for the same player and plan
 const t=fresh(),ai=t.players.find(p=>p.team&&p.team!==t.club)!,mine=t.players.find(p=>p.team===t.club)!;
 const a=copy(ai),b={...copy(ai),team:t.club};developPlayer(t,a,TRAINING_WEEKS.balanced);developPlayer(t,b,TRAINING_WEEKS.balanced);
 check('AI and user players develop by the same rule',JSON.stringify(a.skills)===JSON.stringify(b.skills));
 const before=copy(ai.skills),mineBefore=copy(mine.skills);for(let w=0;w<6;w++){t.day+=7;developmentWeek(t);}
 check('the weekly step develops AI players too',JSON.stringify(before)!==JSON.stringify(ai.skills)&&JSON.stringify(mineBefore)!==JSON.stringify(mine.skills));
 const row=t.development!.report.rows[mine.id];check('the season report splits training, match and ageing',!!row&&row.length===3,JSON.stringify(row));
 check('estimated development age is stable',devAge(t,ai)===devAge(t,ai));
}
/* ---------- DV-03 ---------- */
{
 const s=fresh(),own=s.players.filter(p=>p.team===s.club);
 check('one programme seat at academy level 1',programSeats(s)===1);
 const cash=s.cash;const prog=startProgram(s,own[0].id,'pool');check('a programme costs money up front',Math.round(cash-s.cash)===prog.cost);
 let threw=false;try{startProgram(s,own[1].id,'mechanics');}catch{threw=true;}check('seats are limited',threw);
 const plan=weekFor(TRAINING_WEEKS.balanced,prog),general=Object.entries(plan.hours).filter(([k])=>k!=='pool').reduce((a,[,v])=>a+v,0);
 check('the programme takes hours from general training',general<8.1&&validateWeek(plan)<=WEEKLY_HOURS+1e-9,`general ${general.toFixed(1)}h`);
 const twin=clone(s);
 for(let w=0;w<prog.weeks;w++){s.day+=7;developmentWeek(s);twin.day+=7;developmentWeek(twin);}
 const done=s.development!.programs.find(x=>x.id===prog.id)!,other=twin.development!.programs.find(x=>x.id===prog.id)!;
 check('weekly progress is reported',done.notes.length===prog.weeks&&done.done===prog.weeks);
 check('the programme ends as a success or with no extra change',done.status==='success'||done.status==='nochange',done.status);
 check('the outcome is fixed by the save (no re-roll)',done.status===other.status);
 s.facilities.academy=3;check('academy level 3 adds a seat',programSeats(s)===2);
 const p2=startProgram(s,own[1].id,'mechanics');cancelProgram(s,p2.id);check('a programme can be stopped',!activePrograms(s).some(x=>x.id===p2.id));
 // across many players, both outcomes occur
 const outcomes=new Set<string>();for(let i=0;i<12;i++){const t=fresh();t.id='career-dv03-'+i;const pl=t.players.filter(p=>p.team===t.club)[i%5];const pr=startProgram(t,pl.id,'shotcalling');for(let w=0;w<pr.weeks;w++){t.day+=7;developmentWeek(t);}outcomes.add(t.development!.programs[0].status);}
 check('both success and no change happen',outcomes.has('success')&&outcomes.has('nochange'),[...outcomes].join(','));
}
/* ---------- HR-01 ---------- */
{
 const s=fresh(),line=new Set(lineupFor(s,s.club).map(p=>p.id)),bench=s.players.find(p=>p.team===s.club&&!line.has(p.id))||s.players.find(p=>p.team===s.club)!;
 const pr=makePromise(s,bench,'starter');const f={id:'t-f',comp:'x',day:s.day,home:s.club,away:CLUBS[0].id,bo:3 as const,fearless:false,round:'t'};
 for(let i=0;i<5;i++)promisesAfterSeries(s,f);
 check('series without him count as chances',pr.chances===5&&pr.played===(line.has(bench.id)?5:0));
 bench.injuredUntil=s.day+10;promisesAfterSeries(s,f);check('an injury is an exception, not a missed chance',pr.excused.injury===1&&pr.chances===5);bench.injuredUntil=0;
 if(!line.has(bench.id)){
  s.day+=28;promisesDay(s);check('below target at the 28-day check: grace period',pr.status==='grace');
  s.day+=21;promisesDay(s);check('still below after the grace: broken, he asks to renegotiate',pr.status==='broken');
  renegotiatePromise(s,pr.id,'lower');check('renegotiation lowers the promise and opens a new period',pr.status==='active'&&pr.kind==='rotation'&&pr.renegotiated===1&&pr.chances===0);
  check('every step is in the record',['made','exception','warning','broken','renegotiated'].every(k=>pr.log.some(e=>e.k===k)),pr.log.map(e=>e.k).join(','));
 }else check('bench player found for the promise test',false);
 const k=fresh(),kp=k.players.find(p=>p.team===k.club)!,kept=makePromise(k,kp,'prospect');kp.availableDay=0;
 for(let i=0;i<6;i++){kept.chances++;kept.played++;}k.day+=PROMISE_DAYS;promisesDay(k);check('a promise met over the period is kept',kept.status==='kept'&&shareOf(kept)===1);
 // offer with a promise: the player accepts less money
 const o=fresh({sandbox:true}),op=o.players.find(p=>p.team===o.club)!,demand=wageDemand(o,op,'renew'),salary=Math.round(demand*.94/1000)*1000;
 const plain=clone(o);makeOffer(plain,op.id,'renew',salary,2);plain.day+=1;marketDay(plain);
 makeOffer(o,op.id,'renew',salary,2,'starter');o.day+=1;marketDay(o);
 check('without a promise the lower wage is refused',plain.offers!.list[0].status==='rejected');
 check('with a promise the same wage is accepted and the promise starts',o.offers!.list[0].status==='accepted'&&o.promises!.list[0]?.player===op.id,o.offers!.list[0].status+' '+(o.offers!.list[0].reason||''));
}
/* ---------- AI-01 ---------- */
{
 const s=fresh(),ai=aiClubs(s),ids=Object.keys(ai.cash);
 check('every AI club has money and income',ids.length===CLUBS.length-1&&ids.every(id=>ai.cash[id]>0&&ai.income[id]>0));
 const plan=planFor(s,CLUBS[0].id);check('a plan has a goal, budget and three-season needs',!!plan.goal&&plan.transferBudget>=0&&plan.years===3,`${plan.goal} needs ${plan.needs.map(n=>n.role+'/'+n.why+'/'+n.when).join(' ')}`);
 // make a free-agent pool: every club's weakest surplus player leaves
 for(const c of CLUBS.filter(c=>c.id!==s.club)){const ps=s.players.filter(p=>p.team===c.id).sort((a,b)=>a.rating-b.rating);const spare=ps.find(p=>ps.filter(q=>q.role===p.role).length>1);if(spare){spare.team='';spare.contractEnd=null;}}
 const userIds=s.players.filter(p=>p.team===s.club).map(p=>p.id).sort().join(),total=()=>Object.values(aiClubs(s).cash).reduce((a,b)=>a+b,0);
 s.day=3;const cash0=total();let moves=0;for(const d of [3,10]){s.day=d;moves+=aiMarketDay(s);}
 const fees=aiClubs(s).moves.filter(m=>m.kind==='sign').reduce((a,m)=>a+(m.from?0:m.fee),0);
 check('AI clubs sign players in the window',moves>0,`${moves} signings`);
 check('fees between AI clubs balance (no money created)',Math.abs(total()+fees-cash0)<1);
 check('the user squad is never touched',s.players.filter(p=>p.team===s.club).map(p=>p.id).sort().join()===userIds);
 check('no AI club goes below zero by signing',Object.values(aiClubs(s).cash).every(v=>v>=0));
 s.day=40;check('no signings outside the windows',aiMarketDay(s)===0);
 const lone=CLUBS.find(c=>c.id!==s.club&&s.players.filter(p=>p.team===c.id&&p.role==='TOP').length===1)!,lp=s.players.find(p=>p.team===lone.id&&p.role==='TOP')!;
 lp.rating=40;aiContractEnd(s,lp);check('the last player of a role is renewed, not released',lp.team===lone.id);
}
/* ---------- AI-02 ---------- */
{
 const s=fresh();
 const heroes=(await import('../lib/heroes')) as any,ids:string[]=(heroes.DRAFT_POOL||heroes.HEROES).map((h:any)=>h.id);
 const p1=ensurePatch(s,ids),again=ensurePatch(clone(s),ids);
 check('a patch is deterministic and stored in the save',JSON.stringify(p1.shifts)===JSON.stringify(again.shifts)&&s.meta!.patches.length===1&&Object.keys(p1.shifts).length===6);
 // play the user's first series fully, on patch 1
 const f=s.fixtures.filter(x=>[x.home,x.away].includes(s.club)&&!x.result).sort((a,b)=>a.day-b.day)[0];
 const prep=advanceDays(s,Math.max(0,f.day-s.day)).state;const ff=prep.fixtures.find(x=>x.id===f.id)!;
 let b=createBattle(prep,ff,4242);const started=b.patch;
 prep.day=Math.max(prep.day,75);// a new patch day arrives while the series is in progress
 for(let set=0;set<5&&b.phase!=='series';set++){while(b.draft.step<20)aiDraftPick(b,prep);startBattle(prep,b);for(let i=0;i<500&&b.phase==='live';i++)b=tickBattle(prep,b);if(b.phase==='result')b=nextMap(prep,b);}
 check('an in-progress series keeps its patch',b.patch===started&&started===patchId(s.year,patchNumber(ff.day)),`${started} -> ${b.patch}`);
 const after=finishBattle(prep,b),rec=after.fixtures.find(x=>x.id===f.id)!;
 check('the recorded series keeps its rule version',rec.patch===started);
 const rep1=JSON.stringify(metaReport(after,started!));
 const later=advanceDays(after,40).state;const p2=ensurePatch(later,ids);
 check('a later patch is a different version',p2.id!==started);
 check('past results and their meta report are unchanged by a later patch',JSON.stringify(metaReport(later,started!))===rep1,`${JSON.parse(rep1).sets} sets`);
 check('recorded results keep the patch they were played on',later.fixtures.filter(x=>x.result&&x.patch===started).length>=1&&later.fixtures.filter(x=>x.result).every(x=>!!x.patch));
 const rep=metaReport(later,started!);check('the meta report shows its sample size',rep.sets>0&&rep.rows.every(r=>r.picks<=rep.sets),`${rep.sets} sets, ${rep.rows.length} champions`);
 const results=later.fixtures.filter(x=>x.result).length,sc=runScrim(later,CLUBS[0].id===later.club?CLUBS[1].id:CLUBS[0].id,ids);
 check('a scrim is reported on the current patch and never recorded',sc.patch===p2.id&&sc.sets>=2&&later.fixtures.filter(x=>x.result).length===results&&!later.fixtures.some(x=>x.id.startsWith('scrim-')));
 check('scrims have a minimum gap',!canScrim(later));
}
/* ---------- saves ---------- */
{
 const s=advanceDays(fresh(),30).state;check('a career with the new records passes the save check',validateSave(copy(s))&&!!s.development&&!!s.aiClubs);
 const bad=copy(s);(bad as any).meta={v:1,patches:[{id:'x',shifts:{a:'oops'}}],scrims:[]};check('a broken patch record is refused',!validateSave(bad));
 const legacy=copy(fresh()) as GameState;for(const k of ['development','promises','aiClubs','meta'] as const)delete (legacy as any)[k];for(const p of legacy.players){delete p.potential;delete p.dvMin;}
 check('an older save without the records loads and plays on',validateSave(copy(legacy))&&validateSave(copy(advanceDays(legacy,20).state)));
}
console.log(failed?failed+' check(s) failed':'all checks passed');if(failed)process.exit(1);
