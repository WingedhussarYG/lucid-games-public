// Same 30-degree orthographic camera as Bluewater Command. These are display
// coordinates only: voyages, battle outcomes and server clocks never change.
export const QUARTER_X=Math.sqrt(3)/2,QUARTER_Y=.5,QUARTER_Z=Math.sqrt(3)/2;
export type QuarterPoint=[number,number];
export function quarterProject(x:number,y:number,z=0):QuarterPoint{return [(x-y)*QUARTER_X,(x+y)*QUARTER_Y-z*QUARTER_Z];}
export function quarterUnproject(x:number,y:number):QuarterPoint{return [(x/QUARTER_X+y/QUARTER_Y)/2,(y/QUARTER_Y-x/QUARTER_X)/2];}
export function quarterBearing(heading:number){const [x,y]=quarterProject(Math.cos(heading),Math.sin(heading));return Math.atan2(y,x);}
export const ANIMATION_FPS=24,ANIMATION_PIXEL_LIMIT=900_000;
export function animationResolution(width:number,height:number,dpr=1){const ratio=Math.min(1.25,Math.max(1,dpr),Math.sqrt(ANIMATION_PIXEL_LIMIT/Math.max(1,width*height)));return {width:Math.max(1,Math.floor(width*ratio)),height:Math.max(1,Math.floor(height*ratio)),ratio};}
