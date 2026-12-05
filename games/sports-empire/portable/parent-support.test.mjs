// node portable/parent-support.test.mjs  (needs esbuild: PORTABLE_ESBUILD=<path to esbuild> or an installed esbuild)
// Parent-company support (plan A): trigger, once-a-season payment, cap, diminishing returns, returns, flags, unlink, old saves.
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
fs.writeFileSync(path.join(dir,'entry.ts'),`export * from ${JSON.stringify(path.join(root,'lib/parent-support.ts'))};export {ensureState,initialState,operate} from ${JSON.stringify(path.join(root,'lib/empire-game.ts'))};export {financeSnapshot} from ${JSON.stringify(path.join(root,'lib/empire-finance.ts'))};`);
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
test('pool 20% of the year profit, split and capped per club, once a season',()=>{
 const s=group(),book=[],st=L.supportStatus(s);assert.equal(st.pool,Math.round(52e6*.2));
 const paid=L.payParentSupport(s,(l,n)=>book.push([l,n]),()=>{});
 // a: share 5.2M, cap 20% of 20M = 4M. b (created team): budget below floor 5M -> cap 1M.
 assert.equal(s.support.links.a.paid,4e6);assert.equal(s.support.links.b.paid,1e6);assert.equal(paid,5e6);
 assert.equal(s.support.links.a.value,4e6);assert.equal(L.payParentSupport(s,()=>{},()=>{}),0,'once a season');
 s.week+=52;s.history.push(...Array.from({length:52},(_,i)=>({week:106+i,cash:0,profit:1e6})));L.payParentSupport(s,()=>{},()=>{});
 assert.equal(s.support.links.a.paid,8e6);assert.equal(s.support.links.a.value,4e6+Math.round(4e6/(1+4e6/20e6)),'diminishing returns');
});
test('weekly return booked in SE, valuation counted as asset, flags pause, off and unlink end support',()=>{
 const s=group();L.payParentSupport(s,()=>{},()=>{});const before=L.financeSnapshot(s).investments;
 assert.ok(before>=5e6);const n=L.supportReturns(s,()=>{});assert.equal(n,Math.round(4e6*.0025)+Math.round(1e6*.0025));
 s.links[0].status='changed';assert.equal(L.supportReturns(s,()=>{}),Math.round(1e6*.0025));
 s.week+=52;s.history.push(...Array.from({length:52},(_,i)=>({week:106+i,cash:0,profit:1e6})));
 let t=L.operate(s,{type:'parentSupport',id:'b',value:'off'});L.payParentSupport(t,()=>{},()=>{});
 assert.equal(t.support.links.a.paid,4e6,'flagged link paused');assert.equal(t.support.links.b.paid,1e6,'off');
 t=L.operate(t,{type:'unlink',id:'a'});assert.equal(t.support.links.a,undefined);assert.ok(t.support.history.some(h=>h.link==='a'),'history stays');
});
test('advance pays once eligible and old saves without support load unchanged',()=>{
 const old=group();delete old.support;const e=L.ensureState(structuredClone(old));assert.equal(e.support,undefined);
 let s=group();const cash=s.cash;s=L.operate(s,{type:'advance'});assert.ok(s.support?.links?.a?.paid>0||!L.supportStatus(s).eligible);
 const sb=group();sb.sandbox=true;sb.cash=0;assert.equal(L.supportStatus(sb).eligible,true,'sandbox: reserve waived');
});
