import {z} from 'zod';

export const SHIP_PART_CAP=.01,SHIP_PIRATE_CAP=.003;
export const FLEET_PART_CAP=.13,ADMIRAL_GEAR_CAP=.06;
export const NAVAL_EQUIPMENT_CAP=.19,ASSAULT_EQUIPMENT_CAP=.19;
export const COMBAT_ODDS_VERSION=3;
export const equipmentGradeBudgets=[
 {part:.002,piratePart:.0005,gear:.0025,pirateGear:.0005},
 {part:.004,piratePart:.001,gear:.005,pirateGear:.001},
 {part:.006,piratePart:.0015,gear:.0075,pirateGear:.0015},
 {part:.008,piratePart:.002,gear:.01,pirateGear:.002},
 {part:.01,piratePart:.003,gear:.0125,pirateGear:.0025},
] as const;
export function powerProbability(attack:number,defense:number){
 if(!Number.isFinite(attack)||!Number.isFinite(defense)||attack<0||defense<0)throw Error('유효한 전투력이 필요합니다.');
 if(!attack)return defense?0:.5;if(!defense)return 1;
 return 1/(1+(defense/attack)**1.2);
}
export type CombatKind='naval'|'assault';
export function calculateCombatChance({kind,base,parts=0,admirals=0,nationalAttack=0,nationalDefense=0,standbyCount=0,command=false}:{kind:CombatKind;base:number;parts?:number;admirals?:number;nationalAttack?:number;nationalDefense?:number;standbyCount?:number;command?:boolean}){
 const equipment=Math.min(FLEET_PART_CAP,Math.max(0,parts))+Math.min(ADMIRAL_GEAR_CAP,Math.max(0,admirals));
 const national=Math.min(.05,Math.max(0,nationalAttack)),defense=Math.min(.05,Math.max(0,nationalDefense));
 const standby=kind==='assault'?Math.min(4,Math.max(0,Math.floor(standbyCount)))*.05:0,order=kind==='assault'&&command?.3:0;
 const unclamped=base+equipment+national-defense+standby+order;
 return {base,equipment,national,defense,standby,order,unclamped,chance:Math.max(kind==='naval'?.05:.01,Math.min(.95,unclamped))};
}
export const combatOddsSchema=z.object({privateer:z.number().min(0).max(.03).optional(),version:z.literal(3),base:z.number(),equipment:z.number(),national:z.number(),defense:z.number(),standby:z.number(),order:z.number(),unclamped:z.number(),chance:z.number()});
export type CombatOdds=z.infer<typeof combatOddsSchema>;
export const combatChanceBonusSchema=z.object({parts:z.number().nonnegative(),admirals:z.number().nonnegative(),total:z.number().min(0).max(1)});
export type CombatChanceBonus=z.infer<typeof combatChanceBonusSchema>;
