import {z} from 'zod';

export const designSchema=z.object({
 name:z.string().trim().min(2,'팀 이름은 2자 이상 입력하세요.').max(40),
 short:z.string().trim().min(2,'약칭은 2자 이상 입력하세요.').max(8),
 primary:z.string().regex(/^#[0-9a-fA-F]{6}$/),secondary:z.string().regex(/^#[0-9a-fA-F]{6}$/),accent:z.string().regex(/^#[0-9a-fA-F]{6}$/),
 shape:z.enum(['shield','circle','diamond','text']),mark:z.enum(['none','star','bar']),
 kit:z.enum(['solid','stripes','hoops','sash','halves']),
 // Native racing-suit presets can use a separate palette from the club emblem.
 raceSuit:z.object({base:z.string().regex(/^#[0-9a-fA-F]{6}$/),trim:z.string().regex(/^#[0-9a-fA-F]{6}$/)}).optional(),
 livery:z.enum(['solid','stripes','sash','halves','hoops','tricolor','chevron','gradient','nose','checker']),
 logoText:z.string().trim().max(24).default(''),wordmarkFont:z.enum(['sport','classic','mono']).default('sport'),
 carAccent:z.string().regex(/^#[0-9a-fA-F]{6}$/).optional(),liveryBalance:z.number().int().min(20).max(80).default(50),
 carPrimary:z.string().regex(/^#[0-9a-fA-F]{6}$/),carSecondary:z.string().regex(/^#[0-9a-fA-F]{6}$/),
 logo:z.string().max(100000).regex(/^$|^data:image\/png;base64,[A-Za-z0-9+/=]+$/),
});
export type TeamDesign=z.infer<typeof designSchema>;
export const foundationSchema=z.object({design:designSchema,year:z.number().int().min(2026).max(9999),slotName:z.string().max(120),real:z.number().int().nonnegative(),generated:z.number().int().nonnegative()});
export type Foundation=z.infer<typeof foundationSchema>;
export const defaultDesign=():TeamDesign=>({name:'',short:'',primary:'#2463eb',secondary:'#ffffff',accent:'#f5be41',shape:'shield',mark:'star',kit:'stripes',livery:'stripes',carPrimary:'#2463eb',carSecondary:'#ffffff',logo:'',logoText:'',wordmarkFont:'sport',carAccent:'#f5be41',liveryBalance:50});
export function checkFounding(mode:string,raw:unknown){if(mode!=='owner')throw Error('팀 창단은 구단주 모드에서만 가능합니다.');const r=designSchema.safeParse(raw);if(!r.success)throw Error('팀 이름(2~40자), 약칭(2~8자), 디자인을 확인하세요.');return r.data;}
export function shuffled<T>(values:T[],random:()=>number):T[]{const out=[...values];for(let i=out.length-1;i>0;i--){const j=Math.floor(random()*(i+1));[out[i],out[j]]=[out[j],out[i]];}return out;}

export const LIVERY_PATTERNS=[['solid','단색'],['stripes','세로 줄무늬'],['hoops','가로 줄무늬'],['sash','대각선'],['halves','좌우 분할'],['tricolor','3색 분할'],['chevron','V자 배색'],['gradient','그라디언트'],['nose','노즈·윙 강조'],['checker','체커 배색']];
export const LIVERY_PALETTES=[
 {name:'마그마',colors:['#181b22','#ff4d16','#ffb024']},
 {name:'레이싱 그린',colors:['#00594f','#d7ff3f','#ffffff']},
 {name:'코발트',colors:['#1749c7','#f5f7ff','#ff304a']},
 {name:'걸프 블루',colors:['#6acbdf','#ff7900','#142337']},
 {name:'블랙 골드',colors:['#13151b','#d4a74c','#fff3d3']},
 {name:'퍼플 네온',colors:['#5634a4','#f542c8','#47f6ce']},
 {name:'실버 레드',colors:['#bfc6d1','#dd182f','#171a20']},
 {name:'화이트 민트',colors:['#f2f5f7','#22d6a2','#1c2f53']},
];
