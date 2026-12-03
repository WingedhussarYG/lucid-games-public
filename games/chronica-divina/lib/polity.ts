import {galaxyOf} from './galaxy-data';
import {species,governmentAllowed} from './species';
import {factions as defaults,additionalFactions,governments,hulls} from './cosmos';
import {officers,admiralCandidates,legacyHumanNames} from './expansion';
import {initial,note,rng,colonyCount,spend,shipStats,travelPlan,type State,type Action} from './engine';
import {syncActive,fleetStats} from './operations';
export type Faction={leader?:number;id:string;name:string;short:string;race:number;gov:number;color:string;home:number;personality:string;aggression:number;forced?:boolean;controlLost?:boolean;hiveCore?:number;collapseDay?:number;lastExpansion?:number};
export type Relation={relation:number;treaty:'none'|'trade'|'alliance'|'war';budget:number};
const realmKeys=['fleetNavigationVersion','frontierVersion','cargoLots','markets','scrapTokens','gear','extraction','domesticReputation','name','race','government','credits','alloy','science','influence','planet','capital','ship','hp','fuel','escorts','weapon','ownedHulls','cargo','cargoCost','tech','research','journey','superweapons','rank','victory','log','battle','stats','lastReform','fleets','activeFleet','nextFleet','nextShip','shipyard','officers','loungeVisits','admiral','civicLevel','forgeJob','officeJob','lastWorkDay','expedition','discoveries','explorationAttempts','combat','captives','controlCooldowns','xp','outcome','outcomeDismissed','lastExpansion','hiveCorePlanet','controlLost','collapseDay','magicReadyDay','forcedGovernment'] as const;
export type RealmSnapshot=Pick<State,typeof realmKeys[number]>;
export type CampaignFields={fleetNavigationVersion?:1;realmColors?:Record<string,string>;humanNamesVersion?:1;campaignVersion:number;factions:Faction[];activeRealm:string;realmStates:Record<string,RealmSnapshot>;relations:Record<string,Relation>;opponents:number;aiPaused:boolean;outcome:'playing'|'won'|'lost';outcomeDismissed:boolean;emigrations:number;lastExpansion:number;hiveCorePlanet:number;controlLost:boolean;collapseDay:number;magicReadyDay:number;forcedGovernment:boolean};
export const factionsFor=(s:State):Faction[]=>s.factions||defaults.map((f,i)=>({...f,id:`rival-${i+1}`}));
export const factionPool=()=>[...defaults,...additionalFactions].map((f,i)=>({...f,id:`rival-${i+1}`}));
export const realmColor=(s:State,owner:number)=>owner<0?'#738696':owner===0?s.realmColors?.[s.activeRealm]||factionPool().find(f=>f.id===s.activeRealm)?.color||'#8ce8ce':factionsFor(s)[owner-1]?.color||'#738696';
export const statScale=(s:Pick<State,'government'>)=>s.government===9?1.2:1;
export const costScale=(s:Pick<State,'government'>)=>s.government===9?.8:1;
export function resourceCost(s:Pick<State,'government'>,value:number){return Math.round(value*costScale(s)*100)/100;}
export function quoteCost<T extends object>(s:Pick<State,'government'>,cost:T):T{return Object.fromEntries(Object.entries(cost).map(([key,value])=>[key,typeof value==='number'&&['cost','credits','alloy','science','influence'].includes(key)?resourceCost(s,value):value])) as T;}
export function raceStat(s:Pick<State,'race'|'government'>,key:'combat'|'magic'|'growth'|'mobility'|'transport'|'mental'|'resistance'){return species[s.race][key]*statScale(s);}
export const allowedGovernments=(s:State)=>s.forcedGovernment?[9]:species[s.race].governments;
export const startingFood=(race:number,government:number)=>Math.min(10,Math.floor(hulls[0].cargo*species[race].transport*statScale({government})));
export function fleetAllowed(s:State,hull:number){return !!hulls[hull]&&!(s.race===14&&hulls[hull].category==='fortress');}
export function requireExpansion(s:State){if(s.combat?.kind==='invasion')throw Error('진행 중인 영토 강습을 마친 뒤 정착할 수 있습니다.');const wait=species[s.race].expansion-(s.day-s.lastExpansion);if(wait>0)throw Error(`${species[s.race].name}의 인구 정착에 ${wait}일이 더 필요합니다.`);}
export function recordExpansion(s:State){s.lastExpansion=s.day;}
export const allianceChance=(s:State,index:number)=>Math.max(0,Math.min(1,(s.diplomacy[index]?.relation??0)/100+.2-(s.government===9||factionsFor(s)[index]?.gov===9?.3:0)));
// New games and newly materialised realms already use the shared fleet rules.
export function racialSetup(s:State){s.fleetNavigationVersion=1;}
// Retain legacy fleet locations, damage, equipment and cargo instead of loading
// the former commander's zero fuel / personal body into the selected ship.
function ensureFleetNavigation(s:State){const {planets}=galaxyOf(s);
 for(const profile of [s,...Object.values(s.realmStates??{})]){
  if(profile.fleetNavigationVersion===1)continue;
  if(profile.race===1&&profile.fleets?.length){
   const proxy={...s,...profile},selected=profile.fleets.find(f=>f.id===profile.activeFleet)||profile.fleets[0];
   profile.journey=null;
   for(const f of profile.fleets){
    if(/^제\d+ 무인 방어함대$/.test(f.name))f.name=f.name.replace('무인 방어함대','원정함대');
    const d=f.dispatch;
    if(d?.mode!=='defense')continue;
    if(s.day>=d.doneDay){f.planet=d.to;f.dispatch=null;continue;}
    if(f!==selected){d.mode='relocate';continue;}
    const route=d.path?{path:d.path,distance:d.distance??0}:travelPlan(proxy,d.to,f);
    const elapsed=Math.max(0,Math.min(d.days,s.day-d.departDay));
    profile.journey={from:f.planet,to:d.to,path:route?.path??[planets[f.planet].system,planets[d.to].system],distance:route?.distance??0,days:Math.max(1,d.days),departDay:d.departDay,processed:elapsed};
    // Old orders prepaid their whole route; credit the untravelled portion,
    // which the common navigation clock will consume only once on arrival.
    f.fuel=Math.min(fleetStats(proxy,f).fuel,f.fuel+resourceCost(profile,d.days-elapsed));
    f.dispatch=null;
   }
   // Detached personal actions cannot continue as fleet actions at another
   // location. Cancel them without damage or resource loss during conversion.
   if(profile.combat&&(profile.combat.planet!==selected.planet||profile.journey)){
    profile.alloy+=(profile.combat.kind==='invasion'?resourceCost(profile,15):0)+(profile.combat.mode==='overload'?resourceCost(profile,8):0);
    profile.combat=null;
   }
   if(profile.expedition&&(profile.expedition.planet!==selected.planet||profile.journey)){
    profile.credits+=resourceCost(profile,150);profile.expedition=null;
   }
   profile.activeFleet=selected.id;profile.planet=selected.planet;profile.hp=selected.hp;profile.fuel=selected.fuel;
   profile.ship=(selected.ships.find(u=>u.id===selected.flagship)||selected.ships[0]).hull;
   profile.cargo=[...selected.cargo];profile.cargoCost=[...(selected.costs??selected.cargo.map(()=>0))];profile.cargoLots=structuredClone(selected.lots??{});profile.weapon=selected.weapon;
   profile.log.unshift({day:s.day,text:'헤테보잔 이동 체계를 일반 함대 항해로 전환했습니다. 현재 위치·선체·연료는 선택한 함대 기준이며 기존 영토·자원·함선은 유지됩니다.',kind:'fleet'});
   profile.log=profile.log.slice(0,70);
  }
  profile.fleetNavigationVersion=1;
 }
}
const replacements:Record<string,string>={'천혈족':'헤테보잔','카이루 수인':'브레나','식해 군체':'카빌라','오르딘 기계체':'초신성 연맹','성림족':'엘다 연합','철각족':'우주야만족','흑성귀':'킹덤 선봉대','카이 로엔':'나스카','미라 폭스':'카즈야'};
function ensureHumanNames(s:State){
 if(s.humanNamesVersion===1)return;
 for(const profile of [s,...Object.values(s.realmStates??{})]){
  if(profile.race===0&&[0,1].includes(profile.admiral.portrait)){
   const name=profile.admiral.name,plain=name.replace(/ 제독$/u,'');
   if(legacyHumanNames[plain])profile.admiral.name=legacyHumanNames[plain]+(name.endsWith(' 제독')?' 제독':'');
   else if(name==='원정 제독')profile.admiral.name=officers[profile.admiral.portrait].name+' 제독';
  }
  profile.log=profile.log.map(entry=>({...entry,text:entry.text.replace(/^(강도윤|한서윤)(?= (?:항해사|참모|배치 변경|포획|정신조종))/u,name=>legacyHumanNames[name])}));
 }
 s.humanNamesVersion=1;
}
export function ensurePolities(s:State){const {planets}=galaxyOf(s);
 s.realmColors??={};for(const f of factionsFor(s))s.realmColors[f.id]=f.color;s.realmColors[s.activeRealm||'player']??=realmColor(s,0);
 for(const profile of [s,...Object.values(s.realmStates??{})])profile.loungeVisits??={};
 ensureHumanNames(s);ensureFleetNavigation(s);
 // Rules can change after campaignVersion=1. Validate the active realm, saved
 // sandbox realms and AI factions without rebuilding worlds, fleets or hires.
 for(const profile of [s,...Object.values(s.realmStates??{})]){
  if(species[profile.race]&&!profile.forcedGovernment&&!governmentAllowed(profile.race,profile.government))profile.government=species[profile.race].governments[0];
 }
 for(const f of s.factions??[])if(species[f.race]&&!f.forced&&!governmentAllowed(f.race,f.gov))f.gov=species[f.race].governments[0];
 if(s.campaignVersion===1)return s;
 s.factions??=factionPool().slice(0,s.diplomacy.length);s.opponents=s.factions.length;s.activeRealm??='player';s.realmStates??={};s.relations??={};s.aiPaused??=false;s.outcome='playing';s.outcomeDismissed=false;s.emigrations??=0;s.lastExpansion??=-100;s.hiveCorePlanet??=s.capital;s.controlLost??=false;s.collapseDay??=-1;s.magicReadyDay??=0;s.forcedGovernment??=false;
 if(!s.sandbox&&species[s.race]?.hidden){const old=s.race;s.race=({7:3,9:12,10:13,11:5} as Record<number,number>)[old];s.admiral.portrait=s.race*2;s.admiral.name=officers[s.admiral.portrait].name;note(s,`기존 ${species[old].name} 원정은 히든 종족 분리에 따라 ${species[s.race].name} 계승 문명으로 전환되었습니다. 영토·자원·함대 진행도는 유지됩니다.`,'empire');}
 if(!governmentAllowed(s.race,s.government)&&!s.forcedGovernment){s.government=species[s.race].governments[0];note(s,`종족 고유 통치 체제 적용: ${governments[s.government].name}.`,'empire');}
 for(const w of s.worlds)w.population??=planets[s.worlds.indexOf(w)].population;
 for(const f of s.factions){if(!governmentAllowed(f.race,f.gov)&&!f.forced)f.gov=species[f.race].governments[0];f.hiveCore??=f.home*3;f.lastExpansion??=-100;}
 const rename=(value:string)=>Object.entries(replacements).reduce((text,[a,b])=>text.replaceAll(a,b),value);s.log=s.log.map(l=>({...l,text:rename(l.text)}));s.admiral.name=rename(s.admiral.name);if(s.battle){s.battle.enemy=rename(s.battle.enemy);s.battle.lines=s.battle.lines.map(rename);}if(s.combat)s.combat.enemy=rename(s.combat.enemy);s.victory=false;s.campaignVersion=1;return s;
}
export function relationKey(a:string,b:string){return [a,b].sort().join('|');}
export function defaultRelation(aRace:number,bRace:number):Relation{return {relation:aRace===4||bRace===4?-100:10,treaty:aRace===4||bRace===4?'war':'none',budget:2500};}
export function saveRelations(s:State){factionsFor(s).forEach((f,i)=>{s.relations[relationKey(s.activeRealm,f.id)]={...s.diplomacy[i]};});}
function snapshot(s:State):RealmSnapshot{return structuredClone(Object.fromEntries(realmKeys.map(k=>[k,s[k]]))) as RealmSnapshot;}
function restore(s:State,profile:RealmSnapshot){Object.assign(s,{loungeVisits:{}},structuredClone(profile));}
function factionSelf(s:State):Faction{return {leader:s.admiral.portrait,id:s.activeRealm,name:s.name,short:s.name.slice(0,7),race:s.race,gov:s.government,color:realmColor(s,0),home:Math.floor(s.capital/3),personality:species[s.race].origin,aggression:s.race===13?.9:.4,forced:s.forcedGovernment,controlLost:s.controlLost,hiveCore:s.hiveCorePlanet,collapseDay:s.collapseDay,lastExpansion:s.lastExpansion};}
function createProfile(s:State,f:Faction,owner:number):RealmSnapshot{
 const n=initial(s.lastAt,s.rng,1);n.sandbox=s.sandbox;n.race=f.race;n.government=f.gov;n.name=f.name;n.forcedGovernment=!!f.forced;n.started=true;n.capital=s.worlds[f.home*3]?.owner===owner?f.home*3:s.worlds.findIndex(w=>w.owner===owner);n.planet=n.capital;n.hiveCorePlanet=f.hiveCore??n.capital;n.controlLost=!!f.controlLost;n.collapseDay=f.collapseDay??-1;n.lastExpansion=f.lastExpansion??-100;n.admiral={...n.admiral,name:officers[f.leader??admiralCandidates(f.race)[0].id].name,portrait:f.leader??admiralCandidates(f.race)[0].id,home:n.capital};n.fleets[0].planet=n.capital;n.fleets[0].name=f.name+' 제1함대';n.log=[];n.credits=s.diplomacy[owner-1].budget+4000;n.day=s.day;racialSetup(n);n.cargo[0]=startingFood(n.race,n.government);n.hp=fleetStats(n).hp;syncActive(n);return snapshot(n);
}
export function materializeRealm(s:State,index:number){const f=s.factions[index];if(f&&!s.realmStates[f.id])s.realmStates[f.id]=createProfile(s,f,index+1);}
// Only ownership indices rotate. Realm identities, resources, orders and bilateral treaties persist.
export function switchRealm(s:State,index:number,quiet=false,restoreDefeated=false){
 ensureFleetNavigation(s);
 const target=factionsFor(s)[index],restoring=restoreDefeated&&quiet&&!!target&&!!s.realmStates[target.id];if(!target||!restoring&&colonyCount(s,index+1)===0)throw Error('존속 중인 세력을 선택하세요.');if(!restoring&&(target.controlLost||(target.race===4&&s.worlds[target.hiveCore??target.home*3]?.owner!==index+1)))throw Error('군체 중추 통제가 끊긴 카빌라는 조종할 수 없습니다.');
 syncActive(s);saveRelations(s);const previous=factionSelf(s);s.realmStates[s.activeRealm]=snapshot(s);const incoming=s.realmStates[target.id]??createProfile(s,target,index+1);
 s.worlds.forEach(w=>{if(w.owner===0)w.owner=index+1;else if(w.owner===index+1)w.owner=0;});s.factions[index]=previous;s.activeRealm=target.id;restore(s,incoming);s.government=target.gov;s.forcedGovernment=!!target.forced;s.controlLost=!!target.controlLost;s.collapseDay=target.collapseDay??s.collapseDay;s.lastExpansion=target.lastExpansion??s.lastExpansion;
 s.diplomacy=s.factions.map(f=>({...s.relations[relationKey(s.activeRealm,f.id)]||defaultRelation(s.race,f.race)}));
 delete s.realmStates[s.activeRealm];if(restoring)checkOutcome(s);if(!quiet)note(s,`${s.name}의 지휘권을 인수했습니다. 자원·함대·연구·외교 상태를 이어갑니다.`,'empire');
}
export function forceDarkGovernment(s:State,index:number){const f=s.factions[index];f.gov=9;f.forced=true;const saved=s.realmStates[f.id];if(saved){saved.government=9;saved.forcedGovernment=true;}note(s,`${f.name}이 고대 암흑신정으로 강제 개종되었습니다.`,'diplomacy');}
export function checkOutcome(s:State){
 if(!s.started)return;
 if(s.race===4&&!s.controlLost&&s.worlds[s.hiveCorePlanet]?.owner!==0){s.controlLost=true;s.collapseDay=s.day;}
 for(let i=0;i<s.factions.length;i++){const f=s.factions[i];if(f.race===4&&!f.controlLost&&s.worlds[f.hiveCore??f.home*3]?.owner!==i+1){f.controlLost=true;f.collapseDay=s.day;note(s,`${f.name}의 군체 중추가 상실되었습니다. 군체가 적대적으로 분열하며 자멸합니다.`,'danger');}}
 if(!colonyCount(s)||s.controlLost){if(s.outcome!=='lost'){s.outcome='lost';s.outcomeDismissed=false;s.victory=false;note(s,s.controlLost?'군체 중추와 연결이 끊겼습니다. 카빌라는 조종 불가능한 적대 군체로 붕괴합니다. 잔존 지휘체가 가까스로 은하를 탈출했습니다.':'국가가 소멸했습니다. 잔존 세력은 가까스로 은하를 탈출했습니다. 패배한 원정입니다.','danger');}return;}
 if(!s.worlds.some(w=>w.owner>0)&&s.outcome!=='won'){s.outcome='won';s.outcomeDismissed=false;s.victory=true;note(s,'은하에서 마지막으로 살아남았습니다. 승리! 다른 은하로 이민하거나 이 은하에 남아 계속 통치할 수 있습니다.','victory');}
}
export function racialTick(s:State){const {planets}=galaxyOf(s);
 for(let owner=0;owner<=s.factions.length;owner++){
  const f=owner?s.factions[owner-1]:null,race=f?.race??s.race,gov=f?.gov??s.government,r=species[race],owned=s.worlds.map((w,p)=>({w,p})).filter(x=>x.w.owner===owner);if(!owned.length)continue;
  // AI pause freezes autonomous events and population of every unselected faction.
  if(owner&&s.aiPaused)continue;
  owned.forEach(({w,p})=>{if(w.rebellion||s.invasions?.some(e=>e.planet===p&&e.occupied))return;w.population=Math.min(100,(w.population??1)*(1+.0005*r.growth*(gov===9?1.2:1)));const deployed=s.surface?.operation?.source===p&&s.surface.operation.actor===(f?.id??s.activeRealm)?s.surface.operation.deployment.garrison:0;const cap=Math.max(0,800-deployed);if(w.garrison<cap)w.garrison=Math.min(cap,w.garrison+r.growth*.8);});
  if(race===6&&owned.length>1&&rng(s)<.003){const rebel=owned.filter(x=>x.p!==(f?f.home*3:s.capital))[Math.floor(rng(s)*(owned.length-1))];if(rebel){rebel.w.stability=25;rebel.w.garrison=Math.floor(rebel.w.garrison*.5);if(!s.hostiles.some(h=>h.planet===rebel.p))s.hostiles.push({planet:rebel.p,kind:1,hp:220});note(s,`${f?.name||s.name}: ${planets[rebel.p].name}에서 부족 내전이 발생했습니다. 반란 함대를 토벌하고 안정도를 회복하세요.`,'danger');}}
  if(race===4){const center=f?.hiveCore??s.hiveCorePlanet;let lost=f?.controlLost??s.controlLost;if(!lost&&s.worlds[center]?.owner!==owner){lost=true;if(f){f.controlLost=true;f.collapseDay=s.day;}else{s.controlLost=true;s.collapseDay=s.day;}note(s,`${f?.name||s.name}의 군체 중추 통제가 끊겼습니다. 군체가 적대적으로 분열하고 3일마다 영토 하나씩 자멸합니다.`,'danger');}
   if(lost){if(f){s.diplomacy[owner-1].treaty='war';s.diplomacy[owner-1].relation=-100;}else{s.diplomacy.forEach(d=>{d.treaty='war';d.relation=-100;});}const day=f?.collapseDay??s.collapseDay;if(s.day>day&&(s.day-day)%3===0){const {w,p}=owned[Math.floor(rng(s)*owned.length)];w.owner=-1;w.garrison=0;w.stability=5;w.population=Math.max(.01,w.population*.1);if(!s.hostiles.some(h=>h.planet===p))s.hostiles.push({planet:p,kind:2,hp:400});note(s,`${planets[p].name}의 카빌라 분열 군체가 서로를 포식하며 자멸했습니다.`,'war');}}
  }
 }
 checkOutcome(s);
}
export function polityAction(s:State,a:Action){const {planets}=galaxyOf(s);
 if(a.type==='renameNation'){const name=a.name?.trim();if(!name)throw Error('국가 명칭을 입력하세요.');s.name=name.slice(0,64);note(s,`국가 명칭을 ${s.name}(으)로 변경했습니다.`,'empire');return true;}
 if(a.type==='dismissOutcome'){s.outcomeDismissed=true;return true;}
 if(a.type==='devPauseAI'){if(!s.sandbox)throw Error('개발자 샌드박스에서만 사용할 수 있습니다.');s.aiPaused=!s.aiPaused;note(s,s.aiPaused?'인공지능의 자율 플레이를 정지했습니다. 세력을 바꾸어 직접 명령할 수 있습니다.':'인공지능의 자율 플레이를 재개했습니다.','empire');return true;}
 if(a.type==='devControlFaction'){if(!s.sandbox)throw Error('개발자 샌드박스에서만 사용할 수 있습니다.');switchRealm(s,a.target!);return true;}
 if(a.type==='devSeverHiveCore'){if(!s.sandbox)throw Error('개발자 샌드박스에서만 사용할 수 있습니다.');const owner=a.target??0;if(owner===0){if(s.race!==4)throw Error('카빌라를 선택하세요.');s.controlLost=true;s.collapseDay=s.day;}else{const f=s.factions[owner-1];if(f?.race!==4)throw Error('카빌라를 선택하세요.');f.controlLost=true;f.collapseDay=s.day;}note(s,'군체 중추 연결을 끊었습니다. 군체는 조종 불가 상태로 분열합니다.','danger');checkOutcome(s);return true;}
 if(a.type==='castMagic'){if(raceStat(s,'magic')<=0)throw Error('초신성 연맹은 마법을 사용할 수 없습니다.');if(s.magicReadyDay>s.day)throw Error(`마력 회복까지 ${s.magicReadyDay-s.day}일 남았습니다.`);if(s.journey||s.combat)throw Error('이동·교전 종료 후 의식을 수행하세요.');const p=a.target??s.planet;if(s.worlds[p]?.owner!==0)throw Error('지배 행성을 선택하세요.');spend(s,{influence:35,science:20});const strength=raceStat(s,'magic');if(a.mode==='ward'){s.worlds[p].garrison=Math.min(1200,s.worlds[p].garrison+strength*2);s.worlds[p].stability=Math.min(100,s.worlds[p].stability+strength*.15);note(s,`${planets[p].name}에 수호 의식을 펼쳤습니다. 주둔 방어 +${Math.round(strength*2)}.`,'colony');}else if(a.mode==='heal'){s.hp=Math.min(shipStats(s).hp,s.hp+strength*5);note(s,'회복 의식으로 신체·기함의 손상을 복구했습니다.','fleet');}else throw Error('수호 또는 회복 의식을 선택하세요.');s.magicReadyDay=s.day+10;return true;}
 return false;
}
