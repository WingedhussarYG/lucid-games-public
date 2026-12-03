import type {Hull} from './ships.ts';

// `renowned-*` entries are real historical ships with a public reference link.
// `harbor-*` entries are invented for this game. Every grade, size, weapon and
// performance value is a game interpretation, not a historical spec.
type RenownedDesign = Pick<Hull,'id'|'name'|'category'|'tier'|'role'|'history'|'hp'|'cargo'|'speed'|'power'|'crew'|'artTemplate'|'source'>;
const source=(label:string,url:string)=>({label,url});
export const renownedDesigns:RenownedDesign[]=[
 {id:'renowned-golden-hind',name:'골든 하인드',category:'west',tier:11,role:'대양 탐험',hp:560,cargo:560,speed:650,power:125,crew:120,artTemplate:{category:'west',index:5},history:'프랜시스 드레이크의 세계 일주에 함께한 갤리온을 바탕으로 한 탐험선.',source:source('실존 선박 · 골든 하인드','https://en.wikipedia.org/wiki/Golden_Hind')},
 {id:'harbor-needlequay',name:'바늘부두',category:'west',tier:11,role:'항로 측량',hp:585,cargo:480,speed:710,power:133,crew:100,artTemplate:{category:'west',index:2},history:'두 항구가 해저 암초의 위치를 함께 기록하려고 만든 측량선이다.'},
 {id:'renowned-mary-rose',name:'메리 로즈',category:'west',tier:12,role:'중장갑 호위',hp:680,cargo:620,speed:610,power:153,crew:420,artTemplate:{category:'west',index:4},history:'헨리 8세 시대의 튜더 왕조 군함을 바탕으로 한 중무장 호위선.',source:source('실존 선박 · 메리 로즈 박물관','https://maryrose.org/discover/')},
 {id:'harbor-fallowbell',name:'휴경지의 종',category:'west',tier:12,role:'부표 정비',hp:650,cargo:570,speed:760,power:145,crew:200,artTemplate:{category:'west',index:6},history:'갑판에 이동식 도르래가 달려 있어 폭풍 뒤에 부서진 부표를 교체한다.'},
 {id:'harbor-tin-lantern',name:'주석 등불',category:'west',tier:13,role:'도서 연락',hp:800,cargo:680,speed:780,power:180,crew:280,artTemplate:{category:'west',index:6},history:'얕은 수로의 우편과 밀물표를 싣고 매주 섬들을 돈다.'},
 {id:'harbor-salt-inlet',name:'소금여울',category:'special',tier:13,role:'난파 구조',hp:780,cargo:620,speed:850,power:170,crew:140,artTemplate:{category:'special',index:3},history:'선미의 분리식 바지선으로 좌초한 배의 짐을 옮긴다.'},
 {id:'renowned-constitution',name:'USS 컨스티튜션',category:'west',tier:14,role:'중장갑 순항',hp:960,cargo:720,speed:790,power:210,crew:450,artTemplate:{category:'west',index:6},history:'미국 해군의 범선 프리깃 컨스티튜션을 바탕으로 한 장거리 전투선.',source:source('실존 선박 · USS Constitution','https://en.wikipedia.org/wiki/USS_Constitution')},
 {id:'renowned-indefatigable',name:'HMS 인디패티거블',category:'west',tier:14,role:'고속 호위',hp:930,cargo:700,speed:820,power:200,crew:310,artTemplate:{category:'west',index:6},history:'전열함에서 프리깃으로 개장된 영국 군함 인디패티거블을 바탕으로 한 모델.',source:source('실존 선박 · HMS Indefatigable (1784)','https://en.wikipedia.org/wiki/HMS_Indefatigable_(1784)')},
 {id:'renowned-vasa',name:'바사',category:'west',tier:15,role:'중포격',hp:1160,cargo:800,speed:650,power:260,crew:450,artTemplate:{category:'west',index:8},history:'스웨덴의 17세기 군함 바사를 바탕으로 한 모델. 이 게임에서는 항해 가능한 중포격함으로 재해석했다.',source:source('실존 선박 · 바사 박물관','https://www.vasamuseet.se/en/explore/vasa-history')},
 {id:'harbor-reed-cabinet',name:'갈대서고',category:'west',tier:15,role:'야간 도선',hp:1120,cargo:780,speed:750,power:245,crew:650,artTemplate:{category:'west',index:8},history:'밤에는 서로 다른 높이의 등 세 개를 밝혀 안개 속 배를 수로로 이끈다.'},
 {id:'harbor-inlaid-kite',name:'자개솔개',category:'west',tier:16,role:'항로 측량',hp:1360,cargo:880,speed:800,power:305,crew:700,artTemplate:{category:'west',index:8},history:'두 항구가 해저 암초의 위치를 함께 기록하려고 만든 측량선이다.'},
 {id:'harbor-glass-tally',name:'유리셈패',category:'special',tier:16,role:'부표 정비',hp:1420,cargo:850,speed:840,power:320,crew:400,artTemplate:{category:'special',index:6},history:'갑판에 이동식 도르래가 달려 있어 폭풍 뒤에 부서진 부표를 교체한다.'},
 {id:'renowned-royal-sovereign',name:'HMS 로열 소버린',category:'west',tier:17,role:'전열 돌파',hp:1710,cargo:970,speed:810,power:400,crew:850,artTemplate:{category:'west',index:9},history:'트라팔가르 해전에서 콜링우드의 기함으로 활약한 영국 전열함을 바탕으로 한 모델.',source:source('실존 선박 · HMS Royal Sovereign (1786)','https://en.wikipedia.org/wiki/HMS_Royal_Sovereign_(1786)')},
 {id:'harbor-moss-bank',name:'이끼여울',category:'special',tier:17,role:'도서 연락',hp:1640,cargo:900,speed:970,power:370,crew:350,artTemplate:{category:'special',index:3},history:'얕은 수로의 우편과 밀물표를 싣고 매주 섬들을 돈다.'},
 {id:'renowned-victory',name:'HMS 빅토리',category:'west',tier:18,role:'함대 결전',hp:2080,cargo:1080,speed:820,power:500,crew:850,artTemplate:{category:'west',index:9},history:'트라팔가르 해전에서 넬슨의 기함으로 쓰인 영국 전열함을 바탕으로 한 모델.',source:source('실존 선박 · HMS Victory','https://en.wikipedia.org/wiki/HMS_Victory')},
 {id:'renowned-soleil-royal',name:'솔레이유 루아얄',category:'west',tier:18,role:'집중 포격',hp:1980,cargo:1020,speed:790,power:460,crew:950,artTemplate:{category:'west',index:9},history:'루이 14세 시대 프랑스의 전열함 솔레이유 루아얄을 바탕으로 한 모델.',source:source('실존 선박 · Soleil Royal (1669)','https://en.wikipedia.org/wiki/French_ship_Soleil_Royal_(1669)')},
 {id:'renowned-santisima-trinidad',name:'산티시마 트리니다드',category:'west',tier:19,role:'초중포격',hp:2520,cargo:1220,speed:760,power:610,crew:1100,artTemplate:{category:'west',index:9},history:'스페인의 대형 범선 전열함 산티시마 트리니다드를 바탕으로 한 모델.',source:source('실존 선박 · Santísima Trinidad','https://en.wikipedia.org/wiki/Spanish_ship_Nuestra_Señora_de_la_Santísima_Trinidad')},
 {id:'renowned-sovereign-of-the-seas',name:'소버린 오브 더 시즈',category:'west',tier:19,role:'중장갑 기함',hp:2390,cargo:1170,speed:790,power:570,crew:850,artTemplate:{category:'west',index:9},history:'찰스 1세 시대 잉글랜드의 군함 소버린 오브 더 시즈를 바탕으로 한 모델.',source:source('실존 선박 · Sovereign of the Seas','https://en.wikipedia.org/wiki/HMS_Sovereign_of_the_Seas')},
 {id:'harbor-wrenclock',name:'굴뚝새 시계',category:'special',tier:20,role:'난파 구조',hp:2900,cargo:1380,speed:1150,power:700,crew:300,artTemplate:{category:'special',index:2},history:'선미의 분리식 바지선으로 좌초한 배의 짐을 옮긴다.'},
 {id:'harbor-twelfth-dock',name:'열두째 선거',category:'special',tier:20,role:'야간 도선',hp:3050,cargo:1500,speed:960,power:740,crew:1000,artTemplate:{category:'special',index:9},history:'밤에는 서로 다른 높이의 등 세 개를 밝혀 안개 속 배를 수로로 이끈다.'},
];
export const renownedPrices=[150000,220000,320000,460000,650000,900000,1250000,1700000,2300000,3000000];
export const renownedBuildSeconds=[1200,1500,1800,2100,2400,3000,3600,4200,4800,6000];
