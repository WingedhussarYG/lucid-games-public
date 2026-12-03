import assert from 'node:assert/strict';
import test from 'node:test';
import {fileURLToPath} from 'node:url';
import {Miniflare} from 'miniflare';
const developmentPreviewMeta=/<meta(?=[^>]*\bname=["']codex-preview["'])(?=[^>]*\bcontent=["']development["'])[^>]*>/i;
test('built Worker renders public sign-in and protects developer HTML and downloads', {timeout:45000}, async()=>{
 // The app now reads cloudflare:workers for identity policy, so its production
 // bundle must execute in workerd rather than Node's unsupported ESM loader.
 const mf=new Miniflare({modules:true,modulesRules:[{type:'ESModule',include:['**/*.js']}],scriptPath:fileURLToPath(new URL('../dist/server/index.js',import.meta.url)),modulesRoot:fileURLToPath(new URL('../dist/server/',import.meta.url)),compatibilityDate:'2026-03-01',compatibilityFlags:['nodejs_compat'],bindings:{AZURE_DEVELOPER_EMAIL:'owner@example.test'},serviceBindings:{ASSETS:async()=>new Response('Not found',{status:404})}});
 try{
  const response=await mf.dispatchFetch('http://localhost/',{headers:{accept:'text/html'}});assert.equal(response.status,200);assert.match(response.headers.get('content-type')??'',/^text\/html\b/i);const html=await response.text();assert.match(html,developmentPreviewMeta);assert.match(html,/login-button/);assert.doesNotMatch(html,/signin-with/);assert.doesNotMatch(html,/href="\/analysis"/);
  for(const path of ['/analysis','/data/court-expansion-plan.json','/data/ship-research.json','/data/ship-research.csv']){
   const denied=await mf.dispatchFetch('http://localhost'+path,{headers:{accept:'text/html','x-lucid-player-id':'normal-id','x-lucid-player-email':'normal@gmail.test'}});assert.equal(denied.status,404,path);assert.doesNotMatch(await denied.text(),/royal-venice/);
  }
  const owner=await mf.dispatchFetch('http://localhost/data/court-expansion-plan.json',{headers:{'x-lucid-player-id':'owner-id','x-lucid-player-email':'owner@example.test'}});assert.equal(owner.status,200);assert.match(owner.headers.get('Cache-Control'),/no-store/);assert.equal((await owner.json()).enabled,false);
 }finally{await mf.dispose();}
});
