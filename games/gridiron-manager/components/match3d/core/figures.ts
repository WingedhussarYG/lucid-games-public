// One dynamic mesh for all athletes plus shared number and shadow instances.
import {Athletes,type Sport} from './athlete';
import {BufferGeometry,CanvasTexture,CircleGeometry,DoubleSide,DynamicDrawUsage,Euler,Float32BufferAttribute,Group,InstancedBufferAttribute,InstancedMesh,Matrix4,MeshBasicMaterial,MeshLambertMaterial,SRGBColorSpace,Vector3} from './three';
import {P,newPose,type Pose} from './motion';

export type FigureLook={shirt:string;sleeves?:string;shorts:string;socks:string;skin:string;hair:string;boots?:string;number?:string|number;numberColour?:string};
const COLS=8,ROWS=8,CELL=64;
const HIP=.958;
export class FigureSet{
 readonly object=new Group();
 readonly count:number;
 /** Per figure: x, z on the ground, facing (radians, 0 = +z), size factor. */
 readonly x:Float32Array;readonly z:Float32Array;readonly yaw:Float32Array;readonly size:Float32Array;
 readonly poses:Pose[];
 /** World position of each right hand after commit(), for props such as a card. */
 readonly hand:Float32Array;
 /* eslint-disable @typescript-eslint/no-explicit-any */
 private athletes:Athletes;private marks:any;private shadows:any;private atlas:HTMLCanvasElement;private texture:any;
 private shown:Uint8Array;
 private a=new Matrix4();private b=new Matrix4();private c=new Matrix4();private d=new Matrix4();private pelvis=new Matrix4();private chest=new Matrix4();private e=new Euler();private frames=Array.from({length:14},()=>new Matrix4());
 constructor(count:number,scale=1.2,private sport:Sport='football'){
  this.count=count;this.x=new Float32Array(count);this.z=new Float32Array(count);this.yaw=new Float32Array(count);this.size=new Float32Array(count).fill(scale);
  this.poses=Array.from({length:count},newPose);this.hand=new Float32Array(count*3);this.shown=new Uint8Array(count).fill(1);
  this.athletes=new Athletes(count,sport);this.object.add(this.athletes.mesh);
  // shirt numbers: one quad on the chest and one on the back, each instance picks its cell of a shared atlas
  const quad=new BufferGeometry(),w=.2,h=.24,zf=sport==='gridiron'?.155:.135;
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
  for(const mesh of [this.marks,this.shadows]){mesh.instanceMatrix.setUsage(DynamicDrawUsage);mesh.frustumCulled=false;this.object.add(mesh);}
  this.shadows.renderOrder=1;
  for(let i=0;i<count;i++)this.setLook(i,{shirt:'#888',shorts:'#444',socks:'#888',skin:'#c99a7a',hair:'#222'});
 }
 setLook(i:number,look:FigureLook){
  this.athletes.dress(i,look);
  const g=this.atlas.getContext('2d')!,cx=i%COLS*CELL,cy=Math.floor(i/COLS)*CELL;
  g.clearRect(cx,cy,CELL,CELL);
  if(look.number!==undefined&&look.number!==''){g.font='700 46px sans-serif';g.textAlign='center';g.textBaseline='middle';g.fillStyle=look.numberColour||'#fff';g.fillText(String(look.number).slice(0,2),cx+CELL/2,cy+CELL/2+3,CELL-6);}
  this.texture.needsUpdate=true;
 }
 show(i:number,on:boolean){this.shown[i]=on?1:0;}
 setShadows(on:boolean){this.shadows.visible=on;}
 /** Writes every instance matrix from the current positions and poses. Call once per frame. */
 commit(){
  const {a,b,c,d,pelvis,chest,e,frames}=this,pads=this.sport==='gridiron';
  for(let i=0;i<this.count;i++){
   const p=this.poses[i],k=this.shown[i]?this.size[i]:0;
   if(!k){a.makeScale(0,0,0);this.athletes.hide(i);this.marks.setMatrixAt(i,a);this.shadows.setMatrixAt(i,a);continue;}
   pelvis.makeRotationFromEuler(e.set(p[P.lean],this.yaw[i]+p[P.twist],p[P.roll],'YXZ'));
   pelvis.scale(this.v.set(k,k,k));
   pelvis.setPosition(this.x[i],Math.max(.12*k,(HIP+p[P.y])*k),this.z[i]);
   chest.multiplyMatrices(pelvis,b.makeRotationX(p[P.spine]));
   frames[0].copy(pelvis);frames[1].copy(chest);this.marks.setMatrixAt(i,chest);
   for(let side=0;side<2;side++){
    const sign=side?-1:1,j=2+6*side,ax=sign*(pads?.245:.202),lx=sign*(pads?.106:.095);
    c.multiplyMatrices(chest,b.makeRotationFromEuler(e.set(-p[P.shL+side],0,sign*p[P.armL+side],'ZXY')).setPosition(ax,.47,0));
    this.bind(j,c,ax,.47);
    d.multiplyMatrices(c,b.makeRotationX(-.5*p[P.elL+side]).setPosition(0,-.254,0));
    this.bind(j+1,d,ax,.216);
    d.multiply(b.makeRotationX(-.5*p[P.elL+side]));
    this.bind(j+2,d,ax,.216);
    if(side){const m=d.elements;for(let r=0;r<3;r++)this.hand[i*3+r]=m[12+r]-.315*m[4+r]+.011*m[8+r];}
    c.multiplyMatrices(pelvis,b.makeRotationFromEuler(e.set(-p[P.hipL+side],0,sign*p[P.sideL+side],'ZXY')).setPosition(lx,-.06,0));
    this.bind(j+3,c,lx,-.06);
    d.multiplyMatrices(c,b.makeRotationX(.5*p[P.kneeL+side]).setPosition(0,-.424,0));
    this.bind(j+4,d,lx,-.484);
    d.multiply(b.makeRotationX(.5*p[P.kneeL+side]));
    this.bind(j+5,d,lx,-.484);
   }
   this.athletes.pose(i,frames);
   a.makeScale(k,1,k).setPosition(this.x[i],.03,this.z[i]);this.shadows.setMatrixAt(i,a);
  }
  this.athletes.flush();this.marks.instanceMatrix.needsUpdate=this.shadows.instanceMatrix.needsUpdate=true;
 }
 private bind(j:number,frame:typeof this.a,x:number,y:number){
  this.frames[j].multiplyMatrices(frame,this.a.makeTranslation(-x,-y,0));
 }
 private v=new Vector3();
 dispose(){this.athletes.dispose();for(const mesh of [this.marks,this.shadows]){mesh.geometry.dispose();mesh.material.dispose();mesh.dispose?.();}this.texture.dispose();}
}
