'use client';
import {BrandMark} from './brand-mark';
import type {NativeClub} from '@/lib/empire-game';
export function ClubEmblem({club,size=60}:{club:NativeClub;size?:number}){
 if(club.brand?.emblem)return <BrandMark emblem={club.brand.emblem} name={club.name} size={size}/>;
 if(club.logo?.startsWith('/club-crests/'))return <img width={size} height={size} src={club.logo} alt={club.name}/>;
 return <span className="club-emblem" style={{width:size,height:size}} aria-label={club.name}>{club.name.slice(0,2)}</span>;
}
