// Static stadium resources. One batched advertising strip and a single instanced
// mesh for the front rows. Upper-tier spectators share a second draw call.
import {BufferGeometry,CanvasTexture,Color,Float32BufferAttribute,InstancedMesh,Matrix4,PlaneGeometry,Mesh,MeshBasicMaterial,MeshLambertMaterial,RepeatWrapping,SRGBColorSpace} from './three';
import {sponsors,venueWords} from './venue-language';
const inks=['#f8fcff','#ffffff','#113253','#ffffff','#fff6ea','#ffffff','#141935','#ffffff'];
const fills=['#06559a','#a01a39','#ebf0f4','#0c2445','#98420f','#006453','#fbc54b','#59296b'];
function canvas(w:number,h:number){const e=document.createElement('canvas');e.width=w;e.height=h;return e.getContext('2d')!;}
function texture(c:CanvasRenderingContext2D){
 const t=new CanvasTexture(c.canvas);t.colorSpace=SRGBColorSpace;t.anisotropy=2;return t;
}
export function signs(language="en"){
 const COMPANIES=sponsors[language]||sponsors.en;
 const ctx=canvas(2048,96),p:number[]=[],uv:number[]=[],idx:number[]=[];
 COMPANIES.forEach((name,i)=>{
  const x=i*256;
  ctx.fillStyle='#101c28';ctx.fillRect(x,0,256,96);
  ctx.fillStyle=fills[i];ctx.fillRect(x+3,5,250,86);
  ctx.fillStyle=inks[i];ctx.font='900 34px sans-serif';ctx.textAlign='center';ctx.textBaseline='middle';
  ctx.fillText(name,x+128,49,227);
 });
 // First to last point as seen from the field of play. One UV cell per sponsor.
 function run(x:number,z:number,X:number,Z:number,y=.12,h=1.18,pitch=6){
  const count=Math.max(1,Math.round(Math.hypot(X-x,Z-z)/pitch));
  for(let i=0;i<count;i++){
   const s=p.length/3,k=(s/4)%8/8,a=i/count,b=(i+1)/count;
   const x0=x+(X-x)*a,z0=z+(Z-z)*a,x1=x+(X-x)*b,z1=z+(Z-z)*b;
   p.push(x0,y,z0,x1,y,z1,x1,y+h,z1,x0,y+h,z0);
   uv.push(k,0,k+.125,0,k+.125,1,k,1);
   idx.push(s,s+1,s+2,s,s+2,s+3);
  }
 }
 function build(){
  const geometry=new BufferGeometry();
  geometry.setAttribute('position',new Float32BufferAttribute(p,3));
  geometry.setAttribute('uv',new Float32BufferAttribute(uv,2));geometry.setIndex(idx);
  return new Mesh(geometry,new MeshBasicMaterial({map:texture(ctx)}));
 }
 return {run,build};
}
function randomStream(){let state=712393;return ()=>{state=(Math.imul(state,1664525)+1013904223)>>>0;return state/4294967296;};}
export function tierTexture(_clubs:string[]){
 const c=canvas(1024,512);
 c.fillStyle='#20374e';c.fillRect(0,0,1024,512);
 for(let row=0;row<7;row++)for(let col=0;col<24;col++){
  const x=21+col*42.67,y=row*73;
  if(col===0||col===23){
   for(let j=0;j<3;j++){c.fillStyle='#495363';c.fillRect(x-22,y+j*24.34,44,24);c.fillStyle='#798494';c.fillRect(x-22,y+j*24.34,44,3);}
   continue;
  }
  c.fillStyle='#153b72';c.fillRect(x-18,y+17,36,50);
  c.fillStyle='#29518a';c.fillRect(x-18,y+15,36,6);
 }
 const t=texture(c);t.wrapS=t.wrapT=RepeatWrapping;return t;
}
type Row={x:number;z:number;y:number;angle:number;length:number};
// Distinct seated legs, hips, shoulders, forearms, head and hair share one geometry.
// Every front-row spectator costs one transform and one colour, never its own mesh.
export function frontRows(rows:Row[],shirts:string[]){
 const p:number[]=[],col:number[]=[],idx:number[]=[],c=new Color();
 function form(x:number,z:number,levels:number[][],tone:string){
  c.set(tone);
  for(let i=0;i<levels.length;i++){
   const [y,w,d,offset=0]=levels[i],first=p.length/3;
   for(let j=0;j<5;j++){
    const a=Math.PI*2*j/5;p.push(x+w*Math.sin(a),y,z+d*Math.cos(a)+offset);col.push(c.r,c.g,c.b);
    if(i){const b=first+j,e=first+(j+1)%5;if(levels[i-1][1])idx.push(b-5,b,e-5);if(w)idx.push(e-5,b,e);}
   }
  }
 }
 form(0,-.17,[[1.09,.31,.055],[.53,.31,.075],[.47,.31,.083,.24]],'#204578');
 form(0,0,[[1.38,0,0],[1.32,.127,.136,.035],[1.14,.106,.108,.025],[1.11,0,0]],'#e2a781');
 form(0,-.018,[[1.417,0,0],[1.365,.127,.13],[1.29,.129,.136]],'#312a2c');
 form(0,0,[[1.15,.1,.09],[1.05,.245,.155,.024],[.61,.195,.14]],'#ffffff');
 for(const s of [-1,1]){
  form(s*.215,.33,[[.74,0,0],[.706,.063,.08],[.62,.051,.055],[.6,0,0]],'#dfab82');
  form(s*.105,0,[[.64,.12,.126],[.52,.114,.14,.29],[.1,.078,.088,.34]],'#253448');
  form(s*.222,.02,[[1.08,0,0],[.99,.071,.086],[.74,.067,.075,.04],[.68,.06,.09,.33],[.66,0,0,.37]],'#ffffff');
 }
 const geo=new BufferGeometry();geo.setAttribute('position',new Float32BufferAttribute(p,3));geo.setAttribute('color',new Float32BufferAttribute(col,3));
 geo.setIndex(idx);geo.computeVertexNormals();
 const colors=[...shirts,...shirts,'#f9f9f9','#9eaecc','#425178','#b87d40','#7e4151'],rand=randomStream();
 const mesh=new InstancedMesh(geo,new MeshLambertMaterial({vertexColors:true}),rows.reduce((n,r)=>n+Math.ceil(r.length/.93),0));
 const matrix=new Matrix4();let n=0;
 for(const r of rows){
  const sin=Math.sin(r.angle),cos=Math.cos(r.angle);
  for(let u=-r.length/2+.5;u<r.length/2;u+=.93){
   if(rand()<.12||Math.abs(u%16)<.95)continue;
   const scale=.99+rand()*.16;
   matrix.makeRotationY(r.angle+(rand()-.5)*.38);
   matrix.scale({x:scale,y:scale,z:scale});matrix.setPosition(r.x+u*cos,r.y,r.z-u*sin);
   mesh.setMatrixAt(n,matrix);mesh.setColorAt(n++,c.set(colors[Math.floor(rand()*colors.length)]));
  }
 }
 mesh.count=n;
 mesh.userData.fullSeats=n;
 mesh.frustumCulled=true;
 // Tint jerseys only; keep the skin and trousers independent of team colour.
 mesh.material.onBeforeCompile=(shader:{vertexShader:string})=>{shader.vertexShader=shader.vertexShader.replace('#include <color_vertex>','vColor = color * (color.r > .99 ? instanceColor : vec3(1.0));');};
 return mesh;
}

// Upper decks use relief meshes, not painted figures. The front of each body faces the field.
// Arms, face, hair, knees and legs share one indexed mesh across the whole bowl.
export function upperRows(rows:(Row&{depth:number;slope:number})[],shirts:string[]){
 const p:number[]=[],rgb:number[]=[],idx:number[]=[],color=new Color(),rand=randomStream();
 function strip(tone:string,...levels:number[][]){
  color.set(tone);
  for(let i=0;i<levels.length;i++){
   const [x,y,w,z]=levels[i],n=p.length/3;
   p.push(x-w,y,z,x+w,y,z);rgb.push(color.r,color.g,color.b,color.r,color.g,color.b);
   if(i)idx.push(n-2,n,n-1,n-1,n,n+1);
  }
 }
 strip('#372d2c',[0,1.48,.065,-.01],[0,1.405,.138,.08],[0,1.32,.13,.115]);
 strip('#e2aa84',[0,1.32,.13,.115],[0,1.19,.105,.125],[0,1.12,.063,.054]);
 strip('#ffffff',[0,1.135,.108,.02],[0,1.045,.239,.115],[0,.63,.186,.158]);
 for(const side of [-1,1]){
  strip('#ffffff',[side*.21,1.05,.04,.07],[side*.28,.83,.06,.154]);
  strip('#dca07b',[side*.28,.83,.056,.154],[side*.197,.68,.044,.393]);
  strip('#22354c',[side*.093,.647,.1,.15],[side*.119,.55,.099,.426],[side*.127,.112,.067,.39]);
  strip('#adb3be',[side*.127,.137,.07,.4],[side*.127,.065,.084,.51]);
 }
 const geo=new BufferGeometry();geo.setAttribute('position',new Float32BufferAttribute(p,3));geo.setAttribute('color',new Float32BufferAttribute(rgb,3));geo.setIndex(idx);
 const paint=new MeshBasicMaterial({vertexColors:true});
 paint.onBeforeCompile=(shader:{vertexShader:string})=>{shader.vertexShader=shader.vertexShader.replace('#include <color_vertex>','vColor = color * (color.r > .99 ? instanceColor : vec3(1.0));');};
 const mesh=new InstancedMesh(geo,paint,rows.reduce((n,r)=>n+Math.ceil(r.depth/1.6)*Math.ceil(r.length/.96),0));
 const palette=[...shirts,...shirts,'#e9e8ee','#dde2ef','#27334a','#edbb6b','#8b93a6','#5c6373'];
 const m=new Matrix4();let count=0;
 // Interleave even and odd seats for the low-detail draw range on every side.
 for(let pass=0;pass<2;pass++){
  for(const r of rows){
   const sn=Math.sin(r.angle),cs=Math.cos(r.angle);
   for(let j=1;j*1.6<r.depth-.45;j++){
    const back=j*1.6;
    for(let u=-r.length/2+.48+pass*.96;u<r.length/2;u+=1.92){
     if(Math.abs(u-16*Math.round(u/16))<.8||rand()<.09)continue;
     const scale=.93+rand()*.18,side=u+(j%2)*.25+rand()*.1;
     m.makeRotationY(r.angle+(rand()-.5)*.47);m.scale({x:scale,y:scale,z:scale});
     m.setPosition(r.x+side*cs-sn*back,r.y+r.slope*back,r.z-side*sn-cs*back);
     mesh.setMatrixAt(count,m);mesh.setColorAt(count++,color.set(palette[Math.floor(rand()*palette.length)]));
    }
   }
  }
  if(!pass)mesh.userData.low=count;
 }
 mesh.count=mesh.userData.fullSeats=count;
 return mesh;
}

// Only repaint the in-stadium display when the clock, inning or score changes.
export function scoreboard(language='en',baseball=false){
 const words=venueWords[language]||venueWords.en;
 const ctx=canvas(1152,576),map=texture(ctx);
 const panel=new Mesh(new PlaneGeometry(38,19),new MeshBasicMaterial({map}));
 let lastHome=-1,lastAway=-1,lastTime=-1;
 function set(home:number,away:number,time:number){
  if(home===lastHome&&away===lastAway&&time===lastTime)return;
  lastHome=home;lastAway=away;lastTime=time;
  ctx.setTransform(1,0,0,1,0,0);
  ctx.fillStyle='#101621';ctx.fillRect(0,0,1152,576);
  ctx.textAlign='center';ctx.textBaseline='middle';ctx.fillStyle='#75d7b8';ctx.font='bold 36px sans-serif';
  ctx.fillText('L U C I D    •    B A S E B A L L',576,65);
  ctx.fillStyle='#ffc352';ctx.fillRect(30,114,1092,5);ctx.fillRect(30,452,1092,5);
  ctx.font='bold 34px monospace';
  for(let i=1;i<=9;i++){ctx.fillStyle=i===time?'#ffc352':'#819cb9';ctx.fillText(String(i),76+i*100,514);}
  ctx.setTransform(1.5,0,0,2,0,144);
  ctx.fillStyle='#243449';ctx.fillRect(6,6,756,132);
  ctx.textAlign='center';ctx.textBaseline='middle';ctx.font='bold 33px sans-serif';ctx.fillStyle='#f2f7ff';
  ctx.fillText(words[0],136,38,228);ctx.fillText(words[1],632,38,228);
  ctx.fillStyle='#f7fafb';ctx.font='bold 64px sans-serif';ctx.fillText(String(home),136,100);ctx.fillText(String(away),632,100);
  ctx.fillStyle='#0c121a';ctx.fillRect(260,12,248,120);ctx.fillStyle='#ffda72';ctx.font='bold 48px sans-serif';
  ctx.fillText(baseball?time+' '+words[2]:time+'′',384,72,225);
  map.needsUpdate=true;
 }
 set(0,0,baseball?1:0);
 return {panel,set,dispose(){map.dispose();panel.material.dispose();}};
}
