// Converts a save from the previous release line into this public release.
// Values that changed are looked up by hash only; the table maps hashed old values to public values.
const PARTICLE=/(이랑|에게서|에게|한테|에서|으로|부터|까지|처럼|보다|이라|라고|이며|이고|이다|입니다|은|는|이|가|을|를|의|와|과|에|로|도|만|께|랑)$/u;
const EDGE=/^[\s"'“”‘’()[\]{}<>«»,.:;!?·…\-–—/|]+|[\s"'“”‘’()[\]{}<>«»,.:;!?·…\-–—/|]+$/gu;
const isObj=o=>o!==null&&typeof o==='object'&&!Array.isArray(o);
const MAX_TEXT=600,PERSONISH=/^\p{Lu}[\p{L}'’.-]*(?: \p{Lu}[\p{L}'’.-]*)+$/u;
const COMPOSITE=/^([A-Za-z][\w-]*:)(\d{3,})$/;
// Values that cannot be in the table: dates, times, decimals, short numbers.
const PLAIN=/^(?:\d{4}-\d\d-\d\d[\dT:.Z+\- ]*|\d{1,2}|[\d\s+\-]*[.:,%/][\d\s.:+\-%,/]*|\s*)$/;
const NAMES=new Set(['name','short','first','last','firstName','lastName','fullName','nickname']);

// SHA-256 (FIPS 180-4) on UTF-8 text, returning the first 20 hex digits; runs synchronously so each distinct value costs microseconds.
const K=new Uint32Array([0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2]);
const W=new Uint32Array(64),ENC=new TextEncoder(),HEX=Array.from({length:256},(_,i)=>i.toString(16).padStart(2,'0'));
function sha20(text){
 const m=ENC.encode(text),l=m.length,n=((l+9+63)>>6)<<6,b=new Uint8Array(n);b.set(m);b[l]=0x80;
 const bits=l*8;b[n-4]=bits>>>24;b[n-3]=bits>>>16&255;b[n-2]=bits>>>8&255;b[n-1]=bits&255;b[n-5]=Math.floor(bits/4294967296)&255;
 let h0=0x6a09e667,h1=0xbb67ae85,h2=0x3c6ef372,h3=0xa54ff53a,h4=0x510e527f,h5=0x9b05688c,h6=0x1f83d9ab,h7=0x5be0cd19;
 for(let o=0;o<n;o+=64){
  for(let i=0;i<16;i++)W[i]=b[o+i*4]<<24|b[o+i*4+1]<<16|b[o+i*4+2]<<8|b[o+i*4+3];
  for(let i=16;i<64;i++){const x=W[i-15],y=W[i-2];W[i]=((x>>>7|x<<25)^(x>>>18|x<<14)^x>>>3)+W[i-7]+((y>>>17|y<<15)^(y>>>19|y<<13)^y>>>10)+W[i-16]|0;}
  let a=h0,c1=h1,c2=h2,d=h3,e=h4,f=h5,g=h6,h=h7;
  for(let i=0;i<64;i++){const t1=h+((e>>>6|e<<26)^(e>>>11|e<<21)^(e>>>25|e<<7))+(e&f^~e&g)+K[i]+W[i]|0,t2=((a>>>2|a<<30)^(a>>>13|a<<19)^(a>>>22|a<<10))+(a&c1^a&c2^c1&c2)|0;h=g;g=f;f=e;e=d+t1|0;d=c2;c2=c1;c1=a;a=t1+t2|0;}
  h0=h0+a|0;h1=h1+c1|0;h2=h2+c2|0;h3=h3+d|0;h4=h4+e|0;h5=h5+f|0;h6=h6+g|0;h7=h7+h|0;
 }
 const hx=v=>HEX[v>>>24]+HEX[v>>>16&255]+HEX[v>>>8&255]+HEX[v&255];
 return hx(h0)+hx(h1)+hx(h2).slice(0,4);
}

export async function migratePrivate(entry,ctx){
 if(!ctx||ctx.origin!=='private-v1'||typeof ctx.hash!=='function'||typeof ctx.data!=='function')throw Error('Unsupported save origin.');
 const game=ctx.game,prefix='lucid-migrate/v1/'+game+'/';
 if(String(await ctx.hash(prefix+'v/check')).slice(0,20)!==sha20(prefix+'v/check'))throw Error('Hash self-check failed.');
 const DATA=await ctx.data('table.json');
 if(!isObj(DATA)||!isObj(DATA.t))throw Error('Save conversion data is missing.');
 const PEOPLE=typeof (DATA.o||{}).people==='string'?DATA.o.people:'players',PID=PEOPLE+'.id';
 const T=DATA.t,FIELDS=new Set(DATA.f||[]),RECF=new Set(DATA.r||[]),SUBS=new Set(DATA.s||[]),GONE=new Set(DATA.x||[]),opts=DATA.o||{};
 // Each distinct (kind, value) is hashed once per import.
 const memo=new Map();
 const hk=(kind,v)=>{const k=kind+'\u0000'+v;let h=memo.get(k);if(h===undefined){h=sha20(prefix+kind+'/'+v);memo.set(k,h);}return h;};
 const own=Object.prototype.hasOwnProperty;
 // Per slot: ids given to created clubs (OVR), created clubs kept although their slot's club was dropped (SPARE),
 // and the records whose identity is restored after conversion (KEEP: source record -> restore, KEPT: converted records).
 let OVR=new Map(),SPARE=new Set(),KEEP=new WeakMap(),KEPT=[];
 const look=(kind,v)=>{if(OVR.has(v))return OVR.get(v);const h=hk(kind,v);return own.call(T,h)?T[h]:undefined;};
 const stats={converted:0,replaced:new Set(),dropped:0};
 const subOf=v=>{if(!SUBS.size||PLAIN.test(v))return;const h=hk('v',v);if(SUBS.has(h))stats.replaced.add(h);};
 const ridOf=o=>(typeof o.id==='string'||(typeof o.id==='number'&&Number.isFinite(o.id)))?String(o.id):null;
 const isCols=o=>isObj(o)&&Array.isArray(o.keys)&&Array.isArray(o.rows)&&o.keys.every(k=>typeof k==='string');
 const direct=(node,field)=>{let r=FIELDS.has(field)?look(field,node):undefined;if(r===undefined)r=look('v',node);return r;};
 function rewriteText(text,min=1){
  const tokens=text.split(/(\s+)/u);let changed=false;
  for(let i=0;i<tokens.length;i+=2){
   for(let n=MAXW;n>=min;n--){
    if(i+2*n-2>=tokens.length)continue;
    const raw=tokens.slice(i,i+2*n-1).join('');const lead=raw.match(/^[\s"'“”‘’()[\]{}<>«»,.:;!?·…\-–—/|]*/u)[0];
    let trail=raw.match(/[\s"'“”‘’()[\]{}<>«»,.:;!?·…\-–—/|]*$/u)[0];
    let core=raw.slice(lead.length,raw.length-trail.length);if(core.length<(/[\u3131-\uD79D]/.test(core)||SHORT2&&/^[A-Z0-9]{2}$/.test(core)?2:3)||/^[a-z]/.test(core)||PLAIN.test(core))continue;
    let rep=CTX?ctxPick(core,text):undefined;if(rep===undefined)rep=look('w',core);let suffix='';
    if(rep===undefined&&trail[0]==='.'){rep=look('w',core+'.');if(rep!==undefined){core+='.';trail=trail.slice(1);}}
    if(rep===undefined){const s=core.replace(PARTICLE,'');if(s!==core&&s.length>=3){rep=look('w',s);suffix=core.slice(s.length);}}
    if(rep===undefined)continue;
    tokens.splice(i,2*n-1,lead+rep+suffix+trail);changed=true;break;
   }
  }
  return changed?tokens.join(''):text;
 }
 const isGone=v=>{const k=typeof v==='string'?v:isObj(v)?ridOf(v):null;return k!==null&&k!==''&&!PLAIN.test(k)&&!SPARE.has(k)&&GONE.has(hk('v',k));};
 const SEP=typeof opts.segSep==='string'&&opts.segSep.length===1&&opts.segSep!==':'?opts.segSep:'';
 const SEGMIN=Number.isInteger(opts.segMin)?opts.segMin:1;
 const MAXW=Number.isInteger(opts.maxWords)&&opts.maxWords>0&&opts.maxWords<=8?opts.maxWords:4;
 const unconv=new Set();
 // Composite ids such as 'gen:<team id>:2026:3' carry earlier-release ids inside; map the longest matching run of segments.
 // Words whose public form depends on other words in the same text; keys and context words are hashes only.
 const CTX=opts.ctxWords&&typeof opts.ctxWords==='object'?opts.ctxWords:null;
 const ctxPick=(core,text)=>{const c=CTX[hk('w',core)];if(!c||typeof c!=='object')return;
  const toks=new Set(text.split(/[\s"'“”‘’()[\]{}<>«»,.:;!?·…\-–—/|↔+]+/u).filter(Boolean).map(t=>hk('w',t)));
  for(const a of (Array.isArray(c.alt)?c.alt:[]))if(Array.isArray(a)&&Array.isArray(a[0])&&a[0].some(h=>toks.has(h)))return String(a[1]);
  return typeof c.default==='string'?c.default:undefined;};
 const SHORT2=opts.short2===true,SEGANY=opts.segAny===true,SEGRE=SEGANY?/^[A-Za-z0-9\uAC00-\uD7A3][A-Za-z0-9_.\-\uAC00-\uD7A3]*$/u:/^[a-z][A-Za-z0-9_.-]*$/;
 const IDSP=opts.idSpaces===true,IDSPACE=/^[^:\s][^:]{0,48}(?::[^:]{1,48}){2,15}$/;
 function segments(text,sep=':',words=false){
  const seg=text.split(sep);if(seg.length>16)return;let changed=false;
  for(let i=0;i<seg.length;i++){
   for(let j=seg.length;j>i;j--){
    const part=seg.slice(i,j).join(sep);if(part.length<3||PLAIN.test(part)||(j-i===seg.length)||(sep!==':'&&j-i<SEGMIN))continue;
    const m=look('teams.id',part)??look('v',part);
    if(m!==undefined&&typeof m==='string'){seg.splice(i,j-i,m);changed=true;break;}
   }
  }
  if(sep===':'&&SEP&&SEGANY)for(let i=0;i<seg.length;i++){if(seg[i].includes(SEP)&&SEGRE.test(seg[i])){const t=segments(seg[i],SEP);if(t!==undefined){seg[i]=t;changed=true;}}}
  if(words)for(let i=0;i<seg.length;i++){if(!/\s/.test(seg[i]))continue;const t=rewriteText(seg[i]);if(t!==seg[i]){seg[i]=t;changed=true;}}
  return changed?seg.join(sep):undefined;
 }
 function convStr(node,field,rid,coll){
  if(node.length<2||PLAIN.test(node)){if(field===PID)unconv.add(node);return node;}
  subOf(node);
  let r=field==='name'&&rid!==null&&coll===PEOPLE?look('pn',rid):undefined;
  if(r===undefined)r=direct(node,field);
  if(r===undefined&&rid!==null&&RECF.has(field))r=look('@'+field,rid+'\u0000'+node);
  if(r===undefined&&!NAMES.has(field)&&node.length>=3&&node.length<=80)r=look('w',node);
  if(r===undefined&&rid!==null&&NAMES.has(field)){const rm=COMPOSITE.exec(rid);if(rm)r=look('pn',rm[2]);}
  if(r===undefined){const cm=COMPOSITE.exec(node);if(cm){const x=look('players.id',cm[2])??look('v',cm[2])??look('n',cm[2]);if(x!==undefined)r=cm[1]+x;}}
  if(r===undefined&&node.includes(':')&&!/\s/.test(node)&&node.length<=160)r=segments(node);
  if(r===undefined&&IDSP&&IDSPACE.test(node)&&!/:\s|\s:/.test(node)&&node.length<=160)r=segments(node,':',true);
  if(r===undefined&&SEP&&node.includes(SEP)&&SEGRE.test(node)&&node.length<=160)r=segments(node,SEP);
  if(r!==undefined){stats.converted++;return r;}
  if(field===PID)unconv.add(node);
  if(opts.clearUrls&&/^https?:\/\/\S+$/i.test(node)){stats.converted++;return '';}
  if(node.length>=3&&node.length<=MAX_TEXT&&/\s/.test(node)){const t=NAMES.has(field)&&PERSONISH.test(node)?rewriteText(node,3):rewriteText(node);if(t!==node)stats.converted++;return t;}
  return node;
 }
 function convKey(k){
  if(PLAIN.test(k))return k;subOf(k);
  let nk=look('v',k);if(nk===undefined&&k.includes(':')&&!/\s/.test(k)&&k.length<=160)nk=segments(k);if(nk===undefined&&SEP&&k.includes(SEP)&&SEGRE.test(k)&&k.length<=160)nk=segments(k,SEP);if(nk===undefined)return k;stats.converted++;return String(nk);
 }
 function convert(node,field,rid,coll){
  if(typeof node==='string')return convStr(node,field,rid,coll);
  if(typeof node==='number'){
   if(Number.isInteger(node)&&node>=1000){const r=look('n',String(node));if(r!==undefined){stats.converted++;return r;}}
   if(field===PID)unconv.add(String(node));
   return node;
  }
  if(Array.isArray(node)){
   // Entries that are, or are records of, a removed item (a deleted team's own people, for example) are left out.
   const out=[];for(const v of node){if(GONE.size&&isGone(v)){stats.dropped++;continue;}out.push(convert(v,field,rid,coll));}return out;
  }
  if(!isObj(node))return node;
  if(isCols(node)){
   const id=node.keys.indexOf('id'),out={...node,keys:node.keys.map(convKey)};
   out.rows=node.rows.map(r=>{if(!Array.isArray(r))return convert(r,field,rid,coll);const rr=id>=0&&r[id]!=null?String(r[id]):null;return r.map((v,j)=>convert(v,node.keys[j]==='id'?field+'.id':node.keys[j],rr,field));});
   return out;
  }
  const own=ridOf(node),out={};
  for(const [k,v] of Object.entries(node)){
   if(GONE.size&&!SPARE.has(k)&&GONE.has(hk('v',k))){stats.dropped++;continue;}
   const nk=convKey(k);
   if(Object.prototype.hasOwnProperty.call(out,nk)){stats.dropped++;continue;}
   out[nk]=convert(v,k==='id'?field+'.id':k,isObj(v)||Array.isArray(v)?rid:own,isObj(v)||Array.isArray(v)?coll:field);
  }
  if(KEEP.has(node))KEPT.push([out,KEEP.get(node)]);
  return out;
 }
 const payloads=[];
 for(const env of entry?.saves||[]){
  const p=env&&isObj(env.payload)?env.payload:null;
  if(!p||!isObj(p.state))throw Error('Save slot is damaged.');
  const parts={state:p.state,summary:p.summary,title:p.title};
  const made=createdClubs(p,id=>GONE.size>0&&!PLAIN.test(id)&&GONE.has(hk('v',id)));OVR=made.ovr;SPARE=made.spare;KEEP=made.keep;KEPT=[];
  const conv=convert(parts,'#',null,'#');
  const keepMade=()=>{for(const [o,restore] of KEPT)restore(o);made.top(conv);};keepMade();
  // Records keep their order through conversion: a record whose name changed tells how free text names it.
  const nmap=new Map();pairNames(p.state,conv.state,nmap,0);for(const v of [...nmap.values()])nmap.delete(v);if(opts.noCodePairs===true)for(const k of [...nmap.keys()])if(/^[A-Z0-9]{2,4}$/.test(k))nmap.delete(k);
  if(nmap.size){stats.converted+=renameText(conv.state,nmap,MAX_TEXT);}
  if(opts.dropUnmappedPlayers)stats.dropped+=dropPlayers(conv.state,unconv,PEOPLE,opts.refPattern);
  if(opts.dropIdPattern)stats.dropped+=dropRecords(conv.state,new RegExp(opts.dropIdPattern));
  // Top-level parts with no public counterpart (for example real-world reference lists) take the public default.
  if(isObj(opts.reset))for(const [k,v] of Object.entries(opts.reset))if(own.call(conv.state,k))conv.state[k]=JSON.parse(JSON.stringify(v));
  if(Array.isArray(opts.uniqueArrays))for(const k of opts.uniqueArrays)if(Array.isArray(conv.state[k]))conv.state[k]=[...new Set(conv.state[k])];
  const fix=HOOKS[game];if(fix)stats.dropped+=fix(conv,p,opts)||0;
  keepMade();
  const out={game,mode:p.mode,title:typeof conv.title==='string'?conv.title:String(p.title||''),savedAt:p.savedAt,exportedAt:p.exportedAt||new Date().toISOString(),state:conv.state};
  if(p.slot!==undefined)out.slot=p.slot;
  if(p.summary!==undefined)out.summary=conv.summary;
  payloads.push(out);
 }
 if(!payloads.length)throw Error('No save slots to convert.');
 return {payloads,dropped:stats.dropped,converted:stats.converted,replaced:stats.replaced.size};
}

// Drop roster entries whose id has no public counterpart (people the public data does not include). Generated people stay.
function pairNames(a,b,map,depth){
 if(depth>40)return;
 if(Array.isArray(a)&&Array.isArray(b)){if(a.length!==b.length)return;for(let i=0;i<a.length;i++)pairNames(a[i],b[i],map,depth+1);return;}
 if(!isObj(a)||!isObj(b))return;
 if(Array.isArray(a.keys)&&Array.isArray(a.rows)&&Array.isArray(b.keys)&&Array.isArray(b.rows)&&a.rows.length===b.rows.length){
  for(const f of ['name','short']){const i=a.keys.indexOf(f);if(i<0)continue;for(let r=0;r<a.rows.length;r++){const x=a.rows[r]?.[i],y=b.rows[r]?.[i];if(typeof x==='string'&&typeof y==='string'&&x!==y&&x.length>=3&&!map.has(x))map.set(x,y);}}
  return;
 }
 if(('id' in a)&&('id' in b))for(const f of ['name','short','fullName']){const x=a[f],y=b[f];if(typeof x==='string'&&typeof y==='string'&&x!==y&&x.length>=3&&!map.has(x))map.set(x,y);}
 for(const k of Object.keys(a))if(k in b)pairNames(a[k],b[k],map,depth+1);
}
function renameText(node,map,maxText){
 let n=0;
 const text=(s,key)=>{
  if(map.has(s)){n++;return map.get(s);}
  if(s.length<5||s.length>maxText||!/\s/.test(s)||NAMES.has(key))return s;
  const t=s.split(/(\s+)/);let ch=false;
  for(let i=0;i<t.length;i+=2)for(let w=4;w>=1;w--){
   if(i+2*w-2>=t.length)continue;const raw=t.slice(i,i+2*w-1).join('');const m=raw.match(/^(.*?)([\s.,:;!?·)\]"'”’]*)$/s);const core=m[1];
   const r=map.get(core)??map.get(core.replace(/(이|가|은|는|을|를|의|와|과|에게|에서|도|로|으로)$/,''));
   if(r!==undefined&&w>1&&/\s/.test(core)){const suf=map.has(core)?'':core.slice(core.replace(/(이|가|은|는|을|를|의|와|과|에게|에서|도|로|으로)$/,'').length);t.splice(i,2*w-1,r+suf+m[2]);ch=true;n++;break;}
  }
  return ch?t.join(''):s;
 };
 (function go(x,key){
  if(Array.isArray(x)){for(let i=0;i<x.length;i++){if(typeof x[i]==='string')x[i]=text(x[i],key);else go(x[i],key);}}
  else if(isObj(x)){if(Array.isArray(x.keys)&&Array.isArray(x.rows)){for(const r of x.rows)if(Array.isArray(r))for(let j=0;j<r.length;j++){if(typeof r[j]==='string')r[j]=text(r[j],x.keys[j]);else go(r[j],x.keys[j]);}return;}
   for(const k of Object.keys(x)){if(typeof x[k]==='string')x[k]=text(x[k],k);else go(x[k],k);}}
 })(node,'');
 return n;
}
function dropPlayers(state,unconv,people,refPattern){
 const g=state&&state.format&&isObj(state.game)?state.game:state;const list=g&&g[people];
 const gone=new Set(),seen=new Set();let before=0,after=0;
 const droppedRows=[],kept=new Set();
 const judge=(k,generated,row)=>{if(seen.has(k))return false;if(unconv.has(k)&&!generated){gone.add(k);droppedRows.push(row);return false;}seen.add(k);return true;};
 if(isObj(list)&&Array.isArray(list.keys)&&Array.isArray(list.rows)){
  const id=list.keys.indexOf('id'),gen=list.keys.indexOf('generated');if(id<0)return 0;before=list.rows.length;
  list.rows=list.rows.filter(r=>Array.isArray(r)&&judge(String(r[id]),gen>=0&&!!r[gen],r));after=list.rows.length;const nm=list.keys.indexOf('name');if(nm>=0)for(const r of list.rows)kept.add(r[nm]);
 }else if(Array.isArray(list)){
  before=list.length;const keep=list.filter(p=>isObj(p)&&p.id!=null&&judge(String(p.id),!!p.generated,p));list.length=0;list.push(...keep);after=list.length;for(const p of keep)kept.add(p.name);
 }else return 0;
 for(const k of seen)gone.delete(k);
 // Names of people left out go too: lists that name them (transfers, results) drop those entries.
 const names=new Set();
 if(gone.size){
  if(isObj(list)&&Array.isArray(list.keys)){const id=list.keys.indexOf('id'),nm=list.keys.indexOf('name');for(const r of droppedRows)if(nm>=0&&typeof r[nm]==='string')names.add(r[nm]);}
  else for(const p of droppedRows)if(isObj(p)&&typeof p.name==='string')names.add(p.name);
  for(const n of [...names])if(n.length<4||kept.has(n))names.delete(n);
 }
 if(gone.size)scrub(g,gone,new RegExp(refPattern||'player|^id$','i'),names);
 return before-after;
}
// Remove list entries that are, or directly hold, a record whose id still has the earlier release's format.
function dropRecords(node,re){
 let n=0;const hit=o=>isObj(o)&&typeof o.id==='string'&&re.test(o.id);
 (function go(x){
  if(Array.isArray(x)){for(let i=x.length-1;i>=0;i--){const v=x[i];if(hit(v)||(isObj(v)&&Object.values(v).some(hit))){x.splice(i,1);n++;}else go(v);}}
  else if(isObj(x))for(const v of Object.values(x))go(v);
 })(node);
 return n;
}
function refs(o,gone,re,names){if(!isObj(o))return false;for(const [k,v] of Object.entries(o))if((typeof v==='string'||typeof v==='number')&&(gone.has(String(v))||names.has(String(v)))&&re.test(k))return true;return false;}
function scrub(node,gone,re,names=new Set()){
 if(Array.isArray(node)){for(let i=node.length-1;i>=0;i--){const v=node[i];if((typeof v==='string'&&gone.has(v))||refs(v,gone,re,names))node.splice(i,1);else if(typeof v==='string'&&names.has(v))node[i]='—';else scrub(v,gone,re,names);}}
 else if(isObj(node)){for(const k of Object.keys(node)){if(gone.has(k)){delete node[k];continue;}const v=node[k];if(typeof v==='string'&&names.has(v)){node[k]='—';continue;}scrub(v,gone,re,names);}}
}
const HOOKS={};

// Clubs the player created in place of a stock club carry `foundation` with the player's design. What the player made
// stays exactly as made, whatever it collides with (a real club's name, a public club's name, a value in the table):
// name, short names, colours, crest, country, the design, and the stadium and car names derived from the design.
// Ids and links still convert so the save stays whole, and foundation.slotName (the name of the club that was replaced)
// converts like any club name. A club created in the place of a club the public edition dropped keeps its own record
// under a neutral id instead of being dropped with that club.
const KEEP_FIELDS=['name','short','abbr','color','logo','country','nation'];
const isCreated=o=>isObj(o)&&isObj(o.foundation)&&isObj(o.foundation.design)&&(typeof o.id==='string'||typeof o.id==='number');
const copy=v=>v===undefined?v:JSON.parse(JSON.stringify(v));
function createdClubs(p,gone){
 const keep=new WeakMap(),ovr=new Map(),spare=new Set(),names=new Map();
 const designNames=[];
 (function find(x,depth){
  if(depth>40||!x||typeof x!=='object')return;
  if(Array.isArray(x)){for(const v of x)find(v,depth+1);return;}
  if(isCreated(x)){
   const id=String(x.id),d=x.foundation.design,snap=copy(x);names.set(id,x.name);
   if(typeof d.name==='string'&&d.name.length>=2)designNames.push(d.name);
   if(gone(id)){spare.add(id);ovr.set(id,'founded-'+sha20('created/'+id).slice(0,8));}
   const derived=s=>typeof s==='string'&&typeof d.name==='string'&&d.name.length>=2&&s.includes(d.name);
   keep.set(x,o=>{
    for(const k of KEEP_FIELDS)if(Object.prototype.hasOwnProperty.call(snap,k))o[k]=copy(snap[k]);
    if(derived(snap.stadium))o.stadium=snap.stadium;
    if(isObj(snap.car)&&isObj(o.car)&&typeof snap.car.name==='string'&&typeof d.short==='string'&&d.short.length>=2&&snap.car.name.startsWith(d.short))o.car.name=snap.car.name;
    const slotName=isObj(o.foundation)&&typeof o.foundation.slotName==='string'?o.foundation.slotName:snap.foundation.slotName;
    o.foundation=copy(snap.foundation);if(slotName!==undefined)o.foundation.slotName=slotName;
   });
   return;
  }
  for(const v of Object.values(x))find(v,depth+1);
 })(p.state,0);
 // the career's office: its stadium names derived from the created club's design
 const g=isObj(p.state)&&p.state.format&&isObj(p.state.game)?p.state.game:p.state;
 if(isObj(g)&&isObj(g.office)&&names.has(String(g.office.teamId))){
  const snap={stadium:g.office.stadium,baseStadium:g.office.baseStadium},derived=s=>typeof s==='string'&&designNames.some(n=>s.includes(n));
  const prev=keep.get(g.office);keep.set(g.office,o=>{if(prev)prev(o);for(const k of ['stadium','baseStadium'])if(derived(snap[k]))o[k]=snap[k];});
 }
 // the slot's summary and title name the created club as the player named it
 const top=conv=>{
  const s=p.summary,id=isObj(s)?String(s.teamId):'';if(!names.has(id))return;
  if(isObj(conv.summary)){if(s.teamName===names.get(id))conv.summary.teamName=s.teamName;conv.summary.founded=true;}
  if(p.title===names.get(id))conv.title=p.title;
 };
 return {keep,ovr,spare,top};
}
