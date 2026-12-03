import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';import {join} from 'node:path';import {pathToFileURL} from 'node:url';import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-vessel-art-'));
for(const name of ['ships','goods-art'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText);
const H=await import(pathToFileURL(join(tmp,'ships.mjs'))),cultures=[1,2,3,4,5,6,7,8,9,10,11,12,13],headers=new Map();
const G=await import(pathToFileURL(join(tmp,'goods-art.mjs')));
function webp(src){
 if(headers.has(src))return headers.get(src);
 const data=readFileSync(new URL('../public'+src,import.meta.url));
 assert.equal(data.subarray(0,4).toString(),'RIFF');assert.equal(data.subarray(8,12).toString(),'WEBP');
 for(let pos=12;pos+8<data.length;){
  const tag=data.subarray(pos,pos+4).toString(),size=data.readUInt32LE(pos+4);pos+=8;
  if(tag==='VP8L'){
   assert.equal(data[pos],0x2f);const bits=data.readUInt32LE(pos+1);
   const meta={width:(bits&0x3fff)+1,height:((bits>>>14)&0x3fff)+1,alpha:Boolean(bits&0x10000000)};
   headers.set(src,meta);return meta;
  }
  pos+=size+(size%2);
 }
 throw Error('Missing lossless WebP image chunk: '+src);
}
let passed=0;const test=(name,fn)=>{try{fn();passed++;console.log('PASS',name);}catch(e){process.exitCode=1;console.error('FAIL',name,e.stack);}};
try{
 test('every cultural hull tier maps to a valid matched 4:3 catalogue and transparent combat cell',()=>{
  for(const race of cultures){const tiles=new Set();for(const hull of H.hulls){const catalogue=H.vesselSprite(hull,race),combat=H.vesselSprite(hull,race,true);assert.notEqual(catalogue.src,combat.src);assert.match(catalogue.src,/-catalogue\.webp$/);assert.match(combat.src,/-transparent\.webp$/);assert.equal(catalogue.w/catalogue.h,4/3);for(const sprite of [catalogue,combat]){const actual=webp(sprite.src);assert.equal(actual.width,sprite.width);assert.equal(actual.height,sprite.height);assert.ok(sprite.x>=0&&sprite.y>=0&&sprite.x+sprite.w<=actual.width&&sprite.y+sprite.h<=actual.height);assert.ok(Number.isFinite(sprite.bowAngle));}assert.equal(webp(combat.src).alpha,true);assert.deepEqual([catalogue.x/catalogue.width,catalogue.y/catalogue.height,catalogue.w/catalogue.width,catalogue.h/catalogue.height],[combat.x/combat.width,combat.y/combat.height,combat.w/combat.width,combat.h/combat.height]);tiles.add(`${catalogue.x}:${catalogue.y}`);}assert.equal(tiles.size,8);}
  assert.equal(headers.size,26);
 });
 test('human and pirate hulls retain their original illustrations and navigation alignment',()=>{
  for(const race of [0,14])for(const hull of H.hulls){const catalogue=H.vesselSprite(hull,race),combat=H.vesselSprite(hull,race,true);assert.equal(catalogue.src,'/spacecraft-atlas.webp');assert.equal(combat.src,'/spacecraft-combat-atlas.png');assert.equal(combat.bowAngle,hull.category==='fortress'?90:155);}
  assert.equal(H.vesselSprite(H.hulls.find(h=>h.category==='fortress'),13,true).bowAngle,150);
 });
 test('all 84 expanded commodity illustrations resolve to valid lossless sheets and unique cells',()=>{
  const cells=new Set();for(let id=6;id<90;id++){
   const sprite=G.expandedGoodsSprite(id);assert.ok(sprite);const actual=webp(sprite.src);
   assert.equal(actual.width,sprite.width);assert.equal(actual.height,sprite.height);
   assert.ok(sprite.tile>=0&&sprite.tile<6);cells.add(sprite.src+'#'+sprite.tile);
  }
  assert.equal(cells.size,84);assert.equal(headers.size,40);
  for(const id of [-1,0,5,90,1.5])assert.equal(G.expandedGoodsSprite(id),null);
 });
 console.log(`${passed} vessel illustration integration checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
