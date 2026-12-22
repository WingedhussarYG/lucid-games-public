import {OFFICERS} from './officers';
import {CAMPAIGN_MAPS} from './campaign-data';
export {OFFICERS} from './officers';
export type {Officer} from './officers';
import {equipmentShip} from './equipment';
import type {EquipmentSlot} from './equipment';
export type Era='historical'|'modern';
export type ClassId='DD'|'CA'|'BB'|'CV'|'SS'|'FF';
export type GearStat='mainDamage'|'secondaryDamage'|'secondaryRange'|'detection'|'aircraftDamage'|'torpedoDamage'|'boost';
export type Ship={id:string;designId?:string;source?:string;configuration?:string;name:string;english:string;nation:string;tier:number;classId:ClassId;era:Era;year:string;kind:'실함'|'이전함 · 가상 참전'|'독자 가상 설계'|'계획함';note?:string;hp:number;speed:number;damage:number;range:number;reload:number;armor:number;price:number;gear?:Partial<Record<GearStat,number>>};
export const CLASSES:Record<ClassId,{name:string;role:string;icon:string}>={DD:{name:'구축함',role:'기동 · 어뢰 습격',icon:'◈'},CA:{name:'순양함',role:'화력 지원 · 방공',icon:'◆'},BB:{name:'전함',role:'중장갑 · 장거리 포격',icon:'▰'},CV:{name:'항공모함',role:'함재기 · 원거리 타격',icon:'✦'},SS:{name:'잠수함',role:'잠항 · 어뢰 매복',icon:'◇'},FF:{name:'호위함',role:'대잠 · 호송',icon:'▱'}};
export const NATIONS:Record<string,{name:string;flag:string;trait:string;bonus:Partial<Record<'hp'|'damage'|'speed'|'range'|'reload'|'armor',number>>}>={
 DK:{name:'덴마크',flag:'🇩🇰',trait:'생존력 +6% · 해역 호위',bonus:{hp:1.06}},US:{name:'미국',flag:'🇺🇸',trait:'생존력 +8% · 균형형',bonus:{hp:1.08}},JP:{name:'일본',flag:'🇯🇵',trait:'사거리 +10% · 원거리 교전',bonus:{range:1.1}},GB:{name:'영국',flag:'🇬🇧',trait:'재장전 -8% · 지속 화력',bonus:{reload:.92}},DE:{name:'독일',flag:'🇩🇪',trait:'장갑 +12% · 근접 교전',bonus:{armor:1.12}},FR:{name:'프랑스',flag:'🇫🇷',trait:'속력 +10% · 고속 기동',bonus:{speed:1.1}},IT:{name:'이탈리아',flag:'🇮🇹',trait:'화력 +8% · 일격',bonus:{damage:1.08}},SU:{name:'소련',flag:'/flags/soviet-union.svg',trait:'주포 화력 +10% · 돌파',bonus:{damage:1.1}},RU:{name:'러시아',flag:'🇷🇺',trait:'화력 +10% · 유도 무장',bonus:{damage:1.1}},NL:{name:'네덜란드',flag:'🇳🇱',trait:'사거리 +6% · 해역 통제',bonus:{range:1.06}},PL:{name:'폴란드',flag:'🇵🇱',trait:'속력 +8% · 기습',bonus:{speed:1.08}},ES:{name:'스페인',flag:'🇪🇸',trait:'화력 +6% · 포격 지원',bonus:{damage:1.06}},CW:{name:'영연방 · 호주',flag:'/flags/australia.svg',trait:'생존력 +6% · 전대 호위',bonus:{hp:1.06}},CN:{name:'범아시아 · 중국',flag:'🇨🇳',trait:'재장전 -6% · 집중 사격',bonus:{reload:.94}},ROC:{name:'범아시아 · 중화민국',flag:'🇹🇼',trait:'속력 +6% · 기동 전대',bonus:{speed:1.06}},KR:{name:'범아시아 · 한국',flag:'🇰🇷',trait:'생존력 +6% · 해역 방어',bonus:{hp:1.06}},SG:{name:'싱가포르',flag:'🇸🇬',trait:'해협 경비',bonus:{}},NO:{name:'노르웨이',flag:'🇳🇴',trait:'북해 순찰',bonus:{}},EG:{name:'이집트',flag:'🇪🇬',trait:'수로 방어',bonus:{}},TR:{name:'튀르키예',flag:'🇹🇷',trait:'해협 통제',bonus:{}},TERRA:{name:'테라 · 인간',flag:'✦',trait:'신성 연대기 · 이스터에그',bonus:{}},IN:{name:'인도',flag:'🇮🇳',trait:'사거리 +6% · 해역 통제',bonus:{range:1.06}}};
export type Island={x:number;y:number;rx:number;ry:number;angle:number;seed:number};
export function coastRadius(angle:number,seed:number){return .84+.08*Math.sin(angle*3+seed)+.045*Math.sin(angle*7+seed*.7)+.025*Math.cos(angle*11+seed*1.3);}
export function coastPoints(island:Island,scale=1){return Array.from({length:72},(_,i)=>{const a=i/72*Math.PI*2,r=coastRadius(a,island.seed)*scale;return {x:Math.cos(a)*island.rx*r,y:Math.sin(a)*island.ry*r};});}
export type SeaMap={id:string;name:string;region:string;coords:string;climate:'arctic'|'tropic'|'temperate'|'med';description:string;islands:Island[];sea:string;land:string;terrain?:string;captureZones?:{x:number;y:number}[]};
const islands=(points:number[][]):Island[]=>points.map(([x,y,rx,ry,angle=0],i)=>({x,y,rx,ry,angle,seed:i*3+7}));
// Keep the original terrain for battles already in progress and reward replays.
export const LEGACY_MAPS:SeaMap[]=[
{id:'lofoten',name:'로포텐 제도',region:'북유럽 · 노르웨이해',coords:'68° N · 13° E',climate:'arctic',description:'빙설이 덮인 군도 사이로 전선을 형성하십시오.',sea:'#12313f',land:'#82949a',islands:islands([[580,300,125,235,.3],[1100,430,125,110],[1710,290,125,170,-.4],[700,1050,180,115],[1480,1260,160,165],[1820,1000,90,165],[1190,950,75,100]])},
{id:'malacca',name:'말라카 해협',region:'동남아시아 · 말라카',coords:'3° N · 100° E',climate:'tropic',description:'좁은 수로와 열대섬에서 어뢰 기습을 경계하십시오.',sea:'#124346',land:'#346349',islands:islands([[400,480,170,310,-.25],[740,1180,230,125],[1170,350,260,95,.35],[1540,920,210,125,-.5],[1900,500,125,225]])},
{id:'solomon',name:'솔로몬 제도',region:'남태평양 · 과달카날',coords:'9° S · 160° E',climate:'tropic',description:'열린 바다와 산호섬. 기동 전대의 우회가 승패를 가릅니다.',sea:'#154953',land:'#437557',islands:islands([[650,480,145,155],[1080,1020,185,100,.7],[1650,400,130,140],[1840,1180,170,120],[440,1190,85,70]])},
{id:'aegean',name:'에게해',region:'지중해 · 크레타',coords:'35° N · 25° E',climate:'med',description:'복잡한 섬 사이의 사각지대를 이용해 거점을 확보하십시오.',sea:'#154458',land:'#898573',islands:islands([[490,350,120,150],[870,1100,140,200,-.6],[1080,480,100,125],[1510,1080,140,115],[1760,360,200,110],[1940,1230,90,90]])},
{id:'bering',name:'베링 해협',region:'북극권 · 베링해',coords:'65° N · 169° W',climate:'arctic',description:'넓은 사선과 외곽의 빙하. 장거리 화력에 유리한 전장입니다.',sea:'#173749',land:'#a0b0b9',islands:islands([[490,250,260,130],[780,1320,250,140],[1700,260,230,155],[1950,1310,240,140],[1220,750,70,90]])},
{id:'channel',name:'영국 해협',region:'서유럽 · 도버',coords:'50° N · 1° E',climate:'temperate',description:'양안 사이의 열린 항로에서 전함 전열을 유지하십시오.',sea:'#243f4d',land:'#667b68',islands:islands([[470,200,280,160],[890,1360,300,130],[1620,220,300,125],[1870,1370,270,150]])},
{id:'tsushima',name:'대한 해협',region:'동아시아 · 부산',coords:'34° N · 129° E',climate:'temperate',description:'대마도 양쪽 항로를 장악하고 중앙 전대를 지원하십시오.',sea:'#183e50',land:'#53715b',islands:islands([[1120,360,140,190,-.3],[1320,1100,175,220,-.4],[550,1120,105,130],[1850,470,100,160]])},
{id:'caribbean',name:'카리브해',region:'아메리카 · 앤틸리스',coords:'18° N · 65° W',climate:'tropic',description:'산호초와 긴 외곽 항로. 함재기와 정찰을 활용하십시오.',sea:'#12505b',land:'#5c8053',islands:islands([[520,450,140,105],[900,1230,150,100],[1300,350,150,85],[1780,1090,200,130],[1940,410,80,115]])}
];
export const TERRAIN_VERSION=2 as const;
const TERRAIN_UPDATES:Record<string,Partial<SeaMap>>={
 malacca:{terrain:'협수로',description:'양쪽 육지가 좁히는 수로. 중앙 돌파와 해안선을 따라 접근하는 어뢰정을 경계하십시오.',islands:islands([[1200,-210,1030,930,-.08],[1200,1810,1000,960,.07]]),captureZones:[{x:770,y:800},{x:1200,y:800},{x:1640,y:800}]},
 aegean:{terrain:'연안',description:'크레타 해안 북쪽의 넓은 바다. 해안을 등지고 전열을 만들거나 북쪽으로 크게 우회하십시오.',islands:islands([[1200,1830,1080,1060,.04]]),captureZones:[{x:850,y:610},{x:1200,y:610},{x:1560,y:610}]},
 bering:{terrain:'개방 수역',description:'빙설 해안이 멀리 놓인 개방 수역. 섬의 엄폐 없이 사거리와 함대 진형으로 승부하십시오.',islands:islands([[1120,-570,520,850,.1],[1350,2190,560,850,-.08]])},
 channel:{terrain:'양안 해협',description:'북쪽과 남쪽 해안 사이의 넓은 항로. 전함 전열을 유지하고 양 날개의 우회 기동에 대비하십시오.',islands:islands([[1200,-480,1200,1040,-.04],[1200,2060,1200,1040,.04]]),captureZones:[{x:850,y:800},{x:1200,y:800},{x:1560,y:800}]},
 caribbean:{terrain:'외딴 섬',description:'전장 한가운데 솟은 외딴 섬. 북쪽 거점을 선점하거나 남쪽 바다로 돌아 적 전대의 측면을 노리십시오.',islands:islands([[1200,800,245,300,-.32]]),captureZones:[{x:780,y:800},{x:1200,y:270},{x:1620,y:800}]}
};
export const MAPS:SeaMap[]=LEGACY_MAPS.map(map=>({...map,terrain:map.id==='tsushima'?'다중 항로':'군도',...TERRAIN_UPDATES[map.id]}));
/** Every chart a battle can use. Campaign waters stay out of the ordinary battle picker and raid rotation. */
export const findMap=(mapId:string)=>MAPS.find(m=>m.id===mapId)||CAMPAIGN_MAPS.find(m=>m.id===mapId)||MAPS[0];
export function battleMap(mapId:string,terrainVersion?:number){if(terrainVersion===TERRAIN_VERSION)return findMap(mapId);return LEGACY_MAPS.find(m=>m.id===mapId)||LEGACY_MAPS[0];}
export function terrainContains(map:SeaMap,x:number,y:number,margin=0){return map.islands.some(o=>{const dx=x-o.x,dy=y-o.y,c=Math.cos(o.angle),sn=Math.sin(o.angle);const nx=(dx*c+dy*sn)/(o.rx+margin),ny=(-dx*sn+dy*c)/(o.ry+margin);return Math.hypot(nx,ny)<coastRadius(Math.atan2(ny,nx),o.seed);});}
export function capturePoints(map:SeaMap){
 const zones=(map.captureZones||[{x:850,y:790},{x:1200,y:700},{x:1560,y:750}]).map(z=>({...z}));
 for(const z of zones){let tries=0;while(terrainContains(map,z.x,z.y,155)&&tries++<20){z.y+=70;if(z.y>1350){z.y=280;z.x+=80;}}}
 return zones;
}
// Each home port uses one integrated ship-and-city painting in both eras. Keep IDs and unlock levels
// stable so existing historical, modern, and sandbox saves retain their port.
export const PORTS=[
 {id:'portsmouth',name:'포츠머스',country:'영국',level:1,art:'ports/portsmouth-unified-v5',scenery:'붉은 벽돌 조선소와 영국 해협의 낮은 해안',coords:'50°48′ N  01°06′ W'},
 {id:'busan',name:'부산',country:'대한민국',level:3,art:'ports/busan-unified-v5',scenery:'산비탈 마을과 푸른 구릉이 감싼 부산항',coords:'35°06′ N  129°02′ E'},
 {id:'singapore',name:'싱가포르',country:'싱가포르',level:5,art:'ports/singapore-unified-v5',scenery:'열대 수목과 셔터 창문 상가가 늘어선 해협 항구',coords:'01°17′ N  103°51′ E'},
 {id:'pearl',name:'진주만',country:'미국',level:7,art:'ports/pearl-unified-v5',scenery:'하와이의 넓은 정박 수역과 완만한 화산 능선',coords:'21°22′ N  157°58′ W'},
 {id:'marseille',name:'마르세유',country:'프랑스',level:9,art:'ports/marseille-unified-v5',scenery:'지중해 석조 요새와 테라코타 지붕의 구항',coords:'43°17′ N  05°22′ E'},
 {id:'yokosuka',name:'요코스카',country:'일본',level:11,art:'ports/yokosuka-unified-v5',scenery:'숲이 우거진 구릉과 해군 공창이 둘러싼 만',coords:'35°17′ N  139°40′ E'},
 {id:'bergen',name:'베르겐',country:'노르웨이',level:14,art:'ports/bergen-unified-v5',scenery:'북유럽 목조 창고와 가파른 녹색 해안 산지',coords:'60°23′ N  05°19′ E'},
 {id:'alexandria',name:'알렉산드리아',country:'이집트',level:17,art:'ports/alexandria-unified-v5',scenery:'모래빛 석조 요새와 옅은 크림색 해안 건물',coords:'31°12′ N  29°55′ E'},
 {id:'new-york',name:'뉴욕',country:'미국',level:2,art:'ports/new-york-unified-v5',scenery:'맨해튼의 계단식 고층 건물과 자유의 여신상이 보이는 대서양 항구',coords:'뉴욕항 · 허드슨강'},
 {id:'wilhelmshaven',name:'빌헬름스하펜',country:'독일',level:4,art:'ports/wilhelmshaven-unified-v5',scenery:'붉은 벽돌 해군 조선소와 철제 선회교가 있는 북해 군항',coords:'북해 · 야데만'},
 {id:'rotterdam',name:'로테르담',country:'네덜란드',level:6,art:'ports/rotterdam-unified-v5',scenery:'낮은 강 하구와 박공 지붕의 네덜란드 항만 창고',coords:'라인강 하구 · 북해'},
 {id:'taranto',name:'타란토',country:'이탈리아',level:8,art:'ports/taranto-unified-v5',scenery:'둥근 석조 요새와 선회교가 내려다보는 이오니아해 정박지',coords:'이오니아해 · 타란토만'},
 {id:'cadiz',name:'카디스',country:'스페인',level:10,art:'ports/cadiz-unified-v5',scenery:'황금빛 성당 돔과 흰 건물이 늘어선 대서양 방파제',coords:'안달루시아 · 대서양'},
 {id:'istanbul',name:'이스탄불',country:'튀르키예',level:12,art:'ports/istanbul-unified-v5',scenery:'오스만 돔과 첨탑을 배경으로 펼쳐진 보스포루스 해협',coords:'보스포루스 해협'},
 {id:'st-petersburg',name:'상트페테르부르크',country:'러시아',level:15,art:'ports/st-petersburg-unified-v5',scenery:'파스텔색 제정 러시아 건물과 황금 첨탑이 비치는 네바강',coords:'네바강 · 발트해'},
 {id:'terra',name:'테라 항구',country:'신성 연대기 · 인간',level:20,art:'ports/terra-unified-v5',scenery:'거대한 정박 수역과 하얀 부두 너머 인간 문명의 첨탑이 보이는 미래 항구 · 이스터에그',coords:'테라 · 이스터에그'}
].sort((a,b)=>a.level-b.level);
export const DIFFICULTIES=['입문','쉬움','보통','어려움','정예'];
export const UPGRADE_NAMES={hull:'선체 보강',guns:'사격 통제',engine:'기관 개량',aa:'대공 방어'};
export type Upgrades={hull:number;guns:number;engine:number;aa:number};
export type FleetProgress={xp:number;dollars:number;owned:string[];selected:string;upgrades:Record<string,Upgrades>;officers:string[];favorites?:string[];captains:Record<string,string>;admiral:string|null;port:string;wins:number;battles:number;equipment?:Record<string,number>;loadouts?:Record<string,Partial<Record<EquipmentSlot,string>>>};
export const levelOf=(xp:number)=>Math.min(40,1+Math.floor(Math.sqrt(xp/250)));
export const xpFor=(level:number)=>250*(level-1)**2;
export const upgradePrice=(tier:number,rank:number)=>Math.round(2500*(tier*.6+1)*(rank+1)**1.5);
export function modifiedShip(ship:Ship,p:FleetProgress,player=true):Ship{const s={...ship};const u=p.upgrades[s.id]||{hull:0,guns:0,engine:0,aa:0};if(player){s.hp*=1+u.hull*.08;s.damage*=1+u.guns*.07;s.speed*=1+u.engine*.05;} const ids=[p.admiral,...(player?[p.captains[s.id]]:[])];for(const id of ids){const o=OFFICERS.find(x=>x.id===id);if(o)(s[o.stat] as number)*=o.value;}s.hp=Math.round(s.hp);return player?equipmentShip(s,p):s;}
