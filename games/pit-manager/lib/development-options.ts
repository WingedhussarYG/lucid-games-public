// Development options with performance trade-offs (backlog GP-05). The standard option keeps the old quote exactly;
// the others scale gain, cost and days, and the focused option moves a second area the other way.
import type {Component} from './types';
export type DevelopmentOption='standard'|'focus'|'quick';
export const DEVELOPMENT_OPTIONS:Record<DevelopmentOption,{label:string;gain:number;cost:number;days:number;note:string}>={
 standard:{label:'표준안',gain:1,cost:1,days:1,note:'기존 개발 방식 그대로입니다.'},
 focus:{label:'특화안',gain:1.35,cost:1.15,days:1.15,note:'선택한 부문을 크게 올리고 다른 한 부문을 조금 내줍니다.'},
 quick:{label:'단기안',gain:.55,cost:.6,days:.55,note:'작은 개선을 빨리, 싸게 들여옵니다.'},
};
/** The area a focused development gives up (drag for downforce, detuning for durability, weight for stiffness). */
export const TRADE_OFF:Record<Component,{area:Component;share:number}>={aero:{area:'power',share:.35},power:{area:'aero',share:.3},chassis:{area:'reliability',share:.35},reliability:{area:'power',share:.25}};
export function optionEffects(option:DevelopmentOption,area:Component,gain:number):Partial<Record<Component,number>>{
 const o=DEVELOPMENT_OPTIONS[option],main=Math.round(gain*o.gain*100)/100;
 if(option!=='focus')return {[area]:main};
 const t=TRADE_OFF[area];return {[area]:main,[t.area]:-Math.round(gain*t.share*100)/100};
}
