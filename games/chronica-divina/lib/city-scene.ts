// Decorative city traffic never changes the simulation or save state.
export type CityCulture='human'|'celestial'|'kabila'|'kingdom'|'tribal'|'machine'|'umar'|'mir';
export type CityQuality='full'|'economy'|'still';
export const cityCulture=(race:number):CityCulture=>race===1||race===3?'celestial':race===4?'kabila':race===8?'kingdom':race===2||race===6?'tribal':race===5?'machine':race===12?'umar':race===13?'mir':'human';
export const citySprites:Record<CityCulture,[number,number]>={human:[0,1],celestial:[2,3],kabila:[4,5],kingdom:[6,7],tribal:[8,9],machine:[10,11],umar:[12,13],mir:[14,15]};
export const spriteRects=[[85,45,155,265],[312,90,335,215],[651,17,239,303],[900,16,353,291],[13,338,260,282],[281,333,389,284],[666,322,211,305],[892,337,357,281],[17,630,251,272],[287,651,363,244],[700,642,193,260],[914,658,329,246],[9,900,272,335],[282,909,362,316],[641,902,243,329],[900,909,353,312]] as const;
export function cityTraffic(culture:CityCulture,seconds:number,quality:CityQuality){
 const atlasA=['human','celestial','kabila','kingdom'].includes(culture),road=atlasA?.815:.735,walk=atlasA?[.73,.93]:[.645,.925],count=quality==='economy'?9:18;
 return Array.from({length:count},(_,i)=>{const vehicle=i%5===0,direction=i%2?1:-1,seed=(i*137.508+39)%1000,speed=vehicle?26+i*.4:7+i*.19;return {index:citySprites[culture][vehicle?1:0],x:((seed+seconds*speed*direction)%1120+1120)%1120-60,y:(vehicle?road+(i%2?.02:-.02):walk[i%2])*500,direction,height:vehicle?21:15+(i%3),bob:vehicle?Math.sin(seconds*3+i)*.25:Math.sin(seconds*7+i)*.65};});
}
export function paintCityTraffic(ctx:CanvasRenderingContext2D,atlas:CanvasImageSource,culture:CityCulture,seconds:number,quality:CityQuality,width:number,height:number){
 const scale=Math.max(width/1000,height/500),offset=(width-1000*scale)/2;
 ctx.save();ctx.translate(offset,0);ctx.scale(scale,scale);
 for(const entity of cityTraffic(culture,seconds,quality).sort((a,b)=>a.y-b.y)){
  const [sx,sy,sw,sh]=spriteRects[entity.index],h=entity.height,w=h*sw/sh;
  ctx.save();ctx.translate(entity.x,entity.y+entity.bob);ctx.scale(entity.direction,1);ctx.drawImage(atlas,sx,sy,sw,sh,-w/2,-h,w,h);ctx.restore();
 }
 ctx.restore();
}
