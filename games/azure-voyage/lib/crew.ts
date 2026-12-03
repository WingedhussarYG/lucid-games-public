import {serviceCost,facilitiesBlocked} from './nations.ts';
import {assertFleetAvailable} from './fleet-availability.ts';
import {berthCount} from './personnel.ts';
import {hullById,legacyHull,shipComplement,officerCapacity,minimumCrew} from './ships.ts';
import {vessel,fleetOfShip,allShipIds,activeFleet} from './fleets.ts';
import {crewCount} from './economy.ts';
import type {Game} from './game.ts';
export function officersAboard(s:Game,id:string){return s.crew.filter(i=>(s.crewPosts[i]??s.flagship)===id);}
export function officerRoom(s:Game,id:string){return officerCapacity(vessel(s,id))-berthCount(s,id);}
export function migrateOfficerPosts(v:Record<string,any>){
 const counts:Record<string,number>={};v.crewPosts={...v.crewPosts};
 for(const i of v.crew??[]){const id=v.crewPosts[i]??v.flagship??'legacy';if(id==='reserve')continue;const h=id==='legacy'?legacyHull(v.level??1):hullById(id);if(!h)continue;counts[id]=(counts[id]??0)+1;if(counts[id]>officerCapacity(h))v.crewPosts[i]='reserve';}
 return v;
}
export function crewPolicy(s:Game,mode:string,id?:string,fleetId?:string){
 if(!['minimum','full'].includes(mode))throw Error('최소 선원 또는 최대 선원을 선택하세요.');
 if(id&&fleetId)throw Error('선박 또는 함대 중 하나를 선택하세요.');
 const fleet=fleetId?s.fleets.find(f=>f.id===fleetId):activeFleet(s);
 if(!fleet)throw Error('함대를 선택하세요.');
 const ids=id?[id]:fleet.ships;
 if(!ids.length)throw Error('함대에 선박을 먼저 편성하세요.');
 if(ids.some(id=>!allShipIds(s).includes(id)))throw Error('보유하지 않은 선박입니다.');
 for(const id of ids){const f=fleetOfShip(s,id);assertFleetAvailable(s,f);}
 const targets=ids.map(id=>({id,crew:mode==='full'?shipComplement(vessel(s,id)):minimumCrew(vessel(s,id))}));
 for(const r of targets){if(r.crew<=crewCount(s,r.id))continue;const f=fleetOfShip(s,r.id),port=f?.port??s.shipPorts[r.id]??s.port;if(facilitiesBlocked(s,port))throw Error('이 항구는 평판 제한으로 선원 충원 시설을 이용할 수 없습니다.');}
 const cost=serviceCost(s,targets.reduce((n,r)=>n+Math.max(0,r.crew-crewCount(s,r.id))*20,0));
 if(s.gold<cost)throw Error('선원 충원 비용이 부족합니다.');s.gold-=cost;
 for(const r of targets)s.shipCrew[r.id]=r.crew;
 return cost;
}
