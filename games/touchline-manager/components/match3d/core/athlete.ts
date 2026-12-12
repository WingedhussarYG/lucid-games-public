// Each cross-section belongs to one joint. Neighbouring segments share the entire
// elbow/knee ring, so their silhouette stays closed throughout the range of motion.
import {BufferGeometry,Float32BufferAttribute,Mesh,MeshLambertMaterial,DynamicDrawUsage,Color} from './three';
import type {Matrix4} from './three';
import type {FigureLook} from './figures';
export type Sport='football'|'baseball'|'gridiron';
type Ring=[y:number,width:number,depth:number,colour:string,joint:number,z?:number];
export class Athletes {
 readonly mesh;
 private readonly xyz; private readonly normal; private readonly rgb;
 private readonly rest:Float32Array; private readonly normals:Float32Array;
 private readonly bones:number[]=[];private readonly cloth:string[]=[];
 private readonly stride:number;
 private readonly colour=new Color();
 constructor(count:number,sport:Sport){
  const padded=sport==='gridiron',cap=sport==='baseball',kit=sport!=='football';
  const positions:number[]=[],indices:number[]=[];
  // Sections run from crown to sole. Sharing vertices across rings also smooths normals.
  const loft=(n:number,rings:Ring[],x=0)=>{
   rings.forEach(([y,w,d,col,bone,z=0],r)=>{
    const start=positions.length/3;
    for(let j=0;j<n;j++){
     const t=2*Math.PI*j/n;
     positions.push(x+Math.sin(t)*w,y,z+Math.cos(t)*d);
     this.bones.push(bone);this.cloth.push(col);
     if(r){
      const a=start+j,b=start+(j+1)%n;
      if(rings[r-1][1])indices.push(a-n,a,b-n);
      if(w)indices.push(b-n,a,b);
     }
    }
   });
  };
  const shoulder=padded?.245:.202,hip=padded?.106:.095;
  loft(8,[
   [.595,.065,.073,'skin',1],[.544,.093,.089,'skin',1],
   [.51,shoulder,.12,'shirt',1],[.423,shoulder*.97,padded?.151:.132,'shirt',1,.005],
   [.19,padded?.177:.156,.112,'shirt',1],[.048,.166,.116,'shirt',1],
   [.046,.172,.12,cap?'boots':'shorts',0],[.015,.173,.12,cap?'boots':'shorts',0],[.012,.173,.12,'shorts',0],[-.072,.19,.137,'shorts',0],[-.139,0,0,'shorts',0]
  ]);
  const head=padded?.143:cap?.122:.113;
  loft(8,[
   [.821,0,0,'hair',1],[.789,head*.84,head*.86,'hair',1],[.735,head,head*1.08,'hair',1],
   [.717,head,head*1.09,'hair',1],[.71,padded?.122:.104,.116,'skin',1,.012],
   [.63,.095,.102,'skin',1,.026],[.583,.068,.073,'skin',1,.046],[.577,0,0,'skin',1,.04]
  ]);
  // Two eyes and a small nose keep the face legible on the close broadcast camera.
  for(const sign of [-1,1])loft(4,[[.701,0,0,'boots',1,.121],[.691,.013,.011,'boots',1,.12],[.682,0,0,'boots',1,.121]],sign*.043);
  loft(4,[[.691,0,0,'skin',1,.123],[.658,.019,.022,'skin',1,.128],[.649,0,0,'skin',1,.126]]);
  if(cap)loft(6,[[.739,0,0,'hair',1,.132],[.729,.109,.107,'hair',1,.121],[.713,.105,.101,'hair',1,.124],[.711,0,0,'hair',1,.121]]);
  if(padded){
   // Open face, side shells and curved lower guard.
   for(const s of [-1,1])loft(4,[[.744,.035,.092,'hair',1],[.611,.032,.086,'hair',1],[.59,0,0,'hair',1]],s*.106);
   loft(6,[[.637,.132,.121,'boots',1,.049],[.615,.133,.122,'boots',1,.049]]);
  }
  for(let i=0;i<2;i++){
   const sign=i?-1:1,arm=2+i*6,leg=arm+3;
   const armSize=padded?.111:cap?.092:.085,sleeve=cap?'sleeves':'skin';
   loft(5,[
    [.533,0,0,'sleeves',arm],[.521,armSize*.65,armSize*.7,'sleeves',arm],[.482,armSize,armSize,'sleeves',arm],
    [.377,armSize*.93,.081,'sleeves',arm],[.363,.068,.068,sleeve,arm],
    [.216,.056,.057,sleeve,arm+1],[.153,.06,.062,sleeve,arm+2],
    [-.038,.034,.034,'skin',arm+2],[-.099,.045,.057,padded?'socks':'skin',arm+2,.011],
    [-.137,.031,.039,padded?'socks':'skin',arm+2,.019],[-.144,0,0,padded?'socks':'skin',arm+2,.02]
   ],sign*shoulder);
   if(cap&&!i)loft(6,[[.008,0,0,'glove',arm+2],[-.055,.095,.082,'glove',arm+2,.016],[-.157,.1,.108,'glove',arm+2,.04],[-.207,0,0,'glove',arm+2,.05]],shoulder);
   loft(6,[
    [-.037,0,0,'shorts',leg],[-.095,padded?.124:.102,.113,'shorts',leg],
    [-.271,.099,.098,'shorts',leg],[-.284,.089,.085,kit?'shorts':'skin',leg],
    [-.484,.067,.072,kit?'shorts':'skin',leg+1],[-.535,.066,.068,kit?'shorts':'skin',leg+2],
    [-.545,cap?.084:.07,.075,cap?'trouser':'socks',leg+2],[-.623,cap?.086:.074,.082,cap?'trouser':'socks',leg+2,-.013],[-.817,cap?.062:.05,.055,cap?'trouser':'socks',leg+2],
    [-.84,.043,.048,'socks',leg+2],[-.86,.057,.077,'boots',leg+2,.013],
    [-.916,.067,.148,'boots',leg+2,.063],[-.957,.067,.152,'boots',leg+2,.063],[-.958,0,0,'boots',leg+2,.062]
   ],sign*hip);
  }
  const base=new BufferGeometry();
  base.setAttribute('position',new Float32BufferAttribute(positions,3));base.setIndex(indices);base.computeVertexNormals();
  this.rest=base.attributes.position.array;this.normals=base.attributes.normal.array;base.dispose();
  this.stride=positions.length;
  const geom=new BufferGeometry(),all:number[]=[];
  for(let i=0;i<count;i++)for(const j of indices)all.push(i*this.bones.length+j);
  geom.setIndex(all);
  const attribute=(name:string,dynamic:boolean)=>{
   const a=new Float32BufferAttribute(count*this.stride,3);
   if(dynamic)a.setUsage(DynamicDrawUsage);
   geom.setAttribute(name,a);return a;
  };
  this.xyz=attribute('position',true);this.normal=attribute('normal',true);this.rgb=attribute('color',false);
  this.mesh=new Mesh(geom,new MeshLambertMaterial({vertexColors:true}));
  this.mesh.frustumCulled=false;
 }
 dress(i:number,look:FigureLook){
  const palette:Record<string,string>={shirt:look.shirt,shorts:look.shorts,sleeves:look.sleeves||look.shirt,
   hair:look.hair,skin:look.skin,boots:look.boots||'#1a212c',socks:look.socks,trouser:i===1?'#1e2435':look.shorts,glove:'#8a4a27'};
  let prev='';
  for(let j=0;j<this.cloth.length;j++){
   const css=palette[this.cloth[j]];
   if(css!==prev){this.colour.set(css);prev=css;}
   this.colour.toArray(this.rgb.array,i*this.stride+j*3);
  }
  this.rgb.needsUpdate=true;
 }
 hide(i:number){this.xyz.array.fill(0,i*this.stride,(i+1)*this.stride);}
 pose(i:number,frames:readonly Matrix4[]){
  const pos=this.xyz.array,nor=this.normal.array,p=this.rest,n=this.normals;
  for(let j=0,h=0,k=i*this.stride;j<this.bones.length;j++,h+=3,k+=3){
   if(i>=9&&this.cloth[j]==='glove'){pos[k]=pos[k+1]=pos[k+2]=0;continue;}
   const m=frames[this.bones[j]].elements,x=p[h],y=p[h+1],z=p[h+2],a=n[h],b=n[h+1],c=n[h+2];
   pos[k]=m[0]*x+m[4]*y+m[8]*z+m[12];pos[k+1]=m[1]*x+m[5]*y+m[9]*z+m[13];pos[k+2]=m[2]*x+m[6]*y+m[10]*z+m[14];
   nor[k]=m[0]*a+m[4]*b+m[8]*c;nor[k+1]=m[1]*a+m[5]*b+m[9]*c;nor[k+2]=m[2]*a+m[6]*b+m[10]*c;
  }
 }
 flush(){this.xyz.needsUpdate=this.normal.needsUpdate=true;}
 dispose(){this.mesh.geometry.dispose();this.mesh.material.dispose();}
}
