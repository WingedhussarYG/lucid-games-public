// A crowd of low-poly people drawn with three instanced meshes (limbs, heads, shirt numbers) plus blob shadows,
// whatever their number. Each figure is posed on the CPU from a Pose (see motion.ts); no skeletons, no animation files.
import {BufferGeometry,CanvasTexture,CircleGeometry,Color,CylinderGeometry,DoubleSide,DynamicDrawUsage,Euler,Float32BufferAttribute,Group,InstancedBufferAttribute,InstancedMesh,Matrix4,MeshBasicMaterial,MeshLambertMaterial,SRGBColorSpace,SphereGeometry,Vector3} from './three';
import {P,newPose,type Pose} from './motion';

export type FigureLook={shirt:string;sleeves?:string;shorts:string;socks:string;skin:string;hair:string;boots?:string;number?:string|number;numberColour?:string};
const LIMBS=10,BALLS=4,COLS=8,ROWS=8,CELL=64;
// body measures in metres, for a figure about 1.8 m tall
const HIP=.92,THIGH=.44,SHIN=.44,TORSO=.56,UPPER=.29,FORE=.27;

export class FigureSet{
 readonly object=new Group();
 readonly count:number;
 /** Per figure: x, z on the ground, facing (radians, 0 = +z), size factor. */
 readonly x:Float32Array;readonly z:Float32Array;readonly yaw:Float32Array;readonly size:Float32Array;
 readonly poses:Pose[];
 /** World position of each right hand after commit(), for props such as a card. */
 readonly hand:Float32Array;
 /* eslint-disable @typescript-eslint/no-explicit-any */
 private limbs:any;private balls:any;private marks:any;private shadows:any;private atlas:HTMLCanvasElement;private texture:any;
 private shown:Uint8Array;
 private a=new Matrix4();private b=new Matrix4();private c=new Matrix4();private d=new Matrix4();private pelvis=new Matrix4();private chest=new Matrix4();private e=new Euler();private colour=new Color();
 constructor(count:number,scale=1.2){
  this.count=count;this.x=new Float32Array(count);this.z=new Float32Array(count);this.yaw=new Float32Array(count);this.size=new Float32Array(count).fill(scale);
  this.poses=Array.from({length:count},newPose);this.hand=new Float32Array(count*3);this.shown=new Uint8Array(count).fill(1);
  const skinless=new MeshLambertMaterial();
  this.limbs=new InstancedMesh(new CylinderGeometry(.5,.5,1,7,1),skinless,count*LIMBS);
  this.balls=new InstancedMesh(new SphereGeometry(.5,9,7),skinless,count*BALLS);
  // shirt numbers: one quad on the chest and one on the back, each instance picks its cell of a shared atlas
  const quad=new BufferGeometry(),w=.2,h=.24,zf=.135;
  quad.setAttribute('position',new Float32BufferAttribute([-w/2,.2,zf,w/2,.2,zf,w/2,.2+h*.6,zf,-w/2,.2+h*.6,zf, w*.7,.18,-zf,-w*.7,.18,-zf,-w*.7,.18+h,-zf,w*.7,.18+h,-zf],3));
  quad.setAttribute('uv',new Float32BufferAttribute([0,0,1,0,1,1,0,1,0,0,1,0,1,1,0,1],2));
  quad.setAttribute('normal',new Float32BufferAttribute([0,0,1,0,0,1,0,0,1,0,0,1,0,0,-1,0,0,-1,0,0,-1,0,0,-1],3));
  quad.setIndex([0,1,2,0,2,3,4,5,6,4,6,7]);
  const cells=new Float32Array(count);for(let i=0;i<count;i++)cells[i]=i;
  quad.setAttribute('cell',new InstancedBufferAttribute(cells,1));
  this.atlas=document.createElement('canvas');this.atlas.width=COLS*CELL;this.atlas.height=ROWS*CELL;
  this.texture=new CanvasTexture(this.atlas);this.texture.colorSpace=SRGBColorSpace;
  const ink=new MeshBasicMaterial({map:this.texture,transparent:true,alphaTest:.35,side:DoubleSide});
  ink.onBeforeCompile=(shader:any)=>{shader.vertexShader='attribute float cell;\n'+shader.vertexShader.replace('#include <uv_vertex>',`#include <uv_vertex>\n vMapUv=(vMapUv+vec2(mod(cell,${COLS}.0),${ROWS-1}.0-floor(cell/${COLS}.0)))/vec2(${COLS}.0,${ROWS}.0);`);};
  this.marks=new InstancedMesh(quad,ink,count);
  const disc=new CircleGeometry(.42,12);disc.rotateX(-Math.PI/2);
  this.shadows=new InstancedMesh(disc,new MeshBasicMaterial({color:0x000000,transparent:true,opacity:.28,depthWrite:false}),count);
  for(const mesh of [this.limbs,this.balls,this.marks,this.shadows]){mesh.instanceMatrix.setUsage(DynamicDrawUsage);mesh.frustumCulled=false;this.object.add(mesh);}
  this.shadows.renderOrder=1;
  for(let i=0;i<count;i++)this.setLook(i,{shirt:'#888',shorts:'#444',socks:'#888',skin:'#c99a7a',hair:'#222'});
 }
 setLook(i:number,look:FigureLook){
  const set=(mesh:any,at:number,css:string)=>mesh.setColorAt(at,this.colour.set(css));
  const l=i*LIMBS,s=i*BALLS,sleeves=look.sleeves||look.shirt;
  set(this.limbs,l,look.shirt);set(this.limbs,l+1,look.shorts);
  set(this.limbs,l+2,sleeves);set(this.limbs,l+3,look.skin);set(this.limbs,l+4,sleeves);set(this.limbs,l+5,look.skin);
  set(this.limbs,l+6,look.skin);set(this.limbs,l+7,look.socks);set(this.limbs,l+8,look.skin);set(this.limbs,l+9,look.socks);
  set(this.balls,s,look.skin);set(this.balls,s+1,look.hair);set(this.balls,s+2,look.boots||'#16181c');set(this.balls,s+3,look.boots||'#16181c');
  this.limbs.instanceColor.needsUpdate=this.balls.instanceColor.needsUpdate=true;
  const g=this.atlas.getContext('2d')!,cx=i%COLS*CELL,cy=Math.floor(i/COLS)*CELL;
  g.clearRect(cx,cy,CELL,CELL);
  if(look.number!==undefined&&look.number!==''){g.font='700 46px sans-serif';g.textAlign='center';g.textBaseline='middle';g.fillStyle=look.numberColour||'#fff';g.fillText(String(look.number).slice(0,2),cx+CELL/2,cy+CELL/2+3,CELL-6);}
  this.texture.needsUpdate=true;
 }
 show(i:number,on:boolean){this.shown[i]=on?1:0;}
 setShadows(on:boolean){this.shadows.visible=on;}
 /** Writes every instance matrix from the current positions and poses. Call once per frame. */
 commit(){
  const {a,b,c,d,pelvis,chest,e}=this;
  for(let i=0;i<this.count;i++){
   const p=this.poses[i],k=this.shown[i]?this.size[i]:0,l=i*LIMBS,s=i*BALLS;
   if(!k){a.makeScale(0,0,0);for(let j=0;j<LIMBS;j++)this.limbs.setMatrixAt(l+j,a);for(let j=0;j<BALLS;j++)this.balls.setMatrixAt(s+j,a);this.marks.setMatrixAt(i,a);this.shadows.setMatrixAt(i,a);continue;}
   // pelvis: place, face, then lean (forwards +) and roll
   pelvis.makeRotationFromEuler(e.set(p[P.lean],this.yaw[i]+p[P.twist],p[P.roll],'YXZ'));
   pelvis.scale(this.v.set(k,k,k));
   pelvis.setPosition(this.x[i],Math.max(.12*k,(HIP+p[P.y])*k),this.z[i]);
   // chest frame sits on the pelvis and bends at the waist
   chest.multiplyMatrices(pelvis,b.makeRotationX(p[P.spine]).setPosition(0,.04,0));
   this.part(this.limbs,l,chest,0,TORSO/2,0,.4,TORSO,.25);
   this.part(this.limbs,l+1,pelvis,0,-.05,0,.41,.3,.26);
   this.part(this.balls,s,chest,0,TORSO+.15,.01,.25,.27,.26);
   this.part(this.balls,s+1,chest,0,TORSO+.2,-.025,.265,.22,.265);
   this.marks.setMatrixAt(i,chest);
   for(let side=0;side<2;side++){
    const sign=side?-1:1;
    // arm: out sideways (armL/armR), then swing forwards (shL/shR), then elbow
    c.multiplyMatrices(chest,b.makeRotationFromEuler(e.set(-p[P.shL+side],0,sign*p[P.armL+side],'ZXY')).setPosition(sign*.245,TORSO-.05,0));
    this.part(this.limbs,l+2+side*2,c,0,-UPPER/2,0,.11,UPPER,.11);
    d.multiplyMatrices(c,b.makeRotationX(-p[P.elL+side]).setPosition(0,-UPPER,0));
    this.part(this.limbs,l+3+side*2,d,0,-FORE/2,0,.085,FORE,.085);
    if(side){const m=d.elements,hx=-FORE*m[4]+m[12],hy=-FORE*m[5]+m[13],hz=-FORE*m[6]+m[14];this.hand[i*3]=hx;this.hand[i*3+1]=hy;this.hand[i*3+2]=hz;}
    // leg: hip forwards (+), knee folds the shin back
    c.multiplyMatrices(pelvis,b.makeRotationFromEuler(e.set(-p[P.hipL+side],0,sign*p[P.sideL+side],'ZXY')).setPosition(sign*.105,-.08,0));
    this.part(this.limbs,l+6+side*2,c,0,-THIGH/2,0,.155,THIGH,.16);
    d.multiplyMatrices(c,b.makeRotationX(p[P.kneeL+side]).setPosition(0,-THIGH,0));
    this.part(this.limbs,l+7+side*2,d,0,-SHIN/2,0,.115,SHIN,.12);
    this.part(this.balls,s+2+side,d,0,-SHIN+.02,.065,.11,.09,.27);
   }
   a.makeScale(k,1,k).setPosition(this.x[i],.03,this.z[i]);this.shadows.setMatrixAt(i,a);
  }
  this.limbs.instanceMatrix.needsUpdate=this.balls.instanceMatrix.needsUpdate=this.marks.instanceMatrix.needsUpdate=this.shadows.instanceMatrix.needsUpdate=true;
 }
 private part(mesh:any,at:number,frame:any,x:number,y:number,z:number,w:number,h:number,depth:number){
  this.a.makeScale(w,h,depth).setPosition(x,y,z);this.c2.multiplyMatrices(frame,this.a);mesh.setMatrixAt(at,this.c2);
 }
 private c2=new Matrix4();private v=new Vector3();
 dispose(){for(const mesh of [this.limbs,this.balls,this.marks,this.shadows]){mesh.geometry.dispose();mesh.material.dispose();mesh.dispose?.();}this.texture.dispose();}
}
