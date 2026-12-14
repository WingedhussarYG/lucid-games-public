const realFetch = globalThis.fetch.bind(globalThis);
const boot = globalThis.__PORTABLE__;
const json = (obj, status=200) => Response.json(obj,{status});
const auth = {'X-Lucid-Key':boot.key};
async function host(path, init={}) {
  const headers=new Headers(init.headers); headers.set('X-Lucid-Key',boot.key);
  const response=await realFetch('/__mobile/'+path,{...init,headers});
  if(!response.ok) throw new Error(await response.text());
  return response;
}
const bindValue = value => value instanceof ArrayBuffer || ArrayBuffer.isView(value)
  ? {lucidBytes:Array.from(new Uint8Array(value.buffer||value,value.byteOffset||0,value.byteLength))} : value ?? null;
async function sql(ops, tx=false){
  return (await host('sql',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({ops,tx})})).json();
}
class Statement{
  constructor(sql,args=[]){this.sql=sql;this.args=args.map(bindValue);}
  bind(...args){return new Statement(this.sql,args);}
  async all(){return (await sql([this]))[0];}
  run(){return this.all();}
  async first(column){const row=(await this.all()).results[0];return column ? row?.[column]??null : row??null;}
  async raw(options={}){const res=await this.all();const rows=res.results.map(r=>res.columns.map(c=>r[c]));return options.columnNames?[res.columns,...rows]:rows;}
}
const d1={prepare:q=>new Statement(q),batch:ops=>sql(ops,true),async exec(script){await host('exec',{method:'POST',body:script});return {duration:0,count:1};}};
const objectUrl=key=>'object?key='+encodeURIComponent(key);
async function getObject(key,head=false){
  const res=await realFetch('/__mobile/'+objectUrl(key),{method:head?'HEAD':'GET',headers:auth});
  if(res.status===404)return null;if(!res.ok)throw Error('Object store unavailable');
  const etag=res.headers.get('etag')||'';
  return {key,size:Number(res.headers.get('content-length')),etag:etag.replaceAll('"',''),httpEtag:etag,body:res.body,
    text:()=>res.text(),json:()=>res.json(),arrayBuffer:()=>res.arrayBuffer(),writeHttpMetadata(h){h.set('Content-Type','application/json');}};
}
const bucket={get:getObject,head:key=>getObject(key,true),
  async put(key,value){const bytes=await new Response(value).arrayBuffer();await host(objectUrl(key),{method:'PUT',body:bytes});return{key,size:bytes.byteLength};},
  async delete(keys){for(const key of Array.isArray(keys)?keys:[keys])await host(objectUrl(key),{method:'DELETE'});}
};
// Sports Empire: the owner careers of the other manager games on this device. The app opens their databases read-only
// (/__mobile/peer-sql runs SELECT statements only) and serves their save objects; the exported slots are unified-save data.
const CAREER_GAMES=['touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager','e-champion-manager'];
async function localCareers(){
 const {transfer}=await import('/__mobile/saves.mjs'),games={};
 for(const game of CAREER_GAMES)for(const peerMode of ['player','sandbox']){
  const q='game='+encodeURIComponent(game)+'&mode='+peerMode;
  try{
   if(!(await (await host('peer?'+q)).json()).exists)continue;
   class Peer{constructor(sql,args=[]){this.sql=sql;this.args=args.map(bindValue);}bind(...a){return new Peer(this.sql,a);}
    async all(){return (await host('peer-sql?'+q,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({sql:this.sql,args:this.args})})).json();}
    async first(c){const row=(await this.all()).results[0];return c?row?.[c]??null:row??null;}}
   const peerBucket={async get(key){const r=await realFetch('/__mobile/peer-object?'+q+'&key='+encodeURIComponent(key),{headers:auth});if(r.status===404)return null;if(!r.ok)throw Error('Object store unavailable');const bytes=await r.arrayBuffer();return {arrayBuffer:async()=>bytes,text:()=>new Response(bytes).text(),json:()=>new Response(bytes).json()};}};
   const {saves}=await transfer({action:'export'},{boot:{slug:game,mode:peerMode,title:game},d1:{prepare:sql=>new Peer(sql)},bucket:peerBucket});
   if(saves.length)(games[game]||={saves:[]}).saves.push(...saves);
  }catch(e){console.warn('lgp: careers of '+game+' not read: '+e.message);}
 }
 return games;
}
// Parent-company support coupons for the manager games (support-coupon spec 5.1, env.PARENT_SUPPORT as on the website and the
// desktop launcher): the app reads Sports Empire's save of this mode read-only and hands over only the pending coupons
// issued to this game and mode (lib/support.dart). Never throws: no feed means the game hides the feature.
async function parentSupport(){
 try{const r=await realFetch('/__mobile/support',{headers:auth});if(!r.ok)return null;const feed=await r.json();return feed&&typeof feed==='object'&&!Array.isArray(feed)?feed:null;}
 catch(e){console.warn('lgp: support coupons not read: '+e.message);return null;}
}
const context={headers:new Headers(),mode:boot.mode,env:{...(boot.slug==='sports-empire'?{LOCAL_CAREERS:localCareers}:{}),...(CAREER_GAMES.includes(boot.slug)&&!boot.transfer?{PARENT_SUPPORT:parentSupport}:{}),DB:d1,BUCKET:bucket,DEVELOPER_BOOTSTRAP_EMAIL:'sandbox@portable.local',AZURE_DEVELOPER_EMAIL:'sandbox@portable.local',CHRONICA_DEVELOPER_EMAIL:'sandbox@portable.local',DEVELOPER_EMAILS:'sandbox@portable.local'}};
globalThis.__portableContext={getStore:()=>context};
const api=await import('/__mobile/routes.mjs');
// A save imported before the import kept the stored revision at or above the state's action guard
// (saveControl.lastActionRevision) refuses every action as stale. Raise such a revision to the guard on load; a row at
// or above it is left alone, so this runs once per stuck row and changes nothing afterwards.
try{
  let lifted=0;
  for(const {name} of (await d1.prepare("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").all()).results){
    const q='"'+String(name).replace(/"/g,'""')+'"',cols=(await d1.prepare('PRAGMA table_info('+q+')').all()).results.map(r=>r.name);
    if(!cols.includes('state')||!cols.includes('revision'))continue;
    const rows=(await d1.prepare('SELECT rowid AS id, revision, state FROM '+q+" WHERE typeof(revision)='integer' AND typeof(state)='text' AND instr(state, '\"lastActionRevision\"') > 0").all()).results;
    for(const {id,revision,state} of rows){
      let guard;try{guard=JSON.parse(state)?.saveControl?.lastActionRevision;}catch{continue;}
      if(Number.isSafeInteger(guard)&&guard>revision){await d1.prepare('UPDATE '+q+' SET revision=? WHERE rowid=? AND revision=?').bind(guard,id,revision).run();lifted++;}
    }
  }
  if(lifted)console.info('lgp: raised '+lifted+' saved revision(s) to the game\'s action guard');
}catch(e){console.warn('lgp: revision repair skipped: '+e.message);}
let queue=Promise.resolve(), flush=async()=>{};
globalThis.lucidDesktop={onBeforeClose:fn=>{flush=fn;}};
globalThis.lucidDrain=async()=>{await flush();await queue;};
async function dispatch(req){
  const url=new URL(req.url),h=new Headers(req.headers);
  for(const key of [...h.keys()])if(key.startsWith('x-lucid-player-'))h.delete(key);
  for(const [k,v] of Object.entries({'id':'portable-'+boot.mode,'email':boot.mode==='sandbox'?'sandbox@portable.local':'player@portable.local','full-name':encodeURIComponent('로컬 플레이어'),'full-name-encoding':'percent-encoded-utf-8'}))h.set('x-lucid-player-'+k,v);
  context.headers=h;
  if(url.pathname.startsWith('/api/portable')||url.pathname==='/api/bridge'||url.pathname==='/api/empire'&&boot.slug!=='sports-empire'||url.pathname.startsWith('/api/pvp'))return json({error:'Online feature'},409);
  if(url.pathname==='/api/config')return json({googleClientId:''});
  // user mods (checked by the app, lib/mods.dart): read-only, the same manifest as window.__PORTABLE__.mods
  if(url.pathname==='/api/mods')return req.method==='GET'?json(boot.mods&&typeof boot.mods==='object'?boot.mods:{schema:1,game:boot.slug,mods:[]}):json({error:'GET required'},405);
  if(['azure-voyage','chronica-divina'].includes(boot.slug))url.searchParams.set('mode',boot.mode);
  if(boot.slug==='sports-empire')url.searchParams.set('mode',boot.mode==='sandbox'?'sandbox':'normal');
  let body;
  if(!['GET','HEAD'].includes(req.method)){
    body=await req.arrayBuffer();
    if(h.get('x-touchline-encoding')==='gzip'){
      body=await new Response(new Blob([body]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer();h.delete('x-touchline-encoding');
    }
    if(body.byteLength&&h.get('content-type')?.includes('application/json')){
      const value=JSON.parse(new TextDecoder().decode(body)),career=boot.slug==='e-champion-manager'&&url.pathname==='/api/careers'?value.state:value.format==='touchline-columns-1'?value.game:value;
      const flag=career?.career?.sandbox??career?.sandbox;
      if((url.pathname.startsWith('/api/saves')||url.pathname==='/api/careers')&&typeof flag==='boolean'&&flag!==(boot.mode==='sandbox'))return json({error:'Save mode mismatch'},409);
      if(boot.slug==='sports-empire')value.mode=boot.mode==='sandbox'?'sandbox':'normal';
      if(boot.slug==='pit-manager'&&url.pathname==='/api/saves'&&req.method==='POST')value.sandbox=boot.mode==='sandbox';
      if(boot.slug==='bluewater-command'&&value.action==='sandbox')value.enabled=boot.mode==='sandbox';
      body=JSON.stringify(value);h.delete('content-length');
    }
  }
  if(api.bootstrap)await api.bootstrap(boot.mode);
  // Same-origin Origin header for the game routes' CSRF guard (a page cannot set it on a Request it builds).
  h.set('origin',location.origin);
  const out=new Request(url,{method:req.method,headers:h,body});
  Object.defineProperty(out,'headers',{value:h});
  return api.dispatch(out);
}
globalThis.fetch=(input,init)=>{
  const req=new Request(input instanceof Request?input:new URL(input,location.href),init),u=new URL(req.url);
  if(u.origin!==location.origin)return Promise.reject(new Error('Offline game boundary'));
  if(u.pathname==='/__portable/preferences')return realFetch(req);
  if(!u.pathname.startsWith('/api/')&&!(boot.slug==='azure-voyage'&&u.pathname.startsWith('/data/')))return realFetch(req);
  const job=queue.then(()=>dispatch(req));queue=job.catch(()=>{});return job;
};
if(boot.transfer){
 try{
  const {transfer}=await import('/__mobile/saves.mjs');
  const job=await (await host('transfer')).json(),result=await transfer(job,{boot,api,d1,bucket,hook:new URL('/__mobile/migrate-private.mjs',location.href).href});
  await host('result',{method:'POST',body:JSON.stringify(result)});
 }catch(e){await host('result',{method:'POST',body:JSON.stringify({error:String(e)})});}
}else{await import('/_portable/game.js');}
