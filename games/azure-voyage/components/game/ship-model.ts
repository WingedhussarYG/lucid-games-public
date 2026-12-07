import {hullDesignId,type Hull} from '../../lib/ships.ts';
import {drawShipMesh} from './ship-mesh.ts';
export {drawShipMesh} from './ship-mesh.ts';
const headings=144,tileSize=320,modelSize=128;
const sprites=new Map<string,HTMLCanvasElement>();
export const SHIP_TILE_LIMIT=32;
// Mobile browsers may discard the pixels of canvases that are not on screen:
// Chrome on Android loses 2D canvas contexts when it frees GPU memory (tab in
// the background, memory pressure) and Safari on iOS purges canvas surfaces of
// a page in the background. A cached sprite then stays blank, so the ship
// vanished in every direction already cached and reappeared only in a newly
// drawn one. Sprites live in CPU memory (willReadFrequently), are dropped when
// their context is lost or restored, and are redrawn after the page returns.
export function clearShipSprites(){for(const old of sprites.values())old.width=old.height=1;sprites.clear();}
if(typeof document!=='undefined'){
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)clearShipSprites();});
 addEventListener('pageshow',e=>{if(e.persisted)clearShipSprites();});
}
type LosableContext=CanvasRenderingContext2D&{isContextLost?:()=>boolean};
function createSprite(key:string,hull:Hull,direction:number){
 const sprite=document.createElement('canvas');sprite.width=sprite.height=tileSize;
 const drop=()=>{if(sprites.get(key)===sprite)sprites.delete(key);};
 sprite.addEventListener('contextlost',drop);sprite.addEventListener('contextrestored',drop);
 const ctx=sprite.getContext('2d',{willReadFrequently:true});if(!ctx)return null;
 drawShipMesh(ctx,hull,160,230,modelSize,direction/headings*Math.PI*2,0);return sprite;
}
// Cache bounded direction frames. A steady fleet is one bitmap draw per ship,
// with no mesh transforms, lighting or face sorting in the normal frame loop.
export function drawShipModel(ctx:CanvasRenderingContext2D,hull:Hull,x:number,y:number,size:number,yaw:number,time:number){
 const direction=((Math.round(yaw/(Math.PI*2)*headings)%headings)+headings)%headings,key=`${hullDesignId(hull.id)}:${hull.tier}:${direction}`;
 const scale=size/modelSize,bob=Math.sin(time*1.4)*.6;
 let sprite=sprites.get(key);
 if(sprite&&(sprite.width!==tileSize||(sprite.getContext('2d') as LosableContext|null)?.isContextLost?.())){sprites.delete(key);sprite=undefined;}
 if(!sprite){
  sprite=createSprite(key,hull,direction)??undefined;
  // No canvas memory left for a sprite: draw the mesh directly this frame.
  if(!sprite){drawShipMesh(ctx,hull,x,y+bob,size,direction/headings*Math.PI*2,0);return;}
  sprites.set(key,sprite);if(sprites.size>SHIP_TILE_LIMIT){const first=sprites.keys().next().value!;const old=sprites.get(first)!;sprites.delete(first);old.width=old.height=1;}
 }
 else{sprites.delete(key);sprites.set(key,sprite);}
 ctx.drawImage(sprite,x-160*scale,y-230*scale+bob,tileSize*scale,tileSize*scale);
}
