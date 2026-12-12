'use strict';
// node --test launcher-desktop/tests/*.test.cjs — the read-only support coupon feed a manager game gets from Sports Empire's save.
const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const os=require('node:os');
const path=require('node:path');
const {gzipSync}=require('node:zlib');
const {DatabaseSync}=require('node:sqlite');
const {Archive,supportFeed}=require('../app/saves.cjs');
const tmp=()=>fs.mkdtempSync(path.join(os.tmpdir(),'lgp-support-'));
const coupon=(over={})=>({id:'sc-pub-run12345-3-1-abc',seasonKey:'S3',edition:'public',mode:'player',game:'touchline-manager',slot:1,clubId:'c1',clubName:'Club',amount:200000,currency:'GBP',purpose:'capital',issuedWeek:100,expiresWeek:152,status:'pending',se:{linkId:'touchline-manager:local-player:1'},...over});
const state=coupons=>({runId:'run12345-x',name:'Group',week:110,cash:5e6,coupons:{version:1,seq:3,list:coupons},links:[{secret:1}]});
function empireSave(root,mode,owner,value,gzip=false){
 const dir=path.join(root,'sports-empire',mode);fs.mkdirSync(dir,{recursive:true});
 const db=new DatabaseSync(path.join(dir,'saves.sqlite'));
 db.exec('CREATE TABLE empire_profiles(owner TEXT PRIMARY KEY, revision INTEGER, state TEXT, mutation TEXT, updated_at TEXT)');
 const text=gzip?'empire-gzip-v1:'+gzipSync(JSON.stringify(value)).toString('base64'):JSON.stringify(value);
 db.prepare('INSERT INTO empire_profiles VALUES(?,?,?,?,?)').run(owner,1,text,'',new Date().toISOString());db.close();
}
test('feed holds only pending public coupons of that game and mode, without Sports Empire bookkeeping',()=>{
 const f=supportFeed(state([coupon(),coupon({id:'sc-pub-run12345-3-2-b',game:'pit-manager'}),coupon({id:'sc-pub-run12345-3-3-c',status:'claimed'}),coupon({id:'sc-prv-run12345-3-4-d',edition:'private'}),coupon({id:'sc-pub-run12345-3-5-e',mode:'sandbox'})]),'touchline-manager','player');
 assert.equal(f.format,'lucid-support-coupons');assert.equal(f.edition,'public');assert.deepEqual(f.issuer,{runId:'run12345-x',company:'Group',week:110});
 assert.deepEqual(f.coupons.map(c=>c.id),['sc-pub-run12345-3-1-abc']);assert.equal('se' in f.coupons[0],false);
 assert.equal('cash' in f||'links' in f,false);
});
test('Archive.parentSupport reads the Sports Empire save of the asked mode (plain and gzip rows)',()=>{
 const base=tmp(),legacy=path.join(base,'legacy');
 try{
  empireSave(legacy,'player','portable-player',state([coupon()]));
  empireSave(legacy,'sandbox','sandbox:portable-sandbox',state([coupon({id:'sc-pub-run12345-3-9-s',mode:'sandbox'})]),true);
  const a=new Archive(base,legacy,()=>null);
  assert.deepEqual(a.parentSupport('touchline-manager','player').coupons.map(c=>c.id),['sc-pub-run12345-3-1-abc']);
  assert.deepEqual(a.parentSupport('touchline-manager','sandbox').coupons.map(c=>c.id),['sc-pub-run12345-3-9-s']);
  assert.equal(a.parentSupport('dugout-manager','player').coupons.length,0);
  assert.throws(()=>a.parentSupport('sports-empire','player'));assert.throws(()=>a.parentSupport('touchline-manager','other'));
  // the save is opened read-only: nothing changed on disk
  const db=new DatabaseSync(path.join(legacy,'sports-empire','player','saves.sqlite'),{readOnly:true});assert.equal(db.prepare('SELECT revision FROM empire_profiles').get().revision,1);db.close();
 }finally{fs.rmSync(base,{recursive:true,force:true});}
});
test('no Sports Empire save: null',()=>{
 const base=tmp();try{assert.equal(new Archive(base,path.join(base,'legacy'),()=>null).parentSupport('pit-manager','player'),null);}finally{fs.rmSync(base,{recursive:true,force:true});}
});
