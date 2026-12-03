import {recordStrategyNavalVictory} from './grand-strategy.ts';
import {privateerBonus,consumePrivateer} from './royal-rewards.ts';
import {fleetEquipmentBonus,equipmentChanceSnapshot} from './equipment.ts';
import {combatChanceBonusSchema,combatOddsSchema,COMBAT_ODDS_VERSION,powerProbability,calculateCombatChance} from './combat-bonuses.ts';
import {z} from 'zod';
import {diplomaticNationIds as nationIds,nationBonus,changeReputation,gainExperience,type Nation} from './nations.ts';
import {hullById} from './ships.ts';
import {activeFleet,fleetPower,hullHP,vessel} from './fleets.ts';
import {crewCount,complement,loseCargo,recordLoss,damageBasis,damageLoss} from './economy.ts';
import type {Game} from './game.ts';
export const BATTLE_MS=24000;
export const enemies=[
 {id:'coastal',name:'연안 약탈선',ships:['special-felucca'],reward:600},
 {id:'raiders',name:'붉은 돛 약탈대',ships:['west-caravel','west-pinnace'],reward:1100},
 {id:'corsairs',name:'검은 해협 해적단',ships:['special-xebec','special-armed-xebec','west-brig'],reward:2600},
 {id:'armada',name:'철갑 해적 제독',ships:['west-galleon','west-frigate','west-frigate','east-panokseon','special-galleass','west-galleon'],reward:5800},
 {id:'grand',name:'황금해의 대함대',ships:['west-first-rate','west-two-decker','west-two-decker','east-atakebune','special-great-galleass','west-frigate','west-frigate','west-galleon','special-heavy-bomb','east-great-fuchuan'],reward:12000},
];
export function enemyPower(index:number){return enemyPowerForShips(enemies[index].ships);}
export function enemyPowerForShips(ships:string[]){return Math.round(ships.reduce((n,id)=>{const h=hullById(id)!;return n+h.power*4+h.hp*.4+h.speed*.03;},0));}
// Unclamped base: final caps apply only after all direct modifiers.
export const victoryChance=powerProbability;
export function navalChance(player:number,enemy:number,equipmentBonus:number){return calculateCombatChance({kind:'naval',base:victoryChance(player,enemy),parts:Math.min(.13,equipmentBonus),admirals:Math.max(0,equipmentBonus-.13)}).chance;}
export function navalQuote(s:Game,enemyPower:number,enemyNation:Nation='해적',now=Date.now()){
 const equipment=fleetEquipmentBonus(s),power=fleetPower(s),national=nationBonus(s),defender=nationBonus({nationality:enemyNation,xp:0});
 const core={version:COMBAT_ODDS_VERSION as 3,...calculateCombatChance({kind:'naval',base:victoryChance(power,enemyPower),parts:equipment.partsVictory,admirals:equipment.admiralVictory,nationalAttack:national.victory,nationalDefense:defender.defense})};
 const permitBonus=privateerBonus(s,core.chance,now,false,enemyNation),odds={...core,privateer:permitBonus,chance:core.chance+permitBonus};
 return {power,equipment,odds,privateerBonus:permitBonus,chance:odds.chance};
}
function legacyVictoryChance(player:number,enemy:number){const gap=(player-enemy)/Math.max(1,player,enemy),a=Math.abs(gap),bonus=a<=.2?a*.25:.05+(a-.2)*.5;return Math.max(.05,Math.min(.95,.5+Math.sign(gap)*bonus));}
export function orderBroadside(b:RealtimeBattle){
 const oldBase=legacyVictoryChance(b.playerPower,b.enemyPower),oldBonus=b.equipmentBonus?.total??Math.max(0,b.chance-oldBase);
 b.playerPower=Math.round(b.playerPower*1.06);
 if(b.odds){b.odds={version:3,...calculateCombatChance({kind:'naval',base:victoryChance(b.playerPower,b.enemyPower),parts:b.equipmentBonus?.parts??0,admirals:b.equipmentBonus?.admirals??0,nationalAttack:b.odds.national,nationalDefense:b.odds.defense})};const permit=Math.max(0,Math.min(b.privateerBonus??0,.95-b.odds.chance));b.odds.privateer=permit;b.odds.chance+=permit;b.chance=b.odds.chance;}
 else b.chance=Math.max(.05,Math.min(.95,legacyVictoryChance(b.playerPower,b.enemyPower)+oldBonus));
}
export const realtimeBattleSchema=z.object({strategicEnemyNation:z.string().max(60).optional(),enemyNation:z.enum(nationIds).default('해적'),watersNation:z.enum(nationIds).default('독립'),enemyName:z.string().max(80).optional(),enemyReward:z.number().int().min(0).max(100000).optional(),forced:z.boolean().default(false),version:z.literal(2),id:z.string(),fleetId:z.string(),startedAt:z.number().nonnegative(),endsAt:z.number().nonnegative(),enemyIndex:z.number().int().min(0).max(enemies.length-1),playerShips:z.array(z.string().refine(id=>id==='legacy'||!!hullById(id))).min(1).max(10),enemyShips:z.array(z.string().refine(id=>!!hullById(id))).min(1).max(10),playerPower:z.number().positive(),enemyPower:z.number().positive(),chance:z.number().min(.05).max(.95),reputationProtected:z.boolean().optional(),privateerBonus:z.number().min(0).max(.03).optional(),equipmentBonus:combatChanceBonusSchema.optional(),odds:combatOddsSchema.optional(),roll:z.number().min(0).max(1),seed:z.number().int().nonnegative(),orderAt:z.number().nullable()});
export type RealtimeBattle=z.infer<typeof realtimeBattleSchema>;
export const battleResultSchema=z.object({id:z.string(),endedAt:z.number(),enemyName:z.string(),outcome:z.enum(['win','loss','retreat']),chance:z.number(),playerPower:z.number(),enemyPower:z.number(),gold:z.number().int(),xp:z.number().int(),damaged:z.number().int(),reputationProtected:z.boolean().optional(),privateerBonus:z.number().min(0).max(.03).optional(),equipmentBonus:combatChanceBonusSchema.optional(),odds:combatOddsSchema.optional(),insurancePayout:z.number().int().nonnegative().optional()});
export function isRealtimeBattle(b:unknown):b is RealtimeBattle{return !!b&&typeof b==='object'&&'version' in b&&(b as {version:number}).version===2;}
export function startBattle(s:Game,index:number,rng:()=>number,now:number,forced=false,template?:{name:string;ships:string[];reward:number;nation?:Nation}):RealtimeBattle{
 const enemy=template??enemies[index];if(!enemy)throw Error('교전할 적 함대를 선택하세요.');
 const f=activeFleet(s),other=enemyPowerForShips(enemy.ships),enemyNation=template?.nation??'해적',q=navalQuote(s,other,enemyNation,now),power=q.power,equipmentBonus=equipmentChanceSnapshot(q.equipment,'victory');if(!f.ships.length||power<=0)throw Error('함대에 선박을 편성하세요.');
 if(!forced&&f.ships.some(id=>hullHP(s,id)<vessel(s,id).hp*.3))throw Error('내구도 30% 미만인 함선을 먼저 수리하세요.');
 if(q.privateerBonus>0)consumePrivateer(s,now,'combat',enemyNation);
 return {enemyName:enemy.name,enemyReward:enemy.reward,enemyNation,watersNation:'독립',forced,version:2,id:`battle-${now}-${Math.floor(rng()*1e9)}-${crypto.randomUUID()}`,fleetId:f.id,startedAt:now,endsAt:now+BATTLE_MS,enemyIndex:index,playerShips:[...f.ships],enemyShips:[...enemy.ships],playerPower:power,enemyPower:other,chance:q.chance,privateerBonus:q.privateerBonus,equipmentBonus,odds:q.odds,roll:rng(),seed:Math.floor(rng()*2147483646),orderAt:null};
}
export function finishBattle(s:Game,b:RealtimeBattle,now:number,retreat=false){
 const win=!retreat&&b.roll<b.chance,enemy=enemies[b.enemyIndex],reward=b.enemyReward??enemy.reward,ratio=retreat?.1:win?.12:.42;
 const before=damageBasis(s,b.playerShips);
 let damaged=0;for(const id of b.playerShips){const h=vessel(s,id),hp=hullHP(s,id),loss=Math.ceil(h.hp*(ratio+((b.seed+id.length*17)%9)/100));const next=Math.max(1,hp-loss);damaged+=hp-next;s.shipHP[id]=next;const beforeCrew=crewCount(s,id),lost=Math.min(beforeCrew,Math.ceil(complement(s,id)*(win?.03:retreat?.04:.22)));s.shipCrew[id]=beforeCrew-lost;}s.hp=s.shipHP[s.flagship];
 const loss=damageLoss(s,before);
 const gold=retreat?0:win?Math.round(reward*(1+nationBonus(s).bounty)):-Math.min(s.gold,Math.round(reward*.08)),xp=retreat?0:win?180+b.enemyShips.length*35:40;
 s.gold=Math.min(9e12,s.gold+gold);gainExperience(s,xp);if(win){recordStrategyNavalVictory(s,b.strategicEnemyNation??b.enemyNation??'해적');s.wins++;if(b.enemyNation==='해적'||!b.enemyNation)s.pirateVictories++;}s.morale=Math.max(0,s.morale-(win?6:retreat?3:12));
 s.lastBattle={id:b.id,endedAt:now,enemyName:b.enemyName??enemy.name,outcome:retreat?'retreat':win?'win':'loss',chance:b.chance,playerPower:b.playerPower,enemyPower:b.enemyPower,gold,xp,damaged,privateerBonus:b.privateerBonus,equipmentBonus:b.equipmentBonus,odds:b.odds};s.battle=null;
 const cargo=!win&&!retreat?loseCargo(s,.2):{value:0};
 s.lastBattle.insurancePayout=recordLoss(s,retreat?'해전 퇴각':win?'해전 승리':'해전 패배',{...loss,cargo:cargo.value,cash:Math.max(0,-gold)},now,'battle');
 if(win&&b.enemyNation==='해적'){changeReputation(s,b.watersNation,180,'영해 내 해적 격파');if(s.nationality!=='해적'&&!b.reputationProtected)changeReputation(s,'해적',-180,'해적 함대 격파');}
 if(s.voyage?.pausedAt!==undefined){s.voyage.startedAt+=Math.max(0,now-s.voyage.pausedAt);delete s.voyage.pausedAt;}
 s.log=[`${s.day}일 · ${b.enemyName??enemy.name} ${retreat?'교전에서 퇴각':win?'격파':'교전 패배'}. ${gold>=0?'+':''}${gold.toLocaleString()} D · 경험치 +${xp}.`,...s.log].slice(0,40);
}
