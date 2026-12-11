'use strict';
// User mods: data and images only, never code. Format: docs/MODDING.md (mod.json, "lucid-mod" schema 1).
// A mod is checked when it is imported, every time the list is shown and again before each launch,
// because the mods folder can be edited by hand. The enabled mods reach the game as a manifest that the
// module's server.mjs serves (window.__PORTABLE__.mods, /api/mods) with the images under /__lucid_mods/.
const fs=require('node:fs');
const path=require('node:path');
const zlib=require('node:zlib');
const crypto=require('node:crypto');
const {games,writeAtomic,jsonFile}=require('./modules.cjs');
const LIMITS={archive:50*1024*1024,entries:2000,file:8*1024*1024,image:4*1024*1024,text:256*1024,total:128*1024*1024,ratio:200,pixels:4096,json:8*1024*1024,mods:64};
const MOD_ID=/^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$/;
const VERSION=/^\d{1,6}\.\d{1,6}\.\d{1,6}(?:[-+][0-9A-Za-z.-]{1,20})?$/;
const RELEASE=/^[0-9A-Za-z][0-9A-Za-z._-]{0,40}$/;
const SEGMENT=/^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$/;
const LOCALES=new Set(['ko-KR','en-GB','en-US','es-ES','ja-JP','zh-CN','de-DE','fr-FR','ko','en','es','ja','zh','de','fr']);
const PERMISSIONS=['names','images','text','add','rts-factions','rts-units','rts-buildings','rts-abilities'];
const IMAGE={png:'image/png',webp:'image/webp',jpg:'image/jpeg',jpeg:'image/jpeg'};
const DOCS=new Set(['readme.txt','readme.md','license.txt','license.md','credits.txt']);
const CODE=/\.(?:m?js|cjs|jsx|tsx?|wasm|html?|xhtml|svgz?|xml|xsl|css|exe|dll|so|dylib|node|sh|bash|bat|cmd|com|ps1|vbs|jar|class|py|pyc|rb|pl|php|lua|apk|ipa|app|msi|lgm|zip|gz|tgz|7z|rar|asar)$/i;
const RESERVED=/^(?:con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i;
class ModError extends Error{constructor(code,detail=''){super(code+(detail?': '+detail:''));this.code=code;this.detail=detail;}}
const fail=(code,detail)=>{throw new ModError(code,detail);};
const plain=v=>!!v&&typeof v==='object'&&!Array.isArray(v)&&Object.getPrototypeOf(v)===Object.prototype;
const str=(v,max)=>typeof v==='string'&&v.length>0&&v.length<=max&&v.trim()===v&&!/[\u0000-\u001f\u007f<>]/.test(v);
const safeKey=k=>typeof k==='string'&&k.length>0&&k.length<=160&&!['__proto__','constructor','prototype'].includes(k)&&!/[\u0000-\u001f]/.test(k);
let crcTable;
function crc32(buf){
 if(!crcTable){crcTable=new Int32Array(256);for(let n=0;n<256;n++){let c=n;for(let k=0;k<8;k++)c=c&1?0xedb88320^(c>>>1):c>>>1;crcTable[n]=c;}}
 let c=-1;for(let i=0;i<buf.length;i++)c=crcTable[(c^buf[i])&0xff]^(c>>>8);return (c^-1)>>>0;
}
// --- archive -----------------------------------------------------------------------------------
function checkPath(name){
 if(typeof name!=='string'||!name.length||name.length>200)fail('BAD_PATH',String(name).slice(0,80));
 const parts=name.split('/');
 if(parts.length>8||!parts.every(p=>SEGMENT.test(p)&&!RESERVED.test(p)&&!/[. ]$/.test(p)))fail('BAD_PATH',name);
 return name;
}
/** Read a .zip (stored or deflated members only) into {path: Buffer}. Encrypted, zip64, split or linked members are refused. */
function readZip(buf){
 if(!Buffer.isBuffer(buf)||buf.length<22)fail('NOT_ZIP');
 if(buf.length>LIMITS.archive)fail('TOO_LARGE','archive');
 let eocd=-1;
 for(let i=buf.length-22;i>=Math.max(0,buf.length-22-65535);i--)if(buf.readUInt32LE(i)===0x06054b50){eocd=i;break;}
 if(eocd<0)fail('NOT_ZIP');
 if(eocd>=20&&buf.readUInt32LE(eocd-20)===0x07064b50)fail('UNSUPPORTED_ZIP','zip64');
 const disk=buf.readUInt16LE(eocd+4),cdDisk=buf.readUInt16LE(eocd+6),onDisk=buf.readUInt16LE(eocd+8),count=buf.readUInt16LE(eocd+10);
 const cdSize=buf.readUInt32LE(eocd+12),cdOffset=buf.readUInt32LE(eocd+16),comment=buf.readUInt16LE(eocd+20);
 if(disk||cdDisk||onDisk!==count)fail('UNSUPPORTED_ZIP','split');
 if(count===0xffff||cdSize===0xffffffff||cdOffset===0xffffffff)fail('UNSUPPORTED_ZIP','zip64');
 if(eocd+22+comment!==buf.length)fail('NOT_ZIP','trailing data');
 if(count>LIMITS.entries)fail('TOO_MANY_FILES',String(count));
 if(cdOffset+cdSize!==eocd)fail('NOT_ZIP','directory');
 const files=new Map(),lower=new Set(),ranges=[];let at=cdOffset,total=0;
 for(let n=0;n<count;n++){
  if(at+46>eocd||buf.readUInt32LE(at)!==0x02014b50)fail('NOT_ZIP','entry');
  const made=buf.readUInt16LE(at+4)>>8,flags=buf.readUInt16LE(at+8),method=buf.readUInt16LE(at+10),crc=buf.readUInt32LE(at+16);
  const csize=buf.readUInt32LE(at+20),usize=buf.readUInt32LE(at+24),nlen=buf.readUInt16LE(at+28),elen=buf.readUInt16LE(at+30),clen=buf.readUInt16LE(at+32);
  const startDisk=buf.readUInt16LE(at+34),attrs=buf.readUInt32LE(at+38),offset=buf.readUInt32LE(at+42);
  if(at+46+nlen+elen+clen>eocd)fail('NOT_ZIP','entry');
  const raw=buf.subarray(at+46,at+46+nlen);at+=46+nlen+elen+clen;
  if(flags&0x41)fail('UNSUPPORTED_ZIP','encrypted');
  if(startDisk)fail('UNSUPPORTED_ZIP','split');
  if(csize===0xffffffff||usize===0xffffffff||offset===0xffffffff)fail('UNSUPPORTED_ZIP','zip64');
  let name;try{name=new TextDecoder('utf-8',{fatal:true}).decode(raw);}catch{fail('BAD_PATH','encoding');}
  if(name.includes('\\')||name.startsWith('/')||/^[A-Za-z]:/.test(name)||name.split('/').some(p=>p==='..'||p==='.'))fail('BAD_PATH',name);
  const mode=made===3?attrs>>>16:0;
  if((mode&0o170000)===0o120000)fail('LINK_NOT_ALLOWED',name);
  if(name.endsWith('/')){if(usize||csize)fail('BAD_PATH',name);checkPath(name.slice(0,-1));continue;}
  if(mode&&(mode&0o170000)!==0o100000)fail('BAD_PATH',name);
  if(/(^|\/)(__MACOSX|\.DS_Store|Thumbs\.db|desktop\.ini)(\/|$)/i.test(name))continue;
  checkPath(name);
  if(lower.has(name.toLowerCase()))fail('DUPLICATE_FILE',name);lower.add(name.toLowerCase());
  if(method!==0&&method!==8)fail('UNSUPPORTED_ZIP','method '+method);
  if(usize>LIMITS.file)fail('TOO_LARGE',name);
  if((total+=usize)>LIMITS.total)fail('TOO_LARGE','total');
  if(usize>1024*1024&&usize/Math.max(1,csize)>LIMITS.ratio)fail('TOO_LARGE','compression ratio: '+name);
  if(method===0&&csize!==usize)fail('NOT_ZIP',name);
  if(offset+30>cdOffset||buf.readUInt32LE(offset)!==0x04034b50)fail('NOT_ZIP','local header');
  const lnlen=buf.readUInt16LE(offset+26),lelen=buf.readUInt16LE(offset+28),lflags=buf.readUInt16LE(offset+6);
  if(lflags&0x41)fail('UNSUPPORTED_ZIP','encrypted');
  if(!buf.subarray(offset+30,offset+30+lnlen).equals(raw))fail('NOT_ZIP','name mismatch');
  const start=offset+30+lnlen+lelen,end=start+csize;
  if(end>cdOffset)fail('NOT_ZIP','bounds');
  for(const [a,b] of ranges)if(offset<b&&end>a)fail('NOT_ZIP','overlap');
  ranges.push([offset,end]);
  let data=buf.subarray(start,end);
  if(method===8){try{data=zlib.inflateRawSync(data,{maxOutputLength:Math.max(1,usize)});}catch{fail('TOO_LARGE','inflate: '+name);}}
  if(data.length!==usize||crc32(data)!==crc)fail('NOT_ZIP','checksum: '+name);
  files.set(name,Buffer.from(data));
 }
 return files;
}
// A zip of the mod folder itself ("my-mod/mod.json") is accepted as well as one of its contents.
function unwrap(files){
 if(files.has('mod.json'))return files;
 const tops=new Set([...files.keys()].map(n=>n.split('/')[0]));
 if(tops.size!==1)fail('NO_MANIFEST');
 const top=[...tops][0]+'/',out=new Map();
 for(const [n,b] of files){if(!n.startsWith(top))fail('NO_MANIFEST');out.set(n.slice(top.length),b);}
 if(!out.has('mod.json'))fail('NO_MANIFEST');
 return out;
}
// --- images ------------------------------------------------------------------------------------
function imageSize(buf,type){
 if(type==='png'){
  if(buf.length<33||!buf.subarray(0,8).equals(Buffer.from([0x89,0x50,0x4e,0x47,0x0d,0x0a,0x1a,0x0a]))||buf.readUInt32BE(8)!==13||buf.toString('latin1',12,16)!=='IHDR')return null;
  return [buf.readUInt32BE(16),buf.readUInt32BE(20)];
 }
 if(type==='jpg'||type==='jpeg'){
  if(buf.length<4||buf[0]!==0xff||buf[1]!==0xd8||buf[2]!==0xff)return null;
  let i=2;
  while(i+9<buf.length){
   if(buf[i]!==0xff)return null;
   const marker=buf[i+1];if(marker===0xff){i++;continue;}
   if(marker===0xd8||marker===0x01||(marker>=0xd0&&marker<=0xd7)){i+=2;continue;}
   const len=buf.readUInt16BE(i+2);if(len<2)return null;
   if(marker>=0xc0&&marker<=0xcf&&![0xc4,0xc8,0xcc].includes(marker))return [buf.readUInt16BE(i+7),buf.readUInt16BE(i+5)];
   if(marker===0xd9||marker===0xda)return null;
   i+=2+len;
  }
  return null;
 }
 if(type==='webp'){
  if(buf.length<30||buf.toString('latin1',0,4)!=='RIFF'||buf.toString('latin1',8,12)!=='WEBP'||buf.readUInt32LE(4)+8>buf.length)return null;
  const chunk=buf.toString('latin1',12,16);
  if(chunk==='VP8 '){if(buf[23]!==0x9d||buf[24]!==0x01||buf[25]!==0x2a)return null;return [buf.readUInt16LE(26)&0x3fff,buf.readUInt16LE(28)&0x3fff];}
  if(chunk==='VP8L'){if(buf[20]!==0x2f)return null;const b=buf.readUInt32LE(21);return [(b&0x3fff)+1,((b>>14)&0x3fff)+1];}
  if(chunk==='VP8X')return [buf.readUIntLE(24,3)+1,buf.readUIntLE(27,3)+1];
  return null;
 }
 return null;
}
function checkFile(name,buf){
 const lower=name.toLowerCase();
 if(name==='mod.json'){if(buf.length>LIMITS.json)fail('TOO_LARGE',name);return 'manifest';}
 if(CODE.test(name))fail('CODE_NOT_ALLOWED',name);
 if(!name.includes('/')&&DOCS.has(lower)){
  if(buf.length>LIMITS.text||buf.includes(0))fail('BAD_FILE',name);
  try{new TextDecoder('utf-8',{fatal:true}).decode(buf);}catch{fail('BAD_FILE',name);}
  return 'doc';
 }
 const ext=/\.([a-z0-9]+)$/i.exec(name)?.[1]?.toLowerCase();
 if(!name.startsWith('assets/')||!Object.hasOwn(IMAGE,ext))fail('FILE_NOT_ALLOWED',name);
 if(buf.length>LIMITS.image)fail('TOO_LARGE',name);
 const size=imageSize(buf,ext);
 if(!size||!(size[0]>0&&size[1]>0))fail('BAD_IMAGE',name);
 if(size[0]>LIMITS.pixels||size[1]>LIMITS.pixels)fail('TOO_LARGE','image size: '+name);
 return 'image';
}
// --- manifest ----------------------------------------------------------------------------------
const LIMIT_ENTRIES={clubs:5000,people:60000,staff:20000,leagues:1000,stadiums:5000};
const ENTRY_FIELDS={clubs:{name:100,short:100,abbr:8,crest:0,stadium:100,color:0},people:{name:100,short:100},staff:{name:100},leagues:{name:100,short:100,logo:0},stadiums:{name:100}};
const RTS={factions:200,units:2000,buildings:2000,abilities:2000};
const RTS_GAMES=new Set(['world-of-realms','colliding-worlds']);
function asset(v,files,used,where){
 if(typeof v!=='string'||!/^assets\/.+\.(?:png|webp|jpe?g)$/i.test(v))fail('BAD_ASSET',where);
 checkPath(v);if(!files.has(v))fail('MISSING_ASSET',v);used.add(v);return v;
}
function names(v,where){
 if(!plain(v)||Object.keys(v).length>16)fail('BAD_FIELD',where);
 for(const [l,n] of Object.entries(v))if(!LOCALES.has(l)||!str(n,100))fail('BAD_FIELD',where+'.'+l);
 return {...v};
}
function color(v,where){if(typeof v!=='string'||!/^#[0-9a-fA-F]{6}$/.test(v))fail('BAD_FIELD',where);return v.toLowerCase();}
function num(v,min,max,where){if(typeof v!=='number'||!Number.isFinite(v)||v<min||v>max)fail('BAD_FIELD',where);return v;}
function rtsRecord(kind,r,files,used,where){
 if(!plain(r))fail('BAD_FIELD',where);
 const allowed={factions:['id','name','names','basedOn','color','emblem','units','buildings','description'],units:['id','name','names','faction','basedOn','stats','abilities','sprite','portrait','description'],
  buildings:['id','name','names','faction','basedOn','stats','produces','sprite','description'],abilities:['id','name','names','basedOn','params','icon','description']}[kind];
 for(const k of Object.keys(r))if(!allowed.includes(k))fail('UNKNOWN_FIELD',where+'.'+k);
 const out={};
 if(typeof r.id!=='string'||!/^[a-z0-9][a-z0-9_-]{0,47}$/.test(r.id))fail('BAD_FIELD',where+'.id');out.id=r.id;
 if(!str(r.name,80))fail('BAD_FIELD',where+'.name');out.name=r.name;
 if(r.names!==undefined)out.names=names(r.names,where+'.names');
 if(r.description!==undefined){if(!str(r.description,500))fail('BAD_FIELD',where+'.description');out.description=r.description;}
 for(const k of ['basedOn','faction'])if(r[k]!==undefined){if(typeof r[k]!=='string'||!/^[a-z0-9][a-z0-9_:-]{0,63}$/.test(r[k]))fail('BAD_FIELD',where+'.'+k);out[k]=r[k];}
 if(r.color!==undefined)out.color=color(r.color,where+'.color');
 for(const k of ['emblem','portrait','icon'])if(r[k]!==undefined)out[k]=asset(r[k],files,used,where+'.'+k);
 for(const k of ['units','buildings','produces','abilities'])if(r[k]!==undefined){if(!Array.isArray(r[k])||r[k].length>200||!r[k].every(x=>typeof x==='string'&&/^[a-z0-9][a-z0-9_:-]{0,63}$/.test(x)))fail('BAD_FIELD',where+'.'+k);out[k]=[...r[k]];}
 if(r.sprite!==undefined){
  const s=r.sprite;if(!plain(s))fail('BAD_FIELD',where+'.sprite');
  for(const k of Object.keys(s))if(!['image','frameWidth','frameHeight','frames','fps','anchorX','anchorY'].includes(k))fail('UNKNOWN_FIELD',where+'.sprite.'+k);
  out.sprite={image:asset(s.image,files,used,where+'.sprite.image'),frameWidth:num(s.frameWidth,1,1024,where+'.sprite.frameWidth'),frameHeight:num(s.frameHeight,1,1024,where+'.sprite.frameHeight'),
   frames:s.frames===undefined?1:num(s.frames,1,256,where+'.sprite.frames'),fps:s.fps===undefined?8:num(s.fps,1,60,where+'.sprite.fps'),
   anchorX:s.anchorX===undefined?0.5:num(s.anchorX,0,1,where+'.sprite.anchorX'),anchorY:s.anchorY===undefined?1:num(s.anchorY,0,1,where+'.sprite.anchorY')};
 }
 const block=(key,spec)=>{if(r[key]===undefined)return;const v=r[key];if(!plain(v))fail('BAD_FIELD',where+'.'+key);const o={};
  for(const [k,x] of Object.entries(v)){
   if(k==='cost'){if(!plain(x)||Object.keys(x).length>8)fail('BAD_FIELD',where+'.'+key+'.cost');o.cost={};for(const [res,n] of Object.entries(x)){if(!/^[a-z][a-z0-9_-]{0,23}$/.test(res))fail('BAD_FIELD',where+'.'+key+'.cost');o.cost[res]=num(n,0,1e6,where+'.'+key+'.cost.'+res);}continue;}
   if(!Object.hasOwn(spec,k))fail('UNKNOWN_FIELD',where+'.'+key+'.'+k);o[k]=num(x,spec[k][0],spec[k][1],where+'.'+key+'.'+k);
  }out[key]=o;};
 if(kind==='units')block('stats',{hp:[1,1e6],attack:[0,1e5],armor:[0,1e4],pierceArmor:[0,1e4],speed:[0,100],range:[0,100],sight:[0,100],buildTime:[0,3600],population:[0,100],attackSpeed:[0.05,60]});
 if(kind==='buildings')block('stats',{hp:[1,1e7],armor:[0,1e4],pierceArmor:[0,1e4],buildTime:[0,7200],sight:[0,100],population:[0,500]});
 if(kind==='abilities')block('params',{cooldown:[0,3600],range:[0,100],damage:[-1e5,1e5],radius:[0,100],duration:[0,3600],cost:[0,1e5]});
 return out;
}
function gameContent(id,raw,files,used,perms){
 const where='games.'+id;if(!plain(raw))fail('BAD_FIELD',where);
 const known=['minVersion','maxVersion','clubs','people','staff','leagues','stadiums','add','text',...Object.keys(RTS)];
 for(const k of Object.keys(raw))if(!known.includes(k))fail('UNKNOWN_FIELD',where+'.'+k);
 // the strategy games take only the RTS sections and text (no clubs, people, …)
 if(RTS_GAMES.has(id))for(const k of Object.keys(raw))if(Object.hasOwn(LIMIT_ENTRIES,k)||k==='add')fail('UNKNOWN_FIELD',where+'.'+k);
 const out={};
 for(const k of ['minVersion','maxVersion'])if(raw[k]!==undefined&&raw[k]!==null){if(typeof raw[k]!=='string'||!RELEASE.test(raw[k]))fail('BAD_FIELD',where+'.'+k);out[k]=raw[k];}
 const need=p=>{if(!perms.has(p))fail('PERMISSION_MISSING',p+' ('+where+')');};
 for(const section of Object.keys(LIMIT_ENTRIES)){
  if(raw[section]===undefined)continue;
  const entries=raw[section];if(!plain(entries)||Object.keys(entries).length>LIMIT_ENTRIES[section])fail('BAD_FIELD',where+'.'+section);
  const o={};
  for(const [key,rec] of Object.entries(entries)){
   const w=where+'.'+section+'.'+key;if(!safeKey(key)||!plain(rec))fail('BAD_FIELD',w);
   const r={};
   for(const [f,v] of Object.entries(rec)){
    if(f==='names'){need('names');r.names=names(v,w+'.names');continue;}
    const spec=ENTRY_FIELDS[section];if(!Object.hasOwn(spec,f))fail('UNKNOWN_FIELD',w+'.'+f);
    if(f==='crest'||f==='logo'){need('images');r[f]=asset(v,files,used,w+'.'+f);}
    else if(f==='color'){need('names');r.color=color(v,w+'.color');}
    else{need('names');if(!str(v,spec[f]))fail('BAD_FIELD',w+'.'+f);r[f]=v;}
   }
   if(Object.keys(r).length)o[key]=r;
  }
  out[section]=o;
 }
 if(raw.add!==undefined){
  need('add');const a=raw.add;if(!plain(a))fail('BAD_FIELD',where+'.add');out.add={};
  for(const [k,list] of Object.entries(a)){
   if(!['clubs','people'].includes(k)||!Array.isArray(list)||list.length>500)fail('BAD_FIELD',where+'.add.'+k);
   out.add[k]=list.map((r,i)=>{const w=where+'.add.'+k+'['+i+']';if(!plain(r))fail('BAD_FIELD',w);const o={};
    for(const [f,v] of Object.entries(r)){
     if(f==='id'){if(typeof v!=='string'||!/^[a-z0-9][a-z0-9_-]{0,47}$/.test(v))fail('BAD_FIELD',w+'.id');o.id=v;}
     else if(['name','short','nation','position','league','club'].includes(f)){if(!str(v,f==='name'?100:40))fail('BAD_FIELD',w+'.'+f);o[f]=v;}
     else if(f==='abbr'){if(!str(v,8))fail('BAD_FIELD',w+'.abbr');o.abbr=v;}
     else if(f==='color')o.color=color(v,w+'.color');
     else if(f==='crest'){need('images');o.crest=asset(v,files,used,w+'.crest');}
     else if(f==='names')o.names=names(v,w+'.names');
     else if(['rating','potential','age'].includes(f))o[f]=num(v,0,f==='age'?60:100,w+'.'+f);
     else fail('UNKNOWN_FIELD',w+'.'+f);
    }
    if(!o.id||!o.name)fail('BAD_FIELD',w);return o;});
  }
 }
 if(raw.text!==undefined){
  need('text');const t=raw.text;if(!plain(t))fail('BAD_FIELD',where+'.text');out.text={};
  for(const [l,table] of Object.entries(t)){
   if(!LOCALES.has(l)||!plain(table)||Object.keys(table).length>10000)fail('BAD_FIELD',where+'.text.'+l);
   const o={};for(const [from,to] of Object.entries(table)){if(!safeKey(from)||from.length>500||!str(to,500))fail('BAD_FIELD',where+'.text.'+l);o[from]=to;}
   out.text[l]=o;
  }
 }
 for(const [kind,max] of Object.entries(RTS)){
  if(raw[kind]===undefined)continue;
  need('rts-'+kind);
  if(!Array.isArray(raw[kind])||raw[kind].length>max)fail('BAD_FIELD',where+'.'+kind);
  const ids=new Set();
  out[kind]=raw[kind].map((r,i)=>{const v=rtsRecord(kind,r,files,used,where+'.'+kind+'['+i+']');if(ids.has(v.id))fail('BAD_FIELD',where+'.'+kind+' duplicate '+v.id);ids.add(v.id);return v;});
 }
 return out;
}
/** Check mod.json against the files of the mod. Returns the normalised manifest. assets: every image the mod refers to;
 *  gameAssets: per game, only the images that game's content refers to (a mod made for several games). */
function validateManifest(json,files){
 let m;
 try{m=JSON.parse(json.toString('utf8').replace(/^\uFEFF/,''));}catch{fail('BAD_MANIFEST','JSON');}
 if(!plain(m))fail('BAD_MANIFEST');
 const keys=['format','schema','id','name','version','author','description','license','priority','permissions','games'];
 for(const k of Object.keys(m))if(!keys.includes(k))fail('UNKNOWN_FIELD',k);
 if(m.format!=='lucid-mod')fail('BAD_MANIFEST','format');
 if(m.schema!==1)fail('UNSUPPORTED_SCHEMA',String(m.schema));
 if(typeof m.id!=='string'||!MOD_ID.test(m.id))fail('BAD_FIELD','id');
 if(!str(m.name,80))fail('BAD_FIELD','name');
 if(typeof m.version!=='string'||!VERSION.test(m.version))fail('BAD_FIELD','version');
 if(!str(m.author,80))fail('BAD_FIELD','author');
 if(m.description!==undefined&&!str(m.description,500))fail('BAD_FIELD','description');
 if(m.license!==undefined&&!str(m.license,80))fail('BAD_FIELD','license');
 const priority=m.priority===undefined?0:m.priority;
 if(!Number.isInteger(priority)||priority<-100||priority>100)fail('BAD_FIELD','priority');
 if(!Array.isArray(m.permissions)||!m.permissions.length||!m.permissions.every(p=>PERMISSIONS.includes(p))||new Set(m.permissions).size!==m.permissions.length)fail('BAD_FIELD','permissions');
 if(!plain(m.games)||!Object.keys(m.games).length||Object.keys(m.games).length>11)fail('BAD_FIELD','games');
 const perms=new Set(m.permissions),all=new Set(),out={},gameAssets={};
 for(const [id,raw] of Object.entries(m.games)){
  if(!Object.hasOwn(games,id))fail('UNKNOWN_GAME',id);
  const used=new Set();out[id]=gameContent(id,raw,files,used,perms);gameAssets[id]=[...used].sort();for(const a of used)all.add(a);
 }
 return {format:'lucid-mod',schema:1,id:m.id,name:m.name,version:m.version,author:m.author,description:m.description||'',license:m.license||'',priority,permissions:[...m.permissions],games:out,assets:[...all].sort(),gameAssets};
}
/** Check a whole mod given as {path: Buffer}. */
function validateFiles(files){
 files=unwrap(files);
 if(files.size>LIMITS.entries)fail('TOO_MANY_FILES');
 let total=0;
 for(const [name,buf] of files){checkPath(name);checkFile(name,buf);if((total+=buf.length)>LIMITS.total)fail('TOO_LARGE','total');}
 return {manifest:validateManifest(files.get('mod.json'),files),files};
}
function readFolder(dir){
 const files=new Map();let total=0;
 const walk=(rel)=>{
  for(const d of fs.readdirSync(path.join(dir,rel),{withFileTypes:true})){
   const name=rel?rel+'/'+d.name:d.name;
   if(d.isSymbolicLink())fail('LINK_NOT_ALLOWED',name);
   if(d.isDirectory()){checkPath(name);walk(name);continue;}
   if(!d.isFile())fail('BAD_PATH',name);
   if(/^(\.DS_Store|Thumbs\.db|desktop\.ini)$/i.test(d.name))continue;
   checkPath(name);
   const st=fs.lstatSync(path.join(dir,name));if(!st.isFile())fail('BAD_PATH',name);
   if(st.size>LIMITS.file)fail('TOO_LARGE',name);if((total+=st.size)>LIMITS.total)fail('TOO_LARGE','total');
   if(files.size>=LIMITS.entries)fail('TOO_MANY_FILES');
   files.set(name,fs.readFileSync(path.join(dir,name)));
  }
 };
 walk('');
 return files;
}
const later=(a,b)=>String(a).localeCompare(String(b),'en',{numeric:true});
function compatible(content,version){
 if(!content)return false;
 if(content.minVersion&&later(version,content.minVersion)<0)return false;
 if(content.maxVersion&&later(version,content.maxVersion)>0)return false;
 return true;
}
// --- the mods of one launcher ------------------------------------------------------------------
class ModStore{
 constructor(base){this.root=path.join(base,'mods');}
 dir(game){if(!Object.hasOwn(games,game))fail('UNKNOWN_GAME',game);return path.join(this.root,game);}
 state(game){const s=jsonFile(path.join(this.dir(game),'state.json'),{});return {order:Array.isArray(s.order)?s.order.filter(x=>typeof x==='string'&&MOD_ID.test(x)):[],enabled:Array.isArray(s.enabled)?s.enabled.filter(x=>typeof x==='string'&&MOD_ID.test(x)):[]};}
 save(game,s){writeAtomic(path.join(this.dir(game),'state.json'),JSON.stringify({order:s.order,enabled:s.enabled}));}
 /** Every folder in mods/<game>/, checked again, in load order. module = {version, config} of the installed game or null. */
 list(game,module){
  const dir=this.dir(game),s=this.state(game),found=[];
  if(fs.existsSync(dir))for(const d of fs.readdirSync(dir,{withFileTypes:true})){
   if(!d.isDirectory()||d.name.startsWith('.')||!MOD_ID.test(d.name))continue;
   let row={id:d.name,valid:false};
   try{
    const {manifest}=validateFiles(readFolder(path.join(dir,d.name)));
    if(manifest.id!==d.name)fail('ID_MISMATCH',manifest.id);
    const content=manifest.games[game];if(!content)fail('NOT_FOR_GAME',game);
    const supported=!!module?.config?.modApi;
    row={id:manifest.id,name:manifest.name,version:manifest.version,author:manifest.author,description:manifest.description,permissions:manifest.permissions,priority:manifest.priority,
     valid:true,supported,compatible:!!module&&supported&&compatible(content,module.version),parts:Object.keys(content).filter(k=>!['minVersion','maxVersion'].includes(k)),manifest};
   }catch(e){row.error=e instanceof ModError?e.code:'BAD_MOD';row.detail=e instanceof ModError?e.detail:'';}
   row.enabled=s.enabled.includes(row.id)&&row.valid;
   found.push(row);
  }
  const rank=id=>{const i=s.order.indexOf(id);return i<0?Infinity:i;};
  found.sort((a,b)=>rank(a.id)-rank(b.id)||(a.priority??0)-(b.priority??0)||a.id.localeCompare(b.id));
  return found;
 }
 summary(game,module){return this.list(game,module).map(({manifest,...row})=>row);}
 /** Import a .zip for this game. The mod is installed switched off. */
 importZip(game,file){
  const st=fs.statSync(file);if(!st.isFile())fail('NOT_ZIP');if(st.size>LIMITS.archive)fail('TOO_LARGE','archive');
  const {manifest,files}=validateFiles(readZip(fs.readFileSync(file)));
  if(!manifest.games[game])fail('NOT_FOR_GAME',game);
  const dir=this.dir(game);fs.mkdirSync(dir,{recursive:true});
  if(fs.readdirSync(dir).filter(n=>MOD_ID.test(n)&&n!==manifest.id).length>=LIMITS.mods)fail('TOO_MANY_MODS');
  const stage=path.join(dir,'.stage-'+crypto.randomUUID()),final=path.join(dir,manifest.id),old=path.join(dir,'.old-'+crypto.randomUUID());
  try{
   for(const [name,buf] of files){const target=path.join(stage,...name.split('/'));if(!target.startsWith(stage+path.sep))fail('BAD_PATH',name);fs.mkdirSync(path.dirname(target),{recursive:true});fs.writeFileSync(target,buf,{flag:'wx',mode:0o600});}
   if(fs.existsSync(final))fs.renameSync(final,old);
   fs.renameSync(stage,final);
  }finally{fs.rmSync(stage,{recursive:true,force:true});fs.rmSync(old,{recursive:true,force:true});}
  const s=this.state(game);if(!s.order.includes(manifest.id))s.order.push(manifest.id);this.save(game,s);
  return {id:manifest.id,name:manifest.name,version:manifest.version};
 }
 setEnabled(game,id,on){
  if(!MOD_ID.test(id))fail('BAD_FIELD','id');
  const s=this.state(game);s.enabled=s.enabled.filter(x=>x!==id);
  if(on){if(!this.list(game,null).find(r=>r.id===id&&r.valid))fail('BAD_MOD',id);s.enabled.push(id);}
  this.save(game,s);
 }
 move(game,id,delta){
  const ids=this.list(game,null).map(r=>r.id),i=ids.indexOf(id),j=i+(delta<0?-1:1);
  if(i<0)fail('BAD_FIELD','id');if(j<0||j>=ids.length)return;
  [ids[i],ids[j]]=[ids[j],ids[i]];const s=this.state(game);s.order=ids;this.save(game,s);
 }
 remove(game,id){
  if(!MOD_ID.test(id))fail('BAD_FIELD','id');
  const target=path.join(this.dir(game),id);
  if(fs.existsSync(target))fs.rmSync(target,{recursive:true,force:true});
  const s=this.state(game);s.order=s.order.filter(x=>x!==id);s.enabled=s.enabled.filter(x=>x!==id);this.save(game,s);
 }
 /** Before a launch: the enabled, valid and compatible mods as the manifest the game reads. null when none. */
 prepare(game,module){
  const dir=this.dir(game),file=path.join(dir,'.launch.json');
  fs.rmSync(file,{force:true});
  if(!module?.config?.modApi)return null;
  const rows=this.list(game,module).filter(r=>r.enabled&&r.valid&&r.compatible);
  if(!rows.length)return null;
  const mods=rows.map(r=>{
   const content=structuredClone(r.manifest.games[game]);delete content.minVersion;delete content.maxVersion;
   const url=a=>'/__lucid_mods/'+r.id+'/'+a;
   for(const section of ['clubs','leagues'])for(const rec of Object.values(content[section]||{})){if(rec.crest)rec.crest=url(rec.crest);if(rec.logo)rec.logo=url(rec.logo);}
   for(const rec of content.add?.clubs||[])if(rec.crest)rec.crest=url(rec.crest);
   for(const kind of Object.keys(RTS))for(const rec of content[kind]||[]){for(const k of ['emblem','portrait','icon'])if(rec[k])rec[k]=url(rec[k]);if(rec.sprite)rec.sprite.image=url(rec.sprite.image);}
   // only the images this game's content refers to: a mod for several games does not hand the others' pictures to this one
   return {id:r.id,version:r.version,name:r.name,author:r.author,permissions:r.permissions,content,assets:r.manifest.gameAssets[game].map(url)};
  });
  const manifest={schema:1,game,gameVersion:module.version,mods};
  writeAtomic(file,JSON.stringify(manifest));
  return {file,dir,mods:mods.map(m=>({id:m.id,version:m.version,name:m.name}))};
 }
 /** For the unified save file: the enabled mods of every game (id, version, name). */
 enabledAll(){
  const out={};
  for(const game of Object.keys(games)){const rows=this.list(game,null).filter(r=>r.enabled&&r.valid).map(r=>({id:r.id,version:r.version,name:r.name}));if(rows.length)out[game]=rows;}
  return out;
 }
}
module.exports={ModStore,ModError,readZip,validateFiles,validateManifest,readFolder,imageSize,LIMITS,PERMISSIONS,compatible};
