'use strict';
const fs=require('node:fs');
const path=require('node:path');
const {pathToFileURL}=require('node:url');
const {DatabaseSync}=require('node:sqlite');
const {AsyncLocalStorage}=require('node:async_hooks');
const {createHash,randomUUID}=require('node:crypto');
const {gunzipSync}=require('node:zlib');
const {games,safeName,writeAtomic,jsonFile}=require('./modules.cjs');
const RTS=new Set(['world-of-realms','colliding-worlds']);
// The unified file and its slot envelopes use the public edition's own format names.
// The envelope is renamed at this boundary only, to whichever name the module's save-import.mjs checks.
const FILE_FORMAT='lucid-public-save',SLOT_FORMAT='lucid-public-slot';
const CAREER=new Set(['touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager']);
const CAREER_GAMES=[...CAREER,'e-champion-manager'];
const LIMIT=512*1024*1024;
// Unified files from the previous (private) edition are recognised by hash only; each game's migrate-private.mjs
// converts its own slots to public payloads (portable) or public files (RTS).
const PREVIOUS={format:'c53e308807e50981eb80',games:{'0bca84716bffb1253078':'colliding-worlds'}};
const DATA_NAME=/^[a-z0-9][a-z0-9._-]{0,80}\.json$/i;
const sha256hex=text=>createHash('sha256').update(text).digest('hex');
const migrationKey=(kind,value)=>typeof value==='string'?sha256hex('lucid-migrate/v1/platform/'+kind+'/'+value).slice(0,20):'';
const checksum=value=>createHash('sha256').update(JSON.stringify(value)).digest('hex');
const keyOf=env=>env.payload.mode+'/'+(env.payload.slot??'');
function reader(dir,key) {
  return fs.readFileSync(path.join(dir,'objects',createHash('sha256').update(key).digest('hex')));
}
function decode(text,dir) {
  const prefixes=['career-gzip-v1:','empire-gzip-v1:'];
  for(const prefix of prefixes) if(text.startsWith(prefix))return JSON.parse(gunzipSync(Buffer.from(text.slice(prefix.length),'base64'),{maxOutputLength:48*1024*1024}));
  const prefix='career-object-v1:';
  if(text.startsWith(prefix))return JSON.parse(gunzipSync(reader(dir,text.slice(prefix.length)),{maxOutputLength:48*1024*1024}));
  return JSON.parse(text);
}
// The installed module's converter and the context it runs with (ctx.data reads the module's migrate/<name>.json).
async function migrationHook(root,id) {
  const hook=root&&path.join(root,'migrate-private.mjs');
  if(!hook||!fs.existsSync(hook))throw Error(root?'NO_MIGRATION':'NOT_INSTALLED');
  const {migratePrivate}=await import(pathToFileURL(hook).href);
  if(typeof migratePrivate!=='function')throw Error('NO_MIGRATION');
  const data=async name=>{if(typeof name!=='string'||!DATA_NAME.test(name))throw Error('Invalid migration data');return JSON.parse(fs.readFileSync(path.join(root,'migrate',name),'utf8'));};
  return {migratePrivate,ctx:{origin:'private-v1',game:id,hash:async text=>sha256hex(text),data}};
}
function rtsName(name) {return safeName(name)&&!name.includes('/')&&name.length<=220;}
function readGame(slug,root) {
  if(RTS.has(slug)) {
    const files={},dir=path.join(root,'rts');
    if(fs.existsSync(dir))for(const name of fs.readdirSync(dir))if(rtsName(name))files[name]=fs.readFileSync(path.join(dir,name)).toString('base64');
    return {files};
  }
  const saves=[];
  for(const mode of ['player','sandbox']) {
    const user='portable-'+mode,dir=path.join(root,mode),file=path.join(dir,'saves.sqlite');
    if(!fs.existsSync(file))continue;
    const db=new DatabaseSync(file,{readOnly:true});
    function append(data) {
      const payload={game:slug,exportedAt:new Date().toISOString(),mode,...data};
      saves.push({format:SLOT_FORMAT,version:1,checksum:checksum(payload),payload});
    }
    try {
      if(CAREER.has(slug)) {
        for(const row of db.prepare('SELECT * FROM career_saves WHERE owner_id=? ORDER BY slot').all(user)){
          const summary=JSON.parse(row.summary);delete summary.access;
          const bytes=reader(dir,row.object_key);
          const raw=bytes.slice(0,2).equals(Buffer.from([31,139]))?gunzipSync(bytes,{maxOutputLength:48*1024*1024}):bytes;
          const state=JSON.parse(raw);
          if(slug==='dugout-manager' && row.match_json) {
            // Match actions may be journaled separately from the full season snapshot.
            state.match=JSON.parse(row.match_json);
          }
          append({slot:row.slot,title:summary.title||summary.teamName||games[slug],savedAt:new Date(row.updated_at).toISOString(),summary,state});
        }
      }else if(slug==='e-champion-manager') {
        for(const row of db.prepare('SELECT * FROM careers WHERE user_id=? ORDER BY slot').all(user)){
          append({slot:row.slot,title:row.name,savedAt:new Date(row.updated_at).toISOString(),state:decode(row.state,dir)});
        }
      }else{
        const [table,col,key]={
          'azure-voyage':['saves','user_id',mode==='sandbox'?'azure:sandbox:v1:'+user:user],
          'chronica-divina':['campaigns','user_id',mode==='sandbox'?'chronica:sandbox:v1:'+user:user],
          'bluewater-command':['players','id',user],
          'sports-empire':['empire_profiles','owner',mode==='sandbox'?'sandbox:'+user:user],
        }[slug];
        const row=db.prepare('SELECT state,updated_at FROM '+table+' WHERE '+col+'=?').get(key);
        if(row)append({id:mode,title:games[slug],savedAt:new Date(row.updated_at).toISOString(),state:decode(row.state,dir)});
      }
    }finally{db.close();}
  }
  return {saves};
}
// Parent-company support coupons (scratch/shared-sports/support-coupon-spec.md 5.1): a manager game is handed, read-only,
// the pending coupons Sports Empire issued to that game and mode, with the issuer summary. Nothing else leaves the save.
const EDITION='public',COUPON_PREFIX='sc-pub-';
function supportFeed(state,game,mode) {
  const list=Array.isArray(state?.coupons?.list)?state.coupons.list:[];
  const coupons=list.filter(c=>c&&typeof c==='object'&&c.status==='pending'&&c.edition===EDITION&&c.game===game&&c.mode===mode&&typeof c.id==='string'&&c.id.startsWith(COUPON_PREFIX)&&c.id.length<=120).slice(0,200).map(({se,...c})=>c);
  return {format:'lucid-support-coupons',version:1,edition:EDITION,issuer:{runId:String(state?.runId||'legacy').slice(0,80),company:String(state?.name||'').slice(0,120),week:Number.isSafeInteger(state?.week)?state.week:0},coupons};
}
function checkRecord(id,record) {
  if(RTS.has(id)) {
    if(!record?.files || typeof record.files!=='object' || Array.isArray(record.files) || Object.keys(record.files).length>5000)throw Error('Invalid RTS snapshot');
    for(const [name,bytes] of Object.entries(record.files)){
      if(!rtsName(name)||typeof bytes!=='string'||bytes.length>96*1024*1024||bytes.length%4 || Buffer.from(bytes,'base64').toString('base64')!==bytes)throw Error('Invalid RTS file');
    }
  }else{
    if(!Array.isArray(record?.saves)||record.saves.length>10)throw Error('Invalid game archive');
    const keys=new Set();
    for(const env of record.saves) {
      const p=env?.payload;
      if(env?.format!==SLOT_FORMAT||env.version!==1||p?.game!==id||!['player','sandbox'].includes(p.mode)||!p.state||typeof p.state!=='object'||
         env.checksum!==checksum(p)||keys.has(keyOf(env))||!Number.isFinite(Date.parse(p.savedAt))||!Number.isFinite(Date.parse(p.exportedAt)))throw Error('Invalid saved game integrity');
      if((CAREER.has(id)||id==='e-champion-manager')&&(!Number.isInteger(p.slot)||p.slot<1||p.slot>5))throw Error('Invalid save slot');
      keys.add(keyOf(env));
    }
  }
}
function unify(id,one,two) {
  if(!two)return one;
  if(RTS.has(id))return {files:{...one.files,...two.files}};
  return {saves:[...new Map([...one.saves,...two.saves].map(e=>[keyOf(e),e])).values()]};
}
class Archive {
  constructor(base,legacy,modules,mods=null) {this.base=base;this.legacy=legacy;this.modules=modules;this.mods=mods;this.pointer=path.join(base,'save-selection.json');}
  selection(){return jsonFile(this.pointer,{});}
  root(id,meta=this.selection()){return meta[id]?.generation ? path.join(this.base,'profiles',id,meta[id].generation) : path.join(this.legacy,id);}
  pending(id,meta){const token=meta[id]?.pending;return token?jsonFile(path.join(this.base,'imports',token,id+'.json')):null;}
  export(file) {
    const meta=this.selection(),entries={};
    for(const id of Object.keys(games)) {
      const entry=unify(id,readGame(id,this.root(id,meta)),this.pending(id,meta));
      if(RTS.has(id)?Object.keys(entry.files).length:entry.saves.length)entries[id]=entry;
    }
    const recovered=meta.recovered ? jsonFile(path.join(this.base,'imports',meta.recovered,'recovered.json'),[]) : [];
    // The mods switched on in this launcher, per game (id, version, name). Each career also records the mods it was
    // played with in its own state (lucidMods); importing never installs or enables a mod.
    let mods={};try{mods=this.mods?.()||{};}catch(e){console.warn('mods: '+e.message);}
    const text=JSON.stringify({format:FILE_FORMAT,edition:'public',version:1,games:entries,...(recovered.length?{recovered}:{}),...(Object.keys(mods).length?{mods}:{})});
    if(Buffer.byteLength(text)>LIMIT)throw Error('Archive is too large');
    writeAtomic(file,text);
    return Object.keys(entries).length;
  }
  // Sports Empire links the owner careers of these games: their saves as unified-save data, read-only
  // (readGame opens each database read-only; a pending import not yet applied counts as the game's saves).
  careers() {
    const meta=this.selection(),out={};
    for(const id of CAREER_GAMES){try{const entry=unify(id,readGame(id,this.root(id,meta)),this.pending(id,meta));if(entry.saves.length)out[id]=entry;}catch(e){console.warn('careers: '+id+': '+e.message);}}
    return out;
  }
  // The coupon feed for one manager game and mode (null: no Sports Empire save for that mode). A pending import of
  // Sports Empire not yet applied counts as its save, as for careers().
  parentSupport(game,mode) {
    if(!CAREER_GAMES.includes(game)||!['player','sandbox'].includes(mode))throw Error('Invalid request');
    const meta=this.selection(),entry=unify('sports-empire',readGame('sports-empire',this.root('sports-empire',meta)),this.pending('sports-empire',meta));
    const slot=entry.saves.find(e=>e?.payload?.mode===mode);
    return slot?.payload?.state&&typeof slot.payload.state==='object'?supportFeed(slot.payload.state,game,mode):null;
  }
  async stage(id,record,meta) {
    const moduleRoot=this.modules(id);
    if(!moduleRoot&&!RTS.has(id))return null;
    const generation=randomUUID(),root=path.join(this.base,'profiles',id,generation),previous=this.root(id,meta);
    fs.mkdirSync(root,{recursive:true});
    try {
      if(fs.existsSync(previous))fs.cpSync(previous,root,{recursive:true,filter:src=>!['backups','desktop-startup.log','desktop-launcher.log'].includes(path.basename(src))});
      if(RTS.has(id)) {
        for(const [name,base64] of Object.entries(record.files))writeAtomic(path.join(root,'rts',name),Buffer.from(base64,'base64'));
      }else{
        globalThis.__portableContext??=new AsyncLocalStorage();
        const load=name=>import(pathToFileURL(path.join(moduleRoot,name)).href);
        const [{inspectSave,importSave},{openStorage},routes]=await Promise.all([load('save-import.mjs'),load('storage.mjs'),load('routes.mjs')]);
        const config=jsonFile(path.join(moduleRoot,'config.json'));
        const checker=fs.readFileSync(path.join(moduleRoot,'save-import.mjs'),'utf8');
        const moduleSlot=SLOT_FORMAT;
        for(const mode of ['player','sandbox']) {
          const matching=record.saves.filter(s=>s.payload.mode===mode);
          if(!matching.length)continue;
          const store=openStorage(path.join(root,mode),path.join(moduleRoot,'migrations'));
          try {
            for(const env of matching) {
              const payload=await inspectSave(Buffer.from(JSON.stringify({...env,format:moduleSlot})),config,routes.validatePortableState);
              // The complete preceding generation remains available until the archive is committed.
              await importSave(payload,{...store,snapshot:async()=>{}});
            }
          }finally{store.close();}
        }
      }
      return generation;
    }catch(e){fs.rmSync(root,{recursive:true,force:true});throw e;}
  }
  async convert(data) {
    const result={},failed=[];let dropped=0;
    for(const [raw,entry] of Object.entries(data.games)) {
      const id=PREVIOUS.games[migrationKey('game',raw)]||raw;
      if(!Object.hasOwn(games,id)||!entry||typeof entry!=='object')continue;
      try {
        const {migratePrivate,ctx}=await migrationHook(this.modules(id),id);
        const count=out=>Number.isInteger(out?.dropped)&&out.dropped>0?out.dropped:0;
        if(RTS.has(id)) {
          const out=await migratePrivate({files:entry.files},ctx);
          result[id]={files:out?.files};checkRecord(id,result[id]);dropped+=count(out);
        }else{
          if(!Array.isArray(entry.saves)||!entry.saves.length||entry.saves.length>10)throw Error('Invalid save envelope');
          const saves=[];
          for(const mode of ['player','sandbox']) {
            const list=entry.saves.filter(e=>e?.payload?.mode===mode);
            if(!list.length)continue;
            for(const e of list){const p=e.payload;if(migrationKey('format',e.format)!==PREVIOUS.format||e.version!==1||typeof p!=='object'||Array.isArray(p)||p.game!==raw||checksum(p)!==e.checksum)throw Error('Invalid save envelope');}
            const out=await migratePrivate({saves:list.map(e=>({...e,payload:{...e.payload,game:id}}))},{...ctx,mode});
            if(!Array.isArray(out?.payloads)||out.payloads.length>10)throw Error('Invalid migration result');
            for(const q of out.payloads){
              if(!q||typeof q!=='object'||Array.isArray(q))throw Error('Invalid migration result');
              const payload={...q,game:id,mode,exportedAt:q.exportedAt||new Date().toISOString()};
              saves.push({format:SLOT_FORMAT,version:1,checksum:checksum(payload),payload});
            }
            dropped+=count(out);
          }
          result[id]={saves};checkRecord(id,result[id]);
        }
      }catch(e){delete result[id];failed.push({game:id,error:e.message});}
    }
    return {games:result,failed,dropped};
  }
  async restore(file,selectArchive) {
    if(fs.statSync(file).size>LIMIT)throw Error('Archive is too large');
    let data=jsonFile(file),previous=null;
    if(data?.edition!=='public'&&migrationKey('format',data?.format)===PREVIOUS.format&&data.version===1&&data.games&&typeof data.games==='object'&&!Array.isArray(data.games)) {
      previous=await this.convert(data);
      if(!Object.keys(previous.games).length)return {converted:0,dropped:previous.dropped,failed:previous.failed};
      data={format:FILE_FORMAT,edition:'public',version:1,games:previous.games};
    }
    if(data?.edition!=='public'||data?.format!==FILE_FORMAT||data.version!==1||!data.games||typeof data.games!=='object'||Array.isArray(data.games))throw Error('Invalid unified save format');
    const options=data.recovered??[];
    if(!Array.isArray(options)||options.length>256)throw Error('Invalid recovery list');
    for(const row of options){
      if(!Object.hasOwn(games,row?.game)||typeof row.profile!=='string'||row.profile.length>160)throw Error('Invalid recovered profile');
      checkRecord(row.game,row.data);
    }
    for(const [id,record] of Object.entries(data.games)){
      if(!Object.hasOwn(games,id))throw Error('Unknown game');
      checkRecord(id,record);
    }
    const choice=options.length&&selectArchive?await selectArchive(options):-1;
    if(choice===null)return null;
    if(choice!==-1&&(!Number.isInteger(choice)||choice<0||choice>=options.length))throw Error('Invalid archive selection');
    const selected=choice===-1?data.games:{[options[choice].game]:options[choice].data};
    const ids=Object.keys(selected);
    const before=this.selection(),next={...before},token=randomUUID(),staged=[];
    try {
      if(options.length){
        const previous=before.recovered?jsonFile(path.join(this.base,'imports',before.recovered,'recovered.json'),[]):[];
        const unique=new Map(previous.map(row=>[checksum(row),row]));
        for(const row of options)unique.set(checksum(row),row);
        writeAtomic(path.join(this.base,'imports',token,'recovered.json'),JSON.stringify([...unique.values()]));
        next.recovered=token;
      }
      for(const id of ids) {
        const old=this.pending(id,before);
        const entry=old?unify(id,old,selected[id]):selected[id];
        const gen=await this.stage(id,entry,before);
        if(gen){staged.push(path.join(this.base,'profiles',id,gen));next[id]={generation:gen};}
        else{writeAtomic(path.join(this.base,'imports',token,id+'.json'),JSON.stringify(entry));next[id]={...before[id],pending:token};}
      }
      writeAtomic(this.pointer,JSON.stringify(next));return previous?{converted:ids.length,dropped:previous.dropped,failed:previous.failed}:ids.length;
    }catch(e){for(const dir of staged)fs.rmSync(dir,{recursive:true,force:true});fs.rmSync(path.join(this.base,'imports',token),{recursive:true,force:true});throw e;}
  }
  async activate(id) {
    const meta=this.selection(),pending=this.pending(id,meta);
    if(pending) {
      const generation=await this.stage(id,pending,meta);
      if(!generation)throw Error('Download this game before playing');
      meta[id]={generation};writeAtomic(this.pointer,JSON.stringify(meta));
    }
    return this.root(id,meta);
  }
}
module.exports={Archive,RTS,rtsName,readGame,checkRecord,migrationHook,supportFeed};
