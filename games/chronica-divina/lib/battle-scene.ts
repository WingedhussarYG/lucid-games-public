import {hulls,vesselSprite} from './ships';

// A bounded, client-only presentation. It never rolls combat, changes HP or saves state.
export type BattleWeapon='laser'|'kinetic'|'missile'|'sonic';
export type BattleUnit={id:string;hull:number;race:number;weapon:BattleWeapon;flagship?:boolean;destroyed?:boolean;guard?:boolean};
export type BattleSide={id:string;color:string;units:BattleUnit[]};
export type BattleShot={from:string;to:string;weapon:BattleWeapon;at:number;salvo?:boolean};
export type BattleScene={sides:BattleSide[];progress:number;salvo?:boolean;shots?:BattleShot[];battery?:{weapon:BattleWeapon;level:number};orbital?:boolean};
export type VesselPainter=(ctx:CanvasRenderingContext2D,u:BattleUnit,x:number,y:number,heading:number,size:number)=>boolean;
const TAU=Math.PI*2;
export const BATTLE_WIDTH=1000,BATTLE_HEIGHT=520;
const weaponPeriods:Record<BattleWeapon,number>={laser:1.65,kinetic:1.4,missile:2.6,sonic:2.3};
export const battleWeapon=(id:number):BattleWeapon=>(['laser','kinetic','missile'] as const)[id%3]??'laser';
export function battlePosition(u:BattleUnit,index:number,count:number,time:number,side:number,sideCount=2){
 const h=hulls[u.hull]??hulls[0],fighter=h.category==='fighter',fortress=h.category==='fortress',angle=sideCount===2?(side===0?Math.PI:0):Math.PI+side*TAU/sideCount;
 const rows=Math.min(4,count),column=Math.floor(index/4),row=index%4-(Math.min(rows,count-column*4)-1)/2;
 const centerX=500+Math.cos(angle)*(sideCount===2?280:330),centerY=252+Math.sin(angle)*(sideCount===2?0:152);
 const phase=time*(fighter?.7:fortress?.065:.19)+index*1.7,entry=1-Math.min(1,time/2.5);
 const localX=(column-(Math.ceil(count/4)-1)/2)*66+entry*60+(fighter?Math.cos(phase)*125:Math.sin(phase)*(fortress?6:23));
 const localY=row*(sideCount>2?32:91)+(fighter?Math.sin(phase)*28:Math.cos(phase*.7)*(fortress?4:12));
 const x=centerX+Math.cos(angle)*localX-Math.sin(angle)*localY,y=centerY+Math.sin(angle)*localX+Math.cos(angle)*localY;
 const heading=fighter?angle+Math.atan2(28*Math.cos(phase),-125*Math.sin(phase)):angle+Math.PI+Math.sin(phase)*.12;
 const size=(fortress?119:fighter?48:h.category==='bomber'?60:h.category==='transport'?73:85)*(u.flagship?1.13:1)*(sideCount>2?.82:1);
 return {x,y,heading,size};
}

export function paintBattleBackground(ctx:CanvasRenderingContext2D,orbital=false){
 ctx.fillStyle='#030813';ctx.fillRect(0,0,BATTLE_WIDTH,BATTLE_HEIGHT);
 const clouds=[[280,165,360,'#193b553a'],[725,260,380,'#3e275248'],[540,400,250,'#1c485231']] as const;
 for(const [x,y,r,color] of clouds){const g=ctx.createRadialGradient(x,y,0,x,y,r);g.addColorStop(0,color);g.addColorStop(1,'#03081300');ctx.fillStyle=g;ctx.fillRect(0,0,BATTLE_WIDTH,BATTLE_HEIGHT);}
 for(let i=0;i<190;i++){ctx.fillStyle=i%5===0?'#c6ddf0a0':'#7ea0c34a';const size=i%11===0?2:1;ctx.fillRect((i*137+23)%1000,(i*83+31)%520,size,size);}
 ctx.strokeStyle='#729cb30d';ctx.lineWidth=1;
 for(let r=110;r<500;r+=110){ctx.beginPath();ctx.ellipse(500,260,r,r*.64,0,0,TAU);ctx.stroke();}
 if(orbital){ctx.save();ctx.translate(1100,410);const atmosphere=ctx.createRadialGradient(0,0,175,0,0,194);atmosphere.addColorStop(0,'#315b7500');atmosphere.addColorStop(.84,'#73cbed55');atmosphere.addColorStop(1,'#73cbed00');ctx.fillStyle=atmosphere;ctx.beginPath();ctx.arc(0,0,194,0,TAU);ctx.fill();const globe=ctx.createLinearGradient(-190,-190,130,140);globe.addColorStop(0,'#294b62');globe.addColorStop(.6,'#0d182c');globe.addColorStop(1,'#030812');ctx.fillStyle=globe;ctx.beginPath();ctx.arc(0,0,182,0,TAU);ctx.fill();ctx.restore();}
}
function exhaust(ctx:CanvasRenderingContext2D,u:BattleUnit,p:ReturnType<typeof battlePosition>,time:number,color:string){
 ctx.save();ctx.translate(p.x,p.y);ctx.rotate(p.heading);
 const biological=u.race===4||u.race===13,tail=-p.size*.28;
 for(let j=0;j<2;j++){const flicker=Math.sin(time*17+u.hull+j*2)*3,length=p.size*(j?.52:.7),gradient=ctx.createLinearGradient(tail,0,tail-length,0);gradient.addColorStop(0,biological?color+'85':'#acf1ffe0');gradient.addColorStop(.28,color+'65');gradient.addColorStop(1,color+'00');ctx.fillStyle=gradient;ctx.beginPath();ctx.moveTo(tail,-3-j);ctx.bezierCurveTo(tail-length*.25,-7-flicker,tail-length*.8,4+flicker,tail-length,Math.sin(time*5+j)*6);ctx.bezierCurveTo(tail-length*.6,3,tail-length*.25,7+flicker,tail,3+j);ctx.closePath();ctx.fill();}
 ctx.restore();
}
function impact(ctx:CanvasRenderingContext2D,x:number,y:number,age:number,color:string,salvo=false){
 if(age<0||age>0.42)return;const life=age/.42,r=4+life*(salvo?40:25);
 ctx.save();ctx.globalAlpha=1-life;ctx.strokeStyle=color;ctx.lineWidth=2*(1-life)+.5;ctx.beginPath();ctx.ellipse(x,y,r,r*.62,-.4,0,TAU);ctx.stroke();ctx.fillStyle='#fff4d6';ctx.beginPath();ctx.arc(x,y,Math.max(.1,5*(1-life)),0,TAU);ctx.fill();
 ctx.strokeStyle='#f7c378';ctx.lineWidth=1.2;
 for(let i=0;i<7;i++){const a=i*TAU/7+.3;ctx.beginPath();ctx.moveTo(x+Math.cos(a)*r*.45,y+Math.sin(a)*r*.45);ctx.lineTo(x+Math.cos(a)*r,y+Math.sin(a)*r);ctx.stroke();}ctx.restore();
}
function shot(ctx:CanvasRenderingContext2D,from:{x:number;y:number},to:{x:number;y:number},age:number,weapon:BattleWeapon,color:string,seed:number,salvo=false){
 const duration=weapon==='laser'?.17:weapon==='missile'?.9:weapon==='sonic'?.78:.42;
 if(age<0||age>duration+.42)return;
 if(age>=duration){impact(ctx,to.x,to.y,age-duration,color,salvo);return;}
 const t=age/duration,angle=Math.atan2(to.y-from.y,to.x-from.x),bend=weapon==='missile'?Math.sin(t*Math.PI)*(seed%2?38:-38):0,x=from.x+(to.x-from.x)*t-Math.sin(angle)*bend,y=from.y+(to.y-from.y)*t+Math.cos(angle)*bend;
 ctx.save();ctx.strokeStyle=color;ctx.fillStyle=color;ctx.lineWidth=salvo?3:1.8;
 // Brief muzzle flash at the source; no persistent particle allocation.
 if(t<.3){ctx.globalAlpha=1-t*2;ctx.beginPath();ctx.arc(from.x,from.y,4+t*12,0,TAU);ctx.fill();ctx.globalAlpha=1;}
 if(weapon==='laser'){
  ctx.globalAlpha=Math.sin(Math.PI*t)*.8;ctx.lineWidth=salvo?7:4;ctx.beginPath();ctx.moveTo(from.x,from.y);ctx.lineTo(to.x,to.y);ctx.stroke();ctx.strokeStyle='#e7fffa';ctx.lineWidth=1;ctx.globalAlpha=1;ctx.stroke();
 }else if(weapon==='missile'){
  ctx.globalAlpha=.35;ctx.lineWidth=2;ctx.beginPath();for(let j=0;j<8;j++){const q=Math.max(0,t-j*.025),curve=Math.sin(q*Math.PI)*(seed%2?38:-38),px=from.x+(to.x-from.x)*q-Math.sin(angle)*curve,py=from.y+(to.y-from.y)*q+Math.cos(angle)*curve;if(j===0)ctx.moveTo(px,py);else ctx.lineTo(px,py);}ctx.stroke();ctx.globalAlpha=1;ctx.translate(x,y);ctx.rotate(angle);ctx.fillStyle='#f7e2b9';ctx.beginPath();ctx.moveTo(6,0);ctx.lineTo(-4,-2.5);ctx.lineTo(-4,2.5);ctx.closePath();ctx.fill();ctx.fillStyle=color;ctx.fillRect(-9,-1,6,2);
 }else if(weapon==='sonic'){
  ctx.translate(x,y);ctx.rotate(angle);for(let j=0;j<3;j++){ctx.globalAlpha=(1-j*.25)*(1-t*.4);ctx.beginPath();ctx.arc(-j*12,0,9+t*18,-.85,.85);ctx.stroke();}
 }else{
  ctx.translate(x,y);ctx.rotate(angle);ctx.fillStyle='#fff0c9';ctx.fillRect(-4,-1.5,salvo?12:8,3);ctx.globalAlpha=.45;ctx.strokeStyle=color;ctx.beginPath();ctx.moveTo(-6,0);ctx.lineTo(-28,0);ctx.stroke();
 }ctx.restore();
}

export function renderBattleScene(ctx:CanvasRenderingContext2D,scene:BattleScene,time:number,paintVessel:VesselPainter,background?:CanvasImageSource){
 if(background)ctx.drawImage(background,0,0);else paintBattleBackground(ctx,scene.orbital);
 const sides=scene.sides.slice(0,10),positions=new Map<string,ReturnType<typeof battlePosition>>(),actors:{u:BattleUnit;p:ReturnType<typeof battlePosition>;side:BattleSide;sideIndex:number;index:number}[]=[];
 sides.forEach((side,sideIndex)=>side.units.slice(0,10).forEach((u,index)=>{const p=battlePosition(u,index,Math.min(10,side.units.length),time,sideIndex,sides.length);positions.set(u.id,p);actors.push({u,p,side,sideIndex,index});}));
 // Soft wakes make heading and movement readable against the star field.
 for(const {u,p,side} of actors){if(u.destroyed)continue;exhaust(ctx,u,p,time,side.color);ctx.save();ctx.strokeStyle=side.color+(u.flagship?'80':'35');ctx.lineWidth=u.flagship?1.3:.8;ctx.beginPath();ctx.ellipse(p.x,p.y,p.size*.57,p.size*.3,p.heading,0,TAU);ctx.stroke();ctx.restore();}
 for(const {u,p,side} of actors){
  ctx.save();if(u.destroyed)ctx.globalAlpha=.16;
  if(!paintVessel(ctx,u,p.x,p.y,p.heading,p.size)){ctx.translate(p.x,p.y);ctx.rotate(p.heading);ctx.strokeStyle=side.color;ctx.beginPath();ctx.moveTo(p.size*.4,0);ctx.lineTo(-p.size*.35,-p.size*.15);ctx.lineTo(-p.size*.2,0);ctx.lineTo(-p.size*.35,p.size*.15);ctx.closePath();ctx.stroke();}ctx.restore();
  if(u.guard&&!u.destroyed){ctx.strokeStyle=side.color+'90';ctx.lineWidth=1.5;ctx.beginPath();ctx.ellipse(p.x,p.y,p.size*.63,p.size*.41,p.heading,0,TAU);ctx.stroke();}
 }
 if(scene.shots){
  for(const [i,event] of scene.shots.slice(0,40).entries()){const from=positions.get(event.from),to=positions.get(event.to),actor=actors.find(a=>a.u.id===event.from);if(from&&to&&actor)shot(ctx,from,to,time-event.at,event.weapon,actor.side.color,i,event.salvo);}
 }else{
  for(const {u,p,side,index,sideIndex} of actors){if(u.destroyed)continue;const enemies=actors.filter(a=>a.sideIndex!==sideIndex&&!a.u.destroyed);if(!enemies.length)continue;const target=enemies[(index*3+sideIndex)%enemies.length],period=weaponPeriods[u.weapon]*(scene.salvo&&sideIndex===0?.62:1),age=(time+index*.37+sideIndex*.63)%period;
   shot(ctx,p,target.p,age,u.weapon,side.color,index,scene.salvo&&sideIndex===0);
  }
 }
 if(scene.battery&&sides[0]?.units.length){for(let n=0;n<3;n++){const x=959,y=123+n*118,color='#efa1ba',to=positions.get(sides[0].units[n%sides[0].units.length].id)!;ctx.save();ctx.translate(x,y);ctx.rotate(-.15);ctx.fillStyle='#1b2d40';ctx.strokeStyle=color+'99';ctx.lineWidth=1.5;ctx.beginPath();ctx.rect(-10,-8,20,16);ctx.fill();ctx.stroke();ctx.fillStyle='#aab8c3';ctx.fillRect(-19,-4,13,3);ctx.fillRect(-19,2,13,3);ctx.restore();shot(ctx,{x:x-19,y},to,(time+n*.57)%2.1,scene.battery.weapon,color,n);}}
 // Progress denotes presentation time, never invented hull damage.
 ctx.fillStyle='#638ca630';ctx.fillRect(30,501,940,2);ctx.fillStyle='#86d9d599';ctx.fillRect(30,501,940*Math.max(0,Math.min(1,scene.progress)),2);
}

export function paintAtlasVessel(ctx:CanvasRenderingContext2D,u:BattleUnit,x:number,y:number,heading:number,size:number,image:CanvasImageSource){
 const sprite=vesselSprite(hulls[u.hull]??hulls[0],u.race,true);ctx.save();ctx.translate(x,y);ctx.rotate(heading-sprite.bowAngle*Math.PI/180);const height=size*sprite.h/sprite.w;ctx.drawImage(image,sprite.x,sprite.y,sprite.w,sprite.h,-size/2,-height/2,size,height);ctx.restore();
}
