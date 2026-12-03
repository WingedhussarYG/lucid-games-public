import {galaxyOf} from './galaxy-data';
import {applyPublicRenames} from './public-renames';
import {ensureMarket,marketAt,localGoods,consumeLots,equipmentStats,worldModifiers} from './frontier';
import {fleetAllowed,resourceCost} from './polity';
import {recruitAllowed,peacefulFaction} from './contact';
import {hulls,buildings,goods} from './cosmos';
import {shipBuildDays,vesselName} from './ships';
import {megaBonus,megastructures,megaAction,megaOwner,megaOperational,ensureMegastructures} from './megastructures';
import {officers} from './expansion';
import {activeFleet,fleetStats,syncActive,expansionTick} from './operations';
import {price,spend,note,shipStats,needLocal,safeMarket,bonus,type State,type Action,type FleetRecord} from './engine';
export const RESOURCE_MAX=100_000_000;
export const MAX_LEVEL=50;
export const accountLevel=(s:State)=>Math.min(MAX_LEVEL,1+Math.floor(Math.sqrt((s.xp||0)/250)));
export function ensureCommand(s:State){
 applyPublicRenames(s);
 s.sandbox??=false;s.xp??=Math.max(0,s.stats.surveyed*50+s.stats.defeated*150+s.stats.resolved*100);s.cargoCost??=goods.map(()=>0);s.megastructures??=[];s.nextMega??=1;s.stats.realizedProfit??=0;
 for(const f of s.fleets||[]){f.costs??=f.id===s.activeFleet?[...s.cargoCost]:goods.map(()=>0);if(!f.lastDispatch&&f.dispatch&&['credits','alloy','science'].includes(f.dispatch.mode))f.lastDispatch={to:f.dispatch.to,mode:f.dispatch.mode};}
 ensureMegastructures(s);
 return s;
}
export function refreshSandbox(s:State){
 if(!s.sandbox)return s;
 s.credits=RESOURCE_MAX;s.alloy=RESOURCE_MAX;s.science=RESOURCE_MAX;s.influence=RESOURCE_MAX;s.xp=(MAX_LEVEL-1)**2*250;s.rank=4;s.civicLevel=5;s.admiral.exploration=100;s.admiral.knowledge=100;
 for(const k of Object.keys(s.tech) as (keyof State['tech'])[])s.tech[k]=4;
 for(const w of s.worlds){w.surveyed=true;if(w.owner===0){w.development=8;w.stability=100;for(const b of buildings)w.buildings[b.key]=3;}}
 s.superweapons=s.superweapons.map(()=>({owned:true,readyDay:s.day}));
 return s;
}
export function idleFleet(s:State,f:FleetRecord){return !f.dispatch&&!(s.journey&&f.id===s.activeFleet)&&s.combat?.fleet!==f.id&&s.expedition?.fleet!==f.id&&!s.shipyard.some(o=>o.fleet===f.id);}
export function serviceQuote(s:State,all=false){const fleets=s.fleets.filter(f=>f.planet===s.planet&&idleFleet(s,f)&&(all||f.id===s.activeFleet));return {fleets,cost:fleets.reduce((n,f)=>{const h=fleetStats(s,f);return n+Math.ceil(Math.max(0,h.hp-f.hp)*2*(1+bonus(s,'repair')))+Math.max(0,h.fuel-f.fuel)*3;},0)};}
export function constructionDays(s:State,hull:number){const {planets}=galaxyOf(s);const factor=hulls[hull].category==='fortress'?2:1;return Math.max(1,Math.ceil(shipBuildDays(hulls[hull],s.worlds[s.planet].buildings.port||1,s.tech.industry,megaBonus(s,'build',planets[s.planet].system))/factor/worldModifiers(s,s.planet).city))*factor;}
export function maxTrade(s:State,item:number,side:string){const m=marketAt(s,s.planet,s.lastPresence);return side==='sell'?Math.min(s.cargo[item]||0,m.demand[item]||0):Math.max(0,Math.min(m.stock[item]||0,10_000_000,fleetStats(s).capacity-s.cargo.reduce((n,v)=>n+v,0),Math.floor(s.credits/resourceCost(s,price(s,s.planet,item).ask))));}
export function tradeGoods(s:State,item:number,n:number,side:string){
 safeMarket(s);if(s.race===4)throw Error('카빌라는 교역 대신 자원 추출 군체를 운용합니다.');const market=ensureMarket(s,s.planet,s.lastPresence);if(side==='buy'&&!localGoods(s,s.planet).includes(item))throw Error('이 행성에서 생산하지 않는 교역품입니다.');if(!goods[item]||!Number.isInteger(n)||n<1||n>maxTrade(s,item,side)||!['buy','sell'].includes(side))throw Error('거래 가능한 수량을 확인하세요.');
 const unit=price(s,s.planet,item);
 if(side==='buy'){const paid=spend(s,{credits:unit.ask*n}).credits!;s.cargo[item]+=n;s.cargoCost[item]+=paid;s.stats.profit-=paid;market.stock[item]-=n;const lots=s.cargoLots[item]??=[],lot=lots.find(l=>l.planet===s.planet);if(lot){lot.qty+=n;lot.cost+=paid;}else lots.push({planet:s.planet,qty:n,cost:paid});s.cargoLots[item]=lots;}
 else {const basis=s.cargo[item]?s.cargoCost[item]*n/s.cargo[item]:0;consumeLots(s,item,n);market.demand[item]-=n;s.cargo[item]-=n;s.cargoCost[item]=Math.max(0,s.cargoCost[item]-basis);s.credits=Math.min(RESOURCE_MAX,s.credits+unit.bid*n);s.stats.profit+=unit.bid*n;s.stats.realizedProfit+=unit.bid*n-basis;s.xp+=Math.max(1,Math.floor(n/2));}
 const owner=s.worlds[s.planet].owner;if(owner>0)s.diplomacy[owner-1].relation=Math.min(100,s.diplomacy[owner-1].relation+Math.min(3,n*unit.ask/4000));
 note(s,`${goods[item].name} ${n.toLocaleString()}단위 ${side==='buy'?'매입':'판매'} · ${((side==='buy'?unit.ask:unit.bid)*n).toLocaleString()} Cr`,'trade');
}
function settleBulkCargo(s:State){
 const items:{item:number;qty:number;total:number}[]=[];
 for(let item=0;item<goods.length;item++){
  const qty=maxTrade(s,item,'sell');if(!qty)continue;
  const total=price(s,s.planet,item).bid*qty;
  tradeGoods(s,item,qty,'sell');items.push({item,qty,total});
 }
 return {items,quantity:items.reduce((n,x)=>n+x.qty,0),total:items.reduce((n,x)=>n+x.total,0),remaining:s.cargo.reduce((n,x)=>n+x,0)};
}
// Preview the same ordered settlements, including relation-dependent tariffs, without changing the save.
export function bulkCargoQuote(s:State){return settleBulkCargo(structuredClone(s));}
export function commandTick(s:State){const {systems,planets}=galaxyOf(s);
 for(const m of s.megastructures){if(megaOwner(s,m)!==s.activeRealm||m.condition==='destroyed'||m.doneDay===null||s.day<m.doneDay)continue;m.stage++;m.doneDay=null;m.revision=(m.revision??1)+1;const def=megastructures.find(x=>x.key===m.kind)!;note(s,`${systems[m.system].name} · ${def.name} ${m.stage===3?'완공':m.stage+'단계 완료'}`,'colony');if(m.stage===3&&m.kind==='bioband')for(const p of planets.filter(p=>p.system===m.system)){const w=s.worlds[p.id];w.development=8;w.stability=100;w.terraformed=true;}if(m.stage===3&&m.kind==='farsight')s.worlds.forEach(w=>w.surveyed=true);}
 if(s.megastructures.some(m=>m.kind==='forum'&&megaOperational(s,m)))s.diplomacy.forEach((d,i)=>{if(peacefulFaction(s,i)&&d.treaty!=='war')d.relation=Math.min(100,d.relation+1);});
}
export function commandAction(s:State,a:Action,now:number){const {planets}=galaxyOf(s);
 if(megaAction(s,a,now))return true;
 if(a.type.startsWith('dev')){
  if(!s.sandbox)throw Error('개발자 샌드박스에서만 사용할 수 있습니다.');
  if(a.type==='devTeleport'){
   const p=a.target!;if(!planets[p])throw Error('행성을 선택하세요.');if(s.shipyard.some(o=>o.fleet===s.activeFleet))throw Error('건조를 완료한 뒤 이동하세요.');if(s.combat||s.expedition?.fleet===s.activeFleet)throw Error('교전·탐사를 완료한 뒤 이동하세요.');s.journey=null;s.planet=p;note(s,`${planets[p].name}으로 개발자 도약.`,'travel');
  }else if(a.type==='devRestore'){for(const f of s.fleets){f.hp=fleetStats(s,f).hp;f.fuel=fleetStats(s,f).fuel;}s.hp=activeFleet(s).hp;s.fuel=activeFleet(s).fuel;note(s,'모든 함대의 선체와 연료를 복구했습니다.');
  }else if(a.type==='devFinish'){
   if(s.research){s.tech[s.research.key]=s.research.level;s.research=null;}for(const o of s.shipyard)o.doneDay=s.day;if(s.forgeJob)s.forgeJob.doneDay=s.day;if(s.officeJob)s.officeJob.doneDay=s.day;if(s.expedition)s.expedition.doneDay=s.day;if(s.combat)s.combat.doneDay=s.day;for(const f of s.fleets)if(f.dispatch)f.dispatch.doneDay=s.day;for(const m of s.megastructures)if(m.doneDay!==null)m.doneDay=s.day;expansionTick(s);commandTick(s);note(s,'진행 중인 작업의 현재 단계를 즉시 완료했습니다.');
  }else if(a.type==='devGrantShip'){
   needLocal(s);const h=hulls[a.target!],f=activeFleet(s);if(!h)throw Error('설계를 선택하세요.');if(!fleetAllowed(s,a.target!))throw Error('이 종족이 생산할 수 없는 함선입니다.');if(f.ships.length+s.shipyard.filter(o=>o.fleet===f.id).length>=10)throw Error('함대는 건조 대기분을 포함해 10척까지입니다.');const before=fleetStats(s,f).hp;f.ships.push({modules:{},ready:{},id:s.nextShip++,hull:a.target!});const extra=fleetStats(s,f).hp-before;s.hp+=extra;s.fuel=Math.min(s.fuel,fleetStats(s,f).fuel);note(s,`${vesselName(h,s.race)} 즉시 취역.`,'fleet');
  }else if(a.type==='devClaim'){
   const p=a.target!;if(!planets[p])throw Error('행성을 선택하세요.');if(s.combat?.planet===p)throw Error('해당 행성의 교전을 완료하세요.');s.worlds[p].owner=0;s.worlds[p].investment=5;s.worlds[p].garrison=800;s.hostiles=s.hostiles.filter(h=>h.planet!==p);note(s,`${planets[p].name} 개발자 지배권 확보.`,'colony');
  }else if(a.type==='devCrew'){for(const o of officers.filter(o=>o.id!==s.admiral.portrait)){if(s.officers.some(x=>x.id===o.id))continue;if(recruitAllowed(s,o.id))s.officers.push({id:o.id,assignment:'reserve',target:0,bond:o.race===s.race?'collective':'contract'});else if(!s.captives.includes(o.id))s.captives.push(o.id);}note(s,'계약 가능한 인재를 영입하고 나머지 개체는 격리했습니다. 정신조종 후 배치할 수 있습니다.');
  }else throw Error('지원하지 않는 개발자 명령입니다.');
  syncActive(s);refreshSandbox(s);return true;
 }
 if(a.type==='serviceFleet'){safeMarket(s);syncActive(s);const q=serviceQuote(s,a.mode==='all');if(!q.cost)throw Error('정비가 필요한 정박 함대가 없습니다.');spend(s,{credits:q.cost});for(const f of q.fleets){f.hp=fleetStats(s,f).hp;f.fuel=fleetStats(s,f).fuel;}s.hp=activeFleet(s).hp;s.fuel=activeFleet(s).fuel;note(s,`정박 함대 ${q.fleets.length}개 수리·보급 완료 · ${q.cost.toLocaleString()} Cr`);return true;}
 if(a.type==='transferShip'||a.type==='sellShip'||a.type==='scrapShip'){
  if(a.type==='sellShip'||a.type==='scrapShip')safeMarket(s);needLocal(s);syncActive(s);const from=activeFleet(s),unit=from.ships.find(x=>x.id===a.target);if(!unit||from.ships.length<=1)throw Error('함대에는 최소 1척이 필요합니다.');if(!idleFleet(s,from))throw Error('임무·건조가 끝난 후 편성하세요.');const h=equipmentStats(unit),stats=fleetStats(s,from),remaining=fleetStats(s,{...from,ships:from.ships.filter(x=>x!==unit)}).capacity;if(from.cargo.reduce((n,v)=>n+v,0)>remaining)throw Error('화물칸이 줄어듭니다. 화물을 먼저 판매하세요.');
  const to=a.type==='transferShip'?s.fleets.find(f=>f.id===Number(a.key)):null;if(a.type==='transferShip'&&(!to||to.id===from.id||to.planet!==from.planet||!idleFleet(s,to)||to.ships.length>=10))throw Error('같은 행성의 대기 함대와 빈 편성 공간이 필요합니다.');
  const unitHp=h.hp*(s.race===4?1.15:1),health=Math.min(1,from.hp/stats.hp),movedHp=Math.round(unitHp*health);from.ships=from.ships.filter(x=>x!==unit);from.hp-=movedHp;if(from.flagship===unit.id)from.flagship=from.ships[0].id;if(to){to.ships.push(unit);to.hp+=movedHp;to.fuel=Math.min(to.fuel,fleetStats(s,to).fuel);}else{const sale=Math.floor((h.cost||750)*.35*health);s.credits=Math.min(RESOURCE_MAX,s.credits+Math.floor(sale*(a.type==='scrapShip'?.3:1)));for(const [key,level] of Object.entries(unit.modules))s.gear.push({key:key as import('./frontier-data').ModuleKey,level});if(a.type==='scrapShip')s.scrapTokens++;}from.fuel=Math.min(from.fuel,fleetStats(s,from).fuel);s.hp=from.hp;s.fuel=from.fuel;note(s,`${vesselName(h,s.race)} ${to?to.name+'로 전속':a.type==='scrapShip'?'해체 · 다음 함선 건조 30% 할인권 지급':'퇴역·매각'} 완료.`,'fleet');return true;
 }
 if(a.type==='sellCargo'){
  safeMarket(s);
  if(a.target!==undefined&&a.target!==s.planet||a.key!==undefined&&a.key!==String(s.activeFleet))throw Error('판매 대상 함대나 행성이 변경되었습니다. 다시 확인하세요.');
  const sale=settleBulkCargo(s);if(!sale.quantity)throw Error('현재 교역소에서 판매 가능한 화물이 없습니다.');
  note(s,`화물 일괄 판매 · ${sale.items.length}종 ${sale.quantity.toLocaleString()}단위 · ${sale.total.toLocaleString()} Cr · 남은 화물 ${sale.remaining.toLocaleString()}단위`,'trade');return true;
 }
 return false;
}
