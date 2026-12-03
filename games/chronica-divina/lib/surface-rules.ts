import {globeNeighbours} from './surface-globe';
// Shared, serialisable rules. No browser, database, campaign clock or account access.
// Campaign sectors are available to ordinary and sandbox players; PvP remains separate.
export type SurfaceScope='sandbox'|'player'|'multiplayer';
export const surfaceRelease={version:2,city:{sandbox:false,player:false,multiplayer:false},sectors:{sandbox:true,player:true,multiplayer:false}} as const;
export const surfaceEnabled=(scope:SurfaceScope,feature:'city'|'sectors'='sectors')=>surfaceRelease[feature][scope]===true;
export const surfaceModeAllowed=(scope:SurfaceScope,mode:string)=>mode==='auto'||scope!=='multiplayer'&&mode==='manual';
export const GROUND_ROUND_DAYS=2,GROUND_MAX_ROUNDS=36;
export type Terrain='plain'|'forest'|'mountain'|'ruins'|'wastes';
export type SectorSite='city'|'mine'|'farm'|'lab'|'depot'|'outpost';
export type GroundOrder='attack'|'recon'|'fortify'|'resupply'|'move'|'hold'|'reinforce'|'airstrike'|'drop';
export type GroundKind='infantry'|'elite'|'armor';
export const groundKinds:GroundKind[]=['infantry','elite','armor'];
export const groundKindNames:Record<GroundKind,string>={infantry:'보병',elite:'중장갑 보병',armor:'기갑'};
export const sectorKind=(s:Sector):GroundKind=>s.unit??groundKinds[s.id%3];
export const armyKind=(a:GroundArmy):GroundKind=>a.kind??groundKinds[a.id%3];
export function matchup(attacker:GroundKind,defender:GroundKind){return attacker===defender?1:({infantry:'elite',elite:'armor',armor:'infantry'} as const)[attacker]===defender?1.3:.8;}
export type Sector={unit?:GroundKind;id:number;x?:number;y?:number;terrain:Terrain;site:SectorSite;owner:string;strength:number;fort:number;level:number;revealed:boolean};
export type SurfaceBoard={version:1;planet:number;seed:number;controller:string;sectors:Sector[];pacified:boolean;initialSectors?:Sector[];nextRevoltDay?:number;unrest?:{realm:string;protectedUntil:number;airReadyAt:number;airPenaltyUntil:number;lastIncidentId?:number;investments:Record<number,{level:number;fort:number}>};rebellion?:{startedDay:number;nextSpreadDay:number;restored?:boolean;version?:2;id?:number;elapsedMs?:number;nextSpreadMs?:number;attempts?:number;round?:number;nextOrderAt?:number;deployed?:number}};
export type GroundArmy={id:number;sector:number;holding:boolean;kind?:GroundKind};
export type GroundBattle={id:number;actor:string;enemy:string;mode:'manual'|'auto';round:number;rng:number;initialPower:number;power:number;support:number;supply:number;morale:number;status:'active'|'won'|'lost'|'retreated';log:GroundLog[];tacticsBonus?:number;airPower?:number;airReadyRound?:number;airPenaltyRound?:number;earlyRebellion?:boolean;rapidGuaranteed?:boolean;armies?:GroundArmy[]};
export type GroundLog={round:number;kind:GroundOrder|'counter';sector:number;army?:number;from?:number;attacker?:GroundKind;defender?:GroundKind;recovered?:number;won?:boolean;chance?:number;loss:number};
export const terrainDefense:Record<Terrain,number>={plain:1,forest:1.2,mountain:1.4,ruins:1.3,wastes:1.1};
const clamp=(n:number,min:number,max:number)=>Math.max(min,Math.min(max,n));
const random=(battle:{rng:number})=>{battle.rng=(Math.imul(battle.rng,1664525)+1013904223)>>>0;return battle.rng/4294967296;};
export const sectorNeighbours=globeNeighbours;
export function createSurfaceBoard(planet:number,seed:number,controller:string,actor:string,native:boolean,biome:number,defense:number):SurfaceBoard{
 const r={rng:seed>>>0},owned=controller===actor;
 const terrains:Terrain[]=biome===8?['forest','forest','ruins']:biome===9?['ruins','mountain','wastes']:biome===1?['wastes','mountain','plain']:['plain','forest','mountain','ruins','wastes'];
 const sites:SectorSite[]=['city','farm','mine','depot','lab','outpost','mine','farm','depot','outpost','lab','outpost'];
 const sectors=sites.map((site,id):Sector=>({id,site,terrain:id===0?'plain':terrains[Math.floor(random(r)*terrains.length)],owner:owned&&id<4?actor:controller==='neutral'?(native?'native':'outpost'):owned?'outpost':controller,strength:Math.round((id===11?52:id===5||id===9?38:22)+Math.min(60,defense/15)+random(r)*14),fort:id===11?2:id===5||id===9?1:0,level:owned&&id<4?1:0,revealed:id<4||id===4}));
 return {version:1,planet,seed:seed>>>0,controller,sectors,pacified:false};
}
export function connectedSectors(board:SurfaceBoard,actor:string){
 const connected=new Set<number>();if(board.sectors[0]?.owner!==actor)return connected;const queue=[0];connected.add(0);
 for(let i=0;i<queue.length;i++)for(const n of sectorNeighbours(queue[i]))if(board.sectors[n].owner===actor&&!connected.has(n)){connected.add(n);queue.push(n);}
 return connected;
}
export function groundTargets(board:SurfaceBoard,actor:string){const supplied=connectedSectors(board,actor);return board.sectors.filter(s=>s.owner!==actor&&sectorNeighbours(s.id).some(id=>supplied.has(id))).map(s=>s.id);}
// Lazy, pure compatibility view for v26 saves. Persist locations on the next
// order without changing ownership, casualties, round number, clock or RNG.
export function groundArmies(board:SurfaceBoard,battle:GroundBattle):GroundArmy[]{
 if(battle.armies)return battle.armies;
 const home=board.sectors.filter(s=>s.owner===battle.actor).map(s=>s.id);
 return [0,1,2].map(id=>({id,sector:home[id]??home[0]??0,holding:false}));
}
export function armyTargets(board:SurfaceBoard,battle:GroundBattle,armyId=0){const army=groundArmies(board,battle).find(a=>a.id===armyId);if(!army||army.sector<0)return[];return sectorNeighbours(army.sector).filter(id=>board.sectors[id].owner!==battle.actor);}
export function armyMoves(board:SurfaceBoard,battle:GroundBattle,armyId=0){const army=groundArmies(board,battle).find(a=>a.id===armyId);return !army||army.sector<0?[]:sectorNeighbours(army.sector).filter(id=>board.sectors[id].owner===battle.actor);}
export function groundChance(board:SurfaceBoard,battle:GroundBattle,target:number,armyId=0,air=false){
 const sector=board.sectors[target];if(!sector)return 0;
 const armies=groundArmies(board,battle),army=armies.find(a=>a.id===armyId);if(!army||army.sector<0)return 0;
 const connected=connectedSectors(board,battle.actor),cutoff=connected.has(army.sector)?1:.5;
 const supporting=armies.filter(a=>a.id!==armyId&&a.sector>=0&&(a.sector===army.sector||sectorNeighbours(target).includes(a.sector))).length;
 const supply=(.45+.55*battle.supply/100)*cutoff,morale=.6+.4*battle.morale/100;
 const detachment=battle.power*(.5+supporting*.12),support=Math.min(battle.support,detachment*.4);
 const airSupport=air?Math.min(battle.airPower??0,battle.initialPower*.8):0;
 const attack=(detachment+support+airSupport)*supply*morale*matchup(armyKind(army),sectorKind(sector))*(1+(battle.tacticsBonus??0))*(battle.airPenaltyRound===battle.round?.9:1),defense=sector.strength*terrainDefense[sector.terrain]*(1+sector.fort*.18);
 return clamp(attack**1.25/(attack**1.25+Math.max(1,defense)**1.25),.05,.95);
}
function reveal(board:SurfaceBoard,id:number){board.sectors[id].revealed=true;for(const n of sectorNeighbours(id))board.sectors[n].revealed=true;}
export function autoGroundOrder(board:SurfaceBoard,battle:GroundBattle):{order:GroundOrder;target:number;army:number}{
 const armies=groundArmies(board,battle).filter(a=>a.sector>=0),supplied=connectedSectors(board,battle.actor);
 const first=armies.find(a=>supplied.has(a.sector))??armies[0];
 if(!first)return{order:'hold',target:0,army:0};
 if(battle.supply<30&&supplied.has(first.sector))return{order:'resupply',target:first.sector,army:first.id};
 const options=armies.flatMap(a=>armyTargets(board,battle,a.id).map(target=>({order:'attack' as const,target,army:a.id,score:groundChance(board,battle,target,a.id)+(board.sectors[target].site==='depot'&&battle.supply<65?.45:0)+(target===11?.3:0)})));
 options.sort((a,b)=>b.score-a.score||a.army-b.army||a.target-b.target);if(options.length)return options[0];
 // March one adjacent friendly sector towards a frontier. No remote attacks or
 // automatic teleports: the same orders are used by manual and automatic play.
 for(const army of armies){const queue=[[army.sector]],seen=new Set([army.sector]);for(let i=0;i<queue.length;i++){const path=queue[i],last=path[path.length-1];if(path.length>1&&sectorNeighbours(last).some(n=>board.sectors[n].owner!==battle.actor))return{order:'move',target:path[1],army:army.id};for(const n of sectorNeighbours(last))if(board.sectors[n].owner===battle.actor&&!seen.has(n)){seen.add(n);queue.push([...path,n]);}}}
 return{order:'hold',target:first.sector,army:first.id};
}
export function resolveGroundRound(board:SurfaceBoard,battle:GroundBattle,order:GroundOrder,target:number,expectedRound:number,scope:SurfaceScope='sandbox',armyId?:number){
 if(battle.status!=='active'||battle.round!==expectedRound)throw Error('섹터전 명령이 만료됐습니다. 최신 전황을 확인하세요.');
 if(!surfaceModeAllowed(scope,battle.mode))throw Error('멀티플레이 섹터전은 자동 진행만 가능합니다.');
 if(!['attack','recon','fortify','resupply','move','hold','reinforce','airstrike','drop'].includes(order)||!Number.isInteger(target)||!board.sectors[target])throw Error('유효한 섹터 명령을 선택하세요.');
 const armies=groundArmies(board,battle),sector=board.sectors[target],connected=connectedSectors(board,battle.actor);
 // Requests saved by the previous client had no army ID; pick a legal nearby
 // detachment for those requests, while all new UI orders carry explicit IDs.
 const chosen=armyId??armies.find(a=>['attack','recon'].includes(order)?armyTargets(board,battle,a.id).includes(target):order==='move'?armyMoves(board,battle,a.id).includes(target):a.sector===target)?.id??0;
 const army=armies.find(a=>a.id===chosen);if(!army||army.sector<0)throw Error('이동 가능한 부대를 선택하세요.');
 if(['attack','recon'].includes(order)&&!armyTargets(board,battle,chosen).includes(target))throw Error('부대와 인접한 적성 섹터를 선택하세요.');
 if(order==='move'&&!armyMoves(board,battle,chosen).includes(target))throw Error('부대와 인접한 아군 섹터를 선택하세요.');
 if(['fortify','resupply','hold','reinforce'].includes(order)&&army.sector!==target)throw Error('선택한 부대가 주둔한 섹터에서 명령하세요.');
 if(order==='fortify'&&(!connected.has(target)||sector.fort>=3))throw Error('보급 중인 아군 섹터를 선택하세요. 요새화는 3단계까지입니다.');
 if(order==='resupply'&&!connected.has(target))throw Error('재보급에는 상륙 거점까지 연결된 보급로가 필요합니다.');
 if(['airstrike','drop'].includes(order)&&sector.owner===battle.actor)throw Error('적성 섹터를 선택하세요.');
 if(order==='airstrike'&&(!(battle.airPower!>0)||(battle.airReadyRound??0)>battle.round))throw Error('공중 지원은 궤도 공군이 필요하며 사용 다음 턴에는 재정비합니다.');
 if(order==='drop'&&!battle.earlyRebellion)throw Error('궤도 신속 강하는 초기 반란 진압에만 사용할 수 있습니다.');
 battle.armies=armies;const from=army.sector;let loss=0,won:boolean|undefined,chance:number|undefined;
 if(['attack','airstrike','drop'].includes(order)){
  chance=order==='drop'?.99:groundChance(board,battle,target,chosen,order==='airstrike');if(battle.earlyRebellion&&['airstrike','drop'].includes(order))chance=battle.rapidGuaranteed?1:.99;won=random(battle)<chance;loss=Math.min(battle.power,Math.max(1,battle.power*(won?.035:.085)+sector.strength*(won?.025:.05)));
  if(order==='airstrike'){battle.airReadyRound=battle.round+2;battle.airPenaltyRound=battle.round+1;}
  battle.power=Math.max(0,battle.power-loss);battle.supply=Math.max(0,battle.supply-12);battle.morale=clamp(battle.morale+(won?5:-9),0,100);army.holding=false;
  if(won){sector.owner=battle.actor;sector.strength=0;army.sector=target;if(sector.site==='depot')battle.supply=Math.min(100,battle.supply+32);}
  else sector.strength=Math.max(8,Math.round(sector.strength*.83));reveal(board,target);
 }else if(order==='move'){army.sector=target;army.holding=false;battle.supply=Math.max(0,battle.supply-3);reveal(board,target);}
 else if(order==='hold'){army.holding=true;battle.morale=Math.min(100,battle.morale+3);}
 else if(order==='recon'){reveal(board,target);for(const n of sectorNeighbours(target))reveal(board,n);battle.supply=Math.max(0,battle.supply-4);}
 else if(order==='fortify'){sector.fort++;army.holding=true;battle.supply=Math.max(0,battle.supply-8);battle.morale=Math.min(100,battle.morale+5);}
 else if(order==='reinforce'){battle.supply=Math.max(0,battle.supply-5);battle.morale=Math.min(100,battle.morale+5);}
 else {battle.supply=Math.min(100,battle.supply+45);battle.morale=Math.min(100,battle.morale+8);}
 const resting=armies.filter(a=>a.holding&&a.sector>=0&&connectedSectors(board,battle.actor).has(a.sector)).length;
 const recovered=Math.min(battle.initialPower-battle.power,battle.initialPower*.006*resting);battle.power+=Math.max(0,recovered);battle.morale=Math.min(100,battle.morale+resting);
 battle.round++;battle.log.unshift({round:battle.round,kind:order,sector:target,army:chosen,from,attacker:armyKind(army),defender:sectorKind(sector),won,chance,loss:Math.round(loss),recovered:Math.round(recovered)});
 const supplied=connectedSectors(board,battle.actor);
 if(board.sectors.every(s=>s.owner===battle.actor))battle.status='won';
 if(battle.status==='active'&&battle.round%2===0){
  const borders=board.sectors.filter(s=>s.id!==0&&s.owner===battle.actor&&sectorNeighbours(s.id).some(n=>board.sectors[n].owner!==battle.actor));
  if(borders.length&&random(battle)<.48){const defended=borders[Math.floor(random(battle)*borders.length)],guards=armies.filter(a=>a.sector===defended.id),hold=clamp(.4+battle.power/Math.max(1,battle.initialPower)*.2+defended.fort*.07+guards.reduce((n,a)=>n+(a.holding?.18:.08),0),.2,.95),held=random(battle)<hold;
   let counterLoss=0;if(!held){defended.owner=battle.enemy;defended.strength=26;defended.revealed=true;battle.morale=Math.max(0,battle.morale-8);for(const unit of guards){unit.sector=sectorNeighbours(defended.id).find(n=>board.sectors[n].owner===battle.actor)??-1;unit.holding=false;counterLoss+=battle.power*(unit.sector<0?.18:.035);}battle.power=Math.max(0,battle.power-counterLoss);}
   battle.log.unshift({round:battle.round,kind:'counter',sector:defended.id,attacker:sectorKind(board.sectors.find(s=>s.owner!==battle.actor&&sectorNeighbours(defended.id).includes(s.id))??defended),defender:guards[0]?armyKind(guards[0]):'infantry',won:held,chance:hold,loss:Math.round(counterLoss)});
  }
 }
 if(battle.status!=='won'&&(battle.power<=battle.initialPower*.14||battle.morale<=12||battle.round>=GROUND_MAX_ROUNDS||armies.every(a=>a.sector<0)))battle.status='lost';
 battle.log=battle.log.slice(0,20);return battle;
}
// Future room adapter: automatic orders only, same engine and expected-round guard.
// Deliberately not wired to the current PvP endpoint or enabled release flag.
export function resolveMultiplayerGroundRound(board:SurfaceBoard,battle:GroundBattle,expectedRound:number){
 if(battle.mode!=='auto')throw Error('멀티플레이 섹터전은 자동 진행만 가능합니다.');
 const next=autoGroundOrder(board,battle);return resolveGroundRound(board,battle,next.order,next.target,expectedRound,'multiplayer',next.army);
}
