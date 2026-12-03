/** Occupied city art is keyed by both the resident species and the current biome. */
export const settlementCultures = [
 'human','hetebozan','barbarian','eltha','kabila','supernova','brena',
 'irkein','kingdom','nidavellir','kakaruku','necronomian','umar','mir','pirate',
] as const;

const environmentIndex=(biome:number)=>Number.isInteger(biome)&&biome>=0&&biome<15?biome:0;
const scene=(name:string)=>({src:`/cities/regenerated-v2/${name}.webp`,tile:0,columns:1,rows:1,width:2172,height:1448});
// Separate, regenerated high-detail scenes avoid downloading/decoding eight cities at once.
export function settlementSprite(race:number,biome:number){
 const culture=settlementCultures[race]??settlementCultures[0];
 if(culture==='necronomian')return {...scene(''),src:`/cities/species-v3/necronomian-${environmentIndex(biome)}.webp`};
 return scene(`${culture}-${environmentIndex(biome)}`);
}

export function surfaceSprite(biome:number){
 const environment=environmentIndex(biome);
 return scene(environment<8?`human-${environment}`:`unoccupied-${environment}`);
}
