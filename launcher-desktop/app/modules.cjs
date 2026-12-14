'use strict';
const fs = require('node:fs');
const fsp = fs.promises;
const path = require('node:path');
const crypto = require('node:crypto');
const {createGunzip} = require('node:zlib');
const {Transform, Readable} = require('node:stream');
const {pipeline} = require('node:stream/promises');
// The public website address and the GitHub repository whose releases hold the game modules.
// package.py writes site.json from ../../site.config.json (or LUCID_PUBLIC_ORIGIN / LUCID_PUBLIC_REPOSITORY).
const SITE = JSON.parse(fs.readFileSync(path.join(__dirname,'site.json'),'utf8'));
const ORIGIN = new URL(SITE.origin).origin;
const CATALOG = ORIGIN + '/launcher/catalog.json';
const RELEASES = /^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(SITE.repository||'') ? 'https://github.com/'+SITE.repository+'/releases/download/' : null;
const MAX_ARCHIVE = 512 * 1024 * 1024;
const MAX_CONTENT = 2 * 1024 * 1024 * 1024;
const games = {
  'azure-voyage':'청해의 항로', 'chronica-divina':'신성 연대기', 'bluewater-command':'대양 함대',
  'touchline-manager':'터치라인 매니저', 'dugout-manager':'더그아웃 매니저', 'court-manager':'코트 매니저','gridiron-manager':'그리드아이언 매니저',
  'pit-manager':'피트 매니저', 'e-champion-manager':'e-챔피언 매니저', 'sports-empire':'스포츠 엠파이어',
  'world-of-realms':'왕국의 세계', 'colliding-worlds':'충돌하는 세계',
};
function safeName(name) {
  if (typeof name !== 'string' || name.length > 1024 || name.includes('\\')) return false;
  return name.split('/').every(p => p.length && p.length<=245 && !p.startsWith('.') && !/[<>:"|?*\x00-\x1f]/.test(p) &&
    !/[. ]$/.test(p) && !/^(?:con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i.test(p));
}
function validateItem(item) {
  if (item?.edition!=='public' || !Object.hasOwn(games,item?.id) || typeof item.version!=='string' || !/^[0-9a-z][0-9a-z_.-]{0,80}$/i.test(item.version) ||
      !['static','portable'].includes(item.kind) || (item.kind==='static')!==['world-of-realms','colliding-worlds'].includes(item.id) ||
      !Number.isSafeInteger(item.bytes) || item.bytes<=0 || item.bytes>MAX_ARCHIVE || !/^[a-f0-9]{64}$/.test(item.sha256) ||
      !safeName(item.entry || 'index.html')) throw Error('Invalid game module metadata');
  const url = new URL(item.url,ORIGIN);
  // Modules are downloaded from the public website or from this project's GitHub release, and checked against the catalog's SHA-256.
  const local = url.origin===ORIGIN, release = !!RELEASES && url.href.startsWith(RELEASES) && url.pathname.endsWith('/'+item.id+'-'+item.version+'.lgm');
  if (url.protocol!=='https:' && !(local && url.hostname==='127.0.0.1') || !(local||release) || url.username || url.password || url.hash || url.search)
    throw Error('Invalid game module address');
  return {...item,url:url.href,entry:item.entry||'index.html'};
}
function compareRelease(a,b) {
  return a.version.localeCompare(b.version,'en',{numeric:true});
}
function writeAtomic(file, data) {
  fs.mkdirSync(path.dirname(file),{recursive:true});
  const tmp=file+'.'+crypto.randomUUID()+'.tmp';
  try {
    const fd=fs.openSync(tmp,'wx',0o600);
    try { fs.writeFileSync(fd,data); fs.fsyncSync(fd); } finally { fs.closeSync(fd); }
    fs.renameSync(tmp,file);
  } finally { fs.rmSync(tmp,{force:true}); }
}
function jsonFile(file, def) {
  try { return JSON.parse(fs.readFileSync(file,'utf8')); }
  catch(e) { if(e.code==='ENOENT')return def;throw e; }
}
async function extract(archive,destination) {
  const input=fs.createReadStream(archive), gzip=createGunzip();
  const stream=input.pipe(gzip);
  input.on('error', e=>gzip.destroy(e));
  const iterator=stream[Symbol.asyncIterator]();
  let chunk=Buffer.alloc(0),offset=0,ended=false;
  async function take(n) {
    while(offset===chunk.length) {
      const result=await iterator.next();
      if(result.done){ended=true;return null;}
      chunk=result.value;offset=0;
    }
    const result=chunk.subarray(offset,offset+n);
    offset+=result.length;return result;
  }
  async function read(n) {
    const out=Buffer.allocUnsafe(n);
    let at=0;
    while(at<n) { const part=await take(n-at);if(!part)throw Error('Truncated module');part.copy(out,at);at+=part.length; }
    return out;
  }
  try {
    let total=0,count=0;
    for (;;) {
      const length=(await read(4)).readUInt32BE();
      if(!length)break;
      if(length>8192 || ++count>50000)throw Error('Invalid module directory');
      const entry=JSON.parse((await read(length)).toString('utf8'));
      if(!safeName(entry.path)||!Number.isSafeInteger(entry.size)||entry.size<0||(total+=entry.size)>MAX_CONTENT)throw Error('Invalid module member');
      const target=path.join(destination,entry.path);
      await fsp.mkdir(path.dirname(target),{recursive:true});
      const fd=await fsp.open(target,'wx',0o600);
      try {
        let left=entry.size;
        while(left) {
          const part=await take(left);
          if(!part)throw Error('Truncated module file');
          let written=0;
          while(written<part.length) written+=(await fd.write(part,written,part.length-written)).bytesWritten;
          left-=part.length;
        }
      } finally {await fd.close();}
    }
    if(!count || await take(1) || !ended)throw Error('Unexpected data in module');
  } finally {input.destroy();stream.destroy();}
}
async function install(item,base,fetchTrusted,progress=()=>{}) {
  item=validateItem(item);
  const root=path.join(base,item.id), final=path.join(root,item.sha256);
  await fsp.mkdir(root,{recursive:true});
  if(!fs.existsSync(final)) {
    const stage=await fsp.mkdtemp(path.join(root,'.stage-')),archive=stage+'.lgm';
    try {
      const response=await fetchTrusted(item.url,{redirect:new URL(item.url).origin===ORIGIN?'error':'follow',cache:'no-store'});
      if(!response.ok)throw Error('Download HTTP '+response.status);
      const digest=crypto.createHash('sha256');let size=0;
      const meter=new Transform({transform(bytes,_enc,done){
        size+=bytes.length;if(size>item.bytes)return done(Error('Unexpected download size'));
        digest.update(bytes);progress(size,item.bytes);done(null,bytes);
      }});
      await pipeline(Readable.fromWeb(response.body),meter,fs.createWriteStream(archive,{flags:'wx',mode:0o600}));
      if(size!==item.bytes || digest.digest('hex')!==item.sha256)throw Error('Game module verification failed');
      await extract(archive,stage);
      if(!fs.statSync(path.join(stage,item.kind==='portable'?'server.mjs':item.entry)).isFile())throw Error('Missing module entry');
      if(item.kind==='portable' && jsonFile(path.join(stage,'config.json'),{}).slug!==item.id)throw Error('Game identifier mismatch');
      await fsp.rename(stage,final);
    } finally { await fsp.rm(archive,{force:true});await fsp.rm(stage,{recursive:true,force:true}); }
  }
  writeAtomic(path.join(root,'installed.json'),JSON.stringify(item));
  // Old versions can be removed only after the new version is durably selected.
  for(const name of await fsp.readdir(root)) if(/^[a-f0-9]{64}$/.test(name)&&name!==item.sha256)await fsp.rm(path.join(root,name),{recursive:true,force:true});
  return item;
}
module.exports={ORIGIN,CATALOG,games,safeName,validateItem,writeAtomic,jsonFile,extract,install,compareRelease};
