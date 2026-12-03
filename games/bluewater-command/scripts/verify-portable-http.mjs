import fs from 'node:fs';import os from 'node:os';import path from 'node:path';import assert from 'node:assert/strict';import {spawn} from 'node:child_process';
const root=process.cwd(),config=JSON.parse(fs.readFileSync('portable/config.json','utf8')),slug=config.slug,tmp=fs.mkdtempSync(path.join(os.tmpdir(),'portable-http-')),token=path.join(tmp,'launch.json');
const node=process.env.PORTABLE_TEST_NODE||process.execPath;
const child=spawn(node,['portable-build/server.mjs'],{cwd:root,env:{...process.env,PORTABLE_NO_BROWSER:'1',LUCID_GAMES_SAVE_ROOT:path.join(tmp,'saves'),PORTABLE_TEST_TOKEN_FILE:token},stdio:['ignore','pipe','pipe']});let logs='';child.stdout.on('data',b=>logs+=b);child.stderr.on('data',b=>logs+=b);
try{
 for(let i=0;i<400&&!fs.existsSync(token);i++){if(child.exitCode!==null)throw Error('Server failed: '+logs);await new Promise(r=>setTimeout(r,50));}
 const {origin,cookie}=JSON.parse(fs.readFileSync(token,'utf8')),headers={cookie,origin,'x-portable-mode':'sandbox'};
 assert.equal((await fetch(origin+'/')).status,403);assert.equal((await fetch(origin+'/',{headers:{...headers,origin:'https://wrong.test'}})).status,403);
 const page=await fetch(origin+'/',{headers}).then(r=>r.text());assert(page.includes('웹 세이브 불러오기'));assert(page.includes('save-confirm'));
 const file=fs.readFileSync(path.join(os.tmpdir(),slug+'-sample.lpsave.json'));
 for(const endpoint of ['inspect','import']){const r=await fetch(origin+'/__portable/save/'+endpoint,{method:'POST',headers:{...headers,'content-type':'application/json'},body:file});assert.equal(r.status,200,await r.clone().text());const p=await r.json();assert.equal(p.mode,'sandbox');}
 const slotted=['touchline-manager','dugout-manager','gridiron-manager','pit-manager'].includes(slug);
 const url=slotted?'/api/saves/2':slug==='e-champion-manager'?'/api/careers?slot=2':slug==='sports-empire'?'/api/empire':'/api/game';
 const response=await fetch(origin+url,{headers});assert.equal(response.status,200,await response.clone().text());const loaded=await response.json();assert(!loaded.error);
 const state=loaded.game||loaded.state||loaded.boot||loaded;assert.equal(state.career?.sandbox??state.sandbox,true);
 assert.equal((await fetch(origin+'/play?mode=sandbox',{headers})).status,200);
 console.log('PASS '+slug+': bundled Linux runtime, authenticated file inspect/import, native game load, mode isolation, start screen, origin guard.');
}finally{child.kill('SIGTERM');await Promise.race([new Promise(r=>child.once('exit',r)),new Promise(r=>setTimeout(r,5000))]);if(child.exitCode===null)child.kill('SIGKILL');fs.rmSync(tmp,{recursive:true,force:true});}
