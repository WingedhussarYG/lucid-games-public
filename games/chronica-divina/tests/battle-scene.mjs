import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,mkdtempSync,rmSync,mkdirSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {pathToFileURL} from 'node:url';
import ts from 'typescript';
const tmp=mkdtempSync(join(tmpdir(),'chronica-battle-'));
for(const name of ['ships','battle-scene'])writeFileSync(join(tmp,name+'.mjs'),ts.transpileModule(readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w-]+)['"]/g,"from './$1.mjs'"));
const B=await import(pathToFileURL(join(tmp,'battle-scene.mjs'))),H=await import(pathToFileURL(join(tmp,'ships.mjs')));
let passed=0;const test=(name,fn)=>{fn();passed++;console.log('PASS',name);};
const roster=(race,prefix)=>[6,8,3,5,35,47,62,81,91,98].map((hull,i)=>({id:prefix+i,hull:Math.min(hull,H.hulls.length-1),race,weapon:['laser','kinetic','missile','sonic'][i%4],flagship:i===3}));
const scene={sides:[{id:'blue',color:'#83e0d1',units:roster(12,'a')},{id:'red',color:'#ef9b9b',units:roster(4,'b')}],orbital:true,battery:{weapon:'sonic',level:5},salvo:true,progress:.5};
try{
 test('all hull classes follow deterministic, bounded 2D paths in duel and ten-way layouts',()=>{
  for(const hull of H.hulls)for(const count of [1,5,10])for(const sideCount of [2,10])for(const time of [0,2.5,8,20,90,180]){
   const u={id:'test',hull:H.hulls.indexOf(hull),race:12,weapon:'laser'},p=B.battlePosition(u,count-1,count,time,sideCount-1,sideCount);
   assert.deepEqual(p,B.battlePosition(u,count-1,count,time,sideCount-1,sideCount));for(const n of Object.values(p))assert.ok(Number.isFinite(n));assert.ok(p.x>0&&p.x<1000);assert.ok(p.y>0&&p.y<520);
  }
 });
 test('all vessels render, effects stay bounded, and presentation cannot mutate battle state',()=>{
  const before=JSON.stringify(scene),calls=[];
  const ctx=new Proxy({},{get:(_,key)=>key==='createLinearGradient'||key==='createRadialGradient'?()=>({addColorStop(){}}):(...args)=>{for(const n of args)if(typeof n==='number')assert.ok(Number.isFinite(n),key);calls.push(key);},set:()=>true});
  for(const time of [0,.15,.43,.9,1.2,8,20]){let ships=0;B.renderBattleScene(ctx,scene,time,()=>{ships++;return true;});assert.equal(ships,20);}
  for(const weapon of ['laser','kinetic','missile','sonic'])for(const time of [.05,.2,.5,1])B.renderBattleScene(ctx,{...scene,shots:[{from:'a0',to:'b0',weapon,at:0,salvo:true}]},time,()=>true);
  assert.equal(JSON.stringify(scene),before);assert.ok(calls.length<50000);assert.ok(calls.includes('bezierCurveTo'));assert.ok(calls.includes('ellipse'));
 });
 if(process.env.CHRONICA_RENDER_DIR){
  const {createCanvas,loadImage}=await import(process.env.CHRONICA_CANVAS_MODULE),images=new Map();
  const sources=new Set(scene.sides.flatMap(s=>s.units.map(u=>H.vesselSprite(H.hulls[u.hull],u.race,true).src)));
  for(const src of sources)images.set(src,await loadImage(new URL('../public'+src,import.meta.url)));
  const canvas=createCanvas(1000,520),ctx=canvas.getContext('2d'),back=createCanvas(1000,520);B.paintBattleBackground(back.getContext('2d'),true);
  mkdirSync(process.env.CHRONICA_RENDER_DIR,{recursive:true});
  const paint=(context,u,x,y,heading,size)=>{B.paintAtlasVessel(context,u,x,y,heading,size,images.get(H.vesselSprite(H.hulls[u.hull],u.race,true).src));return true;};
  for(const time of [3.2,7.4]){B.renderBattleScene(ctx,scene,time,paint,back);writeFileSync(join(process.env.CHRONICA_RENDER_DIR,'battle-'+time+'.png'),canvas.toBuffer('image/png'));}
  const start=performance.now();for(let i=0;i<120;i++)B.renderBattleScene(ctx,scene,3+i/30,paint,back);
  console.log('Native Canvas diagnostic (not a browser benchmark):',((performance.now()-start)/120).toFixed(2),'ms/frame for 20 vessels');
 }
 console.log(`${passed} 2D battle presentation checks passed.`);
}finally{rmSync(tmp,{recursive:true,force:true});}
