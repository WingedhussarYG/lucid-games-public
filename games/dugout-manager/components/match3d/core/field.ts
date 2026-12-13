// A light venue for any field sport: one painted ground texture (mown stripes plus the sport's own lines),
// perimeter boards and four sloped stands with seated supporters. All procedural; no image files.
/* eslint-disable @typescript-eslint/no-explicit-any */
import {scoreboard,upperRows,frontRows,signs,tierTexture} from './terrace';
import {BoxGeometry,BufferGeometry,CanvasTexture,Float32BufferAttribute,Group,Mesh,MeshBasicMaterial,MeshLambertMaterial,PlaneGeometry,RepeatWrapping,SRGBColorSpace} from './three';

export type FieldSpec={
 lang?:string;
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
export type Venue={object:any;setScore:(home:number,away:number,time:number)=>void;/** 0…1 excitement: the crowd brightens and bounces. */cheer(level:number,time:number):void;setCrowd(on:boolean):void;dispose():void};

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
 // LED strips share an atlas and one draw call, even at both ends of the ground.
 const ad=signs(spec.lang),bx=L/2-.5,bz=W/2-.5;
 ad.run(-bx,-bz,bx,-bz);ad.run(bx,bz,-bx,bz);
 ad.run(-bx,bz,-bx,-bz);ad.run(bx,-bz,bx,bz);
 const boards=ad.build();object.add(boards);
 const coloursInStands=spec.crowd||['#2351b7','#a42239'];
 const crowdTexture=tierTexture(coloursInStands);
 const crowdMaterial=new MeshBasicMaterial({map:crowdTexture}),shell=new MeshLambertMaterial({color:'#2b3138'}),stands=new Group();
 const stand=(length:number,depth:number,height:number)=>{
  // a wedge: front edge low at the boards, back edge high
  const geometry=new BufferGeometry(),h0=1.4;
  geometry.setAttribute('position',new Float32BufferAttribute([-length/2,h0,0,length/2,h0,0,length/2,height,-depth,-length/2,height,-depth],3));
  geometry.setAttribute('uv',new Float32BufferAttribute([0,0,length/18,0,length/18,depth/11.3,0,depth/11.3],2));geometry.setIndex([0,1,2,0,2,3]);geometry.computeVertexNormals();
  const group=new Group();group.add(new Mesh(geometry,crowdMaterial));
  const wall=new Mesh(new BoxGeometry(length,h0,.4),shell);wall.position.set(0,h0/2,0);group.add(wall);
  const back=new Mesh(new BoxGeometry(length,height+3,.6),shell);back.position.set(0,(height+3)/2,-depth-.3);group.add(back);
  const roof=new Mesh(new BoxGeometry(length,.45,depth*.57),shell);
  roof.position.set(0,height+3,-depth*.74);group.add(roof);
  const fascia=new Mesh(new BoxGeometry(length,.16,.24),shell);
  fascia.position.set(0,h0+.06,-.4);group.add(fascia);
  return group;
 };
 if(spec.stands!==false){
  const far=stand(L+10,20,13);far.position.set(0,0,-W/2-1.5);stands.add(far);
  const near=stand(L+10,14,9);near.rotation.y=Math.PI;near.position.set(0,0,W/2+1.5);stands.add(near);
  const left=stand(W+4,16,11);left.rotation.y=Math.PI/2;left.position.set(-L/2-1.5,0,0);stands.add(left);
  const right=stand(W+4,16,11);right.rotation.y=-Math.PI/2;right.position.set(L/2+1.5,0,0);stands.add(right);
  object.add(stands);
 }
 const seats=[
  {x:0,z:-W/2-1.37,y:1.4,length:L,angle:0},
  {x:0,z:W/2+1.37,y:1.4,length:L,angle:Math.PI},
  {x:-L/2-1.37,z:0,y:1.4,length:W,angle:Math.PI/2},
  {x:L/2+1.37,z:0,y:1.4,length:W,angle:-Math.PI/2}
 ];
 const people=frontRows(seats,coloursInStands);
 const upper=upperRows(seats.map((r,i)=>({...r,depth:[20,14,16,16][i],slope:[.58,7.6/14,.6,.6][i]})),coloursInStands);
 if(spec.stands!==false)object.add(people,upper);
 const display=scoreboard(spec.lang,true);
 // Centre field is +X, home plate is at -55. Keep the batter's eye unobstructed.
 const tower=new Group();tower.position.set(L/2+19,0,-26);tower.rotation.y=-Math.PI/2+.17;
 const frame=new Mesh(new BoxGeometry(39.4,20.4,1.25),shell);frame.position.set(0,26,0);tower.add(frame);
 for(const x of [-15,15]){const pier=new Mesh(new BoxGeometry(1.4,17,1.6),shell);pier.position.set(x,8.5,0);tower.add(pier);}
 display.panel.position.set(0,26,.66);tower.add(display.panel);
 if(spec.stands!==false)object.add(tower);
 return {object,setScore:display.set,
  cheer(level,time){const v=Math.max(0,Math.min(1,level));crowdMaterial.color.setScalar(1+v*.5);upper.position.y=v?Math.abs(Math.sin(time*9))*.15*v:0;},
  setCrowd(on){upper.count=on?upper.userData.fullSeats:upper.userData.low;},
  dispose(){display.dispose();object.traverse((o:any)=>{o.geometry?.dispose?.();});texture.dispose();crowdTexture.dispose();crowdMaterial.dispose();shell.dispose();people.geometry.dispose();people.material.dispose();people.dispose();upper.geometry.dispose();upper.material.dispose();upper.dispose();boards.material.map.dispose();boards.material.dispose();ground.material.dispose();apron.material.dispose();}};
}
