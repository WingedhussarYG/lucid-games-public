export const ALLIED_COMBAT_SIZE=1.5;
// Extra canvas height buys spacing, not a second enlargement of the models.
export const combatScale=(w:number,h:number)=>Math.min(w/1150,(Math.min(h,w<=760?420:470)-48)/680);
export const raidVisualScale=(w:number)=>Math.min(w/1150,((w<=600?350:Math.max(340,Math.min(560,w*.54)))-48)/680);
export type CombatAnchor={x:number;y:number;size:number};
export function fleetFormation(w:number,h:number,sizes:number[],zone:'upper'|'lower'):CombatAnchor[]{
 if(!sizes.length)return [];
 const largest=Math.max(...sizes),pad=largest*.92+16,columns=Math.min(5,sizes.length,Math.max(1,Math.floor((w-pad*2)/(largest*1.3))+1)),rows=Math.ceil(sizes.length/columns);
 const top=zone==='upper'?largest*1.06+42:h*.60,bottom=zone==='upper'?h*.43:h-largest*.36-30;
 return sizes.map((size,i)=>{const row=Math.floor(i/columns),col=i%columns,count=Math.min(columns,sizes.length-row*columns),pitch=(w-pad*2)/Math.max(1,columns-1);return {x:columns===1?w*.5:pad+col*pitch+(columns-count)*pitch*.5,y:rows===1?(top+bottom)*.5:top+row*(bottom-top)/(rows-1),size};});
}
