import {galaxyOf,galaxyDistance,generateGalaxy,legacyGalaxy,type Galaxy,type GalaxyContext} from './galaxy-data';
import {accountRebellionActivity,progressRebellions,reanchorRebellionRealm} from './surface-rebellion';
import {aiInvasionTurn} from './ai-invasions';
import {surfaceClock,surfaceTick,surfaceControl,surfaceAction,surfaceGuard,type SurfaceState} from './surface';
import {isLocale,type Locale} from './i18n/locales';
import {localiseNationName} from './i18n/nation-names';
import {ensureFrontier,prepareNewGalaxy,presenceTick,ensureMarket,frontierRealmTick,frontierTick,frontierAction,approvalGate,frontierQuote,orbitalBatteryPower,worldModifiers,worldBiome,troopPower,usableWorld,requireUsable,nationalWeakness,realmId,type FrontierFields} from './frontier';
import type {TroopKey,ModuleKey,OrbitalBattery} from './frontier-data';
import {ensurePolities,startingFood,factionsFor,factionPool,polityAction,racialSetup,racialTick,checkOutcome,statScale,resourceCost,raceStat,requireExpansion,recordExpansion,allianceChance,forceDarkGovernment,saveRelations,switchRealm,type CampaignFields,type Faction} from './polity';
import {governmentAllowed} from './species';
import {ensureContactRules,contactAction,marketBlockReason,peacefulFaction} from './contact';
import {ensureCommand,refreshSandbox,commandAction,commandTick,tradeGoods} from './command';
import {megaYield,megaBonus,type MegaRecord} from './megastructures';
import {ensureExpansion,fleetStats,syncActive,expansionTick,expansionAction,configureAdmiral,advisorBonus,availableWeapon} from './operations';
import {DAY_MS,MAX_OFFLINE_DAYS,species,governments,threats,anomalies,anomalyGrades,superweapons,ranks,buildings,type Tech,type Building,type Bonus} from './cosmos';

export type World={orbitalBattery?:OrbitalBattery|null;originRealm:string;investments:Record<string,number>;troops:Record<TroopKey,number>;native:'monsters'|'tribes'|null;rebellion:{subject:string;deadline:number}|null;population:number;owner:number;development:number;investment:number;surveyed:boolean;stability:number;garrison:number;buildings:Record<Building,number>;terraformed:boolean};
type NavigationPoint={x:number;y:number};
export type Journey={from:number;to:number;path:number[];distance:number;days:number;departDay:number;processed:number;warp?:boolean;start?:NavigationPoint;fuelOffset?:number};
export type Phenomenon={id:number;kind:number;planet:number;day:number;progress:number};
export type Hostile={planet:number;kind:number;hp:number};
export type ShipUnit={id:number;hull:number;modules:Partial<Record<ModuleKey,number>>;ready:Partial<Record<ModuleKey,number>>};
export type FleetRecord={lastDispatch?:{to:number;mode:string};id:number;name:string;ships:ShipUnit[];flagship:number;planet:number;hp:number;fuel:number;cargo:number[];costs?:number[];lots?:Record<number,import('./frontier').CargoLot[]>;weapon:number;dispatch:{to:number;mode:string;departDay:number;doneDay:number;days:number;power:number;capacity:number;path?:number[];distance?:number}|null};
export type Combat={roll?:number;salvo?:boolean;id:number;fleet:number;planet:number;kind:'hostile'|'invasion';enemy:string;enemyKind:number;ourPower:number;enemyPower:number;chance:number;won:boolean;startDay:number;doneDay:number;hull:number;ships:number;mode:string};
export type State=CampaignFields & FrontierFields & {galaxy?:Galaxy;campaignOrigin?:string;campaignLocale?:Locale;megaVersion?:1;multiplayer?:{room:string;players:Record<string,{seat:string;name:string;team:string;color:string;human:boolean}>;revisions:Record<string,number>};surface?:SurfaceState;domesticReputation?:number;loungeVisits:Record<number,{ids:number[];expiresAt:number}>;contactVersion:number;captives:number[];controlCooldowns:Record<number,number>;sandbox:boolean;xp:number;cargoCost:number[];megastructures:MegaRecord[];nextMega:number;version:1|2;started:boolean;name:string;race:number;government:number;day:number;lastAt:number;paused:boolean;pausedFraction?:number;rng:number;credits:number;alloy:number;science:number;influence:number;planet:number;capital:number;ship:number;hp:number;fuel:number;escorts:number;weapon:number;ownedHulls:number[];cargo:number[];worlds:World[];diplomacy:{relation:number;treaty:'none'|'trade'|'alliance'|'war';budget:number}[];tech:Record<Tech,number>;research:{key:Tech;level:number;doneDay:number}|null;journey:Journey|null;phenomena:Phenomenon[];nextEvent:number;hostiles:Hostile[];superweapons:{owned:boolean;readyDay:number}[];rank:number;victory:boolean;log:{day:number;text:string;kind:string}[];battle:{id?:number;enemy:string;lines:string[];victory:boolean;day:number}|null;stats:{realizedProfit:number;profit:number;defeated:number;resolved:number;surveyed:number};lastReform:number;fleets:FleetRecord[];activeFleet:number;nextFleet:number;nextShip:number;shipyard:{fleet:number;hull:number;planet:number;doneDay:number}[];officers:{id:number;assignment:'reserve'|'fleet'|'planet';target:number;bond?:'contract'|'collective'|'controlled'|'contained'|'vassal'}[];admiral:{name:string;portrait:number;home:number;exploration:number;knowledge:number};civicLevel:number;forgeJob:{planet:number;doneDay:number;alloy:number}|null;officeJob:{planet:number;doneDay:number;credits:number}|null;lastWorkDay:number;expedition:{fleet:number;planet:number;startDay:number;doneDay:number;chance:number;kind:number}|null;discoveries:{planet:number;kind:number;day:number}[];explorationAttempts:Record<string,number>;combat:Combat|null};
export type Action={type:string;army?:number;source?:number;sector?:number;operation?:number;round?:number;locale?:Locale;target?:number;amount?:number;mode?:string;key?:string;name?:string;race?:number;government?:number;confirm?:boolean;home?:number;admiral?:number;opponents?:number};
const clamp=(n:number,min:number,max:number)=>Math.min(max,Math.max(min,n));
const cash=(n:number)=>Math.round(n*10)/10;
export function bonus(s:State,key:Bonus){const racial=((species[s.race] as unknown as Partial<Record<Bonus,number>>)[key])||0,gov=((governments[s.government] as unknown as Partial<Record<Bonus,number>>)[key])||0;return (['diplomacy','regen','stability','develop','repair','ship','anomaly'].includes(key)?racial*statScale(s):(1+racial)*statScale(s)-1)+gov;}
export function rng(s:State){s.rng=(Math.imul(s.rng,1664525)+1013904223)>>>0;return s.rng/4294967296;}
export function note(s:State,text:string,kind='info'){s.log.unshift({day:s.day,text,kind});s.log=s.log.slice(0,70);}
export function initial(now=Date.now(),seed=41809,opponents=8,setup?:{sandbox:boolean;race:number;home?:number;galaxy?:Galaxy;factions?:Faction[]}):State{
 const galaxy=setup?.galaxy,{systems,planets}=galaxyOf({galaxy}),starDistance=(a:number,b:number)=>galaxyDistance({galaxy},a,b);
 const pool=factionPool().filter(f=>!species[f.race].hidden&&f.race!==(setup?.race??0));
 const randomState={rng:seed>>>0};
 const shuffle=<T,>(items:T[])=>{for(let i=items.length-1;i>0;i--){const j=Math.floor(rng(randomState as State)*(i+1));[items[i],items[j]]=[items[j],items[i]];}return items;};
 const factions:Faction[]=setup?.factions?.map(f=>({...f}))??shuffle([...new Map(pool.map(f=>[f.race,f])).values()]).slice(0,Math.max(1,Math.min(10,opponents))).map(f=>({...f}));
 const reserved=new Set(galaxy&&galaxy.kind!=='legacy'?[Math.floor((setup?.home??galaxy.startPlanet)/3)]:[0,1,Math.floor((setup?.home??0)/3)]),homes=shuffle(systems.filter(st=>!reserved.has(st.id)).map(st=>st.id));
 if(!setup?.factions)factions.forEach((f,i)=>{f.home=homes[i];f.hiveCore=f.home*3;});
 const playerHome=setup?.home??0;
 const worlds:World[]=planets.map((p)=>({population:p.population,owner:-1,development:1+(p.id%3===0?1:0),investment:0,surveyed:false,stability:85,garrison:100,buildings:Object.fromEntries(buildings.map(b=>[b.key,0])) as Record<Building,number>,terraformed:false,originRealm:'neutral',investments:{},troops:{infantry:0,elite:0,armor:0,air:0},native:null,rebellion:null}));
 worlds[playerHome]={...worlds[playerHome],owner:0,development:3,surveyed:true,investment:3,stability:100,buildings:Object.fromEntries(buildings.map(b=>[b.key,1])) as Record<Building,number>};
 const taken=new Set<number>([...reserved,...factions.map(f=>f.home)]);
 factions.forEach((f,i)=>{const nearby=systems.filter(x=>x.id===f.home||!taken.has(x.id)).sort((a,b)=>starDistance(a.id,f.home)-starDistance(b.id,f.home)).slice(0,3);for(const st of nearby){taken.add(st.id);for(let n=0;n<3;n++){const w=worlds[st.id*3+n];w.owner=i+1;w.development=2+n%2;w.garrison=170+i*15;w.buildings.port=1;}}});
 return ensureFrontier(ensureContactRules(ensurePolities(ensureCommand(ensureExpansion({galaxy,frontierVersion:1,factions,version:1,started:false,name:'신성 원정단',race:0,government:0,day:0,lastAt:now,paused:true,rng:randomState.rng,credits:6500,alloy:240,science:180,influence:130,planet:playerHome,capital:playerHome,ship:0,hp:120,fuel:100,escorts:0,weapon:0,ownedHulls:[0],cargo:[10,0,0,0,0,0],worlds,diplomacy:factions.map(f=>({relation:f.aggression>.8?-20:10,treaty:'none',budget:2500})),tech:{nav:0,arms:0,industry:0,society:0,physics:0},research:null,journey:null,phenomena:[],nextEvent:1,hostiles:[{planet:1,kind:0,hp:85},...planets.filter(p=>p.id>3&&p.id%13===4).map(p=>{const kind=Math.min(5,Math.floor(p.id/33));return{planet:p.id,kind,hp:threats[kind].hp};})],superweapons:superweapons.map(()=>({owned:false,readyDay:0})),rank:0,victory:false,log:[{day:0,text:'테라 우주항에서 식량 10단위를 실었습니다. 아레스의 해적을 토벌하고 교역을 시작하세요.',kind:'mission'}],battle:null,stats:{profit:0,defeated:0,resolved:0,surveyed:1},lastReform:-30} as unknown as State)))),now);
}
export function shipStats(s:State){return fleetStats(s);}
export function cargoTotal(s:State){return s.cargo.reduce((a,b)=>a+b,0);}
export function controlledSystems(s:State,owner=0){const {systems}=galaxyOf(s);return systems.filter(st=>s.worlds.slice(st.id*3,st.id*3+3).every(p=>p.owner===owner)).length;}
export function colonyCount(s:State,owner=0){return s.worlds.filter(w=>w.owner===owner).length;}
export function eligibleRank(s:State){const count=colonyCount(s),whole=controlledSystems(s);let rank=0;ranks.forEach((r,i)=>{if(count>=r.planets&&whole>=r.systems)rank=i;});return rank;}
export function affected(e:Phenomenon,p:number,s?:GalaxyContext){const {planets,systems}=galaxyOf(s);const grade=anomalies[e.kind].grade;return grade<2?e.planet===p:grade===2?planets[e.planet].system===planets[p].system:grade===3?systems[planets[e.planet].system].sector===systems[planets[p].system].sector:true;}
export function yieldFor(s:State,p:number){if(!usableWorld(s,p))return {credits:0,alloy:0,science:0,influence:0};const w=s.worlds[p],m=worldModifiers(s,p),control=surfaceControl(s,p);const factor=(1+advisorBonus(s,p,'administration'))*Math.max(.35,s.phenomena.reduce((a,e)=>a*(affected(e,p,s)?[.95,.85,.7,.6,.6][anomalies[e.kind].grade]:1),1))*w.stability/100*m.resources;return{credits:cash((12+w.development*9+w.buildings.port*18+w.buildings.exchange*12)*(1+bonus(s,'income')+s.tech.industry*.15)*factor*m.city*control.tax),alloy:cash((.8+w.development*.35+w.buildings.forge*4*m.city)*(1+bonus(s,'alloy')+s.tech.industry*.15)*factor*m.alloy*control.resources),science:cash((1+w.development*.3+w.buildings.lab*6*m.city)*(1+bonus(s,'science')+s.tech.physics*.15)*factor*control.resources),influence:cash((.5+w.development*.1+(w.buildings.office*.3+w.buildings.government*.5)*m.city)*(1+bonus(s,'influence')+s.tech.society*.2+s.civicLevel*.05)*factor*control.resources*([8,9,11].includes(worldBiome(s,p))?1:0))};}
export function dailyYield(s:State){const total=megaYield(s);s.worlds.forEach((w,i)=>{if(w.owner===0||s.surface?.operation?.planet===i&&surfaceControl(s,i).held>0){const y=yieldFor(s,i);for(const k of Object.keys(total) as (keyof typeof total)[])total[k]+=y[k];}});total.credits-=Math.max(0,s.fleets.reduce((n,f)=>n+f.ships.length,0)-1)*resourceCost(s,6);for(const k of Object.keys(total) as (keyof typeof total)[])total[k]=cash(total[k]);return total;}
export function defense(s:State,p:number,attacker=s.activeRealm,includeOrbital=true){
 if(!usableWorld(s,p))return 0;
 const w=s.worlds[p],f=w.owner>0?factionsFor(s)[w.owner-1]:null,profile=f?s.realmStates[f.id]:null;
 const proxy=f?{...s,...profile,race:f.race,government:f.gov,activeRealm:f.id,worlds:s.worlds.map(world=>({...world,owner:world.owner===w.owner?0:world.owner===0?w.owner:world.owner}))}:s,managed=w.owner===0||!!profile,mod=worldModifiers(proxy,p);
 const fleetDefense=managed?proxy.fleets.filter(f=>f.planet===p&&!f.dispatch&&!(proxy.journey&&f.id===proxy.activeFleet)).reduce((n,f)=>n+fleetStats(proxy,f).power*.6,0):0;
 const ground=((50+w.development*24+w.buildings.shield*100)*mod.city+(w.garrison*.4+troopPower(s,p)+(w.population??0)*15*surfaceControl(proxy,p).populationDefense)*mod.troops+raceStat(proxy,'combat')*.15)*(1+bonus(proxy,'defense')+(managed?proxy.tech.society*.1+advisorBonus(proxy,p,'command')+megaBonus(proxy,'defense'):0));
 const orbital=includeOrbital?orbitalBatteryPower(s,p,attacker)*mod.city*(1+bonus(proxy,'defense')+(managed?proxy.tech.arms*.1:0)):0;
 return Math.round((ground+orbital+fleetDefense)*nationalWeakness(s,realmId(s,w.owner),attacker));
}
export function price(s:State,p:number,item:number){return frontierQuote(s,p,item,bonus(s,'trade'));}
export function travelPlan(s:State,to:number,fleet?:FleetRecord){const {planets,systems}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 const start=planets[fleet?.planet??s.planet].system,end=planets[to]?.system;if(end===undefined)throw Error('목적지가 없습니다.');
 const stats=fleet?fleetStats(s,fleet):shipStats(s);if(start===end)return{path:[start,end],distance:1,days:1};
 const n=systems.length,dist=Array(n).fill(Infinity),prev=Array(n).fill(-1),visited=new Set<number>();dist[start]=0;
 for(let k=0;k<n;k++){let u=-1;for(let i=0;i<n;i++)if(!visited.has(i)&&(u<0||dist[i]<dist[u]))u=i;if(u<0||!Number.isFinite(dist[u]))break;if(u===end)break;visited.add(u);for(let v=0;v<n;v++){if(v===u)continue;const d=starDistance(u,v);if(d<=stats.range&&dist[u]+d<dist[v]){dist[v]=dist[u]+d;prev[v]=u;}}}
 if(!Number.isFinite(dist[end]))return null;const path=[end];let c=end;while(c!==start){c=prev[c];if(c<0)return null;path.unshift(c);}
 return{path,distance:cash(dist[end]),days:Math.max(1,Math.ceil(dist[end]/stats.speed)+(path.length-2))};
}
export function planetPosition(p:number,s?:GalaxyContext){const {systems,planets}=galaxyOf(s);const st=systems[planets[p].system],angle=(p%3)*Math.PI*2/3-Math.PI/2;return{x:st.x+Math.cos(angle)*24,y:st.y+Math.sin(angle)*24};}
export function journeyPoints(j:Pick<Journey,'from'|'to'|'path'|'start'>,s?:GalaxyContext){const {systems}=galaxyOf(s);const points=j.path.map(i=>({x:systems[i].x,y:systems[i].y}));if(j.start)points.unshift(j.start);else points[0]=planetPosition(j.from,s);points[points.length-1]=planetPosition(j.to,s);return points;}
export function journeyElapsed(s:State,fraction=0){return s.journey?clamp(s.day-s.journey.departDay+(s.paused?(s.pausedFraction??0):fraction),0,s.journey.days):0;}
// Round the cumulative consumption, so repeated sub-day course changes cannot erase fuel costs.
export function journeyFuel(s:State,j:Journey,completed=j.days){return Math.max(0,Math.round((resourceCost(s,(j.fuelOffset??0)+completed)-resourceCost(s,(j.fuelOffset??0)+j.processed))*100)/100);}
export function positionOnJourney(s:State,fraction=0){const j=s.journey;if(!j)return planetPosition(s.planet,s);const progress=journeyElapsed(s,fraction)/j.days,points=journeyPoints(j,s);const lengths=points.slice(1).map((p,i)=>Math.hypot(p.x-points[i].x,p.y-points[i].y));let remain=lengths.reduce((a,b)=>a+b,0)*progress;for(let i=0;i<lengths.length;i++){if(remain<=lengths[i]||i===lengths.length-1){const t=lengths[i]?remain/lengths[i]:progress;return{x:points[i].x+(points[i+1].x-points[i].x)*t,y:points[i].y+(points[i+1].y-points[i].y)*t};}remain-=lengths[i];}return points[0];}
export function reroutePlan(s:State,to:number,fraction=0){const {planets,systems}=galaxyOf(s);
 const j=s.journey,end=planets[to]?.system;if(!j||end===undefined)return null;
 const phase=s.paused?(s.pausedFraction??0):clamp(fraction,0,.999999),start=positionOnJourney(s,phase),stats=shipStats(s);
 const nodes=systems.map(st=>st.id===end?planetPosition(to,s):{x:st.x,y:st.y});
 const distance=(a:NavigationPoint,b:NavigationPoint)=>Math.hypot(a.x-b.x,a.y-b.y)/7;
 // The current position is a virtual departure node; never restart at the previous port.
 const dist=nodes.map(p=>{const d=distance(start,p);return d<=stats.range?d:Infinity;}),prev=nodes.map(()=>-1),visited=new Set<number>();
 for(let k=0;k<nodes.length;k++){
  let u=-1;for(let i=0;i<nodes.length;i++)if(!visited.has(i)&&(u<0||dist[i]<dist[u]))u=i;
  if(u<0||!Number.isFinite(dist[u])||u===end)break;visited.add(u);
  for(let v=0;v<nodes.length;v++){if(visited.has(v))continue;const d=distance(nodes[u],nodes[v]);if(d<=stats.range&&dist[u]+d<dist[v]){dist[v]=dist[u]+d;prev[v]=u;}}
 }
 if(!Number.isFinite(dist[end]))return null;
 const path=[end];for(let c=prev[end];c>=0;c=prev[c])path.unshift(c);
 // Arrival stays on the existing simulation clock; rerouting never delays world ticks.
 const duration=dist[end]/stats.speed+path.length-1,days=Math.max(1,Math.ceil(phase+duration-1e-9))-phase;
 const elapsed=journeyElapsed(s,phase),fuelOffset=(j.fuelOffset??0)+elapsed;
 const fuel=Math.round((journeyFuel(s,j,elapsed)+resourceCost(s,fuelOffset+days)-resourceCost(s,fuelOffset))*100)/100;
 return{start,path,distance:cash(dist[end]),days,fuel,fuelOffset,departDay:s.day+phase};
}
export function anomalyRoll(value:number){let t=0;for(let g=0;g<anomalyGrades.length;g++){t+=anomalyGrades[g].prob;if(value<t)return g;}return -1;}
export function developmentCost(s:State,p:number){const w=s.worlds[p];return Math.ceil((500+w.development*220)*(1+bonus(s,'develop'))*(w.owner>0?1.65:1));}
export function investmentRequired(s:State,p:number){return s.worlds[p].owner>0?5:3;}
export function claimCost(s:State,p:number){const factor=species[s.race].expansion?4:1;return s.worlds[p].owner>0?{credits:3000*factor,influence:80*factor}:{credits:250*factor,influence:30*factor};}
export function researchCost(s:State,key:Tech){const n=s.tech[key],labs=s.worlds.flatMap((w,p)=>w.owner===0&&w.buildings.lab>0&&usableWorld(s,p)?[(1+(w.buildings.lab-1)*.2)*worldModifiers(s,p).city]:[]);return{science:[120,360,900,2200][n]||0,credits:[200,500,1200,3000][n]||0,days:Math.max(1,Math.ceil((n+1)*3/Math.max(.1,...labs)))};}
export function anomalyCost(s:State,e:Phenomenon){const g=anomalyGrades[anomalies[e.kind].grade],m=1+bonus(s,'anomaly');return{credits:Math.ceil(g.cost*m),science:Math.ceil(g.science*m)};}
export function spend(s:State,cost:Partial<Record<'credits'|'alloy'|'science'|'influence',number>>){const paid=Object.fromEntries(Object.entries(cost).filter(([k])=>['credits','alloy','science','influence'].includes(k))) as typeof cost;for(const k of Object.keys(paid) as (keyof typeof paid)[]){paid[k]=resourceCost(s,paid[k]!);if(!Number.isFinite(paid[k])||paid[k]!<0||s[k]<paid[k]!)throw Error('자원이 부족합니다.');}for(const k of Object.keys(paid) as (keyof typeof paid)[])s[k]=cash(s[k]-paid[k]!);return paid;}
export function needLocal(s:State,p=s.planet){if(s.combat)throw Error('교전 중에는 함대를 정비하거나 이동할 수 없습니다.');if(s.journey)throw Error('항해 중에는 현지 시설을 이용할 수 없습니다.');if(s.planet!==p)throw Error('함대를 이 행성에 먼저 보내세요.');}
export function safeMarket(s:State){needLocal(s);if(s.hostiles.some(h=>h.planet===s.planet))throw Error('궤도를 봉쇄한 적을 먼저 토벌하세요.');const reason=marketBlockReason(s,s.planet);if(reason)throw Error(reason);}
function addEvent(s:State,grade:number){const {planets}=galaxyOf(s);const kind=grade*5+Math.floor(rng(s)*5);const p=Math.floor(rng(s)*planets.length);s.phenomena.push({id:s.nextEvent++,kind,planet:p,day:s.day,progress:0});note(s,`${anomalyGrades[grade].name} — ${anomalies[kind].name} · ${planets[p].name}`,grade>=3?'danger':'event');}
function aiTurn(s:State){const {systems,planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 if(s.aiPaused)return;
 factionsFor(s).forEach((f,idx)=>{const owner=idx+1,d=s.diplomacy[idx];if(s.multiplayer?.players[f.id]?.human||colonyCount(s,owner)===0||f.controlLost||s.sovereignty[f.id])return;
  if(s.day%12===0&&s.day-(f.lastExpansion??-100)>=species[f.race].expansion&&d.budget>=resourceCost({government:f.gov},900)){const held=systems.filter(st=>s.worlds.slice(st.id*3,st.id*3+3).some(w=>w.owner===owner));const candidate=planets.filter(p=>s.worlds[p.id].owner<0&&s.worlds[p.id].investment<2&&(p.system!==0||s.day>=100)&&held.some(h=>starDistance(h.id,p.system)<22)).sort((a,b)=>starDistance(a.system,f.home)-starDistance(b.system,f.home))[0];if(candidate){const w=s.worlds[candidate.id];w.owner=owner;w.native=null;w.development=Math.max(w.development,2);w.investment=0;w.garrison=140+Math.floor(s.day*.4);d.budget-=resourceCost({government:f.gov},900);f.lastExpansion=s.day;if(s.day%24===0)note(s,`${f.short} 세력이 ${candidate.name}의 지배권을 확보했습니다.`,'rival');}}
 });
 if(s.multiplayer){const active=s.activeRealm;for(const realm of Object.keys(s.multiplayer.players)){const i=s.factions.findIndex(f=>f.id===realm);if(realm!==s.activeRealm){if(i<0||!colonyCount(s,i+1)||s.factions[i].controlLost)continue;switchRealm(s,i,true);}aiInvasionTurn(s);}if(s.activeRealm!==active)switchRealm(s,s.factions.findIndex(f=>f.id===active),true,true);}else aiInvasionTurn(s);
}
function tickRealm(s:State){const {planets}=galaxyOf(s);
 if(s.controlLost||colonyCount(s)===0)return;
 const income=dailyYield(s);for(const k of Object.keys(income) as (keyof typeof income)[])s[k]=cash(clamp(s[k]+income[k],0,100000000));
 s.worlds.forEach((w,p)=>{if(w.owner===0&&usableWorld(s,p))w.stability=Math.min(100,w.stability+.5+bonus(s,'stability'));});
 s.hp=Math.min(shipStats(s).hp,s.hp+bonus(s,'regen'));for(const f of s.fleets)if(f.id!==s.activeFleet)f.hp=Math.min(fleetStats(s,f).hp,f.hp+bonus(s,'regen'));
 if(s.research&&!s.worlds.some((w,p)=>w.owner===0&&w.buildings.lab>0&&usableWorld(s,p)))s.research.doneDay++;
 if(s.research&&s.day>=s.research.doneDay&&s.worlds.some((w,p)=>w.owner===0&&w.buildings.lab>0&&usableWorld(s,p))){s.tech[s.research.key]=s.research.level;note(s,`연구 완료: ${s.research.key==='nav'?'성간 추진':s.research.key==='arms'?'함대 병기':s.research.key==='industry'?'행성 산업':s.research.key==='society'?'성간 행정':'차원 물리'} ${s.research.level}단계`,'research');s.research=null;}
 if(s.journey){const j=s.journey;const completed=s.day+1e-9>=j.departDay+j.days?j.days:clamp(s.day-j.departDay,0,j.days);s.fuel=Math.max(0,Math.round((s.fuel-journeyFuel(s,j,completed))*100)/100);j.processed=completed;if(completed===j.days){s.planet=j.to;note(s,`${planets[j.to].name} 궤도에 도착했습니다.`,'travel');s.journey=null;}}
 syncActive(s);expansionTick(s);commandTick(s);frontierRealmTick(s);
 checkOutcome(s);
}
export function tick(s:State){const {planets}=galaxyOf(s);
 s.day++;tickRealm(s);
 if(!s.aiPaused)s.diplomacy.forEach((d,i)=>{d.budget=Math.min(1000000,d.budget+colonyCount(s,i+1)*22);});
 const active=s.activeRealm;
 for(const id of Object.keys(s.realmStates)){
  const index=s.factions.findIndex(f=>f.id===id);if(index<0||s.factions[index].controlLost||colonyCount(s,index+1)===0)continue;
  // A queued battle may defeat the selected realm; restore its saved view so defeat and emigration remain usable.
  switchRealm(s,index,true);tickRealm(s);const back=s.factions.findIndex(f=>f.id===active);switchRealm(s,back,true,true);
 }
 aiTurn(s);racialTick(s);frontierTick(s);surfaceTick(s);
 for(const e of [...s.phenomena]){const grade=anomalies[e.kind].grade,g=anomalyGrades[grade];e.progress=clamp(Math.floor((s.day-e.day)/g.days*100),0,100);if(e.progress>=100){if(grade<2){s.phenomena=s.phenomena.filter(x=>x.id!==e.id);note(s,`${anomalies[e.kind].name}의 신호가 소실되었습니다.`,'event');}else if((s.day-e.day-g.days)%15===0){const hits=planets.filter(p=>affected(e,p.id,s)&&s.worlds[p.id].owner>=0);if(hits.length){const p=hits[Math.floor(rng(s)*hits.length)],w=s.worlds[p.id];w.development=Math.max(1,w.development-1);w.stability=Math.max(10,w.stability-30);if(grade===4&&w.stability<=25){w.owner=-1;w.investment=0;}note(s,`${anomalies[e.kind].name}이 ${p.name}을 강타했습니다. 개발도와 안정도가 하락했습니다.`,'danger');}}}}
 if(s.phenomena.length<12){const grade=anomalyRoll(rng(s));if(grade>=0)addEvent(s,grade);}
 if(s.day%30===0&&s.hostiles.length<24){const candidates=planets.filter(p=>p.system!==Math.floor(s.capital/3)&&s.worlds[p.id].owner!==0&&s.surface?.operation?.planet!==p.id&&!s.hostiles.some(h=>h.planet===p.id));if(candidates.length){const p=candidates[Math.floor(rng(s)*candidates.length)];const kind=Math.min(5,Math.floor(rng(s)*(2+s.day/60)));s.hostiles.push({planet:p.id,kind,hp:threats[kind].hp});}}
 checkOutcome(s);saveRelations(s);
}
export function advance(input:State,now=Date.now()):State{const s=refreshSandbox(ensureFrontier(ensureContactRules(ensurePolities(ensureCommand(ensureExpansion(structuredClone(input))))),now));const activity=accountRebellionActivity(s,now);if(surfaceClock(s,now))return s;presenceTick(s,now);checkOutcome(s);if(!s.started||s.paused||now<s.lastAt)return s;const elapsed=Math.floor((now-s.lastAt)/DAY_MS),steps=Math.min(elapsed,MAX_OFFLINE_DAYS);for(let i=0;i<steps;i++)tick(s);if(elapsed>MAX_OFFLINE_DAYS){s.lastAt=now;note(s,'부재 중 진행은 최대 120일까지 반영했습니다. 이후 시간은 정지 상태로 처리했습니다.');}else s.lastAt+=steps*DAY_MS;progressRebellions(s,activity);ensureMarket(s,s.planet,now);return refreshSandbox(s);}
function finishEvent(s:State,e:Phenomenon){const grade=anomalies[e.kind].grade;s.phenomena=s.phenomena.filter(x=>x.id!==e.id);s.credits+=anomalyGrades[grade].reward;s.science+=anomalyGrades[grade].science*1.5;s.influence+=10*(grade+1);s.stats.resolved++;s.xp+=100;note(s,`${anomalies[e.kind].name} 해결. ${anomalyGrades[grade].reward.toLocaleString()} 크레딧과 연구 자료 획득.`,'success');}
export function act(input:State,a:Action,now=Date.now()):State{
 let s=advance(input,now);const {planets,systems}=galaxyOf(s);const p=a.target===undefined?s.planet:a.target;
 if(!Number.isInteger(p)||p<0||p>1_000_000)throw Error('잘못된 대상입니다.');
 if(['travel','reroute','invest','claim','build','invade'].includes(a.type)&&p>=planets.length)throw Error('행성이 없습니다.');
 if(a.type==='fireSuper'&&Number(a.key)!==2&&p>=planets.length)throw Error('행성이 없습니다.');if(a.type==='fireSuper'&&Number(a.key)!==2&&s.combat?.planet===p)throw Error('현지 함대의 교전이 끝난 후 발사하세요.');
 if(a.type==='resetProgress'){if(!a.confirm)throw Error('현재 세력의 모든 진행을 삭제하려면 예를 선택하세요.');return restartCampaign(s,now);}
 if(a.type==='start'||a.type==='reset'||a.type==='emigrate'){
  if(a.type==='start'&&s.started)throw Error('이미 시작된 원정입니다.');if(a.type!=='start'&&!a.confirm)throw Error('새 원정 확인이 필요합니다.');
  if(!Number.isInteger(a.race)||a.race!<0||a.race!>=species.length||!Number.isInteger(a.government)||a.government!<0||a.government!>=governments.length)throw Error('종족과 통치 체제를 선택하세요.');
  if(!s.sandbox&&species[a.race!].hidden)throw Error('히든 종족은 개발자 샌드박스에서만 선택할 수 있습니다.');if(!governmentAllowed(a.race!,a.government!))throw Error('이 종족이 선택할 수 없는 정치 체제입니다.');if(a.opponents!==undefined&&(!Number.isInteger(a.opponents)||a.opponents<1||a.opponents>10))throw Error('상대 세력 수는 1~10개입니다.');
  const locale=isLocale(a.locale)?a.locale:'ko',sandbox=s.sandbox,emigrations=s.emigrations+(s.started?1:0),seed=((s.rng+now)>>>0)||1,galaxy=!s.started&&s.galaxy?s.galaxy:generateGalaxy(seed,locale);const home=galaxy.kind==='legacy'?(a.home??0):galaxy.startPlanet;s=initial(now,seed,a.opponents??8,{sandbox,race:a.race!,home,galaxy});s.campaignLocale=locale;s.emigrations=emigrations;s.sandbox=sandbox;s.started=true;s.paused=false;s.race=a.race!;s.government=a.government!;s.name=a.name?.trim().slice(0,64)||localiseNationName('신성 원정단',locale);configureAdmiral(s,{...a,home});s.hiveCorePlanet=s.capital;prepareNewGalaxy(s,locale);racialSetup(s);s.cargo[0]=startingFood(s.race,s.government);s.hp=fleetStats(s).hp;syncActive(s);s.log=s.log.map(l=>({...l,text:l.text.replace('식량 10단위',`식량 ${s.cargo[0]}단위`)}));note(s,`${species[s.race].name} · ${governments[s.government].name} · 상대 ${s.opponents}개 세력으로 원정을 시작합니다.`,'mission');ensureMarket(s,s.planet,now);refreshSandbox(ensureContactRules(s));s.campaignOrigin=JSON.stringify(s);return s;
 }
 if(!s.started)throw Error('먼저 문명을 창설하세요.');
 if(s.outcome==='lost'&&!['devControlFaction','devPauseAI','dismissOutcome','pause'].includes(a.type))throw Error('소멸한 세력은 조종할 수 없습니다. 은하 탈출 이민으로 새 원정을 시작하세요.');
 surfaceGuard(s,a);
 if(a.type==='pause'){if(s.paused){s.lastAt=now-(s.pausedFraction??0)*DAY_MS;delete s.pausedFraction;}else{s.pausedFraction=clamp((now-s.lastAt)/DAY_MS,0,.999999);s.lastAt=now;}s.paused=!s.paused;return s;}
 if(approvalGate(s,a))return s;
 if(a.type==='castMagic')requireUsable(s,p);
 if(['invest','claim','build','reinforce','forge','work','hireOfficer','refreshOfficers','trade','repair','refuel','buildShip','buyShip'].includes(a.type))requireUsable(s,['invest','claim','build','reinforce','forge'].includes(a.type)?p:s.planet);
 if(surfaceAction(s,a,now)||frontierAction(s,a,now)||polityAction(s,a)||contactAction(s,a)||commandAction(s,a,now)||expansionAction(s,a,now)){syncActive(s);checkOutcome(s);saveRelations(s);reanchorRebellionRealm(s,now);ensureMarket(s,s.planet,now);return refreshSandbox(s);}
 if(a.type==='travel'){needLocal(s);if(s.expedition?.fleet===s.activeFleet)throw Error('유적 탐사가 끝난 후 출항하세요.');if(s.shipyard.some(o=>o.fleet===s.activeFleet))throw Error('함선 건조 완료 후 출항하세요.');if(p===s.planet)throw Error('이미 이 행성에 있습니다.');const route=travelPlan(s,p);if(!route)throw Error('현재 함선의 항속거리로 도달할 수 없습니다.');if(s.fuel<resourceCost(s,route.days))throw Error('도착까지 필요한 연료가 부족합니다.');if(s.hp<shipStats(s).hp*.15)throw Error('출항 전 선체를 수리하세요.');s.journey={from:s.planet,to:p,...route,departDay:s.day,processed:0};s.paused=false;delete s.pausedFraction;s.lastAt=now;note(s,`${planets[p].name}으로 출항. 예정 ${route.days}일 · ${route.days*10}초.`,'travel');}
 else if(a.type==='reroute'){
  if(!s.journey)throw Error('항해가 이미 끝났습니다. 새 항로를 설정해 출항하세요.');
  if(s.combat)throw Error('교전 중에는 행선지를 변경할 수 없습니다.');
  if(a.target===undefined)throw Error('새 목적지를 선택하세요.');
  if(p===s.journey.to)throw Error('이미 이 행성으로 항해 중입니다.');
  const fraction=clamp((now-s.lastAt)/DAY_MS,0,.999999),route=reroutePlan(s,p,fraction);
  if(!route)throw Error('현재 위치에서 함선의 항속거리로 도달할 수 없습니다.');
  if(s.fuel<route.fuel)throw Error('변경한 목적지까지 필요한 연료가 부족합니다. 가까운 행성을 선택하세요.');
  const j=s.journey,previous=planets[j.to].name,consumed=journeyFuel(s,j,journeyElapsed(s,fraction));
  s.fuel=Math.max(0,Math.round((s.fuel-consumed)*100)/100);
  const {fuel,...next}=route;s.journey={from:j.from,to:p,...next,processed:0};
  note(s,`행선지 변경: ${previous} → ${planets[p].name}. 현재 위치에서 ${Math.ceil(route.days*10)}초 후 도착 · 잔여 항로 연료 ${Math.round((fuel-consumed)*100)/100}.`,'travel');
 }
 else if(a.type==='survey'){needLocal(s);const currentSystem=planets[s.planet].system;const fresh=planets.filter(p=>p.system===currentSystem&&!s.worlds[p.id].surveyed);if(!fresh.length)throw Error('성계 탐사가 완료되었습니다.');if(s.fuel<resourceCost(s,5))throw Error('탐사 연료가 부족합니다.');s.fuel-=resourceCost(s,5);fresh.forEach(p=>s.worlds[p.id].surveyed=true);s.science+=fresh.length*45;s.stats.surveyed+=fresh.length;s.xp+=fresh.length*50;note(s,`${systems[currentSystem].name}: 행성 ${fresh.length}곳 탐사. 연구 ${fresh.length*45} 획득.`,'research');}
 else if(a.type==='trade'){tradeGoods(s,Number(a.key),a.amount!,a.mode||'');}
 else if(a.type==='refuel'){safeMarket(s);const n=shipStats(s).fuel-s.fuel;if(n<=0)throw Error('연료가 가득합니다.');spend(s,{credits:n*3});s.fuel=shipStats(s).fuel;note(s,`연료 ${n} 보급 · ${n*3} Cr`);}
 else if(a.type==='repair'){safeMarket(s);const missing=shipStats(s).hp-s.hp;if(missing<=0)throw Error('선체가 온전합니다.');spend(s,{credits:Math.ceil(missing*2*(1+bonus(s,'repair')))});s.hp=shipStats(s).hp;note(s,'선체 수리를 마쳤습니다.');}
 else if(a.type==='invest'){
  const w=s.worlds[p];if(!w.surveyed)throw Error('성계를 먼저 탐사하세요.');if(s.hostiles.some(h=>h.planet===p))throw Error('궤도를 봉쇄한 적을 먼저 토벌하세요.');if(w.owner===0&&w.development>=surfaceControl(s,p).developmentLimit)throw Error('추가 섹터를 점령해야 행성 개발 면적을 확장할 수 있습니다.');if(w.development>=8&&w.investment>=investmentRequired(s,p))throw Error('최대 개발 단계입니다.');if(w.owner>0){if(!peacefulFaction(s,w.owner-1))throw Error('괴물 세력의 행성은 전쟁으로 점령해야 합니다.');const d=s.diplomacy[w.owner-1];if(!['trade','alliance'].includes(d.treaty)||d.relation<30)throw Error('외국 행성 투자에는 교역협정과 호감도 30이 필요합니다.');}
  spend(s,{credits:developmentCost(s,p)});w.development=Math.min(8,w.development+1);w.investment++;w.stability=Math.min(100,w.stability+5);note(s,`${planets[p].name} 개발 투자. 개발도 ${w.development} · 누적 투자 ${w.investment}회.`,'colony');
 }
 else if(a.type==='claim'){requireExpansion(s);const w=s.worlds[p];if(w.native)throw Error('특수부대 궤도 강하로 토착 위협을 먼저 제거하세요.');if(w.owner===0)throw Error('이미 지배 중인 행성입니다.');if(!w.surveyed||w.investment<investmentRequired(s,p))throw Error('탐사와 필요한 개발 투자를 먼저 완료하세요.');if(s.hostiles.some(h=>h.planet===p))throw Error('궤도 위협을 먼저 제거하세요.');if(w.owner>0){if(!peacefulFaction(s,w.owner-1))throw Error('괴물 세력의 행성은 전쟁으로 점령해야 합니다.');const d=s.diplomacy[w.owner-1];if(!['trade','alliance'].includes(d.treaty)||d.relation<40)throw Error('평화적 이양에는 협정과 호감도 40이 필요합니다.');d.relation-=10;}spend(s,claimCost(s,p));recordExpansion(s);w.owner=0;w.stability=90;w.garrison=defense(s,p);note(s,`${planets[p].name}의 지배권을 확보했습니다. 이제 세입·합금·연구·영향력을 생산합니다.`,'success');}
 else if(a.type==='build'){const w=s.worlds[p],b=buildings.find(b=>b.key===a.key);if(!b)throw Error('시설을 선택하세요.');if(w.owner!==0)throw Error('지배 행성에만 시설을 건설할 수 있습니다.');const lv=w.buildings[b.key];if(lv>=surfaceControl(s,p).facilityLimit)throw Error('추가 섹터 점령으로 시설 개발 가능 면적을 확보하세요.');if(lv>=3)throw Error('시설이 최대 단계입니다.');spend(s,{credits:b.cost*(lv+1),alloy:b.alloy*(lv+1)});w.buildings[b.key]++;note(s,`${planets[p].name} · ${b.name} ${lv+1}단계 건설.`,'colony');}
 else if(a.type==='research'){if(!s.worlds.some((w,i)=>w.owner===0&&w.buildings.lab>0&&usableWorld(s,i)))throw Error('지배 행성에 연구단지를 건설하세요.');const key=a.key as Tech;if(!Object.prototype.hasOwnProperty.call(s.tech,key))throw Error('연구 분야를 선택하세요.');if(s.research)throw Error('진행 중인 연구가 있습니다.');if(s.tech[key]>=4)throw Error('최대 연구 단계입니다.');const c=researchCost(s,key);spend(s,c);s.research={key,level:s.tech[key]+1,doneDay:s.day+c.days};note(s,`새 기술 연구 착수. ${c.days}일 후 완료.`,'research');}
 else if(a.type==='weapon'){needLocal(s);if(p>2)throw Error('무장을 선택하세요.');if(s.weapon===p)throw Error('이미 장착한 무장입니다.');spend(s,{credits:600,alloy:20});s.weapon=p;note(s,'기함의 주무장을 교체했습니다.','fleet');}
 else if(a.type==='diplomacy'){
  if(p>=factionsFor(s).length)throw Error('세력을 선택하세요.');if(!peacefulFaction(s,p)&&a.mode!=='war')throw Error('카빌라와는 교역·외교·휴전이 불가능합니다.');if((s.diplomaticCooldowns[[s.activeRealm,factionsFor(s)[p].id].sort().join('|')]||0)>now)throw Error('독립 직후에는 외교할 수 없습니다.');const d=s.diplomacy[p];if(colonyCount(s,p+1)===0)throw Error('이 세력은 소멸했습니다.');
  if(a.mode==='envoy'){if(d.treaty==='war')throw Error('전쟁을 먼저 끝내세요.');spend(s,{credits:500,influence:5});d.relation=clamp(d.relation+20+bonus(s,'diplomacy'),-100,100);}
  else if(a.mode==='trade'){if(d.treaty!=='none'||d.relation<20)throw Error('협정이 없는 상태에서 호감도 20이 필요합니다.');spend(s,{credits:1000,influence:20});d.treaty='trade';}
  else if(a.mode==='alliance'){if(d.treaty==='war'||d.treaty==='alliance'||d.relation<60||s.rank<1)throw Error('행성 국가 이상, 호감도 60, 평화 상태가 필요합니다.');spend(s,{credits:3000,influence:50});const dark=s.government===9||factionsFor(s)[p].gov===9;if(rng(s)<allianceChance(s,p)){d.treaty='alliance';if(s.government===9)forceDarkGovernment(s,p);else if(factionsFor(s)[p].gov===9){s.government=9;s.forcedGovernment=true;note(s,'동맹 조건에 따라 고대 암흑신정으로 강제 개종되었습니다.','diplomacy');}}else{if(dark){d.treaty='war';d.relation=-100;}note(s,`${factionsFor(s)[p].name}: 동맹 제안이 거절되었습니다.${dark?' 즉시 전쟁 상태로 전환됩니다.':''}`,'danger');saveRelations(s);return refreshSandbox(s);}}
  else if(a.mode==='war'){if(d.treaty==='war')throw Error('이미 전쟁 중입니다.');d.treaty='war';d.relation=-80;}
  else if(a.mode==='peace'){if(d.treaty!=='war')throw Error('전쟁 중인 세력이 아닙니다.');spend(s,{credits:2500,influence:20});d.treaty='none';d.relation=-10;}
  else throw Error('외교 방침을 선택하세요.');note(s,`${factionsFor(s)[p].name}: ${a.mode==='envoy'?'외교 사절 파견':a.mode==='trade'?'교역협정 체결':a.mode==='alliance'?'동맹 체결':a.mode==='war'?'전쟁 선포':'휴전 조약 체결'}`,'diplomacy');
 }
 else if(a.type==='reform'){if(s.forcedGovernment||!governmentAllowed(s.race,p))throw Error('이 종족의 고유 정치 체제를 벗어날 수 없습니다.');if(!s.worlds.some((w,i)=>w.owner===0&&w.buildings.government>0&&usableWorld(s,i)))throw Error('지배 행성에 정부청사가 필요합니다.');if(p>=governments.length||p===s.government)throw Error('다른 통치 체제를 선택하세요.');if(s.day-s.lastReform<30)throw Error('체제 개혁은 30일마다 가능합니다.');spend(s,{credits:2500,influence:80});s.government=p;s.lastReform=s.day;note(s,`통치 체제 개혁: ${governments[p].name}`,'empire');}
 else if(a.type==='proclaim'){const next=s.rank+1;if(!ranks[next]||eligibleRank(s)<next)throw Error('필요한 행성과 성계의 지배권을 먼저 확보하세요.');spend(s,{credits:next*1500,influence:next*40});s.rank=next;note(s,`${ranks[next].name} 수립을 선포했습니다. 승리는 상대 세력의 소멸로 결정됩니다.`,'empire');}
 else if(a.type==='resolve'){const e=s.phenomena.find(x=>x.id===p);if(!e)throw Error('이미 종료된 이상현상입니다.');spend(s,anomalyCost(s,e));finishEvent(s,e);}
 else if(a.type==='contain'){const e=s.phenomena.find(x=>x.id===p);if(!e)throw Error('이미 종료된 이상현상입니다.');if(anomalies[e.kind].grade<2)throw Error('III급 이상의 이상현상만 봉쇄할 수 있습니다.');spend(s,{alloy:150,science:100});e.day+=25;e.progress=Math.max(0,e.progress-25);note(s,`${anomalies[e.kind].name}: 방어막 투입으로 임계 시점을 25일 늦췄습니다.`,'event');}
 else if(a.type==='buildSuper'){const def=availableWeapon(s,p);if(!def)throw Error('무기를 선택하세요.');if(s.superweapons[p].owned)throw Error('이미 건조했습니다.');if(s.rank<def.rank||s.tech.arms<def.arms||s.tech.physics<def.physics)throw Error('국가 단계와 선행 연구가 부족합니다.');spend(s,{credits:def.cost,alloy:def.alloy,science:def.science});s.superweapons[p]={owned:true,readyDay:s.day+def.charge};note(s,`${def.name} 건조 완료. ${def.charge}일 충전 후 가동 가능합니다.`,'weapon');}
 else if(a.type==='fireSuper'){
  const weapon=Number(a.key),def=availableWeapon(s,weapon),owned=s.superweapons[weapon];if(!def||!owned?.owned||owned.readyDay>s.day)throw Error('무기가 준비되지 않았습니다.');
  if(weapon===0){const w=s.worlds[p],enemy=s.hostiles.find(h=>h.planet===p);if(w.owner===0)throw Error('자신의 행성을 공격할 수 없습니다.');if(!enemy&&w.owner<1)throw Error('포격할 적이 없습니다.');if(enemy){s.hostiles=s.hostiles.filter(h=>h!==enemy);s.credits+=threats[enemy.kind].reward;s.alloy+=threats[enemy.kind].alloy;s.stats.defeated++;}if(w.owner>0){s.diplomacy[w.owner-1].treaty='war';w.owner=-1;w.garrison=0;w.investment=0;w.surveyed=true;w.development=Math.max(1,w.development-2);w.stability=30;w.buildings.shield=0;}s.diplomacy.forEach((d,i)=>{if(s.factions[i].race!==14)d.relation=Math.max(-100,d.relation-20);});note(s,`항성 창 발사: ${planets[p].name} 궤도의 적 전력과 지배 체계가 붕괴했습니다.`,'weapon');}
  else if(weapon===1){const w=s.worlds[p];if(w.owner!==0)throw Error('지배 행성만 조율할 수 있습니다.');w.development=Math.min(8,w.development+2);w.stability=100;w.terraformed=true;s.phenomena=s.phenomena.filter(e=>!(e.planet===p&&anomalies[e.kind].grade<=2));note(s,`${planets[p].name} 행성 조율 완료. 온대 환경과 개발도를 복구했습니다.`,'weapon');}
  else {const e=s.phenomena.find(x=>x.id===p);if(!e||anomalies[e.kind].grade<3)throw Error('봉합할 IV~V급 이상현상을 선택하세요.');finishEvent(s,e);note(s,'차원 봉합기를 가동해 위협의 근원을 소거했습니다.','weapon');}
  owned.readyDay=s.day+def.charge;
 }
 else throw Error('지원하지 않는 명령입니다.');
 syncActive(s);checkOutcome(s);saveRelations(s);ensureMarket(s,s.planet,now);return refreshSandbox(s);
}

function restartCampaign(s:State,now:number):State{
 let fresh:State;
 if(s.campaignOrigin){fresh=JSON.parse(s.campaignOrigin) as State;fresh.campaignOrigin=s.campaignOrigin;}
 else {
  const player=s.activeRealm==='player'?s:s.realmStates.player??s;
  const home=player.admiral.home,galaxy=s.galaxy??legacyGalaxy;
  // A legacy save has no launch snapshot. Keep its known roster and homes,
  // then reconstruct opening territories using the same normal setup routine.
  const roster=s.factions.filter(f=>f.id!=='player').map(f=>({...f,controlLost:false,collapseDay:-1,lastExpansion:-100,hiveCore:f.home*3}));
  if(s.activeRealm!=='player')roster.push({id:s.activeRealm,name:s.name,short:s.name,race:s.race,gov:s.government,color:s.realmColors?.[s.activeRealm]??'#8ce8ce',home:Math.floor(s.admiral.home/3),personality:'balanced',aggression:.5,leader:s.admiral.portrait,controlLost:false,collapseDay:-1,lastExpansion:-100,hiveCore:s.admiral.home});
  fresh=initial(now,galaxy.seed||41809,roster.length,{sandbox:s.sandbox,race:player.race,home,galaxy,factions:roster});
  fresh.sandbox=s.sandbox;fresh.started=true;fresh.paused=false;fresh.name=player.name;fresh.race=player.race;fresh.government=player.government;
  configureAdmiral(fresh,{type:'start',home,admiral:player.admiral.portrait});fresh.hiveCorePlanet=fresh.capital;racialSetup(fresh);fresh.cargo[0]=startingFood(fresh.race,fresh.government);fresh.hp=fleetStats(fresh).hp;syncActive(fresh);fresh.emigrations=s.emigrations;fresh.campaignLocale=s.campaignLocale;
  refreshSandbox(fresh);fresh.campaignOrigin=JSON.stringify(fresh);
 }
 fresh.lastAt=now;fresh.paused=false;delete fresh.pausedFraction;fresh.markets={};fresh.loungeVisits={};fresh.lastPresence=now;
 ensureMarket(fresh,fresh.planet,now);return refreshSandbox(fresh);
}

export {legacyGalaxy} from "./galaxy-data";
