import {newBiomes} from './frontier-data';
export const DAY_MS=10_000;
export const MAX_OFFLINE_DAYS=120;
export {species} from './species';
export const governments=[
 {name:'민주공화국',desc:'시민 의회와 선거로 운영하는 문명.',bonus:'세입 +10% · 행성 안정도 회복 +1/일',income:.1,stability:1},
 {name:'세습제국',desc:'황실과 총독을 중심으로 결속한다.',bonus:'개발 비용 −15% · 영향력 +15%',develop:-.15,influence:.15},
 {name:'행성연방',desc:'자치 행성들의 합의에 권한을 둔다.',bonus:'외교 개선 +10 · 교역 판매가 +10%',diplomacy:10,trade:.1},
 {name:'기술관료정',desc:'과학자와 전문 행정가가 통치한다.',bonus:'연구 생산 +30%',science:.3},
 {name:'기업국가',desc:'거대 기업과 계약으로 결속한다.',bonus:'세입 +25% · 판매가 +15% · 영향력 −15%',income:.25,trade:.15,influence:-.15},
 {name:'군사독재',desc:'함대 사령부가 국가의 방향을 정한다.',bonus:'함대 화력 +20% · 연구 생산 −10%',power:.2,science:-.1},
 {name:'성간신정',desc:'성직자와 예언을 중심으로 통치한다.',bonus:'이상현상 해결 비용 −20% · 영향력 +25%',anomaly:-.2,influence:.25},
 {name:'군체의식',desc:'개별 행성을 하나의 의지가 다스린다.',bonus:'개발 비용 −20% · 합금 생산 +15%',develop:-.2,alloy:.15},
 {name:'기계집정',desc:'분산된 연산망이 국가 자원을 배분한다.',bonus:'연구 +20% · 합금 +20% · 세입 −10%',science:.2,alloy:.2,income:-.1},
 {name:'고대 암흑신정',desc:'암흑신의 사도들이 정신 지배와 강제 개종으로 통치한다.',bonus:'모든 종족 능력치 +20% · 모든 자원 소비 −20% · 정신 지배 +20%p · 동맹 −30%p',anomaly:-.2,influence:.25},
] as const;
export type Bonus='trade'|'diplomacy'|'influence'|'power'|'science'|'range'|'develop'|'alloy'|'repair'|'speed'|'regen'|'ship'|'defense'|'anomaly'|'income'|'stability';
export {hulls} from './ships';
export type Commodity={name:string;short:string;base:number;color:string;desc:string;biome?:number;race?:number};
export const goods:Commodity[]=[
 {biome:0,name:'수경 식량',short:'식량',base:42,color:'#93c983',desc:'온대 행성의 주요 수출품'},
 {biome:1,name:'중수소',short:'연료',base:76,color:'#82c8ed',desc:'사막 정제소의 항해 연료'},
 {biome:2,name:'희귀 광물',short:'광물',base:118,color:'#c8b5e9',desc:'빙하 아래 잠든 산업 자원'},
 {biome:3,name:'양자 부품',short:'부품',base:190,color:'#efc987',desc:'도시 행성의 정밀 기술'},
 {biome:4,name:'유전자 시료',short:'생체',base:260,color:'#92ddbd',desc:'생체 행성의 연구 자원'},
 {biome:5,name:'반물질',short:'반물질',base:430,color:'#f490a4',desc:'화산 행성의 고위험 에너지원'},
] as const;
export const biomes=[{name:'온대 해양',color:'#81c4e4'},{name:'사막',color:'#dfb781'},{name:'빙하',color:'#c0e1f6'},{name:'도시',color:'#edc58d'},{name:'생체 밀림',color:'#a3d98b'},{name:'화산',color:'#e89274'},{name:'가스 거성',color:'#d4b1ee'},{name:'농업',color:'#c9d895'},...newBiomes];

const biomeProducts=[['진주산호','해양 효소'],['실리카 직물','사막 향유'],['극저온 수정','빙하 미생물'],['홀로그램 모듈','연산 코어'],['발광 균사','재생 수액'],['흑요석 섬유','용암 촉매'],['헬륨 동위원소','성운 기체','중력 응축물'],['배양 곡물','은하 차엽','수분 농축액'],['세계수 심재','정기 이슬','천공 잎사귀'],['봉인 흑요석','망각의 향','신혈 파편'],['자율 정비핵','구세대 연산기','거주지 합성재'],['태고의 비문','몰락 황금','유산 기억판'],['티타늄 원광','백금 광맥석','중성자 광석'],['태양 밀','풍요 과실','생명 종자'],['중공업 합금','정밀 구동기','초전도 직물']];
biomeProducts.forEach((list,biome)=>list.forEach((name,n)=>goods.push({name,short:name,base:65+biome*21+n*67,color:biomes[biome].color,biome,desc:biomes[biome].name+' 고유 생산품'})));
const specialtyNames=[['개척 장비','지구산 커피','테라 고문서'],['신성 광핵','광휘 성수','은빛 성물'],['검은 판금','전사의 토템','강철 송곳니'],['고대 마력직물','별빛 보석','왕관 자동인형'],['신경 포자','생체 촉매','변이 유전체'],['나노 제조기','양자 기억핵','기계 신경망'],['야민의 부적','정령 약초','부족 공예품'],['기억 결정','공명 악기','이르케인 실'],['암흑 성유물','차원 향로','심연의 룬'],['불씨 보석','니다벨리르 도자기','용광 심장'],['카카루쿠 갑각','불꽃 비늘','심홍 진주'],['프리즘 결정','편광 렌즈','유령 섬유'],['거신 갑주편','우마르 서판','거인의 반지'],['고룡 비늘','용의 향료','제국 마력석'],['회수 항법기','밀수 예술품','해적 암호판']];
specialtyNames.forEach((list,race)=>list.forEach((name,n)=>{const biome=(race*3+n)%15;goods.push({name,short:name,base:220+race*23+n*80,color:biomes[biome].color,biome,race,desc:biomes[biome].name+'에서 이 종족이 생산하는 특산품'});}));

const starNames=['태양','알파 센타우리','시리우스','에리다누스','타우 세티','프로키온','알타이르','베가','데네브','안타레스','리겔','스피카','아르크투루스','알데바란','폴라리스','카펠라','리라','엘리시움','벨라트릭스','아케르나르','알닐람','베텔게우스','페르세우스','포말하우트','카노푸스','레굴루스','오리온','아크룩스','아퀼라','카스토르','폴룩스','이오타','아우렐리아','네메시스','키메라','칼립소','레테','에레보스','아스트라이아','히페리온','셀레네','헬리오스','크로노스','나이아드','세레스','포보스','프리즘','오벨리스크','아발론','노바','루멘','오닉스','아마란스','메리디안','발키리','미라지','아스트라','노크티스','탈라사','에오스','모노리스','케르베로스','아포피스','종언의 문'];
export const systems=starNames.map((name,id)=>{const arm=Math.floor(id/16),n=id%16,r=57+n*21,angle=arm*Math.PI/2+n*.31;return{id,name,x:Math.round(500+Math.cos(angle)*r*1.14),y:Math.round(365+Math.sin(angle)*r*.86),sector:arm,spectral:['G2 V','F5 IV','K3 V','A0 V','M2 III'][id%5]};});
export const sectors=['여명 사분면','왕관 사분면','황혼 사분면','공허 사분면'];
export const planets=systems.flatMap(s=>Array.from({length:3},(_,n)=>({id:s.id*3+n,system:s.id,name:s.id===0?['테라','아레스','에우로파'][n]:s.name+' '+['프라임','세쿤다','테르티아'][n],biome:s.id===0?[0,1,2][n]:(s.id*7+n*3)%15,population:Math.round(8+((s.id*19+n*13)%80))/10})));
export function starDistance(a:number,b:number){return Math.hypot(systems[a].x-systems[b].x,systems[a].y-systems[b].y)/7;}
export const lanes=(()=>{const set=new Set<string>();for(const s of systems){const near=systems.filter(x=>x.id!==s.id).sort((a,b)=>starDistance(s.id,a.id)-starDistance(s.id,b.id)).slice(0,3);for(const n of near)set.add([s.id,n.id].sort((a,b)=>a-b).join(':'));}return [...set].map(x=>x.split(':').map(Number) as [number,number]);})();
export const factions=[
 {name:'아우렐리안 성약회',short:'성약회',race:1,gov:6,color:'#e6c578',home:11,personality:'신성한 패권',aggression:.4},
 {name:'제로 합의체',short:'합의체',race:5,gov:8,color:'#85bfe3',home:21,personality:'연산과 효율',aggression:.3},
 {name:'붉은 송곳니 군벌',short:'송곳니',race:2,gov:2,color:'#e98578',home:29,personality:'군사적 팽창',aggression:.9},
 {name:'엘다 유산 연합',short:'엘다',race:3,gov:2,color:'#b0a1e8',home:37,personality:'외교와 과학',aggression:.15},
 {name:'카빌라 군체',short:'카빌라',race:4,gov:7,color:'#be8ab5',home:44,personality:'생체적 동화',aggression:.85},
 {name:'야민 부족 연맹',short:'브레나',race:6,gov:2,color:'#81c9ab',home:51,personality:'교역과 투자',aggression:.1},
 {name:'테라 변경 공화국',short:'변경국',race:0,gov:0,color:'#9bb5f0',home:58,personality:'기술적 우위',aggression:.35},
 {name:'킹덤 선봉대',short:'킹덤',race:8,gov:9,color:'#c1a875',home:63,personality:'암흑신의 강제 개종',aggression:.95},
] as const;
export const additionalFactions=[
 {name:'우마르 고왕국',short:'우마르',race:12,gov:1,color:'#aaa5d4',home:7,personality:'거인의 위험한 화평',aggression:.25},
 {name:'미르 용제국',short:'미르',race:13,gov:1,color:'#ec998d',home:25,personality:'잠든 용의 격노',aggression:.9},
 {name:'자유 항성 약탈단',short:'우주해적',race:14,gov:5,color:'#e7a181',home:17,personality:'약탈과 자유 항해',aggression:.8},
];
export const threats=[
 {name:'잿빛 해적 편대',kind:'우주해적',hp:85,power:19,reward:650,alloy:12,weakness:0,desc:'민간 수송선을 노리는 개조 초계정.'},
 {name:'붉은 해골 약탈함',kind:'우주해적',hp:220,power:52,reward:1700,alloy:35,weakness:1,desc:'두꺼운 장갑 뒤에 숨은 해적 기함.'},
 {name:'공허 가오리',kind:'괴생명체',hp:400,power:90,reward:3400,alloy:70,weakness:2,desc:'항성풍을 먹으며 우주선을 사냥한다.'},
 {name:'갑각 레비아탄',kind:'거대 생명체',hp:850,power:220,reward:8000,alloy:180,weakness:0,desc:'소행성 크기의 외골격을 가진 포식자.'},
 {name:'나노 포식 구름',kind:'기계 재앙',hp:1600,power:390,reward:16000,alloy:400,weakness:1,desc:'금속과 생명 모두를 분해하는 군집.'},
 {name:'태고의 성해룡',kind:'성계 수호자',hp:3100,power:770,reward:38000,alloy:900,weakness:2,desc:'빛을 삼키며 은하 외곽을 떠도는 고대 생물.'},
] as const;
export const weaponTypes=['집속 레이저','운동 에너지포','유도 어뢰'];
export const researchBranches=[
 {name:'성간 추진',desc:'항속거리·속도 +10%/단계, 상위 함선 해금',key:'nav'},
 {name:'함대 병기',desc:'화력 +18%/단계, 상위 군함 해금',key:'arms'},
 {name:'행성 산업',desc:'행성 세입·합금 +15%/단계',key:'industry'},
 {name:'성간 행정',desc:'영향력 +20%/단계, 행성 방어 +10%/단계',key:'society'},
 {name:'차원 물리',desc:'연구 생산 +15%/단계, 슈퍼무기 해금',key:'physics'},
] as const;
export type Tech=typeof researchBranches[number]['key'];
export const buildings=[
 {name:'우주항',desc:'함선 건조·수리·보급 / 단계당 세입 +18/일',key:'port',cost:850,alloy:25},
 {name:'연구단지',desc:'기술 연구·연구 가속 / 단계당 연구 +6/일',key:'lab',cost:950,alloy:35},
 {name:'궤도 주조소',desc:'광물을 건조용 합금으로 제련 / 합금 +4/일',key:'forge',cost:1000,alloy:20},
 {name:'궤도 방어망',desc:'침공 자동 방어·주둔군 증원 / 방어력 +100',key:'shield',cost:1100,alloy:60},
 {name:'중앙 정부청사',desc:'통치 체제 개혁·행정 제도 발전·참모 배치',key:'government',cost:900,alloy:30},
 {name:'성간 교역소',desc:'6종 교역품 매매·시장 투자 / 세입 +12/일',key:'exchange',cost:700,alloy:20},
 {name:'행성 라운지',desc:'항해사·참모 고용 / 1시간마다 방문 인재 변경',key:'cantina',cost:650,alloy:15},
 {name:'행정 업무국',desc:'행정 업무 수행·보수 지급 / 영향력 +0.3/일',key:'office',cost:550,alloy:15},
 {name:'유적 탐사국',desc:'제독과 항해사의 탐사력·지식으로 유적 조사',key:'archive',cost:850,alloy:25},
] as const;
export type Building=typeof buildings[number]['key'];
export const anomalyGrades=[
 {name:'I · 행성 신호',scope:'행성',prob:.05,color:'#8ccaba',science:40,cost:250,reward:500,days:60},
 {name:'II · 행성 변이',scope:'행성',prob:.02,color:'#88c5e5',science:140,cost:700,reward:1600,days:75},
 {name:'III · 성계 교란',scope:'행성계',prob:.007,color:'#b9a4ed',science:420,cost:1800,reward:4200,days:90},
 {name:'IV · 성역 재난',scope:'사분면',prob:.002,color:'#eeb877',science:1100,cost:4800,reward:12000,days:110},
 {name:'V · 은하 위기',scope:'은하 전체',prob:.0005,color:'#f58595',science:3500,cost:14000,reward:42000,days:140},
] as const;
const anomalyNames=[
 ['잊힌 탐사선의 신호','유리 사막의 노래','얼음 아래의 도서관','공명하는 수정 숲','기이한 지하 미생물'],
 ['거꾸로 흐르는 시간','의식 있는 대양','기억을 먹는 안개','깨어난 생체 유적','사라지는 도시의 밤'],
 ['항성을 감싼 중력 고리','위상 폭풍의 전선','잠든 관문이 열린 날','붉게 변한 이중성','무한 반복 신호'],
 ['사분면의 검은 장막','초신성 연쇄 반응','별들을 잇는 균사체','차원을 가르는 단층','침묵한 항법 비콘'],
 ['은하를 삼키는 균열','대수확자의 귀환','진공 붕괴의 씨앗','고대 기계신의 각성','성간 포식의 대홍수'],
];
const anomalyDescs=[
 ['먼지 속에서 오래된 인간 언어가 들려온다.','밤이 되면 유리 모래가 일정한 간격으로 울린다.','빙하 아래에서 손상되지 않은 기록 장치를 발견했다.','결정마다 서로 다른 하늘을 비추고 있다.','광물이 스스로 분열하고 성장한다.'],
 ['지표의 일부에서 시계가 과거를 향해 움직인다.','행성의 바다가 방문자의 질문에 파도로 답한다.','수도 외곽 주민들의 기억이 사라지고 있다.','묻혀 있던 구조물이 살아 있는 장기를 드러냈다.','궤도에서 내려다본 도시가 주기적으로 사라진다.'],
 ['항성 궤도 전체의 중력 상수가 달라지고 있다.','폭풍이 성계 안의 통신과 생산 시설을 교란한다.','관문 너머에서 출처를 알 수 없는 에너지가 유입된다.','주성의 스펙트럼 변화가 식민지 환경을 흔든다.','성계 전체가 같은 신호를 반복 수신한다.'],
 ['사분면의 빛이 점차 줄고 항로가 불안정해진다.','하나의 폭발이 이웃 항성을 불안정하게 만든다.','행성 사이에 살아 있는 유기물 연결망이 나타났다.','현실의 틈이 성역 전체로 확대되고 있다.','수십 개 성계가 동시에 항법 신호를 잃었다.'],
 ['현실 바깥의 공간이 은하를 향해 밀려온다.','오래된 수확 함대가 모든 문명을 자원으로 분류했다.','진공의 상태가 바뀌며 모든 항성이 위협받고 있다.','은하 곳곳의 유물이 하나의 지성으로 연결된다.','항성 사이를 가득 채운 생체 파도가 다가온다.'],
];
export const anomalies=anomalyNames.flatMap((names,grade)=>names.map((name,n)=>({name,grade,desc:anomalyDescs[grade][n]})));
export const superweapons=[
 {name:'항성 창',tag:'궤도 공성 무기',desc:'해적·괴생명체를 제거하거나 적 행성의 지배권과 방어망을 붕괴시킨다. 모든 세력 호감도 −20.',cost:35000,alloy:1200,science:1000,rank:2,arms:3,physics:3,charge:30},
 {name:'행성 조율기',tag:'행성 변환 장치',desc:'지배 행성 개발도 +2, 안정도 100, 온대 행성으로 전환. 현지 I~III급 이상현상을 제거한다.',cost:22000,alloy:800,science:650,rank:1,arms:0,physics:2,charge:20},
 {name:'차원 봉합기',tag:'은하 위기 대응 무기',desc:'선택한 IV~V급 이상현상을 완전히 소거하고 위기 해결 보상을 획득한다.',cost:65000,alloy:2400,science:4500,rank:3,arms:2,physics:4,charge:40},
] as const;
export const ranks=[{name:'개척 선단',planets:1,systems:0},{name:'행성 국가',planets:3,systems:0},{name:'성계 연합',planets:9,systems:2},{name:'성간 제국',planets:18,systems:4},{name:'은하 제국',planets:96,systems:18}];
