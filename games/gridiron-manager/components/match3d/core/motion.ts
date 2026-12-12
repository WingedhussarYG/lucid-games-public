// Procedural poses for the low-poly figures: every motion is a small function of time that fills a pose.
// Nothing here knows about a sport; a sport's director picks and blends these.
export const P={y:0,lean:1,roll:2,spine:3,hipL:4,hipR:5,kneeL:6,kneeR:7,sideL:8,sideR:9,shL:10,shR:11,armL:12,armR:13,elL:14,elR:15,twist:16,SIZE:17} as const;
export type Pose=Float32Array;
export const newPose=():Pose=>new Float32Array(P.SIZE);
const clamp=(v:number,a=0,b=1)=>v<a?a:v>b?b:v;
export const smooth=(u:number)=>{const t=clamp(u);return t*t*(3-2*t);};
/** 0 → 1 → 0 with the given rise and fall shares of the motion. */
export const envelope=(u:number,rise:number,fall:number)=>smooth(u/rise)*(1-smooth((u-(1-fall))/fall));
export function blend(out:Pose,a:Pose,b:Pose,w:number){for(let i=0;i<P.SIZE;i++)out[i]=a[i]+(b[i]-a[i])*w;return out;}

/** Standing, walking and running in one: `amount` 0 (still) … 1 (sprint), `phase` advances with the stride. */
export function locomotion(o:Pose,phase:number,amount:number,time:number){
 const a=clamp(amount),s=Math.sin(phase),swing=a<.02?0:.22+.78*a;
 o.fill(0);
 o[P.hipL]=s*swing;o[P.hipR]=-s*swing;
 o[P.kneeL]=(.5-.5*Math.cos(phase-1.1))*(.35+1.15*a)*(a<.02?0:1);
 o[P.kneeR]=(.5-.5*Math.cos(phase-1.1+Math.PI))*(.35+1.15*a)*(a<.02?0:1);
 o[P.shL]=-s*swing*.9;o[P.shR]=s*swing*.9;
 o[P.elL]=o[P.elR]=.25+1.15*a;
 o[P.armL]=o[P.armR]=.1;
 o[P.lean]=.04+.2*a;
 o[P.y]=Math.abs(s)*.05*a-.02*a+(a<.02?Math.sin(time*1.6)*.006:0);
 return o;
}
/** Goalkeeper waiting for a shot: knees bent, arms out. */
export function ready(o:Pose,time:number){
 o.fill(0);o[P.y]=-.09+Math.sin(time*3)*.01;o[P.hipL]=o[P.hipR]=.45;o[P.kneeL]=o[P.kneeR]=.8;o[P.lean]=.18;o[P.sideL]=o[P.sideR]=.22;o[P.armL]=o[P.armR]=.75;o[P.elL]=o[P.elR]=.5;return o;
}
/** Right-footed kick; the ball leaves at about u = 0.5. */
export function kick(o:Pose,u:number){
 o.fill(0);
 const back=smooth(u/.4)*(1-smooth((u-.4)/.16)),through=smooth((u-.4)/.16)*(1-smooth((u-.62)/.38));
 o[P.hipR]=-.95*back+1.25*through;o[P.kneeR]=1.35*back+.15*through;
 o[P.hipL]=.12;o[P.kneeL]=.18;
 o[P.lean]=.1*back-.12*through;o[P.twist]=.35*back-.3*through;
 o[P.armL]=.7*(back+through);o[P.shL]=.5*back-.3*through;o[P.armR]=.35;o[P.shR]=-.5*back+.4*through;o[P.elL]=o[P.elR]=.4;
 return o;
}
/** Sliding challenge: down, slide with one leg out, up again. */
export function slide(o:Pose,u:number){
 const d=envelope(u,.22,.3);o.fill(0);
 o[P.y]=-.66*d;o[P.lean]=-1.02*d;o[P.hipR]=.52*d;o[P.hipL]=.15*d;o[P.kneeL]=1.25*d;o[P.armL]=o[P.armR]=.8*d;o[P.shL]=o[P.shR]=-.5*d;o[P.spine]=.35*d;
 return o;
}
/** Knocked over: forwards on to the ground, then back up. */
export function fall(o:Pose,u:number){
 const d=envelope(u,.25,.3);o.fill(0);
 o[P.y]=-.72*d;o[P.lean]=1.38*d;o[P.shL]=o[P.shR]=1.9*d;o[P.elL]=o[P.elR]=.7*d;o[P.kneeL]=.5*d;o[P.kneeR]=.25*d;o[P.roll]=.2*d;
 return o;
}
/** Goalkeeper dive to one side (`dir` ±1), staying down until the motion ends. */
export function dive(o:Pose,u:number,dir:number){
 const d=smooth(u/.3)*(1-smooth((u-.86)/.14));o.fill(0);
 o[P.roll]=dir*1.28*d;o[P.y]=.42*Math.sin(Math.PI*clamp(u/.5))-.6*smooth((u-.35)/.2)*(1-smooth((u-.86)/.14));
 o[P.armL]=o[P.armR]=2.75*d;o[P.hipL]=.1*d;o[P.kneeR]=.5*d;
 return o;
}
/** Arms up, jumping on the spot. */
export function cheer(o:Pose,time:number,offset=0){
 const j=Math.abs(Math.sin(time*6.5+offset));o.fill(0);
 o[P.y]=j*.2;o[P.armL]=o[P.armR]=2.65;o[P.elL]=o[P.elR]=.25+.2*j;o[P.kneeL]=o[P.kneeR]=.35*(1-j);o[P.hipL]=o[P.hipR]=.15*(1-j);
 return o;
}
/** On the knees, leaning back, arms wide. */
export function kneeSlide(o:Pose,u:number){
 const d=smooth(u/.25);o.fill(0);
 o[P.y]=-.44*d;o[P.kneeL]=o[P.kneeR]=1.95*d;o[P.hipL]=o[P.hipR]=.3*d;o[P.lean]=-.4*d;o[P.armL]=o[P.armR]=1.75*d;o[P.elL]=o[P.elR]=.15;
 return o;
}
/** Hands on the head after a miss. */
export function despair(o:Pose,u:number){
 const d=envelope(u,.25,.25);o.fill(0);
 o[P.armL]=o[P.armR]=2.3*d;o[P.elL]=o[P.elR]=2.2*d;o[P.lean]=.12*d;o[P.spine]=.1*d;
 return o;
}
/** One arm straight up (an official showing a card, a player asking for the ball). */
export function armUp(o:Pose,u:number){
 const d=envelope(u,.2,.2);o.fill(0);o[P.shR]=3.0*d;o[P.elR]=.05;o[P.armL]=.1;
 return o;
}
