// node portable/parent-support.test.mjs  (needs esbuild: PORTABLE_ESBUILD=<path to esbuild> or an installed esbuild)
// Parent-company support (plan A): trigger, once-a-season automatic commitments within the pool, cap, flags, off, unlink,
// club season dividends credited once per receipt, old saves.
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {createRequire} from 'node:module';
import {fileURLToPath,pathToFileURL} from 'node:url';
const here=path.dirname(fileURLToPath(import.meta.url)),root=path.dirname(here),require=createRequire(import.meta.url);
const esbuild=process.env.PORTABLE_ESBUILD?require(process.env.PORTABLE_ESBUILD):require('esbuild');
const dir=fs.mkdtempSync(path.join(os.tmpdir(),'se-support-')),out=path.join(dir,'bundle.mjs');
fs.writeFileSync(path.join(dir,'entry.ts'),`export * from ${JSON.stringify(path.join(root,'lib/parent-support.ts'))};export {ensureState,initialState,operate} from ${JSON.stringify(path.join(root,'lib/empire-game.ts'))};export {financeSnapshot} from ${JSON.stringify(path.join(root,'lib/empire-finance.ts'))};export {cancelCoupon,settleCoupons,couponFeed,autoCommitments,creditDividends,readDividends,reconcileCoupons} from ${JSON.stringify(path.join(root,'lib/support-coupons.ts'))};export {EDITION} from ${JSON.stringify(path.join(root,'lib/edition.ts'))};`);
await esbuild.build({entryPoints:[path.join(dir,'entry.ts')],outfile:out,bundle:true,format:'esm',platform:'node',tsconfig:path.join(root,'tsconfig.json'),logLevel:'error'});
const L=await import(pathToFileURL(out).href);fs.rmSync(dir,{recursive:true,force:true});
const link=(id,budget,extra={})=>({id,game:'touchline-manager',syncedAt:'',origin:'device',snapshot:{sourceOwner:'local-player',slot:1,revision:'r',name:'Club '+id,teamId:'t-'+id,day:'',league:'',budget,currency:'EUR',facilities:{},sandbox:false,mode:'owner',savedAt:'',founded:id==='b'},...extra});
// A group with two profitable seasons of history (week profit $1M) and plenty of cash.
function group(weeks=105,profit=1e6){const s=L.initialState(false);s.week=weeks;s.history=Array.from({length:weeks},(_,i)=>({week:i+1,cash:s.cash,profit:i?profit:0}));s.links=[link('a',20e6),link('b',2e6)];return s;}
test('no support before two profitable seasons, or in crisis, or without reserve',()=>{
 assert.equal(L.supportStatus(group(80)).eligible,false);
 assert.equal(L.supportStatus(group(105)).eligible,true);
 const loss=group();loss.history[30].profit=-60e6;assert.equal(L.supportStatus(loss).eligible,false);
 const poor=group();poor.cash=10e6;assert.equal(L.supportStatus(poor).eligible,false);
 const crisis=group();crisis.finance.liquidityWeeks=1;assert.equal(L.supportStatus(crisis).eligible,false);
});
const issued=(s,id)=>(s.coupons?.list||[]).filter(c=>c.se?.linkId===id);
test('plan A concludes capital commitments within the pool, split and capped per club, once a season',()=>{
 const s=group(),book=[],st=L.supportStatus(s);assert.equal(st.pool,Math.round(52e6*.2));
 const total=L.autoCommitments(s,(l,n)=>book.push([l,n]));
 // a: share 5.2M, cap 20% of 20M = 4M. b (created team): budget below floor 5M -> cap 1M.
 assert.equal(issued(s,'a')[0].amount,4e6);assert.equal(issued(s,'b')[0].amount,1e6);assert.equal(total,5e6);
 assert.ok(issued(s,'a').every(c=>c.purpose==='capital'&&c.status==='pending'));assert.equal(book.reduce((n,[,v])=>n+v,0),-5e6,'moved to committed funds');
 assert.equal(s.support.links.a.paid,0,'nothing given before the club claims');
 assert.equal(L.supportStatus(s).pool,Math.round(52e6*.2)-5e6,'pool reduced by the commitments');
 assert.equal(L.autoCommitments(s,()=>{}),0,'once a season');
 s.week+=52;s.history.push(...Array.from({length:52},(_,i)=>({week:106+i,cash:0,profit:1e6})));L.autoCommitments(s,()=>{});
 assert.equal(issued(s,'a').length,2,'next season again');
});
test('auto commitments use only what manual commitments left of the season pool',()=>{
 let m=group();m.links=[link('a',200e6),link('b',200e6)];m=L.operate(m,{type:'coupon',command:'issue',id:'a',purpose:'capital',amount:8e6});
 assert.equal(L.supportStatus(m).pool,Math.round(52e6*.2)-8e6);L.autoCommitments(m,()=>{});
 assert.equal(issued(m,'a').length,1,'a already has this season');assert.equal(issued(m,'b')[0].amount,Math.round(52e6*.2)-8e6);
 assert.equal(L.supportStatus(m).pool,0,'total issued = pool');
});
test('flags and off',()=>{
 const s=group();s.links[0].status='changed';let t=L.operate(s,{type:'parentSupport',id:'b',value:'off'});L.autoCommitments(t,()=>{});
 assert.equal(issued(t,'a').length,0,'flagged link paused');assert.equal(issued(t,'b').length,0,'off');
 t=L.operate(t,{type:'unlink',id:'a'});assert.equal(t.support?.links?.a,undefined);
});
// receipts of this build's edition; the other edition's are never read
const tag=L.EDITION==='public'?'pub':'prv',other=L.EDITION==='public'?'prv':'pub',otherEd=L.EDITION==='public'?'private':'public';
const dv=(id,season,amount,extra={})=>({id:id.replace('dv-pub-',`dv-${tag}-`),kind:'dividend',season,amount,currency:'EUR',edition:L.EDITION,game:'touchline-manager',mode:'player',clubId:'t-a',...extra});
test('club dividends: credited once per receipt id, only the linked club, only this edition',()=>{
 const s=group(),book=[];const b=(l,n)=>book.push([l,n]);
 const read=L.readDividends({dividends:[dv('dv-pub-x-2026',2026,3e6),{...dv('dv-pub-x-2026',2026,9e6),id:`dv-${other}-x-2026`,edition:otherEd},{id:'dv-pub-bad',kind:'dividend',season:2026,amount:-5}]});
 assert.deepEqual(read.map(d=>d.id),[`dv-${tag}-x-2026`],'other edition and bad rows ignored');
 s.links[0].snapshot.supportDividends=[dv('dv-pub-x-2026',2026,3e6),dv('dv-pub-y-2026',2026,1e6,{clubId:'other'}),dv('dv-pub-z-2026',2026,1e6,{mode:'sandbox'})];
 assert.equal(L.creditDividends(s,b),true);assert.deepEqual(book,[['Club a 모기업 배당 · 2026 시즌',3e6]]);
 assert.equal(L.creditDividends(s,b),false,'second read');assert.equal(book.length,1);
 // unlink and relink (a new snapshot carries the same receipt): no second credit
 let t=L.operate(s,{type:'unlink',id:'a'});t.links.push(link('a',20e6));t.links.at(-1).snapshot.supportDividends=[dv('dv-pub-x-2026',2026,3e6),dv('dv-pub-x-2027',2027,2e6)];
 const cash=t.cash;L.creditDividends(t,b);assert.equal(book.length,2);assert.equal(book[1][1],2e6,'only the new season');
 assert.equal(t.dividends.total,5e6);assert.equal(t.dividends.byLink.a,5e6);void cash;
});
test('advance: no weekly support return any more, and old saves without support load unchanged',()=>{
 const old=group();delete old.support;const e=L.ensureState(structuredClone(old));assert.equal(e.support,undefined);
 let s=group();s.support={links:{a:{paid:4e6,value:4e6,returned:0}},history:[],returned:0};s=L.operate(s,{type:'advance'});
 assert.ok(!s.ledger?.some?.(x=>/브랜드·스폰서 배당/.test(x.label||'')),'no weekly return');assert.equal(s.support.returned,0);
 assert.ok(issued(s,'a').length+issued(s,'b').length>0||!L.supportStatus(s).eligible,'advance concludes commitments');
 const sb=group();sb.sandbox=true;sb.cash=0;assert.equal(L.supportStatus(sb).eligible,true,'sandbox: reserve waived');
});

test('a stale cancellation and a late device receipt reconcile exactly once',()=>{
 const a=group(),entries=[],book=(l,n)=>entries.push(n);L.autoCommitments(a,book);
 const b=structuredClone(a),c=issued(a,'a')[0];L.cancelCoupon(a,c.id,book);
 const r={id:c.id,amount:c.amount,status:'claimed'};
 b.links[0].snapshot.supportReceipts=[r];L.reconcileCoupons(b,book);
 a.links[0].snapshot.supportReceipts=[r];L.reconcileCoupons(a,book);L.reconcileCoupons(a,book);
 assert.equal(c.status,'claimed');assert.deepEqual(entries,[-4e6,-1e6,4e6,-4e6]);
 assert.throws(()=>L.cancelCoupon(a,c.id,book));
});
test('incompatible restored receipts are held, never reissued',()=>{
 const a=group(),book=()=>{};L.autoCommitments(a,book);const c=issued(a,'a')[0];
 a.links[0].snapshot.supportReceipts=[{id:c.id,status:'claimed',amount:c.amount+1}];
 L.reconcileCoupons(a,book);a.week=c.expiresWeek+1;L.settleCoupons(a,book);
 assert.ok(c.se.hold);assert(!L.couponFeed(a).coupons.some(x=>x.id===c.id));
 const d=dv('dv-pub-x-2026',2026,300);a.links[0].snapshot.supportDividends=[d,{...d,amount:301}];
 const cash=[];L.creditDividends(a,(l,x)=>cash.push(x));a.links[0].snapshot.supportDividends=[d];
 L.creditDividends(a,(l,x)=>cash.push(x));assert.equal(cash.length,0);
});

test('two device journals converge through reordered claim, decline, expiry and cancellation',()=>{
 const copy=x=>JSON.parse(JSON.stringify(x));
 for(const action of ['cancel','expire','none'])for(const state of ['claimed','declined'])for(const first of [true,false]){
  const ledger=[],book=(_,v)=>ledger.push(v);
  const seed=group();L.setSupportPolicy(seed,'b','off');L.autoCommitments(seed,book);
  const id=issued(seed,'a')[0].id,amount=issued(seed,'a')[0].amount;
  let a=copy(seed),b=copy(seed);
  b.links[0].snapshot.supportReceipts=[{id,status:state,amount}];
  const sync=()=>{a=copy(a);a.links[0].snapshot=copy(b.links[0].snapshot);L.reconcileCoupons(a,book)};
  if(first)sync();
  if(action==='cancel'&&!first)L.cancelCoupon(a,id,book);
  if(action==='expire'){a.week=issued(a,'a')[0].expiresWeek+1;L.settleCoupons(a,book)}
  sync();a.links[0].snapshot=copy(seed.links[0].snapshot);L.reconcileCoupons(a,book);sync();sync();
  assert.equal(ledger.reduce((n,v)=>n+v,0),state==='claimed'?-amount:0);
  assert.equal(a.support?.links.a?.paid||0,state==='claimed'?amount:0);
  assert.equal(L.couponFeed(a).coupons.filter(x=>x.id===id).length,0);
 }
});
test('surviving receipts rebuild an incomplete dividend index without crediting twice',()=>{
 const a=group(),book=[],post=(_,n)=>book.push(n);a.links[0].snapshot.supportDividends=[dv('dv-pub-x-2026',2026,341000)];
 L.creditDividends(a,post);const b=JSON.parse(JSON.stringify(a));b.dividends.seen=[];
 L.creditDividends(b,post);L.creditDividends(b,post);assert.deepEqual(book,[341000]);assert.equal(b.dividends.seen.length,1);
});
