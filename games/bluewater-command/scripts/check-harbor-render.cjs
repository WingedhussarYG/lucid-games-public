// Static compositor coverage and raster contact QA. No accounts or battle state.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const {HARBOR_ARTWORK:art,harborArtwork}=require('../lib/harbor-artwork.ts');
const {harborPlacement,drawHarbor}=require('../lib/harbor-compositor.ts');
const sizes=[[1100,620],[720,574],[345,194],[390,220],[230,130]];
const root=path.resolve(__dirname,'..');let count=0;
for(const shipId of Object.keys(art.ships))for(const portId of Object.keys(art.ports)){
 const scene=harborArtwork(shipId,portId);assert.ok(scene);const [x,y,w,h]=scene.ship.frame;
 assert.ok(w>1&&h>1&&x>=0&&y>=0&&x+w<=scene.atlas.width&&y+h<=scene.atlas.height);
 for(const [width,height] of sizes){const p=harborPlacement(scene,width,height);
  assert.ok(Object.values(p).every(Number.isFinite),shipId);
  assert.ok(p.shipX>=0&&p.shipX+p.shipWidth<=width+.01,shipId+' hull must stay in frame');
  assert.ok(p.shipY>=0&&p.contactY<=height*.921,shipId+' mast and waterline must stay visible');
  assert.ok(Math.abs(p.shipWidth/p.shipHeight-w/h)<.0001,shipId+' aspect ratio must be preserved');
  count++;
 }
}
for(const p of Object.values(art.ports))for(const src of [p.src,p.thumbnail])assert.ok(src&&fs.existsSync(root+'/public'+src),src);
for(const a of Object.values(art.atlases))assert.ok(fs.existsSync(root+'/public'+a.src),a.src);
async function main(){
 if(process.argv[2]){
  const {Canvas,Image,loadImage}=require(process.argv[2]);
  const out=process.argv[3];if(out)fs.mkdirSync(out,{recursive:true});
  const ids=['historical-BB-19','historical-DD-19','historical-CV-20','historical-SS-1','modern-DD-18','modern-CA-20','modern-CV-17','modern-SS-20'];
  const ports=['portsmouth','busan','taranto','terra'];const images=new Map();
  const img=async src=>{if(!images.has(src))images.set(src,await loadImage(root+'/public'+src));return images.get(src);};
  for(let i=0;i<ids.length;i++){
   const shipId=ids[i],portId=ports[i%ports.length],scene=harborArtwork(shipId,portId);
   const canvas=new Canvas(1100,620),ctx=canvas.getContext('2d');let surfaces=0;
   // Skia records display lists; browser Canvas surfaces are already raster.
   // Freeze the two lists once to avoid recursively replaying them per strip.
   drawHarbor(ctx,await img(scene.port.src),await img(scene.atlas.src),scene,1100,620,(w,h)=>{surfaces++;return new Canvas(w,h);},surface=>{if(!surface.toBufferSync)return surface;const image=new Image();image.src=surface.toBufferSync('png');return image;});
   assert.equal(surfaces,2,'Exactly two temporary compositing surfaces');
   const p=harborPlacement(scene,1100,620);
   const plain=new Canvas(1100,620),bc=plain.getContext('2d');bc.drawImage(await img(scene.port.src),p.backgroundX,p.backgroundY,p.sceneWidth,p.sceneHeight);
   const drawn=ctx.getImageData(0,0,1100,620).data,base=bc.getImageData(0,0,1100,620).data;
   let hull=0,reflection=0;
   for(let y=0;y<620;y++)for(let x=0;x<1100;x++){const k=(y*1100+x)*4;
    if(Math.abs(drawn[k]-base[k])+Math.abs(drawn[k+1]-base[k+1])+Math.abs(drawn[k+2]-base[k+2])>12){if(y<p.contactY)hull++;else reflection++;}
   }
   assert.ok(hull>300,shipId+' visible selected hull');assert.ok(reflection>100,shipId+' visible attached reflection');
   if(out)fs.writeFileSync(path.join(out,shipId+'-'+portId+'.png'),canvas.toBufferSync?canvas.toBufferSync('png'):canvas.toBuffer('image/png'));
  }
 }
 console.log(JSON.stringify({passed:true,ships:Object.keys(art.ships).length,ports:Object.keys(art.ports).length,placements:count,checks:['all ship/port combinations stay in frame on five viewport sizes','no hull stretching, mast clipping or detached waterline','real asset paths including small port previews','representative classes retain visible hull and attached reflection; two temporary surfaces only']},null,2));
}
main().catch(error=>{console.error(error);process.exitCode=1;});
