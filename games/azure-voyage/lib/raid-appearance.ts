import {hullById,type Hull} from './ships.ts';
export const creatureBossIds=['kraken','serpent','whitecrest','eltha'] as const;
export function bossSprite(id:string){return creatureBossIds.includes(id as typeof creatureBossIds[number])?`/images/v51/bosses/${id}.webp`:null;}
export function bossHull(id:string):Hull|null{
 if(bossSprite(id))return null;
 const base=hullById(id==='wangzhi'?'east-great-fuchuan':id==='baekrin'?'east-panokseon':id==='hayreddin'?'special-galleass':'west-galleon')!;
 return {...base,id:`boss-${id}`,tier:20,name:id};
}
