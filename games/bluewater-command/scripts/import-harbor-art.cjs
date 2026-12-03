// Production extraction of generated PNG sheets; no generated geometry or paint.
// Usage: node scripts/import-harbor-art.cjs <asset-root> <sharp-module-path>
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto'),ts=require('typescript');
require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const sharp=require(process.argv[3]||'sharp'),assetRoot=process.argv[2];
if(!assetRoot)throw new Error('Supply the generated asset directory');
const root=path.resolve(__dirname,'..'),artPath=root+'/lib/harbor-artwork-data.json',art=JSON.parse(fs.readFileSync(artPath));
const modern=require('../lib/modern-roster.json'),{SHIP_IDENTITIES}=require('../lib/catalog-data.ts');
const modernManifest=JSON.parse(fs.readFileSync(path.join(assetRoot,'ships-modern','manifest.json')));
const drafts=new Map(modernManifest.atlases.flatMap(a=>a.cellOrder.filter(s=>s.suggestedSurfacedWaterline).map(s=>[s.shipId,s.suggestedSurfacedWaterline])));
const inventory=[];
function sizeOf(ship){
 if(ship.era==='modern')return Math.round((35+modern.find(s=>s.id===ship.id).lengthM*.158)*100)/100;
 const [lo,hi]={BB:[73,87],CA:[60,79],DD:[48,64],CV:[64,86],SS:[26,44]}[ship.classId];
 return Math.round((lo+(hi-lo)*(ship.tier-1)/19)*100)/100;
}
async function main(){
 fs.mkdirSync(root+'/public/art/ships/real-v22',{recursive:true});
 for(const era of ['historical','modern'])for(const type of era==='historical'?['BB','DD','CA','CV','SS']:['DD','FF','CA','CV','SS'])for(const start of [1,11]){
  const stem=`${era}-${type}-${String(start).padStart(2,'0')}-${start+9}`;
  const input=path.join(assetRoot,'ships-'+era,stem+'.png');if(!fs.existsSync(input))continue;
  const bytes=fs.readFileSync(input),{data,info}=await sharp(bytes).ensureAlpha().raw().toBuffer({resolveWithObject:true});
  const W=info.width,H=info.height,channels=info.channels;
  const alpha=(x,y)=>data[(y*W+x)*channels+3];
  let columnSplit=Math.round(W/2),columnScore=Infinity;
  for(let x=Math.round(W*.47);x<=W*.53;x++){
   let count=0;for(let y=0;y<H;y++)for(let dx=-1;dx<=1;dx++)if(alpha(x+dx,y)>96)count++;
   const score=count/3+Math.abs(x-W/2)*.01;
   if(score<columnScore){columnScore=score;columnSplit=x;}
  }
  const columnBounds=[0,columnSplit,W],cuts=[];
  for(let col=0;col<2;col++){
   const lo=columnBounds[col],hi=columnBounds[col+1],counts=[];
   for(let y=0;y<H;y++){let n=0;for(let x=lo;x<hi;x++)if(alpha(x,y)>96)n++;counts.push(n);}
   const split=[0];
   // Generated sheets do not honour equal row heights. Cut in the empty gap
   // nearest each nominal separator, independently for the two columns.
   for(let row=1;row<5;row++){
    const target=H*row/5;let min=Infinity,best=Math.round(target);
    for(let y=Math.max(split.at(-1)+50,Math.round(target-H*.08));y<Math.min(H-20,target+H*.08);y++){
     let score=0;for(let dy=-3;dy<=3;dy++)score+=counts[y+dy]||0;
     score=score/7+Math.abs(y-target)*.045;
     if(score<min){min=score;best=y;}
    }
    split.push(best);
   }
   split.push(H);cuts.push(split);
  }
  const output={sheet:stem,sha256:crypto.createHash('sha256').update(bytes).digest('hex'),dimensions:[W,H],columnSplit,cuts,ships:[]};
  for(let index=0;index<10;index++){
   const col=index%2,row=Math.floor(index/2),id=`${era}-${type}-${start+index}`,identity=SHIP_IDENTITIES.find(s=>s.id===id);
   const x0=columnBounds[col],x1=columnBounds[col+1],y0=cuts[col][row],y1=cuts[col][row+1];
   let left=x1,right=x0,top=y1,bottom=y0,maxCount=0;const counts=[];
   for(let y=y0;y<y1;y++){let count=0;for(let x=x0;x<x1;x++)if(alpha(x,y)>96){count++;left=Math.min(left,x);right=Math.max(right,x);top=Math.min(top,y);bottom=Math.max(bottom,y);}counts[y]=count;maxCount=Math.max(maxCount,count);}
   if(right-left<150||bottom-top<12)throw new Error('Missing or invalid ship cell '+id);
   // Last substantial hull row is the physical waterline. Keep only a tiny AA
   // margin beneath it, so every ship meets its own reflection without a gap.
   let baseline=bottom;
   for(let y=bottom;y>=Math.max(top,bottom-(bottom-top)*.35);y--)if(counts[y]>=maxCount*.42){baseline=y+1;break;}
   left=Math.max(x0,left-3);right=Math.min(x1-1,right+3);top=Math.max(y0,top-3);bottom=Math.min(y1-1,Math.max(baseline+2,bottom));
   const width=right-left+1,height=bottom-top+1,src='/art/ships/real-v22/'+id+'.webp';
   await sharp(bytes).extract({left,top,width,height}).webp({quality:94,alphaQuality:100,effort:5}).toFile(root+'/public'+src);
   const key='real-v22-'+id;
   art.atlases[key]={src,width,height};
   let profile=[];
   for(let i=0;i<33;i++){
    const px=Math.round(left+(width-1)*i/32);let foot=baseline;
    for(let y=bottom;y>=baseline-height*.25;y--){
     let solid=0;for(let dx=-2;dx<=2;dx++)if(px+dx>=x0&&px+dx<x1&&alpha(px+dx,y)>96)solid++;
     if(solid>=2){foot=y+1;break;}
    }
    profile.push(Math.round((foot-top)/height*10000)/100);
   }
   profile[0]=profile[1];profile[32]=profile[31];
   const draft=drafts.get(id);
   if(draft){
    const {slope,intercept}=draft.lineEquationAtlasCoordinates;
    profile=profile.map((_,i)=>Math.round(Math.max(1,Math.min(99.8,(slope*(left+(width-1)*i/32)+intercept-top)/height*100))*100)/100);
   }
   const waterline=draft?Math.max(...profile):Math.min(99.8,Math.round((baseline-top)/height*100000)/1000);
   art.ships[id]={atlas:key,frame:[0,0,width,height],waterline,widthPercent:sizeOf(identity),waterlineProfile:profile};
   output.ships.push({id,name:identity.english,crop:[left,top,width,height],sourceWaterline:baseline,waterline:art.ships[id].waterline,widthPercent:art.ships[id].widthPercent,path:src,...(draft?{surfacedWaterline:draft.lineEquationAtlasCoordinates}:{})});
  }
  inventory.push(output);
 }
 const used=new Set(Object.values(art.ships).map(s=>s.atlas));for(const name of Object.keys(art.atlases))if(!used.has(name))delete art.atlases[name];
 fs.writeFileSync(artPath,JSON.stringify(art,null,2)+'\n');
 fs.mkdirSync(root+'/docs/harbor-realism-v22',{recursive:true});
 fs.writeFileSync(root+'/docs/harbor-realism-v22/integration.json',JSON.stringify({generation:'built-in image_gen; original alpha retained',sheets:inventory},null,2)+'\n');
 console.log(JSON.stringify({sheets:inventory.length,ships:inventory.length*10,atlases:Object.keys(art.atlases).length}));
}
main().catch(e=>{console.error(e);process.exitCode=1;});
