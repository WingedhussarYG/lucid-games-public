import {hullDesignId,type Hull} from '../../lib/ships.ts';
import {shipAppearance} from '../../lib/ship-appearance.ts';
import {quarterProject} from '../../lib/quarter-view.ts';
type V=[number,number,number];
type C=[number,number,number];
type Face={v:V[];color:C};
type Line={a:V;b:V;color:string;width:number};
type Mesh={faces:Face[];lines:Line[]};
const meshes=new Map<string,Mesh>();
const rgb=(s:string):C=>[1,3,5].map(i=>parseInt(s.slice(i,i+2),16)) as C;
const tint=(c:C,n:number):C=>c.map(v=>Math.max(0,Math.min(255,Math.round(v*n)))) as C;
function meshFor(h:Hull):Mesh{
 const id=hullDesignId(h.id),key=`${id}:${h.category}:${h.tier}`,old=meshes.get(key);if(old)return old;
 const d=shipAppearance(h),wood=rgb(d.wood),cloth=rgb(d.sails),trim=rgb(d.trim),stripe=rgb(d.stripe),deck:C=[183,145,94],faces:Face[]=[],lines:Line[]=[];
 const add=(v:V[],color:C)=>faces.push({v,color});
 const line=(a:V,b:V,color='#423727a0',width=.5)=>lines.push({a,b,color,width});
 const box=(x:number,y:number,z:number,l:number,w:number,height:number,color:C)=>{const a:V[]=[[x-l/2,y-w/2,z],[x+l/2,y-w/2,z],[x+l/2,y+w/2,z],[x-l/2,y+w/2,z]],b=a.map(v=>[v[0],v[1],z+height] as V);add(b,tint(color,1.08));a.forEach((v,i)=>add([v,a[(i+1)%4],b[(i+1)%4],b[i]],color));};
 // Fair longitudinal stations, raked ends and a full bilge below a slightly
 // narrower gunwale. Only the hull above the waterline is visible.
 const controls=[[-.55,.105],[-.46,.145],[-.30,.182],[-.10,.191],[.12,.171],[.31,.125],[.47,.062],[.60,0]];
 const fairBeam=(x:number)=>{let i=0;while(i<controls.length-2&&x>controls[i+1][0])i++;const a=controls[i],b=controls[i+1],t=Math.max(0,Math.min(1,(x-a[0])/(b[0]-a[0]))),before=controls[Math.max(0,i-1)],after=controls[Math.min(controls.length-1,i+2)],m0=(b[1]-before[1])/(b[0]-before[0]),m1=(after[1]-a[1])/(after[0]-a[0]);return Math.max(0,(2*t*t*t-3*t*t+1)*a[1]+(t*t*t-2*t*t+t)*(b[0]-a[0])*m0+(-2*t*t*t+3*t*t)*b[1]+(t*t*t-t*t)*(b[0]-a[0])*m1)*d.beam;};
 const stations=Array.from({length:25},(_,i)=>-.55+1.15*i/24);
 const sheer=(x:number)=>.14+d.depth*.34+.07*((x+.015)/.59)**2;
 const breadth=(f:number)=>.55+.47*Math.sin(f*Math.PI*.70);
 const surface=(x:number,side:number,f:number):V=>[x*(.84+.16*f)+.02*(1-f),side*fairBeam(x)*breadth(f),-.012+(sheer(x)+.012)*f];
 const beam=(x:number)=>fairBeam(x)*breadth(1);
 const band=(side:number,lo:number,hi:number,color:C)=>{for(let i=1;i<stations.length;i++){const a=stations[i-1],b=stations[i];add([surface(a,side,lo),surface(b,side,lo),surface(b,side,hi),surface(a,side,hi)],color);}};
 for(const side of [-1,1])for(let row=0;row<8;row++){
  const lo=row/8,hi=(row+1)/8;band(side,lo,hi,tint(wood,.71+.25*Math.sin(hi*Math.PI*.68)));
 }
 // Close the raked transom: the old mesh left an open, forked stern.
 for(let row=0;row<8;row++){const lo=row/8,hi=(row+1)/8;add([surface(-.55,-1,lo),surface(-.55,1,lo),surface(-.55,1,hi),surface(-.55,-1,hi)],tint(wood,.76+row*.025));}
 const ring:V[]=[...stations.map(x=>surface(x,-1,1)),...stations.slice().reverse().map(x=>surface(x,1,1))];add(ring,deck);
 for(let x=-.52;x<.57;x+=.035)line([x,-beam(x)*.94,sheer(x)+.003],[x,beam(x)*.94,sheer(x)+.003],'#624a2b45',.35);
 // Raised decks follow the narrowing hull instead of rectangular boxes.
 const raisedDeck=(from:number,to:number,height:number)=>{
  const xs=[from,...stations.filter(x=>x>from&&x<to),to],edge=xs.map(x=>[x,-beam(x)*.98,sheer(x)+height] as V).concat(xs.slice().reverse().map(x=>[x,beam(x)*.98,sheer(x)+height] as V));
  add(edge,tint(deck,1.04));
  for(const side of [-1,1])for(let i=1;i<xs.length;i++){const x=xs[i-1],y=xs[i];add([[x,side*beam(x)*.98,sheer(x)],[y,side*beam(y)*.98,sheer(y)],[y,side*beam(y)*.98,sheer(y)+height],[x,side*beam(x)*.98,sheer(x)+height]],wood);}
  for(const x of [from,to])add([[x,-beam(x)*.98,sheer(x)],[x,beam(x)*.98,sheer(x)],[x,beam(x)*.98,sheer(x)+height],[x,-beam(x)*.98,sheer(x)+height]],tint(wood,.82));
  for(let x=from+.025;x<to;x+=.035)line([x,-beam(x)*.96,sheer(x)+height+.003],[x,beam(x)*.96,sheer(x)+height+.003],'#624a2b55',.35);
  for(let i=0;i<edge.length;i++){const a=edge[i],b=edge[(i+1)%edge.length];line([a[0],a[1],a[2]+.026],[b[0],b[1],b[2]+.026],d.trim,.8);if(i%2===0)line(a,[a[0],a[1],a[2]+.026],d.trim,.5);}
 };
 const cabin=sheer(-.47),cw=beam(-.55)*1.85;
 raisedDeck(-.55,-.27,d.castle*.85);raisedDeck(.34,.565,d.castle*.25);
 // Gallery lights sit on a solid stern, under its curved quarterdeck.
 for(let k=-2;k<=2;k++)box(-.553,k*cw*.17,sheer(-.55)+d.castle*.14,.008,cw*.12,Math.max(.025,d.castle*.42),[83,132,131]);
 for(let i=0;i<ring.length;i++){const a=ring[i],b=ring[(i+1)%ring.length];line([a[0],a[1],a[2]+.028],[b[0],b[1],b[2]+.028],d.trim,.9);if(i%2===0)line(a,[a[0],a[1],a[2]+.028],d.trim,.5);}
 for(const side of [-1,1]){
  band(side,.10,.14,tint(wood,.44));band(side,.88,.91,tint(wood,.50));
  for(let row=0;row<d.rows;row++){
   const level=.72-row*.18;band(side,level-.045,level+.075,stripe);
   for(let k=0;k<d.guns;k++){const x=-.43+k*.84/Math.max(1,d.guns-1),p=surface(x,side,level),z=p[2];box(p[0],p[1],z,.028,.008,.028,[25,27,24]);box(p[0],p[1]+side*.013,z+.008,.012,.030,.012,[60,64,55]);}
  }
 }
 box(-.06,0,sheer(-.06),.14,.11,.018,[82,65,44]);for(let k=-2;k<=2;k++)line([-.125,k*.019,sheer(-.06)+.02],[.005,k*.019,sheer(-.06)+.02],'#b7a47a');box(.22,0,sheer(.22),.045,.045,.045,[93,74,44]);
 const turtle=id.includes('turtle'),east=d.rig==='junk',long=d.rig==='longship';
 if(turtle){box(-.02,0,.22,.77,.42,.15,[88,106,90]);for(let x=-.34;x<.34;x+=.1)for(const y of [-.14,0,.14])add([[x-.014,y-.012,.37],[x+.014,y-.012,.37],[x,y,.43],[x,y+.014,.37]],[151,164,148]);}
 if(east&&!turtle){box(-.12,0,.24,.33,.29,.13,[135,89,48]);box(-.12,0,.37,.38,.34,.025,tint(trim,.8));}
 if(d.oars)for(let x=-.37;x<.36;x+=.065)for(const side of [-1,1]){const y=side*beam(x);line([x,y,.15],[x-.1,y+side*.21,-.012],'#c8a774',1.1);line([x-.1,y+side*.21,-.012],[x-.15,y+side*.25,-.015],'#a07d4c',2);}
 if(d.ornament){for(const side of [-1,1])for(let k=0;k<5;k++)box(-.47+k*.035,side*cw*.51,cabin+d.castle*.7,.018,.014,.045,trim);add([[.51,0,.23],[.64,0,.33],[.62,0,.43],[.69,0,.37],[.67,0,.28]],trim);}
 const positions=d.masts===1?[.02]:d.masts===2?[-.16,.22]:d.masts===4?[-.39,-.14,.12,.34]:[-.31,.01,.30];
 positions.forEach((x,i)=>{
  const height=(1.08-Math.abs(x)*.36)*(turtle?.68:long?.82:1),foot=sheer(x)+.03,lateen=d.rig==='lateen',fore=d.rig==='gaff'||d.rig==='elven';
  box(x,0,foot,.014,.014,height-foot,[96,75,46]);box(x,0,height*.73,.055,.063,.018,[112,89,56]);
  const levels=long||lateen||fore?1:east?2:3;
  for(let k=0;k<levels;k++){
   const top=height-.025-k*.23,low=Math.max(foot+.05,top-(long?.43:.23)),wide=(long?.30:.275-k*.055)*(d.beam*.2+.8);
   if(lateen){add([[x-.23,0,top],[x+.28,0,low-.17],[x+.22,0,top-.06]],cloth);line([x-.24,0,top],[x+.29,0,low-.18],'#81623f',1);}
   else if(fore){add([[x,0,top],[x-.30,.025,top-.13],[x-.32,.04,low-.26],[x+.05,.06,low-.2]],cloth);line([x,0,top],[x-.30,.025,top-.13],'#8c704c',1);}
   else{
    box(x,0,top,.012,wide*2+.035,.012,[99,77,48]);
    for(let strip=0;strip<6;strip++)for(let part=0;part<2;part++){
     const p=(f:number,g:number):V=>[x+.07*Math.sin(f*Math.PI)*Math.sin(g*Math.PI*.85),(-wide+wide*2*f)*(1-g*.08),top+(low-top)*g+(d.torn&&g===1&&strip%3===0?.065:0)];
     add([p(strip/6,part/2),p((strip+1)/6,part/2),p((strip+1)/6,(part+1)/2),p(strip/6,(part+1)/2)],tint(cloth,.92+strip*.012));
    }
    for(let j=0;j<(east?5:2);j++){const z=top-(top-low)*(j+1)/(east?6:3);line([x+.045,-wide*.94,z],[x+.045,wide*.94,z],east?'#806745bb':'#9f94774a',east?.8:.4);}
   }
  }
  for(const side of [-1,1]){line([x,0,height*.77],[x-.08,side*beam(x),foot]);line([x,0,height*.77],[x+.08,side*beam(x),foot]);for(let k=1;k<7;k++){const f=k/8;line([x-.08*f,side*beam(x)*f,height*.77*(1-f)+foot*f],[x+.08*f,side*beam(x)*f,height*.77*(1-f)+foot*f],'#443c305c',.35);}}
  line([x,0,height],[.61,0,.26]);line([x,0,height],[-.48,0,cabin+d.castle]);add([[x,0,height],[x-.12,.008,height-.018],[x-.10,.01,height-.062],[x,0,height-.045]],id.startsWith('boss-')?[45,48,44]:[148,59,42]);
 });
 line([.42,0,sheer(.42)+.03],[.80,0,sheer(.42)+.15],d.trim,1.55);
 if(!long&&!turtle)add([[.30,0,east?.55:.73],[.71,0,.34],[.48,.035,.30]],tint(cloth,.94));
 for(const side of [-1,1]){line([.42,side*.07,.2],[.43,side*.13,.08],'#3d443e',1.05);line([.40,side*.13,.08],[.46,side*.13,.08],'#3d443e',1.2);}
 const mesh={faces,lines};meshes.set(key,mesh);return mesh;
}
export function drawShipMesh(ctx:CanvasRenderingContext2D,hull:Hull,x:number,y:number,size:number,yaw:number,time:number){
 const mesh=meshFor(hull),c=Math.cos(yaw),s=Math.sin(yaw),roll=Math.sin(time*1.65)*.012;
 const turn=(v:V):V=>{const b=v[1]*Math.cos(roll)-v[2]*Math.sin(roll),z=v[1]*Math.sin(roll)+v[2]*Math.cos(roll);return [v[0]*c-b*s,v[0]*s+b*c,z];};
 const project=(v:V)=>{const p=quarterProject(...v);return [x+p[0]*size,y+p[1]*size];};
 ctx.save();ctx.translate(x,y);ctx.scale(1,.4);const shadow=ctx.createRadialGradient(0,0,0,0,0,size*.56);shadow.addColorStop(0,'#06272b70');shadow.addColorStop(1,'#06272b00');ctx.fillStyle=shadow;ctx.fillRect(-size*.6,-size*.6,size*1.2,size*1.2);ctx.restore();
 const faces=mesh.faces.map(f=>{const v=f.v.map(turn),a=v[0],b=v[1],d=v[2],u=[b[0]-a[0],b[1]-a[1],b[2]-a[2]],w=[d[0]-a[0],d[1]-a[1],d[2]-a[2]],n=[u[1]*w[2]-u[2]*w[1],u[2]*w[0]-u[0]*w[2],u[0]*w[1]-u[1]*w[0]],light=.68+.32*Math.abs((n[0]*-.35+n[1]*-.4+n[2]*.85)/(Math.hypot(...n)||1));return {v,depth:v.reduce((sum,p)=>sum+(p[0]+p[1])*.61+p[2]*.5,0)/v.length,color:`rgb(${tint(f.color,light).join(',')})`};}).sort((a,b)=>a.depth-b.depth);
 ctx.lineJoin='round';ctx.lineWidth=.3;
 for(const f of faces){ctx.beginPath();f.v.map(project).forEach((p,i)=>i?ctx.lineTo(p[0],p[1]):ctx.moveTo(p[0],p[1]));ctx.closePath();ctx.fillStyle=f.color;ctx.fill();ctx.strokeStyle='#352d2220';ctx.stroke();}
 for(const l of mesh.lines){const a=project(turn(l.a)),b=project(turn(l.b));ctx.strokeStyle=l.color;ctx.lineWidth=l.width;ctx.beginPath();ctx.moveTo(a[0],a[1]);ctx.lineTo(b[0],b[1]);ctx.stroke();}
}
