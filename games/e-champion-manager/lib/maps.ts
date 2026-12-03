export type Point=[number,number];
export type ArenaMap={id:'jungle'|'snow'|'desert';name:string;description:string;art:string;alt:string;minor:string;major:string;minorEvent:string;majorEvent:string;anchors:{top:Point;mid:Point;bot:Point;split:Point;minorPit:Point;majorPit:Point}};
/** Bases are fixed for every arena: blue at the lower right, red at the upper left. */
export const BASES:[Point,Point]=[[90,86],[10,12]];
export const RESPAWN:[Point,Point]=[[91,86],[9,10]];
export const ARENA_MAPS:ArenaMap[]=[
 {id:'jungle',name:'녹음의 분지',description:'북쪽에서 남쪽으로 굽이치는 강이 중앙 호수 섬을 지나고, 세 갈래 숲길이 그 둘레를 감쌉니다.',art:'/art/map-jungle.svg',alt:'오른쪽 아래 푸른 진영과 왼쪽 위 붉은 진영을 잇는 숲길, 굽이치는 강과 중앙 호수가 있는 녹음의 분지',minor:'덩굴 수호자',major:'고목 거상',minorEvent:'덩굴 수호자 확보 · 팀 성장 보너스',majorEvent:'고목 거상 처치 · 공성 강화',anchors:{top:[64,15],mid:[50,50],bot:[24,77],split:[40,11],minorPit:[30,64],majorPit:[70,34]}},
 {id:'snow',name:'서리 고원',description:'얼어붙은 호수가 중앙로를 둘로 가르고, 가장자리 설원 길이 길게 이어집니다.',art:'/art/map-snow.svg',alt:'오른쪽 아래 푸른 진영과 왼쪽 위 붉은 진영 사이에 얼어붙은 호수와 설원 길이 펼쳐진 서리 고원',minor:'빙정 수호자',major:'서리 거인',minorEvent:'빙정 수호자 확보 · 팀 성장 보너스',majorEvent:'서리 거인 처치 · 공성 강화',anchors:{top:[70,14],mid:[44,56],bot:[26,82],split:[44,10],minorPit:[66,58],majorPit:[24,50]}},
 {id:'desert',name:'모래폭풍 평원',description:'지그재그 협곡길과 중앙 암석 대지, 두 오아시스를 둘러싼 모래 평원입니다.',art:'/art/map-desert.svg',alt:'오른쪽 아래 푸른 진영과 왼쪽 위 붉은 진영을 잇는 지그재그 협곡길과 오아시스가 있는 모래폭풍 평원',minor:'모래 수호자',major:'사구 거상',minorEvent:'모래 수호자 확보 · 팀 성장 보너스',majorEvent:'사구 거상 처치 · 공성 강화',anchors:{top:[58,12],mid:[54,46],bot:[18,70],split:[32,14],minorPit:[40,24],majorPit:[66,72]}},
];
export function arenaMap(id?:string):ArenaMap{return ARENA_MAPS.find(m=>m.id===id)||ARENA_MAPS[0];}
/** Deterministic arena choice for one game of a series. */
export function pickArena(seed:number,game:number):ArenaMap['id']{let h=(Math.floor(seed)^Math.imul(game+1,0x9e3779b1))>>>0;h=Math.imul(h^(h>>>16),0x45d9f3b)>>>0;h=(h^(h>>>16))>>>0;return ARENA_MAPS[h%ARENA_MAPS.length].id;}
