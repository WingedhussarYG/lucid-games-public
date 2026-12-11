// Unit test of the sport-agnostic board confidence engine (bundle with esbuild, run in Node).
import {createBoardState,legacyBoardState,expectationFrom,setExpectation,stepBoard,closeSeason,setBoardDifficulty,boardOutlook,boardEventText,boardFactors,boardTarget,boardAddDays,BOARD_WEIGHTS,type BoardState,type BoardInputs,type BoardEvent,type BoardDifficulty} from '../lib/board-confidence';
let failed=0;const check=(ok:boolean,label:string)=>{console.log((ok?'PASS ':'FAIL ')+label);if(!ok)failed++;};
const W={value:1,points:3},D={value:.4,points:1},L={value:0,points:0};
const base=(day:string,rank:number,extra:Partial<BoardInputs>={}):BoardInputs=>({day,dismissible:true,results:[],rank,teams:20,seasonLength:38,maxPoints:3,finance:{cash:60e6,monthlyCosts:4e6},...extra});
// One result a week; returns the states and all events.
function run(difficulty:BoardDifficulty,pattern:(i:number)=>typeof W,rankAt:(i:number)=>number,weeks:number,o:{expected?:number;dismissible?:boolean;start?:BoardState;day?:string}={}){
 let s=o.start||createBoardState('2026-08-01',difficulty);const events:BoardEvent[]=[];
 if(!o.start)s=setExpectation(s,expectationFrom({season:'2026',day:'2026-08-01',teams:20,strengthRank:o.expected??8,reputationRank:o.expected??8}),'2026-08-01').state;
 let day=o.day||'2026-08-08';
 for(let i=0;i<weeks&&s.stage!=='dismissed';i++){const r=stepBoard(s,base(day,rankAt(i),{results:[pattern(i)],dismissible:o.dismissible??true}));s=r.state;events.push(...r.events);day=boardAddDays(day,7);}
 return {s,events,day};
}
const stages=(ev:BoardEvent[])=>ev.filter(e=>e.type==='stage').map(e=>e.to);
// weights
check(Math.abs(Object.values(BOARD_WEIGHTS).reduce((a,b)=>a+b,0)-1)<1e-9&&BOARD_WEIGHTS.performance===.5&&BOARD_WEIGHTS.finance===.2&&BOARD_WEIGHTS.fans===.15&&BOARD_WEIGHTS.objectives===.15,'weights are 50/20/15/15');
// expectation
const fav=expectationFrom({season:'s',day:'2026-08-01',teams:20,strengthRank:1,reputationRank:2}),weak=expectationFrom({season:'s',day:'2026-08-01',teams:20,strengthRank:19,reputationRank:18,promoted:true});
check(fav.rank<=2&&fav.band==='title'&&weak.rank>=19&&weak.band==='survive','expectation follows strength and standing (favourite: title, promoted weak club: survive)');
check(expectationFrom({season:'s',day:'d',teams:24,strengthRank:2,reputationRank:3,promotionSlots:3}).band==='promotion','second-tier favourite is asked for promotion');
// good run stays stable and rises
const good=run('standard',i=>i%4===3?D:W,()=>3,30);
check(good.s.stage==='stable'&&good.s.score>70&&stages(good.events).length===0,'winning above expectation stays stable (score '+good.s.score+')');
// poor run on standard: observe → vote → ultimatum → dismissed, in that order, one step each
const bad=run('standard',i=>i%5===4?D:L,i=>i<4?12:19,60);
const order=stages(bad.events);
check(order.join('>')==='observe>vote>ultimatum>dismissed','poor run walks observe > vote > ultimatum > dismissed ('+order.join('>')+')');
const idx=(t:string)=>bad.events.findIndex(e=>e.type===t);
check(idx('ultimatum-set')>=0&&idx('ultimatum-set')<idx('ultimatum-failed')&&idx('ultimatum-failed')<idx('dismissed'),'dismissal only after an announced ultimatum failed');
const set=bad.events.find(e=>e.type==='ultimatum-set')!,gone=bad.events.find(e=>e.type==='dismissed')!;
check(Number(set.data!.matches)>=4&&Number(set.data!.target)>=1&&String(set.data!.deadline)>set.day&&gone.day>set.day,'ultimatum states matches, target and deadline; dismissal comes later ('+set.day+' → '+gone.day+')');
const first=bad.events.find(e=>e.type==='stage')!;
check(first.day>=boardAddDays('2026-08-01',100),'no stage change during the appointment grace period (first change '+first.day+')');
const dayOf=(to:string)=>bad.events.find(e=>e.type==='stage'&&e.to===to)!.day;
check(dayOf('vote')>dayOf('observe')&&dayOf('ultimatum')>dayOf('vote'),'each stage is at least one review apart');
check(bad.events.every(e=>e.type==='difficulty'||boardEventText(e)!==null||e.type==='stage'&&['dismissed','ultimatum','crisis'].includes(e.to!)),'every event has news text');
// off: never leaves stable
const off=run('off',()=>L,()=>20,80);
check(off.s.stage==='stable'&&off.events.length===0&&off.s.score<40,'difficulty off: score still falls ('+off.s.score+') but no stage, no dismissal');
// lenient is slower than strict
const len=run('lenient',i=>i%5===4?D:L,i=>i<4?12:19,90),str=run('strict',i=>i%5===4?D:L,i=>i<4?12:19,90);
const sacked=(r:typeof len)=>r.events.find(e=>e.type==='dismissed')?.day||'9999';
check(sacked(str)<sacked(bad)&&sacked(bad)<sacked(len),'strict dismisses sooner than standard, lenient later ('+sacked(str)+' < '+sacked(bad)+' < '+sacked(len)+')');
// ultimatum met → reprieve
let u=run('standard',i=>i%5===4?D:L,i=>i<4?12:19,60);
{let s=createBoardState('2026-08-01','standard');s=setExpectation(s,expectationFrom({season:'2026',day:'2026-08-01',teams:20,strengthRank:8,reputationRank:8}),'2026-08-01').state;let day='2026-08-08';const ev:BoardEvent[]=[];
 for(let i=0;i<80;i++){const win=s.stage==='ultimatum';const r=stepBoard(s,base(day,win?15:19,{results:[win?W:(i%5===4?D:L)]}));s=r.state;ev.push(...r.events);day=boardAddDays(day,7);if(ev.some(e=>e.type==='ultimatum-met'))break;}
 check(ev.some(e=>e.type==='ultimatum-met')&&s.stage==='observe'&&!ev.some(e=>e.type==='dismissed')&&s.grace==='reprieve','meeting the ultimatum target returns to observe with a reprieve');u.s=s;}
// owner mode: crisis instead of dismissal
const own=run('standard',i=>i%5===4?D:L,i=>i<4?12:19,60,{dismissible:false});
check(own.s.stage==='crisis'&&!own.events.some(e=>e.type==='dismissed')&&own.events.some(e=>e.type==='crisis'),'non-dismissible mode ends in the financial crisis stage');
const rec=run('standard',()=>W,()=>6,30,{start:own.s,dismissible:false,day:own.day});
check(rec.events.some(e=>e.type==='crisis-over')&&rec.s.stage!=='crisis','crisis ends when the score recovers');
// legacy save
const leg=legacyBoardState('2027-01-10',22);
check(leg.score===22&&leg.stage==='stable'&&leg.graceUntil===boardAddDays('2027-01-10',90)&&leg.grace==='legacy','legacy save keeps its number and gets a 90-day grace period');
{let s=setExpectation(leg,expectationFrom({season:'2026',day:'2027-01-10',teams:20,strengthRank:8,reputationRank:8}),'2027-01-10').state;s={...s,seasonPlayed:20};let day='2027-01-11';const ev:BoardEvent[]=[];
 for(let i=0;i<12;i++){const r=stepBoard(s,base(day,19,{results:[L]}));s=r.state;ev.push(...r.events);day=boardAddDays(day,7);}
 check(stages(ev).length===0,'legacy grace blocks escalation for 90 days');
 for(let i=0;i<6;i++){const r=stepBoard(s,base(day,19,{results:[L]}));s=r.state;ev.push(...r.events);day=boardAddDays(day,7);}
 check(stages(ev)[0]==='observe','after the grace period the first step is observe, never further');}
// season start grace
{const s0=run('strict',()=>L,()=>20,5,{start:{...setExpectation(createBoardState('2025-01-01','strict',30),expectationFrom({season:'2026',day:'2026-08-01',teams:20,strengthRank:3,reputationRank:3}),'2026-08-01').state,nextReview:'2026-08-10'}});
 check(s0.s.stage==='stable','no escalation in the first part of a season (strict, 5 results)');}
// trophy protection
{const c=closeSeason({...bad.s,stage:'vote',score:30} as BoardState,{day:'2027-05-30',rank:1,teams:20,champion:true,dismissible:true});
 check(c.state.stage==='stable'&&c.state.grace==='trophy'&&c.state.graceUntil===boardAddDays('2027-05-30',240)&&c.state.score>30,'a title restores stable and protects for 240 days');
 const p=closeSeason(createBoardState('2026-08-01','standard',50),{day:'2027-05-30',rank:2,teams:24,promoted:true,dismissible:true});
 check(p.state.grace==='promotion'&&p.state.score>50,'promotion protects the manager');
 const poor=closeSeason({...createBoardState('2025-08-01','standard',40),expectation:fav},{day:'2027-05-30',rank:15,teams:20,dismissible:true});
 check(poor.state.stage==='observe'&&poor.events.some(e=>e.type==='stage'),'a poor season without protection is announced as observe at season end');}
// factors
{let s=createBoardState('2026-08-01');s=setExpectation(s,expectationFrom({season:'s',day:'2026-08-01',teams:20,strengthRank:10,reputationRank:10}),'2026-08-01').state;s={...s,seasonPlayed:20,recent:[1,1,.4,1,0,1]};
 const rich=boardFactors(s,base('2026-12-01',10)),poor=boardFactors(s,base('2026-12-01',10,{finance:{cash:-5e6,monthlyCosts:4e6,overBudget:.2}}));
 check(rich.finance>poor.finance+40&&rich.performance===poor.performance,'finance factor reacts to cash and wage budget only');
 const high=boardFactors(s,base('2026-12-01',4)),low=boardFactors(s,base('2026-12-01',17));
 check(high.performance>low.performance+25&&high.fans>low.fans,'performance and fans follow rank against expectation');
 const obj=boardFactors(s,base('2026-12-01',10,{objectives:[{id:'a',weight:1,status:'failed',progress:0}]})).objectives,ok=boardFactors(s,base('2026-12-01',10,{objectives:[{id:'a',weight:1,status:'achieved',progress:1}]})).objectives;
 check(ok===100&&obj===5,'objective factor uses objective status');
 const o=boardOutlook({...s,factors:rich});check(Math.abs(o.factors.reduce((n,f)=>n+f.contribution,0)-boardTarget(rich))<.3&&o.riskStage==='observe'&&o.riskBelow===48,'outlook lists contributions and the next risk');}
// determinism and purity
{const a=run('standard',i=>i%3?L:W,()=>14,40),b=run('standard',i=>i%3?L:W,()=>14,40);check(JSON.stringify(a.s)===JSON.stringify(b.s),'same inputs give the same state');
 const s=createBoardState('2026-08-01'),copy=JSON.stringify(s);stepBoard(s,base('2026-09-01',5,{results:[W]}));check(JSON.stringify(s)===copy,'stepBoard does not mutate its input');}
// difficulty change
{const d=setBoardDifficulty({...bad.s,stage:'vote'} as BoardState,'off','2027-02-01');check(d.state.stage==='stable'&&d.state.ultimatum===null,'switching to off clears the stage');}
if(failed){console.log(failed+' check(s) failed');process.exit(1);}console.log('board-confidence: all checks passed');
