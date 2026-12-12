// A light venue for any field sport: one painted ground texture (mown stripes plus the sport's own lines),
// perimeter boards and four sloped stands with a speckled crowd. All procedural; no image files.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {BoxGeometry,BufferGeometry,CanvasTexture,Float32BufferAttribute,Group,Mesh,MeshBasicMaterial,MeshLambertMaterial,PlaneGeometry,RepeatWrapping,SRGBColorSpace} from './three';

export type FieldSpec={
 /** Playing area in metres: `length` runs along x, `width` along z; the origin is the centre. */
 length:number;width:number;
 /** Grass (or court) around the playing area, in metres. */
 margin?:number;
 /** Number of mown bands along the length; 0 for a plain surface. */
 bands?:number;
 colours?:{surface:string;band:string;surround:string};
 /** Draws the sport's markings. Coordinates are metres with the origin at the centre; line width is preset to 12 cm. */
 paint?:(g:CanvasRenderingContext2D)=>void;
 /** Stands and crowd around the field. */
 stands?:boolean;
 /** Colours mixed into the crowd, e.g. the two teams' shirts. */
 crowd?:string[];
};
export type Venue={object:any;/** 0…1 excitement: the crowd brightens and bounces. */cheer(level:number,time:number):void;setCrowd(on:boolean):void;dispose():void};

export function buildVenue(spec:FieldSpec,detail=1):Venue{
 const object=new Group(),margin=spec.margin??6,L=spec.length+margin*2,W=spec.width+margin*2;
 const colours=spec.colours||{surface:'#3f8f3c',band:'#48993f',surround:'#357a35'};
 const px=detail>=1?16:10,canvas=document.createElement('canvas');canvas.width=Math.round(L*px);canvas.height=Math.round(W*px);
 const g=canvas.getContext('2d')!;
 g.fillStyle=colours.surround;g.fillRect(0,0,canvas.width,canvas.height);
 g.setTransform(px,0,0,px,canvas.width/2,canvas.height/2);
 g.fillStyle=colours.surface;g.fillRect(-spec.length/2,-spec.width/2,spec.length,spec.width);
 const bands=spec.bands??0;
 if(bands){g.fillStyle=colours.band;const step=spec.length/bands;for(let i=0;i<bands;i+=2)g.fillRect(-spec.length/2+i*step,-spec.width/2,step,spec.width);}
 g.strokeStyle='rgba(255,255,255,.92)';g.fillStyle='rgba(255,255,255,.92)';g.lineWidth=.14;spec.paint?.(g);
 const texture=new CanvasTexture(canvas);texture.colorSpace=SRGBColorSpace;texture.anisotropy=detail>=1?4:1;
 const ground=new Mesh(new PlaneGeometry(L,W),new MeshLambertMaterial({map:texture}));ground.rotation.x=-Math.PI/2;object.add(ground);
 // apron under the stands so the edge of the world is never visible
 const apron=new Mesh(new PlaneGeometry(L+140,W+140),new MeshLambertMaterial({color:'#20262b'}));apron.rotation.x=-Math.PI/2;apron.position.y=-.05;object.add(apron);
 // perimeter boards: plain colour bands, no lettering
 const boards=new Group(),tones=['#1f4e79','#b23a48','#e0e4e8','#2a7f62','#d9a441','#39424e'],boardMaterial=tones.map(c=>new MeshBasicMaterial({color:c}));
 const run=(x0:number,z0:number,x1:number,z1:number)=>{const n=Math.max(1,Math.round(Math.hypot(x1-x0,z1-z0)/9));for(let i=0;i<n;i++){const t=(i+.5)/n,along=Math.abs(x1-x0)>Math.abs(z1-z0);const m=new Mesh(new BoxGeometry(along?Math.abs(x1-x0)/n-.1:.25,.9,along?.25:Math.abs(z1-z0)/n-.1),boardMaterial[(i*5+n)%tones.length]);m.position.set(x0+(x1-x0)*t,.45,z0+(z1-z0)*t);boards.add(m);}};
 const bx=L/2-.6,bz=W/2-.6;run(-bx,-bz,bx,-bz);run(-bx,-bz,-bx,bz);run(bx,-bz,bx,bz);object.add(boards);
 // stands: a sloped slab on each side, textured with dots for spectators
 const crowdCanvas=document.createElement('canvas');crowdCanvas.width=256;crowdCanvas.height=128;
 const c=crowdCanvas.getContext('2d')!,palette=[...(spec.crowd||[]),...(spec.crowd||[]),'#d8d2c4','#2e3a4a','#a8443c','#39597a','#e8e2d0','#53606c','#b98b4a'];
 let seed=1234567;const rnd=()=>(seed=(seed*1103515245+12345)&0x7fffffff)/0x7fffffff;
 c.fillStyle='#1b2026';c.fillRect(0,0,256,128);
 for(let row=0;row<16;row++)for(let col=0;col<64;col++){if(rnd()<.08)continue;c.fillStyle=palette[Math.floor(rnd()*palette.length)];c.fillRect(col*4+rnd(),row*8+2,3,4.5);c.fillStyle='#c9a184';c.fillRect(col*4+.7+rnd()*.4,row*8,1.6,2);}
 const crowdTexture=new CanvasTexture(crowdCanvas);crowdTexture.colorSpace=SRGBColorSpace;crowdTexture.wrapS=crowdTexture.wrapT=RepeatWrapping;
 const crowdMaterial=new MeshBasicMaterial({map:crowdTexture}),shell=new MeshLambertMaterial({color:'#2b3138'}),stands=new Group();
 const stand=(length:number,depth:number,height:number)=>{
  // a wedge: front edge low at the boards, back edge high
  const geometry=new BufferGeometry(),h0=1.4;
  geometry.setAttribute('position',new Float32BufferAttribute([-length/2,h0,0,length/2,h0,0,length/2,height,-depth,-length/2,height,-depth],3));
  geometry.setAttribute('uv',new Float32BufferAttribute([0,0,length/14,0,length/14,depth/9,0,depth/9],2));geometry.setIndex([0,1,2,0,2,3]);geometry.computeVertexNormals();
  const group=new Group();group.add(new Mesh(geometry,crowdMaterial));
  const wall=new Mesh(new BoxGeometry(length,h0,.4),shell);wall.position.set(0,h0/2,0);group.add(wall);
  const back=new Mesh(new BoxGeometry(length,height+3,.6),shell);back.position.set(0,(height+3)/2,-depth-.3);group.add(back);
  return group;
 };
 if(spec.stands!==false){
  const far=stand(L+10,20,13);far.position.set(0,0,-W/2-1.5);stands.add(far);
  const near=stand(L+10,14,9);near.rotation.y=Math.PI;near.position.set(0,0,W/2+1.5);stands.add(near);
  const left=stand(W+4,16,11);left.rotation.y=Math.PI/2;left.position.set(-L/2-1.5,0,0);stands.add(left);
  const right=stand(W+4,16,11);right.rotation.y=-Math.PI/2;right.position.set(L/2+1.5,0,0);stands.add(right);
  object.add(stands);
 }
 return {object,
  cheer(level,time){const v=Math.max(0,Math.min(1,level));crowdMaterial.color.setScalar(1+v*.5);crowdTexture.offset.y=v?Math.abs(Math.sin(time*9))*.018*v:0;},
  setCrowd(on){stands.visible=on;},
  dispose(){object.traverse((o:any)=>{o.geometry?.dispose?.();});texture.dispose();crowdTexture.dispose();crowdMaterial.dispose();shell.dispose();boardMaterial.forEach(m=>m.dispose());ground.material.dispose();apron.material.dispose();}};
}
