import {CATALOG_VERSION} from './modern-designs';
import {normalizeProgress,recruitOfficer} from './progress';
import {PHYSICS_VERSION,hasHullPhysics} from './ship-collision';
import {availableShip,claimDispatch,ledger,makeRaid,operationsBoot,reserved,profiles,startDispatch,type OperationsBoot,type OperationsState} from './operations';
import {EQUIPMENT,compatible,gearUpgradeLevel,gearUpgradePrice,type EquipmentSlot} from './equipment';
import {campaignBattle,campaignSlot,campaignView,createCampaign,endOrders,orderFleet,orderLanding,rallyAllies,recordCampaign,recruitShip,resolveRest,rushRepair,setFlagship,settleCampaignBattle,suggestOrders,transferShip,type CampaignRecord,type CampaignState,type CampaignView,type UnitResult} from './campaign';
import {recordBattle,advanceReplay,type ReplayJob,type BattleResume} from './battle-replay';
import {type Era,type FleetProgress,type Ship,levelOf,MAPS,TERRAIN_VERSION,OFFICERS,PORTS,modifiedShip,upgradePrice,type Upgrades} from './naval';
import {MAX_TICKS,neutralInput,type BattleConfig,type Input} from './engine';
export type BattleReport={id:string;result:'victory'|'defeat'|'draw';map:string;era:Era;ship:string;damage:number;kills:number;xp:number;dollars:number;at:number;sandbox:boolean;mode?:'raid'|'pvp'|'campaign';bossId?:string;raidWeek?:number;rewardEras?:Era[];zone?:string;campaign?:{id:string;units:UnitResult[];retreated:boolean}};
export type PendingBattle={report:BattleReport;readyAt:number;shipIds?:string[];officerIds?:string[]};
export type PendingSummary={id:string;ship:string;era:Era;map:string;readyAt:number;processing?:boolean};
export type GameState={launcherFleetsSeparated?:boolean;battleJobs?:ReplayJob[];battleNotice?:string;catalogVersion?:number;era:Era;sandbox:boolean;progress:Record<Era,FleetProgress>;devProgress:Record<Era,FleetProgress>;active:BattleConfig|null;history:BattleReport[];pending?:PendingBattle[];operations?:OperationsState;campaigns?:CampaignState;pvpRoomId?:string|null};
export type Boot={activeReplay?:BattleResume;battleNotice?:string;catalogVersion:number;profile:FleetProgress;era:Era;sandbox:boolean;isDeveloper:boolean;catalog:Ship[];active:BattleConfig|null;history:BattleReport[];user:string|null;revision:number;pending:PendingSummary[];settled?:BattleReport[];operations:OperationsBoot;campaign:CampaignView|null;campaignRecords:CampaignRecord[]};
export function freshProgress(era:Era,catalog:Ship[],sandbox=false):FleetProgress{const owned=catalog.filter(s=>s.era===era&&(sandbox||s.tier===1)).map(s=>s.id);return {xp:sandbox?400000:0,dollars:sandbox?999999999:60000,owned,selected:`${era}-${era==='historical'?'BB':'DD'}-1`,upgrades:{},favorites:[],officers:sandbox?OFFICERS.map(o=>o.id):['harper'],captains:{},admiral:null,port:'portsmouth',wins:0,battles:0,equipment:{},loadouts:{}};}
export function freshState(catalog:Ship[]):GameState{return {launcherFleetsSeparated:true,catalogVersion:CATALOG_VERSION,era:'historical',sandbox:false,progress:{historical:freshProgress('historical',catalog),modern:freshProgress('modern',catalog)},devProgress:{historical:freshProgress('historical',catalog,true),modern:freshProgress('modern',catalog,true)},active:null,history:[],pending:[]};}
export function current(s:GameState){return (s.sandbox?s.devProgress:s.progress)[s.era];}
export function publicState(s:GameState,catalog:Ship[],developer:boolean,user:string|null,revision:number):Boot{healCampaign(s);return {catalogVersion:CATALOG_VERSION,era:s.era,sandbox:s.sandbox,isDeveloper:developer,user,revision,profile:current(s),active:s.active,activeReplay:activeReplay(s),battleNotice:s.battleNotice,pending:[...(s.battleJobs||[]).filter(j=>j.kind!=='checkpoint'&&j.config.sandbox===s.sandbox).map(j=>({id:j.config.id,ship:j.config.ships[0].name,era:j.config.era as Era,map:j.config.mapId,readyAt:j.requestedAt+Math.max(0,MAX_TICKS-j.ticks)*100,processing:true})),...(s.pending||[]).filter(p=>p.report.sandbox===s.sandbox).map(p=>({id:p.report.id,ship:p.report.ship,era:p.report.era,map:p.report.map,readyAt:p.readyAt}))],history:s.history.filter(h=>h.sandbox===s.sandbox),catalog,operations:operationsBoot(s,catalog),campaign:campaignView(campaignSlot(s).current),campaignRecords:campaignSlot(s).records};}
function demand(c:unknown,message:string):asserts c{if(!c)throw new Error(message);}
export function newBattle(s:GameState,catalog:Ship[],mapId:string,difficulty:number,seed:number,id:string):BattleConfig{const p=current(s);const player=catalog.find(x=>x.id===p.selected)!;const eligible=catalog.filter(x=>x.era===s.era&&x.tier<=Math.min(20,player.tier+1)&&x.tier>=Math.max(1,player.tier-1));const order=s.era==='historical'?['DD','CA','BB','DD','CA','CV','SS','BB','CA','DD']:['DD','CA','FF','DD','CA','CV','SS','FF','CA','DD'];const ships:Ship[]=[modifiedShip(player,p)];for(let i=1;i<20;i++){const list=eligible.filter(x=>x.classId===order[i%10]);const pool=list.length?list:eligible;const choice=pool[(seed+i*7)%pool.length];ships.push(i<10?modifiedShip(choice,p,false):{...choice});}return {engineVersion:2,commandVersion:2,physicsVersion:PHYSICS_VERSION,terrainVersion:TERRAIN_VERSION,id,seed,mapId,difficulty,era:s.era,ships,aa:p.upgrades[player.id]?.aa||0,startedAt:Date.now(),sandbox:s.sandbox,officerIds:[p.admiral,p.captains[player.id]].filter((id):id is string=>!!id)};}
export function applyAction(s:GameState,a:Record<string,any>,catalog:Ship[],developer:boolean):BattleReport|undefined{normalizeProgress(s,catalog);healCampaign(s);const p=current(s),lv=levelOf(p.xp);const ship=catalog.find(x=>x.id===a.shipId);const allowed=ship&&ship.era===s.era&&ship.tier<=20;if(s.pvpRoomId&&!['setFavorite','checkpoint','finish','returnToPort'].includes(a.action))throw new Error('참가 중인 PvP 방에서 먼저 나오거나 결과를 정산하십시오.');const locks=reserved(s);if(ship&&['select','baseSelect','upgrade','mountEquipment','unmountEquipment'].includes(a.action))demand(!locks.ships.has(ship.id),'파견 중인 함선은 복귀 후 변경할 수 있습니다.');if(s.active&&!['checkpoint','finish','forfeit','resume','returnToPort','setFavorite','campaignRestart','campaignAbandon'].includes(a.action))throw new Error('진행 중인 작전을 먼저 마쳐 주십시오.');switch(a.action){
 case 'dispatchStart':startDispatch(s,a,catalog);break;
 case 'dispatchClaim':claimDispatch(s,String(a.dispatchId),catalog);break;
 case 'startRaid':s.active=makeRaid(s,a,catalog);if(hasHullPhysics(a.physicsVersion))s.active.physicsVersion=a.physicsVersion;else delete s.active.physicsVersion;break;
 case 'era':demand(['historical','modern'].includes(a.era),'시대를 확인하십시오.');s.era=a.era;break;
 case 'sandbox':demand(developer,'개발자 권한이 필요합니다.');demand(typeof a.enabled==='boolean','설정을 확인하십시오.');s.sandbox=a.enabled;break;
 case 'setFavorite':{demand(ship&&profiles(s)[ship.era].owned.includes(ship.id),'보유한 함선만 즐겨찾기할 수 있습니다.');demand(typeof a.favorite==='boolean','즐겨찾기 설정을 확인하십시오.');const target=profiles(s)[ship.era];const ids=new Set(target.favorites||[]);if(a.favorite)ids.add(ship.id);else ids.delete(ship.id);target.favorites=[...ids];break;}
 case 'baseSelect':{demand(ship&&profiles(s)[ship.era].owned.includes(ship.id),'보유 함선을 선택하십시오.');s.era=ship.era;profiles(s)[ship.era].selected=ship.id;break;}
 case 'select':demand(allowed&&p.owned.includes(ship!.id),'운용할 수 없는 함선입니다.');p.selected=ship!.id;break;
 case 'research':{demand(allowed,'연구할 수 없는 함선입니다.');demand(!p.owned.includes(ship!.id),'이미 보유한 함선입니다.');demand(lv>=ship!.tier,'사령부 레벨이 부족합니다.');demand(ship!.tier===1||p.owned.includes(`${s.era}-${ship!.classId}-${ship!.tier-1}`),'이전 등급 함선을 먼저 연구하십시오.');demand(p.dollars>=ship!.price,'달러가 부족합니다.');p.dollars-=ship!.price;p.owned.push(ship!.id);break;}
 case 'upgrade':{demand(allowed&&p.owned.includes(ship!.id),'보유 함선을 선택하십시오.');demand(['hull','guns','engine','aa'].includes(a.part),'개량 항목을 확인하십시오.');const u=p.upgrades[ship!.id]||{hull:0,guns:0,engine:0,aa:0};const part=a.part as keyof Upgrades;demand(u[part]<5,'최대 개량 단계입니다.');const cost=upgradePrice(ship!.tier,u[part]);demand(p.dollars>=cost,'달러가 부족합니다.');p.dollars-=cost;u[part]++;p.upgrades[ship!.id]=u;break;}
 case 'buyEquipment':{const e=EQUIPMENT.find(e=>e.id===a.equipmentId&&e.era===s.era);demand(e,'장비를 확인하십시오.');demand(lv>=e.level,'장비 해금 레벨이 부족합니다.');demand(p.equipment?.[e.id]===undefined,'이미 보유한 장비입니다.');demand(p.dollars>=e.price,'달러가 부족합니다.');p.dollars-=e.price;(p.equipment??={})[e.id]=0;break;}
 case 'upgradeEquipment':{const e=EQUIPMENT.find(e=>e.id===a.equipmentId&&e.era===s.era);demand(e&&p.equipment?.[e.id]!==undefined,'먼저 장비를 구매하십시오.');demand(!Object.entries(p.loadouts||{}).some(([id,slots])=>locks.ships.has(id)&&Object.values(slots).includes(e.id)),'파견 중인 장비는 복귀 후 개량하십시오.');const rank=p.equipment![e.id];demand(rank<3,'최대 개량 단계입니다.');demand(lv>=gearUpgradeLevel(e,rank),'다음 개량 단계의 사령부 레벨이 부족합니다.');const cost=gearUpgradePrice(e,rank);demand(p.dollars>=cost,'달러가 부족합니다.');p.dollars-=cost;p.equipment![e.id]++;break;}
 case 'mountEquipment':{demand(allowed&&p.owned.includes(ship!.id),'보유 함선을 선택하십시오.');const e=EQUIPMENT.find(e=>e.id===a.equipmentId);demand(e&&compatible(e,ship!),'이 함선에 장착할 수 없는 장비입니다.');demand(p.equipment?.[e.id]!==undefined,'먼저 장비를 구매하십시오.');demand(!Object.entries(p.loadouts||{}).some(([id,slots])=>locks.ships.has(id)&&Object.values(slots).includes(e.id)),'파견 중인 함선의 장비는 이동할 수 없습니다.');const loadouts=p.loadouts??={};for(const slots of Object.values(loadouts))if(slots[e.slot]===e.id)delete slots[e.slot];(loadouts[ship!.id]??={})[e.slot]=e.id;break;}
 case 'unmountEquipment':{demand(allowed&&p.owned.includes(ship!.id),'보유 함선을 선택하십시오.');demand(['main','secondary','radar','aircraft','torpedo','engine'].includes(a.slot),'장비 슬롯을 확인하십시오.');if(p.loadouts?.[ship!.id])delete p.loadouts[ship!.id][a.slot as EquipmentSlot];break;}
 case 'resume':{demand(s.active,'재입장할 작전이 없습니다.');if(s.active.engineVersion!==2)recoverInterruptedBattle(s,Date.now(),true);break;}
 case 'hireOfficer':
 case 'officer':{const o=OFFICERS.find(x=>x.id===a.officerId);demand(o,'지휘관을 확인하십시오.');const fleet=profiles(s);const hired=Object.values(fleet).some(p=>p.officers.includes(o.id));demand(hired||Math.max(...Object.values(fleet).map(p=>levelOf(p.xp)))>=o.level,'사령부 레벨이 부족합니다.');
 if(a.action==='officer'){demand(!locks.officers.has(o.id),'작전 중인 지휘관입니다. 복귀 후 배치하십시오.');demand(o.type==='admiral'||!locks.ships.has(p.selected),'작전 중인 함선의 함장은 변경할 수 없습니다.');if(o.type==='captain')demand(!Object.values(fleet).some(p=>Object.entries(p.captains).some(([id,captain])=>captain===o.id&&locks.ships.has(id))),'작전 중인 함선에 배치된 함장입니다.');}
 recruitOfficer(fleet,p,o.id);
 if(a.action==='officer'){if(o.type==='admiral')p.admiral=o.id;else{for(const fp of Object.values(fleet))for(const [id,captain] of Object.entries(fp.captains))if(captain===o.id)delete fp.captains[id];p.captains[p.selected]=o.id;}}break;}
 case 'unassignOfficer':{demand(a.role==='admiral'||a.role==='captain','지휘관 역할을 확인하십시오.');if(a.role==='admiral')p.admiral=null;else{demand(!locks.ships.has(p.selected),'작전 중인 함선의 함장은 변경할 수 없습니다.');delete p.captains[p.selected];}break;}
 case 'port':{const port=PORTS.find(x=>x.id===a.portId);demand(port&&lv>=port.level,'항구가 아직 해금되지 않았습니다.');p.port=port.id;break;}
 case 'start':{availableShip(s,catalog.find(x=>x.id===p.selected)!);demand(MAPS.some(x=>x.id===a.mapId),'전장을 선택하십시오.');demand(Number.isInteger(a.difficulty)&&a.difficulty>=1&&a.difficulty<=5,'난이도를 확인하십시오.');s.active=newBattle(s,catalog,a.mapId,a.difficulty,crypto.getRandomValues(new Uint32Array(1))[0],crypto.randomUUID());if(a.terrainVersion!==TERRAIN_VERSION)delete s.active.terrainVersion;if(hasHullPhysics(a.physicsVersion))s.active.physicsVersion=a.physicsVersion;else delete s.active.physicsVersion;break;}
 case 'forfeit':{const id=s.active?.id;if(s.active?.mode==='campaign')withdrawCampaign(s);s.battleJobs=(s.battleJobs||[]).filter(j=>j.config.id!==id);s.active=null;break;}
 case 'checkpoint':
 case 'returnToPort':
 case 'finish':{
 const old=s.history.find(h=>h.id===a.battleId);if(old)return old;
 if(s.pending?.some(p=>p.report.id===a.battleId))break;
 const jobs=s.battleJobs??=[],job=jobs.find(j=>j.config.id===a.battleId);
 if(job&&job.kind!=='checkpoint')break;
 const c=job?.config||s.active;demand(c&&c.id===a.battleId,'완료할 전투가 없습니다.');
 const next=recordBattle(c,a,job);if(!job)jobs.push(next);break;
 }
 case 'campaignStart':{const slot=campaignSlot(s);demand(!slot.current||slot.current.phase==='over','진행 중인 전역을 먼저 끝내거나 초기화하십시오.');recordCampaign(slot,Date.now());slot.current=createCampaign(String(a.scenario),String(a.nation),a.difficulty,crypto.getRandomValues(new Uint32Array(1))[0],Date.now(),crypto.randomUUID());break;}
 case 'campaignRestart':{const slot=campaignSlot(s),old=slot.current;demand(old,'다시 시작할 전역이 없습니다.');demand(a.campaignId===old.id,'전역이 이미 바뀌었습니다. 화면을 새로고침하십시오.');clearCampaignBattle(s,old.id);recordCampaign(slot,Date.now());slot.current=createCampaign(old.scenario,old.nation,a.difficulty===undefined?old.difficulty:a.difficulty,crypto.getRandomValues(new Uint32Array(1))[0],Date.now(),crypto.randomUUID());break;}
 case 'campaignAbandon':{const slot=campaignSlot(s),old=slot.current;demand(old,'초기화할 전역이 없습니다.');demand(a.campaignId===old.id,'전역이 이미 바뀌었습니다. 화면을 새로고침하십시오.');clearCampaignBattle(s,old.id);recordCampaign(slot,Date.now());slot.current=null;break;}
 case 'campaignOrder':case 'campaignRally':case 'campaignSuggest':case 'campaignEndOrders':case 'campaignEngage':case 'campaignResolve':case 'campaignLand':case 'campaignRepair':case 'campaignRecruit':case 'campaignTransfer':case 'campaignFlagship':{
 const c=campaignSlot(s).current;demand(c,'먼저 시나리오를 시작하십시오.');demand(a.campaignId===c.id&&a.turn===c.turn,'전역이 이미 진행됐습니다. 최신 상황을 확인하십시오.');demand(c.phase!=='battle','진행 중인 해전의 결과를 기다리고 있습니다.');demand(c.phase!=='over','끝난 전역입니다. 다시 시작하십시오.');
 if(a.action==='campaignOrder')orderFleet(c,String(a.fleetId),a.target===null?null:String(a.target));
 else if(a.action==='campaignSuggest')suggestOrders(c);
 else if(a.action==='campaignRally')rallyAllies(c,String(a.zone));
 else if(a.action==='campaignEndOrders')endOrders(c);
 else if(a.action==='campaignResolve')resolveRest(c);
 else if(a.action==='campaignLand')orderLanding(c,String(a.landId));
 else if(a.action==='campaignRepair')rushRepair(c,String(a.shipId));
 else if(a.action==='campaignRecruit')recruitShip(c,String(a.shipId),String(a.fleetId));
 else if(a.action==='campaignTransfer')transferShip(c,String(a.shipId),String(a.fleetId));
 else if(a.action==='campaignFlagship')setFlagship(c,String(a.shipId));
 else s.active=campaignBattle(c,String(a.clashId),catalog,crypto.getRandomValues(new Uint32Array(1))[0],crypto.randomUUID(),Date.now(),s.sandbox);
 break;}
 default:throw new Error('지원하지 않는 명령입니다.');}}

/** Reinforcements still on their way when the battle ended were never damaged. */
const notArrived=(c:BattleConfig,i:number,tick:number)=>(c.campaign?.late?.[i]??0)>tick;
const campaignPending=(s:GameState,id:string)=>s.active?.id===id||s.battleJobs?.some(j=>j.config.id===id)||s.pending?.some(p=>p.report.id===id);
/** A battle that no longer exists (for example after a save import) returns to the clash list. */
function healCampaign(s:GameState){const c=campaignSlot(s).current;if(c?.phase==='battle'&&(!c.battle||!campaignPending(s,c.battle.battleId))){c.phase='clash';c.battle=null;}}
/** Restart and reset drop only this campaign's unfinished battle. Other battles and rewards stay. */
function clearCampaignBattle(s:GameState,campaignId:string){
 if(s.active?.campaign?.id===campaignId)s.active=null;
 s.battleJobs=(s.battleJobs||[]).filter(j=>j.config.campaign?.id!==campaignId);
 s.pending=(s.pending||[]).filter(p=>p.report.campaign?.id!==campaignId);
}
/** Leaving a campaign battle counts as a withdrawal from the last saved moment, not as a free retry. */
function withdrawCampaign(s:GameState){
 const c=s.active!,snapshot=s.battleJobs?.find(j=>j.config.id===c.id)?.snapshot;
 const units=c.ships.map((ship,i)=>({id:ship.id,hp:snapshot&&!notArrived(c,i,snapshot.tick)?Math.max(0,snapshot.units[i].hp/ship.hp):c.startHp?.[i]??1}));
 settleCampaignBattle(campaignSlot(s).current,c.id,c.campaign!.id,'defeat',units,true);
}

function activeReplay(s:GameState):BattleResume|undefined{
 const j=s.battleJobs?.find(j=>j.config.id===s.active?.id&&j.kind==='checkpoint');
 if(!j||j.config.engineVersion!==2)return;
 return {snapshot:j.snapshot as import('./engine').Sim|undefined,events:j.events,ticks:j.ticks};
}
/** Old failed requests never saved manual input. Recover those stranded battles
 * with an AI run of their original fleet/seed, with an explicit user notice. */
export function recoverInterruptedBattle(s:GameState,now=Date.now(),force=false){
 const c=s.active;
 if(!c||(!force&&(c.commandVersion===2||now-c.startedAt<MAX_TICKS*100+60000))||s.battleJobs?.some(j=>j.config.id===c.id))return false;
 (s.battleJobs??=[]).push({config:c,events:[{...neutralInput(),autopilot:true,autoMask:31}],ticks:MAX_TICKS,kind:'recovery',requestedAt:now,cursor:0});
 s.active=null;s.battleNotice='저장 오류로 중단된 이전 전투는 저장된 편성과 자동 조종으로 복구·정산합니다. 저장되지 않은 수동 조작 기록은 복원할 수 없습니다.';return true;
}
/** A request does at most 120 ticks / ~600 ms of simulation, and persists its
 * checkpoint under the same revision as rewards. No full battle replay here. */
export function advanceBattleJobs(s:GameState,now=Date.now(),maxTicks=120,budgetMs=600){
 let changed=false,remaining=maxTicks;const deadline=performance.now()+budgetMs;
 for(const job of s.battleJobs||[]){
  if(remaining<=0||performance.now()>=deadline)break;
  const before=job.snapshot?.tick??0,used=advanceReplay(job,remaining,deadline);remaining-=used;changed=changed||used>0;
  const result=job.snapshot!;
  if(result.tick>=job.ticks||result.result){
   if(job.kind==='returnToPort'&&job.returnTick===undefined&&result.units[0].hp>0){
    job.kind='checkpoint';s.battleNotice='기함이 격침된 후에만 보상을 유지하며 복귀할 수 있습니다.';changed=true;continue;
   }
   if(job.kind==='finish'&&!result.result){job.kind='checkpoint';s.battleNotice='전투가 아직 끝나지 않았습니다.';changed=true;continue;}
   if(job.returnTick===undefined&&result.units[0].hp<=0&&!result.result){
    job.returnTick=result.tick;job.requestedAt=now;job.kind='returnToPort';if(s.active?.id===job.config.id)s.active=null;changed=true;
   }
  }
  if(result.result){
   const readyAt=job.returnTick!==undefined&&job.config.mode!=='campaign'?job.requestedAt+Math.max(0,result.tick-job.returnTick)*100:now;
   if(!(s.pending||[]).some(p=>p.report.id===job.config.id)&&!s.history.some(h=>h.id===job.config.id))
    (s.pending??=[]).push({report:reportFor(job.config,result,readyAt),readyAt,shipIds:job.config.mode==='campaign'?[]:job.config.mode==='raid'?job.config.ships.slice(0,5).map(sh=>sh.id):[job.config.ships[0].id],officerIds:job.config.officerIds||[]});
   if(s.active?.id===job.config.id)s.active=null;
   s.battleJobs=s.battleJobs!.filter(j=>j!==job);changed=true;
  }
  // Waiting checkpoints need no repeated writes.
  if(before===result.tick&&!changed)continue;
 }
 return changed;
}

function reportFor(c:BattleConfig,result:{result:BattleReport['result']|null;tick?:number;retreatAt?:number;units:{hp:number;damage:number;kills:number}[]},at:number):BattleReport{
 if(c.mode==='raid'){const damage=Math.round(result.units.slice(0,5).reduce((n,u)=>n+u.damage,0));return {id:c.id,result:'defeat',map:c.mapId,era:c.era as Era,ship:c.ships[0].name,damage,kills:0,xp:Math.floor(damage*.018),dollars:Math.floor(damage*.65),at,sandbox:c.sandbox,mode:'raid',bossId:c.bossId,raidWeek:c.raidWeek,rewardEras:c.ships.slice(0,5).map(sh=>sh.era)};}
 const winner=result.result==='victory',retreated=result.retreatAt!==undefined;return {...(c.mode==='campaign'?{mode:'campaign' as const,zone:c.campaign!.zone,campaign:{id:c.campaign!.id,retreated,units:c.ships.map((sh,i)=>({id:sh.id,hp:notArrived(c,i,result.tick??0)?c.startHp?.[i]??1:Math.max(0,result.units[i].hp/sh.hp)}))}}:{}),id:c.id,result:result.result!,map:c.mapId,era:c.era as Era,ship:c.ships[0].name,damage:Math.round(result.units[0].damage),kills:result.units[0].kills,xp:Math.round((winner?1000:retreated?0:250)*(1+(c.difficulty-1)*.15)),dollars:Math.round((winner?12000:retreated?0:3500)*(1+c.ships[0].tier*.12)*(1+(c.difficulty-1)*.18)),at,sandbox:c.sandbox};
}
function creditReport(s:GameState,r:BattleReport){
 if(s.history.some(h=>h.id===r.id))return;
 const fleet=r.sandbox?s.devProgress:s.progress;const eras=r.rewardEras?.length?r.rewardEras:[r.era];eras.forEach((era,i)=>{const p=fleet[era];p.xp+=Math.floor(r.xp/eras.length)+(i===0?r.xp%eras.length:0);p.dollars+=Math.floor(r.dollars/eras.length)+(i===0?r.dollars%eras.length:0);});const p=fleet[r.era];p.battles++;if(r.result==='victory')p.wins++;if(r.mode==='raid'){const l=s.operations?.[r.sandbox?'sandbox':'normal'];if(l&&l.raidWeek===r.raidWeek)l.raidDamage+=r.damage;}
 if(r.campaign){const slot=s.campaigns?.[r.sandbox?'sandbox':'normal'];settleCampaignBattle(slot?.current,r.id,r.campaign.id,r.result,r.campaign.units,r.campaign.retreated);delete r.campaign;}
 s.history=[r,...s.history].sort((a,b)=>b.at-a.at).slice(0,40);
}
export function settlePending(s:GameState,now=Date.now()){
 const due=(s.pending||[]).filter(p=>p.readyAt<=now),reports:BattleReport[]=[];
 for(const item of due){if(!s.history.some(h=>h.id===item.report.id)){creditReport(s,item.report);reports.push(item.report);}}
 if(due.length)s.pending=(s.pending||[]).filter(p=>p.readyAt>now);
 return reports;
}
