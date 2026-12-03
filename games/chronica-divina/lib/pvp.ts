import {createSharedGalaxy,advanceSharedGalaxy,sharedGalaxyAction} from './multiplayer-galaxy';
import type {State,Action} from './engine';
import {species} from './cosmos';
import {hulls,type ShipCategory} from './ships';

export const PVP_MAX_PLAYERS=10;
export const PVP_TEAMS=['blue','red','green','gold','purple','cyan','orange','pink','lime','silver'] as const;
export const pvpTeamStyles={blue:{name:'청색 진영',color:'#86c9f3'},red:{name:'적색 진영',color:'#f2a297'},green:{name:'녹색 진영',color:'#91dbab'},gold:{name:'금색 진영',color:'#ebd391'},purple:{name:'보라 진영',color:'#c3a6f1'},cyan:{name:'청록 진영',color:'#87dce1'},orange:{name:'주황 진영',color:'#efb783'},pink:{name:'분홍 진영',color:'#efaed5'},lime:{name:'연두 진영',color:'#c3dc8b'},silver:{name:'은색 진영',color:'#bdcbd8'}};
export type PvpLayout={mode:'teams'|'ffa';capacities:number[]};
export type PvpAssignment={seat:string;team:Team};
export const defaultPvpLayout=():PvpLayout=>({mode:'teams',capacities:[5,5]});
export const pvpCapacity=(layout:PvpLayout)=>layout.capacities.reduce((n,c)=>n+c,0);
export const pvpTeams=(layout:PvpLayout)=>layout.capacities.map((capacity,i)=>({id:PVP_TEAMS[i],capacity,...pvpTeamStyles[PVP_TEAMS[i]]}));
export const pvpFormat=(layout:PvpLayout)=>layout.mode==='ffa'?`개인전 · ${layout.capacities.length}인`:layout.capacities.length===2?`${layout.capacities.join('대')} 팀전`:`${layout.capacities.length}진영 팀전 · ${layout.capacities.join(':')}`;
export function validatePvpLayout(layout:PvpLayout){
 if(!layout||!['teams','ffa'].includes(layout.mode)||!Array.isArray(layout.capacities)||layout.capacities.length<2||layout.capacities.length>10||layout.capacities.some(c=>!Number.isInteger(c)||c<1||c>9)||pvpCapacity(layout)>PVP_MAX_PLAYERS||layout.mode==='ffa'&&layout.capacities.some(c=>c!==1))throw Error('2~10개 진영, 총 2~10자리로 설정하세요. 개인전은 진영당 1명입니다.');
 return {mode:layout.mode,capacities:[...layout.capacities]};
}
export function ensurePvpLayout(room:PvpRoom){room.layout??=defaultPvpLayout();room.setupVersion??=0;room.rosterVersion??=0;return room;}
export function pvpSideName(room:Pick<PvpRoom,'layout'> & {players:{team:Team;name:string}[]},team:Team){return room.layout.mode==='ffa'?(room.players.find(p=>p.team===team)?.name??pvpTeamStyles[team].name):pvpTeamStyles[team].name;}
export function arrangePvpPlayers(players:{id:string;team:Team}[],layout:PvpLayout):PvpAssignment[]{
 const teams=pvpTeams(layout),used=new Map<Team,number>();
 return players.map(p=>{const team=teams.find(t=>t.id===p.team&&(used.get(t.id)??0)<t.capacity)??teams.find(t=>(used.get(t.id)??0)<t.capacity);if(!team)throw Error('현재 참가자 수보다 적은 자리로 줄일 수 없습니다.');used.set(team.id,(used.get(team.id)??0)+1);return{seat:p.id,team:team.id};});
}
export const PVP_TICK_MS=2000;
export const PVP_DURATION_MS=180000;
export const PVP_AFK_MS=30000;
export type Team=typeof PVP_TEAMS[number];
export type PvpSkill='salvo'|'guard'|'repair';
export type PvpStatus='lobby'|'active'|'finished'|'closed';
export type PvpSeat={realm?:string;id:string;owner:string|null;name:string;team:Team;race:number;hull:number;ready:boolean;seenAt:number;hp:number;shield:number;target:string|null;nextShot:number;cooldowns:Record<PvpSkill,number>;guardUntil:number;damage:number;healing:number;kills:number;eliminatedAt:number|null};
export type PvpEvent={tick:number;text:string;kind:'info'|'shot'|'skill'|'destroyed';from?:string;to?:string;amount?:number};
export type PvpRoom={game?:'battle'|'galaxy';campaign?:State;id:string;title:string;tier:number;host:string|null;layout:PvpLayout;setupVersion:number;rosterVersion:number;status:PvpStatus;players:PvpSeat[];createdAt:number;startedAt:number|null;finishedAt:number|null;tick:number;winner:Team|'draw'|null;log:PvpEvent[];requests:string[];seed:number};
export type PvpConfig={name:string;race:number;hull:number;team:Team};
export type PvpAction={campaignAction?:Action;campaignRevision?:number;type:'campaign'|'join'|'configure'|'ready'|'start'|'leave'|'target'|'skill'|'layout'|'transferHost';layout?:PvpLayout;assignments?:PvpAssignment[];setupVersion?:number;rosterVersion?:number;name?:string;race?:number;hull?:number;team?:Team;ready?:boolean;target?:string;skill?:PvpSkill};
export type PublicSeat=Omit<PvpSeat,'owner'|'seenAt'>&{controller:'human'|'ai';online:boolean;mine:boolean};
export type PublicRoom=Omit<PvpRoom,'host'|'players'|'requests'|'seed'|'campaign'>&{players:PublicSeat[];hostSeat:string|null;viewerSeat:string|null;canStart:boolean};

const roles:Record<ShipCategory,{hp:number;shield:number;power:number;armor:number;cadence:number}>={
 fighter:{hp:950,shield:180,power:96,armor:.08,cadence:1},
 bomber:{hp:1250,shield:160,power:178,armor:.12,cadence:2},
 transport:{hp:1550,shield:250,power:94,armor:.15,cadence:2},
 warship:{hp:1700,shield:280,power:162,armor:.22,cadence:2},
 fortress:{hp:2650,shield:400,power:215,armor:.3,cadence:3},
};
export function pvpStats(hull:number,tier:number){const role=roles[hulls[hull].category],scale=.8+tier*.04;return{...role,hp:Math.round(role.hp*scale),shield:Math.round(role.shield*scale),power:Math.round(role.power*scale)};}
export function pvpHulls(tier:number,race:number){return hulls.map((h,id)=>({...h,id})).filter(h=>h.tier===tier&&!(race===14&&h.category==='fortress'));}
export function pvpName(value:string){const name=value.trim().replace(/[\u0000-\u001f\u007f]/g,'').slice(0,24);if(!name)throw Error('지휘관 이름을 입력하세요.');return name;}
function validateConfig(room:PvpRoom,config:PvpConfig){
 if(!species[config.race]||species[config.race].hidden)throw Error('공개 종족을 선택하세요.');
 if(!pvpHulls(room.tier,config.race).some(h=>h.id===config.hull))throw Error('대기실 등급에 맞는 기함을 선택하세요.');
 if(!pvpTeams(room.layout).some(t=>t.id===config.team))throw Error('대기실에 설정된 진영을 선택하세요.');
 pvpName(config.name);
}
function event(room:PvpRoom,text:string,kind:PvpEvent['kind']='info',extra:Partial<PvpEvent>={}){room.log.unshift({tick:room.tick,text,kind,...extra});room.log=room.log.slice(0,60);}
function random(room:PvpRoom){room.seed=(Math.imul(room.seed,1664525)+1013904223)>>>0;return room.seed/4294967296;}
function makeSeat(room:PvpRoom,owner:string|null,config:PvpConfig,id:string,now:number):PvpSeat{
 validateConfig(room,config);const stats=pvpStats(config.hull,room.tier);
 return{id,owner,name:pvpName(config.name),race:config.race,hull:config.hull,team:config.team,ready:!owner,seenAt:now,hp:stats.hp,shield:stats.shield,target:null,nextShot:1,cooldowns:{salvo:0,guard:0,repair:0},guardUntil:0,damage:0,healing:0,kills:0,eliminatedAt:null};
}
export function createPvpRoom(id:string,title:string,tier:number,owner:string,config:PvpConfig,now:number,seed:number,layout:PvpLayout=defaultPvpLayout(),game:'battle'|'galaxy'='battle'){
 if(!Number.isInteger(tier)||tier<1||tier>20)throw Error('대전 등급은 1~20입니다.');
 const room:PvpRoom={game,id,title:pvpName(title),tier,host:owner,layout:validatePvpLayout(layout),setupVersion:0,rosterVersion:0,status:'lobby',players:[],createdAt:now,startedAt:null,finishedAt:null,tick:0,winner:null,log:[],requests:[],seed:seed>>>0};
 room.players.push({...makeSeat(room,owner,config,'p1',now),ready:true});event(room,'대기실을 만들었습니다. 빈자리는 시작할 때 AI가 채웁니다.');return room;
}
export function isAutopilot(p:PvpSeat,now:number){return !p.owner||now-p.seenAt>=PVP_AFK_MS;}
function finishIfNeeded(room:PvpRoom){
 const living=pvpTeams(room.layout).map(team=>({team:team.id,players:room.players.filter(p=>p.team===team.id&&p.hp>0)})).filter(t=>t.players.length);
 if(living.length>1&&room.tick*PVP_TICK_MS<PVP_DURATION_MS)return;
 const scored=living.map(t=>({team:t.team,score:t.players.reduce((n,p)=>{const stat=pvpStats(p.hull,room.tier);return n+(p.hp+p.shield)/(stat.hp+stat.shield);},0)})).sort((a,b)=>b.score-a.score);
 room.winner=!scored.length||scored.length>1&&Math.abs(scored[0].score-scored[1].score)<.000001?'draw':scored[0].team;
 room.status='finished';room.finishedAt=room.startedAt!+room.tick*PVP_TICK_MS;
 event(room,room.winner==='draw'?'무승부.':`${pvpSideName(room,room.winner)} 승리!${living.length>1?' 제한 시간 종료 · 진영별 잔존 선체·방어막 비율 합계 판정.':''}`);
}
function hit(room:PvpRoom,from:PvpSeat,to:PvpSeat,power:number,skill=false){
 const stat=pvpStats(to.hull,room.tier),bonus=hulls[from.hull].category==='bomber'&&hulls[to.hull].category==='fortress'?1.35:1;
 let amount=Math.max(1,Math.round(power*bonus*(1-stat.armor)*(to.guardUntil>room.tick?.5:1)*(.9+random(room)*.2)));
 amount=Math.min(to.hp+to.shield,amount);const shieldHit=Math.min(to.shield,amount);to.shield-=shieldHit;to.hp=Math.max(0,to.hp-(amount-shieldHit));from.damage+=amount;
 event(room,`${from.name} → ${to.name} ${skill?'집중 사격':'공격'} · ${amount}`,skill?'skill':'shot',{from:from.id,to:to.id,amount});
 if(to.hp===0){to.eliminatedAt=room.tick;from.kills++;for(const p of room.players)if(p.target===to.id)p.target=null;event(room,`${to.name} 기함 격파!`,'destroyed',{from:from.id,to:to.id});}
}
function enemyFor(room:PvpRoom,p:PvpSeat){const enemies=room.players.filter(x=>x.team!==p.team&&x.hp>0);return enemies.find(x=>x.id===p.target)||enemies.sort((a,b)=>(a.hp+a.shield)-(b.hp+b.shield))[0];}
function useSkill(room:PvpRoom,p:PvpSeat,skill:PvpSkill,targetId?:string){
 if(p.cooldowns[skill]>room.tick)throw Error('아직 재사용 대기 중입니다.');
 const stat=pvpStats(p.hull,room.tier);
 if(skill==='salvo'){const enemy=targetId?room.players.find(x=>x.id===targetId&&x.team!==p.team&&x.hp>0):enemyFor(room,p);if(!enemy)throw Error('공격할 적 기함을 선택하세요.');hit(room,p,enemy,stat.power*1.7,true);p.cooldowns.salvo=room.tick+8;}
 else if(skill==='guard'){p.guardUntil=room.tick+4;p.shield=Math.min(stat.shield,p.shield+Math.round(stat.shield*.4));p.cooldowns.guard=room.tick+10;event(room,`${p.name} 방어 기동 · 8초간 피해 절반`,'skill',{from:p.id,to:p.id});}
 else if(skill==='repair'){const ally=targetId?room.players.find(x=>x.id===targetId&&x.team===p.team&&x.hp>0):p;if(!ally)throw Error('수리할 아군 기함을 선택하세요.');const max=pvpStats(ally.hull,room.tier).hp,heal=Math.min(max-ally.hp,Math.round(max*(hulls[p.hull].category==='transport'?.24:.12)));if(heal<=0)throw Error('선체가 온전합니다.');ally.hp+=heal;p.healing+=heal;p.cooldowns.repair=room.tick+12;event(room,`${p.name} → ${ally.name} 긴급 수리 +${heal}`,'skill',{from:p.id,to:ally.id,amount:heal});}
}
export function advancePvp(room:PvpRoom,now:number){
 ensurePvpLayout(room);
 if(room.status==='lobby'){
  const humans=room.players.filter(p=>p.owner);if(humans.length&&humans.every(p=>now-p.seenAt>30*60_000)){room.status='closed';event(room,'장시간 비어 있는 대기실을 닫았습니다.');return;}
  const host=humans.find(p=>p.owner===room.host),replacement=humans.find(p=>now-p.seenAt<15000);
  if(host&&now-host.seenAt>60000&&replacement&&replacement!==host){room.host=replacement.owner;event(room,`${replacement.name}에게 방장 권한을 넘겼습니다.`);}return;
 }
 if(room.status!=='active'||room.startedAt===null)return;
 if(room.game==='galaxy'){advanceSharedGalaxy(room,now);return;}
 const until=Math.min(PVP_DURATION_MS/PVP_TICK_MS,Math.max(0,Math.floor((now-room.startedAt)/PVP_TICK_MS)));
 while(room.tick<until&&room.status==='active'){
  room.tick++;const alive=room.players.filter(p=>p.hp>0),at=room.startedAt+room.tick*PVP_TICK_MS;
  // Rotate initiative across every configured faction, including individual combatants.
  const teams=pvpTeams(room.layout).map(t=>t.id),first=(room.tick-1)%teams.length;
  const priority=(team:Team)=>(teams.indexOf(team)-first+teams.length)%teams.length;
  const order=[...alive].sort((a,b)=>priority(a.team)-priority(b.team));
  for(const p of order){if(p.hp<=0)continue;
   if(isAutopilot(p,at)){
    const ally=room.players.filter(x=>x.team===p.team&&x.hp>0).sort((a,b)=>a.hp/pvpStats(a.hull,room.tier).hp-b.hp/pvpStats(b.hull,room.tier).hp)[0];
    if(ally&&ally.hp<pvpStats(ally.hull,room.tier).hp*.7&&p.cooldowns.repair<=room.tick)useSkill(room,p,'repair',ally.id);
    else if(p.hp<pvpStats(p.hull,room.tier).hp*.6&&p.cooldowns.guard<=room.tick)useSkill(room,p,'guard');
    else if(p.cooldowns.salvo<=room.tick&&enemyFor(room,p))useSkill(room,p,'salvo');
   }
   if(p.nextShot<=room.tick){const enemy=enemyFor(room,p);if(enemy){hit(room,p,enemy,pvpStats(p.hull,room.tier).power);p.nextShot=room.tick+pvpStats(p.hull,room.tier).cadence;}}
  }
  finishIfNeeded(room);
 }
}
export function pvpAction(room:PvpRoom,user:string,a:PvpAction,now:number){
 ensurePvpLayout(room);
 if(['layout','join','configure','ready','start','transferHost'].includes(a.type)&&a.setupVersion!==room.setupVersion&&(a.setupVersion!==undefined||room.setupVersion>0||JSON.stringify(room.layout)!==JSON.stringify(defaultPvpLayout())))throw Error('방장이 대전 구성을 변경했습니다. 최신 편성을 확인하세요.');
 const p=room.players.find(p=>p.owner===user);
 if(a.type==='campaign'){if(!p||!a.campaignAction)throw Error('이 원정에 참가한 세력만 명령할 수 있습니다.');p.seenAt=now;sharedGalaxyAction(room,p,a.campaignAction,a.campaignRevision,now);return;}
 if(a.type==='join'){
  if(p){p.seenAt=now;return;}if(room.status!=='lobby')throw Error('이미 시작되었거나 종료된 대기실입니다.');
  const config=a as PvpAction&PvpConfig;validateConfig(room,config);
  const capacity=pvpTeams(room.layout).find(t=>t.id===config.team)!.capacity;
  if(room.players.filter(p=>p.team===config.team).length>=capacity)throw Error(`선택한 진영의 ${capacity}자리가 모두 찼습니다.`);
  const id=Array.from({length:10},(_,i)=>'p'+(i+1)).find(id=>!room.players.some(p=>p.id===id));if(!id)throw Error('대기실이 가득 찼습니다.');
  room.players.push(makeSeat(room,user,config,id,now));room.rosterVersion++;event(room,`${config.name} 참가`);return;
 }
 if(!p)throw Error('이 대전에 참가한 세력만 명령할 수 있습니다.');p.seenAt=now;
 if(a.type==='leave'){
  if(room.status==='lobby'){room.rosterVersion++;room.players=room.players.filter(x=>x!==p);if(room.host===user)room.host=room.players.find(x=>x.owner)?.owner??null;if(!room.players.length)room.status='closed';}
  else if(room.status==='active'){p.owner=null;p.ready=true;if(room.campaign&&p.realm)room.campaign.multiplayer!.players[p.realm].human=false;event(room,`${p.name} 이탈 · AI가 지휘를 이어받습니다.`);}
  return;
 }
 if(a.type==='layout'){
  if(room.status!=='lobby'||room.host!==user)throw Error('방장만 대기 중에 진영 구성을 변경할 수 있습니다.');
  if(a.setupVersion===undefined||a.rosterVersion===undefined||!a.layout||!a.assignments)throw Error('진영 구성과 참가자 배치를 확인하세요.');
  if(a.rosterVersion!==room.rosterVersion)throw Error('참가자가 변경되었습니다. 최신 명단으로 다시 편성하세요.');
  const layout=validatePvpLayout(a.layout),assignments=a.assignments,teams=pvpTeams(layout);
  if(assignments.length!==room.players.length||new Set(assignments.map(x=>x.seat)).size!==assignments.length||assignments.some(x=>!room.players.some(p=>p.id===x.seat)||!teams.some(t=>t.id===x.team)))throw Error('참가자가 변경되었습니다. 최신 명단으로 다시 편성하세요.');
  if(teams.some(t=>assignments.filter(x=>x.team===t.id).length>t.capacity))throw Error('진영별 자리 수를 초과했습니다. 참가자를 재배치하세요.');
  if(JSON.stringify(layout)===JSON.stringify(room.layout)&&assignments.every(x=>room.players.find(p=>p.id===x.seat)!.team===x.team))return;
  room.layout=layout;room.setupVersion++;for(const player of room.players){player.team=assignments.find(x=>x.seat===player.id)!.team;player.ready=false;}
  event(room,`방장이 ${pvpFormat(layout)} 구성을 적용했습니다. 모든 참가자는 다시 준비하세요.`);return;
 }
 if(a.type==='transferHost'){
  if(room.status!=='lobby'||room.host!==user)throw Error('방장만 대기 중에 방장 권한을 넘길 수 있습니다.');
  if(a.rosterVersion!==room.rosterVersion)throw Error('참가자가 변경되었습니다. 최신 명단에서 방장을 선택하세요.');
  const next=room.players.find(x=>x.id===a.target&&x.owner&&x!==p);if(!next)throw Error('방장 권한을 받을 참가자를 선택하세요.');
  room.host=next.owner;event(room,`${next.name}에게 방장 권한을 넘겼습니다.`);return;
 }
 if(a.type==='configure'){
  if(room.status!=='lobby')throw Error('편성은 대기실에서만 변경할 수 있습니다.');const config={name:a.name??p.name,race:a.race??p.race,hull:a.hull??p.hull,team:a.team??p.team};validateConfig(room,config);
  if(config.team!==p.team)throw Error('진영 변경은 방장의 진영 구성에서 적용하세요.');
  Object.assign(p,makeSeat(room,user,config,p.id,now),{ready:false});return;
 }
 if(a.type==='ready'){if(room.status!=='lobby')throw Error('대기 중에만 준비 상태를 변경할 수 있습니다.');p.ready=!!a.ready;return;}
 if(a.type==='start'){
  if(room.status!=='lobby'||room.host!==user)throw Error('방장만 대기 중인 대전을 시작할 수 있습니다.');
  if(room.players.some(p=>p.owner&&!p.ready&&!isAutopilot(p,now)))throw Error('접속 중인 참가자 전원이 준비해야 합니다.');
  const races=species.flatMap((r,i)=>r.hidden?[]:[i]);
  for(const {id:team,capacity} of pvpTeams(room.layout))while(room.players.filter(p=>p.team===team).length<capacity){
   const race=races[Math.floor(random(room)*races.length)],choices=pvpHulls(room.tier,race),hull=choices[Math.floor(random(room)*choices.length)].id;
   const id='ai'+room.players.length;room.players.push(makeSeat(room,null,{name:`${pvpTeamStyles[team].name} AI ${room.players.filter(p=>p.team===team).length+1}`,race,hull,team},id,now));
  }
  room.status='active';room.startedAt=now;room.tick=0;if(room.game==='galaxy'){room.campaign=createSharedGalaxy(room,now);event(room,'공유 은하 원정 시작 · 국가 성장과 연구, 거대구조물 건설·쟁탈이 가능합니다.');return;}event(room,`${pvpFormat(room.layout)} 교전 개시. 마지막 생존 진영 또는 180초 후 잔존 전력으로 승패를 판정합니다.`);return;
 }
 if(room.game==='galaxy')throw Error('은하 원정 화면에서 명령하세요.');
 if(room.status!=='active'||p.hp<=0)throw Error('교전 중인 생존 기함만 명령할 수 있습니다.');
 if(a.type==='target'){const target=room.players.find(x=>x.id===a.target&&x.team!==p.team&&x.hp>0);if(!target)throw Error('공격할 적 기함을 선택하세요.');p.target=target.id;return;}
 if(a.type==='skill'){if(!a.skill||!['salvo','guard','repair'].includes(a.skill))throw Error('전투 명령을 선택하세요.');useSkill(room,p,a.skill,a.target);finishIfNeeded(room);return;}
 throw Error('지원하지 않는 대전 명령입니다.');
}
export function publicPvp(room:PvpRoom,user:string,now:number):PublicRoom{
 ensurePvpLayout(room);
 const {host,players,requests,seed,campaign,...rest}=room,viewer=players.find(p=>p.owner===user);
 return{...rest,hostSeat:players.find(p=>p.owner===host)?.id??null,viewerSeat:viewer?.id??null,canStart:room.status==='lobby'&&host===user&&players.every(p=>!p.owner||p.ready||isAutopilot(p,now)),players:players.map(({owner,seenAt,...p})=>({...p,mine:owner===user,controller:(room.game==='galaxy'?!!owner:!isAutopilot({...p,owner,seenAt},now))?'human':'ai',online:!!owner&&now-seenAt<PVP_AFK_MS}))};
}
