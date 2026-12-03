import {z} from 'zod';
import {activePorts,ports,portId,canonicalPort} from './world.ts';
import {nationalCapitals} from './court-data.ts';
import {nationIds,portNation,europeanPowers,type Nation} from './nations.ts';
import type {Game} from './game.ts';

const portIds=z.array(z.number().int().min(0).max(ports.length-1)).max(ports.length);
export const nationalRouteFields={overseasVersion:z.literal(1).default(1),openedOverseas:portIds.default([]),overseasContracts:portIds.default([])};
export const capitalNation=(id:number)=>nationIds.find(n=>n!=='독립'&&nationalCapitals[n]===ports[id]?.name);
export const nationalTerritories=(nation:Nation)=>activePorts.filter(p=>portNation(p.id)===nation).map(p=>p.id);
export function overseasCapital(id:number){
 const nation=portNation(id);
 return europeanPowers.includes(nation)&&ports[id]?.region!=='유럽'?portId(nationalCapitals[nation]):null;
}
export const overseasTerritories=(capital:number)=>activePorts.filter(p=>overseasCapital(p.id)===capital).map(p=>p.id);
export function openOverseasPort(s:Pick<Game,'openedOverseas'>,id:number){if(overseasCapital(id)!==null&&!s.openedOverseas.includes(id))s.openedOverseas.push(id);}
export function overseasAccessReason(s:Pick<Game,'researchedPorts'|'openedOverseas'|'overseasContracts'>&Partial<Pick<Game,'nationality'>>,id:number){
 const capital=overseasCapital(id);
 if(s.nationality==='해적')return '';
 if(capital===null||s.openedOverseas.includes(id)||s.overseasContracts.includes(id))return '';
 return s.researchedPorts.includes(capital)?`${ports[capital].name} 조합에서 ${ports[id].name} 항로 개척 의뢰를 먼저 수락하세요.`:`${ports[capital].name} 도서관에서 국가 영지 문헌을 연구한 뒤, 같은 도시 조합에서 항로 개척 의뢰를 수락하세요.`;
}
export function acceptOverseasRoute(s:Game,id:number){
 const capital=overseasCapital(id);
 if(capital===null)throw Error('항로 개척 의뢰 대상인 해외 영지를 선택하세요.');
 if(s.port!==capital)throw Error(`${ports[capital].name} 중심도시 조합에서만 수락할 수 있습니다.`);
 if(!s.researchedPorts.includes(capital))throw Error('중심도시 도서관에서 국가 영지 문헌을 먼저 연구하세요.');
 if(s.openedOverseas.includes(id))throw Error('이미 개척한 항로입니다.');
 if(s.overseasContracts.includes(id))throw Error('이미 수락한 항로 개척 의뢰입니다.');
 s.overseasContracts.push(id);
 return `${ports[capital].name} → ${ports[id].name} 항로 개척 의뢰 수락. 목표 항구 조합에 직접 도착하여 보고하세요.`;
}
export function completeOverseasRoute(s:Game,id:number){
 if(!s.overseasContracts.includes(id))throw Error('수락한 항로 개척 의뢰가 없습니다.');
 if(s.port!==id)throw Error(`${ports[id].name}의 조합에서만 항로 개척을 완료할 수 있습니다.`);
 openOverseasPort(s,id);s.overseasContracts=s.overseasContracts.filter(p=>p!==id);
 return `${ports[id].name} 조합에 도착 보고 · 항로 개척 완료. 앞으로 자유롭게 방문할 수 있습니다.`;
}
export function migrateNationalRoutes(v:Record<string,any>){
 if(v.overseasVersion!==1){
  // Only legacy saves grandfather visits and voyages. Later backups cannot
  // manufacture permits by changing their visited list or resetting a version.
  v.openedOverseas=[...new Set([...(v.visited??[]),v.port,...(v.voyage?[v.voyage.from,v.voyage.to]:[])].filter(Number.isInteger).map(canonicalPort).filter(id=>overseasCapital(id)!==null))];
  v.overseasContracts=[];v.overseasVersion=1;
 }
 return v;
}

export const isAntarcticPort=(id:number)=>ports[id]?.name==='집행 전단 임시 주둔 기지';
