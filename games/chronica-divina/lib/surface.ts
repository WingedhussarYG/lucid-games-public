import {galaxyOf,galaxyDistance} from './galaxy-data';
import {ensureRebellions,rebellionClock,rebellionIsEarly,RAPID_TURN_MS,captureSectorInvestments,restoreSectorInvestment,completePacification,suppressSectorRebellion,type RebellionSystem} from './surface-rebellion';
import type {State,Action} from './engine';
import {spend,note,needLocal,defense,claimCost,rng} from './engine';
import {DAY_MS} from './cosmos';
import {realmId,usableWorld,requireUsable,recordAttack,worldBiome,worldModifiers} from './frontier';
import {raceStat,requireExpansion,recordExpansion} from './polity';
import {activeFleet,fleetStats} from './operations';
import {troopTypes,investmentTier,type TroopKey} from './frontier-data';
import {createSurfaceBoard,connectedSectors,groundArmies,armyKind,sectorNeighbours,autoGroundOrder,resolveGroundRound,surfaceEnabled,GROUND_ROUND_DAYS,type SurfaceBoard,type GroundBattle,type GroundOrder} from './surface-rules';

export type LandingForce={garrison:number;troops:Record<TroopKey,number>};
const forceBase=(force:LandingForce)=>force.garrison*.6+troopTypes.reduce((n,t)=>n+force.troops[t.key]*t.power,0);
function remainingForce(op:SurfaceOperation){
 const ratio=Math.max(0,Math.min(1,op.battle.power/op.battle.initialPower));
 return op.remaining??={garrison:op.deployment.garrison*ratio,troops:Object.fromEntries(troopTypes.map(t=>[t.key,op.deployment.troops[t.key]*ratio])) as Record<TroopKey,number>};
}
export function hasReinforcements(s:State,op:SurfaceOperation){
 const w=s.worlds[op.source];if(w?.owner!==0||!usableWorld(s,op.source)||!w.buildings.shield)return false;
 const ratio=Math.max(0,Math.min(1,op.battle.power/op.battle.initialPower)),r=op.remaining??{garrison:op.deployment.garrison*ratio,troops:Object.fromEntries(troopTypes.map(t=>[t.key,op.deployment.troops[t.key]*ratio])) as Record<TroopKey,number>};
 return w.garrison>=1&&op.deployment.garrison-r.garrison>=1||troopTypes.some(t=>t.key!=='air'&&w.troops[t.key]>=1&&op.deployment.troops[t.key]-r.troops[t.key]>=1);
}
function prepareGroundSupport(s:State,op:SurfaceOperation,board:SurfaceBoard){
 const home=s.worlds[op.source];op.battle.tacticsBonus=surfaceTactics(s,op.planet,op.source);
 op.battle.airPower=home?.owner===0&&home.buildings.shield>0&&usableWorld(s,op.source)?home.troops.air*140:0;
 op.battle.earlyRebellion=rebellionIsEarly(board);op.battle.rapidGuaranteed=(board.rebellion?.attempts??0)>0;
}
function runGroundOrder(s:State,op:SurfaceOperation,board:SurfaceBoard,order:GroundOrder,target:number,army?:number){
 prepareGroundSupport(s,op,board);const remaining=remainingForce(op),before=op.battle.power;
 if(order==='reinforce'){
  const unit=groundArmies(board,op.battle).find(a=>a.id===(army??0));
  if(!unit||unit.sector!==target||!connectedSectors(board,op.actor).has(target)||!hasReinforcements(s,op))throw Error('보급로와 궤도 방어망의 잔여 지상 병력이 필요합니다.');
  const home=s.worlds[op.source],old=forceBase(remaining),count=Math.min(100,Math.floor(home.garrison),Math.floor(op.deployment.garrison-remaining.garrison));
  home.garrison-=Math.max(0,count);remaining.garrison+=Math.max(0,count);
  for(const t of troopTypes)if(t.key!=='air'){const n=Math.min(1,home.troops[t.key],Math.floor(op.deployment.troops[t.key]-remaining.troops[t.key]));home.troops[t.key]-=Math.max(0,n);remaining.troops[t.key]+=Math.max(0,n);}
  op.battle.power=Math.min(op.battle.initialPower,before+(forceBase(remaining)-old)*op.battle.initialPower/Math.max(1,forceBase(op.deployment)));
 }
 if(order==='drop'){
  const home=s.worlds[op.source];if(!op.battle.earlyRebellion||home.owner!==0||!home.buildings.shield||!usableWorld(s,op.source)||home.garrison<20)throw Error('초기 반란 진압에는 궤도 방어망의 주둔군 20명이 필요합니다.');
  home.garrison-=20;op.deployment.garrison+=20;remaining.garrison+=20;op.battle.initialPower+=12;op.battle.power+=12;
 }
 const prior=op.battle.power,ownedBefore=new Set(board.sectors.filter(t=>t.owner===op.actor).map(t=>t.id));captureSectorInvestments(board,op.actor);
 resolveGroundRound(board,op.battle,order,target,op.battle.round,s.sandbox?'sandbox':'player',army);
 if(op.battle.earlyRebellion&&board.rebellion&&['airstrike','drop'].includes(order)){
  const active=rebellionClock(s)?.activeMs??0;board.rebellion.attempts=(board.rebellion.attempts??0)+1;board.rebellion.nextOrderAt=active+RAPID_TURN_MS;
  if(order==='airstrike'&&op.source===op.planet&&board.unrest){board.unrest.airReadyAt=active+2*RAPID_TURN_MS;board.unrest.airPenaltyUntil=active+2*RAPID_TURN_MS;}
 }
 for(const t of board.sectors){if(t.owner===op.actor&&!ownedBefore.has(t.id))restoreSectorInvestment(board,t);else if(t.owner!==op.actor&&ownedBefore.has(t.id)&&board.rebellion)t.fort=0;}
 captureSectorInvestments(board,op.actor);
 const delta=op.battle.power-prior;
 if(delta<0){const ratio=Math.max(0,op.battle.power/Math.max(1,prior));remaining.garrison*=ratio;for(const t of troopTypes)remaining.troops[t.key]*=ratio;}
 else if(delta>0){const missing=Math.max(1,op.battle.initialPower-prior),fraction=Math.min(1,delta/missing);remaining.garrison+=(op.deployment.garrison-remaining.garrison)*fraction;for(const t of troopTypes)remaining.troops[t.key]+=(op.deployment.troops[t.key]-remaining.troops[t.key])*fraction;}
}
export type SurfaceOperation={planet:number;actor:string;defender:string;source:number;fleet:number;deployment:LandingForce;remaining?:LandingForce;battle:GroundBattle;nextDay:number;clock?:{previousPaused:boolean;fraction:number;accountedAt:number}};
export type SurfaceReport={planet:number;day:number;actor:string;status:GroundBattle['status'];rounds:number;survival:number;log:GroundBattle['log']};
export type SurfaceState={version:1;rebellions?:RebellionSystem;wallOffset?:number;boards:Record<number,SurfaceBoard>;nextId:number;operation:SurfaceOperation|null;reports:SurfaceReport[]};
const available=(s:State)=>surfaceEnabled(s.multiplayer?'multiplayer':s.sandbox?'sandbox':'player');
const ensure=(s:State)=>s.surface??={version:1,boards:{},nextId:1,operation:null,reports:[]};
export function surfaceBoard(s:State,p:number){const board=s.surface?.boards[p];return board?.controller===realmId(s,s.worlds[p]?.owner??-1)?board:undefined;}
export function surfaceControl(s:State,p:number){
 const board=available(s)?surfaceBoard(s,p):undefined,actor=s.activeRealm;
 const tracked=available(s)&&(s.worlds[p]?.owner===0||s.surface?.operation?.planet===p);
 const held=tracked?(board?board.sectors.filter(t=>t.owner===actor).length:4):12;
 const ratio=held/12,full=held===12;
 return {held,total:12,ratio,full,developmentLimit:Math.max(1,Math.ceil(8*ratio)),facilityLimit:Math.max(1,Math.ceil(3*ratio)),tax:ratio*(1+.25*ratio),resources:ratio,populationDefense:ratio*(1+2*ratio)};
}
export function surfaceBonuses(s:State,p:number){
 const board=available(s)?surfaceBoard(s,p):undefined;if(!board||s.worlds[p]?.owner!==0)return{production:0,defense:0};
 const owned=board.sectors.filter(t=>t.owner===s.activeRealm);
 return{production:Math.min(.18,owned.reduce((n,t)=>n+t.level*.005,0)),defense:Math.min(.2,owned.reduce((n,t)=>n+t.fort*.008+t.level*.003,0))};
}
export function surfaceTactics(s:State,p:number,source:number){
 const local=s.worlds[p],home=s.worlds[source],facility=(w:typeof local)=>w.buildings.shield*.04+w.buildings.government*.03+w.buildings.office*.025;
 return Math.min(.85,facility(home)+(local.owner===0&&p!==source?facility(local):0)+investmentTier(local.investments?.[s.activeRealm]??0)*.04+(local.owner===0?Math.min(8,local.investment)*.01:0));
}
export function landingPreview(s:State,source:number,percentage=50):LandingForce&{power:number;cost:number}{
 const w=s.worlds[source],fraction=percentage/100;
 const garrison=Math.floor((w?.garrison??0)*fraction),troops=Object.fromEntries(troopTypes.map(t=>[t.key,t.key==='air'?0:Math.floor((w?.troops[t.key]??0)*fraction)])) as Record<TroopKey,number>;
 const base=garrison*.6+troopTypes.reduce((n,t)=>n+troops[t.key]*t.power,0);
 const mod=w?worldModifiers(s,source).troops:1;
 return{garrison,troops,power:Math.round(base*(1+s.tech.arms*.1)*mod*(.75+raceStat(s,'combat')/400)),cost:1200+Math.round(base*.5)};
}
function freeze(s:State,op:SurfaceOperation,now:number){op.clock={previousPaused:s.paused,fraction:s.paused?s.pausedFraction??0:Math.max(0,Math.min(.999999,(now-s.lastAt)/DAY_MS)),accountedAt:now};s.paused=true;s.pausedFraction=op.clock.fraction;s.lastAt=now;}
// All absolute timers move together. This runs before presenceTick and also after
// reconnect, so a manual battle cannot consume an offline rebellion deadline.
export function surfaceClock(s:State,now:number){
 const op=s.surface?.operation;if(!available(s)||op?.battle.mode!=='manual'||!op.clock)return false;
 const dt=Math.max(0,now-op.clock.accountedAt);if(dt){
  for(const profile of [s,...Object.values(s.realmStates)]){for(const market of Object.values(profile.markets??{}))market.expires+=dt;for(const visits of Object.values(profile.loungeVisits??{}))visits.expiresAt+=dt;}
  for(const world of s.worlds)if(world.rebellion)world.rebellion.deadline+=dt;
  for(const key of Object.keys(s.diplomaticCooldowns))s.diplomaticCooldowns[key]+=dt;
  s.lastRevoltCheck+=dt;s.surface!.wallOffset=(s.surface!.wallOffset??0)+dt;op.clock.accountedAt=now;
 }
 s.lastPresence=now;s.bountyEpoch=Math.floor((now-(s.surface!.wallOffset??0))/600000);s.lastAt=now;s.paused=true;return true;
}
function releaseClock(s:State,op:SurfaceOperation,now:number,resume=false){if(!op.clock)return;surfaceClock(s,now);s.paused=resume?false:op.clock.previousPaused;s.lastAt=now-op.clock.fraction*DAY_MS;if(s.paused)s.pausedFraction=op.clock.fraction;else delete s.pausedFraction;delete op.clock;}
function finish(s:State,now:number){
 const data=s.surface!,op=data.operation!;if(op.battle.status==='active')return;
 const board=data.boards[op.planet],w=s.worlds[op.planet],survival=Math.max(0,Math.min(1,op.battle.power/op.battle.initialPower));
 if(op.battle.status==='won'){
  if(w.owner!==0){recordExpansion(s);w.owner=0;w.garrison=0;w.troops={infantry:0,elite:0,armor:0,air:0};w.stability=65;w.investment=3;if(op.defender!=='neutral'&&s.race!==14)for(const key of Object.keys(w.buildings) as (keyof typeof w.buildings)[])w.buildings[key]=Math.max(0,w.buildings[key]-1);}
  w.native=null;board.controller=op.actor;completePacification(s,board);
  s.xp+=200;note(s,'섹터전 승리. 지휘 거점을 확보하고 행성 개발을 개방했습니다.','success');
 }else note(s,op.battle.status==='lost'?'섹터전 패배. 생존 병력이 철수했습니다.':'섹터전 중단. 생존 병력이 철수했습니다.','danger');
 const survivors=op.remaining??{garrison:op.deployment.garrison*survival,troops:Object.fromEntries(troopTypes.map(t=>[t.key,op.deployment.troops[t.key]*survival])) as Record<TroopKey,number>};
 const candidates=[op.planet,op.source,...s.worlds.map((_,p)=>p)],home=candidates.find(p=>s.worlds[p]?.owner===0&&usableWorld(s,p)&&s.worlds[p].buildings.shield>0);
 let refund=0,alloyRefund=0;
 const dest=home===undefined?null:s.worlds[home],garrison=Math.floor(survivors.garrison),accepted=dest?Math.min(garrison,Math.max(0,800-dest.garrison)):0;
 if(dest)dest.garrison+=accepted;refund+=(garrison-accepted)*5;
 for(const t of troopTypes){const returning=Math.floor(survivors.troops[t.key]+1e-8),accepted=dest?Math.min(returning,Math.max(0,t.cap-dest.troops[t.key])):0;if(dest)dest.troops[t.key]+=accepted;refund+=(returning-accepted)*t.cost*.5;alloyRefund+=(returning-accepted)*t.alloy*.5;}
 if(refund||alloyRefund){s.credits+=Math.floor(refund);s.alloy+=Math.floor(alloyRefund);note(s,`궤도 주둔 한도 초과 생존 병력 소집 해제 · ${Math.floor(refund)} Cr / 합금 ${Math.floor(alloyRefund)} 환급.`,'colony');}
 const fleet=s.fleets.find(f=>f.id===op.fleet);if(fleet){const damage=Math.round(fleetStats(s,fleet).hp*(1-survival)*.12);fleet.hp=Math.max(1,fleet.hp-damage);if(fleet.id===s.activeFleet)s.hp=fleet.hp;}
 releaseClock(s,op,now);data.reports.unshift({planet:op.planet,actor:op.actor,day:s.day,status:op.battle.status,rounds:op.battle.round,survival,log:op.battle.log});data.reports=data.reports.slice(0,8);data.operation=null;
}
export function surfaceTick(s:State){
 const op=s.surface?.operation;if(!available(s)||!op||op.battle.mode!=='auto'||op.actor!==s.activeRealm)return;
 if(s.controlLost||realmId(s,s.worlds[op.planet].owner)!==op.defender||!usableWorld(s,op.planet)||!s.worlds.some(w=>w.owner===0)){op.battle.status='retreated';finish(s,s.lastAt);return;}
 if(s.day<op.nextDay)return;op.nextDay+=GROUND_ROUND_DAYS;
 const board=s.surface!.boards[op.planet];prepareGroundSupport(s,op,board);let order=autoGroundOrder(board,op.battle);
 if(op.battle.power<op.battle.initialPower*.6&&hasReinforcements(s,op)){const a=groundArmies(board,op.battle).find(a=>a.sector>=0&&connectedSectors(board,op.actor).has(a.sector));if(a)order={order:'reinforce',target:a.sector,army:a.id};}
 else if((op.battle.airPower??0)>0&&(op.battle.airReadyRound??0)<=op.battle.round){const target=board.sectors.find(t=>t.owner!==op.actor);if(order.order==='attack'||op.battle.earlyRebellion&&target)order={...order,order:'airstrike',target:op.battle.earlyRebellion?target!.id:order.target};}
 runGroundOrder(s,op,board,order.order,order.target,order.army);finish(s,s.lastAt);
}
export function surfaceGuard(s:State,a:Action){
 if(a.type.startsWith('sector')&&!available(s))throw Error('이 플레이 모드에서는 행성 섹터전을 사용할 수 없습니다.');
 const op=s.surface?.operation;if(!available(s)||!op)return;
 if(op.battle.mode==='manual'&&!a.type.startsWith('sector')&&!['renameNation','dismissOutcome','devPauseAI'].includes(a.type))throw Error('수동 섹터전을 자동으로 전환하거나 철수한 뒤 실행하세요.');
 if(['devControlFaction','devTeleport','devRestore','devFinish','devClaim','devSeverHiveCore','devGrantShip','travel','reroute','warp','shortWarp','switchFleet','switchShip','createFleet','dispatch','dispatchAdjust','explore','attack','invade','claim','clearNatives','fireSuper','annex','subjugate','diplomacy','buildShip','buyShip','transferShip','sellShip','scrapShip','flagship','escort','equipModule','removeModule','defendIncursion','redeployDefense','castMagic','trainTroop','reinforce'].includes(a.type))throw Error('상륙 작전을 마치거나 철수한 뒤 함대·영토 명령을 실행하세요.');
}
function validOperation(s:State,a:Action){const op=s.surface?.operation;if(!op||op.actor!==s.activeRealm||op.planet!==a.target||op.battle.id!==a.operation||a.round===undefined||a.round>op.battle.round||(a.type==='sectorOrder'&&op.battle.round!==a.round))throw Error('섹터전 명령이 만료됐습니다. 최신 전황을 확인하세요.');return op;}
export function surfaceAction(s:State,a:Action,now:number){const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 if(!a.type.startsWith('sector'))return false;
 if(!available(s))throw Error('이 플레이 모드에서는 행성 섹터전을 사용할 수 없습니다.');
 const p=a.target??s.planet,w=s.worlds[p];if(!w)throw Error('행성이 없습니다.');
 const data=ensure(s);ensureRebellions(s,now);
 if(a.type==='sectorSurvey'){
  requireUsable(s,p);if(!w.surveyed)throw Error('성계를 먼저 탐사하세요.');if(data.operation)throw Error('진행 중인 상륙 작전을 먼저 완료하세요.');if(surfaceBoard(s,p))throw Error('이미 섹터 지도를 확보했습니다.');
  spend(s,{credits:150,science:25});const seed=(Math.imul(p+1,2654435761)^Math.imul(s.emigrations+1,2246822519))>>>0;
  data.boards[p]=createSurfaceBoard(p,seed,realmId(s,w.owner),s.activeRealm,!!w.native,worldBiome(s,p),defense(s,p));note(s,'행성 섹터 지도를 확보했습니다.','colony');return true;
 }
 const board=surfaceBoard(s,p);if(!board)throw Error('섹터 지도를 먼저 확보하세요.');
 if(a.type==='sectorSuppress'){suppressSectorRebellion(s,board,a);return true;}
 if(a.type==='sectorStart'){
  if(data.operation)throw Error('진행 중인 상륙 작전을 먼저 완료하세요.');needLocal(s,p);requireUsable(s,p);if(board.pacified&&w.owner===0)throw Error('이미 확보한 행성입니다. 섹터를 개발하세요.');
  const fleet=activeFleet(s);if(fleet.dispatch||s.expedition?.fleet===fleet.id||s.shipyard.some(j=>j.fleet===fleet.id)||s.hostiles.some(h=>h.planet===p)||s.invasions.some(i=>i.planet===p))throw Error('궤도 위협과 진행 중인 함대 임무를 먼저 정리하세요.');
  if(w.owner>0&&s.diplomacy[w.owner-1].treaty!=='war')throw Error('적성국 행성 강습에는 전쟁 선포가 필요합니다.');
  if(w.owner!==0)requireExpansion(s);
  const source=a.source??s.capital,percentage=a.amount??50;if(![25,50,75,100].includes(percentage)||!s.worlds[source]||s.worlds[source].owner!==0||!usableWorld(s,source))throw Error('지배 행성과 투입 병력 비율을 선택하세요.');
  const force=landingPreview(s,source,percentage);if(force.garrison<20&&Object.values(force.troops).every(n=>!n))throw Error('주둔군 또는 전문 지상 부대를 먼저 준비하세요.');
  if(a.mode!=='auto'&&a.mode!=='manual')throw Error('수동 또는 자동 진행을 선택하세요.');
  const distance=starDistance(planets[source].system,planets[p].system),claim=w.owner===0?{credits:0,influence:0}:claimCost(s,p);spend(s,{credits:force.cost+distance*8+(claim.credits??0),alloy:120,influence:15+(claim.influence??0)});
  s.worlds[source].garrison-=force.garrison;for(const t of troopTypes)s.worlds[source].troops[t.key]-=force.troops[t.key];
  board.initialSectors??=structuredClone(board.sectors);captureSectorInvestments(board,s.activeRealm);
  recordAttack(s,w.owner);board.sectors[0].owner=s.activeRealm;board.sectors[0].revealed=true;for(const t of board.sectors)if(t.owner===s.activeRealm)t.revealed=true;
  const op:SurfaceOperation={planet:p,actor:s.activeRealm,defender:realmId(s,w.owner),source,fleet:fleet.id,deployment:{garrison:force.garrison,troops:force.troops},remaining:{garrison:force.garrison,troops:{...force.troops}},nextDay:s.day+GROUND_ROUND_DAYS,battle:{id:data.nextId++,actor:s.activeRealm,enemy:board.controller==='neutral'?(w.native?'native':'outpost'):board.controller===s.activeRealm?'outpost':board.controller,mode:a.mode,round:0,rng:Math.floor(rng(s)*4294967296),initialPower:force.power,power:force.power,support:fleet.planet===p?fleetStats(s,fleet).power*.18:0,supply:100,morale:100,status:'active',log:[]}};
  op.battle.armies=groundArmies(board,op.battle).map((a,i)=>({...a,kind:i===2&&force.troops.armor>0?'armor':i>0&&force.troops.elite>0?'elite':'infantry'}));prepareGroundSupport(s,op,board);
  const active=data.rebellions?.realms[s.activeRealm]?.activeMs??0;if(board.unrest&&source===p){op.battle.airReadyRound=Math.max(0,Math.ceil((board.unrest.airReadyAt-active)/(GROUND_ROUND_DAYS*DAY_MS)));if(board.unrest.airPenaltyUntil>active)op.battle.airPenaltyRound=0;}
  data.operation=op;if(a.mode==='manual')freeze(s,op,now);else{s.paused=false;s.lastAt=now;delete s.pausedFraction;}
  note(s,'상륙 작전 개시. 병력이 출발 행성에서 차출되었습니다.','mission');return true;
 }
 if(a.type==='sectorDevelop'){
  requireUsable(s,p);const sector=board.sectors[a.sector??-1];if(w.owner!==0||!sector||sector.owner!==s.activeRealm||!connectedSectors(board,s.activeRealm).has(sector.id)||sector.level>=3)throw Error('확보한 아군 섹터만 3단계까지 개발할 수 있습니다.');
  spend(s,{credits:500*(sector.level+1),alloy:60*(sector.level+1)});sector.level++;if(['outpost','depot'].includes(sector.site))sector.fort=Math.min(3,sector.fort+1);captureSectorInvestments(board,s.activeRealm);note(s,'섹터 개발 완료. 행성 생산과 지상 방어가 강화됩니다.','colony');return true;
 }
 const op=validOperation(s,a);
 if(a.type==='sectorMode'){
  if(!['manual','auto'].includes(a.mode??'')||op.battle.mode===a.mode)throw Error('다른 진행 모드를 선택하세요.');
  if(a.mode==='auto'){releaseClock(s,op,now,true);op.battle.mode='auto';}else{op.battle.mode='manual';freeze(s,op,now);}
  note(s,a.mode==='auto'?'섹터전 자동 진행. 2일마다 명령을 처리합니다.':'섹터전 수동 진행. 은하 시간이 정지됩니다.');return true;
 }
 if(a.type==='sectorRetreat'){op.battle.status='retreated';finish(s,now);return true;}
 if(a.type==='sectorOrder'){
  if(op.battle.mode!=='manual')throw Error('수동 진행으로 전환한 뒤 명령하세요.');
  const order=a.key as GroundOrder;
  if(order==='fortify'||order==='resupply')spend(s,{credits:order==='fortify'?180:120,alloy:order==='fortify'?25:10});
  runGroundOrder(s,op,board,order,a.sector??0,a.army);op.nextDay=s.day+GROUND_ROUND_DAYS;
  if(op.battle.status==='active')note(s,'섹터전 명령과 적의 대응을 처리했습니다.','mission');finish(s,now);return true;
 }
 throw Error('유효한 섹터 명령을 선택하세요.');
}
