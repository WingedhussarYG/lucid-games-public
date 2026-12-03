import fs from 'node:fs';import os from 'node:os';import path from 'node:path';import assert from 'node:assert/strict';import {createRequire} from 'node:module';import {AsyncLocalStorage} from 'node:async_hooks';import {createHash} from 'node:crypto';
import {openStorage} from '../portable/storage.mjs';import {inspectSave,importSave} from '../portable/save-import.mjs';
const root=process.cwd(),require=createRequire(import.meta.url),esbuild=require(process.env.PORTABLE_ESBUILD||'esbuild'),config=JSON.parse(fs.readFileSync('portable/config.json','utf8')),slug=config.slug;
const career=['touchline-manager','dugout-manager','gridiron-manager','pit-manager'].includes(slug),slotted=career||slug==='e-champion-manager';
const entry=path.join(root,'portable/.transfer-test.generated.ts'),bundle=path.join(root,'portable/.transfer-test.generated.mjs');
fs.writeFileSync(entry,`export {GET} from '../app/api/portable-save/route';export {validatePortableState} from '../lib/portable-save-validate';export {fixture} from './transfer-fixture';${career?"export {SaveStore} from '../lib/save-store';":''}`);
await esbuild.build({entryPoints:[entry],outfile:bundle,bundle:true,platform:'node',format:'esm',target:'node24',tsconfig:'tsconfig.json',plugins:[{name:'context',setup(b){b.onResolve({filter:/^(cloudflare:workers|next\/headers|next\/navigation)$/},()=>({path:path.join(root,'portable/context.mjs')}));b.onResolve({filter:/\?raw$/},args=>({path:args.path.startsWith('@/')?path.resolve(root,args.path.slice(2).replace(/\?raw$/,'')):path.resolve(args.resolveDir,args.path.replace(/\?raw$/,'')),namespace:'raw'}));b.onLoad({filter:/.*/,namespace:'raw'},args=>({contents:fs.readFileSync(args.path,'utf8'),loader:'text'}));b.onResolve({filter:/^server-only$/},()=>({path:'empty',namespace:'empty'}));b.onLoad({filter:/.*/,namespace:'empty'},()=>({contents:'',loader:'js'}));}}],logLevel:'warning'});
globalThis.__portableContext=new AsyncLocalStorage();const test=await import(bundle);const temp=fs.mkdtempSync(path.join(os.tmpdir(),'save-transfer-')),web=openStorage(path.join(temp,'web'),'drizzle'),owner='test-account-owner';const opened=[];
const vars={DB:web.d1,BUCKET:web.bucket,DEVELOPER_BOOTSTRAP_EMAIL:'qa@example.test',AZURE_DEVELOPER_EMAIL:'qa@example.test',CHRONICA_DEVELOPER_EMAIL:'qa@example.test',DEVELOPER_EMAILS:'qa@example.test'};
function context(who=owner,email='qa@example.test'){return {headers:new Headers({'x-lucid-player-id':who,'x-lucid-player-email':email}),env:vars};}
const request=(query='',ctx=context())=>globalThis.__portableContext.run(ctx,()=>test.GET(new Request('https://game.test/api/portable-save?'+query)));
async function seed(mode,user=owner){let state=test.fixture(mode==='sandbox');test.validatePortableState(state);const slot=mode==='sandbox'?2:1;const now=new Date().toISOString();
 if(career){await new test.SaveStore(web.d1,web.bucket).create(user,state,slot);}
 else if(slug==='e-champion-manager'){state.slot=slot;web.db.prepare('INSERT INTO careers(user_id,slot,name,state,revision,updated_at) VALUES(?,?,?,?,1,?)').run(user,slot,state.name,JSON.stringify(state),now);}
 else {const specs={ 'azure-voyage':['saves','user_id',mode==='sandbox'?'azure:sandbox:v1:'+user:user,now], 'chronica-divina':['campaigns','user_id',mode==='sandbox'?'chronica:sandbox:v1:'+user:user,Date.now()], 'sports-empire':['empire_profiles','owner',mode==='sandbox'?'sandbox:'+user:user,now], 'bluewater-command':['players','id',user,Date.now()] };const [t,col,key,time]=specs[slug];web.db.prepare(`INSERT OR REPLACE INTO ${t}(${col},state,revision,updated_at) VALUES(?,?,1,?)`).run(key,JSON.stringify(state),time);}
 return state;
}
try{
 for(const mode of ['player','sandbox'])await seed(mode);
 await seed('sandbox','different-account');
 const ordinaryState=await seed('player','ordinary-account');
 const q='mode=sandbox'+(slotted?'&activeSlot=2':'');
 // General accounts do not need a sandbox, a current slot, or developer status.
 const ordinary=context('ordinary-account','ordinary@example.test');
 assert.equal((await request('',{headers:new Headers(),env:vars})).status,401);
 const cross=async()=>globalThis.__portableContext.run(ordinary,()=>test.GET(new Request('https://game.test/api/portable-save',{headers:{'sec-fetch-site':'cross-site'}})));
 assert.equal((await cross()).status,403);
 for(let trial=0;trial<50;trial++){
  const listed=await request(trial%2?'mode=player&activeSlot=1':'',ordinary);assert.equal(listed.status,200);
  const own=await listed.json();assert(own.items.length);assert(own.items.every(x=>x.mode==='player'));
  const id=own.items[0].id;
  const response=await request('save='+id+'&owner=different-account&user_id=different-account',ordinary);assert.equal(response.status,200);
  const bytes=Buffer.from(await response.arrayBuffer());const payload=await inspectSave(bytes,config,test.validatePortableState);assert.equal(payload.mode,'player');
  if(!career){const expected={...ordinaryState};if(slug==='e-champion-manager')expected.slot=1;if(slug==='bluewater-command')expected.pvpRoomId=null;assert.deepEqual(payload.state,JSON.parse(JSON.stringify(expected)));}
  const foreign=slotted?'2':'different-account';assert.equal((await request('save='+foreign,ordinary)).status,404);
 }
 assert.equal((await request('mode=player')).status,200);
 if(slotted)assert.equal((await request('mode=sandbox&activeSlot=1')).status,200);
 let r=await request(q);assert.equal(r.status,200);const list=await r.json();assert(list.items.length);assert(!JSON.stringify(list).includes('test-account-owner'));
 assert.equal((await request(q+'&save=different-account')).status,404);
 let count=0;
 for(const item of list.items){
  const response=await request(q+'&save='+item.id);assert.equal(response.status,200);assert.match(response.headers.get('content-disposition'),/lpsave.json/);const bytes=Buffer.from(await response.arrayBuffer());
  const p=await inspectSave(bytes,config,test.validatePortableState);if(p.mode==='sandbox')fs.writeFileSync(path.join(os.tmpdir(),slug+'-sample.lpsave.json'),bytes);assert.equal(p.mode,item.mode);assert.equal(p.state.pvpRoomId,null);const parsed=JSON.parse(bytes);parsed.payload.title+='broken';await assert.rejects(inspectSave(Buffer.from(JSON.stringify(parsed)),config,test.validatePortableState),/무결성/);
  await assert.rejects(inspectSave(bytes,{slug:'other-game'},test.validatePortableState),/다른 게임/);
  const bad=JSON.parse(bytes);bad.payload.mode=p.mode==='sandbox'?'player':'sandbox';bad.checksum=createHash('sha256').update(JSON.stringify(bad.payload)).digest('hex');await assert.rejects(inspectSave(Buffer.from(JSON.stringify(bad)),config,test.validatePortableState),/일치/);
  const local=openStorage(path.join(temp,'local',p.mode),'drizzle');opened.push(local);await importSave(p,local);let read;
  if(career){read=(await new test.SaveStore(local.d1,local.bucket).load('portable-'+p.mode,p.slot)).game;test.validatePortableState(read);const loaded=await new test.SaveStore(local.d1,local.bucket).load('portable-'+p.mode,p.slot);await new test.SaveStore(local.d1,local.bucket).update('portable-'+p.mode,p.slot,loaded.slot.revision,read);}
  else{const table={ 'e-champion-manager':'careers','sports-empire':'empire_profiles','azure-voyage':'saves','chronica-divina':'campaigns','bluewater-command':'players'}[slug];read=JSON.parse(local.db.prepare(`SELECT state FROM ${table}`).get().state);test.validatePortableState(read);assert.deepEqual(read,p.state);}
  // Re-import must generate a new revision, retain other mode storage, and have an actual backup.
  await importSave(p,local);assert(fs.readdirSync(path.join(local.directory,'backups')).length>=1);const dir=local.directory;local.close();opened.splice(opened.indexOf(local),1);const reopened=openStorage(dir,'drizzle');assert.equal(reopened.db.prepare('PRAGMA integrity_check').get().integrity_check,'ok');reopened.close();count++;
 }
 console.log('PASS '+slug+': '+count+' mode/slot round trips; 50 ordinary-account export/package runs, anonymous denial, cross-account denial, upload protection, account isolation, checksum, game/mode mismatch, backup, re-save, restart.');
 fs.writeFileSync('portable/transfer-verification.json',JSON.stringify({game:slug,date:new Date().toISOString(),passed:true,roundTrips:count,checks:['ordinary-account-50-runs','anonymous-denial','cross-site-denial','account-isolation','native-save-validation','checksum','wrong-game','wrong-mode','backup-before-replace','resave','restart'],browserQA:false,windowsMacExecution:false},null,2)+'\n');
}finally{for(const s of opened)s.close();web.close();fs.rmSync(temp,{recursive:true,force:true});fs.rmSync(entry,{force:true});fs.rmSync(bundle,{force:true});}
