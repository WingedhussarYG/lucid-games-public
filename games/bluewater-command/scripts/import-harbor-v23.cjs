// Extract image-generated vessel paintings without synthesising hull geometry.
// node scripts/import-harbor-v23.cjs <asset-root> <sharp-module> [--partial]
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto');
const sharp=require(process.argv[3]||'sharp');
const root=path.resolve(__dirname,'..'),inputRoot=process.argv[2];
const artFile=path.join(root,'lib/harbor-artwork-data.json');
const art=JSON.parse(fs.readFileSync(artFile));
const roster=JSON.parse(fs.readFileSync(path.join(inputRoot,'roster.json')));
const partial=process.argv.includes('--partial');
const folderByClass={BB:'BB-FF',FF:'BB-FF',DD:'DD',CA:'CA',CV:'CV',SS:'SS'};
const sha=bytes=>crypto.createHash('sha256').update(bytes).digest('hex');
const docs=path.join(root,'docs/harbor-ships-v23');
const auditFile=path.join(docs,'integration.json');
const prior=fs.existsSync(auditFile)?JSON.parse(fs.readFileSync(auditFile)):{sheets:[]};
const extractorVersion=2;
const audit=new Map(prior.extractorVersion===extractorVersion?prior.sheets.map(s=>[s.sheet,s]):[]);
const median=values=>{const a=values.slice().sort((x,y)=>x-y);return a[Math.floor(a.length/2)];};
// Generated rows can overlap in y while their silhouettes remain separate.
// Label connected silhouettes rather than cutting antennae at a fixed row.
function separateShips(data,W,H){
 const N=W*H,queue=new Int32Array(N);let accepted;
 for(const threshold of [64,128,192,224]){
  const labels=new Int32Array(N),parts=[];let label=0;
  for(let p=0;p<N;p++)if(!labels[p]&&data[p*4+3]>threshold){
   label++;let head=0,tail=1,area=0,sumY=0;queue[0]=p;labels[p]=label;
   while(head<tail){const q=queue[head++],x=q%W,y=Math.floor(q/W);area++;sumY+=y;
    for(let dy=-1;dy<=1;dy++)for(let dx=-1;dx<=1;dx++){
     if(!dx&&!dy)continue;const xx=x+dx,yy=y+dy;if(xx<0||xx>=W||yy<0||yy>=H)continue;
     const next=yy*W+xx;if(!labels[next]&&data[next*4+3]>threshold){labels[next]=label;queue[tail++]=next;}
    }
   }
   parts.push({label,area,centreY:sumY/area});
  }
  parts.sort((a,b)=>b.area-a.area);
  if(parts.length>=4&&parts[3].area>2500&&parts[3].area>parts[0].area*.1&&(!parts[4]||parts[4].area<parts[3].area*.2)){
   accepted={labels,parts:parts.slice(0,4).sort((a,b)=>a.centreY-b.centreY),threshold};break;
  }
 }
 if(!accepted)throw new Error('Could not isolate exactly four whole vessel silhouettes');
 const {labels,parts,threshold}=accepted,owner=new Uint8Array(N),ids=new Map(parts.map((p,i)=>[p.label,i+1]));
 let head=0,tail=0;
 for(let p=0;p<N;p++){const id=ids.get(labels[p]);if(id){owner[p]=id;queue[tail++]=p;}}
 // Assign antialiased edges and detached thin rigging to the closest ship.
 while(head<tail){const p=queue[head++],x=p%W,y=Math.floor(p/W),id=owner[p];
  for(const next of [x>0?p-1:-1,x<W-1?p+1:-1,y>0?p-W:-1,y<H-1?p+W:-1])if(next>=0&&!owner[next]){owner[next]=id;queue[tail++]=next;}
 }
 return {owner,parts,threshold};
}
function presentationWidth(ship){
 if(ship.era==='modern')return Math.round((35+ship.lengthM*.158)*100)/100;
 const [low,high]={BB:[73,87],CA:[60,79],DD:[48,64],CV:[64,86],SS:[26,44]}[ship.classId];
 return Math.round((low+(high-low)*(ship.tier-1)/19)*100)/100;
}
async function main(){
 fs.mkdirSync(path.join(root,'public/art/ships/harbor-v23'),{recursive:true});
 fs.mkdirSync(docs,{recursive:true});
 let imported=0;
 for(const era of ['historical','modern'])for(const type of era==='historical'?['BB','DD','CA','CV','SS']:['DD','FF','CA','CV','SS'])for(const start of [1,5,9,13,17]){
  const stem=`${era}-${type}-${String(start).padStart(2,'0')}-${String(start+3).padStart(2,'0')}`;
  const input=path.join(inputRoot,folderByClass[type],stem+'.png');
  if(!fs.existsSync(input)){if(partial)continue;throw new Error('Missing accepted sheet: '+stem);}
  const bytes=fs.readFileSync(input),digest=sha(bytes);
  if(audit.get(stem)?.sha256===digest){imported+=4;continue;}
  const {data,info}=await sharp(bytes).ensureAlpha().raw().toBuffer({resolveWithObject:true});
  const W=info.width,H=info.height;
  let separation;
  try{separation=separateShips(data,W,H);}catch(error){
   if(partial){console.warn(stem+': '+error.message);continue;}
   throw new Error(stem+': '+error.message);
  }
  const {owner,parts,threshold}=separation;
  const record={sheet:stem,sha256:digest,dimensions:[W,H],segmentation:{threshold,parts},ships:[]};
  for(let row=0;row<4;row++){
   const id=`${era}-${type}-${start+row}`,ship=roster.find(s=>s.id===id);
   const y0=0,y1=H,alpha=(x,y)=>owner[y*W+x]===row+1?data[(y*W+x)*4+3]:0;
   let left=W,right=-1,top=y1,bottom=-1;
   for(let y=y0;y<y1;y++)for(let x=0;x<W;x++)if(alpha(x,y)>96){left=Math.min(left,x);right=Math.max(right,x);top=Math.min(top,y);bottom=Math.max(bottom,y);}
   if(right-left<250||bottom-top<15)throw new Error('Invalid vessel cell '+id);
   const solidBounds=[left,top,right-left+1,bottom-top+1];
   left=Math.max(0,left-4);right=Math.min(W-1,right+4);top=Math.max(y0,top-4);bottom=Math.min(y1-1,bottom+3);
   const width=right-left+1,height=bottom-top+1;
   // Follow the generated lower silhouette at each x, including perspective.
   // Empty endpoints inherit the nearest solid hull point.
   const feet=[];
   for(let i=0;i<65;i++){
    const x=Math.round(left+(width-1)*i/64);let foot=null;
    for(let y=bottom;y>=top;y--){let solid=0;for(let dx=-2;dx<=2;dx++)if(x+dx>=0&&x+dx<W&&alpha(x+dx,y)>96)solid++;
     if(solid>=3){foot=y+1;break;}
    }
    feet.push(foot);
   }
   for(let i=0;i<feet.length;i++)if(feet[i]===null){let distance=1;while(distance<feet.length){const value=feet[i-distance]??feet[i+distance];if(value!=null){feet[i]=value;break;}distance++;}}
   // Flight-deck overhangs and projecting guns are not water contact points.
   // Extend the central keel plane underneath such elevated extremities.
   const slopes=[];for(let i=10;i<=54;i++)for(let j=i+8;j<=54;j++)slopes.push((feet[j]-feet[i])/(j-i));
   const slope=median(slopes),intercept=median(feet.slice(10,55).map((y,i)=>y-slope*(i+10)));
   const profile=feet.map((y,i)=>Math.round(Math.min(99.8,Math.max(1,(Math.max(y,slope*i+intercept-height*.025)-top)/height*100))*100)/100);
   const waterline=Math.max(...profile);
   const src=`/art/ships/harbor-v23/${id}.webp`;
   const crop=Buffer.alloc(width*height*4);
   for(let y=0;y<height;y++)for(let x=0;x<width;x++){
    const from=((y+top)*W+x+left)*4,to=(y*width+x)*4;
    crop[to]=data[from];crop[to+1]=data[from+1];crop[to+2]=data[from+2];crop[to+3]=alpha(x+left,y+top);
   }
   await sharp(crop,{raw:{width,height,channels:4}}).webp({quality:94,alphaQuality:100,effort:5}).toFile(root+'/public'+src);
   const key='harbor-v23-'+id;
   art.atlases[key]={src,width,height};
   art.ships[id]={atlas:key,frame:[0,0,width,height],waterline,widthPercent:presentationWidth(ship),waterlineProfile:profile};
   record.ships.push({id,name:ship.english,crop:[left,top,width,height],solidBounds,waterline,path:src});
  }
  audit.set(stem,record);imported+=4;
 }
 const used=new Set(Object.values(art.ships).map(s=>s.atlas));for(const name of Object.keys(art.atlases))if(!used.has(name))delete art.atlases[name];
 fs.writeFileSync(artFile,JSON.stringify(art,null,2)+'\n');
 fs.writeFileSync(auditFile,JSON.stringify({extractorVersion,generation:'Built-in image_gen; restored backgrounds are references, never repainted; original generated alpha retained',sheets:[...audit.values()]},null,2)+'\n');
 console.log(JSON.stringify({imported,complete:imported===200,sheets:audit.size}));
}
main().catch(error=>{console.error(error);process.exitCode=1;});
