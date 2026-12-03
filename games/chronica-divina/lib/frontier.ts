import {galaxyOf,galaxyDistance} from './galaxy-data';
import {surfaceBonuses,surfaceControl} from './surface';
import {localiseNationName,canonicalNationName} from './i18n/nation-names';
import type {Locale} from './i18n/locales';
import {buildings,goods,species,hulls,threats} from './cosmos';
import {newBiomes,facilityNames,investmentTier,troopTypes,orbitalWeapons,orbitalBatteryCost,moduleTypes,moduleSlots,moduleCost,invasionTypes,generatedNationName,type Gear,type ModuleKey} from './frontier-data';
import {officers,admiralCandidates,isLeader} from './expansion';
import {resourceCost,materializeRealm,relationKey,requireExpansion,recordExpansion} from './polity';
import {activeFleet,fleetStats,syncActive,expansionTick,winChance,battleChance,facilityLevel} from './operations';
import {idleFleet} from './command';
import {needLocal,safeMarket,spend,note,rng,defense,type State,type Action,type ShipUnit} from './engine';

export type CargoLot={planet:number;qty:number;cost:number};
export type Market={expires:number;stock:Record<number,number>;demand:Record<number,number>;quota:Record<string,number>};
export type Vassal={overlord:string;subject:string;since:number;nextRequest:number;annexed?:boolean};
export type Permission={id:number;subject:string;overlord:string;action:Action;category:string;label?:string;targetName?:string;targetRealm?:string;fleet?:number;origin?:number;status:'pending'|'approved'|'denied';day:number};
export type FrontierFields={frontierVersion:number;cargoLots:Record<number,CargoLot[]>;markets:Record<number,Market>;scrapTokens:number;gear:Gear[];extraction:{planet:number;doneDay:number;credits:number;alloy:number}|null;sovereignty:Record<string,Vassal>;nationalInvestments:Record<string,number>;pressure:Record<string,number>;diplomaticCooldowns:Record<string,number>;permissions:Permission[];nextPermission:number;lastPresence:number;lastRevoltCheck:number;bountyEpoch:number;invasions:{id:number;planet:number;kind:number;power:number;deadline:number;occupied:boolean}[]};
const cap=(n:number,lo=0,hi=100)=>Math.max(lo,Math.min(hi,n));
export const realmId=(s:State,owner:number)=>owner===0?s.activeRealm:owner>0?s.factions[owner-1]?.id||'':'neutral';
export const realmOwner=(s:State,id:string)=>id===s.activeRealm?0:s.factions.some(f=>f.id===id)?s.factions.findIndex(f=>f.id===id)+1:-1;
export const worldRace=(s:State,p:number)=>s.worlds[p].owner===0?s.race:s.worlds[p].owner>0?s.factions[s.worlds[p].owner-1].race:0;
export const worldBiome=(s:State,p:number)=>{const {planets}=galaxyOf(s);return s.worlds[p].terraformed?0:planets[p].biome;};
export const facilityName=(race:number,key:typeof buildings[number]['key'])=>facilityNames[race]?.[key]||buildings.find(b=>b.key===key)!.name;
export function usableWorld(s:State,p:number){return !!s.worlds[p]&&!s.worlds[p].rebellion&&!s.invasions?.some(e=>e.planet===p&&e.occupied);}
export function requireUsable(s:State,p:number){if(!usableWorld(s,p))throw Error('반란 또는 외우주 점령 상태입니다. 행성을 먼저 탈환하세요.');}
export function troopReplenishmentQuote(s:State,p:number,key:string){
 const t=troopTypes.find(t=>t.key===key),w=s.worlds[p];
 if(!t||!w)return {count:0,credits:0,alloy:0};
 const count=Math.max(0,t.cap-w.troops[t.key]);
 return {count,credits:resourceCost(s,t.cost*count),alloy:resourceCost(s,t.alloy*count)};
}
export function orbitalBatteryPower(s:State,p:number,attacker=s.activeRealm){
 const w=s.worlds[p],battery=w?.orbitalBattery,weapon=orbitalWeapons.find(t=>t.key===battery?.weapon);
 if(!battery||!weapon||!w.buildings.shield||!usableWorld(s,p))return 0;
 const fleet=attacker===realmId(s,w.owner)?null:attacker===s.activeRealm?activeFleet(s):s.realmStates[attacker]?.fleets.find(f=>!f.dispatch);
 const units=fleet?.ships||[],matched=units.filter(u=>{const h=hulls[u.hull];return weapon.key==='laser'?['fighter','bomber'].includes(h.category):weapon.key==='missile'?h.category==='warship':weapon.key==='sonic'?(u.modules?.shield||0)>0:['transport','fortress'].includes(h.category);}).length;
 return Math.round(weapon.power*battery.level*(1+(battery.level-1)*.12)*(1+(units.length?weapon.bonus*matched/units.length:0)));
}
export function sandboxLeaderRecruit(s:State,index:number,id:number){
 const f=s.factions[index];return !!(s.sandbox&&f&&id===(f.leader??admiralCandidates(f.race)[0]?.id)&&s.worlds.some(w=>w.owner===index+1));
}
export function administrativeCandidates(s:State,index:number){
 const f=s.factions[index];if(!f)return [];
 const vassal=s.sovereignty[f.id]?.overlord===s.activeRealm;
 return officers.filter(o=>(sandboxLeaderRecruit(s,index,o.id)||vassal&&o.race===f.race&&(s.sandbox||!species[o.race].hidden))&&!s.officers.some(x=>x.id===o.id)&&o.id!==s.admiral.portrait);
}
export function administrativeRecruitReason(s:State,index:number,id:number){
 if(!administrativeCandidates(s,index).some(o=>o.id===id))return '영입 가능한 현재 진영 지도자 또는 속국 인재를 선택하세요.';
 if(sandboxLeaderRecruit(s,index,id))return null;
 if(s.worlds.some(w=>w.rebellion?.subject===s.factions[index].id))return '반란 진압 후 속국 인재를 영입하세요.';
 if(officers[id].race===4&&s.race!==4)return '카빌라 개체는 정신조종으로만 통제할 수 있습니다.';
 return null;
}
export function resetLiberatedWorld(s:State,p:number){
 const w=s.worlds[p];w.development=1;w.investment=0;w.investments={};w.garrison=50;w.troops={infantry:0,elite:0,armor:0,air:0};w.stability=50;w.orbitalBattery=null;
 for(const b of buildings)w.buildings[b.key]=0;delete s.markets[p];
 for(const profile of [s,...Object.values(s.realmStates)]){
  profile.shipyard=profile.shipyard.filter(o=>o.planet!==p);
  if(profile.forgeJob?.planet===p)profile.forgeJob=null;
  if(profile.officeJob?.planet===p)profile.officeJob=null;
  if(profile.expedition?.planet===p)profile.expedition=null;
  if(profile.extraction?.planet===p)profile.extraction=null;
  delete profile.loungeVisits[p];
 }
}
export function worldModifiers(s:State,p:number){
 const w=s.worlds[p],race=worldRace(s,p),biome=worldBiome(s,p),def=newBiomes[biome-8];let city=1,troops=1,fleet=1,resources=1,alloy=1,food=1;
 if(race!==4&&def){const aligned=def.races.includes(race);if(biome===12){if(aligned)alloy=1.45;}else if(biome===13){if(aligned)food=1.5;}else if(aligned){const n=biome<10?.3:biome===14?.2:.25;city+=n;troops+=n;fleet+=n;resources+=n+.05;}else if(biome<10){resources=1.8;city=.65;troops=.65;}}
 const own=realmId(s,w.owner),ownTier=investmentTier(w.investments?.[own]||0);let enemyTier=0;
 if(race!==4)for(const [id,total] of Object.entries(w.investments||{})){if(id!==own&&id!=='neutral')enemyTier=Math.max(enemyTier,investmentTier(total));}
 const investment=Math.max(.5,1+ownTier*.1-enemyTier*.1);city*=investment;troops*=investment;fleet*=investment;
 if(race===4){resources*=1.15;troops*=1.15;fleet*=1.15;}if(race===14)resources*=.75;
 const surface=surfaceBonuses(s,p);resources*=1+surface.production;troops*=1+surface.defense;
 return {city,troops,fleet,resources,alloy,food,investment,aligned:race!==4&&!!def?.races.includes(race),beneficiaries:def?.races||[]};
}
export function troopPower(s:State,p:number){return troopTypes.reduce((sum,t)=>sum+(s.worlds[p].troops?.[t.key]||0)*t.power,0);}
export const nationalKey=(actor:string,target:string)=>actor+'>'+target;
export function nationalWeakness(s:State,attacker:string,target:string){const owner=realmOwner(s,attacker);if(owner>=0&&(owner===0?s.race:s.factions[owner-1]?.race)===4)return 1;return 1-investmentTier(s.nationalInvestments?.[nationalKey(target,attacker)]||0)*.02;}
export function targetInfluence(s:State,owner:number){if(owner<1||!s.worlds.some(w=>w.owner===owner)||s.factions[owner-1]?.race===4)return 0;const id=realmId(s,owner),national=investmentTier(s.nationalInvestments[nationalKey(s.activeRealm,id)]||0)*16;const holdings=s.worlds.filter(w=>w.owner===owner);const planetary=holdings.length?holdings.reduce((n,w)=>n+investmentTier(w.investments?.[s.activeRealm]||0)*16,0)/holdings.length:0;return cap(Math.max(national,planetary)+(s.pressure[nationalKey(s.activeRealm,id)]||0));}
export function subjugation(s:State,owner:number){const id=realmId(s,owner),origins=s.worlds.filter(w=>w.originRealm===id),taken=origins.filter(w=>realmId(s,w.owner)===s.activeRealm).length,occupation=origins.length?taken/origins.length:0,influence=owner>0&&s.worlds.some(w=>w.owner===owner)?targetInfluence(s,owner):0;return {occupation,influence,eligible:owner>0&&s.worlds.some(w=>w.owner===owner)&&(occupation>=.7||influence>=80),vassal:s.sovereignty?.[id]};}
export function localGoods(s:State,p:number){const biome=worldBiome(s,p),race=worldRace(s,p);return goods.map((g,i)=>({g,i})).filter(({g})=>g.biome===biome&&(g.race===undefined||g.race===race)).map(x=>x.i);}
export function tariff(s:State,p:number){const owner=s.worlds[p].owner;if(owner<=0)return owner===0?.06:.08;const d=s.diplomacy[owner-1],rep=d.relation,discount=rep>=90?.18:rep>=60?.13:rep>=30?.08:rep>=10?.04:rep<-60?-.15:rep<-30?-.09:rep<0?-.05:0;return Math.max(.01,.28-discount-investmentTier(s.nationalInvestments?.[nationalKey(s.activeRealm,realmId(s,owner))]||0)*.01-(d.treaty==='alliance'?.04:0));}
export function marketCapacity(s:State,p:number,item:number){const g=goods[item],w=s.worlds[p],{food,city}=worldModifiers(s,p);return Math.round((70+w.development*12+w.buildings.exchange*25*city)*(g.race!==undefined?.45:1)*(worldBiome(s,p)===13?food:1)*surfaceControl(s,p).resources);}
export function marketAt(s:State,p:number,now:number){let m=s.markets?.[p];if(!m||now>=m.expires){m={expires:now+30*60_000,stock:{},demand:{},quota:{alloy:Math.floor(250*surfaceControl(s,p).resources),science:Math.floor(180*surfaceControl(s,p).resources),influence:[8,9,11].includes(worldBiome(s,p))?Math.floor(80*surfaceControl(s,p).resources):0}};for(let i=0;i<goods.length;i++){m.stock[i]=localGoods(s,p).includes(i)?marketCapacity(s,p,i):0;m.demand[i]=marketCapacity(s,p,i)*2;}}else m={...m,stock:{...m.stock},demand:{...m.demand},quota:{...m.quota}};for(let i=0;i<goods.length;i++){m.stock[i]=Math.min(m.stock[i]??0,marketCapacity(s,p,i));m.demand[i]=Math.min(m.demand[i]??0,marketCapacity(s,p,i)*2);}m.quota.alloy=Math.min(m.quota.alloy,Math.floor(250*surfaceControl(s,p).resources));m.quota.science=Math.min(m.quota.science,Math.floor(180*surfaceControl(s,p).resources));m.quota.influence=Math.min(m.quota.influence,[8,9,11].includes(worldBiome(s,p))?Math.floor(80*surfaceControl(s,p).resources):0);return m;}
export function ensureMarket(s:State,p:number,now:number){s.markets[p]=marketAt(s,p,now);return s.markets[p];}
export function cargoDistance(s:State,p:number,item:number){const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);const lots=s.cargoLots?.[item]||[],total=lots.reduce((a,l)=>a+l.qty,0);return total?lots.reduce((a,l)=>a+l.qty*(l.planet===p?0:Math.max(1,starDistance(planets[l.planet].system,planets[p].system))),0)/total:0;}
export function frontierQuote(s:State,p:number,item:number,tradeBonus:number){const g=goods[item],rate=tariff(s,p),distance=cargoDistance(s,p,item);const ask=Math.ceil(g.base*.94*(1+rate)),raw=Math.floor(g.base*.7*(1+distance/40)*(1+tradeBonus)*(1-rate)),bid=distance===0?Math.min(Math.floor(resourceCost(s,ask)*.8),raw):raw;return {ask,bid:Math.max(1,bid),distance,tariff:rate};}
export function consumeLots(s:State,item:number,n:number){const list=s.cargoLots[item]||[],total=list.reduce((a,l)=>a+l.qty,0),ratio=total?Math.max(0,(total-n)/total):0;s.cargoLots[item]=list.map(l=>({...l,qty:l.qty*ratio,cost:l.cost*ratio})).filter(l=>l.qty>.000001);}
export function equipmentStats(unit:ShipUnit){const h=hulls[unit.hull],m=unit.modules||{},weapon=m.weapon||0,shield=m.shield||0,armor=m.armor||0,engine=m.engine||0;return {...h,power:h.power*(1+weapon*.08),hp:Math.round(h.hp*(1+shield*.06+armor*.04)),armor:h.armor+armor,range:h.range*(1+engine*.05),speed:h.speed*(1+engine*.05)};}
export function gateLocations(s:State){const map=galaxyOf(s);return [...new Set([s.capital,...s.factions.map(f=>f.home*3),...map.centralGates,...map.extraGates])];}
export function gateBlock(s:State,p:number){if(!gateLocations(s).includes(p))return '관문이 없는 행성입니다.';const owner=s.worlds[p].owner;if(owner>0&&(s.diplomacy[owner-1].treaty==='war'||s.race===4||worldRace(s,p)===4))return '전시 폐쇄: 상대국 점령지 워프게이트는 이용할 수 없습니다.';if(!usableWorld(s,p))return '관문이 반란·점령으로 봉쇄되었습니다.';return null;}
// Faction short names used to be the first seven characters of the full name ('자유 항성 약'), which no
// language table knows. Event lines now carry the full name; stored lines and shorts are repaired once.
const escapeRe=(v:string)=>v.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
function repairTruncatedShorts(profile:State){
 const fixes:[RegExp,string][]=[];
 for(const f of profile.factions??[]){if(typeof f.short==='string'&&typeof f.name==='string'&&f.name.length>7&&f.short!==f.name&&f.short===f.name.slice(0,7)){fixes.push([new RegExp(escapeRe(f.short)+'(?!'+escapeRe(f.name.slice(7))+')','gu'),f.name]);f.short=f.name;}}
 if(fixes.length&&Array.isArray(profile.log))profile.log=profile.log.map(l=>{if(typeof l?.text!=='string')return l;let text=l.text;for(const [re,name] of fixes)text=text.replace(re,name);return text===l.text?l:{...l,text};});
}
export function ensureFrontier(s:State,now:number){
 for(const faction of s.factions){const name=canonicalNationName(faction.name);if(name!==faction.name){faction.name=name;faction.short=name;}}
 for(const profile of [s,...Object.values(s.realmStates||{})])repairTruncatedShorts(profile as State);

 s.sovereignty??={};s.nationalInvestments??={};s.pressure??={};s.diplomaticCooldowns??={};s.permissions??=[];s.nextPermission??=1;s.lastPresence??=now;s.lastRevoltCheck??=now;s.bountyEpoch??=Math.floor(now/600_000);s.invasions??=[];
 for(const profile of [s,...Object.values(s.realmStates||{})]){
  profile.name=canonicalNationName(profile.name);
  profile.domesticReputation??=0;profile.markets??={};profile.cargoLots??={};profile.scrapTokens??=0;profile.gear??=[];profile.extraction??=null;
  const pad=(a:number[]|undefined)=>Array.from({length:goods.length},(_,i)=>a?.[i]||0);
  profile.cargo=pad(profile.cargo);profile.cargoCost=pad(profile.cargoCost);
  for(const f of profile.fleets){f.cargo=pad(f.cargo);f.costs=pad(f.costs);f.lots??=f.id===profile.activeFleet?structuredClone(profile.cargoLots):{};for(const [i,n] of f.cargo.entries())if(n&&!f.lots[i])f.lots[i]=[{planet:f.planet,qty:n,cost:f.costs[i]}];for(const u of f.ships){u.modules??={};u.ready??={};}
   if(!profile.frontierVersion){const oldMax=f.ships.reduce((sum,u)=>{const h=hulls[u.hull],old=u.hull<6?h.hp*2:Math.round(1.44**(h.tier-1)*({fighter:65,transport:150,bomber:110,warship:145,fortress:4000}[h.category]));return sum+old;},0),max=Math.round(f.ships.reduce((sum,u)=>sum+equipmentStats(u).hp,0)*(profile.race===4?1.15:1));f.hp=Math.max(1,Math.round(Math.min(1,f.hp/oldMax)*max));f.fuel=Math.min(f.fuel,...f.ships.map(u=>hulls[u.hull].fuel));}
  }
  if(!profile.frontierVersion){const f=profile.fleets.find(f=>f.id===profile.activeFleet)!;profile.hp=f.hp;profile.fuel=f.fuel;profile.frontierVersion=1;}
  for(const [i,n] of profile.cargo.entries())if(n&&!profile.cargoLots[i])profile.cargoLots[i]=[{planet:profile.planet,qty:n,cost:profile.cargoCost[i]}];
 }
 for(const [p,w] of s.worlds.entries()){w.originRealm??=realmId(s,w.owner);w.investments??={};w.troops??={infantry:0,elite:0,armor:0,air:0};if(w.native===undefined)w.native=w.owner<0&&Math.floor(p/3)!==Math.floor(s.capital/3)?(p+s.rng)%3===0?'monsters':(p+s.rng)%3===1?'tribes':null:null;w.rebellion??=null;w.orbitalBattery??=null;}
 return s;
}
export function prepareNewGalaxy(s:State,locale:Locale='ko'){
 // The new-game roster already respects the requested count and unique species.
 s.realmColors??={};
 for(const f of s.factions){const name=generatedNationName(f.race,rng(s))||f.name;f.name=localiseNationName(name,locale);f.short=f.name;const candidates=admiralCandidates(f.race);f.leader=candidates[Math.floor(rng(s)*candidates.length)]?.id;s.realmColors[f.id]=f.color;}
 for(const [p,w] of s.worlds.entries()){w.originRealm=realmId(s,w.owner);w.native=w.owner<0&&Math.floor(p/3)!==Math.floor(s.capital/3)?(p+s.rng)%3===0?'monsters':(p+s.rng)%3===1?'tribes':null:null;}
}
const permissionGroups={
 '정책':['sectorSurvey','sectorDevelop','reform','civic','proclaim','build','research','planetInvest','nationalInvest','hiveOperation','castMagic','invest','claim','forge','work','explore','megaBuild','megaUpgrade','megaRepair','extractHive','renameNation','hireOfficer','refreshOfficers','recruitVassal','vassalResources','devClaim','devCrew','devFinish'],
 '군사':['megaAttack','sectorSuppress','sectorStart','travel','reroute','warp','dispatch','attack','invade','reinforce','trainTroop','upgradeBattery','switchBattery','buildShip','buyShip','fireSuper','shortWarp','defendIncursion','clearNatives','buildSuper','weapon','combatSkill','createFleet','escort','dispatchAdjust','mindControl','transferShip','assignOfficer','sellShip','scrapShip','buyModule','equipModule','removeModule','survey','suppressRevolt','repair','refuel','serviceFleet','serviceAll','resolve','contain','devTeleport','devGrantShip','devRestore','devSeverHiveCore'],
 '외교':['diplomacy','subjugate','annex','propaganda','coerce'],
};
export const permissionCategory=(a:Action)=>Object.entries(permissionGroups).find(([,actions])=>actions.includes(a.type))?.[0];
const permissionLabels:Record<string,string>={travel:'항해',reroute:'행선지 변경',warp:'관문 도약',shortWarp:'단거리 워프',claim:'행성 개척',invade:'행성 침공',attack:'함대 공격',planetInvest:'행성 투자',nationalInvest:'국가 투자',invest:'행성 투자',dispatch:'함대 파견',dispatchAdjust:'파견 변경',build:'시설 건설',research:'기술 연구',reform:'통치 체제 변경',civic:'시민 단계 발전',proclaim:'국가 선포',buildShip:'함선 건조',buyShip:'함선 건조',megaBuild:'거대구조물 건설',megaUpgrade:'거대구조물 확장',megaRepair:'거대구조물 수리',megaAttack:'거대구조물 공격',hireOfficer:'인재 영입',recruitVassal:'속국 인재 영입',refreshOfficers:'방문 인재 교체',diplomacy:'외교',subjugate:'속국화',annex:'국가 합병',propaganda:'여론전',coerce:'정부 타협',devTeleport:'개발자 도약',devClaim:'개발자 지배권 확보',devGrantShip:'함선 즉시 취역',devRestore:'함대 복구',devCrew:'인재 영입',devFinish:'즉시 완료',devSeverHiveCore:'군체 중추 연결 단절'};
export const permissionLabel=(r:Pick<Permission,'action'|'category'|'label'>)=>r.label||permissionLabels[r.action.type]||r.category;
const nationOrder=(a:Action)=>['nationalInvest','diplomacy','subjugate','annex','propaganda','coerce','recruitVassal','vassalResources'].includes(a.type)||(a.type==='hiveOperation'&&a.mode==='nation');
const planetOrder=(a:Action)=>['travel','reroute','warp','claim','invade','planetInvest','invest','dispatch','build','reinforce','trainTroop','upgradeBattery','switchBattery','clearNatives','sectorSurvey','sectorDevelop','sectorStart','sectorSuppress','devTeleport','devClaim'].includes(a.type);
const orderSignature=(a:Action)=>JSON.stringify(Object.fromEntries(Object.entries(a).sort(([a],[b])=>a.localeCompare(b))));
export function subjectPermissions(s:State){const v=s.sovereignty[s.activeRealm];return v?s.permissions.filter(r=>r.subject===s.activeRealm&&r.overlord===v.overlord&&r.action.type!=='vassalOrder'):[];}
export function orderPermission(s:State,a:Action){
 const signature=orderSignature(a);
 return subjectPermissions(s).find(r=>orderSignature(r.action)===signature&&r.status!=='denied'&&(r.fleet===undefined||r.fleet===s.activeFleet)&&(r.origin===undefined||r.origin===s.planet)&&(!r.targetRealm||r.targetRealm===s.factions[a.target??-1]?.id));
}
export function approvalGate(s:State,a:Action){const {planets}=galaxyOf(s);
 const v=s.sovereignty[s.activeRealm],category=permissionCategory(a);if(!v||!category)return false;
 if(a.type.startsWith('dev')&&!s.sandbox)throw Error('개발자 샌드박스에서만 사용할 수 있습니다.');
 const request=orderPermission(s,a);
 if(request?.status==='approved'){s.permissions=s.permissions.filter(r=>r!==request);return false;}
 if(!request){
  const nation=nationOrder(a)?s.factions[a.target??-1]:undefined;
  const targetName=nation?.name||(planetOrder(a)?planets[a.target??s.planet]?.name:undefined);
  s.permissions.push({id:s.nextPermission++,subject:s.activeRealm,overlord:v.overlord,action:{...a},category,label:permissionLabels[a.type]||category,targetName,targetRealm:nation?.id,fleet:s.activeFleet,origin:s.planet,status:'pending',day:s.day});
 }
 note(s,`지배국에 ${category} 허가를 요청했습니다. 승인 후 같은 명령을 실행하세요.`,'diplomacy');return true;
}
// AI rulers deliberate for a game day. Human rulers and paused AI never
// approve automatically, and an approval never executes the subject's order.
export function reviewAIPermissions(s:State){
 if(s.aiPaused||s.paused)return;
 for(const r of s.permissions){
  if(r.status!=='pending'||r.action.type==='vassalOrder'||s.day<=r.day||s.sovereignty[r.subject]?.overlord!==r.overlord)continue;
  if(s.multiplayer?s.multiplayer.players[r.overlord]?.human:r.overlord===s.activeRealm)continue;
  const owner=realmOwner(s,r.overlord);if(owner<0||!s.worlds.some(w=>w.owner===owner))continue;
  const a=r.action,planet=a.target??r.origin;
  const hostileNation=['subjugate','annex','coerce','propaganda'].includes(a.type)||a.type==='diplomacy'&&a.mode==='war';
  const hostilePlanet=['invade','devClaim','fireSuper','planetInvest'].includes(a.type);
  const targetsOverlord=hostileNation&&r.targetRealm===r.overlord||hostilePlanet&&planet!==undefined&&realmId(s,s.worlds[planet]?.owner??-1)===r.overlord;
  r.status=targetsOverlord?'denied':'approved';
  if(r.subject===s.activeRealm)note(s,targetsOverlord?'지배국이 요청을 거절했습니다.':'지배국이 요청을 승인했습니다. 같은 명령을 다시 실행하세요.','diplomacy');
 }
}
export function recordAttack(s:State,owner:number){if(owner<1)return;const d=s.diplomacy[owner-1];if(s.factions[owner-1]?.race!==14)d.relation=Math.max(-100,d.relation-20);d.treaty='war';}
function releaseVassal(s:State,id:string,now:number){const v=s.sovereignty[id];if(!v)return;delete s.sovereignty[id];s.permissions=s.permissions.filter(r=>r.subject!==id);const key=relationKey(v.overlord,id);s.diplomaticCooldowns[key]=now+30*60_000;s.relations[key]={relation:-25,treaty:'none',budget:2500};const other=s.activeRealm===v.overlord?id:s.activeRealm===id?v.overlord:null;if(other){const i=s.factions.findIndex(f=>f.id===other);if(i>=0)s.diplomacy[i]={...s.relations[key]};}for(const w of s.worlds)if(w.rebellion?.subject===id)w.rebellion=null;note(s,'반란을 진압하지 못했습니다. 속국이 독립하여 30분 동안 외교를 거부합니다.','danger');}
export function presenceTick(s:State,now:number){const {planets}=galaxyOf(s);
 const online=s.started&&now>=s.lastPresence&&now-s.lastPresence<=15_000;
 for(const w of s.worlds)if(w.rebellion&&now>=w.rebellion.deadline)releaseVassal(s,w.rebellion.subject,now);
 if(online&&!s.paused&&now-s.lastRevoltCheck>=60_000){s.lastRevoltCheck=now;const targets=Object.values(s.sovereignty).filter(v=>v.overlord===s.activeRealm&&!s.worlds.some(w=>w.rebellion?.subject===v.subject));if(targets.length&&rng(s)<.05){const v=targets[Math.floor(rng(s)*targets.length)],options=s.worlds.map((w,p)=>({w,p})).filter(({w,p})=>realmId(s,w.owner)===v.subject&&usableWorld(s,p)&&!s.surface?.boards[p]?.rebellion);if(options.length){const {w,p}=options[Math.floor(rng(s)*options.length)];w.rebellion={subject:v.subject,deadline:now+3_600_000};note(s,`${planets[p].name} 속국 반란! 1시간 안에 재공격하거나 수뇌부를 매수하세요.`,'danger');}}}else if(!online&&now-s.lastPresence>15_000)s.lastRevoltCheck=now;
 if(now-s.lastPresence>=5000)s.lastPresence=now;
 const epoch=Math.floor((now-(s.surface?.wallOffset??0))/600_000);if(s.started&&epoch>s.bountyEpoch){s.bountyEpoch=epoch;const protectedPlanet=s.combat?.planet??s.surface?.operation?.planet;s.hostiles=s.hostiles.filter(h=>threats[h.kind].kind!=='우주해적'||h.planet===protectedPlanet);const pool=planets.filter(p=>p.id!==s.capital&&p.id!==protectedPlanet&&!s.hostiles.some(h=>h.planet===p.id));for(let n=0;n<Math.min(6,pool.length);n++){const i=Math.floor(rng(s)*pool.length),p=pool.splice(i,1)[0],kind=rng(s)<.5?0:1;s.hostiles.push({planet:p.id,kind,hp:threats[kind].hp});}note(s,'현상금 게시판 갱신: 새로운 해적 함대의 위치가 확인되었습니다.','event');}
 ensureMarket(s,s.planet,now);
}
export function frontierRealmTick(s:State){if(s.extraction&&s.day>=s.extraction.doneDay){const job=s.extraction;if(usableWorld(s,job.planet)&&s.worlds[job.planet].owner===0){s.credits+=job.credits;s.alloy+=job.alloy;note(s,`자원 추출 군체 회수: ${job.credits} Cr · 합금 ${job.alloy}.`,'colony');}s.extraction=null;}}
export function frontierTick(s:State){const {planets}=galaxyOf(s);
 if(!s.started)return;
 if(s.invasions.length<3&&rng(s)<.006){const pool=planets.filter(p=>s.worlds[p.id].owner>=0&&!s.invasions.some(e=>e.planet===p.id)&&!s.worlds[p.id].rebellion&&!s.surface?.boards[p.id]?.rebellion);if(pool.length){const p=pool[Math.floor(rng(s)*pool.length)],kind=Math.floor(rng(s)*3);s.invasions.push({id:s.nextEvent++,planet:p.id,kind,power:invasionTypes[kind].power+s.day*.4,deadline:s.day+12,occupied:false});note(s,`${invasionTypes[kind].name}이 ${p.name}으로 접근합니다. 12일 안에 함대나 병력으로 막으세요.`,'danger');}}
 for(const e of [...s.invasions])if(!e.occupied&&s.day>=e.deadline){if(defense(s,e.planet,'external')>=e.power){s.invasions=s.invasions.filter(x=>x!==e);note(s,`${planets[e.planet].name} 방어군이 외우주 침공을 격퇴했습니다.`,'war');}else{e.occupied=true;note(s,`${planets[e.planet].name}이 ${invasionTypes[e.kind].kind}에게 점령되었습니다. 시설과 생산이 중단됩니다.`,'danger');}}
 if(s.aiPaused)return;
 reviewAIPermissions(s);
 for(const v of Object.values(s.sovereignty)){if(v.annexed||v.subject===s.activeRealm||s.day<v.nextRequest)continue;v.nextRequest=s.day+20;if(s.permissions.some(r=>r.subject===v.subject&&r.status==='pending'))continue;const category=['정책','군사','외교'][Math.floor(rng(s)*3)];s.permissions.push({id:s.nextPermission++,subject:v.subject,overlord:v.overlord,action:{type:'vassalOrder',mode:category},category,status:'pending',day:s.day});}
 const history=s.permissions.filter(r=>r.status==='denied'||r.action.type==='vassalOrder'&&r.status==='approved').slice(-60);
 s.permissions=s.permissions.filter(r=>r.status==='pending'||r.status==='approved'&&r.action.type!=='vassalOrder'||history.includes(r));
}
export function frontierAction(s:State,a:Action,now:number):boolean{const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 const p=a.target??s.planet;
 if(a.type==='invest'&&s.worlds[p]?.owner>0)return frontierAction(s,{...a,type:'planetInvest',amount:2000},now);
 if(a.type==='refreshMarket'){safeMarket(s);requireUsable(s,s.planet);if(s.race===4)throw Error('추출 군체는 교역하지 않습니다.');if(!facilityLevel(s,s.planet,'exchange'))throw Error('교역 시설이 필요합니다.');spend(s,{credits:1200,alloy:60,science:40,influence:20});delete s.markets[s.planet];ensureMarket(s,s.planet,now);note(s,'교역 재고·매입 수요·모든 제한 자원 수량을 갱신했습니다.','trade');return true;}
 if(a.type==='buyResource'){safeMarket(s);requireUsable(s,s.planet);if(s.race===4||!facilityLevel(s,s.planet,'exchange'))throw Error('이 교역 시설을 이용할 수 없습니다.');const key=a.key as 'alloy'|'science'|'influence',m=ensureMarket(s,s.planet,now),n=a.amount!;if(!['alloy','science','influence'].includes(key)||!Number.isInteger(n)||n<=0||n>(m.quota[key]||0))throw Error('제한 자원 수량을 확인하세요.');spend(s,{credits:n*({alloy:18,science:24,influence:36}[key])*(1+tariff(s,s.planet))});s[key]+=n;m.quota[key]-=n;note(s,'교역소 제한 자원 구매를 완료했습니다.','trade');return true;}
 if(a.type==='extractHive'){needLocal(s,p);requireUsable(s,p);if(s.race!==4||s.worlds[p].owner!==0||!s.worlds[p].buildings.exchange||s.extraction)throw Error('대기 중인 자원 추출 군체가 필요합니다.');spend(s,{science:40,alloy:30});s.extraction={planet:p,doneDay:s.day+5,credits:1000+s.worlds[p].development*100,alloy:100+s.worlds[p].buildings.exchange*50};note(s,'추출 군체가 5일 동안 자원을 채취하고 잉여 생체물을 자금으로 전환합니다.','colony');return true;}
 if(a.type==='upgradeBattery'||a.type==='switchBattery'){
  const w=s.worlds[p],weapon=orbitalWeapons.find(t=>t.key===a.key),current=w?.orbitalBattery,switching=a.type==='switchBattery';
  if(!w||w.owner!==0||!w.buildings.shield||!weapon)throw Error('지배 행성의 궤도 방어 시설과 무기 타입을 선택하세요.');
  requireUsable(s,p);if(s.combat)throw Error('교전이 끝난 후 궤도 포대를 정비하세요.');
  if(switching){if(!current||current.weapon===weapon.key)throw Error('설치된 포대의 다른 무기 타입을 선택하세요.');}
  else {if(current&&current.weapon!==weapon.key)throw Error('무기 교체 후 강화하세요.');if((current?.level||0)>=10)throw Error('궤도 포대는 최대 10단계입니다.');}
  const level=switching?current!.level:(current?.level||0)+1;
  spend(s,orbitalBatteryCost(level,switching));w.orbitalBattery={weapon:weapon.key,level};
  note(s,`${planets[p].name}: ${weapon.name} ${level}단계 ${switching?'무기 교체':current?'강화':'설치'}. 침공 시 자동 방어합니다.`,'war');return true;
 }
 if(a.type==='trainTroop'){
  const t=troopTypes.find(t=>t.key===a.key),w=s.worlds[p];if(!w||w.owner!==0||!t||!w.buildings.shield)throw Error('지배 행성의 방어 시설과 병과를 선택하세요.');requireUsable(s,p);
  if(a.mode!==undefined&&a.mode!=='max')throw Error('병력 보충 방식을 확인하세요.');
  const remaining=troopReplenishmentQuote(s,p,t.key).count;if(!remaining)throw Error('이 병과의 주둔 한도입니다.');
  const count=a.mode==='max'?remaining:1;spend(s,{credits:t.cost*count,alloy:t.alloy*count});w.troops[t.key]+=count;
  note(s,`${planets[p].name}: ${t.name} ${t.count*count}기 배치.`,'war');return true;
 }
 if(a.type==='planetInvest'||a.type==='nationalInvest'||a.type==='hiveOperation'){
  const national=a.type==='nationalInvest'||a.type==='hiveOperation'&&a.mode==='nation',owner=national?p+1:s.worlds[p]?.owner;if(owner===undefined||owner<0||owner>s.factions.length)throw Error('국가 또는 소유 행성을 선택하세요.');if(owner>0&&!s.worlds.some(w=>w.owner===owner))throw Error('이미 소멸한 국가입니다.');const target=realmId(s,owner),race=owner===0?s.race:s.factions[owner-1]?.race,hive=a.type==='hiveOperation';if(hive?(s.race!==4||owner===0||race===4):(s.race===4||race===4))throw Error('카빌라는 투자와 사절을 거부합니다. 군체는 전용 잠입 작전을 사용하세요.');if(owner>0&&!hive&&(s.diplomaticCooldowns[relationKey(s.activeRealm,target)]||0)>now)throw Error('독립 직후 외교 거부 기간입니다.');const facility=national?'government':'office';if(!s.worlds.some((w,i)=>w.owner===0&&w.buildings[facility]>0&&usableWorld(s,i)))throw Error('지배 행성의 '+facilityName(s.race,facility)+' 시설이 필요합니다.');const amount=a.amount??2000;if(!Number.isInteger(amount)||amount<2000||amount>60000)throw Error('투자 자원 규모는 2,000~60,000입니다.');if(hive&&!['mutant','spore','veil'].includes(a.key||''))throw Error('변이체·포자·정신파 작전을 선택하세요.');const key=nationalKey(s.activeRealm,target),before=national?s.nationalInvestments[key]||0:s.worlds[p].investments[s.activeRealm]||0;if(before>=60000)throw Error('최고 투자 단계입니다.');const payment=Math.min(amount,60000-before);spend(s,hive?{alloy:payment*.08,science:payment*.07,influence:payment*.015}:{credits:payment,alloy:payment*.015,influence:payment*.004});if(national)s.nationalInvestments[key]=before+payment;else {requireUsable(s,p);s.worlds[p].investments[s.activeRealm]=before+payment;if(owner>0)s.worlds[p].investment=Math.max(s.worlds[p].investment,investmentTier(before+payment));}
  if(owner>0){const d=s.diplomacy[owner-1],delta=Math.min(25,payment/500);d.relation=cap(d.relation+(hive?(a.key==='veil'?delta:-delta):national?delta:-delta),-100,100);if(hive){s.pressure[key]=cap((s.pressure[key]||0)+(a.key==='mutant'?payment/1000:payment/2000));d.treaty='war';}}else{s.influence+=payment*.005;s.domesticReputation=cap((s.domesticReputation||0)+payment/1000);}
  note(s,`${hive?'군체 '+({mutant:'변이체 첩자 잠입',spore:'포자 살포',veil:'정신파 장막'}[a.key!]||'특수 작전'):'자원 투자'} ${investmentTier(before+payment)}단계 · ${national?'국가 전체 (행성 효과의 20%)':planets[p].name}.`,'diplomacy');return true;
 }
 if(a.type==='propaganda'||a.type==='coerce'){const f=s.factions[p];if(!f||!s.worlds.some(w=>w.owner===p+1)||s.race===4||f.race===4)throw Error('카빌라에는 외교·정신적 영향력을 행사할 수 없습니다.');if((s.diplomaticCooldowns[relationKey(s.activeRealm,f.id)]||0)>now)throw Error('독립 직후 외교 거부 기간입니다.');spend(s,{credits:1500,science:a.mode==='mind'?200:0,influence:50});const key=nationalKey(s.activeRealm,f.id);if(a.type==='propaganda'){s.diplomacy[p].relation=cap(s.diplomacy[p].relation+12,-100,100);s.pressure[key]=cap((s.pressure[key]||0)+5);}else{const gain=a.mode==='mind'?18*(1-species[f.race].resistance):10;s.pressure[key]=cap((s.pressure[key]||0)+gain);s.diplomacy[p].relation=cap(s.diplomacy[p].relation+(a.mode==='mind'?-12:5),-100,100);}note(s,`${f.name} 여론·정부 영향력 ${Math.floor(targetInfluence(s,p+1))}%.`,'diplomacy');return true;}
 if(a.type==='subjugate'||a.type==='annex'){const f=s.factions[p],q=subjugation(s,p+1);if(!f||!q.eligible&&!q.vassal||q.vassal&&q.vassal.overlord!==s.activeRealm||s.sovereignty[s.activeRealm])throw Error('70% 점령 또는 영향력 80%가 필요하며 다른 국가의 속국은 편입할 수 없습니다.');if(f.controlLost)throw Error('붕괴한 군체 정부는 속국화할 수 없습니다.');if(s.worlds.some(w=>w.rebellion?.subject===f.id))throw Error('속국 반란을 먼저 진압하세요.');if(a.type==='annex')requireExpansion(s);spend(s,{credits:4000,influence:120});materializeRealm(s,p);if(a.type==='annex'){recordExpansion(s);for(const w of s.worlds)if(w.owner===p+1){w.owner=0;w.rebellion=null;}s.sovereignty[f.id]={overlord:s.activeRealm,subject:f.id,since:s.day,nextRequest:s.day,annexed:true};note(s,`${f.name}을 합병했습니다. 영토와 시설이 편입되었습니다.`,'empire');}else{s.sovereignty[f.id]={overlord:s.activeRealm,subject:f.id,since:s.day,nextRequest:s.day+10};s.diplomacy[p].treaty='alliance';s.diplomacy[p].relation=30;note(s,`${f.name}을 속국으로 편입했습니다. 정책·군사·외교 허가권과 자원·인재 이용권을 확보했습니다.`,'empire');}return true;}
 if(a.type==='vassalResources'){const f=s.factions[p],v=f&&s.sovereignty[f.id];if(!v||v.overlord!==s.activeRealm)throw Error('자국 속국을 선택하세요.');if(s.worlds.some(w=>w.rebellion?.subject===f.id))throw Error('반란 진압 후 자원을 징발하세요.');const saved=s.realmStates[f.id];if(saved){for(const k of ['credits','alloy','science','influence'] as const){const n=Math.floor(saved[k]*.5);saved[k]-=n;s[k]=Math.min(100_000_000,s[k]+n);}}else{const n=Math.floor(s.diplomacy[p].budget*.5);s.diplomacy[p].budget-=n;s.credits=Math.min(100_000_000,s.credits+n);}note(s,`${f.name}의 비축 자원 50%를 이관했습니다. 잔여 자원에서만 다시 징발할 수 있습니다.`,'empire');return true;}
 if(a.type==='recruitVassal'){
  needLocal(s);if(!facilityLevel(s,s.planet,'office'))throw Error('행정 업무국이 필요합니다.');
  const index=Number(a.key),reason=administrativeRecruitReason(s,index,p);if(reason)throw Error(reason);
  const f=s.factions[index],o=officers[p],sandboxLeader=sandboxLeaderRecruit(s,index,p);spend(s,{credits:o.cost});
  const profile=s.realmStates[f.id];if(profile)profile.officers=profile.officers.filter(x=>x.id!==p);
  s.officers.push({id:p,assignment:'reserve',target:0,bond:'vassal'});s.captives=s.captives.filter(id=>id!==p);
  note(s,`${o.name}${isLeader(p)?' 지도자':' 인재'}를 ${sandboxLeader?'샌드박스 지도자 초빙으로':'속국에서'} 영입했습니다.`,'fleet');return true;
 }
 if(a.type==='vassalPermission'){const r=s.permissions.find(r=>r.id===p);if(!r||r.overlord!==s.activeRealm||r.status!=='pending'||s.sovereignty[r.subject]?.overlord!==s.activeRealm)throw Error('승인할 속국 요청이 없습니다.');r.status=a.confirm?'approved':'denied';if(a.confirm&&r.action.type==='vassalOrder'){const owner=realmOwner(s,r.subject),held=s.worlds.filter(w=>w.owner===owner);if(r.category==='정책')for(const w of held)w.stability=Math.min(100,w.stability+10);if(r.category==='군사')for(const w of held)w.garrison+=30;if(r.category==='외교'){const f=s.factions[owner-1];if(f)s.diplomacy[owner-1].relation=Math.min(100,s.diplomacy[owner-1].relation+10);}r.status='approved';}note(s,`속국 ${r.category} 요청을 ${a.confirm?'승인':'거절'}했습니다.`,'diplomacy');return true;}
 if(a.type==='suppressRevolt'){const w=s.worlds[p],rebel=w?.rebellion;if(!rebel||s.sovereignty[rebel.subject]?.overlord!==s.activeRealm)throw Error('자국 속국의 반란 행성을 선택하세요.');let success=false;if(a.mode==='bribe'){spend(s,{credits:3000,alloy:80,influence:60});success=rng(s)<.9;}else{needLocal(s,p);success=rng(s)<winChance(fleetStats(s).power,120+w.garrison*.25);s.hp=Math.max(1,s.hp*.85);}if(success){w.rebellion=null;w.stability=60;note(s,`${planets[p].name} 반란 진압. 행성 기능을 복구했습니다.`,'success');}else{releaseVassal(s,rebel.subject,now);note(s,'반란 진압 실패. 속국 지배가 해제되었습니다.','danger');}return true;}
 if(a.type==='clearNatives'){needLocal(s,p);const w=s.worlds[p];if(!w?.native||w.owner>=0)throw Error('토착 세력이 남은 미개척 행성을 선택하세요.');spend(s,{credits:1200,alloy:120,influence:15});w.native=null;note(s,`${planets[p].name}: 중장갑 특수부대 궤도 강하. 토착 위협을 제거했습니다.`,'war');return true;}
 if(a.type==='defendIncursion'){const e=s.invasions.find(e=>e.id===p);if(!e)throw Error('외우주 침공을 선택하세요.');let power=0;if(a.mode==='troops'){const owner=s.worlds[e.planet].owner;if(owner!==0&&s.sovereignty[realmId(s,owner)]?.overlord!==s.activeRealm)throw Error('자국·속국 주둔군만 출동할 수 있습니다.');const source=a.key===undefined?s.worlds.findIndex((w,i)=>usableWorld(s,i)&&(w.owner===0||s.sovereignty[realmId(s,w.owner)]?.overlord===s.activeRealm)&&(w.garrison>0||troopPower(s,i)>0)):Number(a.key);if(!Number.isInteger(source)||source<0||!usableWorld(s,source)||(s.worlds[source].owner!==0&&s.sovereignty[realmId(s,s.worlds[source].owner)]?.overlord!==s.activeRealm))throw Error('가용한 자국·속국 병력의 출발 행성을 선택하세요.');power=defense(s,source,'external',source===e.planet);spend(s,{credits:800,alloy:100});}else{needLocal(s,e.planet);power=fleetStats(s).power;s.hp=Math.max(1,s.hp*.85);}if(rng(s)<winChance(power,e.power)){s.invasions=s.invasions.filter(x=>x!==e);if(e.occupied)resetLiberatedWorld(s,e.planet);note(s,`${planets[e.planet].name} 외우주 군세 격퇴.${e.occupied?' 파괴된 도시를 처음부터 재개발해야 합니다.':''}`,'success');}else note(s,'외우주 군세 저지 실패. 병력을 보강해 다시 공격하세요.','danger');return true;}
 if(a.type==='dispatchAdjust'){const f=s.fleets.find(f=>f.id===p),d=f?.dispatch;if(!f||!d)throw Error('파견 중인 함대를 선택하세요.');if(a.mode==='cancel'){f.dispatch=null;note(s,`${f.name} 파견 중단 및 복귀. 추가 요금·임무 보상 없음.`,'fleet');}else if(['half','finish'].includes(a.mode||'')){const remaining=Math.max(0,d.doneDay-s.day);spend(s,{credits:Math.ceil(remaining*(a.mode==='finish'?150:90))});d.doneDay=a.mode==='finish'?s.day:s.day+Math.ceil(remaining/2);expansionTick(s);note(s,`${f.name} ${a.mode==='finish'?'파견 즉시 완료':'파견 시간 절반 단축'}.`,'fleet');}else throw Error('파견 명령을 선택하세요.');return true;}
 if(a.type==='buyModule'){safeMarket(s);if(!facilityLevel(s,s.planet,'port'))throw Error('우주항이 필요합니다.');const key=a.key as ModuleKey,level=a.amount!;if(!moduleTypes.some(m=>m.key===key)||!Number.isInteger(level)||level<1||level>10)throw Error('부품 종류와 1~10단계를 선택하세요.');if(s.gear.length>=200)throw Error('예비 부품 보관 한도입니다.');spend(s,moduleCost(level));s.gear.push({key,level});note(s,`${moduleTypes.find(m=>m.key===key)!.name} ${level}단계 구매.`,'fleet');return true;}
 if(a.type==='equipModule'||a.type==='removeModule'){safeMarket(s);syncActive(s);const f=activeFleet(s),u=f.ships.find(u=>u.id===p),key=a.key as ModuleKey;if(!u||!idleFleet(s,f)||!facilityLevel(s,s.planet,'port')||!moduleSlots(hulls[u.hull]).includes(key))throw Error('우주항의 대기 함선과 호환 부품 슬롯을 선택하세요.');const hp=f.hp/fleetStats(s,f).hp;if(a.type==='equipModule'){const i=s.gear.findIndex(g=>g.key===key&&g.level===a.amount);if(i<0)throw Error('보유한 강화 부품을 선택하세요.');const [g]=s.gear.splice(i,1);if(u.modules[key])s.gear.push({key,level:u.modules[key]!});u.modules[key]=g.level;}else{if(!u.modules[key])throw Error('장착한 부품이 없습니다.');s.gear.push({key,level:u.modules[key]!});delete u.modules[key];}f.hp=Math.round(fleetStats(s,f).hp*hp);s.hp=f.hp;note(s,'강화 부품 교체 완료. 탈착한 부품은 보관함으로 돌아갑니다.','fleet');return true;}
 if(a.type==='shortWarp'){needLocal(s);const f=activeFleet(s);if(!idleFleet(s,f))throw Error('임무 종료 후 도약하세요.');const eligible=f.ships.filter(u=>(u.modules.warp||0)>0&&(u.ready.warp||0)<=s.day);if(eligible.length!==f.ships.length)throw Error('함대의 모든 함선에 충전된 단거리 워프 엔진이 필요합니다.');const range=Math.min(...eligible.map(u=>5+u.modules.warp!*3));if(!planets[p]||p===s.planet||starDistance(planets[p].system,planets[s.planet].system)>range)throw Error('단거리 도약 거리 밖입니다.');spend(s,{alloy:20});for(const u of eligible)u.ready.warp=s.day+20;s.planet=p;note(s,`${planets[p].name} 단거리 도약 완료. 엔진 재사용 20일.`,'travel');return true;}
 if(a.type==='combatSkill'){const c=s.combat;if(!c)throw Error('교전 중에만 사용할 수 있습니다.');const f=activeFleet(s);let factor=1;if(a.mode==='salvo'){if(c.salvo)throw Error('이번 교전의 일제 사격을 이미 사용했습니다.');spend(s,{alloy:25});c.salvo=true;factor=1.35;}else{const u=f.ships.find(u=>(u.modules.special||0)>0&&(u.ready.special||0)<=s.day);if(!u||!['intercept','nova','ward','stun'].includes(a.mode||''))throw Error('충전된 요새 특수 무기를 선택하세요.');u.ready.special=s.day+25;const lv=u.modules.special!;if(a.mode==='ward'){s.hp=Math.min(fleetStats(s,f).hp,s.hp+fleetStats(s,f).hp*(.1+lv*.02));c.mode='guard';factor=1.1;}else if(a.mode==='stun'){c.enemyPower*=Math.max(.3,1-lv*.04);c.doneDay+=1;factor=1.1;}else if(a.mode==='intercept'){c.enemyPower*=Math.max(.35,1-(2+Math.floor(lv/2))*.07);}else{factor=1.3+lv*.03;for(const enemy of s.hostiles)if(starDistance(planets[enemy.planet].system,planets[c.planet].system)<=5)enemy.hp=Math.max(1,enemy.hp*(1-lv*.04));}}
  c.ourPower=Math.round(c.ourPower*factor);c.chance=battleChance(s,c.kind,c.ourPower,c.enemyPower);c.roll??=c.won?Math.min(.4,c.chance/2):.99;c.won=c.roll<c.chance;note(s,`${a.mode==='salvo'?'함대 일제 사격':'이동 요새 특수 무기'} 발동!`,'war');return true;}
 return false;
}
