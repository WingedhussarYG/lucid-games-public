import type {Game} from '../../lib/game.ts';
import {vessel} from '../../lib/fleets.ts';
import {bossHull,bossSprite} from '../../lib/raid-appearance.ts';
import {raidAttack,raidMoment,RAID_OPENING_MS,RAID_VOLLEY_MS,type RaidRun} from '../../lib/raid-timeline.ts';
import {drawSternWater} from './water-wake.ts';
import {drawShipModel} from './ship-model.ts';
import {drawCombatWater,combatEffect} from './quarter-combat.ts';
import {quarterBearing} from '../../lib/quarter-view.ts';
import {ALLIED_COMBAT_SIZE,fleetFormation,raidVisualScale} from '../../lib/combat-layout.ts';

export type RaidImage={source:CanvasImageSource;width:number;height:number};
type Images=(src:string)=>RaidImage|null;
type Point={x:number;y:number;size:number};
const TAU=Math.PI*2,clamp=(n:number)=>Math.max(0,Math.min(1,n));
const pulse=(n:number)=>n>0&&n<1?Math.sin(n*Math.PI)**2:0;
export function raidSceneAssets(_s:Game,run:RaidRun){const body=bossSprite(run.bossId);return ['/images/sea-effects.webp',...(body?[body]:[])];}

// Vessel bosses share the allied mesh/camera. New quarter-view creature sprites
// bend and lunge on the same water plane without any fixed horizontal bow mask.
export function drawRaidFrame(ctx:CanvasRenderingContext2D,w:number,h:number,s:Game,run:RaidRun,now:number,images:Images,reduced=false,translate:(text:string)=>string=value=>value){
 const moment=raidMoment(run,now),elapsed=Math.max(0,(now-run.startedAt)/1000),t=reduced?0:elapsed;
 const attack=raidAttack(run.bossId),creature=['tentacles','serpent','ram'].includes(attack),modern=attack==='autocannon';
 const combatTime=Math.max(0,elapsed-RAID_OPENING_MS/1000),beat=Math.floor(combatTime/(RAID_VOLLEY_MS/1000)),phase=combatTime%(RAID_VOLLEY_MS/1000);
 const firing=moment.phase==='engaged',fx=images('/images/sea-effects.webp');
 function effect(cell:number,x:number,y:number,width:number,height:number,opacity=1,rotation=0){
  if(!fx||opacity<=0)return;const sw=fx.width/4,sh=fx.height/2;
  ctx.save();ctx.translate(x,y);ctx.rotate(rotation);ctx.globalAlpha=clamp(opacity);ctx.drawImage(fx.source,cell%4*sw,Math.floor(cell/4)*sh,sw,sh,-width/2,-height/2,width,height);ctx.restore();
 }
 function splash(x:number,y:number,size:number,age:number,strong=false){
  if(age<0||age>1.5)return;const p=age/1.5,a=Math.sin(Math.PI*p)**.55;
  effect(4,x,y-size*.2,size*(.65+p*.6),size*(strong?1.1:.8),a*.9);
  ctx.save();ctx.strokeStyle=`rgba(204,238,236,${(1-p)*.65})`;ctx.lineWidth=1.2;ctx.beginPath();ctx.ellipse(x,y,size*(.1+p*.7),size*(.04+p*.16),0,0,TAU);ctx.stroke();ctx.restore();
 }
 function muzzle(x:number,y:number,size:number,age:number,angle:number,isModern=false){
  if(age<0||age>3)return;
  if(age<.18)effect(3,x,y,size*.9,size*.45,1-age/.18,angle);
  const p=age/3;effect(2,x-age*size*.24,y-age*size*.3,size*(.5+p*1.8),size*(.4+p*1.4),(1-p)*(isModern?.38:.7));
 }
 function shot(from:Point,to:Point,age:number,gun:number,isModern=false,miss=false){
  if(age<0||age>3)return;
  const sx=from.x+(gun-1)*from.size*.09,sy=from.y-from.size*.15,tx=to.x+(gun-1)*to.size*.10+(miss?to.size*.45:0),ty=to.y-(miss?-7:to.size*.2);
  const angle=Math.atan2(ty-sy,tx-sx),flight=isModern?.32:.82,q=clamp(age/flight);
  muzzle(sx,sy,from.size*.46,age,angle,isModern);
  if(age<flight){
   const px=sx+(tx-sx)*q,py=sy+(ty-sy)*q-Math.sin(q*Math.PI)*(isModern?2:15);
   ctx.save();ctx.lineCap='round';ctx.lineWidth=isModern?2.3:1.3;ctx.strokeStyle=isModern?'#ffc678':'rgba(190,181,153,.65)';
   const length=isModern?16:5;ctx.beginPath();ctx.moveTo(px-Math.cos(angle)*length,py-Math.sin(angle)*length);ctx.lineTo(px,py);ctx.stroke();
   ctx.fillStyle=isModern?'#ffefca':'#182228';ctx.beginPath();ctx.arc(px,py,isModern?2:2.8,0,TAU);ctx.fill();ctx.restore();
  }
  if(age>=flight){const hit=age-flight,impactSize=Math.min(to.size,from.size*1.15,110);if(miss)splash(tx,ty,impactSize*.7,hit);else {effect(5,tx,ty-3,impactSize*(isModern?.9:.65),impactSize*.5,clamp(1-hit/1.15));splash(tx+impactSize*.3,ty+14,impactSize*.55,hit);}}
 }
 drawCombatWater(ctx,w,h,t,images);
 const n=run.initial.length,base=112*raidVisualScale(w)*ALLIED_COMBAT_SIZE;
 const positions=fleetFormation(w,h,run.initial.map(x=>base*(.68+Math.min(21,vessel(s,x.id).tier)*.019)),'lower');
 const living=moment.ships.map((x,i)=>({x,i})).filter(({x})=>x.hp>0&&x.crew>0),targetIndex=living.length?living[beat%living.length].i:Math.min(n-1,beat%n),target=positions[targetIndex];
 const sprite=bossSprite(run.bossId),body=sprite?images(sprite):null,enemyHull=bossHull(run.bossId);
 const aspect=body?body.height/body.width:1,bossSize=enemyHull?Math.min(w*.31,h*.33):Math.min(w*(modern?.70:.60),h*.65/aspect),bossHeight=bossSize*aspect;
 const bossBase={x:w*.54,y:Math.max(h*.30,enemyHull?bossSize*1.13+28:bossHeight*.5+24),size:bossSize},lunge=creature&&firing&&!reduced?pulse((phase-.65)/2.1):0;
 const bossPos={...bossBase,x:Math.max(bossSize*.5+12,Math.min(w-bossSize*.5-12,bossBase.x+(target.x-bossBase.x)*lunge*.52)),y:Math.max(bossHeight*.5+24,Math.min(h-bossHeight*.42-14,bossBase.y+(target.y-bossBase.y)*lunge*.45))};
 function drawBoss(){
  const size=bossPos.size,y=bossPos.y+Math.sin(t*1.4)*2;
  if(!reduced){drawSternWater(ctx,bossPos.x,y,size*.78,t);if(creature&&lunge>.1)effect(1,bossPos.x,y,size*1.2,size*.4,lunge*.8);}
  if(enemyHull)drawShipModel(ctx,enemyHull,bossPos.x,y,size,Math.PI/2+Math.sin(t*.18)*.035,t);
  if(body){
   ctx.save();ctx.translate(bossPos.x,y);ctx.rotate(creature?(attack==='ram'?-lunge*.16:Math.sin(t*2.5)*.025+lunge*.06):Math.sin(t*.8)*.012);
   const width=size*(1+lunge*(attack==='tentacles'?.06:.01)),height=size*(body.height/body.width),top=-height*.58;
   if(creature&&!reduced){
    const strips=48,sw=body.width/strips,dw=width/strips,amplitude=size*(attack==='serpent'?.065:attack==='tentacles'?.038:.012)*(1+lunge);
    for(let j=0;j<strips;j++){const u=j/(strips-1),bend=Math.sin(u*Math.PI*3-t*(attack==='ram'?2:3.2))*Math.sin(u*Math.PI)*amplitude,stretch=1+Math.sin(u*TAU+t*2)*.024;
     ctx.drawImage(body.source,j*sw,0,Math.min(sw+1,body.width-j*sw),body.height,-width/2+j*dw,top+bend,dw+1,height*stretch);
    }
   }else ctx.drawImage(body.source,-width/2,top,width,height);
   ctx.restore();
  }
  if(creature&&firing&&!reduced){
   splash(target.x+target.size*.22,target.y+8,target.size*(attack==='ram'?2:1.65),phase-1.25,true);
   if(attack==='ram')effect(4,bossPos.x+size*.28,y-10,size*.55,size*.8,pulse((phase-.8)/2));
  }
 }
 function drawPlayer(i:number){
  const x=moment.ships[i],p=positions[i],hull=vessel(s,x.id);
  const death=run.frames.find(f=>f.ships.some(y=>y.id===x.id&&(y.hp<=0||y.crew<=0)))?.at;
  const sunk=death!==undefined&&now>=death,sink=sunk?clamp((now-death!)/3500):0;
  if(!sunk&&!reduced){const angle=quarterBearing(0);combatEffect(ctx,images,0,p.x-Math.cos(angle)*p.size*.28,p.y-Math.sin(angle)*p.size*.28,p.size*1.12,p.size*.27,.22,angle);}
  if(sunk){splash(p.x,p.y,p.size,(now-death!)/1000,true);effect(1,p.x,p.y,p.size*1.25,p.size*.32,.45*(1-sink*.7));}
  if(sink<1){
   ctx.save();
   // A live quarter-view bow projects below its waterline anchor. Only clip
   // during sinking, using the full ship silhouette rather than the old y+3% cut.
   if(sunk){ctx.beginPath();ctx.rect(p.x-p.size*1.2,p.y-p.size*1.7,p.size*2.4,p.size*2.1);ctx.clip();}
   ctx.globalAlpha=1-sink*.8;
   drawShipModel(ctx,hull,p.x,p.y+sink*p.size*.6,p.size,0,t+i*.6);ctx.restore();
  }
  if(!sunk&&x.hp<x.maxHP*.5){effect(2,p.x-p.size*.05,p.y-p.size*.38,p.size*.5,p.size*.8,.15+(1-x.hp/x.maxHP)*.25);}
  ctx.save();ctx.font=`600 ${Math.max(10,Math.min(13,w*.018))}px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif`;ctx.textAlign='center';ctx.fillStyle=sunk?'#a2b6bd':'#e5ece6';ctx.fillText(`${i+1}${sunk?' · '+translate('침몰'):''}`,p.x,p.y+18);ctx.restore();
 }
 // Painter's ordering keeps ships and lunging creatures on one water plane.
 [...positions.map((p,i)=>({y:p.y,draw:()=>drawPlayer(i)})),{y:bossPos.y,draw:drawBoss}].sort((a,b)=>a.y-b.y).forEach(x=>x.draw());
 if(firing&&!reduced){
  positions.forEach((p,i)=>{const x=moment.ships[i];if(x.hp<=0||x.crew<=0)return;
   for(let gun=0;gun<3;gun++)shot(p,bossPos,phase-gun*.14-(i%3)*.12,gun,false,(beat+gun+i)%4===0);
  });
  if(!creature){
   const guns=modern?8:5;
   for(let gun=0;gun<guns;gun++){
    const i=living.length?living[(beat+Math.floor(gun/2))%living.length].i:targetIndex;
    shot({...bossPos,size:bossPos.size*.6},positions[i],phase-1.08-gun*(modern?.095:.15),gun%3,modern,(beat+gun)%5===0);
   }
  }
 }
 const shade=ctx.createLinearGradient(0,0,0,h);shade.addColorStop(0,'rgba(3,14,23,.45)');shade.addColorStop(.3,'rgba(3,14,23,0)');shade.addColorStop(.82,'rgba(3,14,23,0)');shade.addColorStop(1,'rgba(3,14,23,.3)');ctx.fillStyle=shade;ctx.fillRect(0,0,w,h);
}
