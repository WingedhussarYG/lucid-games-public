import {personnelArt,troopArt,revisedPortraits,MILITARY_ATLAS_SIZE} from '@/lib/military-art';

import {Localise} from './localisation';
import {hulls,vesselSprite} from '@/lib/ships';
import {expandedGoodsSprite} from '@/lib/goods-art';
import {settlementSprite,surfaceSprite} from '@/lib/settlement-art';
import {humanOfficers,kingdomOfficers} from '@/lib/expansion';
import type {CSSProperties} from 'react';
type ArtType='race'|'ship'|'planet'|'surface'|'settlement'|'crew'|'goods'|'ruins'|'mega'|'city'|'troop';
const grids:Record<ArtType,[number,number]>={race:[4,3],ship:[3,2],planet:[3,2],surface:[4,2],settlement:[4,2],crew:[6,4],goods:[3,2],ruins:[3,2],mega:[4,2],city:[2,2],troop:[4,1]};
// Keep saved portrait IDs; Umar leaders and personnel share one dedicated atlas.
const umarPortraitTiles:Record<number,number>={24:0,25:1,88:2,89:3,90:4,91:5};
export function Atlas({type,index,className='',label,race=0}:{type:ArtType;index:number;className?:string;label:string;race?:number}){
 const sheetTile=(src:string,columns:number,rows:number,width:number,height:number,n:number)=>{
  const tileWidth=width/columns,tileHeight=height/rows,viewBox=`${n%columns*tileWidth} ${Math.floor(n/columns)*tileHeight} ${tileWidth} ${tileHeight}`;
  // A troop card is taller than its tile. Fit the whole unit and clip the atlas
  // inside a nested viewport so adjacent tiles cannot bleed into the empty space.
  if(type==='troop')return <Localise><svg role="img" aria-label={label} className={`atlas troop-art ${className}`} viewBox={`0 0 ${tileWidth} ${tileHeight}`} preserveAspectRatio="xMidYMid meet"><svg x="0" y="0" width={tileWidth} height={tileHeight} viewBox={viewBox} overflow="hidden"><image href={src} width={width} height={height}/></svg></svg></Localise>;
  return <Localise><svg role="img" aria-label={label} className={`atlas ${type}-art ${className}`} viewBox={viewBox} preserveAspectRatio="xMidYMid slice"><image href={src} width={width} height={height}/></svg></Localise>;
 };
 const revised=type==='crew'?revisedPortraits[index]:type==='race'&&[7,11].includes(index)?revisedPortraits[index*2]:undefined;
 if(revised)return sheetTile(revised.src,3,2,1536,1024,revised.tile);
 if(type==='crew'&&personnelArt[index])return sheetTile(personnelArt[index],1,1,1254,1254,0);
 if(type==='troop'&&troopArt[race])return sheetTile(troopArt[race],2,2,MILITARY_ATLAS_SIZE,MILITARY_ATLAS_SIZE,index);
 const umarTile=type==='race'&&index===12?0:type==='crew'?umarPortraitTiles[index]:undefined;
 if(umarTile!==undefined)return sheetTile('/umar-portraits-v2.png',3,2,1536,1024,umarTile);
 if(type==='crew'&&index>=96&&index<108)return sheetTile('/expansion-leaders.webp',4,3,1448,1086,index-96);
 if(type==='crew'&&index>=40&&index<96)return sheetTile(index<68?'/expansion-crew-a.webp':'/expansion-crew-b.webp',4,7,948,1659,(index-40)%28);
 if(type==='race'&&index===14)return sheetTile('/expansion-leaders.webp',4,3,1448,1086,7);
 if(type==='city')return sheetTile('/expansion-cities.webp',2,2,1536,1024,index);
 if(type==='troop')return sheetTile('/expansion-troops.webp',4,1,2172,724,index);
 if(type==='settlement'){const s=settlementSprite(race,index);return sheetTile(s.src,s.columns,s.rows,s.width,s.height,s.tile);}
 if(type==='surface'){const s=surfaceSprite(index);return sheetTile(s.src,s.columns,s.rows,s.width,s.height,s.tile);}
 if(type==='planet'&&index>=8)return sheetTile('/expansion-worlds.webp',4,2,2172,724,index-8);
 if(type==='goods'){const sprite=expandedGoodsSprite(index);if(sprite)return sheetTile(sprite.src,3,2,sprite.width,sprite.height,sprite.tile);}
 const kingdomTile=type==='crew'?kingdomOfficers.findIndex(o=>o.portrait===index):-1;
 if(kingdomTile>=0)return <Localise><svg role="img" aria-label={label} className={`atlas crew-art ${className}`} viewBox={`${kingdomTile%3*512} ${Math.floor(kingdomTile/3)*512} 512 512`} preserveAspectRatio="xMidYMid slice"><image href="/kingdom-demon-atlas.png" width="1536" height="1024"/></svg></Localise>;
 const humanTile=type==='crew'?humanOfficers.findIndex(o=>o.portrait===index):-1;
 if(humanTile>=0)return <Localise><svg role="img" aria-label={label} className={`atlas crew-art ${className}`} viewBox={`${humanTile%3*512} ${Math.floor(humanTile/3)*512} 512 512`} preserveAspectRatio="xMidYMid slice"><image href="/human-crew-atlas.png" width="1536" height="1024"/></svg></Localise>;
 const newRace=type==='race'?index:type==='crew'?Math.floor(index/2):-1,newRow=({6:0,2:1,13:3} as Record<number,number>)[newRace];
 if(newRow!==undefined){const col=type==='race'?0:index%2;return <Localise><svg role="img" aria-label={label} className={`atlas ${type}-art ${className}`} viewBox={`${col*443.5} ${newRow*443.5} 443.5 443.5`} preserveAspectRatio="xMidYMid slice"><image href="/new-race-portraits-atlas.png" width="887" height="1774"/></svg></Localise>;}
 const recastRow=type==='race'?({4:0,7:1,8:2} as Record<number,number>)[index]:type==='crew'?({4:0,7:1,8:2} as Record<number,number>)[Math.floor(index/2)]:undefined;
 if(recastRow!==undefined){const col=type==='race'?0:index%2+1,y=[0,393,809][recastRow],height=[393,416,445][recastRow];return <Localise><svg role="img" aria-label={label} className={`atlas ${type}-art recast-art ${className}`} viewBox={`${col*418} ${y} 418 ${height}`} preserveAspectRatio="xMidYMid slice"><image href="/species-overrides-atlas.png" width="1254" height="1254"/></svg></Localise>;}
 if(type==='ship'){const sprite=vesselSprite(hulls[index]||hulls[0],race);return <Localise><svg role="img" aria-label={label} className={`atlas ship-art ${className}`} viewBox={`${sprite.x} ${sprite.y} ${sprite.w} ${sprite.h}`} preserveAspectRatio="xMidYMid meet"><image href={sprite.src} width={sprite.width} height={sprite.height}/></svg></Localise>;}
 if(type==='mega')return <Localise><svg role="img" aria-label={label} className={`atlas mega-art ${className}`} viewBox={`${index%4*(2045/4)} ${Math.floor(index/4)*(769/2)} ${2045/4} ${769/2}`} preserveAspectRatio="xMidYMid slice"><image href="/megastructure-atlas.webp" width="2045" height="769"/></svg></Localise>;
 const [columns,rows]=grids[type],tile=type==='planet'?[0,1,2,3,4,5,1,0][index]??0:index;
 return <Localise><div role="img" aria-label={label} className={`atlas ${type}-art ${className}`} style={{backgroundImage:`url(/${type}-atlas.webp)`,backgroundSize:`${columns*100}% ${rows*100}%`,backgroundPosition:`${(tile%columns)/(columns-1)*100}% ${Math.floor(tile/columns)/(rows-1)*100}%`} as CSSProperties}/></Localise>;
}
