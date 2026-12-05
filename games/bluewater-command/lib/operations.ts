import {PHYSICS_VERSION} from './ship-collision';
import {CLASSES,MAPS,OFFICERS,TERRAIN_VERSION,modifiedShip,type ClassId,type Era,type Ship} from './naval';
import type {GameState} from './state';
import type {BattleConfig} from './engine';

export const DAY_MS=86400000,WEEK_MS=7*DAY_MS;
const WEEK_EPOCH=Date.UTC(1970,0,4,15);
export const operationDay=(now=Date.now())=>Math.floor((now+9*3600000)/DAY_MS);
export const nextDailyReset=(now=Date.now())=>(operationDay(now)+1)*DAY_MS-9*3600000;
export const operationWeek=(now=Date.now())=>Math.floor((now-WEEK_EPOCH)/WEEK_MS);
export const nextWeeklyReset=(now=Date.now())=>WEEK_EPOCH+(operationWeek(now)+1)*WEEK_MS;
export function hashSeed(text:string){let n=2166136261;for(const c of text)n=Math.imul(n^c.charCodeAt(0),16777619);return n>>>0;}
export function randomSequence(seed:number){return()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296;};}
// The same 17 dispatch destinations used by Azure Voyage.
export const DISPATCH_REGIONS=[
 ['atlantic','서유럽 연안','리스본',-9,39],['mediterranean','지중해 무역권','베네치아',12,45],['north-europe','북유럽·북해','베르겐',5,60],['america','카리브해','아바나',-82,23],['north-america-east','북미 동부','보스턴',-71,42],['north-america-west','북미 서부','샌프란시스코',-122,38],['west-africa','서아프리카','다카르',-17,15],['africa','남아프리카·희망봉','케이프타운',18,-34],['east-africa','동아프리카','몸바사',40,-4],['indian','인도양 무역권','고아',74,15],['southeast-asia','동남아시아','말라카',102,2],['asia','동아시아 해역','나가사키',130,33],['north-japan','일본 북방','하코다테',141,42],['south-america-east','남미 동부','리우데자네이루',-43,-23],['south-america-west','남미 서부','발파라이소',-72,-33],['australia','호주 연안','시드니',151,-34],['pacific','남태평양 군도','파페에테',-149,-18],
] as const;
export const MISSION_TYPES=[
 {id:'patrol',name:'초계 임무',classes:['DD','FF'],ships:1,hours:1},
 {id:'escort',name:'수송선단 호위',classes:['DD','FF','CA'],ships:2,hours:2},
 {id:'pursuit',name:'적함 추격',classes:['DD','CA'],ships:2,hours:2},
 {id:'intercept',name:'해상 차단',classes:['BB','SS'],ships:2,hours:3},
 {id:'air-cover',name:'원양 항공 엄호',classes:['CV'],ships:3,hours:4},
] as const;
export type DispatchMission={id:string;day:number;regionId:string;region:string;port:string;name:string;classes:ClassId[];minTier:number;shipCount:number;requiredShipId?:string;durationMs:number;dollars:number;xp:number};
export type DispatchMember={shipId:string;captainId:string};
export type DispatchRun={id:string;mission:DispatchMission;members:DispatchMember[];admiralId:string;startedAt:number;readyAt:number};
export type OperationLedger={day:number;completed:string[];dispatches:DispatchRun[];dispatchHistory:{id:string;name:string;dollars:number;xp:number;at:number}[];raidWeek:number;raidAttempts:number;raidDamage:number;officerXp:Record<string,number>};
export type OperationsState={normal:OperationLedger;sandbox:OperationLedger};
export type OperationsBoot={serverNow:number;missions:DispatchMission[];ledger:OperationLedger;nextDailyReset:number;nextWeeklyReset:number;boss:RaidBoss;fleets:Record<Era,GameState['progress'][Era]>;pvpRoomId:string|null;reservedShipIds:string[];reservedOfficerIds:string[]};
const freshLedger=(now:number):OperationLedger=>({day:operationDay(now),completed:[],dispatches:[],dispatchHistory:[],raidWeek:operationWeek(now),raidAttempts:0,raidDamage:0,officerXp:{}});
export function ledger(s:GameState,now=Date.now()){s.operations??={normal:freshLedger(now),sandbox:freshLedger(now)};const l=s.operations[s.sandbox?'sandbox':'normal'];if(l.day!==operationDay(now)){l.day=operationDay(now);l.completed=[];}if(l.raidWeek!==operationWeek(now)){l.raidWeek=operationWeek(now);l.raidAttempts=0;l.raidDamage=0;}return l;}
export function dailyMissions(catalog:Ship[],now=Date.now()):DispatchMission[]{
 const day=operationDay(now),rand=randomSequence(hashSeed(`bluewater-dispatch-${day}`)),regions=[...DISPATCH_REGIONS];
 for(let i=regions.length-1;i>0;i--){const j=Math.floor(rand()*(i+1));[regions[i],regions[j]]=[regions[j],regions[i]];}
 return regions.slice(0,day%2?9:8).map((r,i)=>{const t=MISSION_TYPES[Math.floor(rand()*MISSION_TYPES.length)],minTier=[1,3,5,8,10,12,15,18,20][i],durationMs=(t.hours+(minTier>=15?1:0))*3600000;
 const exact=i===7?catalog.filter(s=>s.tier===minTier&&t.classes.includes(s.classId as never)):[];
 return {id:`${day}:${r[0]}`,day,regionId:r[0],region:r[1],port:r[2],name:t.name,classes:[...t.classes],minTier,shipCount:t.ships,requiredShipId:exact.length?exact[Math.floor(rand()*exact.length)].id:undefined,durationMs,dollars:Math.round((7000+minTier*2100)*t.hours),xp:Math.round((280+minTier*65)*t.hours)};
 });
}
export const profiles=(s:GameState)=>s.sandbox?s.devProgress:s.progress;
export function reserved(s:GameState,now=Date.now()){
 const runs=ledger(s,now).dispatches,pending=(s.pending||[]).filter(p=>p.readyAt>now&&p.report.sandbox===s.sandbox);
 const jobs=(s.battleJobs||[]).filter(j=>j.config.sandbox===s.sandbox&&j.kind!=='checkpoint');
 return {ships:new Set([...jobs.flatMap(j=>j.config.mode==='raid'?j.config.ships.slice(0,5).map(sh=>sh.id):[j.config.ships[0].id]),...runs.flatMap(r=>r.members.map(m=>m.shipId)),...pending.flatMap(p=>p.shipIds||[])]),officers:new Set([...jobs.flatMap(j=>j.config.officerIds||[]),...runs.flatMap(r=>[r.admiralId,...r.members.map(m=>m.captainId)]),...pending.flatMap(p=>p.officerIds||[])])};
}
function demand(value:unknown,message:string):asserts value{if(!value)throw new Error(message);}
export function availableShip(s:GameState,ship:Ship,now=Date.now()){
 const p=profiles(s)[ship.era],r=reserved(s,now);
 demand(p.owned.includes(ship.id),'보유한 함선을 선택하십시오.');
 demand(!r.ships.has(ship.id),'파견 또는 작전 중인 함선입니다. 복귀 후 이용하십시오.');
 demand(![p.admiral,p.captains[ship.id]].some(id=>id&&r.officers.has(id)),'배치된 지휘관이 파견 중입니다. 대기 중인 지휘관으로 교체하십시오.');
}
export function operationsBoot(s:GameState,catalog:Ship[],now=Date.now()):OperationsBoot{return {serverNow:now,missions:dailyMissions(catalog,now),ledger:ledger(s,now),nextDailyReset:nextDailyReset(now),nextWeeklyReset:nextWeeklyReset(now),boss:weeklyBoss(now),fleets:profiles(s),pvpRoomId:s.pvpRoomId||null,reservedShipIds:[...reserved(s,now).ships],reservedOfficerIds:[...reserved(s,now).officers]};}
export function startDispatch(s:GameState,a:Record<string,any>,catalog:Ship[],now=Date.now()){
 const l=ledger(s,now),m=dailyMissions(catalog,now).find(m=>m.id===a.missionId),r=reserved(s,now),fleet=profiles(s);
 demand(m,'일일 임무가 갱신됐습니다. 목록을 새로 불러오십시오.');demand(!l.completed.includes(m.id)&&!l.dispatches.some(d=>d.mission.id===m.id),'이미 출전하거나 완료한 임무입니다.');demand(l.dispatches.length<3,'동시에 3개 임무까지 파견할 수 있습니다.');
 demand(Array.isArray(a.members)&&a.members.length>=m.shipCount&&a.members.length<=3,'임무에 필요한 함선 수를 확인하십시오.');
 const members:DispatchMember[]=a.members.map((x:any)=>({shipId:String(x?.shipId||''),captainId:String(x?.captainId||'')}));
 demand(new Set(members.map(x=>x.shipId)).size===members.length,'동일 함선을 중복 편성할 수 없습니다.');
 demand(new Set(members.map(x=>x.captainId)).size===members.length,'함장은 함선마다 한 명씩 배치하십시오.');
 const hired=new Set([...fleet.historical.officers,...fleet.modern.officers]);
 demand(OFFICERS.some(o=>o.id===a.admiralId&&o.type==='admiral')&&hired.has(a.admiralId)&&!r.officers.has(a.admiralId),'대기 중인 보유 제독을 배치하십시오.');
 const ships=members.map(x=>{const sh=catalog.find(sh=>sh.id===x.shipId);demand(sh&&fleet[sh.era].owned.includes(sh.id)&&!r.ships.has(sh.id),'대기 중인 보유 함선을 선택하십시오.');demand(sh.tier>=m.minTier,`편성 함선은 모두 ${m.minTier}티어 이상이어야 합니다.`);demand(OFFICERS.some(o=>o.id===x.captainId&&o.type==='captain')&&hired.has(x.captainId)&&!r.officers.has(x.captainId),'대기 중인 보유 함장을 배치하십시오.');return sh;});
 demand(ships.some(sh=>m.classes.includes(sh.classId)),`${m.classes.map(c=>CLASSES[c].name).join(' / ')} 중 1척 이상이 필요합니다.`);
 demand(!m.requiredShipId||ships.some(sh=>sh.id===m.requiredShipId),'지정된 함급을 1척 이상 편성하십시오.');
 l.dispatches.push({id:crypto.randomUUID(),mission:m,members,admiralId:a.admiralId,startedAt:now,readyAt:now+m.durationMs});
}
export function claimDispatch(s:GameState,id:string,catalog:Ship[],now=Date.now()){
 const l=ledger(s,now),run=l.dispatches.find(d=>d.id===id);if(!run){demand(l.dispatchHistory.some(h=>h.id===id),'귀환한 파견을 확인하십시오.');return;}
 demand(now>=run.readyAt,'아직 파견 중입니다.');const fleet=profiles(s),count=run.members.length;
 run.members.forEach((m,i)=>{const ship=catalog.find(sh=>sh.id===m.shipId)!;const p=fleet[ship.era];p.dollars+=Math.floor(run.mission.dollars/count)+(i===0?run.mission.dollars%count:0);p.xp+=Math.floor(run.mission.xp/count)+(i===0?run.mission.xp%count:0);});
 for(const id of [run.admiralId,...run.members.map(m=>m.captainId)])l.officerXp[id]=(l.officerXp[id]||0)+run.mission.xp;
 if(run.mission.day===l.day)l.completed.push(run.mission.id);
 l.dispatchHistory=[{id:run.id,name:`${run.mission.region} · ${run.mission.name}`,dollars:run.mission.dollars,xp:run.mission.xp,at:now},...l.dispatchHistory].slice(0,30);l.dispatches=l.dispatches.filter(d=>d.id!==id);
}

export type RaidBoss={id:string;name:string;description:string;image?:string;flag?:string;archetype:'fleet'|'carrier'|'eltha'|'serpent'|'ghost';power:number};
export const RAID_BOSSES:RaidBoss[]=[
 {id:'combined-fleet',name:'일본 연합함대',description:'초중전함과 항모가 구성한 압도적인 전열. 역사 속 함대를 최종 토벌 전력으로 재해석했습니다.',image:'/art/raids/combined-fleet.webp',archetype:'fleet',power:1},
 {id:'kriegsmarine',name:'독일 크릭스마리네',description:'중장갑 포격함과 잠수 전대가 퇴로를 봉쇄합니다. 장기 교전을 위한 개량과 수리 운용이 필요합니다. 깃발은 나치 독일 해군기를 패러디한 가상의 문양입니다.',image:'/art/raids/kriegsmarine.webp',flag:'/art/raids/kriegsmarine-flag.svg',archetype:'fleet',power:1.03},
 {id:'advanced-carrier',name:'최첨단 항모전단',description:'국적불명의 고티어 현대 함정들이 호위하는 미래 항모전단. 유도탄과 함재기의 포화 공격에 대비하십시오.',image:'/art/raids/advanced-carrier.webp',archetype:'carrier',power:1.08},
 {id:'eltha',name:'엘다 연합 · 엘리야급 초계함',description:'공간 도약 중 항법 장치 오류로 불시착한 성간 초계함. 레이저·미사일·음파 병기 등 주력 무기는 모두 파손됐으며, 부무장인 소형 자동 함포만 작동합니다. 신성 연대기 세계에서는 소형 초계함이지만 잔존 화력만으로도 해상 함대를 압도하기에는 충분합니다.',image:'/art/raids/eltha.webp',archetype:'eltha',power:1.12},
 {id:'serpent',name:'바다뱀',description:'여러 문화의 항해담에 등장하는 길고 거대한 바다 괴물. 동양의 용을 연상시키는 금속 비늘의 거대 뱀으로 재해석했습니다. 함대 전체가 맞서야 하는 심해의 강적입니다.',image:'/art/raids/serpent.webp',archetype:'serpent',power:1.1},
 {id:'ghost-fleet',name:'데비 존스의 유령 함대',description:'옛날 민담 속, 심해 밑바닥 뱃사람들의 저승에서 돌아온 시체 제독이 이끄는 함대. 귀신들린 유령 전함들이 안개 낀 바다를 가릅니다. 범선 시대 전승을 현대식 해군 전단으로 재해석한 강적입니다.',image:'/art/raids/ghost-fleet.webp',archetype:'ghost',power:1.1},
];
export function weeklyBoss(now=Date.now()){
 const week=operationWeek(now),cycle=Math.floor(week/RAID_BOSSES.length),order=[...RAID_BOSSES];
 // Stable shuffled cycles; a fixed anchor prevents a repeat across cycle boundaries.
 const rand=randomSequence(hashSeed(`raid-cycle-${cycle}`));for(let i=order.length-1;i>1;i--){const j=1+Math.floor(rand()*i);[order[i],order[j]]=[order[j],order[i]];}
 return order[((week%order.length)+order.length)%order.length];
}
export function makeRaid(s:GameState,a:Record<string,any>,catalog:Ship[],now=Date.now()):BattleConfig{
 const l=ledger(s,now),boss=s.sandbox?RAID_BOSSES.find(b=>b.id===a.bossId):weeklyBoss(now);demand(boss,'도감에 등록된 강적을 선택하십시오.');if(!s.sandbox){demand(a.bossId===boss.id&&a.week===l.raidWeek,'주간 강적이 갱신됐습니다. 목록을 다시 확인하십시오.');demand(l.raidAttempts<3,'이번 주 토벌 도전 3회를 모두 사용했습니다.');}
 demand(Array.isArray(a.shipIds)&&a.shipIds.length===5&&new Set(a.shipIds).size===5,'중복 없이 5척을 편성하십시오.');
 const ships:Ship[]=a.shipIds.map((id:string)=>{const sh=catalog.find(sh=>sh.id===id);demand(sh,'함선을 확인하십시오.');availableShip(s,sh,now);return modifiedShip(sh,profiles(s)[sh.era]);});
 const order:ClassId[]=boss.archetype==='ghost'?['CA','CV','DD','SS','FF']:boss.id==='kriegsmarine'?['BB','BB','CA','SS','DD']:boss.archetype==='carrier'?['CV','CA','DD','CA','FF']:['BB','CV','BB','CA','DD'];
 const enemyEra:Era=boss.archetype==='carrier'||boss.archetype==='eltha'||boss.archetype==='ghost'?'modern':'historical';
 for(let i=0;i<5;i++){const c=enemyEra==='modern'&&order[i]==='BB'?'CA':order[i],candidates=catalog.filter(sh=>sh.era===enemyEra&&sh.classId===c&&sh.tier>=18);const national=boss.id==='combined-fleet'?['historical-BB-20','historical-CV-19','historical-BB-14','historical-CV-18','historical-DD-20']:boss.id==='kriegsmarine'?['historical-BB-17','historical-BB-9','historical-CA-18','historical-SS-20','historical-DD-5']:null;const base=national?catalog.find(sh=>sh.id===national[i])!:candidates[i%candidates.length],eliteScale=2.425/(1+(base.tier-1)*.075);ships.push({...base,id:`raid-${boss.id}-${i}`,tier:20,name:boss.archetype==='ghost'?['데비 존스 로커','망자의 안식','심연의 파수꾼','침묵의 장송','안개 사냥꾼'][i]:i===0?`${boss.name} · ${base.name}`:national?base.name:`국적불명 ${CLASSES[base.classId].name} ${i+1}`,hp:Math.round(base.hp*20*eliteScale),damage:Math.round(base.damage*5.2*boss.power*eliteScale),reload:base.reload*.62,range:base.range*1.3,armor:Math.min(65,base.armor*1.6),speed:base.speed*1.08});}
 // A single creature/spacecraft fights the full allied fleet as one persistent target.
 if(boss.archetype==='eltha'||boss.archetype==='serpent'){ships.splice(6);ships[5]={...ships[5],name:boss.name,era:'historical',classId:'BB',damage:ships[5].damage*2.3,reload:2.8,range:1400,speed:36};}
 const seed=crypto.getRandomValues(new Uint32Array(1))[0];if(!s.sandbox)l.raidAttempts++;
 return {engineVersion:2,commandVersion:2,physicsVersion:PHYSICS_VERSION,terrainVersion:TERRAIN_VERSION,id:crypto.randomUUID(),seed,mapId:MAPS[seed%MAPS.length].id,difficulty:5,era:ships[0].era,ships,aa:profiles(s)[ships[0].era].upgrades[ships[0].id]?.aa||0,shipAa:ships.map((sh,i)=>i<5?profiles(s)[sh.era].upgrades[sh.id]?.aa||0:0),startedAt:now,sandbox:s.sandbox,mode:'raid',officerIds:[...new Set(ships.slice(0,5).flatMap(sh=>{const p=profiles(s)[sh.era];return [p.admiral,p.captains[sh.id]].filter((id):id is string=>!!id);}))],allyCount:5,bossId:boss.id,raidWeek:l.raidWeek};
}
