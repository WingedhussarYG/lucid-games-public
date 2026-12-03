import type {Ship} from './naval';
import {shipGeometry} from './ship-geometry';
import {shipMesh,turretMesh,type V3,type Detail,type Surface,type Seam} from './ship-mesh';

type DrawContext=CanvasRenderingContext2D|OffscreenCanvasRenderingContext2D;
type Canvas=HTMLCanvasElement|OffscreenCanvas;
type Options={aim?:number;time?:number;dead?:boolean;screenLength?:number;ghost?:boolean};
type Paint={points:number[];depth:number;layer:number;color:string;width:number;seal:number};
type Sprite={canvas:Canvas;x:number;y:number;width:number;height:number;bytes:number};
const sprites=new Map<string,Sprite>();
const pending=new Map<string,ReturnType<typeof pose>>();
const MAX_BYTES=16*1024*1024,MAX_SPRITES=48,TAU=Math.PI*2,ISO=Math.sqrt(3)/2;
let spriteBytes=0;

// Bounded pose cache: motion/aim still use world-space geometry. A pose becomes
// a bitmap only on its second use; smoothly turning PvP ships avoid allocating
// a throwaway canvas every frame. No textures or new runtime dependency.
function angleStep(a:number){return Math.round(((a%TAU+TAU)%TAU)*720/TAU)%720;}
function makeCanvas(width:number,height:number):Canvas|null{
 if(typeof OffscreenCanvas!=='undefined')return new OffscreenCanvas(width,height);
 if(typeof document==='undefined')return null;
 const canvas=document.createElement('canvas');canvas.width=width;canvas.height=height;return canvas;
}
function remember(key:string,sprite:Sprite){
 while(sprites.size&&(spriteBytes+sprite.bytes>MAX_BYTES||sprites.size>=MAX_SPRITES)){
  const oldest=sprites.keys().next().value!,old=sprites.get(oldest)!;spriteBytes-=old.bytes;sprites.delete(oldest);
  old.canvas.width=old.canvas.height=1;
 }
 if(sprite.bytes<=MAX_BYTES){sprites.set(key,sprite);spriteBytes+=sprite.bytes;}
}
function shade(color:string,normal:V3,ca:number,sa:number,unlit:boolean,dead:boolean,ghost:boolean){
 const x=normal[0]*ca-normal[1]*sa,y=normal[0]*sa+normal[1]*ca;
 // Broad ambient fill keeps hull curvature soft; only roofs catch the key light.
 const light=(unlit?1:.73+Math.max(0,-x*.35-y*.45+normal[2]*.82)*.35)*(dead?.5:1);
 const value=parseInt(color.slice(1),16),r=Math.min(255,Math.round((value>>16)*light)),g=Math.min(255,Math.round((value>>8&255)*light)),b=Math.min(255,Math.round((value&255)*light));
 return ghost?`rgb(${Math.round(r*.48)},${Math.min(255,Math.round(g*.8+26))},${Math.min(255,Math.round(b*.8+20))})`:`rgb(${r},${g},${b})`;
}
function pose(ship:Ship,heading:number,aim:number|undefined,detail:Detail,dead:boolean,ghost:boolean){
 const mesh=shipMesh(ship,detail),guns=turretMesh(ship,mesh.turrets,aim,detail),k=shipGeometry(ship).length/100,ca=Math.cos(heading),sa=Math.sin(heading),paints:Paint[]=[];
 let left=Infinity,top=Infinity,right=-Infinity,bottom=-Infinity;
 const project=(points:V3[])=>{const out:number[]=[];for(const p of points){const x=p[0]*ca-p[1]*sa,y=p[0]*sa+p[1]*ca,px=(x-y)*ISO*k,py=((x+y)*.5-p[2]*ISO)*k;out.push(px,py);left=Math.min(left,px);right=Math.max(right,px);top=Math.min(top,py);bottom=Math.max(bottom,py);}return out;};
 const depth=(p:V3)=>(p[0]*(ca+sa)+p[1]*(ca-sa))*.5+p[2]*.57735;
 const face=(f:Surface)=>{
  const nx=f.normal[0]*ca-f.normal[1]*sa,ny=f.normal[0]*sa+f.normal[1]*ca;
  if(nx*.5+ny*.5+f.normal[2]*.57735<=0)return;
  paints.push({points:project(f.points),depth:depth(f.center),layer:f.layer,color:shade(f.color,f.normal,ca,sa,f.unlit,dead,ghost),width:0,seal:f.layer<=1?.22*k:0});
 };
 const line=(s:Seam)=>paints.push({points:project(s.points),depth:depth(s.center)+.05,layer:s.layer,color:ghost&&s.color==='#8fb7c9'?'#67f1d6':s.color,width:s.width*k,seal:0});
 mesh.surfaces.forEach(face);guns.surfaces.forEach(face);mesh.seams.forEach(line);guns.seams.forEach(line);
 paints.sort((a,b)=>a.layer-b.layer||a.depth-b.depth);
 return {paints,left:left-2*k,top:top-2*k,right:right+2*k,bottom:bottom+2*k};
}
function paint(ctx:DrawContext,paints:Paint[]){
 ctx.lineJoin='round';ctx.lineCap='round';
 for(const p of paints){ctx.beginPath();ctx.moveTo(p.points[0],p.points[1]);for(let i=2;i<p.points.length;i+=2)ctx.lineTo(p.points[i],p.points[i+1]);
  if(p.width){ctx.strokeStyle=p.color;ctx.lineWidth=p.width;ctx.stroke();}else{ctx.closePath();ctx.fillStyle=p.color;ctx.fill();if(p.seal){ctx.strokeStyle=p.color;ctx.lineWidth=p.seal;ctx.stroke();}}
 }
}
export function drawQuarterHull(ctx:CanvasRenderingContext2D,ship:Ship,heading:number,options:Options={}){
 ctx.save();
 const g=shipGeometry(ship),matrix=ctx.getTransform(),density=Math.min(6,Math.max(.5,Math.ceil(Math.hypot(matrix.a,matrix.b)*2)/2));
 const screenLength=options.screenLength??g.length*Math.hypot(matrix.a,matrix.b),detail:Detail=screenLength<75?0:screenLength<220?1:2;
 const mesh=shipMesh(ship,detail),turn=angleStep(heading),aim=options.aim===undefined||!mesh.turrets.length?-1:angleStep(options.aim),dead=!!options.dead,ghost=!!options.ghost;
 const key=`${ship.designId||'legacy'}:${ship.era}:${ship.classId}:${ship.english}:${ship.tier}:${turn}:${aim}:${detail}:${density}:${dead}:${ghost}`;
 let sprite=sprites.get(key);
 if(sprite){sprites.delete(key);sprites.set(key,sprite);}
 else{
  const previous=pending.get(key),geometry=previous??pose(ship,turn*TAU/720,aim<0?undefined:aim*TAU/720,detail,dead,ghost);
  if(previous){
   const width=Math.ceil((geometry.right-geometry.left)*density),height=Math.ceil((geometry.bottom-geometry.top)*density),canvas=makeCanvas(width,height),buffer=canvas?.getContext('2d') as DrawContext|null;
   if(canvas&&buffer){buffer.setTransform(density,0,0,density,-geometry.left*density,-geometry.top*density);paint(buffer,geometry.paints);sprite={canvas,x:geometry.left,y:geometry.top,width:width/density,height:height/density,bytes:width*height*4};remember(key,sprite);pending.delete(key);}
   else paint(ctx,geometry.paints);
  }else{
   paint(ctx,geometry.paints);if(pending.size>=32)pending.delete(pending.keys().next().value!);pending.set(key,geometry);
  }
 }
 if(sprite)ctx.drawImage(sprite.canvas,sprite.x,sprite.y,sprite.width,sprite.height);
 const radar=mesh.radar;
 if(radar&&!dead){
  const k=g.length/100,c=Math.cos(heading),s=Math.sin(heading),a=(options.time??0)*.6,dx=Math.cos(a)*4,dy=Math.sin(a)*4;
  const endpoint=(sign:number)=>{const x=radar[0]+sign*dx,y=radar[1]+sign*dy,wx=x*c-y*s,wy=x*s+y*c;return [(wx-wy)*ISO*k,((wx+wy)*.5-radar[2]*ISO)*k];};
  const p=endpoint(-1),q=endpoint(1);ctx.beginPath();ctx.moveTo(p[0],p[1]);ctx.lineTo(q[0],q[1]);ctx.strokeStyle=ghost?'#8affdf':'#c0d0c5';ctx.lineWidth=.7*k;ctx.stroke();
 }
 ctx.restore();
}
