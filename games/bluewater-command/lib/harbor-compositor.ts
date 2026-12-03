import type {HarborAtlas,HarborPortArt,HarborShipArt} from './harbor-artwork';

export type HarborComposition={ship:HarborShipArt;port:HarborPortArt;atlas:HarborAtlas};
type Surface={width:number;height:number;getContext:(kind:'2d')=>CanvasRenderingContext2D|null};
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

/** Static image composition, drawn only after an asset change or resize.
 * Reflections use the selected hull's actual pixels; they cannot show a generic
 * or previously selected ship. No render loop, WebGL context or readback.
 */
export function drawHarbor(
 ctx:CanvasRenderingContext2D,background:CanvasImageSource,sprite:CanvasImageSource,
 art:HarborComposition,width:number,height:number,createSurface:HarborSurfaceFactory,
 rasterise:(surface:Surface)=>CanvasImageSource=surface=>surface as unknown as CanvasImageSource,
){
 const p=harborPlacement(art,width,height);
 ctx.save();ctx.clearRect(0,0,width,height);
 ctx.imageSmoothingEnabled=true;ctx.imageSmoothingQuality='high';
 ctx.drawImage(background,p.backgroundX,p.backgroundY,p.sceneWidth,p.sceneHeight);
 const [sx,sy,sw,sh]=art.ship.frame;
 const hullWidth=Math.max(1,Math.ceil(p.shipWidth));
 const hullHeight=Math.max(1,Math.ceil(p.sourceWaterline*p.shipScale));
 const profile=art.ship.waterlineProfile;
 const keelAt=(x:number)=>{
  if(!profile)return hullHeight;
  const at=Math.max(0,Math.min(profile.length-1,x/hullWidth*(profile.length-1)));
  const lo=Math.floor(at),hi=Math.min(profile.length-1,lo+1);
  return Math.min(hullHeight,(profile[lo]+(profile[hi]-profile[lo])*(at-lo))/100*sh*p.shipScale);
 };
 const hull=createSurface(hullWidth,hullHeight),h=hull.getContext('2d');
 if(!h){ctx.restore();return;}
 h.imageSmoothingEnabled=true;h.imageSmoothingQuality='high';
 h.filter=art.port.light;
 h.drawImage(sprite,sx,sy,sw,Math.min(sh,p.sourceWaterline),0,0,hullWidth,hullHeight);
 h.filter='none';
 if(profile){
  h.globalCompositeOperation='destination-in';h.fillStyle='#000';h.beginPath();
  h.moveTo(0,0);h.lineTo(hullWidth,0);
  for(let x=hullWidth;x>=0;x-=2)h.lineTo(x,keelAt(x));
  h.lineTo(0,keelAt(0));h.closePath();h.fill();h.globalCompositeOperation='source-over';
 }
 // Preserve the hull with only a two-pixel meniscus, without the old full mask.
 h.globalCompositeOperation='destination-in';
 const edge=h.createLinearGradient(0,hullHeight-2,0,hullHeight);
 edge.addColorStop(0,'#000');edge.addColorStop(1,'#0009');
 h.fillStyle=edge;h.fillRect(0,0,hullWidth,hullHeight);
 h.globalCompositeOperation='source-over';
 const hullImage=rasterise(hull);

 const reflectedHeight=Math.min(height*.23,hullHeight*.7);
 const reflectionLift=profile?Math.max(0,hullHeight-Math.min(...profile)/100*sh*p.shipScale):0;
 const reflectionHeight=Math.ceil(reflectedHeight+reflectionLift);
 const reflection=createSurface(hullWidth+24,Math.max(1,reflectionHeight));
 const r=reflection.getContext('2d');
 if(r){
  const compression=reflectedHeight/hullHeight;
  // Perspective hulls meet the water at different image rows along their
  // length. Mirror each narrow strip at its own keel, not an empty rectangle.
  const band=Math.max(2,Math.round(hullWidth/240));
  for(let x=0;x<hullWidth;x+=band){
   const keel=keelAt(x+band/2),bw=Math.min(band,hullWidth-x);
   r.save();r.translate(12+x,reflectionLift+keel-hullHeight+compression*keel);
   r.scale(1,-compression);
   r.drawImage(hullImage,x,0,bw,hullHeight,0,0,bw,hullHeight);
   r.restore();
  }
  r.setTransform(1,0,0,1,0,0);
  r.globalCompositeOperation='source-atop';r.fillStyle='#102b3b70';
  r.fillRect(0,0,reflection.width,reflection.height);
  r.globalCompositeOperation='destination-in';
  const fade=r.createLinearGradient(0,reflectionLift,0,reflectionHeight);
  fade.addColorStop(0,'#000e');fade.addColorStop(.38,'#0007');fade.addColorStop(1,'#0000');
  r.fillStyle=fade;r.fillRect(0,0,reflection.width,reflection.height);
  r.globalCompositeOperation='source-over';
  const reflectionImage=rasterise(reflection);
  // Broken bands follow the small waves in the berth. Static deterministic
  // ripples avoid constant CPU use in a stationary port.
  const stripe=Math.max(1,Math.round(width/1100));
  for(let y=0;y<reflectionHeight;y+=stripe){
   const depth=y/reflectionHeight;
   const offset=(Math.sin(y*.47)+Math.sin(y*.137)*.65)*(1+depth*3)*width/1200;
   ctx.globalAlpha=(art.port.reflection??.62)*(.73+.27*Math.sin(y*1.9)**2);
   ctx.drawImage(reflectionImage,0,y,reflection.width,Math.min(stripe,reflectionHeight-y),
    p.shipX-12+offset,p.contactY-reflectionLift+y,reflection.width,Math.min(stripe,reflectionHeight-y));
  }
 }
 // The lower hull darkens the water immediately beside it. Its own alpha is
 // used, so pointed bows and submerged submarine ends keep their true shape.
 ctx.save();ctx.beginPath();
 for(let x=0;x<=hullWidth;x+=4){const y=p.contactY-hullHeight+keelAt(x)-2;if(x===0)ctx.moveTo(p.shipX+x,y);else ctx.lineTo(p.shipX+x,y);}
 for(let x=hullWidth;x>=0;x-=4)ctx.lineTo(p.shipX+x,p.contactY-hullHeight+keelAt(x)+5);
 ctx.closePath();ctx.clip();
 ctx.globalAlpha=.48;ctx.filter='blur(2px) brightness(.24)';
 ctx.drawImage(hullImage,p.shipX,p.contactY-hullHeight+3,hullWidth,hullHeight);
 ctx.restore();
 ctx.globalAlpha=1;
 ctx.drawImage(hullImage,p.shipX,p.contactY-hullHeight,hullWidth,hullHeight);
 // Let a thin, irregular edge of the same harbour water meet the hull. This
 // removes a ruler-straight cutout seam without drawing a wake on a moored ship.
 ctx.save();ctx.beginPath();ctx.moveTo(p.shipX,p.contactY);
 for(let x=0;x<=hullWidth;x+=4)ctx.lineTo(p.shipX+x,p.contactY-hullHeight+keelAt(x)-.7-(Math.sin(x*.09)+Math.sin(x*.037))*.55);
 for(let x=hullWidth;x>=0;x-=4)ctx.lineTo(p.shipX+x,p.contactY-hullHeight+keelAt(x)+2);
 ctx.closePath();ctx.clip();
 ctx.globalAlpha=.4;ctx.drawImage(background,p.backgroundX,p.backgroundY,p.sceneWidth,p.sceneHeight);
 ctx.restore();
 ctx.restore();
}
