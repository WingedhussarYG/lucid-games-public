import {translate} from './i18n/translate';
import {browserLocale} from './i18n/locales';
import {drawQuarterHull} from './ship-quarter';
import {shipGeometry,hullDimensions} from './ship-geometry';
import {weaponRange,type WeaponId} from './systems';
import {type Sim,type Unit,visible,WORLD} from './engine';
import {CLASSES,coastPoints,type Island} from './naval';
import {project,groundTransform,worldToScreen,screenToWorld,type Camera,type Point} from './battle-view';
export {screenToWorld,worldToScreen,type Camera} from './battle-view';
function coast(ctx:CanvasRenderingContext2D,island:Island,scale=1){ctx.beginPath();coastPoints(island,scale).forEach((p,i)=>i?ctx.lineTo(p.x,p.y):ctx.moveTo(p.x,p.y));ctx.closePath();}
function ring(ctx:CanvasRenderingContext2D,x:number,y:number,r:number){ctx.beginPath();ctx.arc(x,y,r,0,Math.PI*2);}
type Aim={x:number;y:number;weapon?:WeaponId;focus?:number};
export function renderSea(ctx:CanvasRenderingContext2D,s:Sim,w:number,h:number,zoom:number,aim:Aim,time:number):Camera{
 const mine=s.config.viewUnit??0,player=s.units[mine],selected=player.hp>0?player:s.units.find(u=>u.team===0&&u.hp>0)||player;
 const center=project(selected),scale=Math.max(w/1900,h/1250)*zoom;
 // Follow the waterline in the clear space between the existing HUD panels.
 const camera={x:center.x-w*.46/scale,y:center.y-h*.47/scale,scale};
 ctx.clearRect(0,0,w,h);ctx.fillStyle=s.map.sea;ctx.fillRect(0,0,w,h);
 const glow=ctx.createLinearGradient(0,0,w,h);glow.addColorStop(0,'#06192260');glow.addColorStop(.48,'#40788a22');glow.addColorStop(1,'#061b2860');ctx.fillStyle=glow;ctx.fillRect(0,0,w,h);
 ctx.save();groundTransform(ctx,camera);
 ctx.strokeStyle='#c4e2e409';ctx.lineWidth=.7;
 for(let x=0;x<=WORLD.w;x+=200){ctx.beginPath();ctx.moveTo(x,0);ctx.lineTo(x,WORLD.h);ctx.stroke();}
 for(let y=0;y<=WORLD.h;y+=200){ctx.beginPath();ctx.moveTo(0,y);ctx.lineTo(WORLD.w,y);ctx.stroke();}
 for(let i=0;i<180;i++){const x=(i*173.7+time*3)%2400,y=(i*287.3)%1600;ctx.strokeStyle=`rgba(163,211,215,${.04+.025*Math.sin(time+i)})`;ctx.beginPath();ctx.moveTo(x,y);ctx.quadraticCurveTo(x+13,y-4,x+29,y);ctx.stroke();}
 for(const island of s.map.islands){
  ctx.save();ctx.translate(island.x,island.y);ctx.rotate(island.angle);
  for(let j=4;j>=1;j--){coast(ctx,island,1+j*.04);ctx.fillStyle=j===1?'#91c9b43a':`rgba(60,126,139,${.035*j})`;ctx.fill();}
  coast(ctx,island);ctx.fillStyle=s.map.land;ctx.fill();ctx.strokeStyle=s.map.climate==='arctic'?'#cbd7d3':'#bac394';ctx.lineWidth=3;ctx.stroke();ctx.save();ctx.clip();
  const shade=ctx.createLinearGradient(-island.rx,-island.ry,island.rx,island.ry);shade.addColorStop(0,s.map.climate==='arctic'?'#eaf0e3aa':'#9eaf713b');shade.addColorStop(1,'#081c2599');ctx.fillStyle=shade;ctx.fillRect(-island.rx,-island.ry,island.rx*2,island.ry*2);
  for(let k=0;k<110;k++){const a=k*2.399+island.seed,r=Math.sqrt((k+.5)/110),x=Math.cos(a)*island.rx*r,y=Math.sin(a)*island.ry*r;ctx.fillStyle=s.map.climate==='arctic'?(k%3?'#e2e9df17':'#30485430'):(k%3?'#233d2f33':'#afbf7a23');ctx.beginPath();ctx.ellipse(x,y,4+k%9,8+k%12,k,0,Math.PI*2);ctx.fill();}
  for(let k=1;k<4;k++){ctx.save();ctx.translate(-k*7,-k*6);coast(ctx,island,1-k*.18);ctx.strokeStyle=s.map.climate==='arctic'?'#43596545':'#20362d45';ctx.lineWidth=2;ctx.stroke();ctx.restore();}
  ctx.restore();ctx.restore();
 }
 if(s.config.mode!=='raid')for(const z of s.zones){ctx.strokeStyle=z.owner===0?'#6eb4ff':z.owner===1?'#ed8a80':'#c0cad080';ctx.fillStyle=z.owner===0?'#6eb4ff0b':z.owner===1?'#ed8a800b':'#bacdda08';ctx.setLineDash([7,7]);ctx.lineWidth=2;ring(ctx,z.x,z.y,145);ctx.fill();ctx.stroke();ctx.setLineDash([]);if(z.progress>0){ctx.beginPath();ctx.arc(z.x,z.y,150,-Math.PI/2,-Math.PI/2+z.progress/10*Math.PI*2);ctx.strokeStyle=z.capture===0?'#6eb4ff':'#ed8a80';ctx.lineWidth=4;ctx.stroke();}}
 const ships=s.units.filter(u=>(u.hp>0||s.tick-u.deadAt<130)&&visible(s,u));
 for(const u of ships){
  if(u.hp<=0)continue;const model=hullDimensions(u.ship),len=model.length,width=model.width,wake=Math.abs(u.speed)*2.1;
  ctx.save();ctx.translate(u.x,u.y);ctx.rotate(u.angle);
  if(wake>2){for(let j=0;j<4;j++){ctx.strokeStyle=`rgba(213,242,238,${.2-j*.04})`;ctx.lineWidth=2.2-j*.4;ctx.beginPath();ctx.moveTo(len*.35,-width*.35);ctx.quadraticCurveTo(-len*.2,-width*.65,-len*.5-wake*.7,-width-j*4);ctx.moveTo(len*.35,width*.35);ctx.quadraticCurveTo(-len*.2,width*.65,-len*.5-wake*.7,width+j*4);ctx.stroke();}ctx.strokeStyle='#d1ecea55';ctx.lineWidth=4;ctx.beginPath();ctx.moveTo(-len*.48,0);ctx.lineTo(-len*.6-wake,0);ctx.stroke();}
  if(u.id===mine||u.id===aim.focus){ctx.strokeStyle=u.id===mine?'#ffffff90':'#f3ce83';ctx.lineWidth=1.4;ctx.setLineDash(u.id===mine?[]:[5,4]);ctx.beginPath();ctx.ellipse(0,0,len*.58,width*.85,0,0,Math.PI*2);ctx.stroke();ctx.setLineDash([]);}ctx.restore();
 }
 if(player.hp>0){ctx.strokeStyle='#d7bb7640';ctx.lineWidth=1;ctx.setLineDash([3,8]);ring(ctx,player.x,player.y,weaponRange(player.ship,aim.weapon??0));ctx.stroke();ctx.setLineDash([]);ctx.strokeStyle='#dac38390';ring(ctx,aim.x,aim.y,14);ctx.moveTo(aim.x-23,aim.y);ctx.lineTo(aim.x-9,aim.y);ctx.moveTo(aim.x+9,aim.y);ctx.lineTo(aim.x+23,aim.y);ctx.moveTo(aim.x,aim.y-23);ctx.lineTo(aim.x,aim.y-9);ctx.stroke();}
 ctx.strokeStyle='#83acb065';ctx.lineWidth=2;ctx.strokeRect(0,0,WORLD.w,WORLD.h);ctx.restore();
 // All raised geometry is depth sorted, independent of team or array order.
 ships.sort((a,b)=>(a.x+a.y)-(b.x+b.y)||a.id-b.id);
 for(const u of ships){const p=worldToScreen(u,camera),margin=(hullDimensions(u.ship).length*.85+80)*scale;if(p.x+margin<0||p.x-margin>w||p.y+margin<0||p.y-margin>h)continue;drawShip(ctx,u,time,s,aim,camera);}
 for(const p of s.shots){
  const progress=1-p.life/p.total,height=p.kind==='shell'?Math.sin(Math.max(0,Math.min(1,progress))*Math.PI)*42:p.kind==='plane'?33:p.kind==='missile'?12:0,q=worldToScreen(p,camera,height);
  const angle=p.kind==='shell'?Math.atan2(p.ty-p.fromY,p.tx-p.fromX):p.angle,prev=worldToScreen({x:p.x-Math.cos(angle)*16,y:p.y-Math.sin(angle)*16},camera,height),bearing=Math.atan2(q.y-prev.y,q.x-prev.x);
  ctx.save();ctx.translate(q.x,q.y);ctx.rotate(bearing);ctx.scale(scale,scale);
  if(p.kind==='shell'){ctx.strokeStyle=p.ammo==='HE'?'#ffb968':'#f3eac6';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(-16,0);ctx.lineTo(0,0);ctx.stroke();ctx.fillStyle='#fff0b4';ctx.fillRect(-1,-1,3,3);}
  else{ctx.strokeStyle=p.team===0?'#d1e4daaa':'#ffd4c0aa';ctx.lineWidth=1.5;ctx.beginPath();ctx.moveTo(-21,-3);ctx.lineTo(1,0);ctx.lineTo(-21,3);ctx.stroke();ctx.fillStyle=p.team===0?'#d2e6e3':'#c1a299';ctx.fillRect(-7,-1,11,3);if(p.kind==='plane'){ctx.fillRect(-2,-8,4,16);ctx.fillRect(-7,-4,3,8);}if(p.kind==='missile'){ctx.fillStyle='#f7bb78';ctx.fillRect(-13,-1,6,3);}}
  ctx.restore();
 }
 for(const fx of s.effects){const q=worldToScreen(fx,camera),r=fx.size*(.5+fx.age)*scale;ctx.save();ctx.globalAlpha=Math.max(0,1-fx.age/(fx.kind==='sink'?4:1));if(fx.kind==='splash'||fx.kind==='collision'){ctx.beginPath();ctx.ellipse(q.x,q.y,r,r*.48,0,0,Math.PI*2);ctx.strokeStyle=fx.kind==='collision'?'#e7faff':'#d1f3f4';ctx.lineWidth=fx.kind==='collision'?2.5:1.5;ctx.stroke();if(fx.kind==='collision'){ctx.beginPath();ctx.ellipse(q.x,q.y-2*scale,r*.5,r*.28,0,0,Math.PI*2);ctx.stroke();}}else{const grad=ctx.createRadialGradient(q.x,q.y-r*.3,0,q.x,q.y-r*.3,r);grad.addColorStop(0,'#fff1b9');grad.addColorStop(.2,'#ff9c43');grad.addColorStop(.55,'#ad4b2377');grad.addColorStop(1,'#3b313000');ctx.fillStyle=grad;ctx.fillRect(q.x-r,q.y-r*1.3,r*2,r*2);}ctx.restore();}
 if(s.config.mode!=='raid')s.zones.forEach((z,i)=>{const q=worldToScreen(z,camera);ctx.textAlign='center';ctx.font='600 20px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';ctx.fillStyle=z.owner===0?'#90c7ff':z.owner===1?'#f59b90':'#c4cfd4';ctx.fillText('ABC'[i],q.x,q.y+6);});
 drawLabels(ctx,ships,s,aim,camera,w,h);
 return camera;
}
const bossImages:Record<string,HTMLImageElement>={};
function bossImage(id:string){if(typeof Image==='undefined')return null;if(!bossImages[id]){const image=new Image();image.src=`/art/raids/${id}.webp`;bossImages[id]=image;}return bossImages[id].complete&&bossImages[id].naturalWidth?bossImages[id]:null;}
function drawShip(ctx:CanvasRenderingContext2D,u:Unit,time:number,s:Sim,aim:Aim,camera:Camera){
 const g=shipGeometry(u.ship),q=worldToScreen(u,camera),mine=s.config.viewUnit??0,target=s.units[u.id===mine?aim.focus??-1:u.target];
 const bearing=target?Math.atan2(target.y-u.y,target.x-u.x)-u.angle:u.id===mine?Math.atan2(aim.y-u.y,aim.x-u.x)-u.angle:undefined;
 ctx.save();ctx.translate(q.x,q.y);ctx.scale(camera.scale,camera.scale);if(u.hp<=0)ctx.globalAlpha=Math.max(0,1-(s.tick-u.deadAt)/130)*.5;else if(u.sub>0)ctx.globalAlpha=.4;
 const ghost=s.config.mode==='raid'&&s.config.bossId==='ghost-fleet'&&u.ship.id.startsWith('raid-ghost-fleet-');
 if(ghost&&u.hp>0){const radius=g.length*.64;const glow=ctx.createRadialGradient(0,0,1,0,0,radius);glow.addColorStop(0,'#65f9d12b');glow.addColorStop(1,'#65f9d100');ctx.save();ctx.scale(1,.55);ctx.fillStyle=glow;ctx.fillRect(-radius,-radius,radius*2,radius*2);ctx.restore();}
 const art=s.config.mode==='raid'&&u.ship.id.startsWith(`raid-${s.config.bossId}-`)&&['eltha','serpent'].includes(s.config.bossId||'')?bossImage(s.config.bossId!):null;
 if(art){const size=hullDimensions(u.ship).length;ctx.drawImage(art,-size/2,-size*art.height/art.width*.68,size,size*art.height/art.width);}
 else drawQuarterHull(ctx,u.ship,u.angle,{aim:bearing,time,dead:u.hp<=0,screenLength:g.length*camera.scale,ghost});
 if(u.hp>0){const stern=project({x:-Math.cos(u.angle)*g.length*.33,y:-Math.sin(u.angle)*g.length*.33},g.freeboard*g.length/100);ctx.fillStyle=u.id===mine?'#ffffff':u.team===0?'#77bbff':'#ff9488';ctx.beginPath();ctx.arc(stern.x,stern.y,2.1,0,Math.PI*2);ctx.fill();}
 ctx.restore();
 if(u.smoke>0){ctx.save();ctx.globalAlpha=.18;for(let i=0;i<9;i++){const p=worldToScreen({x:u.x+Math.sin(i*2+time*.2)*45,y:u.y+Math.cos(i*2)*35},camera,8+i*2);ctx.beginPath();ctx.ellipse(p.x,p.y,28*camera.scale,20*camera.scale,0,0,Math.PI*2);ctx.fillStyle='#b9c7c9';ctx.fill();}ctx.restore();}
 if(u.burn>0){const p=worldToScreen(u,camera,10);ctx.fillStyle='#ff9946';ctx.beginPath();ctx.ellipse(p.x,p.y,(4+Math.sin(time*12))*camera.scale,9*camera.scale,0,0,Math.PI*2);ctx.fill();}
}
function drawLabels(ctx:CanvasRenderingContext2D,ships:Unit[],s:Sim,aim:Aim,c:Camera,w:number,h:number){
 const mine=s.config.viewUnit??0,used:{x:number;y:number;w:number;h:number}[]=[];
 const ordered=ships.filter(u=>u.hp>0).sort((a,b)=>(a.id===mine?-2:a.id===aim.focus?-1:0)-(b.id===mine?-2:b.id===aim.focus?-1:0));
 for(const u of ordered){const g=shipGeometry(u.ship),p=worldToScreen(u,c),direction=project({x:Math.cos(u.angle)*g.length*.5,y:Math.sin(u.angle)*g.length*.5}),rise=(Math.abs(direction.y)+(g.freeboard+g.bridgeHeight+7)*g.length/100*.86)*c.scale;
  if(p.x< -80||p.x>w+80||p.y< -100||p.y>h+100)continue;
  const locale=browserLocale(),name=translate(u.ship.name,locale),detail=`T${u.ship.tier} · ${translate(CLASSES[u.ship.classId].name,locale)}`,color=u.id===mine?'#fff':u.team===0?'#92cbff':'#ffb3a3';ctx.font=`${u.id===mine?'600 ':''}14px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif`;
  const nameWidth=ctx.measureText(name).width;ctx.font='12px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';const width=Math.max(64,nameWidth+12,ctx.measureText(detail).width+12);ctx.font=`${u.id===mine?'600 ':''}14px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif`;let y=p.y-rise-18;
  for(let i=0;i<4&&used.some(r=>p.x+width/2>r.x&&p.x-width/2<r.x+r.w&&y+28>r.y&&y<r.y+r.h);i++)y-=30;
  used.push({x:p.x-width/2,y,w:width,h:29});ctx.textAlign='center';ctx.lineJoin='round';ctx.lineWidth=3;ctx.strokeStyle='#071c2de0';ctx.strokeText(name,p.x,y+11);ctx.fillStyle=color;ctx.fillText(name,p.x,y+11);
  ctx.font='12px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';ctx.strokeText(detail,p.x,y+25);ctx.fillStyle=u.id===mine?'#dce9ed':'#b3cbd5';ctx.fillText(detail,p.x,y+25);
  ctx.fillStyle='#061722dd';ctx.fillRect(p.x-23,y+30,46,3);ctx.fillStyle=color;ctx.fillRect(p.x-23,y+30,46*Math.max(0,u.hp/u.ship.hp),3);
 }
}
export function pickTarget(s:Sim,point:Point,c:Camera){
 let found:Unit|undefined,best=Infinity;
 for(const u of s.units){if(u.team!==1||u.hp<=0||!visible(s,u))continue;const g=shipGeometry(u.ship),half=g.length*.4,z=g.freeboard*g.length/100;
  const a=worldToScreen({x:u.x-Math.cos(u.angle)*half,y:u.y-Math.sin(u.angle)*half},c,z),b=worldToScreen({x:u.x+Math.cos(u.angle)*half,y:u.y+Math.sin(u.angle)*half},c,z),dx=b.x-a.x,dy=b.y-a.y,f=Math.max(0,Math.min(1,((point.x-a.x)*dx+(point.y-a.y)*dy)/(dx*dx+dy*dy||1))),distance=Math.hypot(point.x-a.x-f*dx,point.y-a.y-f*dy),upper=worldToScreen(u,c,z+g.bridgeHeight*.6),mastDistance=Math.hypot(point.x-upper.x,point.y-upper.y),score=Math.min(distance,mastDistance);
  if(score<Math.max(12,g.width*c.scale*.55+6)&&score<best){found=u;best=score;}
 }
 return found;
}
export function renderMini(ctx:CanvasRenderingContext2D,s:Sim,w:number,h:number,camera?:Camera,view?:{w:number;h:number}){
 ctx.clearRect(0,0,w,h);ctx.fillStyle='#0a202b55';ctx.fillRect(0,0,w,h);ctx.save();ctx.scale(w/WORLD.w,h/WORLD.h);
 for(const i of s.map.islands){ctx.save();ctx.translate(i.x,i.y);ctx.rotate(i.angle);coast(ctx,i);ctx.fillStyle='#6b8389';ctx.fill();ctx.restore();}
 if(s.config.mode!=='raid')for(const z of s.zones){ctx.strokeStyle=z.owner===0?'#6eb4ff':z.owner===1?'#e38878':'#99b6bf';ctx.lineWidth=13;ring(ctx,z.x,z.y,110);ctx.stroke();}
 if(camera&&view){ctx.beginPath();[{x:0,y:0},{x:view.w,y:0},{x:view.w,y:view.h},{x:0,y:view.h}].forEach((p,i)=>{const q=screenToWorld(p,camera);if(i)ctx.lineTo(q.x,q.y);else ctx.moveTo(q.x,q.y);});ctx.closePath();ctx.strokeStyle='#e1d6a888';ctx.lineWidth=8;ctx.stroke();}
 for(const u of s.units){if(u.hp<=0||!visible(s,u))continue;ctx.fillStyle=u.id===(s.config.viewUnit??0)?'#ffffff':u.team===0?'#6eb4ff':'#e58a78';ring(ctx,u.x,u.y,u.id===(s.config.viewUnit??0)?30:22);ctx.fill();}
 ctx.restore();
}
