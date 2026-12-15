import * as T from 'three'
import {frame,advertising,reaction} from './broadcast.mjs'
export {advertising}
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
export function paint(canvas,m,mode,camera=0){
 let colors=m.teams.map(t=>t.color);if(colors[0]===colors[1])colors[1]='#cb5135'
 let court=floor(...colors,m.teams[0].name)
 if(mode===2){
 canvas.width=1680;canvas.height=900
 let g=canvas.getContext('2d')
 return {dispose(){},draw(e,u){
 let {pts,ball}=frame(m,e,u)
 g.drawImage(court,0,0)
 for(let j=0;j<100;j++){
  const r=reaction(m,e,u,j)
  g.fillStyle=j%6===2?colors[1]:j%6<2?colors[0]:'#a1b7c5'
  g.fillRect(j*17,0,12,5+Math.max(0,r)*13)
  g.fillRect(j*17,900,12,-5-Math.max(0,reaction(m,e,u,j+100))*13)
 }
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
 const bg=banner.getContext('2d'),mat=panel(banner)
 let previousAd
 function refreshBoard(){
  const ad=advertising(m)
  if(previousAd===ad.left)return
  previousAd=ad.left
  bg.fillStyle=['#072e43','#272351','#831c2a','#06574a'][ad.tone];bg.fillRect(0,0,1024,128)
  bg.fillStyle='#adffcc';bg.font='bold 31px sans-serif';bg.textAlign='center';bg.fillText(ad.label,512,36,958)
  bg.fillStyle='#ffffff';bg.font='bold 78px sans-serif';bg.fillText(ad.left,512,111,965)
  mat.map.needsUpdate=true
 }
 refreshBoard()
 for(let i=-2;i<=2;i++)obj(box,mat,i*6,.55,-8.28,5.96,1.05,.15)
 // Reuse geometry across the stands. Each spectator has a head, shirt, arms and seated legs.
 const crowd=new T.InstancedMesh(new T.SphereGeometry(1,6,5),new T.MeshLambertMaterial(),600*8)
 const matrix=new T.Matrix4(),rot=new T.Quaternion(),v=new T.Vector3(),scale=new T.Vector3(),axis=new T.Vector3(0,0,1)
 let ix=0,stands=[],lastCrowd=-1
 function personPart(x,y,z,w,h,d,angle,tint){
  matrix.compose(v.set(x,y,z),rot.setFromAxisAngle(axis,angle),scale.set(w,h,d))
  crowd.setMatrixAt(ix,matrix);crowd.setColorAt(ix++,new T.Color(tint))
 }
 for(let r=0;r<10;r++){
  obj(box,'#21374b',0,r*.47-.1,-9.4-r*.85,42,.56,.88)
  for(let j=0;j<60;j++){
   const n=j*17+r*31+j*r,x=(j-30)*.69+.21*(r%2),y=.58+r*.47+(n%5)*.013,z=-9.4-r*.85
   const skin=['#96593b','#e8b690','#6c422e','#be876c'][n%4]
   const shirt=[colors[0],colors[0],colors[1],'#f1eeed','#677b97','#293557'][n%6]
   stands.push({x,y,z,skin,ix})
   personPart(x,y,z,.228,.345,.17,.04,shirt)
   personPart(x,y+.45,z+.045,.132,.161,.132,0,skin)
   personPart(x,y+.545,z+.018,.138,.105,.139,0,n%3?'#2e2526':'#594635')
   personPart(x,y-.29,z+.04,.23,.12,.19,0,'#172839')
   for(const k of [-1,1]){
    personPart(x+k*.24,y+(n%7?.01:.34),z+.08,.067,.225,.077,k*(n%7?.16:-.34),skin)
    personPart(x+k*.107,y-.31,z+.22,.088,.093,.225,0,'#243650')
   }
  }
 }
 crowd.instanceMatrix.setUsage(T.DynamicDrawUsage)
 scene.add(crowd)
 function animateCrowd(e,u){
  const stamp=Math.floor(u*28)
  if(lastCrowd===stamp)return
  lastCrowd=stamp
  for(let j=0;j<stands.length;j++){
   const {x,y,z,ix}=stands[j],raw=reaction(m,e,u,j),r=raw+(1-ease(u*4))*reaction(m,m.events[m.events.indexOf(e)-1],1,j)
   const lift=r*.3+Math.sin(j+u*4)*.012
   for(let h=0;h<3;h++){
    crowd.getMatrixAt(ix+h,matrix);matrix.elements[13]=y+[0,.45,.545][h]+lift
    crowd.setMatrixAt(ix+h,matrix)
   }
   for(const k of [-1,1]){
    const angle=k*(.18-r*1.13),p=ix+(k<0?4:6)
    matrix.compose(v.set(x+k*(.23+.1*r),y+lift+.06+.42*r,z+.09),rot.setFromAxisAngle(axis,angle),scale.set(.067,.236,.077))
    crowd.setMatrixAt(p,matrix)
   }
  }
  crowd.instanceMatrix.needsUpdate=true
 }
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
 return {dispose(){crowd.dispose();scene.traverse(o=>{o.geometry?.dispose();o.material?.map?.dispose();o.material?.dispose()});renderer.dispose()},draw(e,u){
 let {pts,ball,sign}=frame(m,e,u)
 refreshBoard();animateCrowd(e,u)
 avatars.forEach(({root,limbs,shadow,ink,shirt},i)=>{
 let [x,y,z]=pts[i],side=i>=5?1:0;root.position.set(x,y,z);const attack=side===(e?.a??m.ball),handler=attack&&i%5===e?.h&&u<.24,shoot=attack&&i%5===e?.i&&e?.shot&&u>.35&&u<.83
 root.rotation.y=attack?Math.atan2(12.4*sign-x,-z):Math.atan2(ball[0]-x,ball[2]-z)
 root.rotation.x=attack?.05:.12
 let p=m.players[side][(e?.five||m.five)[side][i%5]];root.scale.setScalar((p?.height||195)/200)
 if(shirt.n!==p?.no){shirt.n=p.no;let g=shirt.getContext('2d');g.clearRect(0,0,128,96);g.font='bold 88px sans-serif';g.textAlign='center';g.fillStyle='white';g.fillText(p.no,64,79);ink.map.needsUpdate=true}
 shadow.position.set(x,.012,z)
 for(let {k,leg,knee,arm,elbow} of limbs){
 let run=k*Math.sin(u*(e?.rush?31:23)+i)*(u<.52?.62:.13);leg.rotation.x=run-.24;knee.rotation.x=.29+Math.max(0,run)
 arm.rotation.x=shoot?-2.66:handler&&k===1?-1+.53*Math.cos(u*52):-run-.45-y*3.5
 elbow.rotation.x=shoot?-.36:handler?-.27:-.72;arm.rotation.z=k*(attack?.19:.94)
 }})
 orb.position.set(...ball);orb.rotation.x=u*23
 let track=ball[0]*.3
 if(camera===1)cam.position.set(track,8,15);else if(camera===2)cam.position.set(-sign*20,6,4);else cam.position.set(0,14.7,19)
 cam.lookAt(camera===0?0:track,0,camera===0?1:0);renderer.render(scene,cam)
 }}
}
