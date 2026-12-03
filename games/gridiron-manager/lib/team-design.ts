import {z} from 'zod';

export const designSchema=z.object({
 name:z.string().trim().min(2,'팀 이름은 2자 이상 입력하세요.').max(40),
 short:z.string().trim().min(2,'약칭은 2자 이상 입력하세요.').max(8),
 primary:z.string().regex(/^#[0-9a-fA-F]{6}$/),secondary:z.string().regex(/^#[0-9a-fA-F]{6}$/),accent:z.string().regex(/^#[0-9a-fA-F]{6}$/),
 shape:z.enum(['shield','circle','diamond']),mark:z.enum(['none','star','bar']),
 kit:z.enum(['solid','stripes','hoops','sash','halves']),
 livery:z.enum(['solid','stripes','sash','halves']),
 carPrimary:z.string().regex(/^#[0-9a-fA-F]{6}$/),carSecondary:z.string().regex(/^#[0-9a-fA-F]{6}$/),
 logo:z.string().max(100000).regex(/^$|^data:image\/png;base64,[A-Za-z0-9+/=]+$/),
});
export type TeamDesign=z.infer<typeof designSchema>;
export const foundationSchema=z.object({design:designSchema,year:z.number().int().min(2026).max(9999),slotName:z.string().max(120),real:z.number().int().nonnegative(),generated:z.number().int().nonnegative()});
export type Foundation=z.infer<typeof foundationSchema>;
export const defaultDesign=():TeamDesign=>({name:'',short:'',primary:'#2463eb',secondary:'#ffffff',accent:'#f5be41',shape:'shield',mark:'star',kit:'stripes',livery:'stripes',carPrimary:'#2463eb',carSecondary:'#ffffff',logo:''});
export function checkFounding(mode:string,raw:unknown){if(mode!=='owner')throw Error('팀 창단은 구단주 모드에서만 가능합니다.');const r=designSchema.safeParse(raw);if(!r.success)throw Error('팀 이름(2~40자), 약칭(2~8자), 디자인을 확인하세요.');return r.data;}
export function shuffled<T>(values:T[],random:()=>number):T[]{const out=[...values];for(let i=out.length-1;i>0;i--){const j=Math.floor(random()*(i+1));[out[i],out[j]]=[out[j],out[i]];}return out;}
