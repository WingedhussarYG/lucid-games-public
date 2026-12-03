// Visual review sheets use the same composition function as the actual port.
const fs=require('node:fs'),path=require('node:path'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const {HARBOR_ARTWORK:art,harborArtwork}=require('../lib/harbor-artwork.ts');
const {SHIP_IDENTITIES:roster}=require('../lib/catalog-data.ts');
const {drawHarbor}=require('../lib/harbor-compositor.ts');
const {Canvas,Image,loadImage}=require(process.argv[2]);
const root=path.resolve(__dirname,'..'),out=process.argv[3];
const save=(canvas,file)=>fs.writeFileSync(file,canvas.toBufferSync?canvas.toBufferSync('png'):canvas.toBuffer('image/png'));
const rasterise=surface=>{if(!surface.toBufferSync)return surface;const image=new Image();image.src=surface.toBufferSync('png');return image;};
async function main(){
 fs.mkdirSync(out,{recursive:true});const backgrounds=new Map(),groups=new Map(),ports=Object.keys(art.ports);
 const image=async src=>loadImage(root+'/public'+src);
 for(const ship of roster){if(!art.atlases[art.ships[ship.id].atlas].src.includes('/harbor-v23/'))continue;const key=ship.era+'-'+ship.classId;if(!groups.has(key))groups.set(key,[]);groups.get(key).push(ship);}
 for(const [group,ships]of groups){
  const tileW=520,tileH=322,sheet=new Canvas(tileW*4,tileH*Math.ceil(ships.length/4)),ctx=sheet.getContext('2d');
  ctx.fillStyle='#0a1823';ctx.fillRect(0,0,sheet.width,sheet.height);
  for(let i=0;i<ships.length;i++){
   const ship=ships[i],port=ports[(i*7)%ports.length],scene=harborArtwork(ship.id,port);
   if(!backgrounds.has(scene.port.src))backgrounds.set(scene.port.src,await image(scene.port.src));
   const sprite=await image(scene.atlas.src),background=backgrounds.get(scene.port.src);
   const cell=new Canvas(tileW,292),c=cell.getContext('2d');
   drawHarbor(c,background,sprite,scene,tileW,292,(w,h)=>new Canvas(w,h),rasterise);
   const x=i%4*tileW,y=Math.floor(i/4)*tileH;ctx.drawImage(cell,x,y);
   ctx.fillStyle='#ebdbc0';ctx.font='14px sans-serif';ctx.fillText(`${ship.id} ${ship.english} / ${port}`,x+8,y+313,tileW-16);
   if(ship.tier===1||ship.tier===20){
    const full=new Canvas(1100,620);drawHarbor(full.getContext('2d'),background,sprite,scene,1100,620,(w,h)=>new Canvas(w,h),rasterise);
    save(full,path.join(out,ship.id+'-'+port+'.png'));
   }
  }
  save(sheet,path.join(out,group+'-review.png'));
 }
 console.log(JSON.stringify({reviewedShips:[...groups.values()].reduce((n,s)=>n+s.length,0),groups:groups.size,output:out}));
}
main().catch(error=>{console.error(error);process.exitCode=1;});
