// Lucid Games Public: export, check and import of one game's slots for the unified save file.
// Each slot travels in a "lucid-public-slot" envelope (version 1) with a SHA-256 checksum of its payload.
export const SLOT_FORMAT='lucid-public-slot';
const careers=new Set(['touchline-manager','gridiron-manager','dugout-manager','pit-manager']);
async function digest(value){return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(JSON.stringify(value)))),b=>b.toString(16).padStart(2,'0')).join('');}
async function decompressed(bytes){
 const arr=new Uint8Array(bytes);const blob=new Blob([arr]);
 return arr[0]===31&&arr[1]===139?new Response(blob.stream().pipeThrough(new DecompressionStream('gzip'))).json():new Response(blob).json();
}
export async function transfer(job,{boot,api,d1,bucket}){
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
 const ops=[],seen=new Set();
 for(const e of job.saves){
  const p=e?.payload;if(e.format!==SLOT_FORMAT||e.version!==1||p?.game!==slug||p.mode!==mode||await digest(p)!==e.checksum||typeof p.state!=='object'||!p.state||Array.isArray(p.state)||typeof p.title!=='string'||p.title.length>500||!Number.isFinite(Date.parse(p.savedAt))||!Number.isFinite(Date.parse(p.exportedAt))||seen.has(p.slot??mode))throw Error('Invalid save envelope');
  const state=p.state.format==='touchline-columns-1'?p.state.game:p.state;
  if((state?.career?.sandbox??state?.sandbox??false)!==(mode==='sandbox'))throw Error('Save mode mismatch');
  if((careers.has(slug)||slug==='e-champion-manager')&&(!Number.isInteger(p.slot)||p.slot<1||p.slot>5))throw Error('Invalid save slot');
  if(slug==='e-champion-manager'&&state.slot!==p.slot)throw Error('Save slot mismatch');
  if(careers.has(slug)&&(!p.summary||!!p.summary.sandbox!==(mode==='sandbox')))throw Error('Invalid save summary');
  await api.validatePortableState(p.state);seen.add(p.slot??mode);
 }
 if(job.action==='validate')return {ok:true};
 if(job.action!=='import')throw Error('Invalid transfer');
 for(const {payload:p} of job.saves){
  const revision=crypto.randomUUID(),value=JSON.stringify(p.state);
  if(careers.has(slug)){
   const key='careers/'+revision+'.json';await bucket.put(key,value);
   ops.push(d1.prepare('INSERT INTO career_saves(owner_id,slot,revision,object_key,summary,created_at,updated_at) VALUES(?,?,?,?,?,?,?) ON CONFLICT(owner_id,slot) DO UPDATE SET revision=excluded.revision,object_key=excluded.object_key,summary=excluded.summary,updated_at=excluded.updated_at').bind(user,p.slot,revision,key,JSON.stringify(p.summary),p.savedAt,p.savedAt));
   if(slug==='dugout-manager')ops.push(d1.prepare('UPDATE career_saves SET match_json=NULL WHERE owner_id=? AND slot=?').bind(user,p.slot));
  }else if(slug==='e-champion-manager'){
   ops.push(d1.prepare('INSERT INTO careers(user_id,slot,name,state,revision,updated_at,mutation) VALUES(?,?,?,?,1,?,?) ON CONFLICT(user_id,slot) DO UPDATE SET name=excluded.name,state=excluded.state,revision=careers.revision+1,updated_at=excluded.updated_at,mutation=excluded.mutation').bind(user,p.slot,p.title,value,p.savedAt,revision));
  }else{const [table,col,key]=fixed;
   ops.push(d1.prepare('INSERT INTO '+table+'('+col+',state,revision,updated_at) VALUES(?,?,1,?) ON CONFLICT('+col+') DO UPDATE SET state=excluded.state,revision='+table+'.revision+1,updated_at=excluded.updated_at').bind(key,value,['bluewater-command','chronica-divina'].includes(slug)?Date.parse(p.savedAt):p.savedAt));}
 }
 if(ops.length)await d1.batch(ops);return {ok:true};
}
