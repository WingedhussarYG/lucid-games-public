import {initial,act,advance,colonyCount,type State,type Action} from './engine';
import {switchRealm,materializeRealm,saveRelations,relationKey,startingFood,racialSetup} from './polity';

import {admiralCandidates,admiralStats,officers} from './expansion';
import {fleetStats,syncActive} from './operations';
import {pvpTeamStyles,type PvpRoom,type PvpSeat} from './pvp';

export function createSharedGalaxy(room:PvpRoom,now:number):State{
 const host=room.players[0],leader=admiralCandidates(host.race)[0].id;
 let s=act(initial(now,room.seed,room.players.length-1),{type:'start',race:host.race,government:speciesGovernment(host.race),name:host.name,admiral:leader,opponents:room.players.length-1},now);
 // Species-specific governments are validated by the campaign engine.
 return initialiseSharedGalaxy(room,s,now);
}
function initialiseSharedGalaxy(room:PvpRoom,s:State,now:number){
 const capitalTemplate=structuredClone(s.worlds[s.capital]);
 for(const w of s.worlds){w.owner=-1;w.originRealm='neutral';w.investment=0;}
 room.players.forEach((p,i)=>{
  const realm=i===0?'player':s.factions[i-1].id,capital=i===0?s.capital:s.factions[i-1].home*3;p.realm=realm;
  const portrait=admiralCandidates(p.race)[0].id;
  if(i){const f=s.factions[i-1];Object.assign(f,{race:p.race,gov:speciesGovernment(p.race),name:p.name,short:p.name,leader:portrait,color:pvpTeamStyles[p.team].color,hiveCore:capital});}
  s.worlds[capital]={...structuredClone(capitalTemplate),owner:i,originRealm:realm,native:null};
 });
 s.multiplayer={room:room.id,players:{},revisions:{}};
 for(const p of room.players){s.multiplayer.players[p.realm!]={seat:p.id,name:p.name,team:p.team,color:pvpTeamStyles[p.team].color,human:!!p.owner};s.multiplayer.revisions[p.realm!]=0;s.realmColors![p.realm!]=pvpTeamStyles[p.team].color;}
 for(let i=0;i<s.factions.length;i++)materializeRealm(s,i);
 const base=s.activeRealm;
 for(const p of room.players){
  selectRealm(s,p.realm!);s.race=p.race;s.government=speciesGovernment(p.race);s.name=p.name;s.rank=0;s.credits=6500;s.alloy=240;s.science=180;s.influence=130;s.tech={nav:0,arms:0,industry:0,society:0,physics:0};s.hiveCorePlanet=s.capital;s.planet=s.capital;s.admiral={name:officers[admiralCandidates(p.race)[0].id].name,portrait:admiralCandidates(p.race)[0].id,home:s.capital,...admiralStats(admiralCandidates(p.race)[0].id)};racialSetup(s);s.cargo[0]=startingFood(s.race,s.government);s.hp=fleetStats(s).hp;s.fuel=fleetStats(s).fuel;s.worlds[s.capital].surveyed=true;syncActive(s);
 }
 selectRealm(s,base);
 // Team relations are established by stable realm IDs and cannot be turned into friendly fire.
 for(const a of room.players)for(const b of room.players)if(a!==b){const allied=a.team===b.team;s.relations[relationKey(a.realm!,b.realm!)]={relation:allied?100:-60,treaty:allied?'alliance':'war',budget:2500};}
 s.diplomacy=s.factions.map(f=>({...s.relations[relationKey(s.activeRealm,f.id)]}));saveRelations(s);
 delete s.campaignOrigin;s.hostiles=s.hostiles.filter(h=>s.worlds[h.planet].owner<0);s.paused=false;s.lastAt=now;return s;
}
import {species} from './species';
const speciesGovernment=(race:number)=>species[race].governments[0];
export function selectRealm(s:State,realm:string){if(s.activeRealm!==realm){const i=s.factions.findIndex(f=>f.id===realm);if(i<0)throw Error('참가 세력을 찾을 수 없습니다.');switchRealm(s,i,true,true);}
 if(s.multiplayer){const order=Object.keys(s.multiplayer.players),old=[...s.factions],relations=[...s.diplomacy];s.factions.sort((a,b)=>order.indexOf(a.id)-order.indexOf(b.id));s.worlds.forEach(w=>{if(w.owner>0)w.owner=s.factions.findIndex(f=>f.id===old[w.owner-1].id)+1;});s.diplomacy=s.factions.map(f=>relations[old.findIndex(x=>x.id===f.id)]);}
}
export function advanceSharedGalaxy(room:PvpRoom,now:number){
 if(!room.campaign)return;
 // Use a stable living controller as the simulation view; every realm still receives its own daily tick.
 const anchor=room.players.find(p=>p.owner&&p.realm&&(p.realm===room.campaign!.activeRealm?colonyCount(room.campaign!):colonyCount(room.campaign!,room.campaign!.factions.findIndex(f=>f.id===p.realm)+1))>0);
 if(anchor)selectRealm(room.campaign,anchor.realm!);
 room.campaign.paused=false;room.campaign=advance(room.campaign,now);room.tick=room.campaign.day;
}
export function sharedGalaxyAction(room:PvpRoom,p:PvpSeat,action:Action,revision:number|undefined,now:number){
 if(room.status!=='active'||room.game!=='galaxy'||!room.campaign||!p.realm)throw Error('진행 중인 공유 은하 원정에 참가하세요.');
 const world=room.campaign,meta=world.multiplayer!;
 if(revision!==meta.revisions[p.realm])throw Error('다른 명령이 먼저 반영되었습니다. 최신 내용을 확인한 뒤 명령을 다시 실행하세요.');
 if(action.type.startsWith('dev')||['start','reset','emigrate','resetProgress','pause'].includes(action.type))throw Error('공유 은하에서는 개별 초기화·시간 정지·개발자 명령을 사용할 수 없습니다.');
 // Shared-world landings use the existing automatic fleet/ground resolution. Manual clocks cannot stop another account.
 if(action.type.startsWith('sector'))throw Error('공유 은하의 상륙전은 함대·지상 전력으로 자동 판정합니다.');
 selectRealm(world,p.realm);
 const target=action.target??world.planet;
 const hostilePlanet=['invade','claim'].includes(action.type)||action.type==='fireSuper'&&['0','3'].includes(action.key||'');
 const targetRealm=hostilePlanet?(world.worlds[target]?.owner===0?world.activeRealm:world.factions[(world.worlds[target]?.owner??0)-1]?.id):['subjugate','annex','coerce'].includes(action.type)?world.factions[target]?.id:null;
 if(targetRealm&&targetRealm!==p.realm&&meta.players[targetRealm]?.team===p.team)throw Error('같은 진영의 영토를 공격하거나 빼앗을 수 없습니다.');
 if(action.type==='diplomacy'&&action.mode==='war'&&meta.players[world.factions[target]?.id]?.team===p.team)throw Error('같은 진영에는 전쟁을 선포할 수 없습니다.');
 const clock=world.lastAt,next=act(world,action,now);next.lastAt=clock;next.paused=false;next.multiplayer!.revisions[p.realm]++;room.campaign=next;
}
export function publicSharedGalaxy(room:PvpRoom,p:PvpSeat){
 if(!room.campaign||!p.realm)throw Error('진행 중인 공유 은하 원정에 참가하세요.');const state=structuredClone(room.campaign);selectRealm(state,p.realm);state.sandbox=false;state.rng=0;return state;
}
