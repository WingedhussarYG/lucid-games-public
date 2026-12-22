import type {Ship} from './naval';
import {shipGeometry} from './ship-geometry';
import type {Turret} from './ship-model';
import {modernVisual,type ModernVisual,type Launcher} from './modern-designs';

// Versioned real-ship fits share dimensions with collision geometry. Legacy
// snapshots continue down the original renderer without any shape/stat changes.
export type V3=[number,number,number];
type V2=[number,number];
export type Surface={points:V3[];normal:V3;center:V3;color:string;unlit:boolean;layer:number};
export type Seam={points:V3[];color:string;width:number;center:V3;layer:number};
export type ShipMesh={surfaces:Surface[];seams:Seam[];turrets:Turret[];radar:V3|null};
export type Detail=0|1|2;
const cache=new Map<string,ShipMesh>();
const mean=(p:V3[]):V3=>p.reduce((s,v)=>[s[0]+v[0]/p.length,s[1]+v[1]/p.length,s[2]+v[2]/p.length] as V3,[0,0,0]);
const steel='#819196',upper='#a7b2af',dark='#293c43',deckWood='#aa9979',deckGray='#71848b';

export class MeshBuilder{
 surfaces:Surface[]=[];seams:Seam[]=[];layer=0;
 face(points:V3[],color:string,unlit=false){
  const a=points[0],b=points[1],c=points[2],u=[b[0]-a[0],b[1]-a[1],b[2]-a[2]],v=[c[0]-a[0],c[1]-a[1],c[2]-a[2]];
  const n:V3=[u[1]*v[2]-u[2]*v[1],u[2]*v[0]-u[0]*v[2],u[0]*v[1]-u[1]*v[0]],length=Math.hypot(...n)||1;
  this.surfaces.push({points,normal:n.map(x=>x/length) as V3,center:mean(points),color,unlit,layer:this.layer});
 }
 line(points:V3[],color='#d4dad280',width=.34){this.seams.push({points,color,width,center:mean(points),layer:this.layer});}
 plate(shape:V2[],z:number,color:string,unlit=false){this.face(this.ccw(shape).map(([x,y])=>[x,y,z]),color,unlit);}
 ccw(shape:V2[]){const area=shape.reduce((v,p,i)=>v+p[0]*shape[(i+1)%shape.length][1]-shape[(i+1)%shape.length][0]*p[1],0);return area<0?[...shape].reverse():shape;}
 loft(lower:V3[],upper:V3[],color:string){for(let i=0;i<lower.length;i++){const j=(i+1)%lower.length;this.face([lower[i],lower[j],upper[j],upper[i]],color);}}
 prism(shape:V2[],bottom:number,top:number,color=steel,taper=1,roof=color){
  shape=this.ccw(shape);const cx=shape.reduce((n,p)=>n+p[0],0)/shape.length,cy=shape.reduce((n,p)=>n+p[1],0)/shape.length;
  const lower:V3[]=shape.map(([x,y])=>[x,y,bottom]),upper:V3[]=shape.map(([x,y])=>[cx+(x-cx)*taper,cy+(y-cy)*taper,top]);
  this.loft(lower,upper,color);this.face(upper,roof);
 }
 box(x:number,y:number,w:number,d:number,bottom:number,top:number,color=steel,taper=1,bevel=.8){
  const c=Math.min(bevel,w*.22,d*.22);this.prism([[x-w/2+c,y-d/2],[x+w/2-c,y-d/2],[x+w/2,y-d/2+c],[x+w/2,y+d/2-c],[x+w/2-c,y+d/2],[x-w/2+c,y+d/2],[x-w/2,y+d/2-c],[x-w/2,y-d/2+c]],bottom,top,color,taper);
 }
 oval(x:number,y:number,rx:number,ry:number,bottom:number,top:number,color=steel,taper=1,segments=12){this.prism(Array.from({length:segments},(_,i)=>[x+Math.cos(i*Math.PI*2/segments)*rx,y+Math.sin(i*Math.PI*2/segments)*ry]),bottom,top,color,taper);}
}

function outline(beam:number,detail:Detail,sub=false):V2[]{
 if(sub)return Array.from({length:detail?40:24},(_,i)=>{const a=i*Math.PI*2/(detail?40:24);return [Math.cos(a)*50,Math.sin(a)*beam/2];});
 const shape:V2[]=[],n=detail===2?9:detail===1?6:4;
 const curve=(a:V2,b:V2,c:V2,d:V2)=>{for(let i=0;i<n;i++){const t=i/n,s=1-t;shape.push([s*s*s*a[0]+3*s*s*t*b[0]+3*s*t*t*c[0]+t*t*t*d[0],s*s*s*a[1]+3*s*s*t*b[1]+3*s*t*t*c[1]+t*t*t*d[1]]);}};
 curve([50,0],[43,-beam*.29],[34,-beam*.5],[18,-beam*.5]);
 // A straight midship run needs one panel; spend facets on the bow and stern.
 shape.push([18,-beam*.5]);
 curve([-36,-beam*.48],[-47,-beam*.44],[-50,-beam*.19],[-50,0]);
 const other=shape.slice(1).map(([x,y])=>[x,-y] as V2).reverse();return [...shape,[-50,0],...other];
}
function windows(m:MeshBuilder,x:number,y:number,w:number,d:number,z:number){
 // Dark glazing sits on vertical faces, not painted on top of a solid cube.
 m.face([[x+w/2+.04,y-d*.42,z],[x+w/2+.04,y+d*.42,z],[x+w/2+.04,y+d*.42,z+1],[x+w/2+.04,y-d*.42,z+1]],'#233e4b',true);
 for(const side of [-1,1]){
  const yy=y+side*(d/2+.04),p:V3[]=[[x-w*.36,yy,z],[x+w*.36,yy,z],[x+w*.36,yy,z+1],[x-w*.36,yy,z+1]];
  m.face(side>0?p.reverse():p,'#2f4a57',true);
  for(let xx=x-w*.25;xx<x+w*.35;xx+=2)m.line([[xx,yy,z],[xx,yy,z+1]],'#acbcb2',.2);
 }
}
function aircraft(m:MeshBuilder,x:number,y:number,z:number,modern:boolean){
 const wing=modern?4.1:4.7;
 m.oval(x,y,4,.48,z,z+.8,'#b9c1b7',.55,8);
 m.plate([[x+1.5,y],[x-1,y-wing],[x-3,y-wing],[x-1.5,y],[x-3,y+wing],[x-1,y+wing]],z+.65,'#b3bdb4');
 m.plate([[x-2.5,y],[x-4.3,y-1.9],[x-4.7,y-1.9],[x-4.3,y+1.9],[x-3.7,y+1.9]],z+.6,'#a4b0a8');
 m.box(x+.4,y,1.2,.65,z+.7,z+1.05,'#314b58',.65,.2);
 if(!modern)m.line([[x+3.8,y-1.6,z+.6],[x+3.8,y+1.6,z+.6]],'#d5d4bc',.25);
}
function boat(m:MeshBuilder,x:number,y:number,z:number){
 m.oval(x,y,4,1.35,z,z+1.05,'#b4aa8a',.78,10);m.oval(x,y,3.2,.85,z+1.06,z+1.12,'#5a6460',1,10);
 for(const xx of [-1.7,.5])m.line([[x+xx,y-.9,z+1.2],[x+xx,y+.9,z+1.2]],'#d1c4a3',.5);
}
function tower(m:MeshBuilder,x:number,y:number,b:number,z:number,h:number,modern:boolean,detail:Detail,pagoda=false){
 const w=modern?15:10,d=b*.52;
 m.box(x,y,w+3,d+1,z,z+2.3,steel,.98);m.box(x+1,y,w,d,z+2.3,z+h*.66,upper,modern?.8:.94);
 m.box(x+2,y,w*.70,d*.83,z+h*.66,z+h,upper,.92);m.box(x+2,y,w*.8,d*.94,z+h,z+h+.45,'#87999a');
 if(detail)windows(m,x+2,y,w*.70,d*.83,z+h*.8);
 if(pagoda)for(let i=0;i<3;i++){const zz=z+h+i*1.7;m.box(x+1-i*.4,y,7-i,Math.max(2,b*(.38-i*.05)),zz,zz+1.4,upper,.88);m.box(x+1-i*.4,y,8-i,Math.max(2,b*(.42-i*.05)),zz+1.4,zz+1.7,steel);}
}
function funnel(m:MeshBuilder,x:number,y:number,b:number,z:number,h:number,detail:Detail,modern:boolean){
 const rx=modern?3.6:2.5,ry=b*(modern?.14:.13);
 m.oval(x,y,rx+1,ry+.5,z,z+1.1,'#6c8086',.97,detail?14:8);
 m.oval(x,y,rx,ry,z+1,z+h,'#8d9d9b',.88,detail?14:8);
 m.oval(x,y,rx*.96,ry*.96,z+h-.7,z+h+.3,'#36494d',.96,detail?14:8);
 m.oval(x,y,rx*.71,ry*.65,z+h+.31,z+h+.33,'#192e35',1,detail?14:8);
 if(detail===2){m.line([[x+rx*.85,y,z+1.2],[x+rx*.72,y,z+h-.4]],'#cad1c780',.3);for(const yy of [-.7,.7])m.line([[x-rx*.65,y+yy,z+h+.37],[x+rx*.65,y+yy,z+h+.37]],'#8a9b9290',.22);}
}
function launcher(m:MeshBuilder,x:number,y:number,z:number,b:number,detail:Detail){
 m.box(x,y,9,b*.54,z,z+.55,'#475d63',1,.3);
 if(detail)for(let ix=0;ix<3;ix++)for(let iy=0;iy<4;iy++)m.plate([[x-3.6+ix*2.5,y-b*.23+iy*b*.12],[x-1.55+ix*2.5,y-b*.23+iy*b*.12],[x-1.55+ix*2.5,y-b*.14+iy*b*.12],[x-3.6+ix*2.5,y-b*.14+iy*b*.12]],z+.6,'#95a6a1');
}

function realLauncher(m:MeshBuilder,l:Launcher,z:number,b:number,detail:Detail){
 const x=l.x,y=l.y||0,n=l.count||4;
 if(l.kind==='vls'){
  const w=Math.min(12,n*1.65),d=l.y?1.5:Math.min(6,b*.53);
  m.box(x,y,w,d,z,z+.28,'#566c73',1,.2);
  if(detail)for(let i=0;i<n;i++)for(let j=0;j<(l.y?1:4);j++)m.box(x-w/2+(i+.5)*w/n,y-d/2+(j+.5)*d/(l.y?1:4),w/n*.76,d/(l.y?1:4)*.75,z+.29,z+.39,'#98a6a1',1,.1);
 }else if(l.kind==='rail'||l.kind==='single'){
  m.oval(x,y,1.6,1.4,z,z+1.7,steel,.8,detail?10:6);m.box(x,y,2,2.7,z+1.7,z+3.4,upper,.8,.3);
  for(const side of l.kind==='single'?[1]:[-1,1]){
   m.box(x+.2,y+side*1.7,7,.45,z+3.4,z+3.85,'#a8b8b2',1,.1);
   m.oval(x+.9,y+side*1.7,3,.38,z+3.85,z+4.35,'#d7d9c7',.85,detail?8:6);
   if(detail)m.plate([[x-.7,y+side*1.7],[x-2.2,y+side*1.7-1],[x-1.5,y+side*1.7+1]],z+4.4,'#b2beb3');
  }
 }else{
  const tubes=Math.min(n,8),columns=n>4?4:n,rows=Math.ceil(tubes/columns),w=l.kind==='canister'?8:6.5;
  for(let i=0;i<tubes;i++){
   const xx=x+(Math.floor(i/columns)-(rows-1)/2)*6.3,yy=y+(i%columns-(columns-1)/2)*.95;
   const lo:V3[]=[[xx-w/2,yy-.4,z+.5],[xx+w/2,yy-.4,z+2],[xx+w/2,yy+.4,z+2],[xx-w/2,yy+.4,z+.5]];
   const hi=lo.map(([a,c,h])=>[a,c,h+.9] as V3);m.loft(lo,hi,'#8a9d9b');m.face(hi,'#a4b1a9');
   if(detail)m.line([[xx-w/2,yy,z+1.4],[xx+w/2,yy,z+2.9]],'#d6dcc570',.2);
  }
 }
}
function realMast(m:MeshBuilder,v:ModernVisual,b:number,z:number,detail:Detail):V3|null{
 const x=v.bridgeX-3,base=z+v.bridgeHeight,top=base+(v.mast==='integrated'?9:v.mast==='sphere'?12:10);
 if(v.mast==='none')return null;
 if(['integrated','aegis','apar','sphere','box'].includes(v.mast)){
  const span=v.mast==='box'?b*.6:v.mast==='integrated'?b*.38:b*.28;
  m.box(x,0,v.mast==='box'?11:5,span,base-1,top-2,'#a8b4b0',v.mast==='box'?1:.48,.8);
  if(detail)for(const side of [-1,1]){
   const yy=side*b*v.bridgeSpan*.42,xx=v.bridgeX+2,h=z+v.bridgeHeight*.62,face:V3[]=[[xx-2.5,yy,h],[xx+2.5,yy,h],[xx+2.5,yy,h+3.8],[xx-2.5,yy,h+3.8]];
   m.face(side>0?face.reverse():face,'#667e83',true);
  }
  if(v.mast==='sphere'){
   let old:V3[]|null=null;const segments=detail?16:10;
   for(const [zz,rr] of [[top-2,1.2],[top-1,2.4],[top+1,2.6],[top+2.4,1.8],[top+3,.6]]){
    const ring:V3[]=Array.from({length:segments},(_,i)=>[x+Math.cos(i*Math.PI*2/segments)*rr,Math.sin(i*Math.PI*2/segments)*rr,zz]);
    if(old)m.loft(old,ring,'#bbc6bd');old=ring;
   }if(old)m.face(old,'#cad1c4');
  }
  if(v.mast==='apar'){
   m.box(-20,0,4,b*.38,z+3,z+14,steel,.58);m.box(-20,0,1.2,b*.68,z+14,z+18,'#637e84',1,.1);
  }
  return ['sphere','apar','box','integrated'].includes(v.mast)?null:[x,0,top];
 }
 const span=v.mast==='pole'?1.1:2.7;
 for(const side of [-1,1])m.line([[x+span,side*b*.22,base-2],[x,0,top]],'#bcc9c1',detail?.55:.8);
 m.line([[x-span,-b*.2,base-2],[x,0,top],[x-span,b*.2,base-2]],'#a4b7b4',.5);
 if(detail&&v.mast!=='pole')for(let i=1;i<4;i++){
  const k=i/4,yy=b*.22*(1-k),zz=base-2+(top-base+2)*k;
  m.line([[x+span*(1-k),-yy,zz],[x+span*(1-k),yy,zz],[x,0,zz+2]],'#a4b8b494',.35);
 }
 m.line([[x-3,0,top-1],[x+3,0,top-1]],'#b6c6bb',.4);
 if(v.mast==='lattice'||v.mast==='mack'){
  const aft=-22;m.line([[aft,-2,z+4],[aft,0,z+v.bridgeHeight+5],[aft,2,z+4]],'#a9bfbb',.5);
  if(detail)m.box(aft,0,1,b*.46,z+v.bridgeHeight+4,z+v.bridgeHeight+7,'#5e7a82',1,.1);
 }
 return [x,0,top+.8];
}
function modernMesh(ship:Ship,v:ModernVisual,detail:Detail):ShipMesh{
 const m=new MeshBuilder(),b=v.beam,z=v.freeboard,ss=v.submarine,cv=v.carrier;
 let shape=m.ccw(outline(b,detail,!!ss));
 if(v.tumblehome)shape=m.ccw([[50,0],[43,-b*.35],[25,-b*.5],[-43,-b*.47],[-50,-b*.3],[-50,b*.3],[-43,b*.47],[25,b*.5],[43,b*.35]]);
 const lower:V3[]=shape.map(([x,y])=>[x,y*.9,.15]),water:V3[]=shape.map(([x,y])=>[x,y,1]),deck:V3[]=shape.map(([x,y])=>[v.tumblehome?x*.98:x,y*(v.tumblehome?.83:1),z+(ss?0:Math.max(0,x-25)*.035)]);
 m.loft(lower,water,ss?'#20363e':'#314b56');m.loft(water,deck,ss?'#283b43':steel);m.face(deck,ss?'#3b5059':deckGray);
 if(detail)m.line([...deck,deck[0]],ss?'#849caa60':'#c2d0c08c',.3);
 let radar:V3|null=null;
 if(ss){
  m.layer=1;let ring=deck;
  for(const [width,height] of [[.9,z+.55],[.68,z+1.55],[.24,z+2.05]]){
   const next:V3[]=shape.map(([x,y])=>[x*.96,y*width,height]);m.loft(ring,next,'#374e58');ring=next;
  }m.face(ring,'#536a71');m.layer=2;
  m.oval(v.bridgeX,0,ss.sailLength/2,b*.2,z+1.5,z+v.bridgeHeight,'#6d8185',.78,detail?18:10);
  const fin=(x:number,y:number,h:number,span:number)=>m.prism([[x+2,y],[x-2,y-span],[x-4,y-span],[x-3,y],[x-4,y+span],[x-2,y+span]],h,h+.55,'#668189',.85);
  if(ss.sailPlanes)fin(v.bridgeX+1,0,z+v.bridgeHeight*.66,b*.65);
  if(ss.bowPlanes)fin(31,0,z*.55,b*.72);
  m.layer=1;
  if(ss.tail==='x')for(const side of [-1,1]){
   const p:V3[]=[[-39,0,z],[-43,side*b*.85,z+3.8],[-47,side*b*.85,z+3.8],[-43,0,z]];m.face(p,'#69808a');m.face([...p].reverse(),'#69808a');
   const q:V3[]=[[-40,0,z],[-44,side*b*.80,.18],[-47,side*b*.80,.18],[-43,0,z]];m.face(q,'#526a73');m.face([...q].reverse(),'#526a73');
  }else{
   fin(-42,0,.6,b*.9);const rudder:V3[]=[[-39,0,.5],[-43,0,z+4.5],[-47,0,z+4.5],[-44,0,.5]];m.face(rudder,'#6c848b');m.face([...rudder].reverse(),'#6c848b');
  }
  if(ss.pump)m.oval(-47,0,3.4,b*.30,.2,z+1.7,'#2c444e',.88,detail?14:8);
  if(ss.pod)m.oval(-42,0,5,1.4,z+4,z+5.5,'#697f86',.52,detail?14:8);
  m.layer=3;
  if(ss.vls){const forward=ship.designId==='ss-virginia';for(let i=0;i<Math.ceil(ss.vls/2);i++)for(const side of [-1,1])m.oval((forward?22:-7)+(forward?1:-1)*i*2.4,side*b*.16,1,.65,z+2.04,z+2.18,'#233b47',1,detail?10:6);}
  if(detail){for(const dx of [-2,1])m.line([[v.bridgeX+dx,0,z+v.bridgeHeight],[v.bridgeX+dx,0,z+v.bridgeHeight+3.8+dx*.2]],'#c6d3ca',.3);for(const x of [-28,26])m.oval(x,0,1.1,.9,z+2,z+2.2,'#859895',1,8);}
 }else if(cv){
  const dz=z+2.2;
  // Angled decks flare to port; ski-jump decks and aviation cruisers have
  // separately authored outlines, never a generic runway pasted on a hull.
  const deckShape:V2[]=cv.kiev?[[-48,-b*.49],[43,-b*.28],[46,-b*.10],[13,b*.01],[9,b*.30],[-48,b*.49]]:
   cv.angled?[[-48,-b*.5],[19,-b*.5],[47,-b*.30],[49,b*.21],[29,b*.33],[2,b*.30],[-26,b*.50],[-48,b*.5]]:
   [[-48,-b*.46],[36,-b*.46],[49,-b*.3],[49,b*.3],[36,b*.46],[-48,b*.46]];
  m.layer=1;m.box(-3,0,85,b*.74,z,z+1.6,steel);m.layer=2;m.prism(deckShape,z+1.6,dz,'#697e88');
  if(cv.ramp){const ramp:V3[]=[[28,-b*.24,dz+.12],[48,-b*.24,dz+3.7],[48,b*.20,dz+3.7],[28,b*.20,dz+.12]];m.face(ramp,'#8798a0');m.line([ramp[0],ramp[1]],'#ebdfb9',.45);m.line([ramp[3],ramp[2]],'#ebdfb9',.45);}
  m.layer=3;const iy=-b*(cv.kiev?.03:.36);
  for(const [i,x] of cv.islands.entries()){
   const w=cv.kiev?27:cv.islands.length>1?13:20,d=b*(cv.kiev?.29:.18),h=v.bridgeHeight*(i?.83:1);
   m.box(x,iy,w,d,dz,dz+h*.6,upper,.83);m.box(x+2,iy,w*.58,d*.8,dz+h*.6,dz+h,upper,.84);
   if(detail)windows(m,x+2,iy,w*.58,d*.8,dz+h*.76);
   m.line([[x,iy,dz+h],[x,iy,dz+h+6]],'#c7d3c4',.48);m.line([[x-3,iy,dz+h+4],[x+3,iy,dz+h+4]],'#c0cec0',.4);
   if(ship.designId==='cv-enterprise-cvn-65')m.box(x,iy,10,d*.95,dz+h,dz+h+5,'#7c9199',1,.3);
   const stacks=cv.islands.length>1?1:cv.funnels;
   for(let j=0;j<stacks;j++)funnel(m,x-6-j*7,iy,b*.55,dz,cv.kiev?11:8,detail,true);
  }
  m.layer=2.5;
  const end=cv.ramp?27:43,runY=cv.kiev?b*.2:0;
  for(const side of [-1,1])m.line([[-44,runY+side*b*.18,dz+.16],[end,runY+side*b*.18-(cv.angled?b*.19:0),dz+.16]],'#dedbc1',.48);
  for(let x=-42;x<24;x+=7)m.line([[x,runY-(cv.angled?(x+42)*.065:0),dz+.19],[x+3,runY-(cv.angled?(x+45)*.065:0),dz+.19]],'#e3ddc4',.4);
  for(let i=0;i<cv.catapults;i++){const start=i<2?11:-37,yy=i<2?(-.15+i*.24)*b:(.10+(i-2)*.14)*b;m.line([[start,yy,dz+.21],[i<2?44:8,yy-(i<2?0:b*.16),dz+.21]],'#e5d6a9',.6);}
  if(detail){
   if(cv.angled)for(let x=-38;x<-21;x+=4)m.line([[x,-b*.25,dz+.2],[x,b*.21,dz+.2]],'#ced3be',.32);
   for(const x of [-28,20])m.box(x,-b*.34,9,b*.18,dz+.02,dz+.13,'#93a29d');
   m.layer=3;for(let i=0;i<(detail===2?5:3);i++)aircraft(m,-35+i*10,cv.kiev?b*.31:b*.33,dz+.3,true);
  }
  if(cv.kiev){m.layer=2;for(const l of v.launchers)realLauncher(m,{...l,y:b*.27},z,b*.7,detail);}
 }else{
  m.layer=1;const bx=v.bridgeX,bh=v.bridgeHeight,w=v.tumblehome?46:v.mast==='box'?24:21,d=b*v.bridgeSpan;
  m.box(v.tumblehome?-4:-4,0,v.tumblehome?56:46,b*.69,z,z+2,steel,v.tumblehome?.82:.96);
  m.layer=2;
  m.box(bx,0,w,d,z+1.4,z+bh*.6,upper,v.tumblehome?.58:.87);
  m.box(bx+1,0,w*(v.tumblehome?.64:.69),d*.80,z+bh*.6,z+bh,upper,v.tumblehome?.56:.88);
  if(detail)windows(m,bx+1,0,w*(v.tumblehome?.64:.69),d*.80,z+bh*.78);
  for(const x of v.funnels)funnel(m,x,0,b,z+1.5,v.mast==='mack'?bh+1:6.3,detail,true);
  radar=realMast(m,v,b,z,detail);
  m.layer=2;for(const l of v.launchers)realLauncher(m,l,z+(Math.abs(l.x)<22?2:0),b,detail);
  if(v.hangar){
   m.box(-29,0,13,b*.69,z,z+5.2,'#97a6a3',.91);
   if(detail)for(let i=0;i<v.hangar;i++){
    const yy=(i-(v.hangar-1)/2)*b*.3,p:V3[]=[[-35.52,yy-b*.12,z+.3],[-35.52,yy-b*.12,z+3.6],[-35.52,yy+b*.12,z+3.6],[-35.52,yy+b*.12,z+.3]];
    m.face(p,'#425f6a',true);for(let j=0;j<3;j++)m.line([p[0].map((n,k)=>k===2?n+j+.6:n) as V3,p[3].map((n,k)=>k===2?n+j+.6:n) as V3],'#b2c0b45e',.2);
   }
  }
  if(v.helipad){
   m.box(-43,0,12,b*.74,z,z+.2,'#6f858d',1,.3);
   if(detail){m.line(Array.from({length:21},(_,i)=>[-43+Math.cos(i*Math.PI/10)*4,Math.sin(i*Math.PI/10)*b*.29,z+.28] as V3),'#d4d7bd',.36);for(const x of [-44,-42])m.line([[x,-1.5,z+.3],[x,1.5,z+.3]],'#eee2b9',.38);m.line([[-44,0,z+.3],[-42,0,z+.3]],'#eee2b9',.38);}
  }
  if(detail===2){
   for(const side of [-1,1]){
    boat(m,-10,side*b*.35,z+2.1);
    m.line([[-35,side*b*.46,z+1.2],[28,side*b*.46,z+1.2]],'#d1dac586',.22);
    for(let x=-34;x<28;x+=6)m.line([[x,side*b*.46,z+.1],[x,side*b*.46,z+1.2]],'#ccd8c780',.2);
    m.line([[38,side*1.8,z+.5],[46,side*.9,z+.5]],'#3e555b',.38);
   }
  }
 }
 return {surfaces:m.surfaces,seams:m.seams,turrets:v.guns,radar};
}

function build(ship:Ship,detail:Detail):ShipMesh{
 const fit=modernVisual(ship);if(fit)return modernMesh(ship,fit,detail);
 const g=shipGeometry(ship),b=g.beam,z=g.freeboard,m=new MeshBuilder(),hull=m.ccw(outline(b,detail,g.sub));
 const sheer=(x:number)=>Math.max(0,(x-24)/26)*.9;
 const lower:V3[]=hull.map(([x,y])=>[x*.985,y*.88,.2]),waterline:V3[]=hull.map(([x,y])=>[x,y*.94,1.05]),deck:V3[]=hull.map(([x,y])=>[x,y,z+sheer(x)]);
 m.loft(lower,waterline,'#304d58');m.loft(waterline,deck,g.sub?'#354e56':steel);
 m.face(deck,g.sub?'#4a6570':g.modern?deckGray:ship.nation==='JP'?'#998564':deckWood);
 // Thin deck lip and a smooth waterline replace the old outline on every facet.
 if(detail){m.line([...deck,deck[0]],'#c3cbc09c',.32);m.line([...waterline,waterline[0]],'#173943b0',.3);}
 let radar:V3|null=null,turrets:Turret[]=g.turrets;
 if(g.sub){
  const levels=[{w:.93,h:z+.6},{w:.7,h:z+1.65},{w:.25,h:z+2.25}];let last=deck;
  m.layer=1;for(const level of levels){const next:V3[]=hull.map(([x,y])=>[x*.95,y*level.w,level.h]);m.loft(last,next,'#49636b');last=next;}m.face(last,'#667b7d');
  m.layer=2;
  m.oval(g.bridgeX,0,6+g.variation*2,b*.24,z+1.8,z+g.bridgeHeight,'#748889',.67,detail?16:10);
  m.layer=.5;for(const x of [-39,27])m.box(x,0,2.2,b*1.28,.55,1.2,'#637d80',1,.4);m.layer=2;
  const rudder:V3[]=[[-42,0,.7],[-47,0,z+3.5],[-41,0,z+3.5],[-38,0,.7]];m.face(rudder,steel);m.face([...rudder].reverse(),steel);
  if(detail){for(const xx of [-27,-13,25])m.oval(xx,0,1.3,1,z+2,z+2.35,'#8a9995',1,8);for(const dx of [-1.5,1.5])m.line([[g.bridgeX+dx,0,z+g.bridgeHeight],[g.bridgeX+dx,0,z+g.bridgeHeight+4+dx*.4]],'#c5cdc2',.38);}
  if(!g.modern&&ship.tier>3&&ship.tier<20)turrets=[{x:g.bridgeX+16,y:0,size:1.8,barrels:1,facing:0}];
  else turrets=[];
 }else if(g.carrier){
  const dz=z+2.25,deckShape:V2[]=[[-48,-b*.49],[33,-b*.49],[48,-b*.34],[49,b*.22],[34,b*.49],[-48,b*.49]];
  m.layer=1;m.box(-2,0,82,b*.76,z,z+1.6,'#87989a');m.layer=2;m.prism(deckShape,z+1.4,dz,g.modern?'#687c84':'#817e6c');
  const side=ship.english==='Hiryū'?1:-1,iy=side*b*.39,noIsland=['Langley','Argus','Hōshō','Zuihō'].includes(ship.english),twin=ship.english==='Queen Elizabeth'&&g.modern;
  const ramp=g.modern&&['Queen Elizabeth','Liaoning','Invincible','Viraat','Giuseppe Garibaldi'].includes(ship.english);
  if(ramp){const shape:V3[]=[[27,-b*.24,dz+.1],[48,-b*.24,dz+3.2],[48,b*.21,dz+3.2],[27,b*.21,dz+.1]];m.face(shape,'#788991');m.line([shape[0],shape[1]],'#ebdec096',.45);m.line([shape[3],shape[2]],'#ebdec096',.45);}
  m.layer=3;if(!noIsland){
   tower(m,g.bridgeX,iy,b*.44,dz,g.bridgeHeight*.8,g.modern,detail);funnel(m,g.bridgeX-6,iy,b*.6,dz,g.bridgeHeight*.55,detail,g.modern);
   if(twin)tower(m,g.bridgeX-23,iy,b*.42,dz,g.bridgeHeight*.7,true,detail);
   radar=[g.bridgeX+1,iy,dz+g.bridgeHeight+5];m.line([[g.bridgeX+1,iy,dz+g.bridgeHeight*.8],radar],'#aabdb8',.5);
  }else if(detail){for(const x of [-25,0,25])m.box(x,side*b*.45,6,2,z,z+1.1,steel);}
  m.layer=2.5;for(const yy of [-b*.29,b*.24])m.line([[-43,yy,dz+.12],[ramp?26:42,yy,dz+.12]],'#dbd4b8',.5);
  for(let x=-41;x<34;x+=7)m.line([[x,0,dz+.15],[x+3.2,0,dz+.15]],'#e2dec8',.5);
  if(g.modern&&!ramp)for(const yy of [b*.13,b*.30])m.line([[-43,yy,dz+.18],[23,yy-b*.32,dz+.18]],'#e3ddc2',.65);
  if(detail){
   for(const x of [-30,19]){m.box(x,-side*b*.33,9,b*.22,dz,dz+.12,'#8b9690');m.line([[x-4,-side*b*.42,dz+.2],[x+4,-side*b*.42,dz+.2]],'#d7d7bd',.3);}
   for(let x=-41;x<-20;x+=4.5)m.line([[x,-b*.25,dz+.18],[x,b*.23,dz+.18]],'#c6cabb90',.3);
   m.layer=3;for(let i=0;i<(detail===2?6:3);i++)aircraft(m,-33+i*10,b*.34,dz+.3,g.modern);
   for(const sy of [-1,1])for(let x=-38;x<35;x+=15){m.box(x,sy*b*.46,z>5?3.5:3,2,z-1,z+1,steel);m.line([[x,sy*b*.47,z+1],[x+5,sy*b*.47,dz]],'#b4c6ba88',.28);}
  }
  turrets=[];
 }else{
  // Keep the bridge behind the forward battery instead of intersecting its B turret.
  const bx=g.forwardOnly?g.bridgeX:g.modern?g.bridgeX:3+g.variation*1.5,bh=g.bridgeHeight,pagoda=!g.modern&&ship.nation==='JP'&&ship.classId==='BB';
  m.layer=1;m.box(g.forwardOnly?-17:-4,0,g.forwardOnly?31:42,b*.55,z,z+2.1,steel,1,1.4);m.layer=2;
  tower(m,bx,0,b,z+1.5,bh,g.modern,detail,pagoda);
  const funnels=ship.english==='Iowa'?2:g.funnels;
  for(let i=0;i<funnels;i++)funnel(m,g.forwardOnly?-23-i*6:g.modern?-3-i*13:-8-i*7,0,b,z+2.1,5.2+g.variation*2,detail,g.modern);
  const mast:V3=[bx-2,0,z+bh+(pagoda?9:7)];radar=g.modern?mast:null;
  for(const side of [-1,1])m.line([[bx-6,side*b*.19,z+3],mast],'#a7b7b0',detail?.48:.65);
  m.line([[bx-2,0,z+bh], [mast[0],mast[1],mast[2]+2]],'#b9c5b9',.5);
  m.line([[bx-7,0,mast[2]-2],[bx+3,0,mast[2]-2]],'#b0c2b9',.45);
  if(g.modern){
   launcher(m,25,0,z,b,detail);launcher(m,-24,0,z+2.2,b,detail);
   m.box(-29,0,12,b*.65,z,z+3.8,'#8b9e9e',.91);m.box(-42,0,12,b*.76,z,z+.22,'#667d84');
   if(detail){
    // Phased-array faces, hangar doors, radar domes and a compact aft helipad.
    for(const side of [-1,1]){const yy=side*b*.255,x=bx+1,h=z+bh*.6;const p:V3[]=[[x-2.4,yy,h-1.7],[x+2.4,yy,h-1.7],[x+2.4,yy,h+1.7],[x-2.4,yy,h+1.7]];m.face(side>0?p.reverse():p,'#687d81',true);m.line([[x-2.4,yy,h+1.7],[x+2.4,yy,h+1.7]],'#c9d0c3',.25);}
    m.face([[-35.05,-b*.2,z+.4],[-35.05,-b*.2,z+2.7],[-35.05,b*.2,z+2.7],[-35.05,b*.2,z+.4]],'#4c656c',true);
    const ring:V3[]=Array.from({length:21},(_,i)=>[-42+Math.cos(i*Math.PI/10)*3.7,Math.sin(i*Math.PI/10)*b*.25,z+.3]);m.line(ring,'#c8d0bd',.35);
    for(const xx of [-43.1,-40.9])m.line([[xx,-1.4,z+.31],[xx,1.4,z+.31]],'#dedbba',.35);m.line([[-43.1,0,z+.31],[-40.9,0,z+.31]],'#dedbba',.35);
    m.oval(bx-7,b*.27,1.5,1.5,z+4,z+6.3,'#c1c9bb',.6,10);
    if(ship.nation==='RU'&&ship.classId==='CA')for(const side of [-1,1])for(let i=0;i<4;i++)m.box(15-i*5,side*b*.33,4.5,2.4,z+.2,z+2.8,'#7c9294',.86,.3);
   }
  }else if(detail){
   for(const side of [-1,1]){boat(m,-11,side*b*.33,z+.3);m.line([[-14,side*b*.23,z+3.8],[-10,side*b*.42,z+2]],'#bac5b88a',.28);}
   if(ship.classId==='DD')for(let bank=0;bank<1+ship.tier%3;bank++){
    const x=-4-bank*8;m.oval(x,0,2.4,2,z+2.2,z+2.8,'#667f83',1,8);
    for(let tube=0;tube<3;tube++)m.box(x,-2+tube*2,5.3,1.25,z+2.6,z+3.3,'#9baaa5',1,.25);
   }
   if(ship.classId==='BB'||ship.classId==='CA')for(const side of [-1,1])for(let x=-20;x<9;x+=12){m.oval(x,side*b*.4,1.6,1.35,z,z+1.2,'#8c9d9b',.8,8);m.line([[x,side*b*.4,z+1.3],[x,side*(b*.4+3),z+1.3]],'#c0c8bc',.75);}
  }
  if(ship.classId==='DD'&&!g.modern&&ship.tier>=13&&!['Fletcher','Z1'].includes(ship.english))turrets=[{x:32,y:0,size:3.5,barrels:2,facing:0},{x:-25,y:0,size:3.5,barrels:2,facing:Math.PI},{x:-38,y:0,size:3.5,barrels:2,facing:Math.PI}];
  if(ship.classId==='CA'&&!g.modern&&ship.tier<9)turrets=[{x:34,y:0,size:3,barrels:1,facing:0},{x:-33,y:0,size:3,barrels:1,facing:Math.PI},...[-1,1].flatMap(side=>[16,-22].map(x=>({x,y:side*b*.37,size:2.4,barrels:1,facing:side*Math.PI/2})))];
  if(detail===2){
   m.line([[bx-2,0,mast[2]-1],[-29,0,z+9]],'#afc3b352',.2);
   for(const side of [-1,1]){
    m.line([[-29,side*b*.46,z+1.55],[25,side*b*.46,z+1.55]],'#d5d9c98c',.22);
    for(let x=-28;x<25;x+=5)m.line([[x,side*b*.46,z+.1],[x,side*b*.46,z+1.55]],'#c4d0c380',.2);
    for(let x=-35;x<28;x+=8)m.oval(x,side*b*.31,z>5?.6:.45,.45,z,z+.45,'#b7b9a5',1,6);
   }
   for(const x of [-39,41])m.box(x,0,2.4,2.1,z+.15,z+.8,'#718989',1,.25);
   for(const side of [-1,1])m.line([[36,side*2,z+.8],[46,side*1.3,z+.8]],'#4b5a57',.35);
   m.layer=.5;for(let yy=-b*.37;yy<b*.4;yy+=1.4)m.line([[-33,yy,z+.1],[26,yy,z+.1]],g.modern?'#c3d2c51b':'#5c604c40',.18);
  }
 }
 return {surfaces:m.surfaces,seams:m.seams,turrets,radar};
}

export function shipMesh(ship:Ship,detail:Detail){
 const key=`${ship.designId||'legacy'}:${ship.era}:${ship.classId}:${ship.english}:${ship.tier}:${detail}`;let mesh=cache.get(key);
 if(!mesh){mesh=build(ship,detail);if(cache.size>=48)cache.delete(cache.keys().next().value!);cache.set(key,mesh);}return mesh;
}

export function turretMesh(ship:Ship,mounts:Turret[],aim:number|undefined,detail:Detail){
 const g=shipGeometry(ship),m=new MeshBuilder();m.layer=2;
 for(const t of mounts){
  const base=g.freeboard+(g.sub?2:Math.abs(t.x)<23?2.2:0),delta=aim===undefined?0:Math.atan2(Math.sin(aim-t.facing),Math.cos(aim-t.facing)),a=t.facing+Math.max(-2.1,Math.min(2.1,delta)),c=Math.cos(a),s=Math.sin(a);
  const rot=(x:number,y:number,z:number):V3=>[t.x+x*c-y*s,t.y+x*s+y*c,z];
  m.oval(t.x,t.y,t.size*.82,t.size*.82,base,base+1,'#62767b',1,detail?12:8);
  const shape=m.ccw([[.72,-.42],[.45,-.61],[-.62,-.63],[-.91,-.32],[-.91,.32],[-.62,.63],[.45,.61],[.72,.42]]),lower=shape.map(([x,y])=>rot(x*t.size,y*t.size,base+.95)),upper=shape.map(([x,y])=>rot(x*t.size*.87,y*t.size*.87,base+1+t.size*.57));
  m.loft(lower,upper,'#99a7a4');m.face(upper,'#afbbb3');
  for(let barrel=0;barrel<t.barrels;barrel++){
   const yy=(barrel-(t.barrels-1)/2)*1.4,zz=base+t.size*.43+1,rr=Math.max(.28,t.size*.095),segments=detail?6:4;
   const ring=(x:number,r:number)=>Array.from({length:segments},(_,i)=>rot(x,yy+Math.cos(i*Math.PI*2/segments)*r,zz+Math.sin(i*Math.PI*2/segments)*r));
   const root=ring(t.size*.4,rr*1.25),middle=ring(t.size*1.2,rr),end=ring(t.size*2.45,rr*.74);
   m.loft(root,middle,'#889d9f');m.loft(middle,end,'#b0c0b7');m.face(end,dark,true);
   if(detail===2)m.line([rot(t.size*.5,yy,zz+rr),rot(t.size*2.43,yy,zz+rr*.74)],'#d9ddcb',.18);
  }
  if(detail===2){m.line([rot(-t.size*.55,-t.size*.42,base+1+t.size*.57+.04),rot(t.size*.35,-t.size*.42,base+1+t.size*.57+.04)],'#697f7d',.25);m.oval(t.x-t.size*.35*c,t.y-t.size*.35*s,.6,.6,base+1+t.size*.57,base+1+t.size*.57+.3,'#849a95',1,8);}
 }
 return {surfaces:m.surfaces,seams:m.seams};
}
