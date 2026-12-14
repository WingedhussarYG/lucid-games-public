import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import http from 'node:http';
import {fileURLToPath} from 'node:url';
import {AsyncLocalStorage} from 'node:async_hooks';
import {randomBytes,timingSafeEqual} from 'node:crypto';
import {Readable} from 'node:stream';
import {gunzipSync,createBrotliDecompress} from 'node:zlib';
import {pipeline} from 'node:stream/promises';
import {openStorage,atomicWrite} from './storage.mjs';
import {inspectSave,describeSave,importSave,importSection} from './save-import.mjs';
const root=path.dirname(fileURLToPath(import.meta.url));
const config=JSON.parse(fs.readFileSync(path.join(root,'config.json'),'utf8'));
const saveRoot=process.env.LUCID_GAMES_SAVE_ROOT||path.join(os.homedir(),'Lucid Games Public',config.slug);
const stores=new Map();
const launchToken=randomBytes(32).toString('hex');
const sessionCookie='lucid_'+config.slug.replaceAll('-','_');
globalThis.__portableContext=new AsyncLocalStorage();
const api=await import('./routes.mjs');
const mime={'.html':'text/html; charset=utf-8','.js':'text/javascript; charset=utf-8','.mjs':'text/javascript; charset=utf-8','.css':'text/css; charset=utf-8','.json':'application/json; charset=utf-8','.svg':'image/svg+xml','.webp':'image/webp','.png':'image/png','.jpg':'image/jpeg','.jpeg':'image/jpeg','.woff2':'font/woff2','.woff':'font/woff','.wasm':'application/wasm','.mp3':'audio/mpeg','.ogg':'audio/ogg','.mp4':'video/mp4'};
function storage(mode){if(!stores.has(mode))stores.set(mode,openStorage(path.join(saveRoot,mode),path.join(root,'migrations')));return stores.get(mode);}
function equal(a,b){return typeof a==='string'&&a.length===b.length&&timingSafeEqual(Buffer.from(a),Buffer.from(b));}
function authorised(req){return (req.headers.cookie||'').split(';').some(x=>{const [key,...v]=x.trim().split('=');return key===sessionCookie&&equal(v.join('='),launchToken);});}
function json(res,value,status=200){res.writeHead(status,{'Content-Type':'application/json; charset=utf-8','Cache-Control':'no-store'});res.end(JSON.stringify(value));}
async function body(req,limit=30*1024*1024){const chunks=[];let size=0;for await(const chunk of req){size+=chunk.length;if(size>limit)throw Object.assign(Error('Request too large'),{status:413});chunks.push(chunk);}return Buffer.concat(chunks);}
const escape=x=>String(x).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
function chooser(){return `<!doctype html><html lang="ko"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>${escape(config.title)} · Desktop</title><link rel="stylesheet" href="/fonts/lucid.css"><style>body{margin:0;background:#0c141b;color:#e9eef3;font:16px/1.7 "Lucid Noto Sans", "Lucid Noto Sans SC", "Lucid Noto Sports", sans-serif}main{max-width:900px;margin:7vh auto;padding:32px}h1{font-size:36px}small{color:#8ba0b3}section{background:#142330;border:1px solid #2d4354;border-radius:16px;padding:28px;margin:20px 0}h2{margin:0 0 14px}button,a{color:inherit}button{border:0;background:#aada83;color:#12220e;padding:14px 24px;font:bold 16px "Lucid Noto Sans", "Lucid Noto Sans SC", "Lucid Noto Sports", sans-serif;border-radius:8px;cursor:pointer}p,li{max-width:76ch}.mode-normal{background:#97c9ed}.path{overflow-wrap:anywhere;color:#a2b4c4;font-size:13px}a{margin-right:20px}#notice{border:2px solid #deb871}label{display:block;margin:20px 0}</style><main><small>LUCID GAMES · DESKTOP EDITION · ${escape(config.version)}</small><h1>${escape(config.title)}</h1><p>플레이 모드를 선택하세요. 각 모드의 세이브는 이 컴퓨터에 따로 저장됩니다.</p><section><h2>일반 플레이</h2><p>현재 웹버전의 일반 규칙과 성장·자원 제한을 적용합니다.</p><button class="mode-normal" onclick="location.href='/play?mode=player'">일반 플레이 시작 / 이어하기</button></section><section><h2>개발자 샌드박스</h2><p>개발·실험용 자원과 특수 기능을 사용합니다. 실제 변경 사항을 확인한 뒤 시작하세요.</p><button onclick="document.getElementById('notice').hidden=false;document.getElementById('notice').scrollIntoView({behavior:'smooth'})">샌드박스 차이 확인</button></section><section id="notice" hidden><h2>샌드박스 시작 안내</h2><ul>${config.sandboxNotice.map(x=>'<li>'+escape(x)+'</li>').join('')}</ul><p><strong>일반 세이브와 분리됩니다.</strong> 샌드박스 상태를 일반 세이브에 덮어쓰지 않습니다.</p><label><input id="ack" type="checkbox" onchange="document.getElementById('begin').disabled=!this.checked"> 위 차이를 확인했습니다.</label><button id="begin" disabled onclick="location.href='/play?mode=sandbox'">샌드박스 시작 / 이어하기</button></section>${importSection}<section><h2>로컬 저장</h2><p class="path">${escape(saveRoot)}<br>player/saves.sqlite · sandbox/saves.sqlite · objects/</p><p>저장 데이터는 프로그램 폴더와 분리되어 업데이트 시에도 유지됩니다. 게임 종료 후 위 폴더 전체를 복사하면 백업할 수 있습니다.</p><p>이 패키지는 인터넷 없이 내장 실행 환경과 게임 전용 창으로 실행됩니다. 온라인 PvP, Google Drive, 웹사이트 진행과의 자동 연동은 별도 온라인 서비스이므로 이 로컬판에서는 사용할 수 없습니다.</p><button onclick="fetch('/__portable/shutdown',{method:'POST'}).then(()=>document.body.innerHTML='<main><h1>게임을 종료했습니다.</h1><p>이 창을 닫으세요.</p></main>')">프로그램 종료</button></section></main></html>`;}
function localHeaders(req,mode){const h=new Headers();for(const [key,value]of Object.entries(req.headers))if(value!==undefined&&!key.toLowerCase().startsWith('x-lucid-player-'))h.set(key,Array.isArray(value)?value.join(','):value);h.set('x-lucid-player-id','portable-'+mode);h.set('x-lucid-player-email',mode==='sandbox'?'sandbox@portable.local':'player@portable.local');h.set('x-lucid-player-full-name',encodeURIComponent('로컬 플레이어'));h.set('x-lucid-player-full-name-encoding','percent-encoded-utf-8');return h;}
// User mods, desktop launcher only: the launcher checks the enabled mods and passes them as a manifest file.
// It is served read-only (window.__PORTABLE__.mods, /api/mods) with the mods' images under /__lucid_mods/<id>/assets/.
// A standalone package or the website never has mods.
const mods=(()=>{
 const file=process.env.LUCID_MODS_MANIFEST,dir=process.env.LUCID_MODS_DIR;
 if(!process.parentPort||process.env.LUCID_DESKTOP!=='1'||!config.modApi||!file||!dir)return null;
 try{
  const manifest=JSON.parse(fs.readFileSync(file,'utf8')),assets=new Map();
  if(manifest?.schema!==1||manifest.game!==config.slug||!Array.isArray(manifest.mods)||manifest.mods.length>64)throw Error('Invalid manifest');
  for(const mod of manifest.mods){
   if(!/^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$/.test(mod?.id)||!Array.isArray(mod.assets))throw Error('Invalid mod');
   const prefix='/__lucid_mods/'+mod.id+'/',base=path.resolve(dir,mod.id);
   for(const url of mod.assets){
    if(typeof url!=='string'||!url.startsWith(prefix+'assets/')||!/^[A-Za-z0-9._/-]+\.(?:png|webp|jpe?g)$/i.test(url)||url.split('/').some(p=>p==='..'||p==='.'))throw Error('Invalid asset');
    const target=path.resolve(base,url.slice(prefix.length));if(!target.startsWith(base+path.sep))throw Error('Invalid asset');
    assets.set(url,target);
   }
  }
  return manifest.mods.length?{manifest,assets}:null;
 }catch(error){console.error('mods: '+error.message);return null;}
})();
function serveMod(u,res){
 const file=mods?.assets.get(u.pathname),st=file&&fs.lstatSync(file,{throwIfNoEntry:false});
 if(!st?.isFile()||st.size>4*1024*1024)return json(res,{error:'File not found'},404);
 const ext=path.extname(file).toLowerCase();
 res.writeHead(200,{'Content-Type':ext==='.png'?'image/png':ext==='.webp'?'image/webp':'image/jpeg','Content-Length':st.size,'Cache-Control':'no-store','Content-Security-Policy':"default-src 'none'; sandbox"});
 fs.createReadStream(file).pipe(res);
}
let origin='',closing=false,importing=false,activeRequests=0;
const server=http.createServer(async(req,res)=>{
 try{
  if(req.headers.host!==origin.replace('http://',''))return json(res,{error:'Invalid Host'},403);
  if(req.headers.origin&&req.headers.origin!==origin)return json(res,{error:'Invalid Origin'},403);
  const u=new URL(req.url,origin);
  res.setHeader('X-Content-Type-Options','nosniff');res.setHeader('Referrer-Policy','no-referrer');res.setHeader('Cross-Origin-Resource-Policy','same-origin');
  if(u.pathname==='/'&&equal(u.searchParams.get('launch'),launchToken)){
   res.writeHead(303,{'Set-Cookie':`${sessionCookie}=${launchToken}; HttpOnly; SameSite=Strict; Path=/`,'Location':'/','Cache-Control':'no-store'});return res.end();
  }
  if(!authorised(req))return json(res,{error:'실행 파일로 게임을 다시 여세요.'},403);
  if(u.pathname==='/__portable/save/inspect'||u.pathname==='/__portable/save/import'){
   if(req.method!=='POST')return json(res,{error:'POST required'},405);
   if(importing||activeRequests)return json(res,{error:'다른 게임 창의 진행을 멈춘 뒤 다시 시도하세요.'},409);
   importing=true;try{
    const data=await inspectSave(await body(req,32*1024*1024),config,api.validatePortableState).catch(error=>{error.status=400;throw error;});
    if(u.pathname.endsWith('/inspect'))return json(res,describeSave(data));
    return json(res,await importSave(data,storage(data.mode)));
   }finally{importing=false;}
  }
  if(u.pathname==='/api/mods'){if(req.method!=='GET')return json(res,{error:'GET required'},405);return json(res,mods?mods.manifest:{schema:1,game:config.slug,mods:[]});}
  if(u.pathname.startsWith('/__lucid_mods/')){if(!['GET','HEAD'].includes(req.method))return json(res,{error:'GET required'},405);return serveMod(u,res);}
  if(u.pathname==='/__portable/shutdown'&&req.method==='POST'){json(res,{ok:true});if(process.parentPort)process.parentPort.postMessage({type:'lucid-exit-request'});else setTimeout(shutdown,100);return;}
  if(u.pathname==='/'||['/signin','/signout','/callback'].includes(u.pathname)){
   res.writeHead(200,{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'});return res.end(chooser());
  }
  const mode=req.headers['x-portable-mode']||u.searchParams.get('mode');
  if(u.pathname==='/play'){
   if(!['player','sandbox'].includes(mode)){res.writeHead(303,{Location:'/'});return res.end();}
   const store=storage(mode),prefs=readPreferences(store);
   const boot={mode,slug:config.slug,title:config.title,saveDirectory:store.directory,prefs,...(config.edition==='private'&&process.parentPort?{courtMod:readCourtMod()}:{}),...(mods?{mods:mods.manifest}:{})};
   let html=fs.readFileSync(path.join(root,'www/index.html'),'utf8').replace('/*PORTABLE_BOOT*/','window.__PORTABLE__='+JSON.stringify(boot).replaceAll('<','\\u003c')+';');
   res.writeHead(200,{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'});return res.end(html);
  }
  if(u.pathname==='/__portable/preferences'){
   if(!['player','sandbox'].includes(mode))return json(res,{error:'Mode required'},400);
   const store=storage(mode);if(req.method==='POST'){const value=JSON.parse((await body(req,2*1024*1024)).toString());if(!value||Array.isArray(value)||typeof value!=='object')throw Error('Invalid preferences');atomicWrite(path.join(store.directory,'preferences.json'),JSON.stringify(value));}return json(res,{ok:true});
  }
  if(u.pathname.startsWith('/api/')||(config.slug==='azure-voyage'&&u.pathname.startsWith('/data/'))){
   if(importing)return json(res,{error:'세이브를 불러오는 중입니다. 잠시 후 다시 시도하세요.'},409);
   if(!['player','sandbox'].includes(mode))return json(res,{error:'Mode required'},400);
   activeRequests++;let released=false;const release=()=>{if(!released){released=true;activeRequests--;}};res.once('finish',release);res.once('close',release);
   if(u.pathname==='/api/bridge'||(u.pathname==='/api/empire'&&config.slug!=='sports-empire')||u.pathname.startsWith('/api/pvp'))return json(res,{error:'이 기능은 온라인 연결이 필요합니다. 로컬 패키지에서는 사용할 수 없습니다.'},409);
   if(u.pathname==='/api/config')return json(res,{googleClientId:''});
   if(u.pathname.startsWith('/api/portable'))return json(res,{error:'다운로드는 웹 샌드박스에서 이용하세요.'},404);
   const store=storage(mode),h=localHeaders(req,mode);
   const variables={...(process.parentPort&&['touchline-manager','dugout-manager','gridiron-manager','court-manager','pit-manager','e-champion-manager'].includes(config.slug)?{PARENT_SUPPORT:()=>launcherParentSupport(mode)}:{}),DB:store.d1,BUCKET:store.bucket,DEVELOPER_BOOTSTRAP_EMAIL:'sandbox@portable.local',AZURE_DEVELOPER_EMAIL:'sandbox@portable.local',CHRONICA_DEVELOPER_EMAIL:'sandbox@portable.local',DEVELOPER_EMAILS:'sandbox@portable.local'};
   if(['azure-voyage','chronica-divina'].includes(config.slug))u.searchParams.set('mode',mode);
   if(config.slug==='sports-empire')u.searchParams.set('mode',mode==='sandbox'?'sandbox':'normal');
   let payload=['GET','HEAD'].includes(req.method)?undefined:await body(req);
   if(payload?.length&&h.get('content-type')?.includes('application/json')){
    if(h.get('x-touchline-encoding')==='gzip'){payload=gunzipSync(payload,{maxOutputLength:30*1024*1024});h.delete('x-touchline-encoding');}
    const value=JSON.parse(payload.toString());
    const saveState=config.slug==='e-champion-manager'&&u.pathname==='/api/careers'?value.state:value.format==='touchline-columns-1'?value.game:value;
    const flag=saveState?.career?.sandbox??saveState?.sandbox;
    if((u.pathname.startsWith('/api/saves')||u.pathname==='/api/careers')&&saveState?.schemaVersion!==undefined&&typeof flag==='boolean'&&flag!==(mode==='sandbox'))return json(res,{error:'선택한 모드와 저장 파일의 모드가 다릅니다. 시작 화면에서 해당 모드를 선택하세요.'},409);
    if(u.pathname==='/api/careers'&&typeof flag==='boolean'&&flag!==(mode==='sandbox'))return json(res,{error:'일반/샌드박스 저장은 분리됩니다.'},409);
    if(config.slug==='sports-empire')value.mode=mode==='sandbox'?'sandbox':'normal';
    if(config.slug==='pit-manager'&&u.pathname==='/api/saves'&&req.method==='POST')value.sandbox=mode==='sandbox';
    if(config.slug==='bluewater-command'&&value.action==='sandbox')value.enabled=mode==='sandbox';
    payload=Buffer.from(JSON.stringify(value));h.delete('content-length');
   }
   const request=new Request(u,{method:req.method,headers:h,body:payload,duplex:'half'});
   const response=await globalThis.__portableContext.run({headers:h,env:variables,mode},async()=>{if(api.bootstrap)await api.bootstrap(mode);return api.dispatch(request);});
   res.writeHead(response.status,Object.fromEntries(response.headers));if(response.body)Readable.fromWeb(response.body).pipe(res);else res.end();return;
  }
  const rel=decodeURIComponent(u.pathname).replace(/^\/+/,''),base=path.join(root,'www'),file=path.resolve(base,rel);
  if (!file.startsWith(base+path.sep)) return json(res,{error:'File not found'},404);
  const plain = fs.statSync(file,{throwIfNoEntry:false});
  const asset = plain?.isFile() ? file : file+'.br';
  const stat = asset === file ? plain : fs.statSync(asset,{throwIfNoEntry:false});
  if (!stat?.isFile()) return json(res,{error:'File not found'},404);
  const headers = {'Content-Type':mime[path.extname(file)]||'application/octet-stream','Cache-Control':'public,max-age=3600'};
  const packed = asset !== file;
  const acceptsBrotli = packed && String(req.headers['accept-encoding'] || '').split(',').some(token => {
   const [name, ...params] = token.trim().toLowerCase().split(';');
   const quality = params.map(x=>x.trim()).find(x=>x.startsWith('q='));
   return name.trim() === 'br' && (!quality || Number(quality.slice(2)) > 0);
  });
  if (packed) headers.Vary='Accept-Encoding';
  if (acceptsBrotli) headers['Content-Encoding']='br';
  if (!packed || acceptsBrotli) headers['Content-Length']=stat.size;
  res.writeHead(200,headers);
  if (req.method === 'HEAD') return res.end();
  const input=fs.createReadStream(asset);
  if (packed && !acceptsBrotli) await pipeline(input,createBrotliDecompress(),res);
  else await pipeline(input,res);
 }catch(error){console.error(error);if(!res.headersSent)json(res,{error:'로컬 처리 실패: '+error.message},error.status||500);else res.end();}
});
function readCourtMod(){
 const file=path.join(saveRoot,'court-mod.json')
 try{if(fs.statSync(file).size<=1000000)return JSON.parse(fs.readFileSync(file,'utf8'))}catch{}
 return null
}
function readPreferences(store){try{return JSON.parse(fs.readFileSync(path.join(store.directory,'preferences.json'),'utf8'));}catch{return {};}}
async function shutdown(){if(closing)return;closing=true;clearInterval(backupTimer);await new Promise(resolve=>server.close(resolve));let failed=false;for(const store of stores.values()){try{await store.snapshot();store.close();}catch(e){failed=true;console.error(e);}}process.exit(failed?1:0);}
// Support coupons (parent-support-portable.mjs): the launcher reads Sports Empire's save read-only and answers with this game's feed.
const supportAsks=new Map();
function launcherParentSupport(mode){return new Promise((resolve,reject)=>{const id=randomBytes(12).toString('hex'),timer=setTimeout(()=>{supportAsks.delete(id);reject(Error('Launcher did not answer'));},15000);supportAsks.set(id,{resolve,reject,timer});process.parentPort.postMessage({type:'lucid-coupons-request',id,game:config.slug,mode});});}
if(process.parentPort)process.parentPort.on('message',event=>{const m=event.data;if(m?.type!=='lucid-coupons'||!supportAsks.has(m.id))return;const ask=supportAsks.get(m.id);supportAsks.delete(m.id);clearTimeout(ask.timer);m.error?ask.reject(Error(m.error)):ask.resolve(m.feed&&typeof m.feed==='object'?m.feed:null);});
if(process.parentPort)process.parentPort.on('message',event=>{if(event.data?.type==='lucid-shutdown')void shutdown();});
process.on('SIGINT',shutdown);process.on('SIGTERM',shutdown);
const backupTimer=setInterval(()=>{for(const s of stores.values())s.snapshot().catch(console.error);},5*60*1000);backupTimer.unref();
server.listen(Number(process.env.PORTABLE_PORT)||0,'127.0.0.1',()=>{
 origin='http://127.0.0.1:'+server.address().port;const url=origin+'/?launch='+launchToken;
 console.log(config.title+' — '+origin);console.log('Saves: '+saveRoot);
 if(process.env.PORTABLE_TEST_TOKEN_FILE)atomicWrite(process.env.PORTABLE_TEST_TOKEN_FILE,JSON.stringify({origin,cookie:`${sessionCookie}=${launchToken}`}));
 if(process.parentPort)process.parentPort.postMessage({type:'lucid-ready',origin,launchURL:url});
 else if(process.env.PORTABLE_NO_BROWSER!=='1')console.log('독립 창 실행: python portable/run-desktop.py');
});
