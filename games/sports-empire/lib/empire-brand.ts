import {z} from 'zod';
import type {State,NativeClub} from './empire-game';

const color=z.string().regex(/^#[0-9a-f]{6}$/i);
export const emblemSchema=z.discriminatedUnion('kind',[
 z.object({kind:z.literal('monogram'),text:z.string().trim().min(1).max(4),foreground:color,background:color,shape:z.enum(['square','circle','shield'])}),
 z.object({kind:z.literal('image'),url:z.string().url().max(2048).refine(value=>{const u=new URL(value);return u.protocol==='https:'&&!u.username&&!u.password;},'HTTPS 이미지 주소를 입력하세요.')})
]);
export type Emblem=z.infer<typeof emblemSchema>;
export type Brand={awareness:number;changedWeek?:number;previousName?:string;emblem?:Emblem;lastPromotion?:number};
export type BrandAction={type:'rebrand';id?:string;name:string;emblem?:Emblem|null}|{type:'brandPromotion';id?:string};
export function ensureBrand(target:State|NativeClub):Brand{return target.brand??={awareness:100};}
export const recognitionMultiplier=(target:State|NativeClub)=>.45+.55*(target.brand?.awareness??100)/100;
export function changeBrand(target:State|NativeClub,name:string,emblem:unknown,week:number,initial=false){
 if(typeof name!=='string'||!name.trim()||name.trim().length>(('clubs' in target)?40:60))throw Error('기업명은 1~40자, 구단명은 1~60자로 입력하세요.');
 const brand=ensureBrand(target),next=emblem===undefined?brand.emblem:emblem===null?undefined:emblemSchema.parse(emblem);
 const renamed=name.trim()!==target.name,redesigned=JSON.stringify(next)!==JSON.stringify(brand.emblem);
 if(!renamed&&!redesigned)return false;
 if(renamed)brand.previousName=target.name;
 target.name=name.trim();brand.emblem=next;
 if(!initial){brand.awareness=Math.max(15,brand.awareness-(renamed?35:0)-(redesigned?20:0));brand.changedWeek=week;}
 return true;
}
export function firstCompanyIdentity(s:State){return s.week===1&&!s.enterprise?.profileSet&&!s.clubs.length&&!s.links.length&&!s.ledger.length;}
export function recoverBrands(s:State){
 const e=s.enterprise!,group=ensureBrand(s);
 group.awareness=Math.min(100,group.awareness+5+(e.style==='marketer'?2:0)+Math.min(3,e.campaigns.filter(p=>p.end>=s.week).reduce((n,p)=>n+p.scale,0)));
 for(const club of s.clubs){const b=ensureBrand(club);if(club.expired)continue;b.awareness=Math.min(100,b.awareness+5+(club.commercial-1)*.5+Math.min(2,e.campaigns.filter(p=>p.club===club.id&&p.end>=s.week).length));}
}
