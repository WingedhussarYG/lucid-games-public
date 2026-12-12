// node portable/empire-stages.test.mjs  (needs esbuild: PORTABLE_ESBUILD=<path to esbuild> or an installed esbuild; the game's packages: installed, or PORTABLE_NODE_PATH=<a node_modules folder>)
// Staged insolvency, governance (owner / professional CEO), support coupons, outlook and auto-stop; with long simulations.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {createRequire} from 'node:module';
import {fileURLToPath,pathToFileURL} from 'node:url';
const here=path.dirname(fileURLToPath(import.meta.url)),root=path.dirname(here),require=createRequire(import.meta.url);
const esbuild=process.env.PORTABLE_ESBUILD?require(process.env.PORTABLE_ESBUILD):require('esbuild');
const dir=fs.mkdtempSync(path.join(os.tmpdir(),'se-stages-')),out=path.join(dir,'bundle.mjs'),lib=n=>JSON.stringify(path.join(root,'lib',n));
fs.writeFileSync(path.join(dir,'entry.ts'),`export * from ${lib('parent-support.ts')};export * from ${lib('empire-finance.ts')};export * from ${lib('governance.ts')};export * from ${lib('support-coupons.ts')};export * from ${lib('empire-outlook.ts')};export {EDITION} from ${lib('edition.ts')};export {ensureState,initialState,operate,CATALOG} from ${lib('empire-game.ts')};export {SANDBOX_CLUBS} from ${lib('empire-sandbox.ts')};export {snapshotFromSlot,cleanCandidate} from ${lib('local-careers.ts')};`);
await esbuild.build({entryPoints:[path.join(dir,'entry.ts')],outfile:out,bundle:true,format:'esm',platform:'node',tsconfig:path.join(root,'tsconfig.json'),logLevel:'error',nodePaths:(process.env.PORTABLE_NODE_PATH||'').split(path.delimiter).filter(Boolean)});
const L=await import(pathToFileURL(out).href);fs.rmSync(dir,{recursive:true,force:true});
const adv=(s,weeks=1)=>L.operate(s,{type:'advance',weeks});
const stage=s=>s.finance.distress?.stage||0;
// A group with no clubs: the only weekly flow is overhead and interest, so cash and debt decide everything.
const company=(cash,debt=0)=>{const s=L.initialState(false);s.cash=cash;s.debt=debt;return s;};
function run(s,max,until){const seen=[];let last=-1;for(let i=0;i<max;i++){s=adv(s);const st=s.finance.gameOver?4:stage(s);if(st!==last){seen.push([s.week,st]);last=st;}if(until(s))break;}return {s,seen};}
const link=(id,budget,extra={})=>({id,game:'touchline-manager',syncedAt:'',origin:'device',snapshot:{sourceOwner:'local-player',slot:1,revision:'r',name:'Club '+id,teamId:'t-'+id,day:'',league:'',budget,currency:'EUR',facilities:{},sandbox:false,mode:'owner',savedAt:''},...extra});
function rich(weeks=105,profit=1e6){const s=L.initialState(false);s.week=weeks;s.history=Array.from({length:weeks},(_,i)=>({week:i+1,cash:s.cash,profit:i?profit:0}));s.links=[link('a',20e6),link('b',30e6)];return s;}

test('A: a group that cannot pay moves covenant -> workout -> rehabilitation -> liquidation, never straight to game over',()=>{
 const {s,seen}=run(company(-1e6,0),200,s=>!!s.finance.gameOver);
 assert.deepEqual(seen.map(x=>x[1]),[0,1,2,3,4].slice(seen[0][1]),'every stage in order: '+JSON.stringify(seen));
 const w=Object.fromEntries(seen.map(([week,st])=>[st,week]));
 assert.equal(w[1],3,'covenant breach after 2 weeks of illiquidity');assert.equal(w[2],5,'workout at 4 weeks (the former game-over line)');
 assert.equal(w[3],9,'rehabilitation at 8 weeks of illiquidity in a workout');assert.ok(s.finance.gameOver.week>w[3]+3,'liquidation only after the plan fails');
 assert.ok(s.finance.ownerShare<1,'debt-for-equity swap dilutes the owner');assert.match(s.finance.gameOver.reason,/^청산/);
 assert.throws(()=>adv(s),/파산/);
});
test('A: restrictions by stage, and recovery (graduation) from each of the first three stages',()=>{
 let s=run(company(-1e6,10e6),10,s=>stage(s)===1).s;assert.equal(stage(s),1);
 assert.throws(()=>L.operate(s,{type:'loan'}),/신규 차입/);assert.throws(()=>L.operate(s,{type:'acquire',id:'none'}),/신규 차입/);
 assert.equal(L.financeSnapshot(s).loanAmount,0);assert.equal(L.supportStatus(s).crisis,true);
 s.cash=30e6;let r=run(s,10,s=>!stage(s));assert.equal(stage(r.s),0,'covenant cured after 4 clean weeks');assert.equal(r.s.week-s.week,4);assert.equal(r.s.finance.gameOver,undefined);
 // workout: repay a quarter of the debt and stay clean for 4 weeks
 s=run(company(-1e6,40e6),10,s=>stage(s)===2).s;const d=s.finance.distress;assert.equal(d.repayTarget,10e6);assert.equal(d.repayDue,s.week+12);assert.equal(d.deadline,s.week+26);
 assert.throws(()=>L.operate(s,{type:'brandPromotion'}),/지출 통제/);assert.equal(L.financeSnapshot(s).weeklyRate,.0015,'rate frozen');
 s.cash=60e6;s=L.operate(s,{type:'repay'});r=run(s,10,s=>!stage(s));assert.equal(stage(r.s),0,'workout graduated');assert.equal(r.s.debt,20e6);
 // workout without the repayment: rehabilitation at the repayment deadline even though cash is fine
 s=run(company(-1e6,40e6),10,s=>stage(s)===2).s;s.cash=5e6;r=run(s,20,s=>stage(s)===3);assert.equal(stage(r.s),3);assert.equal(r.s.week,s.finance.distress.repayDue);
 // rehabilitation: the plan is kept (cash injected by the test stands for recovered club profits) and ends in graduation
 s=r.s;assert.ok(s.debt<40e6);s.cash=80e6;s.debt=0;let end=s;
 for(let i=0;i<60&&stage(end)&&!end.finance.gameOver;i++){end.history.forEach(h=>h.profit=1e6);end=adv(end);}assert.equal(end.finance.gameOver,undefined);assert.equal(stage(end),0,'rehabilitation graduated');
});
test('A: forced sale of part of the clubs in rehabilitation, voluntary sale, old saves and the sandbox',()=>{
 const pool=[...L.CATALOG,...L.SANDBOX_CLUBS].filter(c=>c.price>0).slice(0,3);let s=L.initialState(true);
 for(const c of pool)s=L.operate(s,{type:'acquire',id:c.id});assert.equal(s.clubs.length,3);
 s.sandbox=false;s.cash=-2e6;s.debt=50e6;let r=run(s,30,x=>stage(x)===3||!!x.finance.gameOver);assert.equal(stage(r.s),3);
 assert.equal(r.s.clubs.length,2,'half of the clubs (rounded down, at least one) sold');assert.equal(r.s.finance.distress.sold.length,1);assert.ok(L.financeSnapshot(r.s).liquidity>=0,'plan starts liquid');
 const before=r.s.cash,id=r.s.clubs[0].id,sold=L.operate(r.s,{type:'sellClub',id});assert.equal(sold.clubs.length,1);assert.ok(sold.cash>before);adv(sold,4);
 const old=company(50e6);delete old.finance;delete old.governance;const e=L.ensureState(structuredClone(old));assert.equal(e.finance.distress,undefined);assert.equal(L.governanceMode(e),'owner');assert.equal(adv(e).week,2);
 const legacy=company(50e6);legacy.finance.gameOver={week:1,reason:'x',assets:0,liabilities:0,equity:0};assert.throws(()=>adv(legacy),/파산/);
 const sb=L.initialState(true);sb.cash=-5e6;sb.debt=900e6;assert.equal(stage(adv(sb,52)),0,'sandbox: no stages');
});
test('SE-01: a long advance stops at the first warning and at every stage change, with the reason recorded',()=>{
 let s=adv(company(650000,0),52);assert.ok(s.week<10,'stopped early at week '+s.week);assert.ok(s.halt.reasons.some(r=>r.code==='runway'),JSON.stringify(s.halt));assert.equal(s.halt.requested,52);
 s=adv(s,52);assert.ok(s.halt.reasons.some(r=>['loss','liquidity','stage-1'].includes(r.code)));const codes=[];
 for(let i=0;i<40&&!s.finance.gameOver;i++){s=adv(s,52);for(const r of s.halt?.reasons||[])codes.push(r.code);}
 for(const c of ['stage-1','stage-2','stage-3'])assert.ok(codes.includes(c)||s.halt,c);assert.ok(s.finance.gameOver);
 let quiet=adv(company(100e6),26);assert.equal(quiet.week,5,'four losing weeks: one stop');assert.deepEqual(quiet.halt.reasons,[{code:'loss'}]);quiet=adv(quiet,26);assert.equal(quiet.week,31);assert.equal(quiet.halt,undefined);assert.equal(quiet.outlookLog.length,26);
 assert.ok(Math.abs(quiet.outlookLog[0].predicted-quiet.outlookLog[0].actual)<=1,'forecast of the recurring flow matches the week');
});
test('B: owner cannot be dismissed; a loss-making CEO is warned, pressed, challenged, voted out, and may take another company',()=>{
 let o=L.operate(company(900e6),{type:'governance',value:'owner'});assert.throws(()=>L.operate(adv(o),{type:'governance',value:'ceo'}),/새 게임/);
 o=adv(o,52);o=adv(o,52);assert.equal(o.governance.stage,0);assert.equal(o.governance.dismissed,undefined);
 let s=L.operate(company(900e6),{type:'governance',value:'ceo'});assert.equal(s.governance.trust,60);const stages=[];let guard=0;
 while(!s.governance.dismissed&&guard++<400){const st=s.governance.stage;s=adv(s);if(s.governance.stage!==st)stages.push([s.week,s.governance.stage]);if(s.governance.stage===4)s.governance.trust=0;}
 assert.deepEqual(stages.map(x=>x[1]),[1,2,3,4],'warning -> board demand -> activist -> proxy fight: '+JSON.stringify(stages));
 assert.ok(s.governance.reviews[s.governance.reviews.length-1].delta>=0,'first two quarters are a grace period');
 assert.ok(s.governance.dismissed.support<50);assert.throws(()=>adv(s),/해임/);assert.equal(s.finance.gameOver,undefined);
 const next=L.operate(s,{type:'ceoOffer'});assert.equal(next.week,1);assert.equal(next.governance.mode,'ceo');assert.equal(next.governance.career.length,1);assert.equal(next.cash,110e6);assert.equal(next.debt,30e6);assert.notEqual(next.name,s.name);adv(next,4);
 // a profitable CEO keeps the job; investor relations raises trust once a quarter; a won vote keeps the seat
 let p=L.operate(company(900e6),{type:'governance',value:'ceo'});for(let i=0;i<104;i++){p=adv(p);p.history.at(-1).profit=2e6;}assert.equal(p.governance.stage,0);assert.ok(p.governance.trust>60);
 const ir=L.operate(p,{type:'investorRelations'});assert.equal(ir.governance.trust,Math.min(100,p.governance.trust+3));assert.throws(()=>L.operate(ir,{type:'investorRelations'}),/13주/);
 const v=structuredClone(p);v.governance.stage=4;v.governance.voteWeek=v.week+1;v.governance.trust=70;const won=adv(v);assert.equal(won.governance.lastVote.won,true);assert.equal(won.governance.stage,1);
});
test('C: issue (same conditions as plan A), escrow, duplicate ban, crisis stop, expiry refund, cancel, claim and decline receipts, edition',()=>{
 let s=rich();const cash=s.cash,q=L.couponQuote(s,s.links[0]);assert.equal(q.why,'');assert.equal(q.max,4e6);
 assert.match(L.couponQuote(rich(80),rich(80).links[0]).why,/발행 조건/);
 s=L.operate(s,{type:'coupon',command:'issue',id:'a',purpose:'capital'});const c=s.coupons.list[0];
 assert.deepEqual(Object.keys(c).sort(),['amount','clubId','clubName','currency','edition','expiresWeek','game','id','issuedWeek','mode','purpose','se','seasonKey','slot','status'].sort());
 assert.equal(c.edition,L.EDITION);assert.equal(c.expiresWeek,c.issuedWeek+52);assert.equal(c.status,'pending');assert.equal(c.amount,4e6);assert.equal(c.currency,'EUR');assert.equal(c.mode,'player');
 assert.equal(s.cash,cash-4e6,'cash moved to escrow');assert.equal(L.couponEscrow(s),4e6);assert.equal(L.financeSnapshot(s).escrow,4e6);
 assert.throws(()=>L.operate(s,{type:'coupon',command:'issue',id:'a',purpose:'capital'}),/이미 발행/);
 s=L.operate(s,{type:'coupon',command:'issue',id:'b',purpose:'sponsor',years:3,amount:3e6});assert.equal(s.coupons.list.find(x=>x.clubId==='t-b').years,3);
 assert.throws(()=>L.operate(rich(),{type:'coupon',command:'issue',id:'a',purpose:'facility',facilityKey:'nope'}),/시설/);
 assert.equal(L.operate(rich(),{type:'coupon',command:'issue',id:'a',purpose:'facility',facilityKey:'youth'}).coupons.list[0].facilityKey,'youth');
 const feed=L.couponFeed(s,'touchline-manager','player');assert.equal(feed.format,'lucid-support-coupons');assert.equal(feed.coupons.length,2);assert.equal(feed.coupons[0].se,undefined);assert.equal(L.couponFeed(s,'touchline-manager','sandbox').coupons.length,0);
 // plan A does not also pay a club that has a coupon this season
 const after=adv(s);assert.equal(after.support.links.a.paid,0);assert.equal(after.support.links.b.paid,0);
 // receipts written by the club game into its own save, read through the link snapshot
 const claimed=structuredClone(s);claimed.links[0].snapshot.supportReceipts=[{id:c.id,status:'claimed'}];claimed.links[1].snapshot.supportReceipts=[{id:claimed.coupons.list.find(x=>x.clubId==='t-b').id,status:'declined'}];
 const done=L.operate(claimed,{type:'autoStop',value:'on'}),ca=done.coupons.list.find(x=>x.clubId==='t-a'),cb=done.coupons.list.find(x=>x.clubId==='t-b');
 assert.equal(ca.status,'claimed');assert.equal(done.support.links.a.paid,4e6);assert.equal(cb.status,'declined');assert.equal(done.cash,cash-4e6,'declined coupon refunded, claimed one spent');assert.equal(L.couponEscrow(done),0);
 // expiry after 52 weeks: refund
 let e=structuredClone(s);e.coupons.list.forEach(x=>x.expiresWeek=e.week+1);const before=e.cash;e=adv(e);assert.ok(e.coupons.list.every(x=>x.status==='expired'));assert.ok(e.ledger.filter(l=>/기한 만료/.test(l.label)).reduce((n,l)=>n+l.amount,0)===7e6);assert.ok(e.cash>before);
 // cancel, unlink, crisis recall, late claim honoured once
 const cancelled=L.operate(s,{type:'coupon',command:'cancel',id:c.id});assert.equal(cancelled.coupons.list.find(x=>x.id===c.id).status,'refunded');assert.equal(cancelled.cash,s.cash+4e6);
 assert.throws(()=>L.operate(cancelled,{type:'coupon',command:'issue',id:'a',purpose:'capital'}),/이미 발행/);
 const late=structuredClone(cancelled);late.links[0].snapshot.supportReceipts=[{id:c.id,status:'claimed'}];const honoured=L.operate(late,{type:'autoStop',value:'on'});assert.equal(honoured.cash,cancelled.cash-4e6);assert.equal(L.operate(honoured,{type:'autoStop',value:'on'}).cash,honoured.cash);
 const un=L.operate(L.operate(s,{type:'unlink',id:'b'}),{type:'autoStop',value:'on'});assert.equal(un.coupons.list.find(x=>x.clubId==='t-b').se.reason,'unlinked');
 const crisis=structuredClone(s);crisis.finance.distress={stage:1,since:crisis.week,deadline:crisis.week+12,cure:0,entryDebt:0};assert.throws(()=>L.operate(crisis,{type:'coupon',command:'issue',id:'a',purpose:'capital'}),/신규 차입|위기/);
 crisis.finance.distress.stage=2;crisis.finance.distress.repayTarget=0;const recalled=adv(crisis);assert.ok(recalled.coupons.list.every(x=>x.se.reason==='crisis'&&x.status==='refunded'));
 // receipts are read from the club game's own state; ids of the other edition are never matched
 const slot={mode:'player',slot:1,savedAt:'2026-12-01T00:00:00Z',summary:{teamName:'T'},state:{teamId:'x',career:{mode:'owner',clubJob:true},teams:[{id:'x',name:'T',budget:1}],parentSupport:{version:1,receipts:[{id:c.id,status:'claimed'},{id:'bad',status:'claimed'},{id:'sc-pub-x',status:'weird'}]}}};
 const snap=L.snapshotFromSlot('dugout-manager',slot,'abc');assert.deepEqual(snap.supportReceipts,[{id:c.id,status:'claimed'}]);
 assert.deepEqual(L.cleanCandidate({game:'dugout-manager',mode:'player',snapshot:snap},false).snapshot.supportReceipts,[{id:c.id,status:'claimed'}]);
 const other=structuredClone(s);other.coupons.list[0].edition=L.EDITION==='public'?'private':'public';assert.equal(L.couponFeed(other).coupons.length,1,'a coupon of the other edition is never handed out');
});
test('SE-02..04: outlook scenarios, decision preview, sport report, allocation reasons and snapshot freshness',()=>{
 const s=company(50e6,40e6),o=L.outlook(s);assert.ok(o.scenarios.conservative.points[3].cash<=o.scenarios.optimistic.points[3].cash);assert.equal(o.scenarios.base.points.length,4);
 assert.equal(o.scenarios.base.points[0].cash,50e6+4*o.scenarios.base.weekly);
 const p=L.previewDecision(s,'repay',20e6);assert.equal(p.cash,30e6);assert.equal(p.debt,20e6);assert.ok(p.interest<L.financeSnapshot(s).interest);
 const big=L.previewDecision(s,'acquire',49.9e6);assert.equal(big.risk,'runway');assert.equal(L.previewDecision(s,'acquire',60e6).affordable,false);
 let sb=L.initialState(true);for(const c of [...L.CATALOG,...L.SANDBOX_CLUBS].slice(0,4))sb=L.operate(sb,{type:'acquire',id:c.id});sb=adv(sb,4);
 const rep=L.sportReport(sb);assert.ok(rep.rows.length>=1);assert.ok(Math.abs(rep.rows.reduce((n,r)=>n+r.share,0)-1)<1e-9);assert.ok(rep.hhi<=10000);
 const goal=L.operate(sb,{type:'clubObjective',id:sb.clubs[0].id,value:'growth'});assert.equal(goal.clubs[0].objective.goal,'growth');assert.equal(L.objectiveReview(adv(goal,4).clubs[0],goal.week+4).goal,'growth');
 const r=rich();r.links[0].snapshot.savedAt=new Date(Date.now()-40*86400000).toISOString();r.links[1].snapshot.savedAt=new Date().toISOString();
 const al=L.supportAllocation(r);assert.equal(al.rows[0].fresh.level,'stale');assert.equal(al.rows[1].fresh.level,'fresh');assert.equal(al.rows[0].reason,'cap');assert.equal(al.rows[0].amount,4e6);
 assert.equal(L.supportAllocation(rich(80)).rows[0].reason,'streak');
});

test('SE-02 reconciliation, CM-07 cash buckets, withdrawal cap and objectives per sport',()=>{
 // a normal group with clubs: buy two catalogue clubs, run a few weeks
 let s=company(400e6);for(const c of L.SANDBOX_CLUBS.slice(0,2))s=L.operate(s,{type:'acquire',id:c.id});s=adv(s,4);
 assert.ok(s.clubs.length>=1,'clubs bought: '+s.clubs.length);const r=L.reconciliation(s);assert.equal(r.cols.length,4);assert.equal(r.gap,0,'reconciliation agrees with the projection on liquidity');
 for(const c of [r.now,...r.cols])assert.equal(c.net,c.hq+c.clubs+c.reserve-c.shortfall,'group net = hq + clubs + reserve - shortfall');
 assert.equal(r.now.hq,s.cash);assert.ok(Math.abs(r.now.clubs-L.financeSnapshot(s).clubCash)<=s.clubs.length,'club cash now = finance snapshot');
 // decision split: a club grant moves money from headquarters to the club; a coupon to the reserve
 const g=L.previewDecision(s,'clubSupport',5e6);assert.equal(g.split.hq[1]-g.split.hq[0],-5e6);assert.equal(g.split.clubs[1]-g.split.clubs[0],5e6);
 const w=L.previewDecision(s,'withdraw',1e12);assert.equal(w.amount,w.recoverable,'withdrawal capped at what clubs can pay out');assert.equal(w.cash,s.cash+w.recoverable);
 // CM-07: certain payments are overhead and interest only; estimates are a range; conditional events are kept apart
 const debt=company(80e6,40e6),b=L.cashBuckets(debt,13),f=L.hqFlow(debt);
 assert.equal(b.running,(f.overhead+f.interest)*13);assert.equal(b.dated,0);assert.ok(b.estimated.low<=b.estimated.base&&b.estimated.base<=b.estimated.high);
 assert.equal(b.committedFree,debt.cash-b.shortfall-b.running);
 const wk=company(80e6,40e6);wk.finance=L.ensureFinance(wk);wk.finance.distress={stage:2,since:1,deadline:30,cure:0,entryDebt:40e6,repayTarget:10e6,repaid:2e6,repayDue:wk.week+6};
 assert.equal(L.cashBuckets(wk,13).dated,8e6,'a creditor repayment due inside the window is a certain payment');assert.equal(L.cashBuckets(wk,4).dated,0,'outside the window it is not');
 // an expired operating contract earns nothing in the outlook
 if(s.clubs[0]){const e=structuredClone(s);e.clubs[0].expired=true;assert.equal(L.clubOutlook(e,e.clubs[0]).weeksLeft,0);}
 // objectives per sport
 let sb=L.initialState(true);for(const c of [...L.CATALOG,...L.SANDBOX_CLUBS].slice(0,3))sb=L.operate(sb,{type:'acquire',id:c.id});
 sb=L.operate(sb,{type:'clubObjective',id:sb.clubs[0].id,value:'cash'});sb=adv(sb,26);
 const row=L.sportReport(sb).rows.find(x=>x.sport===sb.clubs[0].sport);assert.equal(row.goals.cash,1);assert.ok(row.progress===null||row.progress>=0&&row.progress<=100);
});
