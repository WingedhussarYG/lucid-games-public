import * as T from 'three'
import {arenas} from './world.mjs'
const tau=Math.PI*2
export function floor(home='#08645c',away='#b74f2b',name='COURT MANAGER'){
 const c=document.createElement('canvas');c.width=1680;c.height=900
 const g=c.getContext('2d')
 for(let y=0;y<900;y+=15)for(let j=-1;j<=10;j++){
 let x=j*169+y*19%169,v=(j*41+y*59)%21
 g.fillStyle='hsl(32 60% '+(68+v*.43)+'%)';g.fillRect(x,y,169,15)
 g.fillStyle='#8351252e';g.fillRect(x,y,168,.8);g.fillRect(x,y,.7,15)
 for(let i=0;i<5;i++)g.fillRect(x+(v*i)%40,y+(v*i)%15,90+v,.45)
 }
 g.translate(840,450);g.scale(60,60);g.strokeStyle='#fffced';g.lineWidth=.062
 const arc=(x,z,r,a=0,b=tau)=>{g.beginPath();g.arc(x,z,r,a,b);g.stroke()}
 g.strokeRect(-13.94,-7.44,27.88,14.88)
 g.fillStyle=home;g.fillRect(-.03,-7.5,.06,15)
 for(let k=0;k<2;k++){
 g.save();if(k)g.rotate(Math.PI)
 g.fillStyle=k?away:home;g.fillRect(-13.9,-2.45,5.72,4.9)
 g.strokeRect(-13.9,-2.45,5.72,4.9);arc(-8.18,0,1.8,-Math.PI/2,Math.PI/2)
 g.setLineDash([.18,.18]);arc(-8.18,0,1.8,Math.PI/2,Math.PI*1.5);g.setLineDash([])
 g.beginPath();g.moveTo(-13.94,-6.57);g.lineTo(-10.85,-6.57);g.arc(-12.4,0,6.75,-1.34,1.34);g.lineTo(-13.94,6.57);g.stroke()
 arc(-12.4,0,1.28,-Math.PI/2,Math.PI/2);g.fillStyle='#202f3d';g.fillRect(-12.95,-.9,.09,1.8)
 g.strokeStyle='#ef5a17';arc(-12.4,0,.235)
 g.fillStyle='#172d37bb';g.textAlign='center';g.font='bold .39px sans-serif';g.fillText(name.toUpperCase(),-4,-5.95,6)
 g.restore()
 }
 g.fillStyle='#122b36';g.beginPath();g.arc(0,0,1.82,0,tau);g.fill();arc(0,0,1.82)
 g.rotate(-.24);g.textAlign='center';g.fillStyle='#ffffff';g.font='900 1.25px sans-serif';g.fillText('CM',0,.45)
 return c
}
function frame(m,e,u){
 let a=e?.a??m.ball,sign=a?-1:1,pts=[],i=e?.i??1,h=e?.h??0,x=e?.x??6,z=e?.z??1
 let spots=[[4,0],[7,-5.5],[7.4,5.6],[11,2.6],[10,-1.7]]
 for(let k=0;k<2;k++)for(let j=0;j<5;j++){
 let [bx,bz]=spots[j],d=k!==a
 let tx=j===i?x:bx*sign,tz=j===i?z:bz
 let move=Math.min(1,u*2),jump=j===i?Math.sin(Math.PI*Math.max(0,Math.min(1,(u-.41)*3.4)))*(d?.46:.53):0
 pts.push([tx-sign*(1-move)*(4+j*.6)+(d?sign*1.14:0),jump,tz*(d?.87:1)+Math.sin(u*5+j)*.39])
 }
 let p=pts[a*5+i],q=pts[a*5+h],f=Math.max(0,Math.min(1,(u-.23)*4)),t=Math.max(0,Math.min(1,(u-.56)/.32))
 let ball=[q[0]*(1-f)+p[0]*f,.23+Math.abs(Math.cos(26*u))*1.03,q[2]*(1-f)+p[2]*f]
 if(u>.23)ball[1]=1.1+f*1.3+p[1]
 if(t&&e&&(e.shot||e.fta)){ball=[p[0]*(1-t)+12.4*sign*t,2.8+.31*t+7.9*t*(1-t),p[2]*(1-t)]
 if(u>.88){let b=(u-.88)/.12,r=e.rebound?pts[5*e.rebound[0]+e.rebound[1]]:[12.4*sign,0,0];ball=[ball[0]*(1-b)+r[0]*b,3.1-b*(e.pts?2.3:1.2),r[2]*b]}}
 return {pts,ball,sign}
}
export function paint(canvas,m,mode,camera=0){
 let colors=m.teams.map(t=>t.color);if(colors[0]===colors[1])colors[1]='#cb5135'
 let court=floor(...colors,m.teams[0].name),ad=arenas[(m.seed>>>0)%arenas.length]
 if(mode===2){
 canvas.width=1680;canvas.height=900
 let g=canvas.getContext('2d')
 return {dispose(){},draw(e,u){
 let {pts,ball}=frame(m,e,u)
 g.drawImage(court,0,0)
 for(let j=0;j<10;j++){
 let k=+(j>=5),[x,y,z]=pts[j];x=840+x*60;z=450+z*60
 g.fillStyle=colors[k];g.strokeStyle='white';g.lineWidth=4;g.beginPath();g.arc(x,z,30+y*7,0,tau);g.fill();g.stroke()
 g.fillStyle='white';g.font='bold 25px sans-serif';g.textAlign='center';g.fillText(m.players[k][(e?.five||m.five)[k][j%5]]?.no??'–',x,z+9)
 }
 g.fillStyle='#ff751f';g.strokeStyle='#53270b';g.beginPath();g.arc(840+ball[0]*60,450+ball[2]*60,13+ball[1]*2,0,tau);g.fill();g.stroke()
 }}
 }
 const renderer=new T.WebGLRenderer({canvas,antialias:true,alpha:false,powerPreference:'low-power'})
 renderer.setSize(1280,686,false)
 let scene=new T.Scene(),cam=new T.PerspectiveCamera(40,1280/686,.1,120)
 scene.background=new T.Color('#10202e')
 scene.add(new T.HemisphereLight(0xfff9ee,0x99aabb,2.05))
 let light=new T.DirectionalLight(0xfff7e8,1.65);light.position.set(4,12,6);scene.add(light)
 const box=new T.BoxGeometry(1,1,1),sphere=new T.SphereGeometry(1,12,9),cyl=new T.CylinderGeometry(.86,1,1,10),materials=new Map()
 function obj(geo,color,x,y,z,w,b,h,parent=scene){
 if(!materials.has(color))materials.set(color,typeof color==='string'?new T.MeshStandardMaterial({color}):color)
 let a=new T.Mesh(geo,materials.get(color));a.position.set(x,y,z);a.scale.set(w,b,h);parent.add(a);return a
 }
 function panel(c){let tex=new T.CanvasTexture(c);tex.colorSpace=T.SRGBColorSpace;tex.anisotropy=4;return new T.MeshBasicMaterial({map:tex})}
 obj(box,'#174051',0,-.14,0,33,.25,19)
 obj(new T.PlaneGeometry(28,15),panel(court),0,0,0,1,1,1).rotation.x=-Math.PI/2
 for(let i of [-1,1]){
 obj(box,'#0b2636',15.35*i,1,0,.59,2,.71)
 obj(box,'#adbbca',14.23*i,2.66,0,2.4,.16,.17).rotation.z=-i*.43
 obj(box,new T.MeshStandardMaterial({color:'#bfdce4',transparent:true,opacity:.48}),12.97*i,3.43,0,.09,1.13,1.95)
 obj(box,'#f6f8fa',12.93*i,2.89,0,.1,.08,1.95)
 obj(box,'#e85419',12.8*i,3.05,0,.4,.07,.1)
 obj(new T.TorusGeometry(.25,.033,8,24),'#ec4612',12.4*i,3.05,0,1,1,1).rotation.x=Math.PI/2
 obj(new T.CylinderGeometry(.245,.16,.47,12,4,true),new T.MeshBasicMaterial({color:'white',wireframe:true}),12.4*i,2.8,0,1,1,1)
 }
 let banner=document.createElement('canvas');banner.width=1024;banner.height=128
 let bg=banner.getContext('2d');bg.fillStyle='#0d2236';bg.fillRect(0,0,1024,128);bg.fillStyle='#a5f3c5';bg.font='bold 72px sans-serif';bg.textAlign='center';bg.fillText(ad,512,93,958)
 let mat=panel(banner)
 for(let i=-2;i<=2;i++)obj(box,mat,i*6,.55,-8.28,5.96,1.05,.15)
 const crowd=new T.InstancedMesh(sphere,new T.MeshLambertMaterial(),1200);let mat4=new T.Matrix4(),ix=0
 for(let r=0;r<10;r++){
 obj(box,'#21374b',0,r*.47-.1,-9.4-r*.85,42,.56,.88)
 for(let j=0;j<60;j++)for(let h=0;h<2;h++){
 mat4.makeScale(h?.145:.253,h?.18:.38,.17);mat4.setPosition((j-30)*.69+.21*(r%2),.57+r*.47+h*.43,-9.4-r*.85)
 crowd.setMatrixAt(ix,mat4);crowd.setColorAt(ix++,new T.Color(h?'#b28b76':['#395173','#d6dcdf','#25877b','#803b3a','#657189'][(j*17+r*31+j*r)%5]))
 }}
 scene.add(crowd)
 let avatars=Array.from({length:10},(_,i)=>{
 let root=new T.Group();scene.add(root)
 let color=colors[+(i>=5)],skin=['#8a5940','#d19469','#603b30','#b5784b'][i%4],limbs=[]
 obj(cyl,color,0,1.24,0,.29,.65,.204,root)
 obj(cyl,'#f7eddb',0,1,0,.289,.05,.209,root)
 obj(sphere,skin,0,1.79,0,.159,.203,.165,root)
 obj(sphere,'#282028',0,1.925,-.014,.164,.093,.168,root)
 for(let k of [-1,1]){
 let leg=new T.Group(),arm=new T.Group(),knee=new T.Group(),elbow=new T.Group()
 root.add(leg,arm);leg.position.set(k*.145,.97,0);arm.position.set(k*.292,1.47,0)
 obj(cyl,color,0,-.195,0,.146,.42,.144,leg);leg.add(knee);knee.position.y=-.4
 obj(cyl,skin,0,-.223,0,.081,.446,.089,knee);obj(box,'#fffbee',0,-.475,.07,.17,.137,.334,knee)
 obj(cyl,skin,0,-.173,0,.085,.35,.084,arm);arm.add(elbow);elbow.position.y=-.34;obj(cyl,skin,0,-.168,0,.068,.345,.069,elbow)
 obj(sphere,skin,0,-.36,0,.077,.106,.077,elbow)
 limbs.push({k,leg,arm,knee,elbow})}
 let shadow=obj(cyl,'#755339',0,.012,0,.37,.008,.27);let shirt=document.createElement('canvas');shirt.width=128;shirt.height=96
 let ink=panel(shirt);ink.transparent=true;ink.depthWrite=false
 for(let face of [-1,1])obj(new T.PlaneGeometry(.39,.29),ink,0,1.305,.21*face,1,1,1,root).rotation.y=face<0?Math.PI:0
 return {root,limbs,shadow,ink,shirt}
 })
 const orb=obj(new T.SphereGeometry(1,20,16),'#ff630d',0,1,0,.157,.157,.157)
 for(let a of [0,Math.PI/2])obj(new T.TorusGeometry(1,.042,5,24),'#2b1b12',0,0,0,1,1,1,orb).rotation.y=a
 return {dispose(){scene.traverse(o=>{o.geometry?.dispose();o.material?.map?.dispose();o.material?.dispose()});renderer.dispose()},draw(e,u){
 let {pts,ball,sign}=frame(m,e,u)
 avatars.forEach(({root,limbs,shadow,ink,shirt},i)=>{
 let [x,y,z]=pts[i],side=i>=5?1:0;root.position.set(x,y,z);root.rotation.y=sign*(side===(e?.a??m.ball)?1:-1)*Math.PI/2+.48
 let p=m.players[side][(e?.five||m.five)[side][i%5]];root.scale.setScalar((p?.height||195)/200)
 if(shirt.n!==p?.no){shirt.n=p.no;let g=shirt.getContext('2d');g.clearRect(0,0,128,96);g.font='bold 88px sans-serif';g.textAlign='center';g.fillStyle='white';g.fillText(p.no,64,79);ink.map.needsUpdate=true}
 shadow.position.set(x,.012,z)
 for(let {k,leg,knee,arm,elbow} of limbs){
 let run=k*Math.sin(u*25+i)*(u<.54?.63:.14);leg.rotation.x=run-.14;knee.rotation.x=.16+Math.max(0,run)
 arm.rotation.x=-run-.47-y*4.1;elbow.rotation.x=-.72;arm.rotation.z=k*.19
 }})
 orb.position.set(...ball);orb.rotation.x=u*23
 let track=ball[0]*.3
 if(camera===1)cam.position.set(track,8,15);else if(camera===2)cam.position.set(-sign*20,6,4);else cam.position.set(0,14.7,19)
 cam.lookAt(camera===0?0:track,0,camera===0?1:0);renderer.render(scene,cam)
 }}
}
