import {galaxyOf,galaxyDistance} from './galaxy-data';
import {equipmentStats,worldModifiers,gateLocations,gateBlock,recordAttack,nationalWeakness,realmId,consumeLots,usableWorld} from './frontier';
import {goods} from './cosmos';
import {vesselName} from './ships';
import {isLeader} from './expansion';
import {raceStat,resourceCost,fleetAllowed,requireExpansion,recordExpansion,materializeRealm} from './polity';
import {marketBlockReason,recruitAllowed,officerUsable,captureOfficer} from './contact';
import {megaBonus} from './megastructures';
import {constructionDays} from './command';
import {buildings,hulls,threats,superweapons,anomalies,type Building} from './cosmos';
import {MAX_FLEETS,MAX_SHIPS,officers,admiralCandidates,admiralStats,ruins,racialWeapons,racialWeaponCost} from './expansion';
import {bonus,spend,note,shipStats,defense,needLocal,safeMarket,travelPlan,rng,type State,type Action,type FleetRecord} from './engine';

const clamp=(v:number,lo:number,hi:number)=>Math.min(hi,Math.max(lo,v));
export function activeFleet(s:State){return s.fleets.find(f=>f.id===s.activeFleet)!;}
export function crewFor(s:State,fleet:number){return s.officers.filter(o=>o.assignment==='fleet'&&o.target===fleet&&officerUsable(s,o)).map(o=>officers[o.id]);}
export function advisorBonus(s:State,planet:number,key:'administration'|'command'){return s.officers.filter(o=>o.assignment==='planet'&&o.target===planet&&officerUsable(s,o)).reduce((sum,o)=>sum+officers[o.id][key]/500,0);}
export function fleetStats(s:State,f=activeFleet(s)){
 const main=f.ships.find(x=>x.id===f.flagship)||f.ships[0],h=hulls[main.hull],list=f.ships.map(x=>{const stats=equipmentStats(x);return {...stats,power:stats.power*(s.race===14&&(stats.category==='fighter'||stats.tier<=5)?1.25:1)};}),crew=crewFor(s,f.id);
 const armor=list.reduce((n,x)=>n+x.armor*x.hp,0)/Math.max(1,list.reduce((n,x)=>n+x.hp,0)),carriers=Math.min(.24,list.filter(x=>x.subclass==='항공모함').length*.08);
 const station=s.worlds[f.planet]?.owner===0&&!f.dispatch&&!(s.journey&&f.id===s.activeFleet)?worldModifiers(s,f.planet).fleet:s.race===4?1.15:1;
 return {...h,name:vesselName(h,s.race),armor,power:Math.round(list.reduce((n,h)=>n+h.power,0)*(1+bonus(s,'power')+s.tech.arms*.18+carriers+megaBonus(s,'power')+crew.reduce((n,c)=>n+c.command/1000,0))*station*10)/10,hp:Math.round(list.reduce((n,h)=>n+h.hp,0)*(s.race===4?1.15:1)),range:Math.floor(Math.min(...list.map(h=>h.range))*(1+bonus(s,'range')+s.tech.nav*.1+megaBonus(s,'range'))),speed:Math.max(.2,Math.round(Math.min(...list.map(h=>h.speed))*(1+bonus(s,'speed')+s.tech.nav*.1+crew.reduce((n,c)=>n+c.exploration/1000,0))*raceStat(s,'mobility')*10)/10),capacity:Math.floor(list.reduce((n,h)=>n+h.cargo,0)*raceStat(s,'transport')),fuel:Math.min(...list.map(h=>h.fuel))};
}
export function syncActive(s:State){const f=activeFleet(s);if(!f)return;f.planet=s.planet;f.hp=s.hp;f.fuel=s.fuel;f.cargo=[...s.cargo];f.costs=[...(s.cargoCost||[0,0,0,0,0,0])];f.weapon=s.weapon;f.lots=structuredClone(s.cargoLots||{});s.ship=(f.ships.find(x=>x.id===f.flagship)||f.ships[0]).hull;s.ownedHulls=[...new Set(s.fleets.flatMap(f=>f.ships.map(x=>x.hull)))];s.escorts=f.ships.length-1;}
function loadActive(s:State,f:FleetRecord){s.activeFleet=f.id;s.planet=f.planet;s.ship=(f.ships.find(x=>x.id===f.flagship)||f.ships[0]).hull;s.hp=f.hp;s.fuel=f.fuel;s.cargo=[...f.cargo];s.cargoCost=[...(f.costs||[0,0,0,0,0,0])];s.weapon=f.weapon;s.cargoLots=structuredClone(f.lots||{});s.journey=null;syncActive(s);}
export function ensureExpansion(s:State):State{
 s.loungeVisits??={};
 if(s.version===2&&s.fleets?.length)return s;
 const oldHp=s.hp,oldMax=hulls[s.ship].hp,oldEscorts=s.escorts;
 for(const w of s.worlds)for(const b of buildings){if(!Number.isFinite(w.buildings[b.key]))w.buildings[b.key]=w.owner===0&&['government','exchange','cantina','office','archive'].includes(b.key)?1:0;}
 let uid=1;const units=[s.ship,...s.ownedHulls.filter(h=>h!==s.ship),...Array.from({length:oldEscorts},()=>1)].map(hull=>({id:uid++,hull,modules:{},ready:{}}));
 s.fleets=[];
 while(units.length){const ships=units.splice(0,MAX_SHIPS),id=s.fleets.length+1;s.fleets.push({id,name:id===1?'제1 원정함대':`예비 함대 ${id}`,ships,flagship:ships[0].id,planet:s.planet,hp:ships.reduce((n,x)=>n+hulls[x.hull].hp,0)*clamp(oldHp/oldMax,.01,1),fuel:Math.min(s.fuel,...ships.map(x=>hulls[x.hull].fuel)),cargo:id===1?[...s.cargo]:[0,0,0,0,0,0],weapon:s.weapon,dispatch:null});}
 s.activeFleet=1;s.nextFleet=s.fleets.length+1;s.nextShip=uid;s.shipyard=[];s.officers=[];s.admiral={name:'원정 제독',portrait:s.race*2,home:s.capital,exploration:65,knowledge:65};s.civicLevel=0;s.forgeJob=null;s.officeJob=null;s.lastWorkDay=-10;s.expedition=null;s.discoveries=[];s.explorationAttempts={};s.combat=null;
 while(s.superweapons.length<4)s.superweapons.push({owned:false,readyDay:0});
 s.version=2;const oldJourney=s.journey;loadActive(s,s.fleets[0]);s.journey=oldJourney;return s;
}
export function configureAdmiral(s:State,a:Action){const {planets}=galaxyOf(s);
 const home=a.home??0,portrait=a.admiral??admiralCandidates(s.race)[Math.floor(rng(s)*admiralCandidates(s.race).length)].id;
 if(!planets[home]||!admiralCandidates(s.race).some(o=>o.id===portrait))throw Error('출신과 제독을 선택하세요.');
 s.admiral={name:officers[portrait].name+' 제독',portrait,home,...admiralStats(portrait)};
 {if(home!==0&&s.worlds[0].owner===0){s.worlds[0].owner=-1;s.worlds[0].investment=0;}const w=s.worlds[home];w.owner=0;w.surveyed=true;w.investment=3;w.development=3;w.stability=100;for(const b of buildings)w.buildings[b.key]=1;s.capital=home;s.planet=home;s.hostiles=s.hostiles.filter(h=>h.planet!==home);s.log=[];note(s,`${planets[home].name}에서 원정을 시작했습니다. 교역과 행성 개발로 세력을 확장하세요.`,'mission');}
 syncActive(s);
}
export function facilityLevel(s:State,p:number,key:Building){
 const w=s.worlds[p];if(!usableWorld(s,p))return 0;if(w.owner===0)return w.buildings[key];
 if(marketBlockReason(s,p))return 0;
 if(['port','exchange','office'].includes(key))return 1;
 if(key==='cantina'&&p%3===0)return 1;
 if(key==='archive'&&p%3!==1)return 1;
 return 0;
}
export function requireFacility(s:State,p:number,key:Building){if(!facilityLevel(s,p,key))throw Error(`${buildings.find(b=>b.key===key)?.name} 시설이 필요합니다.`);}
export const LOUNGE_REFRESH_COST=500;
const LOUNGE_PERIOD=3_600_000;
export const FOREIGN_VISITOR_CHANCE=.075;
function loungePool(s:State,foreign=false){return officers.filter(o=>recruitAllowed(s,o.id)&&(foreign?o.race!==s.race&&o.race!==4&&!isLeader(o.id):o.race===s.race)&&o.id!==s.admiral.portrait&&!s.officers.some(x=>x.id===o.id)&&!s.captives.includes(o.id));}
export function officerOffers(s:State,p:number,now:number){
 if(!s.worlds[p]||!facilityLevel(s,p,'cantina'))return [];
 const pool=loungePool(s);
 const visit=s.loungeVisits?.[p];
 if(visit&&now<visit.expiresAt)return visit.ids.flatMap(id=>{const o=[...pool,...loungePool(s,true)].find(o=>o.id===id);return o?[o]:[];});
 if(s.sandbox)return pool;
 // A full hourly cycle reaches every eligible identity, without duplicate cards.
 const seed=((Math.imul(p+1,2654435761)>>>0)+Math.floor(now/LOUNGE_PERIOD))%pool.length;
 return Array.from({length:Math.min(4,pool.length)},(_,i)=>pool[(seed+i)%pool.length]);
}
export function loungeNextChange(s:State,p:number,now:number){const visit=s.loungeVisits?.[p];return visit&&now<visit.expiresAt?visit.expiresAt:(Math.floor(now/LOUNGE_PERIOD)+1)*LOUNGE_PERIOD;}
export function loungeRefreshBlockReason(s:State,p:number,..._clock:number[]){
 void _clock;
 if(!s.worlds[p])return '행성이 없습니다.';
 if(s.planet!==p||s.journey||s.combat)return '이 행성에 정박해야 방문 인재를 교체할 수 있습니다.';
 if(s.hostiles.some(h=>h.planet===p))return '궤도를 봉쇄한 적을 먼저 토벌하세요.';
 const market=marketBlockReason(s,p);if(market)return market;
 if(!facilityLevel(s,p,'cantina'))return '행성 라운지 시설이 필요합니다.';
 if(!loungePool(s).length&&!(s.race!==4&&loungePool(s,true).length))return '새로 초대할 수 있는 인재가 없습니다.';
 if(s.credits<resourceCost(s,LOUNGE_REFRESH_COST))return '방문 인재 교체 비용이 부족합니다.';
 return null;
}
function refreshOfficers(s:State,p:number,now:number){const {planets}=galaxyOf(s);
 const reason=loungeRefreshBlockReason(s,p,now);if(reason)throw Error(reason);
 const current=new Set(officerOffers(s,p,now).map(o=>o.id)),pool=loungePool(s);
 const shuffle=(list:typeof pool)=>{for(let i=list.length-1;i>0;i--){const j=Math.floor(rng(s)*(i+1));[list[i],list[j]]=[list[j],list[i]];}return list;};
 const newcomers=shuffle(pool.filter(o=>!current.has(o.id))),returning=shuffle(pool.filter(o=>current.has(o.id)));
 const paid=spend(s,{credits:LOUNGE_REFRESH_COST});
 const ids=[...newcomers,...returning].slice(0,4).map(o=>o.id);const foreign=loungePool(s,true);if(s.race!==4&&foreign.length&&rng(s)<FOREIGN_VISITOR_CHANCE){if(ids.length>=4)ids.pop();ids.push(foreign[Math.floor(rng(s)*foreign.length)].id);}
 s.loungeVisits??={};s.loungeVisits[p]={ids,expiresAt:now+LOUNGE_PERIOD};
 note(s,`${planets[p].name} 라운지 방문 인재 교체 · ${paid.credits} Cr. 새 명단은 1시간 동안 유지됩니다.`,'fleet');
}
export function explorationChance(s:State,p:number){const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 const crew=crewFor(s,s.activeFleet),exploration=s.admiral.exploration+crew.reduce((n,o)=>n+o.exploration*.3,0),knowledge=s.admiral.knowledge+crew.reduce((n,o)=>n+o.knowledge*.3,0),distance=starDistance(planets[s.admiral.home].system,planets[p].system),kind=p%ruins.length;
 return {chance:clamp(.48+exploration*.003+knowledge*.002-distance*.004-ruins[kind].difficulty*.035,.12,.95),distance,exploration,knowledge,kind};
}
export function winChance(ours:number,theirs:number){return clamp(1/(1+Math.pow(Math.max(1,theirs)/Math.max(1,ours),1.35)),.05,.95);}
export function battleChance(s:State,kind:'hostile'|'invasion',ours:number,theirs:number){return Math.min(.99,winChance(ours,theirs)+(s.race===14&&kind==='invasion'?.15:0));}
export function plunderRealm(s:State,owner:number){
 if(owner<1)return {credits:0,alloy:0};
 materializeRealm(s,owner-1);const victim=s.realmStates[realmId(s,owner)],factor=s.race===14?1.3:1;
 const loot={credits:Math.min(victim.credits,Math.floor(Math.min(3000,victim.credits*.1)*factor)),alloy:Math.min(victim.alloy,Math.floor(Math.min(200,victim.alloy*.1)*factor))};
 for(const key of ['credits','alloy'] as const){victim[key]-=loot[key];s[key]=Math.min(100_000_000,s[key]+loot[key]);}
 s.diplomacy[owner-1].budget=Math.max(0,s.diplomacy[owner-1].budget-loot.credits);return loot;
}
export function combatEstimate(s:State,kind:'hostile'|'invasion',mode='precise'){
 const h=shipStats(s),hostile=s.hostiles.find(h=>h.planet===s.planet),def=hostile?threats[hostile.kind]:null;
 const bomber=activeFleet(s).ships.reduce((n,x)=>n+(hulls[x.hull].category==='bomber'?hulls[x.hull].power:0),0)/Math.max(1,activeFleet(s).ships.reduce((n,x)=>n+hulls[x.hull].power,0));
 const ours=(h.power+(kind==='invasion'?raceStat(s,'combat')*2:0))*(1+h.armor/200)*(kind==='invasion'?1+bomber*.35:1)*(.4+.6*s.hp/h.hp)*(mode==='overload'?1.18:mode==='guard'?.96:1.06)*(kind==='hostile'&&def&&s.weapon===def.weakness?1.2:1);
 const theirs=kind==='hostile'&&def&&hostile?def.power*(.6+.4*hostile.hp/def.hp):Math.max(20,defense(s,s.planet)*.65);
 // Planet defense already includes the defender's national investment modifier.
 const attack=kind==='invasion'?nationalWeakness(s,s.activeRealm,realmId(s,s.worlds[s.planet].owner)):1,our=Math.round(ours*attack),their=Math.round(theirs);return {ours:our,theirs:their,chance:battleChance(s,kind,our,their)};
}
export function dispatchPlan(s:State,f:FleetRecord,to:number){return travelPlan(s,to,f);}
export function availableWeapon(s:State,id:number){return id===3?{...racialWeaponCost,...racialWeapons[s.race]}:superweapons[id];}
// Timed completion and immediate results use the same saved outcome and settlement.
export function resolveCombat(s:State){const c=s.combat;if(!c)return;const h=shipStats(s),lines:string[]=[];if(c.won){s.hp=Math.max(Math.floor(h.hp*.1),Math.floor(s.hp*(1-(c.mode==='guard'?.14:.3)*(1-h.armor/100))));if(c.kind==='hostile'){const enemy=s.hostiles.find(x=>x.planet===c.planet);if(enemy){const d=threats[enemy.kind];const reward=Math.round(d.reward*(s.race===14?1.3:1));s.credits+=reward;s.alloy+=d.alloy;s.stats.defeated++;s.xp+=150;s.hostiles=s.hostiles.filter(x=>x!==enemy);lines.push(`현상금 ${reward} Cr · 합금 ${d.alloy}`);}}else{const w=s.worlds[c.planet],loot=plunderRealm(s,w.owner);captureOfficer(s,w.owner);recordExpansion(s);lines.push(`전리품 ${loot.credits} Cr · 합금 ${loot.alloy}${s.race===14?' · 해적 약탈 +30%':''}`);w.owner=0;w.native=null;w.surveyed=true;if(s.race!==14){w.development=Math.max(1,w.development-1);for(const b of buildings)w.buildings[b.key]=Math.max(0,w.buildings[b.key]-1);}w.stability=s.race===14?75:50;w.investment=3;w.garrison=80;w.troops={infantry:0,elite:0,armor:0,air:0};lines.push(`행성 점령 완료. 안정도 ${w.stability}%에서 회복을 시작합니다.`);}note(s,`${c.enemy} 교전 승리.`,'success');}else{s.hp=Math.max(12,Math.floor(h.hp*(c.mode==='guard'?.3:.18)));s.planet=s.capital;s.fuel=Math.max(10,s.fuel);s.credits=Math.floor(s.credits*.9);s.cargoCost=s.cargoCost.map((cost,i)=>s.cargo[i]?cost*Math.floor(s.cargo[i]*.5)/s.cargo[i]:0);s.cargo.forEach((n,i)=>consumeLots(s,i,n-Math.floor(n*.5)));s.cargo=s.cargo.map(n=>Math.floor(n*.5));lines.push('수도로 긴급 귀환. 크레딧 10%와 화물 절반 손실.');note(s,`${c.enemy} 교전 패배. 함대를 수습해 수도로 귀환했습니다.`,'danger');}lines.unshift(`아군 ${c.ourPower} / 적군 ${c.enemyPower} · 승리 확률 ${Math.round(c.chance*100)}%`);s.battle={id:c.id,enemy:c.enemy,lines,victory:c.won,day:s.day};s.combat=null;syncActive(s);}
export function expansionTick(s:State){const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 for(const order of [...s.shipyard])if(s.day>=order.doneDay){const f=s.fleets.find(f=>f.id===order.fleet);if(!f){s.shipyard=s.shipyard.filter(x=>x!==order);continue;}if(!facilityLevel(s,order.planet,'port'))continue;const before=fleetStats(s,f).hp;f.ships.push({modules:{},ready:{},id:s.nextShip++,hull:order.hull});f.hp+=fleetStats(s,f).hp-before;f.fuel=Math.min(f.fuel,fleetStats(s,f).fuel);if(f.id===s.activeFleet){s.hp=f.hp;s.fuel=f.fuel;}s.shipyard=s.shipyard.filter(x=>x!==order);note(s,`${f.name}: ${vesselName(hulls[order.hull],s.race)} 건조 완료. ${f.ships.length}/10척.`,'fleet');}
 for(const f of s.fleets){const d=f.dispatch;if(!d||s.day<d.doneDay)continue;if(d.mode==='relocate'){f.planet=d.to;f.dispatch=null;note(s,`${f.name}: ${planets[d.to].name} 궤도에 도착했습니다.`,'fleet');continue;}if(d.mode==='credits'&&marketBlockReason(s,d.to)){f.dispatch=null;note(s,`${f.name}: 교역 파견이 취소되었습니다. 목적지의 접촉 규약 또는 전쟁 상태로 거래할 수 없습니다.`,'diplomacy');continue;}const threat=s.hostiles.find(h=>h.planet===d.to);const danger=threat?threats[threat.kind].power:Math.max(6,starDistance(planets[f.planet].system,planets[d.to].system)*.3);const success=rng(s)<clamp(winChance(d.power,danger)+.15,.25,.98);const factor=success?1:.35;
  const reward=Math.round((d.mode==='credits'?(600+d.capacity*6+d.days*25):d.mode==='alloy'?(35+d.power*.18+d.days*4):(60+d.days*7+d.power*.12))*factor);const key=d.mode as 'credits'|'alloy'|'science';s[key]+=reward;f.hp=Math.max(Math.floor(fleetStats(s,f).hp*.15),Math.floor(f.hp*(success?.92:.55)));f.dispatch=null;note(s,`${f.name} 파견 귀환: ${planets[d.to].name} · ${success?'작전 성공':'위협으로 조기 철수'} · ${key==='credits'?'크레딧':key==='alloy'?'합금':'연구'} +${reward}.`,'fleet');
 }
 if(s.forgeJob&&s.day>=s.forgeJob.doneDay&&facilityLevel(s,s.forgeJob.planet,'forge')){s.alloy+=s.forgeJob.alloy;note(s,`주조소 제련 완료. 합금 +${s.forgeJob.alloy}.`,'colony');s.forgeJob=null;}
 if(s.officeJob&&s.day>=s.officeJob.doneDay&&facilityLevel(s,s.officeJob.planet,'office')){s.credits+=s.officeJob.credits;s.influence+=8;note(s,`행정 업무 완료. ${s.officeJob.credits} Cr · 영향력 +8.`,'success');s.officeJob=null;}
 if(s.expedition&&s.day>=s.expedition.doneDay&&facilityLevel(s,s.expedition.planet,'archive')){const e=s.expedition,def=ruins[e.kind],success=rng(s)<e.chance;s.explorationAttempts[e.planet]=(s.explorationAttempts[e.planet]||0)+1;if(success){s.discoveries.push({planet:e.planet,kind:e.kind,day:s.day});s.science+=def.science;s.credits+=def.credits;s.admiral.exploration=Math.min(100,s.admiral.exploration+2);s.admiral.knowledge=Math.min(100,s.admiral.knowledge+2);note(s,`${planets[e.planet].name}: ${def.name} 발견! 연구 +${def.science} · ${def.credits} Cr.`,'research');}else note(s,`${planets[e.planet].name} 유적 탐사 실패. 신호를 잃어 귀환했습니다. 인재를 배치해 다시 도전할 수 있습니다.`,'danger');s.expedition=null;}
 if(s.combat&&s.day>=s.combat.doneDay)resolveCombat(s);
}

export function expansionAction(s:State,a:Action,now:number):boolean{const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 const p=a.target??s.planet;
 if(a.type==='finishCombat'){
  const c=s.combat;
  if(!c){if(a.target!==undefined&&s.battle?.id===a.target)return true;throw Error('진행 중인 교전이 없습니다. 전투 결과를 확인하세요.');}
  if(a.target!==c.id||c.fleet!==s.activeFleet)throw Error('교전 정보가 변경되었습니다. 현재 전투를 다시 확인하세요.');
  resolveCombat(s);return true;
 }
 if(a.type==='createFleet'){
  needLocal(s);requireFacility(s,s.planet,'port');if(s.fleets.length>=MAX_FLEETS)throw Error('세력당 함대는 최대 10개입니다.');spend(s,{credits:1500,alloy:30});const id=s.nextFleet++,starter=0,unit={modules:{},ready:{},id:s.nextShip++,hull:starter};s.fleets.push({id,name:(a.name||`제${id} 원정함대`).trim().slice(0,24),ships:[unit],flagship:unit.id,planet:s.planet,hp:Math.round(hulls[starter].hp*(s.race===4?1.15:1)),fuel:hulls[starter].fuel,cargo:goods.map(()=>0),weapon:0,dispatch:null});note(s,`새 함대 편성. ${vesselName(hulls[starter],s.race)} 1척이 취역했습니다.`,'fleet');
 }else if(a.type==='switchFleet'){
  needLocal(s);const f=s.fleets.find(x=>x.id===p);if(!f||f.dispatch)throw Error('운용 가능한 함대를 선택하세요.');syncActive(s);loadActive(s,f);note(s,`${f.name}의 지휘권을 인수했습니다.`,'fleet');
 }else if(a.type==='renameFleet'){
  const f=s.fleets.find(x=>x.id===p);if(!f||!a.name?.trim())throw Error('함대 이름을 입력하세요.');f.name=a.name.trim().slice(0,24);note(s,`함대 명칭 변경: ${f.name}.`);
 }else if(a.type==='buyShip'||a.type==='escort'||a.type==='buildShip'){
  safeMarket(s);requireFacility(s,s.planet,'port');const index=a.type==='escort'?1:p,h=hulls[index],f=activeFleet(s);if(!h)throw Error('함선 설계를 선택하세요.');if(!fleetAllowed(s,index))throw Error('이 종족이 생산할 수 없는 함선입니다.');if(s.expedition?.fleet===f.id)throw Error('탐사 중인 함대는 건조를 의뢰할 수 없습니다.');if(f.ships.length+s.shipyard.filter(o=>o.fleet===f.id).length>=MAX_SHIPS)throw Error('건조 중인 함선을 포함해 함대당 최대 10척입니다.');if(h.sandboxOnly&&!s.sandbox)throw Error('이 함선은 개발자 전용입니다.');if(s.tech.nav<h.nav||s.tech.arms<h.arms||s.rank<h.rank)throw Error('함선의 추진·병기·국가 단계 조건을 충족하세요.');const discount=s.scrapTokens>0?.7:1;spend(s,{credits:Math.ceil((h.cost||750)*(1+bonus(s,'ship'))*discount),alloy:(h.alloy||15)*discount});if(s.scrapTokens>0)s.scrapTokens--;const days=constructionDays(s,index);s.shipyard.push({fleet:f.id,hull:index,planet:s.planet,doneDay:s.day+days});note(s,`${vesselName(h,s.race)} 건조 착수. ${days}일 후 ${f.name}에 합류합니다.`,'fleet');
 }else if(a.type==='switchShip'||a.type==='flagship'){
  needLocal(s);const f=activeFleet(s),unit=a.type==='flagship'?f.ships.find(x=>x.id===p):f.ships.find(x=>x.hull===p);if(!unit)throw Error('이 함대에 소속된 함선을 선택하세요.');f.flagship=unit.id;f.ships=[unit,...f.ships.filter(x=>x!==unit)];s.ship=unit.hull;note(s,`${vesselName(hulls[unit.hull],s.race)}을 기함으로 지정했습니다.`,'fleet');
 }else if(a.type==='dispatch'){
  syncActive(s);const f=s.fleets.find(f=>f.id===Number(a.key)),mode=a.mode;if(!f||f.id===s.activeFleet||f.dispatch)throw Error('직접 운용 중이지 않은 대기 함대를 선택하세요.');if(!planets[p]||p===f.planet)throw Error('다른 행성을 파견지로 선택하세요.');if(s.expedition?.fleet===f.id||s.shipyard.some(o=>o.fleet===f.id))throw Error('탐사·건조 중인 함대는 파견할 수 없습니다.');if(!['credits','alloy','science'].includes(mode||''))throw Error('파견 임무를 선택하세요.');if(mode==='credits'){const block=marketBlockReason(s,p);if(block)throw Error(block);}const route=dispatchPlan(s,f,p),stats=fleetStats(s,f);if(!route||f.fuel<resourceCost(s,route.days*2))throw Error('왕복 항로의 연료가 부족합니다. 함대를 선택해 보급하세요.');if(f.hp<stats.hp*.3)throw Error('파견 전 함대를 수리하세요.');spend(s,{credits:300});f.fuel-=resourceCost(s,route.days*2);const days=route.days*2+6;f.lastDispatch={to:p,mode:mode!};f.dispatch={to:p,mode:mode!,departDay:s.day,doneDay:s.day+days,days,power:Math.round(stats.power*f.hp/stats.hp),capacity:stats.capacity};note(s,`${f.name}: ${planets[p].name} 파견. ${days}일 후 자동 귀환.`,'fleet');
 }else if(a.type==='warp'){
  safeMarket(s);if(s.expedition?.fleet===s.activeFleet||s.shipyard.some(o=>o.fleet===s.activeFleet))throw Error('탐사·건조 완료 후 워프할 수 있습니다.');if(!gateLocations(s).includes(s.planet)||!gateLocations(s).includes(p)||p===s.planet)throw Error('워프게이트가 있는 다른 행성을 선택하세요.');const gateReason=gateBlock(s,p)||gateBlock(s,s.planet);if(gateReason)throw Error(gateReason);if(s.fuel<resourceCost(s,8))throw Error('워프 연료 8이 필요합니다.');spend(s,{credits:450});s.fuel-=resourceCost(s,7);s.journey={from:s.planet,to:p,path:[planets[s.planet].system,planets[p].system],distance:starDistance(planets[s.planet].system,planets[p].system),days:1,departDay:s.day,processed:0,warp:true} as State['journey'];s.paused=false;s.lastAt=now;note(s,`${planets[p].name} 워프게이트 가동. 10초 후 도착 · 450 Cr · 연료 8.`,'travel');
 }else if(a.type==='refreshOfficers'){
  refreshOfficers(s,p,now);
 }else if(a.type==='hireOfficer'){
  safeMarket(s);requireFacility(s,s.planet,'cantina');if(!recruitAllowed(s,p))throw Error('이 종족은 계약 영입이 불가능합니다. 포획 후 정신조종이 필요합니다.');const o=officerOffers(s,s.planet,now).find(o=>o.id===p);if(!o)throw Error('현재 방문 중인 인재가 아닙니다. 명단을 갱신하세요.');spend(s,{credits:o.cost,influence:5});s.officers.push({id:o.id,assignment:'reserve',target:0});note(s,`${o.name} ${o.role==='navigator'?'항해사':'참모'} 고용.`,'fleet');
 }else if(a.type==='assignOfficer'){
  const owned=s.officers.find(o=>o.id===p),o=officers[p],target=Number(a.key);if(!owned||!o)throw Error('고용한 인재를 선택하세요.');if(!officerUsable(s,owned))throw Error('격리된 개체는 정신조종 성공 후 배치할 수 있습니다.');if(owned.assignment==='fleet'){const old=s.fleets.find(f=>f.id===owned.target);if(old&&(old.dispatch||s.expedition?.fleet===old.id||s.combat?.fleet===old.id||(s.journey&&old.id===s.activeFleet)))throw Error('임무 중인 항해사는 전출할 수 없습니다.');}if(a.mode==='reserve'){owned.assignment='reserve';owned.target=0;}
  else if(a.mode==='fleet'&&o.role==='navigator'){const f=s.fleets.find(f=>f.id===target);if(!f||f.dispatch||(s.combat?.fleet===f.id)||(s.expedition?.fleet===f.id)||(s.journey&&f.id===s.activeFleet))throw Error('대기 중인 함대에만 배치할 수 있습니다.');if(owned.assignment==='fleet'){const old=s.fleets.find(f=>f.id===owned.target);if(old?.dispatch||s.expedition?.fleet===old?.id||(s.journey&&old?.id===s.activeFleet))throw Error('임무 중인 항해사는 전출할 수 없습니다.');}if(s.officers.filter(x=>x.id!==p&&x.assignment==='fleet'&&x.target===target).length>=2)throw Error('함대당 항해사는 2명까지 배치할 수 있습니다.');owned.assignment='fleet';owned.target=target;}
  else if(a.mode==='planet'&&o.role==='advisor'){if(!planets[target]||s.worlds[target].owner!==0)throw Error('지배 행성을 선택하세요.');requireFacility(s,target,'government');if(s.officers.some(x=>x.id!==p&&x.assignment==='planet'&&x.target===target))throw Error('행성 참모는 1명까지 배치할 수 있습니다.');owned.assignment='planet';owned.target=target;}
  else throw Error('항해사는 함대에, 참모는 정부청사에 배치하세요.');note(s,`${o.name} 배치 변경.`,'fleet');
 }else if(a.type==='forge'){
  if(!planets[p]||s.worlds[p].owner!==0)throw Error('지배 행성의 주조소를 선택하세요.');requireFacility(s,p,'forge');if(s.forgeJob)throw Error('제련 작업이 진행 중입니다.');spend(s,{credits:240});s.forgeJob={planet:p,doneDay:s.day+3,alloy:Math.round((40+s.worlds[p].buildings.forge*20+s.tech.industry*10)*worldModifiers(s,p).city)};note(s,'궤도 광석 제련 시작. 3일 후 건조용 합금을 수령합니다.','colony');
 }else if(a.type==='reinforce'){
  if(!planets[p]||s.worlds[p].owner!==0)throw Error('지배 행성의 방어망을 선택하세요.');requireFacility(s,p,'shield');if(s.worlds[p].garrison>=800)throw Error('주둔군은 최대 800입니다.');spend(s,{credits:450,alloy:50});s.worlds[p].garrison=Math.min(800,s.worlds[p].garrison+100);note(s,`${planets[p].name} 주둔군 증원. 자동 침공 방어에 반영됩니다.`,'war');
 }else if(a.type==='civic'){
  if(!planets[p]||s.worlds[p].owner!==0)throw Error('지배 행성의 정부청사를 선택하세요.');requireFacility(s,p,'government');if(s.civicLevel>=5)throw Error('행정 제도가 최종 단계입니다.');spend(s,{credits:1000*(s.civicLevel+1),influence:30*(s.civicLevel+1)});s.civicLevel++;note(s,`행정 제도 ${s.civicLevel}단계. 영향력 생산 +${s.civicLevel*5}%.`,'empire');
 }else if(a.type==='work'){
  safeMarket(s);requireFacility(s,s.planet,'office');if(s.officeJob||s.day-s.lastWorkDay<10)throw Error('행정 업무는 시작일 기준 10일마다 수행할 수 있습니다.');s.officeJob={planet:s.planet,doneDay:s.day+2,credits:Math.round((350+facilityLevel(s,s.planet,'office')*100)*worldModifiers(s,s.planet).city)};s.lastWorkDay=s.day;note(s,'행정 업무를 맡았습니다. 2일 후 보수와 영향력을 수령합니다.');
 }else if(a.type==='explore'){
  safeMarket(s);requireFacility(s,s.planet,'archive');if(!s.worlds[s.planet].surveyed)throw Error('성계를 먼저 탐사하세요.');if(s.expedition)throw Error('이미 진행 중인 유적 탐사가 있습니다.');if(s.discoveries.some(x=>x.planet===s.planet))throw Error('이 행성의 유적을 이미 발견했습니다.');if(s.shipyard.some(o=>o.fleet===s.activeFleet))throw Error('함선 건조를 마친 후 탐사를 시작하세요.');if(s.fuel<resourceCost(s,5))throw Error('탐사 연료가 부족합니다.');spend(s,{credits:150});s.fuel-=resourceCost(s,5);const e=explorationChance(s,s.planet),days=5+ruins[e.kind].difficulty;s.expedition={fleet:s.activeFleet,planet:s.planet,startDay:s.day,doneDay:s.day+days,chance:e.chance,kind:e.kind};note(s,`${planets[s.planet].name} 유적 탐사 시작. ${days}일 · 성공 확률 ${Math.round(e.chance*100)}%.`,'research');
 }else if(a.type==='attack'||a.type==='invade'){
  needLocal(s);if(s.expedition?.fleet===s.activeFleet||s.shipyard.some(o=>o.fleet===s.activeFleet))throw Error('탐사·건조 중에는 전투를 시작할 수 없습니다.');const kind=a.type==='attack'?'hostile':'invasion',enemy=s.hostiles.find(x=>x.planet===s.planet),w=s.worlds[s.planet],mode=a.mode||'precise';if(!['precise','guard','overload'].includes(mode))throw Error('전투 전술을 선택하세요.');if(kind==='hostile'&&!enemy)throw Error('이 궤도에는 적이 없습니다.');if(kind==='invasion'){requireExpansion(s);if(p!==s.planet||w.owner<=0||s.diplomacy[w.owner-1].treaty!=='war')throw Error('현지 적 세력에 선전포고 후 강습할 수 있습니다.');if(enemy)throw Error('해적과 괴생명체를 먼저 제거하세요.');spend(s,{alloy:15});recordAttack(s,w.owner);}if(mode==='overload')spend(s,{alloy:8});const estimate=combatEstimate(s,kind,mode);s.combat={id:s.nextEvent++,fleet:s.activeFleet,planet:s.planet,kind,enemy:enemy?threats[enemy.kind].name:planets[s.planet].name+' 방어군',enemyKind:enemy?.kind??1,ourPower:estimate.ours,enemyPower:estimate.theirs,chance:estimate.chance,roll:rng(s),won:false,startDay:s.day,doneDay:s.day+2,hull:s.ship,ships:activeFleet(s).ships.length,mode};s.combat.won=s.combat.roll!<s.combat.chance;s.battle=null;s.paused=false;s.lastAt=now;note(s,`${s.combat.enemy} 실시간 교전 개시. 약 20초 후 결과 확정.`,'war');
 }else if(a.type==='fireSuper'&&Number(a.key)===3){
  const owned=s.superweapons[3],weapon=racialWeapons[s.race],w=s.worlds[p];if(!owned?.owned||s.day<owned.readyDay)throw Error('종족 슈퍼무기의 충전이 완료되지 않았습니다.');if(!w||w.owner===0)throw Error('적 행성을 선택하세요.');const enemy=s.hostiles.find(h=>h.planet===p);if(w.owner<1&&!enemy)throw Error('공격할 적 전력이 없습니다.');if(s.combat?.planet===p)throw Error('현지 함대의 교전이 끝난 후 발사하세요.');if(enemy){const d=threats[enemy.kind];s.credits+=Math.round(d.reward*(weapon.effect==='hunter'?1.5:1));s.alloy+=d.alloy;s.stats.defeated++;s.xp+=150;s.hostiles=s.hostiles.filter(x=>x!==enemy);}if(w.owner>0){s.diplomacy[w.owner-1].treaty='war';w.garrison=weapon.effect==='hunter'?Math.floor(w.garrison*.5):0;w.buildings.shield=0;w.stability=Math.max(15,w.stability-45);if(['nuclear','kinetic','plasma'].includes(weapon.effect))w.development=Math.max(1,w.development-2);if(weapon.effect==='bio'){s.alloy+=250;w.stability=15;}if(weapon.effect==='resonance')s.science+=300;}
  if(weapon.effect==='radiance')s.phenomena=s.phenomena.filter(e=>!(e.planet===p&&anomalies[e.kind].grade<3));s.diplomacy.forEach((d,i)=>{if(s.factions[i].race!==14)d.relation=Math.max(-100,d.relation-15);});owned.readyDay=s.day+racialWeaponCost.charge;note(s,`${weapon.name} 가동: ${planets[p].name}. 잔존 지배권은 함대 강습으로 확보할 수 있습니다.`,'weapon');
 }else return false;
 return true;
}
