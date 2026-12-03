import type {Game} from '../../lib/game.ts';
import {vessel} from '../../lib/fleets.ts';
import {hullById,type Hull} from '../../lib/ships.ts';
import {ports} from '../../lib/world.ts';
import {isRealtimeBattle} from '../../lib/naval-combat.ts';
import {quarterProject,quarterBearing} from '../../lib/quarter-view.ts';
import {siegeScenery} from '../../lib/siege-scenery.ts';
import {ALLIED_COMBAT_SIZE,combatScale,fleetFormation} from '../../lib/combat-layout.ts';
import {drawShipModel} from './ship-model.ts';
import type {SceneImages} from './scene-canvas.ts';
export const combatAssets=['/images/sea-effects.webp'];
export const siegeAssets=(port:number)=>[...combatAssets,siegeScenery(port)];
const TAU=Math.PI*2;
type Boat={x:number;y:number;size:number;yaw:number;hull:Hull;side:number;index:number};
type Point={x:number;y:number;size:number};
export {combatScale} from '../../lib/combat-layout.ts';
export function combatProject(w:number,h:number,x:number,y:number,z=0){const p=quarterProject(x,y,z),scale=combatScale(w,h);return {x:w*.5+p[0]*scale,y:h*.60+p[1]*scale};}
export function drawCombatWater(ctx:CanvasRenderingContext2D,w:number,h:number,t:number,images:SceneImages){
 const g=ctx.createLinearGradient(0,0,w*.4,h);g.addColorStop(0,'#123f54');g.addColorStop(.55,'#246c7a');g.addColorStop(1,'#103d54');ctx.fillStyle=g;ctx.fillRect(0,0,w,h);
 const fx=images('/images/sea-effects.webp');if(fx){ctx.save();ctx.globalAlpha=.17;const tile=230;for(let y=-tile;y<h+tile;y+=tile)for(let x=-tile;x<w+tile;x+=tile)ctx.drawImage(fx.source,fx.width*.75,fx.height*.5,fx.width*.25,fx.height*.5,x,y,tile,tile);ctx.restore();}
 // Crests stay on the water plane; only their light shimmers.
 ctx.lineWidth=.8;for(let row=-5;row<=6;row++)for(let col=-6;col<=6;col++){const a=combatProject(w,h,col*84,row*72),b=combatProject(w,h,col*84+28,row*72+4);ctx.strokeStyle=`rgba(178,226,217,${.035+(Math.sin(t*.9+row*2+col)+1)*.025})`;ctx.beginPath();ctx.moveTo(a.x,a.y);ctx.lineTo(b.x,b.y);ctx.stroke();}
}
export function combatEffect(ctx:CanvasRenderingContext2D,images:SceneImages,cell:number,x:number,y:number,w:number,h:number,opacity:number,angle=0){
 const fx=images('/images/sea-effects.webp');if(!fx||opacity<=0)return;ctx.save();ctx.translate(x,y);ctx.rotate(angle);ctx.globalAlpha=Math.min(1,opacity);ctx.drawImage(fx.source,cell%4*fx.width/4,Math.floor(cell/4)*fx.height/2,fx.width/4,fx.height/2,-w/2,-h/2,w,h);ctx.restore();
}
export function drawVolley(ctx:CanvasRenderingContext2D,images:SceneImages,from:Point,to:Point,age:number,gun:number,miss=false){
 if(age<0||age>2.8)return;const sx=from.x+(gun-1)*from.size*.1,sy=from.y-from.size*.1,tx=to.x+(gun-1)*to.size*.13+(miss?to.size*.4:0),ty=to.y-(miss?-8:to.size*.12),angle=Math.atan2(ty-sy,tx-sx),flight=.8;
 combatEffect(ctx,images,3,sx,sy,26,15,1-age/.16,angle);combatEffect(ctx,images,2,sx-age*15,sy-age*15,25+age*30,20+age*26,(1-age/2.8)*.66);
 if(age<flight){const p=age/flight;ctx.fillStyle='#14212a';ctx.beginPath();ctx.arc(sx+(tx-sx)*p,sy+(ty-sy)*p-Math.sin(p*Math.PI)*18,2.1,0,TAU);ctx.fill();}
 else{const a=(age-flight)/1.5;if(a>1)return;combatEffect(ctx,images,miss?4:5,tx,ty-6,miss?52:40,miss?60:34,1-a);ctx.strokeStyle=`rgba(208,242,230,${(1-a)*.65})`;ctx.lineWidth=1.2;ctx.beginPath();ctx.ellipse(tx,ty+9,6+a*26,2+a*9,0,0,TAU);ctx.stroke();}
}
function drawBoat(ctx:CanvasRenderingContext2D,b:Boat,t:number,images:SceneImages){
 const angle=quarterBearing(b.yaw);combatEffect(ctx,images,0,b.x-Math.cos(angle)*b.size*.28,b.y-Math.sin(angle)*b.size*.28,b.size*1.12,b.size*.27,.22,angle);
 drawShipModel(ctx,b.hull,b.x,b.y,b.size,b.yaw,t+b.index*.45);
}
export function drawQuarterBattle(ctx:CanvasRenderingContext2D,w:number,h:number,s:Game,now:number,images:SceneImages,reduced=false){
 const b=s.battle;if(!isRealtimeBattle(b))return;const elapsed=Math.max(0,(now-b.startedAt)/1000),t=reduced?0:elapsed,approach=Math.max(0,1-elapsed/3),scale=combatScale(w,h);
 drawCombatWater(ctx,w,h,t,images);
 const teams=[b.playerShips.map(id=>vessel(s,id)),b.enemyShips.map(id=>hullById(id)!)];
 const positions=teams.map((ships,side)=>{const anchors=fleetFormation(w,h,ships.map(hull=>(69+hull.tier*2)*scale*ALLIED_COMBAT_SIZE),side?'upper':'lower');return ships.map((hull,i)=>({...anchors[i],x:anchors[i].x+Math.sin(t*.12)*3,y:anchors[i].y+approach*(side?-8:8),hull,side,index:i,yaw:side?Math.PI:0}));});
 [...positions.flat()].sort((a,b)=>a.y-b.y).forEach(p=>drawBoat(ctx,p,t,images));
 if(reduced||elapsed<3||elapsed>24)return;const beat=Math.floor((elapsed-3)/3),phase=(elapsed-3)%3;
 for(let side=0;side<2;side++)positions[side].forEach((p,i)=>{const to=positions[1-side][(i+beat)%positions[1-side].length];if(to)for(let gun=0;gun<3;gun++)drawVolley(ctx,images,p,to,phase-gun*.14-(i%3)*.12-side*.33,gun,(i+gun+beat)%4===0);});
}
export function drawQuarterSiege(ctx:CanvasRenderingContext2D,w:number,h:number,s:Game,now:number,images:SceneImages,reduced=false,translate:(text:string)=>string=value=>value){
 const siege=s.siege;if(!siege)return;const elapsed=Math.max(0,(now-siege.startedAt)/1000),t=reduced?0:elapsed,scale=combatScale(w,h),port=ports[siege.port];
 drawCombatWater(ctx,w,h,t,images);
 const town={x:w*.5,y:h*.28},coast=images(siegeScenery(siege.port)),coastWidth=Math.max(w,h*.72*1.5),coastHeight=coastWidth*853/1280,coastX=(w-coastWidth)/2,coastY=h*.44-coastHeight*.68;
 // A full mainland city with its own irregular alpha coastline. The top crops
 // beyond the scene; no rectangular terrain plate or floating map icon.
 if(coast)ctx.drawImage(coast.source,coastX,coastY,coastWidth,coastHeight);
 const batteries=[.22,.5,.8].map((u,i)=>({x:Math.max(24,Math.min(w-24,coastX+coastWidth*u)),y:coastY+coastHeight*[.45,.53,.61][i],size:80*scale}));
 const hulls=siege.ships.map(id=>vessel(s,id)),anchors=fleetFormation(w,h,hulls.map(hull=>(70+hull.tier*2)*scale*ALLIED_COMBAT_SIZE),'lower');
 const boats=hulls.map((hull,i)=>({...anchors[i],hull,index:i,side:0,yaw:0}));
 boats.sort((a,b)=>a.y-b.y).forEach(b=>drawBoat(ctx,b,t,images));
 if(elapsed>3&&!reduced){const phase=(elapsed-3)%3,beat=Math.floor((elapsed-3)/3);boats.forEach((b,i)=>{for(let gun=0;gun<3;gun++)drawVolley(ctx,images,b,batteries[(i+beat)%3],phase-gun*.12-(i%3)*.1,gun,(gun+i+beat)%5===0);});batteries.forEach((b,i)=>{if(boats.length)drawVolley(ctx,images,b,boats[(beat+i)%boats.length],phase-.8-i*.14,1,beat%3===0);});}
 ctx.font='600 14px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';ctx.textAlign='center';ctx.lineWidth=3;ctx.strokeStyle='#142d2a';ctx.fillStyle='#fff0c3';ctx.strokeText(translate(port.name),town.x,26);ctx.fillText(translate(port.name),town.x,26);ctx.textAlign='start';
}
