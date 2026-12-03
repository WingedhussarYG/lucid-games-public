import {hullDesignId,type Hull} from '../../lib/ships.ts';
import {drawShipMesh} from './ship-mesh.ts';
export {drawShipMesh} from './ship-mesh.ts';
const headings=144,tileSize=320,modelSize=128;
const sprites=new Map<string,HTMLCanvasElement>();
export const SHIP_TILE_LIMIT=32;
// Cache bounded direction frames. A steady fleet is one bitmap draw per ship,
// with no mesh transforms, lighting or face sorting in the normal frame loop.
export function drawShipModel(ctx:CanvasRenderingContext2D,hull:Hull,x:number,y:number,size:number,yaw:number,time:number){
 const direction=((Math.round(yaw/(Math.PI*2)*headings)%headings)+headings)%headings,key=`${hullDesignId(hull.id)}:${hull.tier}:${direction}`;
 let sprite=sprites.get(key);
 if(!sprite){sprite=document.createElement('canvas');sprite.width=sprite.height=tileSize;drawShipMesh(sprite.getContext('2d')!,hull,160,230,modelSize,direction/headings*Math.PI*2,0);sprites.set(key,sprite);if(sprites.size>SHIP_TILE_LIMIT){const first=sprites.keys().next().value!;const old=sprites.get(first)!;sprites.delete(first);old.width=old.height=1;}}
 else{sprites.delete(key);sprites.set(key,sprite);}
 const scale=size/modelSize,bob=Math.sin(time*1.4)*.6;
 ctx.drawImage(sprite,x-160*scale,y-230*scale+bob,tileSize*scale,tileSize*scale);
}
