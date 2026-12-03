import {serviceCost} from './nations.ts';
import {SHIP_PART_CAP,SHIP_PIRATE_CAP,equipmentGradeBudgets,NAVAL_EQUIPMENT_CAP,ASSAULT_EQUIPMENT_CAP,type CombatChanceBonus} from './combat-bonuses.ts';
import {assertFleetAvailable,fleetLockReason} from './fleet-availability.ts';
import {hullById,legacyHull} from './ships.ts';
import {z} from 'zod';
import {ports,admiralAt} from './world.ts';
import {nationalCapitals} from './court-data.ts';
import {courtRank} from './courts.ts';
import {admiralLevel,portNation,tierFor} from './nations.ts';
import {aboardPeople,fleetLeader,personPost,personFleet,personLocation} from './personnel.ts';
import type {Game,Action} from './game.ts';
export const partSlots={cannon:'대포',sail:'돛',figurehead:'선수상'} as const;
export const gearSlots={weapon:'무기',clothes:'옷',hat:'모자',accessory:'장신구'} as const;
export type PartSlot=keyof typeof partSlots;export type GearSlot=keyof typeof gearSlots;
type Family={id:string;name:string;slot:PartSlot|GearSlot;icon:string;kind:'part'|'gear';factor:number};
const families:Family[]=[
{id:'cannon',name:'청동 함포',slot:'cannon',icon:'naval-cannon',kind:'part',factor:1.2},
{id:'fore-aft',name:'개량 세로돛',slot:'sail',icon:'headwind-sail',kind:'part',factor:1},
{id:'square',name:'개량 가로돛',slot:'sail',icon:'tailwind-sail',kind:'part',factor:1},
{id:'ward',name:'인어 수호상',slot:'figurehead',icon:'mermaid-figurehead',kind:'part',factor:.9},
{id:'victory',name:'사자 승전상',slot:'figurehead',icon:'lion-figurehead',kind:'part',factor:1.1},
{id:'rapier',name:'지휘관의 검',slot:'weapon',icon:'rapier',kind:'gear',factor:1},
{id:'coat',name:'항해 제복',slot:'clothes',icon:'admiral-coat',kind:'gear',factor:.9},
{id:'hat',name:'탐험가의 모자',slot:'hat',icon:'admiral-tricorn',kind:'gear',factor:.85},
{id:'medallion',name:'상단의 나침반',slot:'accessory',icon:'compass-medallion',kind:'gear',factor:1.1},
];
const prices=[400,900,1800,3600,7000,12500,22000,38000,65000,110000];
const gradeNames=['보급형','정련','양질','숙련','명장','특제','귀족','왕실','전설','국보'];
const itemLevels=[1,3,5,8,12,16,21,27,34,42];
export const equipment=families.flatMap(f=>Array.from({length:10},(_,i)=>({...f,pirate:false,id:`${f.id}-${i+1}`,family:f.id,tier:i+1,name:`${gradeNames[i]} ${f.name}`,price:Math.round(prices[i]*f.factor),minLevel:f.kind==='gear'?itemLevels[i]:1})));
equipment.push(...equipment.map(e=>({...e,pirate:true,id:`pirate-${e.id}`,name:`해적 ${e.name}`,price:e.price*2})));
export type Equipment=typeof equipment[number];
export const equipmentById=(id:string)=>equipment.find(x=>x.id===id);
const slotId=(kind:'part'|'gear',slot:string)=>z.string().refine(id=>{const e=equipmentById(id);return e?.kind===kind&&e.slot===slot;});
const count=z.number().int().min(0).max(99);
export const equipmentFields={partLocker:z.record(count).default({}),gearLocker:z.record(count).default({}),shipParts:z.record(z.object({cannon:slotId('part','cannon').optional(),sail:slotId('part','sail').optional(),figurehead:slotId('part','figurehead').optional()})).default({}),admiralGear:z.record(z.object({weapon:slotId('gear','weapon').optional(),clothes:slotId('gear','clothes').optional(),hat:slotId('gear','hat').optional(),accessory:slotId('gear','accessory').optional()})).default({})};
const exporters={
7:['제노바','바르셀로나','앤트워프','함부르크','코펜하겐','스톡홀름','알렉산드리아','고아','마카오','나가사키','사카이','동래·부산','항저우','말라카','자카르타','마닐라','케이프타운','아바나','보스턴','베라크루스','리마·카야오','콜카타','모잠비크섬','시드니'],
8:['제노바','앤트워프','스톡홀름','고아','마카오','나가사키','동래·부산','항저우','말라카','자카르타','케이프타운','아바나','보스턴'],
9:['제노바','앤트워프','고아','나가사키','항저우','아바나'],
};
export function supplierTier(port:number,kind:'part'|'gear'){const p=ports[port];if(!p)return 0;if(portNation(port)==='해적')return 10;if(Object.entries(nationalCapitals).some(([n,city])=>n!=='독립'&&city===p.name))return 10;if(exporters[9].includes(p.name))return 9;if(exporters[8].includes(p.name))return 8;if(exporters[7].includes(p.name))return 7;if(p.hub)return kind==='part'?5:6;return 3;}
export const unlockRequirements=(tier:number)=>({rank:tier<=3?0:tier-2,investment:[0,0,0,5000,15000,40000,80000,150000,250000,400000][tier-1]});
export function purchaseRestriction(s:Game,e:Equipment){if(e.pirate!==(portNation(s.port,s)==='해적'))return e.pirate?'해적 영지 전용 장비':'해적 영지에서는 해적 장비만 판매합니다.';if(e.pirate)return tierFor(s,'해적')<pirateRequiredTier(e.tier)?`해적 평판 ${['약간우호적','우호적','매우우호적','동맹'][pirateRequiredTier(e.tier)-5]} 필요`:'';if(s.sandbox)return '';if(e.tier>supplierTier(s.port,e.kind))return e.tier===10?'각국 중심도시의 최고급 상점에서 판매':'이 항구에서 취급하지 않는 등급';const r=unlockRequirements(e.tier);if(courtRank(s)<r.rank&&(s.invested[s.port]||0)<r.investment)return `작위 ${r.rank}단계 또는 현지 투자 ${r.investment.toLocaleString()} D 필요`;return '';}
export const pirateRequiredTier=(tier:number)=>tier<=3?5:tier<=6?6:tier<=9?7:8;
const strength=(e:Equipment|undefined)=>e?e.tier*(e.pirate?2:1):0;
/** Direct probability effects are explicit, separate from power/sailing attributes. */
export function equipmentCombatStats(e:Equipment){
 const budget=equipmentGradeBudgets[Math.max(0,Math.min(4,Math.ceil(e.tier/2)-1))];
 const regular=e.kind==='gear'?budget.gear:e.family==='victory'?budget.part:0;
 const pirate=e.pirate?(e.kind==='gear'?budget.pirateGear:budget.piratePart):0;
 return {victory:regular+pirate,assault:regular+pirate,regularVictory:regular,regularAssault:regular,pirateVictory:pirate,pirateAssault:pirate};
}
function itemChanceTotals(items:Equipment[],kind:'part'|'gear'){
 const stats=items.map(equipmentCombatStats),sum=(key:keyof ReturnType<typeof equipmentCombatStats>)=>stats.reduce((n,e)=>n+e[key],0);
 const regularCap=kind==='part'?SHIP_PART_CAP:.05,pirateCap=kind==='part'?SHIP_PIRATE_CAP:.01;
 return {victory:Math.min(regularCap,sum('regularVictory'))+Math.min(pirateCap,sum('pirateVictory')),assault:Math.min(regularCap,sum('regularAssault'))+Math.min(pirateCap,sum('pirateAssault'))};
}
export function equipmentEffect(e:Equipment){
 const combat=equipmentCombatStats(e),scope=e.kind==='part'?'척당 일반 최대 1%p·해적 추가 최대 0.3%p':'함대 지휘 제독 1명만 적용';
 return [basicEffect(e),e.pirate?e.kind==='part'?`추가 속도 +${(e.tier*.2).toFixed(1)}%`:`추가 탐사력·지식 +${e.tier}`:'',combat.victory?`해전 승률 +${(combat.victory*100).toFixed(2)}%p · 점령 성공률 +${(combat.assault*100).toFixed(2)}%p (${scope})`:'',e.pirate?`위 확률에 해적 전용 +${(combat.pirateVictory*100).toFixed(2)}%p 포함`:''].filter(Boolean).join(' · ');
}
function basicEffect(e:Equipment){const t=strength(e);switch(e.family){case 'cannon':return `선박 포격 위력 +${t*4}`;case 'fore-aft':return `기본 속도 +${t*.5}% · 역풍 계수 +${(t*.025).toFixed(3)} · 보급 용량 +${t*2}%`;case 'square':return `기본 속도 +${t*.5}% · 순풍 계수 +${(t*.025).toFixed(3)} · 보급 용량 +${t*2}%`;case 'ward':return `재난 예방 ${t*3}% (함대 평균 적용)`;case 'victory':return '';case 'rapier':return `제독 포격 보조 +${t*2}`;case 'coat':return `제독 재난 예방 +${t}%`;case 'hat':return `제독 탐사력·지식 각각 +${t}`;default:return `모든 품목 협상 제안·성공 +${(t*.5).toFixed(1)}%p`;}}
export function shipPartBonuses(s:{shipParts?:Record<string,Partial<Record<PartSlot,string>>>},id:string){
 const p=s.shipParts?.[id]??{},c=equipmentById(p.cannon??''),sail=equipmentById(p.sail??''),f=equipmentById(p.figurehead??''),items=[c?.kind==='part'&&c.slot==='cannon'?c:undefined,sail?.kind==='part'&&sail.slot==='sail'?sail:undefined,f?.kind==='part'&&f.slot==='figurehead'?f:undefined].filter((e):e is Equipment=>!!e);
 return {items,power:strength(c)*4,speed:strength(sail)*.005+items.reduce((n,e)=>n+(e.pirate?e.tier*.002:0),0),provisions:strength(sail)*.02,head:sail?.family==='fore-aft'?strength(sail)*.025:0,tail:sail?.family==='square'?strength(sail)*.025:0,prevention:f?.family==='ward'?strength(f)*.03:0,...itemChanceTotals(items,'part')};
}
export function admiralGearBonus(s:Game,id:number|null){
 const items=Object.entries(id===null?{}:s.admiralGear[id]??{}).map(([slot,value])=>{const e=equipmentById(value);return e?.kind==='gear'&&e.slot===slot?e:undefined;}).filter((x):x is Equipment=>!!x&&(s.sandbox||admiralLevel(s,id)>=x.minLevel));
 const t=(family:string)=>strength(items.find(x=>x.family===family)),extra=items.reduce((n,x)=>n+(x.pirate?x.tier:0),0);
 return {items,power:t('rapier')*2,prevention:t('coat')*.01,exploration:t('hat')+extra,knowledge:t('hat')+extra,negotiation:t('medallion')*.005,...itemChanceTotals(items,'gear')};
}
export function fleetEquipmentBonus(s:Game,fleetId=s.activeFleet){
 const f=s.fleets.find(f=>f.id===fleetId);if((f?.ships.length??0)>10)throw Error('함대는 최대 10척까지 편성할 수 있습니다.');
 const leader=fleetLeader(s,fleetId),ships=[...new Set(f?.ships??[])].map(id=>({id,name:s.shipNames[id]??(id==='legacy'?legacyHull(s.level):hullById(id))?.name??id,...shipPartBonuses(s,id)}));
 const admirals=[...new Set(aboardPeople(s,f?.ships??[]))].filter(p=>p.startsWith('admiral-')).map(p=>Number(p.split('-')[1])).map(id=>({id,name:admiralAt(id)?.name??String(id),weight:`admiral-${id}`===leader?1:.5,chanceWeight:`admiral-${id}`===leader?1:0,...admiralGearBonus(s,id)}));
 const divisor=Math.max(1,ships.length),partsVictory=Math.min(.13,ships.reduce((n,b)=>n+b.victory,0)),partsAssault=Math.min(.13,ships.reduce((n,b)=>n+b.assault,0));
 const admiralVictory=admirals.reduce((n,b)=>n+b.victory*b.chanceWeight,0),admiralAssault=admirals.reduce((n,b)=>n+b.assault*b.chanceWeight,0);
 return {ships,admirals,shipCount:ships.length,equippedShipCount:ships.filter(b=>b.items.length>0).length,partsVictory,partsAssault,admiralVictory,admiralAssault,
  prevention:Math.min(.8,ships.reduce((n,b)=>n+b.prevention,0)/divisor+admirals.reduce((n,b)=>n+b.prevention*b.weight,0)),
  victory:Math.min(NAVAL_EQUIPMENT_CAP,partsVictory+admiralVictory),assault:Math.min(ASSAULT_EQUIPMENT_CAP,partsAssault+admiralAssault),
  power:Math.min(120,admirals.reduce((n,b)=>n+b.power*b.weight,0)),negotiation:Math.min(.2,admirals.reduce((n,b)=>n+b.negotiation*b.weight,0))};
}
export function equipmentChanceSnapshot(b:ReturnType<typeof fleetEquipmentBonus>,kind:'victory'|'assault'):CombatChanceBonus{return {parts:kind==='victory'?b.partsVictory:b.partsAssault,admirals:kind==='victory'?b.admiralVictory:b.admiralAssault,total:b[kind]};}
export function gearUseRestriction(s:Game,id:number,e:Equipment){if(!s.ownedAdmirals.includes(id))return '영입한 제독을 선택하세요.';const lock=fleetLockReason(s,personFleet(s,`admiral-${id}`));if(lock)return lock;if(!s.sandbox&&admiralLevel(s,id)<e.minLevel)return `제독 Lv.${e.minLevel} 필요`;return '';}
export const equipmentPrice=(s:Game,e:Equipment,qty=1)=>serviceCost(s,e.price*qty);
export function equipmentAction(s:Game,a:Action){const e=equipmentById(a.itemId??'');if(a.type==='buyEquipment'){if(!e)throw Error('구매할 장비를 선택하세요.');const reason=purchaseRestriction(s,e);if(reason)throw Error(reason);if(!ports[s.port].facilities.includes(e.kind==='part'?'shipyard':'shop'))throw Error('해당 상점이 없습니다.');const box=e.kind==='part'?s.partLocker:s.gearLocker;const qty=a.qty??1,cost=equipmentPrice(s,e,qty);if(!Number.isInteger(qty)||qty<1||qty>99||(box[e.id]||0)+qty>99)throw Error('구매 수량과 장비 보관 한도 99개를 확인하세요.');if(s.gold<cost)throw Error('두카트가 부족합니다.');s.gold-=cost;box[e.id]=(box[e.id]||0)+qty;return `${e.name} ${qty}개 구매 · ${cost.toLocaleString()} D.`;}
if(a.type==='equipPart'){const id=a.hullId??'',slot=a.slot as PartSlot;if(!(slot in partSlots)||!(id==='legacy'&&!s.legacyRetired||s.ownedHulls.includes(id)))throw Error('보유 선박과 부품 슬롯을 선택하세요.');const f=s.fleets.find(f=>f.ships.includes(id));assertFleetAvailable(s,f);if(e&&(e.kind!=='part'||e.slot!==slot))throw Error('슬롯에 맞는 부품을 선택하세요.');const slots=s.shipParts[id]??={},old=slots[slot];if(e?.id===old)return '이미 장착한 부품입니다.';if(a.itemId&&!e)throw Error('없는 부품입니다.');if(e&&!(s.partLocker[e.id]>0))throw Error('보관 중인 부품이 없습니다.');if(old)s.partLocker[old]=(s.partLocker[old]||0)+1;if(e){s.partLocker[e.id]--;slots[slot]=e.id;}else delete slots[slot];s.shipParts[id]=slots;return `${partSlots[slot]} · ${e?.name??'장착 해제'}.`;}
const id=a.index??-1,slot=a.slot as GearSlot;if(!(slot in gearSlots)||!s.ownedAdmirals.includes(id))throw Error('보유 제독과 장비 슬롯을 선택하세요.');assertFleetAvailable(s,personFleet(s,`admiral-${id}`));if(e){const reason=gearUseRestriction(s,id,e);if(reason)throw Error(reason);if(e.kind!=='gear'||e.slot!==slot)throw Error('슬롯에 맞는 장비를 선택하세요.');}if(a.itemId&&!e)throw Error('없는 장비입니다.');const slots=s.admiralGear[id]??={},old=slots[slot];if(e?.id===old)return '이미 착용한 장비입니다.';if(e&&!(s.gearLocker[e.id]>0))throw Error('보관 중인 장비가 없습니다.');if(old)s.gearLocker[old]=(s.gearLocker[old]||0)+1;if(e){s.gearLocker[e.id]--;slots[slot]=e.id;}else delete slots[slot];s.admiralGear[id]=slots;return `${gearSlots[slot]} · ${e?.name??'착용 해제'}.`;
}
export function fleetWindBonus(s:Game){const f=s.fleets.find(f=>f.id===s.activeFleet)!;const speeds=f.ships.map(id=>{const h=id==='legacy'?legacyHull(s.level):hullById(id)!;const b=shipPartBonuses(s,id);return {...b,speed:Math.round(h.speed*(1+b.speed))};});const base=Math.min(...speeds.map(x=>x.speed));return {head:Math.max(0,Math.min(...speeds.map(x=>x.speed*(.65+x.head)))/base-.65),tail:Math.max(0,Math.min(...speeds.map(x=>x.speed*(1.25+x.tail)))/base-1.25),cross:0};}
