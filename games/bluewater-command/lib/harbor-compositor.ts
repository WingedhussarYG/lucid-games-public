import type {HarborAtlas,HarborPortArt,HarborShipArt} from './harbor-artwork';

export type HarborComposition={ship:HarborShipArt;port:HarborPortArt;atlas:HarborAtlas};
type Surface={width:number;height:number;getContext:(kind:'2d',settings?:CanvasRenderingContext2DSettings)=>CanvasRenderingContext2D|null};
export type HarborSurfaceFactory=(width:number,height:number)=>Surface;
const FRAME_WIDTH=1672,FRAME_HEIGHT=941;

// One camera space for the background, hull and its reflection. The hull retains
// its aspect ratio even in narrow desktop cards; only the outer scenery crops.
export function harborPlacement(art:HarborComposition,width:number,height:number){
 const scale=Math.max(width/FRAME_WIDTH,height/FRAME_HEIGHT);
 const sceneWidth=FRAME_WIDTH*scale,sceneHeight=FRAME_HEIGHT*scale;
 const backgroundX=(width-sceneWidth)/2,backgroundY=(height-sceneHeight)*.48;
 const [, ,sourceWidth,sourceHeight]=art.ship.frame;
 const waterline=sourceHeight*art.ship.waterline/100;
 const desiredWidth=sceneWidth*art.ship.widthPercent/100;
 // The far end of an oblique hull must remain on the WATER side of the quay.
 // Anchoring the nearest bow at the old flat-profile baseline pushed the stern
 // through the quay. Reserve real foreground water for the entire keel span.
 const keel=art.ship.waterlineProfile;
 const farWaterline=keel?.length?Math.min(waterline,sourceHeight*Math.min(...keel)/100):waterline;
 const berthY=backgroundY+sceneHeight*(art.port.waterline-4.5)/100;
 const heightBound=(berthY-height*.24)*sourceWidth/Math.max(1,farWaterline);
 const keelDepth=waterline-farWaterline;
 const depthBound=keelDepth>1?(height*.92-berthY)*sourceWidth/keelDepth:Infinity;
 const shipWidth=Math.min(desiredWidth,width*.91,heightBound,depthBound);
 const shipScale=shipWidth/sourceWidth;
 const shipHeight=sourceHeight*shipScale;
 const contactY=berthY+keelDepth*shipScale;
 return {backgroundX,backgroundY,sceneWidth,sceneHeight,shipWidth,shipHeight,
  shipX:(width-shipWidth)/2,shipY:contactY-waterline*shipScale,contactY,
  sourceWaterline:waterline,shipScale};
}

type RGB=[number,number,number];
type Rope={from:[number,number];to:[number,number];sag:number};
const mix=(a:number,b:number,t:number)=>a+(b-a)*t;
const clamp=(v:number,a:number,b:number)=>v<a?a:v>b?b:v;
const smooth=(a:number,b:number,v:number)=>{const t=clamp((v-a)/(b-a),0,1);return t*t*(3-2*t);};
const luma=(r:number,g:number,b:number)=>r*.299+g*.587+b*.114;
const speck=(x:number,y:number)=>{const v=Math.sin(x*12.9898+y*78.233)*43758.5453;return v-Math.floor(v);};
const wobble=(x:number)=>Math.sin(x*.21)*.5+Math.sin(x*.083+1.7)*.8+Math.sin(x*.47+.6)*.3;

// Bollards on the painted quays, as fractions of the 1672×941 scene. Singapore's
// quay is too far away for a line, so that port has none.
const BOLLARDS:Record<string,[number,number][]>={
 portsmouth:[[.045,.613],[.076,.61],[.113,.612],[.159,.612],[.21,.612],[.262,.611]],
 'new-york':[[.087,.656],[.151,.649],[.205,.649],[.267,.651],[.325,.651]],
 busan:[[.097,.632],[.157,.616],[.218,.631],[.33,.63]],
 wilhelmshaven:[[.053,.635],[.205,.635],[.255,.635],[.318,.634]],
 rotterdam:[[.06,.646],[.125,.639],[.17,.646],[.243,.639],[.29,.637]],
 pearl:[[.225,.613],[.303,.613],[.383,.613]],
 taranto:[[.083,.624],[.157,.621],[.218,.621],[.267,.621],[.34,.621]],
 marseille:[[.02,.631],[.207,.626],[.25,.623],[.285,.623]],
 cadiz:[[.049,.586],[.243,.573],[.34,.573]],
 yokosuka:[[.069,.635],[.158,.635],[.23,.635],[.252,.634],[.32,.635]],
 istanbul:[[.08,.629],[.151,.631],[.248,.633],[.265,.631],[.34,.634]],
 bergen:[[.048,.653],[.107,.653],[.24,.656]],
 'st-petersburg':[[.023,.683],[.071,.682],[.132,.682],[.163,.684],[.21,.682],[.263,.684]],
 alexandria:[[.13,.618],[.27,.618],[.343,.618]],
 terra:[[.029,.641],[.113,.641],[.257,.641]],
};

function boxBlur(src:Float32Array,W:number,H:number,rx:number,ry:number){
 let from=src;
 if(rx>0){
  const out=new Float32Array(W*H),n=1/(2*rx+1);
  for(let y=0;y<H;y++){
   const o=y*W;let s=0;
   for(let x=-rx;x<=rx;x++)s+=from[o+clamp(x,0,W-1)];
   for(let x=0;x<W;x++){out[o+x]=s*n;s+=from[o+Math.min(W-1,x+rx+1)]-from[o+Math.max(0,x-rx)];}
  }
  from=out;
 }
 if(ry>0){
  // Whole rows at a time: the same result as column by column, without cache misses.
  const out=new Float32Array(W*H),sum=new Float32Array(W),n=1/(2*ry+1);
  for(let y=-ry;y<=ry;y++){const o=clamp(y,0,H-1)*W;for(let x=0;x<W;x++)sum[x]+=from[o+x];}
  for(let y=0;y<H;y++){
   const o=y*W,add=Math.min(H-1,y+ry+1)*W,sub=Math.max(0,y-ry)*W;
   for(let x=0;x<W;x++){out[o+x]=sum[x]*n;sum[x]+=from[add+x]-from[sub+x];}
  }
  from=out;
 }
 return from;
}

function drawRopes(ctx:CanvasRenderingContext2D,ropes:Rope[],U:number){
 ctx.save();ctx.lineCap='round';
 for(const {from,to,sag} of ropes){
  const mx=(from[0]+to[0])/2,my=(from[1]+to[1])/2+sag;
  for(const [colour,width,shift] of [['rgba(14,18,22,.85)',2.1,.5],['rgba(150,132,104,.75)',1,-.2]] as const){
   ctx.strokeStyle=colour;ctx.lineWidth=Math.max(.5,width*U);ctx.beginPath();ctx.moveTo(from[0],from[1]+shift*U);
   ctx.quadraticCurveTo(mx,my+shift*U,to[0],to[1]+shift*U);ctx.stroke();
  }
 }
 ctx.restore();
}

/** Paints one still scene in which the ship belongs to the harbour picture:
 * one flat water surface from bow to stern, the scene's own sun, sky and quay
 * lamps on the plates, and a mirror image broken by the painted waves.
 *
 * It is a generator so that a page can spread the work over several frames.
 * Every `yield` is a safe place to pause; nothing is shown until it finishes.
 */
export function* composeHarbor(
 ctx:CanvasRenderingContext2D,background:CanvasImageSource,sprite:CanvasImageSource,
 art:HarborComposition,width:number,height:number,createSurface:HarborSurfaceFactory,
):Generator<void,void,void>{
 const W=Math.max(1,Math.round(width)),H=Math.max(1,Math.round(height)),U=W/1400,p=harborPlacement(art,W,H);
 const scene=createSurface(W,H),sceneContext=scene.getContext('2d',{willReadFrequently:true});
 const sw=Math.max(8,Math.round(p.shipWidth)),sh=Math.max(4,Math.round(p.shipHeight));
 const layer=createSurface(sw,sh),ship=layer.getContext('2d',{willReadFrequently:true});
 if(!sceneContext||!ship)return;
 sceneContext.imageSmoothingEnabled=true;sceneContext.imageSmoothingQuality='high';
 sceneContext.drawImage(background,p.backgroundX,p.backgroundY,p.sceneWidth,p.sceneHeight);
 const sceneImage=sceneContext.getImageData(0,0,W,H),B=sceneImage.data;
 yield;

 // --- Light of this scene: sun, sky, haze, water and the lamps on the quay.
 const average=(y0:number,y1:number,pick?:(l:number)=>boolean,x0=0,x1=1):RGB=>{
  let r=0,g=0,b=0,n=0;
  for(let y=Math.floor(y0*H);y<y1*H;y+=3)for(let x=Math.floor(x0*W);x<x1*W;x+=3){
   const i=(y*W+x)*4;if(pick&&!pick(luma(B[i],B[i+1],B[i+2])))continue;
   r+=B[i];g+=B[i+1];b+=B[i+2];n++;
  }
  return n?[r/n,g/n,b/n]:[128,128,128];
 };
 const grid=Math.max(1,Math.min(6,Math.round(6*U+1))),sky:number[]=[];
 const lightAt=(x:number,y:number)=>{const i=(y*W+x)*4;return luma(B[i],B[i+1],B[i+2]);};
 for(let y=0;y<H*.5;y+=grid)for(let x=0;x<W;x+=grid)sky.push(lightAt(x,y));
 sky.sort((a,b)=>a-b);
 const bright=sky[Math.min(sky.length-2,Math.floor(sky.length*.96))]-.01,middle=sky[sky.length>>1];
 let sunX=0,sunY=0,found=0;
 for(let y=0;y<H*.5;y+=grid)for(let x=0;x<W;x+=grid)if(lightAt(x,y)>bright){sunX+=x;sunY+=y;found++;}
 if(found){sunX/=found;sunY/=found;}else{sunX=W*.2;sunY=H*.2;}
 const key=average(0,.5,l=>l>bright),ambient=average(.02,.35,l=>l<middle),haze=average(.38,.5);
 const town=average(.5,.62,undefined,.1,.9),water=average(.74,.95),waterLight=luma(...water);
 const deep=average(.74,.97,l=>l<waterLight*.9);
 const tint=(c:RGB):RGB=>{const l=Math.max(1,luma(...c));return [c[0]/l,c[1]/l,c[2]/l];};
 const skyTint=tint(ambient),waterTint=tint(water),deepTint=tint(deep);
 const warm=tint(average(0,.5,l=>l>bright*.86)).map(v=>clamp(1+(v-1)*2.6,.55,1.6)) as RGB;
 const golden=clamp((key[0]-key[2])/60,.35,1.15);
 const sunlight=[1.2,.99,.84].map((v,k)=>mix(1,v,.45+.6*golden)*mix(1,warm[k],.12)*1.24) as RGB;
 const shadow=[.95,.99,1.04].map((v,k)=>mix(1,skyTint[k],.5)*v*.8) as RGB;
 const X=Math.round(p.shipX),Y=Math.round(p.shipY+.014*H);
 const lamps:[number,number,number][]=[];
 {
  const cell=Math.max(1,Math.round(14*U)),seen=new Map<number,RGB>(),step=W>700?2:1;
  for(let y=Math.round(H*.5);y<H*.7;y+=step)for(let x=0;x<W;x+=step){
   const i=(y*W+x)*4;if(!(B[i]>236&&B[i+1]>150&&B[i+2]<150&&B[i]-B[i+2]>95))continue;
   const id=Math.floor(y/cell)*4096+Math.floor(x/cell),row=seen.get(id)||[0,0,0];
   row[0]+=x;row[1]+=y;row[2]++;seen.set(id,row);
  }
  for(const row of seen.values())if(row[2]>=3)lamps.push([row[0]/row[2],row[1]/row[2],Math.min(1,row[2]/14)]);
  lamps.sort((a,b)=>b[2]-a[2]);lamps.length=Math.min(lamps.length,14);
 }
 yield;

 // --- The hull, cut by ONE flat water surface. The painted underside climbs
 // towards the stern, so following it would lift the stern out of the water.
 ship.imageSmoothingEnabled=true;ship.imageSmoothingQuality='high';
 const [fx,fy,fw,fh]=art.ship.frame;ship.drawImage(sprite,fx,fy,fw,fh,0,0,sw,sh);
 const shipImage=ship.getImageData(0,0,sw,sh),D=shipImage.data;
 const bottom=new Float32Array(sw),keel=new Float32Array(sw),under=new Float32Array(sw);
 for(let x=0;x<sw;x++){let y=sh-1;while(y>0&&D[(y*sw+x)*4+3]<140)y--;bottom[x]=y;}
 // Walk outwards from amidships to the ends of the hull itself; a sudden jump
 // is an overhanging flight deck or a bowsprit, not the hull.
 const step=Math.max(3,Math.round(sw*.006));let bow=sw>>1,stern=sw>>1;
 while(bow-step>=0&&Math.abs(bottom[bow-step]-bottom[bow])<step*1.1)bow-=step;
 while(stern+step<sw&&Math.abs(bottom[stern+step]-bottom[stern])<step*1.1)stern+=step;
 for(let x=bow;x<sw*.35;x++)if(bottom[x]>bottom[bow])bow=x; // deepest point of a raked forefoot
 const bowLine=bottom[bow]-2*U,sternLine=bottom[stern]-5*U;
 let keelMax=0,keelMin=Infinity;
 for(let x=0;x<sw;x++){
  const t=(x-bow)/Math.max(1,stern-bow),line=mix(bowLine,sternLine,t);
  keel[x]=Math.max(1,t>=0&&t<=1?Math.min(line+Math.max(0,bottom[x]-line)*.3,bottom[x]-1.5*U):line);
  keelMax=Math.max(keelMax,keel[x]);keelMin=Math.min(keelMin,keel[x]);
  let y=Math.min(sh-1,Math.floor(keel[x]));while(y>0&&D[(y*sw+x)*4+3]<90)y--;under[x]=y;
 }
 const distance=(x:number)=>keelMax-keelMin>4?(keelMax-keel[x])/(keelMax-keelMin):.35;
 const ropes:Rope[]=[],portId=Object.keys(BOLLARDS).find(id=>art.port.src.includes('/'+id+'-'));
 if(portId&&!/-CV-/.test(art.ship.atlas)){
  // Bow lines run from the deck edge to the two best placed bollards.
  const deck=(at:number):[number,number]=>{const x=clamp(Math.round(at),0,sw-1);let y=Math.min(sh-1,Math.floor(under[x])-1);while(y>0&&D[(y*sw+x)*4+3]>150)y--;return [X+x,Y+y+1];};
  const spots=BOLLARDS[portId].map(([x,y]):[number,number]=>[p.backgroundX+x*p.sceneWidth,p.backgroundY+y*p.sceneHeight]);
  const used=new Set<number>();
  for(const [at,aim,sag] of [[.03,-.065,16],[.05,.02,10]]){
   const from=deck(bow+at*sw);let best=-1,score=.14*W;
   spots.forEach((spot,i)=>{const gap=Math.abs(spot[0]-(X+bow+aim*W));if(!used.has(i)&&gap<score&&spot[1]<from[1]-6*U){score=gap;best=i;}});
   if(best>=0){used.add(best);ropes.push({from,to:spots[best],sag:sag*U});}
  }
 }

 // --- Relight the painted ship with that light.
 const count=sw*sh,alpha=new Float32Array(count),light=new Float32Array(count);let total=0,solid=0;
 for(let j=0,i=0;j<count;j++,i+=4){
  if(!D[i+3])continue;const l=luma(D[i],D[i+1],D[i+2]);
  alpha[j]=D[i+3]/255;light[j]=l/255*alpha[j];if(D[i+3]>200){total+=l;solid++;}
 }
 const goal=clamp(luma(...town)*.8,52,96),gain=clamp(mix(1,goal/Math.max(1,total/Math.max(1,solid)),.6),.92,1.06);
 const small=Math.max(1,Math.round(2*U)),large=Math.max(2,Math.round(9*U));
 const soft=boxBlur(light,sw,sh,small,small),wide=boxBlur(light,sw,sh,large,large);yield;
 const cover=boxBlur(alpha,sw,sh,large,large),lampLight=new Float32Array(count);yield;
 for(const [lx,ly,power] of lamps){
  const x0=Math.max(0,Math.floor(lx-X-190*U)),x1=Math.min(sw,Math.ceil(lx-X+190*U)),y0=Math.max(0,Math.floor(ly-Y-140*U)),y1=Math.min(sh,Math.ceil(ly-Y+140*U));
  for(let y=y0;y<y1;y++){
   const row=power*Math.exp(-1.6*((Y+y-ly)/(70*U))**2);
   for(let x=x0;x<x1;x++)lampLight[y*sw+x]+=row*Math.exp(-1.6*((X+x-lx)/(95*U))**2);
  }
 }
 const direction=clamp((sunX-(X+sw/2))/(W*.35),-1,1),towards=Math.round((direction<0?-1:1)*Math.max(1,4*U));
 const lift=Math.max(1,Math.round(3*U)),columnHaze=new Float32Array(sw),columnSide=new Float32Array(sw);
 for(let x=0;x<sw;x++){columnHaze[x]=.015+.085*distance(x)**1.2;columnSide[x]=direction<0?1-x/sw:x/sw;}
 const lampColour:RGB=[255,176,92];
 for(let y=0;y<sh;y++){
  if(y%24===0)yield;
  for(let x=0;x<sw;x++){
   const j=y*sw+x,i=j*4;if(!D[i+3])continue;
   const L=luma(D[i],D[i+1],D[i+2])/255,side=columnSide[x],depth=keel[x]-y,a=alpha[j];
   const near=y*sw+clamp(x+towards,0,sw-1),off=y*sw+clamp(x-towards,0,sw-1);
   // In the sun: brighter than its surroundings, facing the sun, or an open edge.
   const local=soft[j]-wide[j]/Math.max(.2,cover[j]),relief=(soft[near]-soft[off])*2.2,open=(1-alpha[near])*a;
   const top=y>=lift?1-alpha[j-lift*sw]:1;
   const lit=clamp(clamp(smooth(.28,.62,L)*.55+smooth(-.02,.16,local)*.55+relief*.7+open*.75+top*.35,0,1.35)*(.55+.75*side)*mix(.45,1,smooth(0,70*U,depth)),0,1);
   const shade=(1-lit)*.85,wet=smooth(15*U,U,depth),haziness=columnHaze[x]*(1-.4*wet);
   let caustic=0;
   if(depth>0&&depth<78*U){ // sunlight thrown up from the water
    const c1=Math.sin((x*.034+depth*.13)/U+Math.sin(x*.017/U)*2.1),c2=Math.sin((x*.027-depth*.17)/U+1.3+Math.sin(x*.011/U+depth*.04/U)*2.4);
    caustic=Math.pow(clamp(1-Math.abs(c1+c2)*.42,0,1),1.7)*smooth(78*U,6*U,depth)*smooth(0,5*U,depth)*(.11+.12*side);
   }
   const rim=open*70*(.4+.6*side)*(.4+L),lamp=Math.min(1.2,lampLight[j])*(.1+L*.42),low=smooth(60*U,0,depth)*.3;
   const tone=(1-wet*.52)*mix(.9,1.04,smooth(0,.5,1-clamp(y/keel[x],0,1)));
   for(let k=0;k<3;k++){
    let v=D[i+k]*gain*mix(1,shadow[k],shade)*mix(1,sunlight[k],lit)+sunlight[k]/1.24*rim+lampColour[k]*lamp+mix(key[k],waterTint[k]*150,.45)*caustic;
    v=mix(v,v*waterTint[k]*.95,low)*tone;v=mix(v,haze[k],haziness);
    D[i+k]=v>165?165+(v-165)*.55:v;
   }
  }
 }
 yield;

 // --- The waves already painted in the water drive every contact and mirror.
 const first=Math.max(0,Math.floor(Math.min(keelMin+Y,H*.68)-24*U)),rows=H-first,grey=new Float32Array(W*rows);
 for(let j=0,i=first*W*4;j<grey.length;j++,i+=4)grey[j]=luma(B[i],B[i+1],B[i+2]);
 const calm=boxBlur(grey,W,rows,Math.max(1,Math.round(9*U)),Math.max(1,Math.round(7*U))),rough=new Float32Array(W*rows);yield;
 for(let j=0;j<rough.length;j++)rough[j]=grey[j]-calm[j];
 const wave=boxBlur(rough,W,rows,W>700?2:1,1);yield;
 // Mirror image of the finished ship: sharp at the plates, softer further out.
 const mirrors:Float32Array[][]=[];
 {
  const flat=[0,1,2,3].map(()=>new Float32Array(count));
  for(let j=0,i=0;j<count;j++,i+=4){
   const x=j%sw,a=(j-x)/sw<=keel[x]?D[i+3]/255:0;if(!a)continue;
   flat[0][j]=D[i]*a;flat[1][j]=D[i+1]*a;flat[2][j]=D[i+2]*a;flat[3][j]=a;
  }
  yield;
  for(const [rx,ry] of [[0,1],[1,3],[2,8]]){
   const set:Float32Array[]=[];
   for(const channel of flat){set.push(boxBlur(channel,sw,sh,Math.round(rx*U),Math.max(1,Math.round(ry*U))));yield;}
   mirrors.push(set);
  }
 }
 const squash=.86,horizon=H*.5,from=Math.max(first,Math.floor(Math.min(keelMin+Y,H*.68)-6*U)),span=keelMax*squash;
 const c:RGB=[0,0,0];
 for(let y=from;y<H;y++){
  if(y%12===0)yield;
  const near=clamp((y-horizon)/(H-horizon),0,1),path=(26+150*near)*U;
  // Ripples in perspective: tight far away, long near the viewer.
  const z=900/(y/U-horizon/U+40);
  for(let x=0;x<W;x++){
   const lx=x-X,cx=lx<0?0:lx>=sw?sw-1:lx,depth=y-(Y+keel[cx]);if(depth<-2)continue;
   const j=(y-first)*W+x,i=(y*W+x)*4,wv=clamp(wave[j],-40,40),u=(x/U-700)*z*.012;
   const ripple=Math.sin(z*58+Math.sin(u*1.7+z*9)*1.5)*.5+Math.sin(z*97+u*3.1+Math.sin(u*.9)*2)*.32+Math.sin(z*151-u*4.3)*.18;
   const tilt=ripple*.75+wv*.028,t=clamp(depth/span,0,1),reach=clamp(depth/(26*U),0,1);
   const mx=lx+tilt*(1+t*7)*U*reach;let a=0;
   if(mx>=0&&mx<sw){
    const qx=Math.floor(mx),my=keel[qx]-depth/squash+tilt*(1.5+t*24)*U*reach;
    if(my>=0&&my<sh){
     const level=t<.2?0:t<.5?1:2,A=mirrors[level],C=mirrors[Math.min(2,level+1)],blend=level===0?t/.2:level===1?(t-.2)/.3:1,q=Math.floor(my)*sw+qx;
     a=mix(A[3][q],C[3][q],blend);
     if(a>.01){for(let k=0;k<3;k++)c[k]=mix(A[k][q],C[k][q],blend)/a;}else a=0;
    }
   }
   // Facets tilted away from the hull show the open sky instead.
   a*=.93*(1-t*.55)*(1-smooth(.75-t*.75,1.75-t*.7,tilt+.35)*(.45+.45*t));
   const edge=lx<0?Math.exp(lx/(14*U)):lx>=sw?Math.exp(-(lx-sw)/(14*U)):1;
   const gap=lx<0?0:lx<sw?Math.max(0,keel[lx]-under[lx]):30*U,down=Math.max(0,depth);
   const contact=edge*(.55*Math.exp(-gap/(5*U)-down/(3*U))+.07*Math.exp(-down/(30*U)))*(1-clamp(-depth/2,0,1));
   const gx=(x-sunX)/path,glitter=Math.abs(gx)<3?Math.exp(-gx*gx)*smooth(.1,.95,tilt+.18*Math.sin(x*.31/U+y*1.7/U))*(1-a*.8)*(.3+.7*near)*golden:0;
   const spark=glitter>.5&&speck(Math.floor(x/(3*U)),Math.floor(y/(1.2*U)))>.86?.5:0,sheen=smooth(.45,1.3,tilt)*(1-a)*.06;
   const hull=lx>-30*U&&lx<sw?edge*(1-t):0,dim=mix(1,Math.min(1,waterLight*1.15/Math.max(1,grey[j])),clamp(hull*1.4,0,.92));
   const level=a?Math.min(luma(c[0],c[1],c[2]),112):0,murk=.14+.16*t,lift=wv*.5+tilt*6+6;
   for(let k=0;k<3;k++){
    let v=B[i+k]*dim;
    if(a)v=mix(v,mix(mix(c[k],level*mix(1,waterTint[k],.8),.55)*mix(1,deepTint[k],.5)*(1.02-t*.1),deep[k],murk)+lift,a);
    B[i+k]=(v+key[k]*(sheen+glitter*.42*(k===2?.72:1)+spark))*(1-contact);
   }
  }
 }
 sceneContext.putImageData(sceneImage,0,0);
 yield;

 // --- The plates meet the water along the painted wavelets, not a ruler line.
 for(let x=0;x<sw;x++){
  const gx=clamp(X+x,0,W-1),gy=clamp(Math.floor(Y+keel[x])-first,0,rows-1),wv=clamp(wave[gy*W+gx],-30,30);
  const line=keel[x]-1.2*U+(wobble((X+x)/U)*1.05+wv*.045)*U,half=Math.max(.5,.9*U);
  for(let y=Math.max(0,Math.floor(line-half));y<sh;y++)D[(y*sw+x)*4+3]*=smooth(line+half,line-half,y);
 }
 ship.putImageData(shipImage,0,0);
 drawRopes(sceneContext,ropes,U);
 sceneContext.drawImage(layer as unknown as CanvasImageSource,X,Y);
 const sun=key.map(v=>Math.round(v)).join(',');
 sceneContext.save();sceneContext.lineCap='round';sceneContext.lineWidth=.9*U;
 for(let x=3;x<sw-3;x+=Math.max(2,Math.round(3*U))){
  const n=wobble((X+x)*1.7/U)+wobble((X+x)*.31/U);if(n<.35||keel[x]-under[x]>=4*U)continue;
  const y=Y+keel[x]-.2*U+wobble((X+x)/U)*1.05*U;
  sceneContext.strokeStyle=`rgba(${sun},${clamp((n-.3)*.1,0,.16)*(1-.5*distance(x))})`;
  sceneContext.beginPath();sceneContext.moveTo(X+x-2.5*U,y);sceneContext.lineTo(X+x+2.5*U,y+.3*U);sceneContext.stroke();
 }
 sceneContext.restore();
 // --- One atmosphere over town, ship and water.
 sceneContext.save();sceneContext.globalCompositeOperation='screen';
 const glow=sceneContext.createRadialGradient(sunX,sunY,0,sunX,sunY,W*.62);
 glow.addColorStop(0,`rgba(${sun},.3)`);glow.addColorStop(.4,`rgba(${sun},.1)`);glow.addColorStop(1,`rgba(${sun},0)`);
 sceneContext.fillStyle=glow;sceneContext.fillRect(0,0,W,H);sceneContext.restore();
 yield;
 ctx.clearRect(0,0,W,H);ctx.drawImage(scene as unknown as CanvasImageSource,0,0);
}

/** The whole picture at once, for scripts and checks. */
export function drawHarbor(
 ctx:CanvasRenderingContext2D,background:CanvasImageSource,sprite:CanvasImageSource,
 art:HarborComposition,width:number,height:number,createSurface:HarborSurfaceFactory,
){
 const work=composeHarbor(ctx,background,sprite,art,width,height,createSurface);
 while(!work.next().done);
}
