// Orthographic quarter view: world coordinates remain unchanged for simulation/replays.
export const ISO_X=Math.sqrt(3)/2,ISO_Y=.5,ISO_Z=Math.sqrt(3)/2;
export type Camera={x:number;y:number;scale:number};
export type Point={x:number;y:number};
export function project(p:Point,z=0):Point{return {x:(p.x-p.y)*ISO_X,y:(p.x+p.y)*ISO_Y-z*ISO_Z};}
export function worldToScreen(p:Point,c:Camera,z=0):Point{const q=project(p,z);return {x:(q.x-c.x)*c.scale,y:(q.y-c.y)*c.scale};}
export function screenToWorld(p:Point,c:Camera):Point{const x=p.x/c.scale+c.x,y=p.y/c.scale+c.y;return {x:(x/ISO_X+y/ISO_Y)/2,y:(y/ISO_Y-x/ISO_X)/2};}
export function groundTransform(ctx:CanvasRenderingContext2D,c:Camera){ctx.transform(c.scale*ISO_X,c.scale*ISO_Y,-c.scale*ISO_X,c.scale*ISO_Y,-c.x*c.scale,-c.y*c.scale);}
