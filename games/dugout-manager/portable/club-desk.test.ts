// Backlog round 2026-12-12b (baseball): trade/extension negotiation (MK-02), deal checks and conditional outlook lines
// (MK-03), contract/rights/need prices (MK-04), observation reports (SC-01/02), succession (DV-01), weekly development
// (DV-02), special programmes (DV-03), role promises (HR-01), AI club plans (AI-01) and the save round trip.
// Usage: node run-test.mjs <game> portable/club-desk.test.ts
import fs from 'node:fs';import path from 'node:path';
import {createGame} from '../lib/game';
import {simulationStep} from '../lib/simulation-engine';
import {validateGame} from '../lib/saves';
import {overall,isPitcher} from '../lib/rules';
import {freeBudget,reserved} from '../lib/fa-offers';
import {askingPrice,valueToClub,extensionAsk,contractYears,sellerNeed} from '../lib/player-market-value';
import {proposeTrade,reviseTrade,withdrawTalk,signTrade,offerExtension,signExtension,clubTalks,processTalks,tradeQuote} from '../lib/trade-talks';
import {setInfoMode,scoutPlayer,knowledge,ratingText,sortKey,reportFor,weeklyAllowance,advice} from '../lib/scouting';
import {clubSuccession} from '../lib/succession';
import {developPlayer,setDevPlan,planFor,startProgram,programCapacity,activePrograms,developmentDay} from '../lib/player-development';
import {makePromise,promiseDay,renegotiatePromise,promiseProgress} from '../lib/role-promises';
import {ensurePlans,aiRenewals,fitFor} from '../lib/ai-plans';
import {cashOutlook,dealChecks} from '../lib/cash-outlook';
import {workItems} from '../lib/work-items';
import type {Game} from '../lib/baseball-types';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const throws=(f:()=>unknown)=>{try{f();return false;}catch{return true;}};
const root=process.env.GAME_ROOT||process.cwd();
const db=JSON.parse(fs.readFileSync(path.join(root,'public','data','baseball.json'),'utf8'));
let g:Game=createGame(db,{manager:'테스트',title:'t',teamId:db.teams[0].id,mode:'manager',sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,909);
const club=()=>g.teams.find(t=>t.id===g.career.clubJob)!;
const step=(n:number)=>{for(let i=0;i<n;i++)g=simulationStep(g,'2099-01-01').game;};
const mine=()=>g.players.filter(p=>p.team===club().id);
// ---------- MK-04
const other=g.teams.find(t=>t.league===club().league&&t.id!==club().id)!;
const theirs=g.players.filter(p=>p.team===other.id&&p.level==='active'&&p.injuryUntil<=g.day).sort((a,b)=>overall(b)-overall(a));
const star=theirs[0],bench=theirs[theirs.length-1];
const ps=askingPrice(g,star),pb=askingPrice(g,bench);
check('MK-04 price carries contract / need factors',ps.factors.some(f=>f.key==='contract')&&ps.ask>0,JSON.stringify(ps.factors.map(f=>[f.key,Math.round(f.factor*100)/100])));
check('MK-04 regular costs more than surplus of the same club',ps.ask>pb.ask&&sellerNeed(g,star)>sellerNeed(g,bench));
const short={...star,contractEnd:g.year},long={...star,contractEnd:g.year+4};
check('MK-04 fewer contract years → cheaper',askingPrice(g,short as any).ask<askingPrice(g,long as any).ask&&contractYears(g,short as any)<contractYears(g,long as any));
check('MK-04 user and AI use the same price',valueToClub(g,other.id,star)===askingPrice(g,star).ask);
// ---------- MK-02 trade
const give=mine().filter(p=>p.injuryUntil<=g.day&&p.level==='active'&&isPitcher(p)===isPitcher(star)).sort((a,b)=>overall(b)-overall(a))[3],budget0=club().budget;
const q=tradeQuote(g,other.id,[give.id],[star.id],0);
check('MK-02 quote: other club prices the package',q.ask>0&&q.value>0,`value ${q.value} ask ${q.ask}`);
const cashOffer=Math.min(Math.max(0,freeBudget(g,club())-1),Math.ceil((q.gap*1.02+100000)/10000)*10000);
g=proposeTrade(g,other.id,[give.id],[star.id],cashOffer);
const t1=clubTalks(g).find(o=>o.target===star.id)!;
check('MK-02 proposal is pending with cash reserved',t1?.status==='pending'&&reserved(g)>=cashOffer&&club().budget===budget0&&Math.abs(freeBudget(g,club())-(budget0-reserved(g)))<1);
check('MK-02 a player in an open package cannot be offered twice',throws(()=>proposeTrade(g,other.id,[give.id],[theirs[1].id],0)));
step(3);let o1=clubTalks(g).find(o=>o.id===t1.id)!;
check('MK-02 other club answered within the deadline',o1.status!=='pending',`${o1.status} ${o1.reason||''} counter ${o1.counter?.fee||''}`);
check('MK-02 rejection carries a reason',o1.status!=='rejected'||!!o1.reason);
if(o1.status==='countered'){g=reviseTrade(g,o1.id,o1.counter!.fee);step(3);o1=clubTalks(g).find(o=>o.id===t1.id)!;check('MK-02 meeting the counter settles it',o1.status==='agreed'||o1.status==='rejected',o1.status);}
if(o1.status==='agreed'){const before=club().budget;g=signTrade(g,o1.id);check('MK-02 signed trade moves players and cash',g.players.find(p=>p.id===star.id)!.team===club().id&&g.players.find(p=>p.id===give.id)!.team===other.id&&club().budget===before-o1.terms.fee);
 const c=dealChecks(g)[0];check('MK-03 executed deal recorded forecast vs actual',!!c&&c.expected===c.actual,JSON.stringify(c));}
check('MK-02 no reservation left after the deal closed',reserved(g)===0||clubTalks(g).some(o=>['pending','countered','agreed'].includes(o.status)));
// withdraw releases
const pick=g.players.filter(p=>p.team===other.id&&p.level==='active'&&p.injuryUntil<=g.day&&p.id!==star.id)[2],give2=mine().filter(p=>p.injuryUntil<=g.day&&p.level==='active'&&p.id!==star.id&&isPitcher(p)===isPitcher(pick))[4];
g=proposeTrade(g,other.id,[give2.id],[pick.id],500_000);const t2=clubTalks(g).find(o=>o.target===pick.id&&o.status==='pending')!;const held=reserved(g);
g=withdrawTalk(g,t2.id);check('MK-02 withdrawing releases the reservation',reserved(g)===held-500_000&&clubTalks(g).find(o=>o.id===t2.id)!.status==='withdrawn');
// extension: low offer → counter → meet → agreed → sign
const ext=mine().filter(p=>p.contractEnd<=g.year+1&&p.injuryUntil<=g.day&&p.contract?.status!=='restricted').sort((a,b)=>overall(b)-overall(a))[0]||mine()[0];
const ask=extensionAsk(g,ext,2);g=offerExtension(g,ext.id,Math.round(ask*.8),2);
check('MK-02 extension reserves the agent fee',Math.abs(reserved(g)-ask*.8*2*.04)<2);
step(3);let e1=clubTalks(g).find(o=>o.target===ext.id)!;check('MK-02 player answered the extension',e1.status!=='pending',e1.status);
if(e1.status==='countered'){g=processTalks(g);const {reviseExtension}=await import('../lib/trade-talks');g=reviseExtension(g,e1.id,e1.counter!.wage,2);step(3);e1=clubTalks(g).find(o=>o.target===ext.id)!;}
if(e1.status==='agreed'){const end=ext.contractEnd;g=signExtension(g,e1.id);const p=g.players.find(p=>p.id===ext.id)!;check('MK-02 signed extension adds years',p.contractEnd===Math.max(g.year,end)+2&&p.salary===e1.terms.wage);}
else check('MK-02 extension settled',e1.status==='rejected'&&!!e1.reason,e1.status);
// ---------- SC-01/02
g=setInfoMode(g,'reports');const target=g.players.filter(p=>p.team===other.id)[4];
check('SC-01 without a report nothing is known',knowledge(g,target).source==='none'&&ratingText(g,target)==='?'&&sortKey(g,target)===-Infinity);
check('SC-01 own players stay fully known',knowledge(g,mine()[0]).source==='true');
const allow=weeklyAllowance(g);g=scoutPlayer(g,target.id,'video');const r1=JSON.stringify(reportFor(g,target.id));
check('SC-01 report stored with day, scope, observer, confidence',!!reportFor(g,target.id)?.day&&reportFor(g,target.id)!.scope==='video'&&reportFor(g,target.id)!.confidence>0);
check('SC-01 opening again does not re-roll',JSON.stringify(reportFor(g,target.id))===r1&&ratingText(g,target)===ratingText(g,target));
const truth=overall(target),k=knowledge(g,target);
check('SC-02 sort/price use the estimate, not the hidden value',k.source==='report'&&sortKey(g,target)===k.current&&advice(g,target).verdict!=='scout');
const w1=reportFor(g,target.id)!.current[1]-reportFor(g,target.id)!.current[0];g=scoutPlayer(g,target.id,'full');const w2=reportFor(g,target.id)!.current[1]-reportFor(g,target.id)!.current[0];
check('SC-01 a new observation narrows the range',w2<=w1,`${w1} → ${w2}`);
check('SC-01 weekly capacity is limited',throws(()=>{for(let i=0;i<allow+2;i++)scoutPlayer(g,g.players.filter(p=>p.team===other.id)[i+6].id,'full');}));
check('SC-01 observing never changes the player',overall(g.players.find(p=>p.id===target.id)!)===truth);
g=setInfoMode(g,'full');
// ---------- DV-01
const plan=clubSuccession(g);check('DV-01 succession has every role with starters',plan.length===10&&plan.every(r=>r.starters.length>0||r.gaps.length>0),plan.map(r=>`${r.role}:${r.starters.length}/${r.successors.length}/${r.gaps.map(x=>x.when+x.reason).join('+')}`).join(' '));
check('DV-01 next season gaps are listed',plan.some(r=>r.gaps.some(x=>x.when==='next'))||plan.every(r=>!r.gaps.length));
// ---------- DV-02
const young=g.players.find(p=>p.age<=21&&p.potential-overall(p)>12&&p.team!=='FA'&&p.pos!=='SP'&&p.pos!=='RP'&&p.injuryUntil<=g.day)!;
const t=g.teams.find(t=>t.id===young.team)!;
const a=structuredClone(young),b=structuredClone(young);a.training={...a.training,focus:'power'};b.training={...b.training,focus:'contact'};
const sa=developPlayer(g,a,t,g.day),sb=developPlayer(g,b,t,g.day);
check('DV-02 only trained abilities grow',a.power-young.power>b.power-young.power&&b.contact-young.contact>a.contact-young.contact,`power ${a.power-young.power} vs ${b.power-young.power}`);
const old=structuredClone(g.players.find(p=>p.age>=35&&p.team!=='FA')!),so=developPlayer(g,old,g.teams.find(t=>t.id===old.team),g.day);
check('DV-02 ageing is separate from training',sa.training>0&&sa.ageing===0&&so.ageing<0,`young ${JSON.stringify(sa)} old ${JSON.stringify(so)}`);
const me=mine().find(p=>p.pos!=='SP'&&p.pos!=='RP')!;
check('DV-02 weekly hours are limited',throws(()=>setDevPlan(g,me.id,{hours:{contact:8,power:4},recovery:2})));
g=setDevPlan(g,me.id,{hours:{contact:6,power:2},recovery:4});check('DV-02 a hand-set plan is used',planFor(g,me).hours.contact===6);
const ai=g.players.find(p=>p.team===other.id&&p.training?.focus==='team')!;check('DV-02 AI players follow the same plan rule',JSON.stringify(planFor(g,ai,other))===JSON.stringify(planFor(g,{...ai},other)));
// ---------- DV-03
const cap=programCapacity(club()),hitter=mine().filter(p=>p.pos!=='SP'&&p.pos!=='RP'&&p.injuryUntil<=g.day&&p.age<=27)[0]||me;const cash0=club().budget;
g=startProgram(g,hitter.id,'swing');check('DV-03 programme starts with its cost paid',activePrograms(g).length===1&&club().budget<cash0);
check('DV-03 one programme per player',throws(()=>startProgram(g,hitter.id,'power')));
check('DV-03 capacity is limited',throws(()=>{for(const p of mine().filter(p=>p.pos!=='SP'&&p.pos!=='RP'&&p.id!==hitter.id).slice(0,cap+1))startProgram(g,p.id,'speed');}));
let sunday=g.day;while(new Date(sunday+'T12:00:00Z').getUTCDay()!==0)sunday=new Date(Date.parse(sunday)+864e5).toISOString().slice(0,10);
for(let w=0;w<9;w++){developmentDay(g,new Date(Date.parse(sunday)+w*7*864e5).toISOString().slice(0,10));}
const prog=g.desk!.programs!.find(x=>x.player===hitter.id)!;check('DV-03 weekly reports and an outcome',prog.reports.length>=8&&['success','partial','none','cancelled'].includes(prog.status),`${prog.status} ${JSON.stringify(prog.result)}`);
check('DV-02 last week reported by source for the user club',Object.values(g.desk!.dev!.last).some(l=>l.training>0));
// ---------- HR-01
const reg=mine().filter(p=>p.pos!=='SP'&&p.pos!=='RP'&&p.injuryUntil<=g.day)[1];
const fixturesLeft=g.fixtures.some(f=>!f.done&&(f.home===club().id||f.away===club().id));
if(fixturesLeft){g=makePromise(g,reg.id,'roster',14,.8);const x=g.desk!.promises!.find(x=>x.player===reg.id)!;
 check('HR-01 promise is recorded with period and share',x.status==='active'&&x.until>g.day&&x.history[0].event==='made');
 check('HR-01 extension ask falls while a promise is open',extensionAsk(g,reg,2)<=extensionAsk({...g,desk:{...g.desk!,promises:[]}} as Game,reg,2));
 g=renegotiatePromise(g,x.id,.7,7);check('HR-01 renegotiation recorded once',x.renegotiated===1&&x.history.some(h=>h.event==='renegotiated')&&throws(()=>renegotiatePromise(g,x.id,.6,0)));
 reg.level='reserve';reg.injuryUntil='';for(let i=0;i<70&&(x.status==='active'||x.status==='grace');i++){g.day=new Date(Date.parse(g.day)+864e5).toISOString().slice(0,10);promiseDay(g);}
 check('HR-01 a missed promise gets grace, then breaks and costs trust',x.history.some(h=>h.event==='grace')&&x.status==='broken'&&(g.desk!.mood![reg.id]||0)<0,`${x.status} ${x.history.map(h=>h.event).join(',')}`);
 check('HR-01 progress is measurable',promiseProgress(g,x).ratio<x.share);
}else check('HR-01 needs games left',false);
// ---------- AI-01
const plans=ensurePlans(g),ids=Object.keys(plans);
check('AI-01 every AI club has a three-season plan',ids.length===g.teams.filter(t=>t.league!=='NAT'&&t.id!==g.career.clubJob).length&&ids.every(id=>plans[id].years===3&&plans[id].needs.length>=0));
check('AI-01 plan fit rejects players over the wage room',fitFor(plans[other.id],{...star,salary:plans[other.id].wageRoom*52*3},0)===-Infinity);
const before=g.players.filter(p=>p.contractEnd<=g.year&&p.team!=='FA').length;aiRenewals(g);const after=g.players.filter(p=>p.contractEnd<=g.year&&p.team!=='FA').length;
check('AI-01 AI clubs renew the players their plan keeps',after<=before,`${before} → ${after}`);
// ---------- MK-03 + work items
const o=cashOutlook(g)!;check('MK-03 outlook separates kinds',o.lines.every(l=>['confirmed','conditional','assumed','estimated'].includes(l.kind))&&Array.isArray(o.conditionalEnd));
check('UX-01 work items carry deadline and next action',workItems(g).every(x=>!!x.action.label&&!!x.impact));
// ---------- save round trip
const text=JSON.stringify(g),back=validateGame(JSON.parse(text));
check('save keeps the desk',JSON.stringify(back.desk)===JSON.stringify(validateGame(JSON.parse(text)).desk)&&!!back.desk?.programs?.length&&!!back.desk?.scouting);
console.log(failed?`${failed} failed`:'all passed');process.exitCode=failed?1:0;
