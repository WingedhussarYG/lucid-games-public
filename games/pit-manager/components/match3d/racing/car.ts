// A procedural grand-prix car of the ground-effect era (generic design, not any team's real car), built once and
// shared by every car on the grid. Proportions in metres: about 5.6 m long, 2.0 m wide, wheelbase 3.6 m,
// 18-inch wheels. The car points along +x, +y is up and +z is the car's right-hand side.
//
// All painted and carbon parts are one geometry with one texture per car: the texture holds a top view, a left and
// a right side view of the livery (planar projections) and a row of flat swatches for parts with a single colour
// (wings, halo, helmet, carbon, tyres). Each car is therefore one draw call for the body plus one for the tyre
// compound markings, and about 4 500 triangles (about 1 600 for the lite model of distant cars).
/* eslint-disable @typescript-eslint/no-explicit-any */
import {BufferGeometry,CanvasTexture,Color,DoubleSide,Float32BufferAttribute,Group,Mesh,MeshLambertMaterial,SRGBColorSpace} from '../core/three';
import {contrastOn,type CarLivery,type CarScheme} from '@/lib/car-livery';
import type {TeamDesign} from '@/lib/team-design';

type V3=[number,number,number];
type Paint='body'|number;
// texture layout (pixels)
const TW=512,TH=512,TOP=192,SIDE=128,SW=32,SROW=TOP+SIDE*2;
const XMAX=2.9,XMIN=-2.9,LEN=XMAX-XMIN,ZH=1.0,YMAX=1.1;
// swatch slots
const S={carbon:0,rubber:1,rim:2,inlet:3,fwing:4,fmain:5,rwing:6,rflap:7,endplate:8,halo:9,mirror:10,helmet:11,visor:12,tcam:13,light:14,cockpit:15};
export const TYRE_COLOURS:Record<string,string>={S:'#e8202f',M:'#f5c400',H:'#f1f3f6',I:'#2fb457',W:'#1f7fe0'};

// ---------- geometry ----------
class Builder{
 pos:number[]=[];nor:number[]=[];uv:number[]=[];
 /** Adds an indexed or plain geometry; smooth normals come from its own faces. */
 add(geo:BufferGeometry,paint:Paint){
  if(!geo.getAttribute('normal'))geo.computeVertexNormals();
  const flat=geo.index?geo.toNonIndexed():geo,p=flat.getAttribute('position').array as ArrayLike<number>,n=flat.getAttribute('normal').array as ArrayLike<number>;
  for(let t=0;t<p.length;t+=9){
   // per triangle: pick the projection the livery is read from
   const cz=(p[t+2]+p[t+5]+p[t+8])/3,ax=p[t+3]-p[t],ay=p[t+4]-p[t+1],az=p[t+5]-p[t+2],bx=p[t+6]-p[t],by=p[t+7]-p[t+1],bz=p[t+8]-p[t+2];
   const fx=ay*bz-az*by,fy=az*bx-ax*bz,fz=ax*by-ay*bx,fy1=Math.abs(fy)/(Math.hypot(fx,fy,fz)||1);
   // mostly horizontal faces read the top view, the rest the side view of their own side
   const region=paint!=='body'?-1:fy1>.62?0:cz<0?1:2;
   for(let k=0;k<3;k++){
    const i=t+k*3,x=p[i],y=p[i+1],z=p[i+2];
    this.pos.push(x,y,z);this.nor.push(n[i],n[i+1],n[i+2]);
    let u:number,v:number;
    if(region<0){const s=paint as number;u=(s*SW+SW/2)/TW;v=(SROW+(TH-SROW)/2)/TH;}
    else if(region===0){u=(XMAX-x)/LEN;v=(z+ZH)/(2*ZH)*TOP/TH;}
    else{u=(XMAX-x)/LEN;v=(TOP+(region-1)*SIDE+Math.max(0,Math.min(1,(YMAX-y)/YMAX))*SIDE)/TH;}
    this.uv.push(Math.max(0,Math.min(1,u)),1-v);
   }
  }
  if(flat!==geo)flat.dispose();geo.dispose();
 }
 build(){const g=new BufferGeometry();g.setAttribute('position',new Float32BufferAttribute(this.pos,3));g.setAttribute('normal',new Float32BufferAttribute(this.nor,3));g.setAttribute('uv',new Float32BufferAttribute(this.uv,2));g.computeBoundingSphere();return g;}
}
/** Surface through a list of rings (same point count), optionally closed with flat caps. */
function loft(rings:V3[][],{closed=true,capStart=false,capEnd=false}:{closed?:boolean;capStart?:boolean;capEnd?:boolean}={}){
 const n=rings[0].length,pos:number[]=[],index:number[]=[];
 for(const r of rings)for(const p of r)pos.push(...p);
 const seg=closed?n:n-1;
 for(let i=0;i<rings.length-1;i++)for(let j=0;j<seg;j++){const a=i*n+j,b=i*n+(j+1)%n,c=(i+1)*n+j,d=(i+1)*n+(j+1)%n;index.push(a,c,b,b,c,d);}
 const geo=new BufferGeometry();geo.setAttribute('position',new Float32BufferAttribute(pos,3));geo.setIndex(index);geo.computeVertexNormals();
 // caps get their own flat normals
 if(capStart||capEnd){const caps=new BufferGeometry(),cp:number[]=[],ci:number[]=[];
  const add=(ring:number,flip:boolean)=>{const r=rings[ring],c=r.reduce((s,p)=>[s[0]+p[0]/n,s[1]+p[1]/n,s[2]+p[2]/n],[0,0,0] as number[]),base=cp.length/3;cp.push(c[0],c[1],c[2]);for(const p of r)cp.push(...p);for(let j=0;j<n;j++){const a=base+1+j,b=base+1+(j+1)%n;flip?ci.push(base,b,a):ci.push(base,a,b);}};
  if(capStart)add(0,true);if(capEnd)add(rings.length-1,false);
  caps.setAttribute('position',new Float32BufferAttribute(cp,3));caps.setIndex(ci);caps.computeVertexNormals();return {geo,caps};}
 return {geo,caps:null as BufferGeometry|null};
}
/** Rounded cross-section around the x axis: centre (y,z), half sizes above/below/sideways, superellipse power. */
function ringX(x:number,yc:number,top:number,bottom:number,half:number,n=16,power=2.6,zc=0):V3[]{
 const out:V3[]=[];for(let i=0;i<n;i++){const t=i/n*Math.PI*2,s=Math.sin(t),c=Math.cos(t),e=2/power;out.push([x,yc+(s>=0?top:bottom)*Math.sign(s)*Math.abs(s)**e,zc+half*Math.sign(c)*Math.abs(c)**e]);}return out;
}
/** A flat polygon (convex) extruded `thick` along an axis. `pts` are 2D coordinates in the other two axes. */
function plate(pts:[number,number][],axis:'x'|'y'|'z',at:number,thick:number){
 const to=(a:number,b:number,c:number):V3=>axis==='z'?[a,b,c]:axis==='y'?[a,c,b]:[c,a,b];
 const ring0=pts.map(([a,b])=>to(a,b,at-thick/2)),ring1=pts.map(([a,b])=>to(a,b,at+thick/2));
 const {geo,caps}=loft([ring0,ring1],{capStart:true,capEnd:true});
 // the rim: flat shading suits thin plates
 const rim=geo.toNonIndexed();rim.computeVertexNormals();geo.dispose();
 return [rim,caps!] as BufferGeometry[];
}
/** Box from 8 corners: bottom 4 (x+ z+, x+ z-, x- z-, x- z+) then top 4 in the same order. */
function hexa(c:V3[]){
 const faces=[[0,1,2,3],[7,6,5,4],[0,4,5,1],[1,5,6,2],[2,6,7,3],[3,7,4,0]],pos:number[]=[];
 for(const f of faces){const [a,b,cc,d]=f.map(i=>c[i]);pos.push(...a,...b,...cc,...a,...cc,...d);}
 const g=new BufferGeometry();g.setAttribute('position',new Float32BufferAttribute(pos,3));g.computeVertexNormals();return g;
}
const box=(x0:number,x1:number,y0:number,y1:number,z0:number,z1:number)=>hexa([[x1,y0,z1],[x1,y0,z0],[x0,y0,z0],[x0,y0,z1],[x1,y1,z1],[x1,y1,z0],[x0,y1,z0],[x0,y1,z1]]);
/** Tube along a path (halo, suspension members). */
function tube(path:V3[],radius:number,sides=6){
 const rings:V3[][]=[];
 for(let i=0;i<path.length;i++){
  const a=path[Math.max(0,i-1)],b=path[Math.min(path.length-1,i+1)];let tx=b[0]-a[0],ty=b[1]-a[1],tz=b[2]-a[2];const d=Math.hypot(tx,ty,tz)||1;tx/=d;ty/=d;tz/=d;
  // any vector not parallel to the tangent
  let ux=0,uy=1,uz=0;if(Math.abs(ty)>.9){ux=1;uy=0;}
  let nx=ty*uz-tz*uy,ny=tz*ux-tx*uz,nz=tx*uy-ty*ux;const nd=Math.hypot(nx,ny,nz)||1;nx/=nd;ny/=nd;nz/=nd;
  const bx=ty*nz-tz*ny,by=tz*nx-tx*nz,bz=tx*ny-ty*nx,p=path[i],ring:V3[]=[];
  for(let j=0;j<sides;j++){const t=j/sides*Math.PI*2,c=Math.cos(t)*radius,s=Math.sin(t)*radius;ring.push([p[0]+nx*c+bx*s,p[1]+ny*c+by*s,p[2]+nz*c+bz*s]);}
  rings.push(ring);
 }
 return loft(rings).geo;
}
/** Thin aerofoil along the span: `at(t)` gives leading edge x, height y, chord and how much higher the trailing edge sits. */
function wing(z0:number,z1:number,steps:number,at:(t:number)=>{x:number;y:number;chord:number;lift:number;thick?:number}){
 const rings:V3[][]=[];
 for(let i=0;i<=steps;i++){const t=i/steps,z=z0+(z1-z0)*t,{x,y,chord,lift,thick=.035}=at(t),ring:V3[]=[];
  // upper surface front to back, then lower surface back to front
  for(const [s,side] of [[0,0],[.12,1],[.4,1],[.75,1],[1,0],[.75,-1],[.4,-1],[.12,-1]] as [number,number][]){const h=side*thick*(side>0?.75:.25)*Math.sin(Math.PI*Math.min(1,s*1.15))*(1-s*.6);ring.push([x-chord*s,y+lift*s+h,z]);}
  rings.push(ring);}
 const {geo,caps}=loft(rings,{capStart:true,capEnd:true});return [geo,caps!];
}
/** Lathe around an axis parallel to z through (x,y): profile of [radius, z] pairs. */
function lathe(cx:number,cy:number,cz:number,profile:[number,number][],segs=20){
 const rings:V3[][]=profile.map(([r,z])=>Array.from({length:segs},(_,j)=>{const t=j/segs*Math.PI*2;return [cx+Math.cos(t)*r,cy+Math.sin(t)*r,cz+z] as V3;}));
 return loft(rings).geo;
}
function disc(cx:number,cy:number,cz:number,r0:number,r1:number,segs=20){
 const pos:number[]=[];for(let j=0;j<segs;j++){const a=j/segs*Math.PI*2,b=(j+1)/segs*Math.PI*2,p=(r:number,t:number)=>[cx+Math.cos(t)*r,cy+Math.sin(t)*r,cz];
  if(r0<=0)pos.push(cx,cy,cz,...p(r1,a),...p(r1,b));else pos.push(...p(r0,a),...p(r1,a),...p(r1,b),...p(r0,a),...p(r1,b),...p(r0,b));}
 const g=new BufferGeometry();g.setAttribute('position',new Float32BufferAttribute(pos,3));g.computeVertexNormals();return g;
}
function ellipsoid(cx:number,cy:number,cz:number,rx:number,ry:number,rz:number,rows=8,segs=12){
 const rings:V3[][]=[];for(let i=1;i<rows;i++){const a=i/rows*Math.PI,y=Math.cos(a),r=Math.sin(a);rings.push(Array.from({length:segs},(_,j)=>{const t=j/segs*Math.PI*2;return [cx+Math.cos(t)*r*rx,cy+y*ry,cz+Math.sin(t)*r*rz] as V3;}));}
 return loft(rings,{capStart:true,capEnd:true});
}

export const FRONT_AXLE=1.75,REAR_AXLE=-1.85,WHEEL_R=.36;
const WHEELS:{x:number;z:number;w:number}[]=[{x:FRONT_AXLE,z:.8175,w:.305},{x:FRONT_AXLE,z:-.8175,w:.305},{x:REAR_AXLE,z:.7975,w:.405},{x:REAR_AXLE,z:-.7975,w:.405}];

type Shared={body:BufferGeometry;marks:BufferGeometry};
const shared:{full?:Shared;lite?:Shared;users:number}={users:0};
/** The car geometry (built once, shared by every car) and the tyre-marking rings. The lite version (about a third of
 * the triangles: no suspension, mirrors, fences or beam wing, coarser curves) is drawn for cars far from the camera. */
function carGeometry(lite=false):Shared{
 const known=lite?shared.lite:shared.full;if(known)return known;
 const b=new Builder(),addAll=(list:(BufferGeometry|null)[],paint:Paint)=>{for(const g of list)if(g)b.add(g,paint);};
 const both=(make:(side:1|-1)=>void)=>{make(1);make(-1);};
 // monocoque and nose
 const chassis=[[2.70,.145,.035,.035,.05],[2.64,.15,.06,.055,.10],[2.45,.19,.09,.08,.14],[2.15,.26,.12,.11,.18],[1.80,.34,.16,.14,.22],[1.40,.42,.20,.17,.26],[1.0,.47,.23,.19,.30],[.5,.49,.23,.21,.34],[0,.49,.23,.21,.36],[-.4,.49,.23,.21,.33]].filter((_,i)=>!lite||i%2===0||i===1).map(([x,y,t,bt,h])=>ringX(x,y,t,bt,h,lite?8:16));
 {const {geo,caps}=loft(chassis,{capStart:true,capEnd:true});addAll([geo,caps],'body');}
 // engine cover with the airbox: the front face is the intake
 const cover=[[-.22,.80,.18,.12,.11],[-.40,.78,.23,.2,.17],[-.70,.72,.24,.24,.24],[-1.1,.64,.20,.24,.27],[-1.5,.56,.14,.20,.22],[-1.9,.48,.09,.14,.14],[-2.22,.42,.06,.08,.07]].map(([x,y,t,bt,h])=>ringX(x,y,t,bt,h,lite?8:14,2.4));
 {const {geo,caps}=loft(cover,{capStart:true,capEnd:true});b.add(geo,'body');
  // split the caps: intake dark, rear closed in body colour
  const intake=loft([cover[0].map(p=>[p[0]+.002,p[1],p[2]*.8] as V3),cover[0]],{capStart:true});b.add(intake.geo,'body');if(intake.caps)b.add(intake.caps,S.inlet);if(caps)b.add(caps,'body');}
 // sidepods with the undercut (one per side)
 const pod=(side:1|-1)=>{
  const sec=(x:number,top:number,zo:number,zu:number,zin=.26,bottom=.12,scale=1):V3[]=>{const h=top-bottom,c=(y:number,z:number):V3=>{const cy=(top+bottom)/2,cz=(zo+zin)/2;return [x,cy+(y-cy)*scale,(cz+(z-cz)*scale)*side];};
   return [c(top,zin),c(top,zo-.10),c(top-.04*h,zo-.03),c(top-.16*h,zo),c(top-.36*h,zo-.03),c(top-.56*h,zo-.14),c(bottom+.30*h,zu+.04),c(bottom+.1*h,zu),c(bottom,zu-.03),c(bottom,zin)];};
  const rings=[sec(.66,.63,.66,.46,.26,.12,.9),sec(.62,.64,.68,.44),sec(.45,.67,.72,.40),sec(0,.66,.72,.34),sec(-.5,.60,.63,.30),sec(-1.0,.50,.49,.27),sec(-1.45,.40,.35,.24,.22),sec(-1.8,.33,.25,.20,.16)];
  const used=lite?rings.filter((_,i)=>[0,2,3,5,7].includes(i)):rings;
  const {geo}=loft(side>0?used:used.map(r=>[...r].reverse()));b.add(geo,'body');
  const front=loft([rings[0].map(p=>[p[0]+.001,p[1],p[2]] as V3),rings[0]],{capStart:true});if(front.caps)b.add(front.caps,S.inlet);b.add(front.geo,'body');
 };
 both(pod);
 // shark fin on the engine cover
 addAll(plate([[-.62,.97],[-1.55,1.0],[-2.12,.64],[-2.05,.50],[-1.4,.70],[-.7,.93]],'z',0,.014),'body');
 // T-camera on the airbox
 b.add(box(-.44,-.30,.99,1.045,-.045,.045),S.tcam);
 // cockpit opening, driver's helmet with visor
 {const pts:[number,number][]=Array.from({length:14},(_,i)=>{const t=i/14*Math.PI*2;return [.05+Math.cos(t)*.38,Math.sin(t)*.235];});const top=plate(pts,'y',.728,.012);addAll(top,S.cockpit);}
 {const {geo,caps}=ellipsoid(-.02,.83,0,.13,.125,.12,lite?4:7,lite?6:12);
  // visor band: faces looking forward in a strip across the eyes
  const flat=geo.toNonIndexed(),p=flat.getAttribute('position').array as ArrayLike<number>,visor:number[]=[],shell:number[]=[];
  for(let t=0;t<p.length;t+=9){const cx=(p[t]+p[t+3]+p[t+6])/3,cy=(p[t+1]+p[t+4]+p[t+7])/3;const tri=Array.from({length:9},(_,k)=>p[t+k]);(cx>.04&&cy>.82&&cy<.89?visor:shell).push(...tri);}
  for(const [arr,paint] of [[visor,S.visor],[shell,S.helmet]] as [number[],number][]){const g=new BufferGeometry();g.setAttribute('position',new Float32BufferAttribute(arr,3));g.computeVertexNormals();b.add(g,paint);}
  flat.dispose();geo.dispose();if(caps)b.add(caps,S.helmet);}
 // halo: centre pillar and the hoop
 {const hoop=(side:1|-1):V3[]=>{const pts:V3[]=[[.52,.70,0],[.49,.82,0],[.43,.90,0]];for(let i=1;i<=9;i++){const a=i/9*Math.PI*.82;pts.push([.06+Math.cos(a)*.37,.93-Math.sin(a)*.02,Math.sin(a)*.25*side]);}pts.push([-.30,.80,.27*side],[-.33,.72,.28*side]);return pts;};
  b.add(tube(hoop(1),.03,lite?3:6),S.halo);b.add(tube(hoop(-1).slice(2),.03,lite?3:6),S.halo);}
 // mirrors on stalks from the sidepods
 if(!lite)both(side=>{const r=[ringX(.46,.80,.02,.02,.05,10,2.2,.57*side),ringX(.42,.80,.04,.035,.095,10,2.2,.57*side),ringX(.33,.80,.04,.035,.095,10,2.2,.57*side)];const {geo,caps}=loft(r,{capStart:true,capEnd:true});b.add(geo,S.mirror);if(caps){b.add(caps,S.mirror);}
  b.add(tube([[.38,.66,.44*side],[.38,.74,.50*side],[.38,.78,.54*side]],.012,4),S.carbon);});
 // floor with its edge, plank, diffuser
 addAll(plate([[1.40,.28],[1.25,.66],[.9,.80],[-1.32,.80],[-1.50,.72],[-1.50,-.72],[-1.32,-.80],[.9,-.80],[1.25,-.66],[1.40,-.28]],'y',.05,.03),S.carbon);
 both(s=>{addAll(plate([[.9,.05],[-1.3,.05],[-1.3,.13],[-.2,.15],[.9,.11]],'z',.80*s,.014),S.carbon);
  // front floor fences under the sidepod inlet
  if(!lite)addAll(plate([[1.25,.05],[.7,.05],[.7,.16],[1.2,.12]],'z',.42*s,.012),S.carbon);});
 b.add(hexa([[-1.50,.065,.52],[-1.50,.065,-.52],[-2.36,.33,-.52],[-2.36,.33,.52],[-1.50,.09,.52],[-1.50,.09,-.52],[-2.36,.355,-.52],[-2.36,.355,.52]]),S.carbon);
 for(const z of lite?[]:[-.52,-.24,.24,.52])addAll(plate([[-1.5,.06],[-2.36,.33],[-2.36,.20],[-1.7,.06]],'z',z,.012),S.carbon);
 // gearbox, crash structure and rain light
 b.add(hexa([[-1.75,.20,.14],[-1.75,.20,-.14],[-2.52,.24,-.07],[-2.52,.24,.07],[-1.75,.44,.14],[-1.75,.44,-.14],[-2.52,.40,-.07],[-2.52,.40,.07]]),S.carbon);
 b.add(box(-2.57,-2.52,.27,.36,-.05,.05),S.light);
 // rear wing: endplates, main plane, DRS flap, beam wing and the pylon
 both(s=>addAll(plate([[-2.28,.42],[-2.24,.80],[-2.31,.95],[-2.46,1.0],[-2.74,1.0],[-2.80,.93],[-2.80,.42]],'z',.53*s,.018),S.endplate));
 addAll(wing(-.52,.52,lite?3:10,t=>{const c=1-(2*t-1)**2;return {x:-2.36,y:.79-.035*c,chord:.27,lift:.07};}),S.rwing);
 addAll(wing(-.52,.52,lite?3:10,t=>{const c=1-(2*t-1)**2;return {x:-2.585,y:.885-.03*c,chord:.19,lift:.08,thick:.025};}),S.rflap);
 if(!lite)addAll(wing(-.42,.42,4,()=>({x:-2.40,y:.40,chord:.16,lift:.03,thick:.025})),S.carbon);
 if(!lite)addAll(wing(-.42,.42,4,()=>({x:-2.55,y:.47,chord:.13,lift:.04,thick:.02})),S.carbon);
 addAll(plate([[-2.44,.40],[-2.40,.60],[-2.46,.78],[-2.58,.78],[-2.56,.40]],'z',0,.02),S.carbon);
 // front wing: full-width main plane, three flaps rising towards the endplates, endplates
 addAll(wing(-.97,.97,lite?4:14,t=>{const r=Math.abs(2*t-1);return {x:2.86-.03*r,y:.075+.03*r*r,chord:.28-.05*r,lift:.03};}),S.fmain);
 for(let k=0;k<(lite?1:3);k++)both(s=>{const w=wing(.12*s,.965*s,lite?2:5,t=>({x:2.66-k*.105-.05*t,y:.115+k*.055+(.05+k*.025)*t*t,chord:.16-k*.02,lift:.05+k*.02,thick:.025}));addAll(w,S.fwing);});
 both(s=>addAll(plate([[2.88,.04],[2.88,.12],[2.70,.29],[2.40,.33],[2.30,.24],[2.30,.04]],'z',.975*s,.016),S.endplate));
 // suspension: wishbones, push / pull rods, track rods
 if(!lite)both(s=>{
  const arm=(a:V3,c:V3)=>b.add(tube([a,c],.016,4),S.carbon);
  arm([1.55,.42,.24*s],[1.75,.44,.68*s]);arm([1.98,.40,.22*s],[1.75,.44,.68*s]);arm([1.55,.24,.22*s],[1.75,.22,.68*s]);arm([1.98,.22,.18*s],[1.75,.22,.68*s]);arm([1.62,.52,.22*s],[1.76,.22,.66*s]);arm([1.90,.30,.20*s],[1.88,.32,.68*s]);
  arm([-1.62,.42,.14*s],[-1.85,.46,.62*s]);arm([-2.08,.40,.12*s],[-1.85,.46,.62*s]);arm([-1.62,.22,.16*s],[-1.85,.20,.62*s]);arm([-2.08,.22,.12*s],[-1.85,.20,.62*s]);arm([-1.70,.25,.14*s],[-1.86,.46,.6*s]);
 });
 // wheels: tyre with rounded shoulders, wheel covers, front wheel-wake winglets
 for(const w of WHEELS){const out=Math.sign(w.z),h=w.w/2,r=WHEEL_R,rim=.228;
  const profile:[number,number][]=lite?([[rim,-h],[r-.01,-h],[r,-h+.02],[r,h-.02],[r-.01,h],[rim,h]] as [number,number][]).filter((_,i)=>i!==1&&i!==4):[[rim,-h],[r-.035,-h],[r-.008,-h+.02],[r,-h+.06],[r,h-.06],[r-.008,h-.02],[r-.035,h],[rim,h]] as [number,number][];
  b.add(lathe(w.x,r,w.z,profile.map(([a,z])=>[a,z*out]) as [number,number][],lite?9:16),S.rubber);
  b.add(disc(w.x,r,w.z+h*out-.004*out,0,rim,lite?9:16),S.rim);if(!lite)b.add(disc(w.x,r,w.z-h*out+.004*out,0,rim,8),S.rim);
  if(w.x>0&&!lite)b.add(box(w.x-.20,w.x+.16,.735,.755,Math.min(w.z-h*.8*out,w.z+h*.8*out),Math.max(w.z-h*.8*out,w.z+h*.8*out)),S.carbon);
 }
 const body=b.build();
 // tyre markings: a coloured ring on each outer sidewall, drawn with the compound's colour
 const m=new Builder();for(const w of WHEELS){const out=Math.sign(w.z);m.add(disc(w.x,WHEEL_R,w.z+(w.w/2+.0015)*out,.27,.30,lite?9:16),S.carbon);}
 const marks=m.build();marks.deleteAttribute('uv');
 const made={body,marks};if(lite)shared.lite=made;else shared.full=made;return made;
}

// ---------- livery texture ----------
type Ctx=CanvasRenderingContext2D;
const px=(x:number)=>(XMAX-x)/LEN*TW,topY=(z:number)=>(z+ZH)/(2*ZH)*TOP,sideY=(y:number,right:boolean)=>TOP+(right?SIDE:0)+(YMAX-y)/YMAX*SIDE;
function topPoly(ctx:Ctx,pts:[number,number][],colour:string){ctx.fillStyle=colour;ctx.beginPath();pts.forEach(([x,z],i)=>i?ctx.lineTo(px(x),topY(z)):ctx.moveTo(px(x),topY(z)));ctx.closePath();ctx.fill();}
function sidePoly(ctx:Ctx,pts:[number,number][],colour:string,which:'L'|'R'|'B'='B'){for(const right of which==='B'?[false,true]:[which==='R']){ctx.fillStyle=colour;ctx.beginPath();pts.forEach(([x,y],i)=>i?ctx.lineTo(px(x),sideY(y,right)):ctx.moveTo(px(x),sideY(y,right)));ctx.closePath();ctx.fill();}}
function clipRegion(ctx:Ctx,region:0|1|2,draw:()=>void){ctx.save();ctx.beginPath();ctx.rect(0,region===0?0:TOP+(region-1)*SIDE,TW,region===0?TOP:SIDE);ctx.clip();draw();ctx.restore();}
const F=XMAX+.1,R=XMIN-.1;
function waistAt(w:[number,number,number],x:number){return x>.6?w[1]+(w[0]-w[1])*(x-.6)/(XMAX-.6):w[1]+(w[2]-w[1])*(.6-x)/(.6-XMIN);}
function waistLine(w:[number,number,number],offset=0):[number,number][]{return [F,2,1,.6,0,-1,-2,R].map(x=>[x,waistAt(w,x)+offset] as [number,number]);}

/** Zone livery of a grid team. */
function paintScheme(ctx:Ctx,s:CarScheme){
 ctx.fillStyle=s.base;ctx.fillRect(0,0,TW,SROW);
 if(s.left||s.right){if(s.left){ctx.fillStyle=s.left;ctx.fillRect(0,0,TW,TOP/2);ctx.fillRect(0,TOP,TW,SIDE);}if(s.right){ctx.fillStyle=s.right;ctx.fillRect(0,TOP/2,TW,TOP/2);ctx.fillRect(0,TOP+SIDE,TW,SIDE);}}
 if(s.pods){topPoly(ctx,[[.75,.37],[.75,1],[-1.85,1],[-1.85,.37]],s.pods);topPoly(ctx,[[.75,-.37],[.75,-1],[-1.85,-1],[-1.85,-.37]],s.pods);sidePoly(ctx,[[.75,0],[.75,.70],[-.2,.69],[-1.0,.53],[-1.9,.37],[-1.9,0]],s.pods);}
 if(s.cover){topPoly(ctx,[[-.2,-.37],[-.2,.37],[R,.37],[R,-.37]],s.cover);sidePoly(ctx,[[-.15,YMAX],[-.15,.70],[-1.0,.53],[-1.9,.37],[R,.30],[R,YMAX]],s.cover);}
 if(s.nose){const to=s.noseTo??1.2;topPoly(ctx,[[F,-1],[F,1],[to,1],[to,-1]],s.nose);sidePoly(ctx,[[F,0],[F,YMAX],[to,YMAX],[to,0]],s.nose);}
 if(s.band&&s.bandAt){const [a,c]=s.bandAt;topPoly(ctx,[[a,-1],[a,1],[c,1],[c,-1]],s.band);sidePoly(ctx,[[a,0],[a,YMAX],[c,YMAX],[c,0]],s.band);}
 if(s.lower){const w=s.waist??[.18,.36,.34];sidePoly(ctx,[[F,-.1],...waistLine(w),[R,-.1]],s.lower);}
 if(s.pin){const w=s.waist??[.18,.36,.34];sidePoly(ctx,[...waistLine(w,.035),...waistLine(w,.012).reverse()],s.pin);}
 if(s.spine){const h=(s.spineWidth??.04)/2;topPoly(ctx,[[F,-h],[F,h],[R,h],[R,-h]],s.spine);sidePoly(ctx,[[-.5,1.03],[-.5,.99],[-2.15,.62],[-2.15,.66]],s.spine);}
}
/** The pattern of the team-creation editor, in its own 200 × 205 frame (x across the car, y from nose to tail). */
function designPattern(ctx:Ctx,d:TeamDesign){
 const a=d.carPrimary,b=d.carSecondary,c=d.carAccent??d.accent,balance=d.liveryBalance??50,band=6+balance*.25;
 ctx.fillStyle=a;ctx.fillRect(-60,-10,320,225);ctx.fillStyle=b;
 const rect=(x:number,y:number,w:number,h:number,fill=b)=>{ctx.fillStyle=fill;ctx.fillRect(x,y,w,h);};
 const poly=(pts:number[],fill=b)=>{ctx.fillStyle=fill;ctx.beginPath();for(let i=0;i<pts.length;i+=2)i?ctx.lineTo(pts[i],pts[i+1]):ctx.moveTo(pts[i],pts[i+1]);ctx.closePath();ctx.fill();};
 switch(d.livery){
  case 'stripes':for(const x of [70,130])rect(x-band/2,-10,band,225);break;
  case 'hoops':for(const y of [35,90,145])rect(-60,y,320,band);break;
  case 'halves':rect(50+balance,-10,260,225);break;
  case 'sash':poly([-50,0,-50+band*4,0,250,205,250-band*4,205]);break;
  case 'tricolor':rect(50+balance/2,-10,210,225);rect(150-balance/2,-10,160,225,c);break;
  case 'chevron':poly([-60,30-balance*.6,100,30+balance,260,30-balance*.6,260,30-balance*.6+band,100,30+balance+band,-60,30-balance*.6+band]);poly([-60,115-balance*.6,100,115+balance,260,115-balance*.6,260,115-balance*.6+band,100,115+balance+band,-60,115-balance*.6+band],c);break;
  case 'gradient':{const g=ctx.createLinearGradient(0,0,200,205);g.addColorStop(0,a);g.addColorStop(Math.max(0,Math.min(1,balance/100)),b);g.addColorStop(1,c);ctx.fillStyle=g;ctx.fillRect(-60,-10,320,225);break;}
  case 'nose':rect(-60,-10,320,10+balance*1.5);rect(-60,145,320,70,c);break;
  case 'checker':for(let i=0;i<36;i++){const x=i%6,y=Math.floor(i/6);if((x+y)%2===0)rect(x*34,y*35,34,35,y>3?c:b);}break;
 }
 if(['stripes','hoops','sash','halves'].includes(d.livery))rect(97,-10,6,225,c);
}
/** Draws the editor pattern over the top view and both side views. The sides are the top view folded down. */
function paintDesign(ctx:Ctx,d:TeamDesign){
 // pattern frame: y 8 → nose tip, y 190 → rear wing (as in the editor's car outline)
 const along=(x:number)=>8+(XMAX-x)/LEN*182,k=TW/(along(XMIN)-along(XMAX));
 const ex=-along(XMAX)*k;
 // top: pattern x 0..200 ↔ z -1..1
 clipRegion(ctx,0,()=>{ctx.setTransform(0,TOP/200,k,0,ex,0);designPattern(ctx,d);});
 // sides: bottom of the body at the outer edge of the pattern, the top of the body meets the top view's edge
 clipRegion(ctx,1,()=>{const y0=TOP+SIDE;ctx.setTransform(0,-SIDE/YMAX*.0125,k,0,ex,y0);designPattern(ctx,d);});
 clipRegion(ctx,2,()=>{const y0=TOP+SIDE*2;ctx.setTransform(0,SIDE/YMAX*.0125,k,0,ex,y0-SIDE/YMAX*.0125*200);designPattern(ctx,d);});
 ctx.setTransform(1,0,0,1,0,0);
}
function numberText(ctx:Ctx,text:string,colour:string,cx:number,cy:number,height:number,rotate:number,flip:boolean){
 ctx.save();ctx.translate(cx,cy);ctx.rotate(rotate);if(flip)ctx.scale(-1,1);
 ctx.font=`italic 900 ${Math.round(height)}px "Arial Black",Arial,system-ui,sans-serif`;ctx.textAlign='center';ctx.textBaseline='middle';
 ctx.lineWidth=Math.max(2,height*.09);ctx.strokeStyle=contrastOn(colour)==='#ffffff'?'rgba(255,255,255,.4)':'rgba(0,0,0,.45)';ctx.strokeText(text,0,0);ctx.fillStyle=colour;ctx.fillText(text,0,0);ctx.restore();
}
const swatchColours=(s:CarScheme,seat:number):string[]=>{const out:string[]=[];
 out[S.carbon]='#1e2125';out[S.rubber]='#202123';out[S.rim]='#2c3036';out[S.inlet]='#07080a';out[S.fwing]=s.fwing;out[S.fmain]=s.fmain;out[S.rwing]=s.rwing;out[S.rflap]=s.rflap;out[S.endplate]=s.endplate;
 out[S.halo]=s.halo;out[S.mirror]=s.mirror;out[S.helmet]=s.helmet;out[S.visor]='#10151c';out[S.tcam]=seat?'#e9ff1f':'#16181b';out[S.light]='#ff2b2b';out[S.cockpit]='#0c0d0f';return out;};

/** Paints one car's livery into a canvas (team livery, driver number, camera colour by seat). */
export function paintLivery(livery:CarLivery,number:number,seat:number,canvas?:HTMLCanvasElement){
 const c=canvas??document.createElement('canvas');c.width=TW;c.height=TH;const ctx=c.getContext('2d')!;
 const s=livery.scheme;
 if(livery.design)paintDesign(ctx,livery.design);else paintScheme(ctx,s);
 swatchColours(s,seat).forEach((colour,i)=>{ctx.fillStyle=colour;ctx.fillRect(i*SW,SROW,SW,TH-SROW);});
 const text=String(number);
 // numbers: nose top (read from in front), nose sides and the shark fin
 numberText(ctx,text,s.number,px(2.02),topY(0),TOP*.11,Math.PI/2,true);
 for(const right of [false,true]){numberText(ctx,text,s.number,px(2.08),sideY(.305,right),SIDE*.15,0,right);numberText(ctx,text,s.number,px(-1.22),sideY(.885,right),SIDE*.14,0,right);}
 return c;
}

// ---------- car objects ----------
export type CarLook={livery:CarLivery;number:number;seat:number};
const markMaterials:Record<string,any>={};
function markMaterial(tyre:string){return markMaterials[tyre]??=new MeshLambertMaterial({color:new Color(TYRE_COLOURS[tyre]??'#f1f3f6')});}
/** One car: a group with the body and tyre-marking meshes. `scale` maps metres to scene units. */
export class Car3D{
 readonly group=new Group();private body:any;private marks:any;private liteBody:any;private liteMarks:any;private lite=false;private material:any;private texture:any;private tyre='';private look='';private faded=false;
 constructor(look:CarLook,tyre:string,scale:number){
  const geo=carGeometry(),lite=carGeometry(true);shared.users++;
  this.material=new MeshLambertMaterial({side:DoubleSide});
  this.body=new Mesh(geo.body,this.material);this.marks=new Mesh(geo.marks,markMaterial(tyre));this.tyre=tyre;
  this.liteBody=new Mesh(lite.body,this.material);this.liteMarks=new Mesh(lite.marks,this.marks.material);this.liteBody.visible=this.liteMarks.visible=false;
  this.group.add(this.body,this.marks,this.liteBody,this.liteMarks);this.group.scale.setScalar(scale);
  this.setLook(look);
 }
 setLook(look:CarLook){
  const key=`${look.livery.key}|${look.number}|${look.seat}`;if(key===this.look)return;this.look=key;
  const canvas=paintLivery(look.livery,look.number,look.seat),texture=new CanvasTexture(canvas);texture.colorSpace=SRGBColorSpace;texture.anisotropy=4;
  this.texture?.dispose();this.texture=texture;this.material.map=texture;this.material.needsUpdate=true;
 }
 setTyre(tyre:string){if(tyre&&tyre!==this.tyre){this.tyre=tyre;this.marks.material=this.liteMarks.material=markMaterial(tyre);}}
 /** Far from the camera the lite model is drawn. */
 setLite(lite:boolean){if(lite===this.lite)return;this.lite=lite;this.show();}
 setFaded(out:boolean){if(out===this.faded)return;this.faded=out;this.material.transparent=out;this.material.opacity=out?.35:1;this.material.needsUpdate=true;this.show();}
 private show(){this.body.visible=!this.lite;this.liteBody.visible=this.lite;this.marks.visible=!this.lite&&!this.faded;this.liteMarks.visible=this.lite&&!this.faded;}
 /** Frees this car's texture and material; the shared geometry goes when the last car is disposed. */
 dispose(){this.group.removeFromParent();this.texture?.dispose();this.material.dispose();this.texture=null;
  if(--shared.users<=0){for(const g of [shared.full,shared.lite])if(g){g.body.dispose();g.marks.dispose();}shared.full=shared.lite=undefined;shared.users=0;for(const k of Object.keys(markMaterials)){markMaterials[k].dispose();delete markMaterials[k];}}}
}
/** Triangle count of one car (body + markings) and its size in metres (length, height, width), for tests. */
export function carTriangles(lite=false){const g=carGeometry(lite);return (g.body.getAttribute('position').count+g.marks.getAttribute('position').count)/3;}
export function carSize(){const g=carGeometry().body;g.computeBoundingBox();const {min,max}=g.boundingBox!;return [max.x-min.x,max.y-min.y,max.z-min.z].map(v=>Math.round(v*1000)/1000);}
