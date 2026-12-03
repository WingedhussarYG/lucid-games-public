import {companyFleetLocked} from './grand-strategy-effects.ts';
import type {Game} from './game.ts';
import type {Fleet} from './fleets.ts';
export const remoteFleetActions=['flagship','dispatch','claimDispatch','redispatch','expediteDispatch','cancelDispatch','createFleet','renameFleet','renameShip','assignShip','assignSailor','assignPerson','fleetLeader','crewMode','equipPart','equipGear','dismissExploration','nationality','protection'];

// Only the fleet actually taking part in a voyage/battle is locked. Idle fleets
// and reserve ships have no home port and can be managed from anywhere.
export function fleetLockReason(s:Game,f?:Fleet){
 if(f&&companyFleetLocked(s,f.id))return '무역회사를 해산한 뒤 함대를 편성하세요.';
 if(f&&s.siege?.supportFleetIds?.includes(f.id))return '해안 공격 지원이 끝난 후 편성 가능';
 if(f?.dispatch)return '파견 보상 수령 후 편성 가능';
 if(f?.id===s.activeFleet){
  if(s.voyage)return '입항 후 편성 가능';
  if(s.raid||s.siege)return '토벌·해안 공격 종료 후 편성 가능';
  if(s.battle)return '해전 종료 후 편성 가능';
  if(s.exploration)return '탐사 종료 후 편성 가능';
 }
 return '';
}
export const shipLockReason=(s:Game,id:string)=>fleetLockReason(s,s.fleets.find(f=>f.ships.includes(id)));
export function assertFleetAvailable(s:Game,f?:Fleet){const reason=fleetLockReason(s,f);if(reason)throw Error(reason);}
export function syncFleetLocations<T extends {activeFleet:string;port:number;fleets:{id:string;port:number|null}[]}>(s:T){for(const f of s.fleets)f.port=f.id===s.activeFleet?s.port:null;return s;}
