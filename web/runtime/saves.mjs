// Lucid Games Public: export, check and import of one game's slots for the unified save file.
// Each slot travels in a "lucid-public-slot" envelope (version 1) with a SHA-256 checksum of its payload.
export const SLOT_FORMAT='lucid-public-slot';
// Saves from the previous (private) edition are recognised by hashed format names only, so no name of that edition is
// written here: key = first 20 hex digits of sha256('lucid-migrate/v1/platform/' + kind + '/' + value).
export const PREVIOUS={format:'c53e308807e50981eb80',games:{'0bca84716bffb1253078':'colliding-worlds'}};   // game ids that changed; the rest are the same
export async function sha256hex(text){return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(text))),b=>b.toString(16).padStart(2,'0')).join('');}
// ctx.data(name): the game's migrate/<name>.json, next to its migrate-private.mjs, on every platform
export const migrationData=hook=>async name=>{if(!/^[a-z0-9][a-z0-9._-]{0,80}\.json$/i.test(name))throw Error('Invalid migration data');const r=await fetch(new URL('migrate/'+name,hook));if(!r.ok)throw Error('Missing migration data');return r.json();};
export const migrationKey=async(kind,value)=>typeof value==='string'?(await sha256hex('lucid-migrate/v1/platform/'+kind+'/'+value)).slice(0,20):'';
const careers=new Set(['touchline-manager','court-manager','gridiron-manager','dugout-manager','pit-manager']);
async function digest(value){return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(JSON.stringify(value)))),b=>b.toString(16).padStart(2,'0')).join('');}
async function decompressed(bytes){
 const arr=new Uint8Array(bytes);const blob=new Blob([arr]);
 return arr[0]===31&&arr[1]===139?new Response(blob.stream().pipeThrough(new DecompressionStream('gzip'))).json():new Response(blob).json();
}
// One slot through its checks, in the transfer frame or in a worker (transfer-worker.mjs). A previous-edition slot is
// checked by hash and turned into public payloads by the game's migrate-private.mjs first; every public slot is then
// checked: envelope, checksum (unless this code has just wrapped it), and the game's own rules (validatePortableState).
export async function slotJob({kind,envelope,slug,mode,hook,apply,api}){
 let saves=[envelope],dropped=0;
 if(kind==='convert'){
  const e=envelope,p=e?.payload;
  if(await migrationKey('format',e?.format)!==PREVIOUS.format||e.version!==1||!p||typeof p!=='object'||Array.isArray(p)||p.game!==slug||p.mode!==mode||await digest(p)!==e.checksum)throw Error('Invalid save envelope');
  let migrate;try{migrate=(await import(hook)).migratePrivate;}catch{migrate=null;}
  if(typeof migrate!=='function')throw Error('NO_MIGRATION');
  const out=await migrate({saves:[e]},{origin:'private-v1',game:slug,mode,hash:sha256hex,data:migrationData(hook)});
  if(!Array.isArray(out?.payloads)||out.payloads.length>10)throw Error('Invalid migration result');
  saves=[];
  for(const q of out.payloads){if(!q||typeof q!=='object'||Array.isArray(q))throw Error('Invalid migration result');const payload={...q,game:slug,mode,exportedAt:q.exportedAt||new Date().toISOString()};saves.push({format:SLOT_FORMAT,version:1,checksum:apply?'':await digest(payload),payload});}   // written here at once: no checksum needed
  dropped=Number.isInteger(out.dropped)&&out.dropped>0?out.dropped:0;
 }
 for(const e of saves){
  const p=e?.payload;if(e?.format!==SLOT_FORMAT||e.version!==1||p?.game!==slug||p.mode!==mode||kind!=='convert'&&await digest(p)!==e.checksum||typeof p.state!=='object'||!p.state||Array.isArray(p.state)||typeof p.title!=='string'||p.title.length>500||!Number.isFinite(Date.parse(p.savedAt))||!Number.isFinite(Date.parse(p.exportedAt)))throw Error('Invalid save envelope');
  const state=p.state.format==='touchline-columns-1'?p.state.game:p.state;
  if((state?.career?.sandbox??state?.sandbox??false)!==(mode==='sandbox'))throw Error('Save mode mismatch');
  if((careers.has(slug)||slug==='e-champion-manager')&&(!Number.isInteger(p.slot)||p.slot<1||p.slot>5))throw Error('Invalid save slot');
  if(slug==='e-champion-manager'&&state.slot!==p.slot)throw Error('Save slot mismatch');
  if(careers.has(slug)&&(!p.summary||!!p.summary.sandbox!==(mode==='sandbox')))throw Error('Invalid save summary');
  await api.validatePortableState(p.state);
 }
 return {saves,dropped};
}
// Runs slot jobs: the first in this thread, the others in module workers at the same time (a large career takes
// seconds to check). A worker that cannot load the game falls back to this thread; without `routes` all run here.
async function spread(specs,local,progress){
 const out=new Array(specs.length),total=specs.length;let finished=0;
 const step=specs[0].kind==='convert'?'convert':'check',tick=()=>progress({step,done:++finished,total});
 progress({step,done:0,total});
 const remote=spec=>new Promise((resolve,reject)=>{
  let w;try{w=new Worker(new URL('transfer-worker.mjs',import.meta.url),{type:'module'});}catch{return resolve(local(spec));}
  w.onmessage=e=>{w.terminate();const d=e.data||{};if(d.init)resolve(local(spec));else if(d.error)reject(Error(d.error));else resolve(d.result);};
  w.onerror=e=>{e.preventDefault?.();w.terminate();resolve(local(spec));};
  w.postMessage(spec);
 });
 const lanes=specs[0].routes&&typeof Worker==='function'?Math.max(1,Math.min(specs.length-1,(globalThis.navigator?.hardwareConcurrency||2)-1)):0;
 let next=1;
 const lane=async()=>{while(next<specs.length){const i=next++;out[i]=await remote(specs[i]);tick();}};
 await Promise.all([(async()=>{out[0]=await local(specs[0]);tick();if(!lanes)while(next<specs.length){const i=next++;out[i]=await local(specs[i]);tick();}})(),...Array.from({length:lanes},lane)]);
 return out;
}
export async function transfer(job,{boot,api,d1,bucket,hook,routes,progress=()=>{}}){
 const slug=boot.slug,mode=boot.mode,user='portable-'+mode;
 const fixed={
 'azure-voyage':['saves','user_id',mode==='sandbox'?'azure:sandbox:v1:'+user:user],
 'chronica-divina':['campaigns','user_id',mode==='sandbox'?'chronica:sandbox:v1:'+user:user],
 'sports-empire':['empire_profiles','owner',mode==='sandbox'?'sandbox:'+user:user],
 'bluewater-command':['players','id',user]}[slug];
 const result=[];
 async function append(field){const payload={game:slug,exportedAt:new Date().toISOString(),mode,...field};result.push({format:SLOT_FORMAT,version:1,checksum:await digest(payload),payload});}
 async function read(key){const o=await bucket.get(key);if(!o)throw Error('Missing saved object');return decompressed(await o.arrayBuffer());}
 async function decode(state){if(state.startsWith('career-object-v1:'))return read(state.slice(17));for(const p of ['career-gzip-v1:','empire-gzip-v1:'])if(state.startsWith(p))return decompressed(Uint8Array.from(atob(state.slice(p.length)),c=>c.charCodeAt(0)));return JSON.parse(state);}
 if(job.action==='export'){
  if(careers.has(slug)){
   const {results}=await d1.prepare('SELECT * FROM career_saves WHERE owner_id=? ORDER BY slot').bind(user).all();
   for(const row of results){const state=await read(row.object_key),summary=JSON.parse(row.summary);delete summary.access;if(slug==='dugout-manager'&&row.match_json)state.match=JSON.parse(row.match_json);await append({slot:row.slot,title:summary.title||summary.teamName||boot.title,savedAt:new Date(row.updated_at).toISOString(),summary,state});}
  }else if(slug==='e-champion-manager'){
   const {results}=await d1.prepare('SELECT * FROM careers WHERE user_id=? ORDER BY slot').bind(user).all();
   for(const r of results)await append({slot:r.slot,title:r.name,savedAt:new Date(r.updated_at).toISOString(),state:await decode(r.state)});
  }else{
   const [table,col,key]=fixed;const row=await d1.prepare('SELECT state,updated_at FROM '+table+' WHERE '+col+'=?').bind(key).first();
   if(row)await append({id:mode,title:boot.title,savedAt:new Date(row.updated_at).toISOString(),state:await decode(row.state)});
  }
  return {saves:result};
 }
 // check (and, for a previous-edition file, convert) every slot: the first here, the others at the same time in workers
 if(!['convert','validate','import'].includes(job.action)||!Array.isArray(job.saves)||!job.saves.length||job.saves.length>10)throw Error('Invalid transfer');
 if(job.action==='convert'&&job.origin!=='private-v1')throw Error('Invalid save envelope');
 const kind=job.action==='convert'?'convert':'check';
 const done=await spread(job.saves.map(envelope=>({kind,envelope,slug,mode,hook,routes,apply:!!job.apply})),spec=>slotJob({...spec,api}),progress);
 const saves=done.flatMap(r=>r.saves),dropped=done.reduce((n,r)=>n+r.dropped,0),seen=new Set();
 for(const {payload:p} of saves){if(seen.has(p.slot??mode))throw Error('Invalid save envelope');seen.add(p.slot??mode);}
 if(job.action==='validate')return {ok:true};
 if(job.action==='convert'&&!job.apply)return {saves,dropped};
 progress({step:'apply',done:0,total:1});
 // A game whose state keeps an action guard (saveControl.lastActionRevision: requests below it are refused as stale) must
 // not get a stored revision under that guard, or every action of the imported game is refused; the stored revision is
 // raised to the guard where it would be lower (a state without the guard keeps the plain count).
 const guard=s=>{const n=s?.saveControl?.lastActionRevision;return Number.isSafeInteger(n)&&n>0?n:0;};
 const ops=[];
 for(const {payload:p} of saves){
  const revision=crypto.randomUUID(),value=JSON.stringify(p.state);
  if(careers.has(slug)){
   const key='careers/'+revision+'.json';await bucket.put(key,value);
   ops.push(d1.prepare('INSERT INTO career_saves(owner_id,slot,revision,object_key,summary,created_at,updated_at) VALUES(?,?,?,?,?,?,?) ON CONFLICT(owner_id,slot) DO UPDATE SET revision=excluded.revision,object_key=excluded.object_key,summary=excluded.summary,updated_at=excluded.updated_at').bind(user,p.slot,revision,key,JSON.stringify(p.summary),p.savedAt,p.savedAt));
   if(slug==='dugout-manager')ops.push(d1.prepare('UPDATE career_saves SET match_json=NULL WHERE owner_id=? AND slot=?').bind(user,p.slot));
  }else if(slug==='e-champion-manager'){
   ops.push(d1.prepare('INSERT INTO careers(user_id,slot,name,state,revision,updated_at,mutation) VALUES(?,?,?,?,MAX(1,?),?,?) ON CONFLICT(user_id,slot) DO UPDATE SET name=excluded.name,state=excluded.state,revision=MAX(careers.revision+1,excluded.revision),updated_at=excluded.updated_at,mutation=excluded.mutation').bind(user,p.slot,p.title,value,guard(p.state),p.savedAt,revision));
  }else{const [table,col,key]=fixed;
   ops.push(d1.prepare('INSERT INTO '+table+'('+col+',state,revision,updated_at) VALUES(?,?,MAX(1,?),?) ON CONFLICT('+col+') DO UPDATE SET state=excluded.state,revision=MAX('+table+'.revision+1,excluded.revision),updated_at=excluded.updated_at').bind(key,value,guard(p.state),['bluewater-command','chronica-divina'].includes(slug)?Date.parse(p.savedAt):p.savedAt));}
 }
 if(ops.length)await d1.batch(ops);return {ok:true,count:saves.length,dropped};
}
