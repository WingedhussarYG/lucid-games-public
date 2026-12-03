// Append-only port IDs. These fictional capitals are revealed only by guild charters.
export const ANCIENT_QUEST='잊혀진 고대 대륙의 옛 유적';
export const ancientPorts=[{"id": 311, "key": "atlantis", "name": "아틀란티스", "origin": "폰타델가다", "region": "대서양", "lat": 26.59, "lon": -46.385000000000005}, {"id": 312, "key": "lemuria", "name": "레무리아", "origin": "말레", "region": "인도양", "lat": -13.14, "lon": 82.155}, {"id": 313, "key": "mu", "name": "뮤 대륙", "origin": "호놀룰루", "region": "태평양", "lat": 3.7399999999999993, "lon": -164.815}] as const;
export const ancientPort=(id:number)=>ancientPorts.find(p=>p.id===id);
export const ancientByName=(name:string)=>ancientPorts.find(p=>p.name===name);
export const isSecretPort=(id:number)=>id===308||!!ancientPort(id);
export function secretPortReason(s:{antarcticCharter?:boolean;ancientCharters?:number[]},id:number){if(id===308&&!s.antarcticCharter)return '호바트 공관의 남극 기지 탐사 의뢰를 먼저 수락하세요.';const p=ancientPort(id);return p&&!s.ancientCharters?.includes(id)?`${p.origin} 조합에서 ${ANCIENT_QUEST} 의뢰를 먼저 수락하세요.`:'';}
