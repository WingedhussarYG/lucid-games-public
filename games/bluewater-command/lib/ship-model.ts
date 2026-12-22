import type {Ship} from './naval';
import {modernVisual} from './modern-designs';
// Normalized game models. Representative layouts, not scale engineering plans.
export type Turret={x:number;y:number;barrels:number;size:number;facing:number};
export function shipModel(s:Ship){
 const design=modernVisual(s);if(design)return {length:design.length,beam:design.beam,turrets:design.guns,hash:[...s.designId!].reduce((n,c)=>n+c.charCodeAt(0),0)};
 const hash=[...s.english].reduce((a,c)=>a+c.charCodeAt(0),0),large=s.classId==='BB';
 const length=({BB:91,CA:74,DD:59,CV:99,SS:56,FF:65}[s.classId]+s.tier*1.35)*(1+(hash%5-2)*.012);
 let beam={BB:18,CA:14,DD:12,CV:26,SS:10,FF:13}[s.classId];
 if(s.english==='Iowa')beam=15;if(s.english==='Yamato')beam=21;
 const bank=(x:number,y=0,barrels=large?2:1,size=large?5.5:3.2):Turret=>({x,y,barrels,size,facing:x<0?Math.PI:0});
 let turrets:Turret[]=[];
 if(large){
 const n=s.english;
 if(n==='Dreadnought')turrets=[bank(32),bank(5,-6.6),bank(5,6.6),bank(-21),bank(-37)];
 else if(n==='Nassau'||n==='Kawachi')turrets=[bank(34),bank(-33),bank(12,-6.4),bank(12,6.4),bank(-13,-6.4),bank(-13,6.4)];
 else if(n==='Nelson')turrets=[bank(35,0,3),bank(20,0,3),bank(5,0,3)];
 else if(n==='Richelieu')turrets=[bank(33,0,4,6.5),bank(15,0,4,6.5)];
 else if(['Iowa','Yamato','Vittorio Veneto'].includes(n))turrets=[bank(31,0,3),bank(15,0,3),bank(-33,0,3)];
 else if(['Gangut','Dante Alighieri'].includes(n))turrets=[bank(34,0,3),bank(10,0,3),bank(-12,0,3),bank(-35,0,3)];
 else if(['Wyoming','Fusō'].includes(n))turrets=[bank(34),bank(20),bank(2),bank(-12),bank(-28),bank(-41)];
 else if(n==='Tennessee')turrets=[bank(34,0,3),bank(18,0,3),bank(-23,0,3),bank(-38,0,3)];
 else if(n==='King George V')turrets=[bank(34,0,4,6.3),bank(17,0,2),bank(-34,0,4,6.3)];
 else if(n==='Repulse')turrets=[bank(34),bank(19),bank(-36)];
 else if(n==='Lion')turrets=[bank(34),bank(20),bank(-4),bank(-36)];
 else if(n==='Seydlitz')turrets=[bank(34),bank(8,-6),bank(-4,6),bank(-24),bank(-38)];
 else if(['Bismarck','Queen Elizabeth','Nagato'].includes(n))turrets=[bank(34),bank(18),bank(-23),bank(-38)];
 else turrets=[bank(34),bank(19),bank(-9),bank(-25),bank(-40)];
 }else if(s.classId==='CA')turrets=s.english==='Takao'?[bank(37,0,2,3.9),bank(26,0,2,3.9),bank(15,0,2,3.9),bank(-30,0,2,3.9),bank(-41,0,2,3.9)]:s.english==='Admiral Scheer'?[bank(32,0,3,5),bank(-32,0,3,5)]:s.english==='Cleveland'?[bank(35,0,3,3.8),bank(21,0,3,3.8),bank(-27,0,3,3.8),bank(-40,0,3,3.8)]:s.era==='modern'?[bank(33,0,2,4),bank(-30,0,2,4)]:[bank(34,0,s.tier>12?3:2,4.2),bank(18,0,2,4),bank(-28,0,2,4),...(s.tier>15?[bank(-40,0,2,4)]:[])];
 else if(['DD','FF'].includes(s.classId))turrets=s.english==='Z1'?[bank(36),bank(22),bank(-10),bank(-27),bank(-40)]:s.era==='modern'?[bank(35,0,1,4)]:[bank(34),bank(17),bank(-22),bank(-37)];
 return {length,beam,turrets,hash};
}
function pathHull(c:CanvasRenderingContext2D,b:number,sub=false){
 c.beginPath();c.moveTo(50,0);c.bezierCurveTo(42,-b*.24,34,-b*.5,20,-b*.5);c.lineTo(-35,-b*.5);c.quadraticCurveTo(-51,-b*.45,-50,0);c.quadraticCurveTo(-51,b*.45,-35,b*.5);c.lineTo(20,b*.5);c.bezierCurveTo(34,b*.5,42,b*.24,50,0);c.closePath();
 if(sub){c.beginPath();c.ellipse(0,0,50,b*.5,0,0,Math.PI*2);}
}
function box(c:CanvasRenderingContext2D,x:number,y:number,w:number,h:number,fill:string,edge='#c5d0ce66'){
 c.fillStyle='#0008';c.fillRect(x-1,y+1.2,w,h);c.fillStyle=fill;c.fillRect(x,y,w,h);c.strokeStyle=edge;c.lineWidth=.45;c.strokeRect(x,y,w,h);
}
function turret(c:CanvasRenderingContext2D,t:Turret,aim:number|undefined){
 c.save();c.translate(t.x,t.y);let a=t.facing;
 if(aim!==undefined){const d=Math.atan2(Math.sin(aim-a),Math.cos(aim-a));a+=Math.max(-2.1,Math.min(2.1,d));}
 c.rotate(a);c.fillStyle='#293b43';c.beginPath();c.arc(0,0,t.size*.85,0,Math.PI*2);c.fill();
 c.beginPath();c.moveTo(t.size*.65,-t.size*.52);c.lineTo(-t.size*.6,-t.size*.62);c.lineTo(-t.size*.95,-t.size*.34);c.lineTo(-t.size*.95,t.size*.34);c.lineTo(-t.size*.6,t.size*.62);c.lineTo(t.size*.65,t.size*.52);c.closePath();
 c.fillStyle='#a9b7b5';c.fill();c.strokeStyle='#d6ded1';c.lineWidth=.35;c.stroke();
 for(let j=0;j<t.barrels;j++){const y=(j-(t.barrels-1)/2)*1.4;c.fillStyle='#d1d8cd';c.fillRect(t.size*.35,y-.4,t.size*1.7,.8);c.fillStyle='#48595e';c.fillRect(t.size*1.8,y-.5,t.size*.27,1);}
 c.strokeStyle='#607678';c.beginPath();c.moveTo(-t.size*.5,-t.size*.4);c.lineTo(-t.size*.5,t.size*.4);c.stroke();c.restore();
}
function tinyPlane(c:CanvasRenderingContext2D,x:number,y:number,jet=false){c.save();c.translate(x,y);c.fillStyle='#c6cebf';c.beginPath();c.moveTo(3.4,0);c.lineTo(-1,-.7);c.lineTo(-3,-3.4);c.lineTo(-4,-3.4);c.lineTo(-2.8,-.5);c.lineTo(-4.8,-.4);c.lineTo(-5.6,-1.5);c.lineTo(-6,-1.5);c.lineTo(-5.3,0);c.lineTo(-6,1.5);c.lineTo(-5.6,1.5);c.lineTo(-4.8,.4);c.lineTo(-2.8,.5);c.lineTo(-4,3.4);c.lineTo(-3,3.4);c.lineTo(-1,.7);c.closePath();c.fill();if(!jet){c.strokeStyle='#91aab2';c.lineWidth=.7;c.beginPath();c.moveTo(3,-1.4);c.lineTo(3,1.4);c.stroke();}c.restore();}
export function drawHull(c:CanvasRenderingContext2D,s:Ship,options:{aim?:number;time?:number;dead?:boolean}={}){
 const m=shipModel(s),b=m.beam,modern=s.era==='modern',ss=s.classId==='SS';c.save();c.scale(m.length/100,m.length/100);
 c.shadowColor='#020a10aa';c.shadowBlur=4;c.shadowOffsetY=3;pathHull(c,b,ss);c.fillStyle=ss?'#253c43':'#5e737b';c.fill();c.shadowBlur=0;c.shadowOffsetY=0;
 c.strokeStyle=options.dead?'#25343b':'#bacac7';c.lineWidth=.8;c.stroke();c.save();c.clip();
 if(ss){
 const g=c.createLinearGradient(0,-b/2,0,b/2);g.addColorStop(0,'#1b2c32');g.addColorStop(.45,'#667c7d');g.addColorStop(1,'#122832');c.fillStyle=g;c.fillRect(-51,-b,102,b*2);
 c.strokeStyle='#aebfb24d';c.lineWidth=.5;for(let i=-37;i<40;i+=9){c.beginPath();c.moveTo(i,-b/2);c.lineTo(i,b/2);c.stroke();}
 box(c,3,-2,12,4,'#728482');box(c,7,-1,3,2,'#203139');c.fillStyle='#111f26';c.fillRect(9,-.3,10,.6);
 if(modern){c.fillStyle='#142830';for(let x=-25;x<-2;x+=4)for(const y of [-1.8,1.8]){c.beginPath();c.arc(x,y,1,0,7);c.fill();}}
 }else{
 c.fillStyle=modern?'#8a9894':s.nation==='JP'?'#8f8166':'#aa9f82';c.fillRect(-48,-b*.43,91,b*.86);
 c.strokeStyle=modern?'#d0d9cf30':'#564e422f';c.lineWidth=.3;for(let y=-b/2;y<b/2;y+=1.2){c.beginPath();c.moveTo(-47,y);c.lineTo(43,y);c.stroke();}
 c.strokeStyle='#293b4580';c.lineWidth=.8;for(const y of [-b*.29,b*.29]){c.beginPath();c.moveTo(44,0);c.lineTo(35,y);c.stroke();}
 if(s.classId==='CV'){
 box(c,-47,-b*.45,91,b*.88,modern?'#556b72':'#776f5c');
 c.strokeStyle='#e2d9af';c.lineWidth=.6;c.strokeRect(-43,-b*.33,83,b*.55);
 c.setLineDash([3,2]);c.beginPath();c.moveTo(-43,0);c.lineTo(38,0);c.stroke();c.setLineDash([]);
 if(modern){c.strokeStyle='#d5daca';c.lineWidth=.8;c.beginPath();c.moveTo(-42,7);c.lineTo(20,-5);c.moveTo(-42,2);c.lineTo(19,-10);c.stroke();}
 c.strokeStyle='#dee0c35c';for(let x=-38;x<-16;x+=5){c.beginPath();c.moveTo(x,-6);c.lineTo(x,5);c.stroke();}
 for(const x of [-22,18])box(c,x,-b*.43,9,6,'#657476');
 const islandX=s.nation==='JP'&&s.tier===13?-4:0;box(c,islandX-5,-b*.48,23,5,'#9faeab');box(c,islandX+6,-b*.49,7,4,'#c4ccc1');box(c,islandX,-b*.45,4,3,'#243d46');
 for(let k=0;k<Math.min(6,3+Math.floor(s.tier/5));k++)tinyPlane(c,-34+k*11,b*.32,modern);
 c.strokeStyle='#293f46';c.lineWidth=.8;c.beginPath();c.moveTo(10,-b*.48);c.lineTo(10,-b*.75);c.moveTo(5,-b*.65);c.lineTo(15,-b*.65);c.stroke();
 }else{
 const forwardOnly=s.english==='Nelson'||s.english==='Richelieu',bridge=forwardOnly?-9:10;
 box(c,forwardOnly?-29:-19,-b*.27,forwardOnly?28:38,b*.54,'#677e82');
 if(modern){
 for(const x of [23,-26]){box(c,x-5,-b*.32,9,b*.64,'#3b515c');for(let k=0;k<3;k++)for(let j=0;j<4;j++){c.fillStyle='#adbbb6';c.fillRect(x-4+k*2.4,-b*.28+j*b*.14,1.5,b*.09);}}
 box(c,bridge-5,-b*.27,12,b*.54,'#b0bdb8');box(c,bridge-2,-b*.19,7,b*.38,'#738e91');
 c.fillStyle='#315160';for(let k=0;k<4;k++)c.fillRect(bridge+5,-b*.23+k*b*.13,.7,1.1);
 const radar=(options.time||0)*.5;c.save();c.translate(bridge-4,0);c.rotate(radar);box(c,-1,-5,2,10,'#bfd0cb');c.restore();
 box(c,-38,-b*.35,12,b*.7,'#6a8585');c.strokeStyle='#bbcbbb';c.lineWidth=.6;c.beginPath();c.arc(-32,0,4,0,7);c.stroke();c.fillStyle='#dae1ce';c.font='4px Lucid Noto Sans, Lucid Noto Sans SC, sans-serif';c.textAlign='center';c.fillText('H',-32,1.5);
 }else{
 box(c,bridge-4,-b*.25,9,b*.5,'#9caeaa');box(c,bridge-1,-b*.18,6,b*.36,'#c1c9bc');
 const funnels=s.classId==='BB'?(s.tier<8?2:1):2+m.hash%2;
 for(let i=0;i<funnels;i++){const x=forwardOnly?-20-i*6:3-i*7;box(c,x-2,-b*.15,4,b*.3,'#6e7974');c.fillStyle='#182e35';c.fillRect(x-1.3,-b*.11,2.6,b*.22);}
 const mastX=bridge-5;c.strokeStyle='#cad5c8';c.lineWidth=.8;c.beginPath();c.moveTo(mastX-4,-b*.28);c.lineTo(mastX+1,0);c.lineTo(mastX-4,b*.28);c.moveTo(mastX-5,0);c.lineTo(mastX+7,0);c.stroke();
 if(s.nation==='JP'&&s.classId==='BB'){for(let k=0;k<3;k++)box(c,bridge-k*1.7,-b*(.25-k*.04),3,b*(.5-k*.08),'#b2bdae');}
 // Boats, secondary mounts and light AA along the superstructure.
 for(const side of [-1,1]){c.fillStyle='#d5c5a1';c.beginPath();c.ellipse(-10,side*b*.32,4,1.2,0,0,7);c.fill();
 for(let x=-22;x<14;x+=9)turret(c,{x,y:side*b*.41,barrels:s.classId==='BB'?2:1,size:1.6,facing:side*Math.PI/2},options.aim);}
 }
 for(const t of m.turrets)turret(c,t,options.aim);
 }
 }
 c.restore();
 if(ss){c.fillStyle='#708988';c.fillRect(26,-b*.8,3,b*1.6);c.fillRect(-39,-b*.85,2,b*1.7);}
 if(options.dead){pathHull(c,b,ss);c.fillStyle='#07121bb0';c.fill();}
 c.restore();
}
