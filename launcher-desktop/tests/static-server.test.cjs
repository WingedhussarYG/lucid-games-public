'use strict';
// node --test launcher-desktop/tests/*.test.cjs — the static module server (World of Realms) and its mod endpoints.
const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const os=require('node:os');
const path=require('node:path');
const http=require('node:http');
const {staticServer}=require('../app/static-server.cjs');
const {ModStore}=require('../app/mods.cjs');
const {zipOf,png}=require('./mod-fixtures.cjs');
const tmp=()=>fs.mkdtempSync(path.join(os.tmpdir(),'lgp-static-'));
// raw request (fetch would not let a test send another Host header)
const get=(origin,p,headers={},method='GET')=>new Promise((resolve,reject)=>{
 const u=new URL(origin);
 const req=http.request({host:u.hostname,port:u.port,path:p,method,headers:{host:u.host,...headers}},res=>{const parts=[];res.on('data',d=>parts.push(d));res.on('end',()=>resolve({status:res.statusCode,headers:res.headers,body:Buffer.concat(parts)}));});
 req.on('error',reject);req.end();
});
function moduleDir(config){
 const dir=tmp();
 fs.writeFileSync(path.join(dir,'index.html'),'<!doctype html><title>x</title>');
 if(config)fs.writeFileSync(path.join(dir,'config.json'),JSON.stringify(config));
 return dir;
}
function sampleRealmsMod(base){
 const store=new ModStore(base);
 const mod={format:'lucid-mod',schema:1,id:'sample-realms-mod',name:'Sample Mod Pack',version:'1.0.0',author:'Sample Author',
  permissions:['names','images','rts-units'],games:{'world-of-realms':{units:[{id:'sample-guard',name:'Sample Guard',basedOn:'levy_footman',
   sprite:{image:'assets/units/guard.png',frameWidth:16,frameHeight:16,frames:2},portrait:'assets/units/face.png'}]}}};
 const zipFile=path.join(base,'sample.zip');
 fs.writeFileSync(zipFile,zipOf({'mod.json':JSON.stringify(mod),'assets/units/guard.png':png(32,16),'assets/units/face.png':png(8,8)}));
 store.importZip('world-of-realms',zipFile);store.setEnabled('world-of-realms','sample-realms-mod',true);
 return store.prepare('world-of-realms',{version:'6.0.2-public.10',config:{modApi:1}});
}
const sandboxed=r=>{assert.equal(r.headers['content-security-policy'],"default-src 'none'; sandbox");assert.equal(r.headers['x-content-type-options'],'nosniff');assert.equal(r.headers['cache-control'],'no-store');};

test('a module with modApi:1 serves the checked manifest and only the listed images',async()=>{
 const base=tmp(),dir=moduleDir({slug:'world-of-realms',modApi:1});
 const mods=sampleRealmsMod(base);
 assert.equal(mods.mods[0].name,'Sample Mod Pack');
 const srv=await staticServer(dir,'index.html',mods);
 try{
  assert.equal(srv.modded,1);
  const m=await get(srv.origin,'/api/mods');
  assert.equal(m.status,200);sandboxed(m);assert.match(m.headers['content-type'],/^application\/json/);
  const manifest=JSON.parse(m.body);
  assert.equal(manifest.game,'world-of-realms');assert.equal(manifest.mods[0].content.units[0].sprite.image,'/__lucid_mods/sample-realms-mod/assets/units/guard.png');
  const img=await get(srv.origin,'/__lucid_mods/sample-realms-mod/assets/units/guard.png');
  assert.equal(img.status,200);sandboxed(img);assert.equal(img.headers['content-type'],'image/png');assert.equal(img.body.subarray(1,4).toString(),'PNG');
  assert.equal((await get(srv.origin,'/__lucid_mods/sample-realms-mod/assets/units/guard.png',{},'HEAD')).status,200);
  // anything not in the mod's asset list is 404: the manifest file, unknown files, other mods, traversal, the launch file
  fs.writeFileSync(path.join(base,'mods','world-of-realms','sample-realms-mod','assets','units','extra.png'),png());
  for(const p of ['/__lucid_mods/sample-realms-mod/mod.json','/__lucid_mods/sample-realms-mod/assets/units/extra.png','/__lucid_mods/other-mod/assets/units/guard.png',
   '/__lucid_mods/sample-realms-mod/assets/../mod.json','/__lucid_mods/sample-realms-mod/assets/%2e%2e/mod.json','/__lucid_mods/.launch.json','/__lucid_mods/','/api/mods/x'])
   assert.equal((await get(srv.origin,p)).status,404,p);
  // the game files are still served; bad Host or Origin, or a write, is refused
  assert.equal((await get(srv.origin,'/')).status,200);
  assert.equal((await get(srv.origin,'/api/mods',{host:'evil.example'})).status,403);
  assert.equal((await get(srv.origin,'/api/mods',{origin:'http://evil.example'})).status,403);
  assert.equal((await get(srv.origin,'/api/mods',{},'POST')).status,403);
 }finally{await srv.close();}
});
test('modApi:1 without enabled mods: an empty manifest and no images',async()=>{
 const dir=moduleDir({slug:'world-of-realms',modApi:1});
 const srv=await staticServer(dir,'index.html',null);
 try{
  const m=await get(srv.origin,'/api/mods');
  assert.equal(m.status,200);assert.deepEqual(JSON.parse(m.body),{schema:1,game:'world-of-realms',mods:[]});assert.equal(srv.modded,0);
  assert.equal((await get(srv.origin,'/__lucid_mods/sample-realms-mod/assets/units/guard.png')).status,404);
 }finally{await srv.close();}
});
test('a module without modApi (or an older one without config.json) has no mod endpoints, even when given mods',async()=>{
 const base=tmp(),mods=sampleRealmsMod(base);
 for(const config of [null,{slug:'world-of-realms'},{slug:'world-of-realms',modApi:true},{slug:'world-of-realms',modApi:2}]){
  const srv=await staticServer(moduleDir(config),'index.html',mods);
  try{
   assert.equal(srv.modded,0);
   assert.equal((await get(srv.origin,'/api/mods')).status,404,JSON.stringify(config));
   assert.equal((await get(srv.origin,'/__lucid_mods/sample-realms-mod/assets/units/guard.png')).status,404);
   assert.equal((await get(srv.origin,'/')).status,200);
  }finally{await srv.close();}
 }
});
test('a manifest for another game or with a bad asset path is not served',async()=>{
 const base=tmp(),mods=sampleRealmsMod(base);
 const original=fs.readFileSync(mods.file,'utf8');
 for(const change of [m=>{m.game='colliding-worlds';},m=>{m.mods[0].assets.push('/__lucid_mods/sample-realms-mod/../x.png');},m=>{m.mods[0].assets=['/__lucid_mods/other-mod/assets/a.png'];},m=>{m.mods[0].id='../x';}]){
  const m=JSON.parse(original);change(m);fs.writeFileSync(mods.file,JSON.stringify(m));
  const errors=console.error;console.error=()=>{};
  const srv=await staticServer(moduleDir({slug:'world-of-realms',modApi:1}),'index.html',mods);
  try{
   assert.deepEqual(JSON.parse((await get(srv.origin,'/api/mods')).body).mods,[]);
   assert.equal((await get(srv.origin,'/__lucid_mods/sample-realms-mod/assets/units/guard.png')).status,404);
  }finally{console.error=errors;await srv.close();}
 }
});
