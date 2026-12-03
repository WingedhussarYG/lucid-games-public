// Release gate: original ports restored byte-for-byte; every ship uses new art.
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto'),assert=require('node:assert/strict');
const root=path.resolve(__dirname,'..'),art=require('../lib/harbor-artwork-data.json');
const restored=require('../docs/harbor-ships-v23/restored-ports.json');
const hash=bytes=>crypto.createHash('sha256').update(bytes).digest('hex');
const read=src=>fs.readFileSync(root+'/public'+src);
const sharp=require(process.argv[2]||'sharp');
async function main(){
 assert.equal(restored.restored.length,16);
 for(const p of restored.restored){
  assert.equal(art.ports[p.id].src,p.src,p.id+' restored source');
  assert.equal(hash(read(p.src)),p.sha256,p.id+' unchanged original pixels');
  assert.equal(art.ports[p.id].waterline,p.waterline,p.id+' original berth');
 }
 assert.equal(Object.keys(art.ships).length,200);
 const unique=new Set();let bytes=0,minWidth=Infinity;
 for(const [id,ship]of Object.entries(art.ships)){
  const atlas=art.atlases[ship.atlas];
  assert.equal(atlas.src,`/art/ships/harbor-v23/${id}.webp`,id+' must use its own new painting');
  const file=read(atlas.src),sha=hash(file);assert.ok(!unique.has(sha),id+' unique illustration');unique.add(sha);bytes+=file.length;
  const {data,info}=await sharp(file).raw().toBuffer({resolveWithObject:true});
  assert.equal(info.channels,4,id+' generated transparency');
  assert.equal(info.width,atlas.width);assert.equal(info.height,atlas.height);
  assert.ok(info.width>=500&&info.height>=25,id+' adequate source detail');
  minWidth=Math.min(minWidth,info.width);
  let transparent=0,solid=0;
  for(let p=3;p<data.length;p+=4){if(data[p]===0)transparent++;if(data[p]>200)solid++;}
  assert.ok(transparent>100&&solid>1000,id+' intact transparent vessel');
  assert.equal(ship.waterlineProfile.length,65,id+' perspective waterline');
  assert.ok(ship.waterlineProfile.every(n=>Number.isFinite(n)&&n>0&&n<100));
 }
 console.log(JSON.stringify({passed:true,byteIdenticalRestoredPorts:16,newUniqueShips:unique.size,shipAssetBytes:bytes,minimumShipWidth:minWidth},null,2));
}
main().catch(error=>{console.error(error);process.exitCode=1;});
