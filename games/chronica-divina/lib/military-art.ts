export const personnelArt:Record<number,string>={"8":"/military-v3/portrait-8.webp","9":"/military-v3/portrait-9.webp","56":"/military-v3/portrait-56.webp","57":"/military-v3/portrait-57.webp","58":"/military-v3/portrait-58.webp","59":"/military-v3/portrait-59.webp","38":"/military-v3/portrait-38.webp","72":"/military-v3/portrait-72.webp","74":"/military-v3/portrait-74.webp","75":"/military-v3/portrait-75.webp"};
export const troopArt:Record<number,string>={"2":"/military-v3/troop-2.webp","6":"/military-v3/troop-6.webp","12":"/military-v3/troop-12.webp","9":"/military-v3/troop-9.webp","10":"/military-v3/troop-10.webp","11":"/military-v3/troop-11.webp","13":"/military-v3/troop-13.webp","14":"/military-v3/troop-14.webp","4":"/military-v3/troop-4.webp","5":"/military-v3/troop-5.webp","8":"/military-v3/troop-8.webp","1":"/military-v3/troop-1.webp","3":"/military-v3/troop-3.webp","7":"/military-v3/troop-7.webp"};
export const MILITARY_ATLAS_SIZE=1254;
personnelArt[16]='/military-v4/portrait-16.webp';
personnelArt[17]='/military-v4/portrait-17.webp';

// Shared stable portrait IDs also update pirate personnel using these portraits.
export const revisedPortraits:Record<number,{src:string;tile:number}>={};
for(const [culture,ids] of [['irkein',[14,15,68,69,70,71]],['necronomian',[22,23,84,85,86,87]]] as const){
 ids.forEach((id,tile)=>{revisedPortraits[id]={src:`/portraits/species-v5/${culture}-portraits.png`,tile};});
}
for(const race of [10,11,13])troopArt[race]=`/military-v5/troop-${race}.webp`;
