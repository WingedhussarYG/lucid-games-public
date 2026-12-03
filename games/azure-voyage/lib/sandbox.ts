import {secretPortReason} from './mythic-ports.ts';
import {entryRestriction} from './nations.ts';
import {serviceCost} from './nations.ts';
import {admirals,ports} from './world.ts';
import {disasters} from './disasters.ts';
import {nationIds,buildPrice,constructionCredit} from './nations.ts';
import {expediteQuote} from './construction.ts';
import {shipRepairQuote} from './ship-service.ts';
import {crewCount} from './economy.ts';
import {openOverseasPort} from './national-routes.ts';
import {activeFleet,allShipIds,vessel,nextShipId,MAX_ACCOUNT_SHIPS,MAX_FLEET_SHIPS} from './fleets.ts';
import {shipComplement,hullById,hullDesignId} from './ships.ts';
import {revealPort} from './fog.ts';
import type {Action,Game} from './game.ts';
// The authenticated sandbox receives a starter budget once. Ordinary actions,
// accelerated work and consumables use the same costs as the player namespace.
export function refreshSandbox(s:Game){
 if(!s.sandbox)return;
 if(!s.sandboxResourcesGranted){
  s.gold=1000000000;s.bank=1000000000;
  for(const d of disasters)s.items[d.item]=99;
  s.tools=['chart','medicine','telescope'];s.research=3;
  s.sandboxResourcesGranted=true;
 }
 s.xp=100000000;s.royalMerit=Math.max(12000,s.royalMerit);
 for(let i=0;i<admirals.length;i++)s.admiralXp[i]=100000000;
 for(const n of nationIds)if(n!=='독립'&&!s.invasionHostilities.includes(n))s.reputations[n]=10000;
}
export function sandboxShipQuote(s:Game,id:string){
 const h=hullById(id);if(!h)return 0;const price=buildPrice(s,h.price),durationMs=h.buildSeconds*1000;
 return price+expediteQuote({id:'quote',hullId:id,port:s.port,startedAt:0,readyAt:durationMs,durationMs,pricePaid:price},0,'finish',s).cost;
}
export const sandboxRestoreQuote=(s:Game)=>allShipIds(s).reduce((n,id)=>n+shipRepairQuote(s,id)+serviceCost(s,Math.max(0,shipComplement(vessel(s,id))-crewCount(s,id))*20),0)+Math.ceil((100-s.morale)/25)*250;
export function sandboxAction(s:Game,a:Action){
 if(!s.sandbox)throw Error('개발자 모드에서만 사용할 수 있습니다.');
 const pay=(cost:number)=>{if(s.gold<cost)throw Error('두카트가 부족합니다.');s.gold-=cost;};
 if(a.type==='devTeleport'){
  const id=a.index;if(id===undefined||!Number.isInteger(id)||!ports[id]||ports[id].retired)throw Error('이동할 항구를 선택하세요.');
  const blocked=secretPortReason(s,id)||entryRestriction(s,id);if(blocked)throw Error(blocked);s.voyage=null;s.battle=null;s.exploration=null;s.port=id;activeFleet(s).port=id;
  for(const ship of activeFleet(s).ships)s.shipPorts[ship]=id;
  if(!s.visited.includes(id))s.visited.push(id);revealPort(s,id);openOverseasPort(s,id);
  return `${ports[id].name} 개발자 이동 · 진행 중인 항해·교전·탐사를 종료했습니다.`;
 }
 if(a.type==='devRestoreFleet'){
  const cost=sandboxRestoreQuote(s);pay(cost);
  for(const id of allShipIds(s)){s.shipHP[id]=vessel(s,id).hp;s.shipCrew[id]=shipComplement(vessel(s,id));}
  s.hp=s.shipHP[s.flagship];s.morale=100;return `모든 보유 선박·선원·사기 회복 · ${cost.toLocaleString()} D.`;
 }
 if(a.type==='devGrantShip'){
  const h=hullById(a.hullId??'');if(!h)throw Error('선박을 선택하세요.');
  if(allShipIds(s).length+s.constructions.length>=MAX_ACCOUNT_SHIPS)throw Error('저장 구조의 한도는 50척입니다. 기존 선박을 판매하세요.');
  const basis=buildPrice(s,h.price),credit=constructionCredit(s,h.price),cost=sandboxShipQuote(s,h.id);pay(cost);s.scrapCreditDucats-=credit;
  const id=nextShipId(s,hullDesignId(h.id));s.ownedHulls.push(id);s.shipCosts[id]=basis;s.shipHP[id]=h.hp;s.shipCrew[id]=shipComplement(h);s.shipPorts[id]=s.port;
  if(activeFleet(s).ships.length<MAX_FLEET_SHIPS)activeFleet(s).ships.push(id);
  return `${h.name} 즉시 구매 · 건조비·즉시 완공비 ${cost.toLocaleString()} D.`;
 }
 throw Error('알 수 없는 개발자 명령입니다.');
}
