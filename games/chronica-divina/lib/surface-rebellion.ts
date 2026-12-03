import {galaxyOf} from './galaxy-data';
import type {State,Action} from './engine';
import {note,defense} from './engine';
import {DAY_MS} from './cosmos';
import {usableWorld,worldBiome,ensureMarket} from './frontier';
import {createSurfaceBoard,sectorNeighbours,type SurfaceBoard,type Sector} from './surface-rules';

export const REVOLT_INTERVAL_MS=20*DAY_MS,REVOLT_CHANCE=.1,SPREAD_MS=60*DAY_MS;
export const COUNTRY_PROTECTION_MS=40*DAY_MS,PLANET_PROTECTION_MS=120*DAY_MS,RAPID_TURN_MS=2*DAY_MS;
export type RebellionRealm={activeMs:number;checkMs:number;protectedUntil:number;rng:number};
export type RebellionSystem={version:2;clockAt:number;clockRealm:string;nextId:number;realms:Record<string,RebellionRealm>};
export type ActivityStep={delta:number;from:number;blockedPlanet?:number};
const seedFor=(seed:number,id:string)=>{for(const c of id)seed=(Math.imul(seed,31)+c.charCodeAt(0))>>>0;return seed||1;};
const rollRealm=(r:RebellionRealm)=>{r.rng=(Math.imul(r.rng,1664525)+1013904223)>>>0;return r.rng/4294967296;};
export const rebellionClock=(s:State)=>s.surface?.rebellions?.realms[s.activeRealm];
export const rebellionIsEarly=(board:SurfaceBoard)=>!!board.rebellion&&!board.rebellion.restored&&(board.rebellion.elapsedMs??0)<SPREAD_MS;
export function captureSectorInvestments(board:SurfaceBoard,actor:string){
 if(!board.unrest||board.unrest.realm!==actor)board.unrest={realm:actor,protectedUntil:0,airReadyAt:0,airPenaltyUntil:0,investments:{}};
 for(const t of board.sectors)if(t.owner===actor)board.unrest.investments[t.id]={level:t.level,fort:t.fort};
}
export function restoreSectorInvestment(board:SurfaceBoard,t:Sector){const saved=board.unrest?.investments[t.id];t.level=saved?.level??t.level;t.fort=saved?.fort??0;}
function clampMarket(s:State,p:number){if(s.markets[p])ensureMarket(s,p,s.lastPresence);}
export function ensureRebellions(s:State,now:number){
 const surface=s.surface;if(!surface)return;
 surface.rebellions??={version:2,clockAt:now,clockRealm:s.activeRealm,nextId:1,realms:{}};
 const data=surface.rebellions,clock=data.realms[s.activeRealm]??={activeMs:0,checkMs:0,protectedUntil:0,rng:seedFor(s.rng,s.activeRealm)};
 for(const board of Object.values(surface.boards)){
  if(s.worlds[board.planet]?.owner!==0||board.controller!==s.activeRealm)continue;
  if(!board.unrest||board.unrest.realm!==s.activeRealm){
   captureSectorInvestments(board,s.activeRealm);board.unrest!.protectedUntil=clock.activeMs+PLANET_PROTECTION_MS;
   // Existing enemy-held development survives migration. Its pre-loss fort cannot be inferred.
   for(const t of board.sectors)board.unrest!.investments[t.id]??={level:t.level,fort:0};
  }
  const r=board.rebellion;if(r&&r.version!==2){
   const left=Math.max(0,Math.min(SPREAD_MS,(r.nextSpreadDay-s.day)*DAY_MS));
   r.version=2;r.id=data.nextId++;r.elapsedMs=r.restored||s.day-r.startedDay>=20?SPREAD_MS:SPREAD_MS-left;r.nextSpreadMs=r.elapsedMs+left;r.attempts=0;r.round=0;r.nextOrderAt=clock.activeMs;r.deployed=0;
  }
  if(r?.id)data.nextId=Math.max(data.nextId,r.id+1);
 }
}
// Account only contiguous authenticated presence; neither economic ticks nor realm simulation call this.
export function accountRebellionActivity(s:State,now:number):ActivityStep{
 ensureRebellions(s,now);const data=s.surface?.rebellions;if(!data)return {delta:0,from:0};
 const clock=data.realms[s.activeRealm],from=clock.activeMs,dt=now-data.clockAt;
 if(dt<0)return {delta:0,from};
 const online=s.started&&!s.paused&&!s.controlLost&&s.outcome!=='lost'&&s.surface?.operation?.battle.mode!=='manual'&&data.clockRealm===s.activeRealm&&dt<=15000&&now>=s.lastPresence&&now-s.lastPresence<=15000;
 data.clockAt=now;data.clockRealm=s.activeRealm;
 const delta=online?dt:0;clock.activeMs+=delta;
 return {delta,from,blockedPlanet:s.surface?.operation?.planet};
}
// Only a completed player command reanchors control. Internal AI realm swaps do not.
export function reanchorRebellionRealm(s:State,now:number){
 const data=s.surface?.rebellions;if(!data||data.clockRealm===s.activeRealm)return;
 ensureRebellions(s,now);data.clockRealm=s.activeRealm;data.clockAt=Math.max(data.clockAt,now);
}
function validWorld(s:State,p:number){return s.worlds[p]?.owner===0&&usableWorld(s,p)&&!s.hostiles.some(h=>h.planet===p)&&!s.invasions.some(e=>e.planet===p)&&s.combat?.planet!==p;}
function originalOpposition(s:State,b:SurfaceBoard){
 if(!b.initialSectors)b.initialSectors=createSurfaceBoard(b.planet,b.seed,b.controller,s.activeRealm,false,worldBiome(s,b.planet),defense(s,b.planet)).sectors;
 return b.initialSectors.filter(t=>t.id!==0&&t.owner!==s.activeRealm);
}
export function completePacification(s:State,board:SurfaceBoard){
 ensureRebellions(s,s.lastPresence);const clock=rebellionClock(s)!,incident=board.rebellion;
 captureSectorInvestments(board,s.activeRealm);
 for(const t of board.sectors){if(t.owner!==s.activeRealm)restoreSectorInvestment(board,t);t.owner=s.activeRealm;t.strength=0;t.revealed=true;}
 if(incident){
  returnRapidTroops(s,board);clock.protectedUntil=Math.max(clock.protectedUntil,clock.activeMs+COUNTRY_PROTECTION_MS);board.unrest!.lastIncidentId=incident.id;
 }
 board.pacified=true;delete board.rebellion;delete board.nextRevoltDay;board.unrest!.protectedUntil=clock.activeMs+PLANET_PROTECTION_MS;clock.checkMs=0;captureSectorInvestments(board,s.activeRealm);clampMarket(s,board.planet);
}
function spread(s:State,b:SurfaceBoard,roll:()=>number){const {planets}=galaxyOf(s);
 const r=b.rebellion!,original=originalOpposition(s,b),remaining=original.filter(t=>b.sectors[t.id].owner===s.activeRealm);
 captureSectorInvestments(b,s.activeRealm);
 const adjacent=remaining.filter(t=>sectorNeighbours(t.id).some(n=>b.sectors[n].owner!==s.activeRealm)),pool=adjacent.length?adjacent:remaining;
 const target=pool[Math.min(pool.length-1,Math.floor(roll()*pool.length))];
 if(target){b.sectors[target.id].owner='rebels';b.sectors[target.id].revealed=true;note(s,`${planets[b.planet].name} 반란 확산: 섹터 ${target.id+1}을 추가로 잃었습니다.`,'danger');}
 const lost=original.filter(t=>b.sectors[t.id].owner!==s.activeRealm).length,scale=Math.max(.12,lost/Math.max(1,original.length));
 for(const initial of original){const t=b.sectors[initial.id];if(t.owner!==s.activeRealm){t.owner='rebels';t.strength=Math.round(initial.strength*scale);t.fort=Math.floor(initial.fort*scale);}}
 if(lost>=original.length){
  r.restored=true;for(const initial of b.initialSectors!){const t=b.sectors[initial.id];t.owner=initial.id===0||initial.owner===s.activeRealm?s.activeRealm:'rebels';if(t.owner===s.activeRealm){restoreSectorInvestment(b,t);t.strength=0;}else {t.strength=initial.strength;t.fort=initial.fort;}}
  note(s,`${planets[b.planet].name} 완전 지배 상실: 최초 점령 구도로 돌아갔습니다. 섹터 투자는 보존됩니다.`,'danger');
 }
 clampMarket(s,b.planet);
}
export function progressRebellions(s:State,step:ActivityStep,random?:()=>number){const {planets}=galaxyOf(s);
 const data=s.surface?.rebellions,clock=rebellionClock(s);if(!data||!clock||step.delta<=0)return;
 const roll=random??(()=>rollRealm(clock)),boards=Object.values(s.surface!.boards).filter(b=>b.controller===s.activeRealm&&s.worlds[b.planet]?.owner===0);
 const incidents=boards.filter(b=>b.rebellion);
 if(incidents.length){
  clock.checkMs=0;
  for(const b of incidents){const r=b.rebellion!;if(r.restored||step.blockedPlanet===b.planet||s.surface?.operation?.planet===b.planet||!validWorld(s,b.planet))continue;
   r.elapsedMs=(r.elapsedMs??0)+step.delta;
   if(r.elapsedMs>=(r.nextSpreadMs??SPREAD_MS)){r.nextSpreadMs=r.elapsedMs+SPREAD_MS;spread(s,b,roll);}
  }return;
 }
 const candidates=boards.filter(b=>b.pacified&&b.sectors.every(t=>t.owner===s.activeRealm)&&b.unrest!.protectedUntil<=clock.activeMs&&validWorld(s,b.planet)&&s.surface?.operation?.planet!==b.planet&&step.blockedPlanet!==b.planet).sort((a,b)=>a.planet-b.planet);
 if(!candidates.length||clock.activeMs<clock.protectedUntil){clock.checkMs=0;return;}
 const eligibleSince=Math.max(step.from,clock.protectedUntil,Math.min(...candidates.map(b=>b.unrest!.protectedUntil)));
 clock.checkMs+=Math.max(0,clock.activeMs-eligibleSince);if(clock.checkMs<REVOLT_INTERVAL_MS)return;
 clock.checkMs-=REVOLT_INTERVAL_MS;if(roll()>=REVOLT_CHANCE)return;
 const b=candidates[Math.min(candidates.length-1,Math.floor(roll()*candidates.length))],enemy=originalOpposition(s,b);
 const target=enemy[Math.min(enemy.length-1,Math.floor(roll()*enemy.length))]?.id??11;captureSectorInvestments(b,s.activeRealm);
 const t=b.sectors[target];t.owner='rebels';t.strength=8;t.fort=0;t.revealed=true;b.pacified=false;
 b.rebellion={version:2,id:data.nextId++,startedDay:s.day,nextSpreadDay:s.day+60,elapsedMs:0,nextSpreadMs:SPREAD_MS,attempts:0,round:0,nextOrderAt:clock.activeMs,deployed:0};
 clampMarket(s,b.planet);note(s,`${planets[b.planet].name} 행성 섹터 반란: 섹터 ${target+1} 상실. 초기 60활동일 동안 원격 신속진압이 가능합니다. 오프라인에는 확산하지 않습니다.`,'danger');
}
function returnRapidTroops(s:State,b:SurfaceBoard){
 const r=b.rebellion;if(!r?.deployed)return;
 const n=Math.floor(r.deployed),w=s.worlds[b.planet],accepted=w?.owner===0&&w.buildings.shield>0&&usableWorld(s,b.planet)?Math.min(n,Math.max(0,800-w.garrison)):0;
 if(accepted)w.garrison+=accepted;if(n>accepted){const refund=(n-accepted)*5;s.credits=Math.min(100000000,s.credits+refund);note(s,`신속진압 병력 소집 해제 · ${refund} Cr 환급.`,'colony');}r.deployed=0;
}
export function rapidSuppressionStatus(s:State,b:SurfaceBoard){
 const clock=rebellionClock(s),r=b.rebellion,w=s.worlds[b.planet],active=clock?.activeMs??0;
 const ready=!!r&&rebellionIsEarly(b)&&!s.surface?.operation&&validWorld(s,b.planet)&&!!w?.buildings.shield;
 return {ready,waitMs:Math.max(0,(r?.nextOrderAt??0)-active),airWaitMs:Math.max(0,(b.unrest?.airReadyAt??0)-active),drop:!!w&&w.garrison>=20,air:!!w&&w.troops.air>=1,chance:(r?.attempts??0)>0?1:.99};
}
export function suppressSectorRebellion(s:State,b:SurfaceBoard,a:Action,random?:()=>number){const {planets}=galaxyOf(s);
 const r=b.rebellion,status=rapidSuppressionStatus(s,b),clock=rebellionClock(s)!;
 if(!r||r.id!==a.operation||r.round!==a.round)throw Error('반란 진압 명령이 만료됐습니다. 최신 상황을 확인하세요.');
 if(!status.ready||status.waitMs>0||!['drop','air'].includes(a.mode??''))throw Error('초기 반란과 가용한 궤도 방어망을 확인하고 다음 활동 턴을 기다리세요.');
 if(a.mode==='drop'&&!status.drop||a.mode==='air'&&(!status.air||status.airWaitMs>0))throw Error('주둔군 20명 또는 재정비가 끝난 항공 부대가 필요합니다.');
 const w=s.worlds[b.planet];if(a.mode==='drop'){w.garrison-=20;r.deployed=(r.deployed??0)+20;}else {b.unrest!.airReadyAt=clock.activeMs+2*RAPID_TURN_MS;b.unrest!.airPenaltyUntil=clock.activeMs+2*RAPID_TURN_MS;}
 const won=(random??(()=>rollRealm(clock)))()<status.chance;r.attempts=(r.attempts??0)+1;r.round=(r.round??0)+1;r.nextOrderAt=clock.activeMs+RAPID_TURN_MS;
 if(!won&&a.mode==='drop')r.deployed!--;
 note(s,won?`${planets[b.planet].name} 원격 신속진압 성공. 전 섹터를 회복했습니다.`:`${planets[b.planet].name} 원격 신속진압 실패. 다음 유효 진압은 확정 성공합니다.` ,won?'success':'danger');
 if(won){for(const t of b.sectors)if(t.owner!==s.activeRealm){t.owner=s.activeRealm;t.strength=0;restoreSectorInvestment(b,t);}completePacification(s,b);}
}
