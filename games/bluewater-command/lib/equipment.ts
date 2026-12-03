import type {Ship,Era,FleetProgress,GearStat} from './naval';
import {hasWeapon} from './systems';
export type EquipmentSlot='main'|'secondary'|'radar'|'aircraft'|'torpedo'|'engine';
export type Equipment={id:string;name:string;era:Era;slot:EquipmentSlot;level:number;price:number;mark:number;stat:GearStat;value:number};
export const SLOT_NAMES:Record<EquipmentSlot,string>={main:'주포 포대',secondary:'부포 포대',radar:'탐지 장비',aircraft:'함재기',torpedo:'어뢰 장치',engine:'추진 장비'};
const specs:Record<EquipmentSlot,{names:[string,string];stat:GearStat;value:number;level:number}>={
 main:{names:['함포 포대','자동 함포 포대'],stat:'mainDamage',value:.08,level:1},
 secondary:{names:['양용 부포 포대','근접 방어 포대'],stat:'secondaryDamage',value:.12,level:2},
 radar:{names:['해상 탐지 레이더','위상배열 레이더'],stat:'detection',value:.06,level:3},
 aircraft:{names:['함상 공격기','함상 타격기'],stat:'aircraftDamage',value:.1,level:2},
 torpedo:{names:['어뢰 발사관','유도 어뢰 발사관'],stat:'torpedoDamage',value:.09,level:1},
 engine:{names:['고출력 터빈','통합 추진 장치'],stat:'boost',value:.08,level:2}
};
export const EQUIPMENT:Equipment[]=(['historical','modern'] as const).flatMap(era=>(Object.keys(specs) as EquipmentSlot[]).flatMap(slot=>[1,2,3,4].map(mark=>{const sp=specs[slot];return {id:`${era}-${slot}-${mark}`,name:`${sp.names[era==='historical'?0:1]} Mk.${mark}`,era,slot,mark,level:sp.level+[0,4,9,15][mark-1],price:Math.round(5000*mark**1.8),stat:sp.stat,value:sp.value*mark};})));
export const gearValue=(e:Equipment,rank:number)=>e.value*(1+rank*.25);
export const gearUpgradePrice=(e:Equipment,rank:number)=>Math.round(e.price*(.6+rank*.45));
export const gearUpgradeLevel=(e:Equipment,rank:number)=>e.level+(rank+1)*2;
export const gearDescription=(e:Equipment,rank=0)=>`${({mainDamage:'주포 피해',secondaryDamage:'부포 피해',detection:'일반 수상함 탐지 거리',aircraftDamage:'함재기 피해',torpedoDamage:'어뢰 피해',boost:'긴급 가속의 추가 속력'} as Partial<Record<GearStat,string>>)[e.stat]} +${Math.round(gearValue(e,rank)*100)}%`;
export function compatible(e:Equipment,s:Ship){return e.era===s.era&&(e.slot==='main'?hasWeapon(s,0):e.slot==='secondary'?hasWeapon(s,1):e.slot==='aircraft'?hasWeapon(s,4):e.slot==='torpedo'?hasWeapon(s,2):true);}
export function equipmentShip(ship:Ship,p:FleetProgress):Ship{const s={...ship,gear:{...ship.gear}};for(const id of Object.values(p.loadouts?.[ship.id]||{})){const e=EQUIPMENT.find(e=>e.id===id);if(!e||!compatible(e,ship)||p.equipment?.[id]===undefined)continue;s.gear[e.stat]=1+gearValue(e,p.equipment[id]);}return s;}
