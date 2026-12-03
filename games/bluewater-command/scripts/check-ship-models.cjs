// Visual geometry invariants. Optional native Canvas QA: pass a Canvas module path.
const assert=require('node:assert/strict'),fs=require('node:fs'),crypto=require('node:crypto'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const {CATALOG}=require('../lib/catalog.server.ts'),{shipGeometry}=require('../lib/ship-geometry.ts'),{shipMesh,turretMesh}=require('../lib/ship-mesh.ts');
const checks=[],dimensions=JSON.stringify(CATALOG.map(shipGeometry)),shapes=new Set();
for(const ship of CATALOG){
 let previous=0;
 for(const detail of [0,1,2]){
  const mesh=shipMesh(ship,detail),count=mesh.surfaces.length+mesh.seams.length;
  assert.ok(count>=previous,ship.id+' detail must not remove core features');previous=count;
  for(const aim of [undefined,0,Math.PI,-Math.PI/2]){
   const guns=turretMesh(ship,mesh.turrets,aim,detail);
   for(const part of [...mesh.surfaces,...mesh.seams,...guns.surfaces,...guns.seams]){
    assert.ok(Number.isFinite(part.layer));
    for(const p of part.points)assert.ok(p.length===3&&p.every(Number.isFinite)&&Math.abs(p[0])<75&&Math.abs(p[1])<40&&p[2]>=0&&p[2]<65,ship.id+' bounded finite vertex');
    if(part.normal)assert.ok(Math.hypot(...part.normal)>.99,ship.id+' nondegenerate face');
   }
  }
  if(detail===2)shapes.add(crypto.createHash('sha256').update(JSON.stringify({mesh,length:shipGeometry(ship).length})).digest('hex'));
 }
}
assert.equal(shapes.size,200);assert.equal(JSON.stringify(CATALOG.map(shipGeometry)),dimensions);
const named=n=>CATALOG.find(s=>s.english===n&&s.era==='historical');
assert.deepEqual(shipMesh(named('Iowa'),2).turrets.map(t=>t.barrels),[3,3,3]);
assert.deepEqual(shipMesh(named('Richelieu'),2).turrets.map(t=>t.barrels),[4,4]);
assert.ok(shipMesh(named('Nelson'),2).turrets.every(t=>t.x>0));
checks.push('all 200 ships, three detail levels and four aim angles: finite bounded nondegenerate geometry','200 distinct scaled models; shared collision dimensions unchanged','Iowa triple, Richelieu quadruple and Nelson forward batteries preserved');
if(process.argv[2]){
 const {createCanvas}=require(process.argv[2]),allocated=[];
 global.OffscreenCanvas=class {constructor(w,h){const c=createCanvas(w,h);allocated.push(c);return c;}};
 const {drawQuarterHull}=require('../lib/ship-quarter.ts');
 const target=createCanvas(760,760),ctx=target.getContext('2d'),ship=named('Iowa');
 const draw=(s,heading=0,aim=0,scale=2,extra={})=>{ctx.resetTransform();ctx.clearRect(0,0,760,760);ctx.translate(380,410);ctx.scale(scale,scale);const before=ctx.getTransform();drawQuarterHull(ctx,s,heading,{aim,time:1,screenLength:shipGeometry(s).length*scale,...extra});const after=ctx.getTransform();assert.deepEqual([after.a,after.b,after.c,after.d,after.e,after.f],[before.a,before.b,before.c,before.d,before.e,before.f]);};
 const hash=()=>crypto.createHash('sha256').update(ctx.getImageData(0,0,760,760).data).digest('hex');
 draw(ship);assert.equal(allocated.length,0);draw(ship);const initial=hash(),a=allocated.length;draw(ship);assert.equal(hash(),initial);assert.equal(allocated.length,a);
 draw(ship,.6);assert.notEqual(hash(),initial);assert.equal(allocated.length,a);draw(ship,.6);assert.equal(allocated.length,a+1);
 draw(ship,0,1.3);assert.notEqual(hash(),initial);draw(ship,0,1.3);assert.equal(allocated.length,a+2);
 draw(ship,0,0,2,{dead:true});assert.notEqual(hash(),initial);
 draw(ship,0,0,2,{ghost:true});assert.notEqual(hash(),initial);draw(ship,0,0,2,{ghost:true});const spectral=hash();draw(ship);assert.equal(hash(),initial);draw(ship,0,0,2,{ghost:true});assert.equal(hash(),spectral);
 const carrier=CATALOG.find(s=>s.english==='Queen Elizabeth'&&s.era==='modern');draw(carrier);draw(carrier);const cv=hash(),allocatedBefore=allocated.length;draw(carrier,0,2);assert.equal(hash(),cv);assert.equal(allocated.length,allocatedBefore);
 for(const s of CATALOG)for(const angle of [0,1.1,2.7,4.5]){draw(s,angle,-.4,2);const pixels=ctx.getImageData(0,0,760,760).data;let n=0;for(let i=3;i<pixels.length;i+=4)if(pixels[i]>20)n++;assert.ok(n>150,s.id+' visible hull at '+angle);assert.ok(n<80000,s.id+' projected footprint');}
 const memory=()=>allocated.reduce((n,c)=>n+(c.width>1?c.width*c.height*4:0),0);
 for(let i=0;i<60;i++){draw(CATALOG[(i*7)%200],i*.127,i*.36,6);draw(CATALOG[(i*7)%200],i*.127,i*.36,6);assert.ok(memory()<=16*1024*1024);assert.ok(allocated.filter(c=>c.width>1).length<=48);}
 const beforeTurning=allocated.length;for(let i=0;i<90;i++)draw(ship,4.33+i*.012,1.732,2.5);assert.equal(allocated.length,beforeTurning);
 draw(ship,0,0,.45);draw(ship,0,0,1);draw(ship,0,0,3);
 // No-OffscreenCanvas environments still draw from the same mesh without crashing.
 delete global.OffscreenCanvas;draw(ship,2.812,2.317,1.5);
 checks.push('spectral palette has a separate reusable cache and leaves normal ship colors unchanged','800 raster poses show visible bounded ships in both eras','pose reuse, aim/heading/death invalidation, carrier aim reuse, Canvas state restoration and fallback','raster cache remains below 16 MiB / 48 entries across 60 high-resolution poses','90 continuous turns allocate no throwaway Canvas buffers');
}
console.log(JSON.stringify({passed:true,checks},null,2));
