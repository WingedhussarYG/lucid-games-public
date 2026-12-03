// Bounded, deterministic surface foam: thin wave crests, breaking streaks and
// dissipating bubbles. No particle allocation or separate animation timer.
export function drawBowWater(ctx:CanvasRenderingContext2D,x:number,y:number,size:number,time:number){
 ctx.save();ctx.translate(x,y);ctx.lineCap='round';
 for(const side of [-1,1]){
  for(let layer=0;layer<3;layer++){
   const phase=(time*.55+layer/3)%1,fade=(1-phase)*.26;
   ctx.beginPath();ctx.moveTo(size*(.55-phase*.06),0);
   ctx.bezierCurveTo(size*.47,side*size*(.035+phase*.05),size*.12,side*size*(.13+phase*.07),-size*(.27+phase*.2),side*size*(.17+phase*.17));
   ctx.strokeStyle=`rgba(190,231,228,${fade})`;ctx.lineWidth=.6+(1-phase)*1.1;ctx.stroke();
  }
  ctx.beginPath();ctx.moveTo(size*.53,0);ctx.quadraticCurveTo(size*.43,side*size*.10,size*.18,side*size*.13);
  ctx.strokeStyle='rgba(224,247,239,.46)';ctx.lineWidth=1.15;ctx.stroke();
  for(let i=0;i<13;i++){
   const age=(time*.85+i/13)%1,spread=.5+.5*Math.sin(i*6.7),xx=size*(.52-age*.46),yy=side*size*(.014+age*(.09+spread*.045));
   const fade=Math.sin(Math.PI*age)*(1-age);
   ctx.strokeStyle=`rgba(234,251,245,${fade*.8})`;ctx.lineWidth=.55+spread*.7;
   ctx.beginPath();ctx.moveTo(xx,yy);ctx.lineTo(xx-size*(.012+age*.026),yy+side*size*.008);ctx.stroke();
  }
 }
 ctx.restore();
}
export function drawSternWater(ctx:CanvasRenderingContext2D,x:number,y:number,size:number,time:number){
 ctx.save();ctx.lineCap='round';
 for(const side of [-1,1]){
  ctx.beginPath();ctx.moveTo(x-size*.36,y+side*size*.06);ctx.bezierCurveTo(x-size*.75,y+side*size*.08,x-size*1.4,y+side*size*.19,x-size*2.1,y+side*size*.29);
  ctx.strokeStyle='rgba(170,222,215,.12)';ctx.lineWidth=2;ctx.stroke();
 }
 for(let i=0;i<30;i++){
  const age=(time*.24+i/30)%1,scatter=Math.sin(i*13.17),px=x-size*(.40+age*1.7),py=y+scatter*size*(.025+age*.16),fade=(1-age)**2;
  ctx.strokeStyle=`rgba(219,247,237,${fade*.42})`;ctx.lineWidth=.7+(1-age)*1.1;
  ctx.beginPath();ctx.moveTo(px,py);ctx.lineTo(px-size*(.035+age*.025),py+Math.sin(i+time)*1.1);ctx.stroke();
 }
 ctx.restore();
}
