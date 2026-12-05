'use strict';
// Test helpers: build .zip files (also deliberately broken ones) and small images for mod tests.
// All sample data is fictional ("Sample Mod FC").
const zlib=require('node:zlib');
let table;
function crc32(buf){
 if(!table){table=new Int32Array(256);for(let n=0;n<256;n++){let c=n;for(let k=0;k<8;k++)c=c&1?0xedb88320^(c>>>1):c>>>1;table[n]=c;}}
 let c=-1;for(let i=0;i<buf.length;i++)c=table[(c^buf[i])&0xff]^(c>>>8);return (c^-1)>>>0;
}
/** entries: [{name, data, method=8, mode, flags, usize, crc, made}] → Buffer */
function zip(entries,{comment='',trailing=Buffer.alloc(0)}={}){
 const locals=[],central=[];let offset=0;
 for(const e of entries){
  const data=Buffer.isBuffer(e.data)?e.data:Buffer.from(e.data??'');
  const method=e.method??8,packed=method===8?zlib.deflateRawSync(data):data,name=Buffer.from(e.name);
  const crc=e.crc??crc32(data),usize=e.usize??data.length,flags=e.flags??0x800;
  const local=Buffer.alloc(30);local.writeUInt32LE(0x04034b50,0);local.writeUInt16LE(20,4);local.writeUInt16LE(flags,6);local.writeUInt16LE(method,8);
  local.writeUInt32LE(crc,14);local.writeUInt32LE(packed.length,18);local.writeUInt32LE(usize,22);local.writeUInt16LE(name.length,26);
  locals.push(local,name,packed);
  const c=Buffer.alloc(46);c.writeUInt32LE(0x02014b50,0);c.writeUInt16LE(((e.made??3)<<8)|20,4);c.writeUInt16LE(20,6);c.writeUInt16LE(flags,8);c.writeUInt16LE(method,10);
  c.writeUInt32LE(crc,16);c.writeUInt32LE(packed.length,20);c.writeUInt32LE(usize,24);c.writeUInt16LE(name.length,28);
  c.writeUInt32LE(((e.mode??0o100644)<<16)>>>0,38);c.writeUInt32LE(offset,42);
  central.push(c,name);offset+=30+name.length+packed.length;
 }
 const cd=Buffer.concat(central),end=Buffer.alloc(22),note=Buffer.from(comment);
 end.writeUInt32LE(0x06054b50,0);end.writeUInt16LE(entries.length,8);end.writeUInt16LE(entries.length,10);end.writeUInt32LE(cd.length,12);end.writeUInt32LE(offset,16);end.writeUInt16LE(note.length,20);
 return Buffer.concat([...locals,cd,end,note,trailing]);
}
/** A valid PNG of one colour. */
function png(width=8,height=8,rgb=[200,30,60]){
 const chunk=(type,data)=>{const b=Buffer.alloc(8+data.length+4);b.writeUInt32BE(data.length,0);b.write(type,4,'latin1');data.copy(b,8);b.writeUInt32BE(crc32(Buffer.concat([Buffer.from(type,'latin1'),data])),8+data.length);return b;};
 const ihdr=Buffer.alloc(13);ihdr.writeUInt32BE(width,0);ihdr.writeUInt32BE(height,4);ihdr[8]=8;ihdr[9]=2;
 const row=Buffer.alloc(1+width*3);for(let x=0;x<width;x++)row.set(rgb,1+x*3);
 const raw=Buffer.concat(Array.from({length:height},()=>row));
 return Buffer.concat([Buffer.from([0x89,0x50,0x4e,0x47,0x0d,0x0a,0x1a,0x0a]),chunk('IHDR',ihdr),chunk('IDAT',zlib.deflateSync(raw)),chunk('IEND',Buffer.alloc(0))]);
}
/** A crest-like PNG: a coloured shield on transparent pixels (RGBA), for screenshots. */
function crest(size=96,rgb=[46,160,90],ring=[250,220,60]){
 const chunk=(type,data)=>{const b=Buffer.alloc(8+data.length+4);b.writeUInt32BE(data.length,0);b.write(type,4,'latin1');data.copy(b,8);b.writeUInt32BE(crc32(Buffer.concat([Buffer.from(type,'latin1'),data])),8+data.length);return b;};
 const ihdr=Buffer.alloc(13);ihdr.writeUInt32BE(size,0);ihdr.writeUInt32BE(size,4);ihdr[8]=8;ihdr[9]=6;
 const rows=[];const c=size/2;
 for(let y=0;y<size;y++){const row=Buffer.alloc(1+size*4);for(let x=0;x<size;x++){const d=Math.hypot(x-c,y-c),i=1+x*4;
  if(d<c*0.92){const col=d>c*0.78?ring:(Math.abs(x-c)<size*0.08||Math.abs(y-c)<size*0.08)?ring:rgb;row[i]=col[0];row[i+1]=col[1];row[i+2]=col[2];row[i+3]=255;}}rows.push(row);}
 return Buffer.concat([Buffer.from([0x89,0x50,0x4e,0x47,0x0d,0x0a,0x1a,0x0a]),chunk('IHDR',ihdr),chunk('IDAT',zlib.deflateSync(Buffer.concat(rows))),chunk('IEND',Buffer.alloc(0))]);
}
/** Header-only WebP (VP8L) and JPEG files with the given size: enough for the type and size checks. */
function webp(w=16,h=16){const b=Buffer.alloc(30);b.write('RIFF',0,'latin1');b.writeUInt32LE(22,4);b.write('WEBP',8,'latin1');b.write('VP8L',12,'latin1');b.writeUInt32LE(10,16);b[20]=0x2f;b.writeUInt32LE(((w-1)&0x3fff)|(((h-1)&0x3fff)<<14),21);return b;}
function jpeg(w=16,h=16){return Buffer.from([0xff,0xd8,0xff,0xc0,0x00,0x11,0x08,h>>8,h&255,w>>8,w&255,0x03,1,0x22,0,2,0x11,1,3,0x11,1,0xff,0xd9]);}
/** A fictional sample mod for a game: renames one club and replaces its crest. */
function sampleMod({game='touchline-manager',club,person,id='sample-mod-fc',version='1.0.0',name='Sample Mod FC',extra={}}={}){
 const target={clubs:{[club]:{name,short:'Sample Mod',abbr:'SMF',crest:'assets/crests/sample-mod-fc.png',names:{'ko-KR':'샘플 모드 FC'}}}};
 if(person)target.people={[person]:{name:'Alex Placeholder',short:'A. Placeholder'}};
 const manifest={format:'lucid-mod',schema:1,id,name:'Sample Mod Pack',version,author:'Sample Author',description:'Fictional test data.',license:'CC0-1.0',priority:0,permissions:['names','images'],games:{[game]:{...target,...extra}}};
 return {manifest,files:{'mod.json':JSON.stringify(manifest,null,1),'assets/crests/sample-mod-fc.png':crest(),'README.txt':'Fictional sample mod for tests.\n'}};
}
function zipOf(files,opts){return zip(Object.entries(files).map(([name,data])=>({name,data:typeof data==='string'?Buffer.from(data):data})),opts);}
module.exports={zip,zipOf,png,crest,webp,jpeg,crc32,sampleMod};
