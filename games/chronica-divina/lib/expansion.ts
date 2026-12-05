import {species} from './cosmos';

export const MAX_FLEETS=10;
export const MAX_SHIPS=10;
export const gatePlanets=[0,15*3,16*3,31*3,32*3,47*3,48*3,63*3];
export const homePlanets=[0,48,96,144];
export const origins=['테라 연방','왕관 개척령','황혼 자치령','공허 변경령'];
export const facilityPositions=[[21,69],[63,33],[83,60],[48,17],[43,47],[65,76],[22,39],[40,80],[79,34]];
export const biomeExport=[0,1,2,3,4,5,1,0];
const names=[['에이드리언 콜','엘레나 워드'],['하르온','루세아'],['바르둔','케르다'],['에리안','실비엘'],['길잡이 촉수','기억 중추'],['AX-17','LYRA-9'],['나스카','카즈야'],['에노시온','이루메아'],['공허 발톱','균열 심장'],['브란 돌손','프레이야'],['사르칸','이실라'],['오닉시스','루미나'],['트라톤 국왕','이니그마 여왕'],['이졸데 여제','카리우스 섭정']];
// Append new human personnel after the original 28 IDs so existing hires keep their identity.
// Appearance is portrait metadata only; abilities belong to each individual's training.
export const humanOfficers=[
 {id:28,name:'이준서',race:0,portrait:28,appearance:'east-asian',role:'navigator' as const,exploration:68,knowledge:48,command:42,administration:35,cost:1350,desc:'항성 관측과 정밀 항법을 익힌 인간 항해사. 미확인 항로의 안전한 진입점을 찾는다.'},
 {id:29,name:'윤서진',race:0,portrait:29,appearance:'east-asian',role:'advisor' as const,exploration:38,knowledge:62,command:58,administration:66,cost:1400,desc:'개척 행성의 보급과 민정을 담당해 온 인간 참모. 혼란스러운 거점의 행정망을 정비한다.'},
 {id:30,name:'마야 브룩스',race:0,portrait:30,appearance:'black',role:'navigator' as const,exploration:61,knowledge:54,command:53,administration:31,cost:1400,desc:'장거리 수색 임무를 수행해 온 인간 항해사. 위험한 성역에서도 탐사대의 귀환 항로를 확보한다.'},
 {id:31,name:'줄리언 리드',race:0,portrait:31,appearance:'black',role:'advisor' as const,exploration:32,knowledge:55,command:69,administration:61,cost:1450,desc:'궤도 방어군에서 복무한 인간 참모. 행성 방위와 보급 체계를 함께 조율한다.'},
 {id:32,name:'마테오 바르가스',race:0,portrait:32,appearance:'latino',role:'navigator' as const,exploration:57,knowledge:65,command:46,administration:30,cost:1400,desc:'성간 지도를 제작하던 인간 항해사. 유적의 좌표와 항성 신호를 해독한다.'},
 {id:33,name:'루시아 모랄레스',race:0,portrait:33,appearance:'latina',role:'advisor' as const,exploration:34,knowledge:60,command:54,administration:70,cost:1500,desc:'여러 개척 도시를 연결한 인간 행정 참모. 거점의 생산과 물자 배분을 개선한다.'},
];
export const legacyHumanNames:Record<string,string>={'강도윤':'에이드리언 콜','한서윤':'엘레나 워드'};
// New identities are appended; existing portraits, hires and assignments keep their IDs.
export const kingdomOfficers=[
 {id:34,name:'바르카엘',race:8,portrait:34,leader:true,form:'humanoid',role:'navigator' as const,exploration:72,knowledge:60,command:88,administration:42,cost:2200,desc:'잿빛 붉은 피부와 굽은 뿔을 지닌 인간형 악마 군주. 균열 항로와 선봉 함대를 지휘한다.'},
 {id:35,name:'네리사',race:8,portrait:35,leader:true,form:'humanoid',role:'advisor' as const,exploration:42,knowledge:78,command:84,administration:76,cost:2250,desc:'자줏빛 피부의 인간형 악마 여군주. 암흑신정의 군정과 궤도 방어를 통솔한다.'},
 {id:36,name:'세라벨',race:8,portrait:36,leader:true,form:'elven',role:'navigator' as const,exploration:82,knowledge:86,command:62,administration:48,cost:2200,desc:'은발과 긴 귀, 작은 뿔을 지닌 아름다운 여성형 악마. 엘프를 닮은 외형으로 성간 균열을 읽는다.'},
 {id:37,name:'아르베인',race:8,portrait:37,leader:true,form:'elven',role:'advisor' as const,exploration:48,knowledge:88,command:72,administration:86,cost:2300,desc:'검은 장발과 금빛 눈의 미려한 남성형 악마. 엘프를 닮은 귀와 뿔을 지녔으며 신정의 지식과 의식을 관장한다.'},
 {id:38,name:'드라센',race:8,portrait:38,leader:false,form:'humanoid',role:'navigator' as const,exploration:86,knowledge:65,command:70,administration:38,cost:2050,desc:'각진 뿔을 지닌 인간형 악마 항해사. 고대 관문과 불안정한 항로의 통과 지점을 찾는다.'},
 {id:39,name:'벨리시아',race:8,portrait:39,leader:false,form:'elven',role:'advisor' as const,exploration:40,knowledge:82,command:66,administration:90,cost:2150,desc:'붉은 머리와 긴 귀를 지닌 여성형 악마 참모. 암흑신정의 보급망과 행성 행정을 관리한다.'},
];
export type Officer={id:number;name:string;race:number;portrait:number;role:'navigator'|'advisor';exploration:number;knowledge:number;command:number;administration:number;cost:number;desc:string;leader?:boolean;heritage?:number;ancestry?:number;appearance?:string;form?:string};
export const officers:Officer[]=[...names.flatMap((pair,race)=>pair.map((name,n)=>({id:race*2+n,name,race,portrait:race*2+n,role:n===0?'navigator' as const:'advisor' as const,exploration:race===6?(n===0?88:76):45+(race*7+n*11)%40,knowledge:race===5?100:race===3?95:race===6?50:42+(race*13+n*17)%45,command:race===4?35:race===6?(n===0?85:98):race>=12?95:40+(race*9+n*23)%45,administration:race===6?(n===0?95:58):45+(race*11+n*19)%40,cost:1100+race*95+n*200,desc:race===6?(n===0?'야민을 섬기는 지혜로운 남성 곰 인간 전사. 부족의 유대를 이끈다.':'호전적인 남성 호랑이 인간 전사. 뛰어난 주술과 개인 전투 능력을 지녔다.'):race===12?(n===0?'신들과 화평을 맺은 거인족 국왕.':'거인족의 오래된 지식과 왕국을 지키는 여왕.'):race===13?(n===0?'작은 이마 뿔 한 쌍의 헤테보잔 여성으로 변신한 용의 여제.':'작은 이마 뿔 한 쌍의 인간 남성으로 변신한 용의 섭정.'):race===4?(n===0?'촉수의 중력 감각으로 항로를 추적하는 비인간형 감각 개체.':'여러 개체의 기억과 명령을 저장하는 거대한 신경 중추.'):race===8?(n===0?'균열의 냄새를 쫓아 성간 공간을 가르는 다족 악마.':'암흑 파동으로 무리를 지휘하는 부유형 악마 중추.'):n===0?`${species[race].name} 출신 항해사. 항로 계산과 미지의 유적 탐사를 지원한다.`:`${species[race].name} 출신 참모. 행성 세입과 방어군 지휘를 개선한다.`}))),...humanOfficers,...kingdomOfficers];
const extraNames=[
 ['노아 스털링','아미나 오코예','한지우','이사벨 레예스'],['세르하','엘레온','아리엘라','루아네'],['고르단','우르가','마르툭','크라네'],['엘리산','루미에르','아르세나','벨리온'],['신경감시체','탐식중추','심공더듬이','기억융합체'],['OR-42','아르카 8','SIG-21','노에시스'],['늑대눈 라하','순록 티오','곰발 아누','호랑이 세카'],['레노아','오르쉐','미네온','아센'],['베르자크','셀리엔','카르나스','미리세'],['탄리크','아그니아','바르센','도르헬'],['실라칸','라샤르','드라시','카르센'],['백광핵','홍옥맥','청정핵','별의 결'],['하이로스','메리안','가르돈','에스미아'],['라드미르','실베나','아르카스','벨루아']
];
for(let race=0;race<14;race++)for(let n=0;n<4;n++){const id=officers.length;officers.push({id,name:extraNames[race][n],race,portrait:id,role:n%2?'advisor':'navigator',exploration:55+(race*7+n*11)%35,knowledge:race===5?98:race===6?45:60+(race+n*3)%31,command:race===4?35:60+(race*3+n*7)%36,administration:55+(race*11+n*13)%40,cost:1400+race*80+n*150,desc:race===4?'군체 중추의 지휘를 분담하는 비인간형 고등 개체.':species[race].name+'의 항로·행정 전문가. 독립된 훈련과 경력을 갖춘 인재.'});}
const leaderRows:[string,number,string][]=[
 ['제이미 코르비누스',0,'투박한 동양인 외모의 노련한 인간 지휘관.'],['뱅상 디토마소',0,'매끈한 미남으로 알려진 인간 지도자.'],['브랜든',0,'크라시아 공화국 헥터 군사령관. 적갈색 야전상의의 목깃을 세우며, 긴 마른 얼굴과 검은자위 속 황금빛 눈동자를 지녔다.'],['데카르',0,'고글을 착용한 날렵한 레오나드 왕국 왕자.'],['세위카를',3,'평범한 인간 남성처럼 보이는 엘다 지도자. 검은 코트 속에 고대 제국의 지식을 간직한다.'],['이세벨',8,'하얀 피부와 매혹적인 외모의 여성 요정족 악마. 시공의 여신.'],['제노아',8,'시공의 여신 이세벨의 연인인 아름다운 남성 요정족 악마.'],['란 에브',14,'잊혀진 몰락한 제국 황실의 유일한 황손. 인간 남성 해적 지도자.'],['사이린',14,'엘다 연합 출신 여성 요정 마법사이자 자유 선단 지도자.'],['빅토리아 애쉬포드',0,'원정의 생존을 이끌어 온 인간 여성 제독.'],['아엘도르',3,'소실된 고대 과학과 마법을 연구하는 엘다 원로.'],['벨카리아',8,'심홍빛 피부의 인간형 악마 군주. 차원 요새를 지휘한다.']
];
for(const [name,race,desc] of leaderRows){const id=officers.length;officers.push({id,name,race,portrait:id,leader:true,role:id%2?'advisor':'navigator',exploration:75+id%20,knowledge:75+id%22,command:80+id%18,administration:75+id%23,cost:3000,desc});}
// Undead ancestry describes appearance; all six retain race 11, their saved ID
// and skills. The staff mix tangible undead with incorporeal ghosts.
export const necronomianForms:Record<number,{ancestry:number;form:string;desc:string}>={
 22:{ancestry:11,form:'ghost',desc:'낡은 예복 속으로 흩날리는 남성형 영혼. 죽은 별의 항로를 인도하는 네크로노미언 지도자.'},
 23:{ancestry:11,form:'ghost',desc:'해진 예복을 두른 여성형 유령. 망령들의 기억을 모아 유령도시를 통치한다.'},
 84:{ancestry:0,form:'undead',desc:'인간 출신의 해골 항해사. 생전의 항법 복식을 걸치고 잊힌 항로를 추적한다.'},
 85:{ancestry:3,form:'ghost',desc:'엘다 출신의 반투명 여성 유령 참모. 긴 귀와 낡은 예복 사이로 영혼의 안개가 흐른다.'},
 86:{ancestry:10,form:'undead',desc:'카카루쿠 출신의 되살아난 파충류 항해사. 낡은 장비와 손상된 비늘에 기이한 에너지가 스민다.'},
 87:{ancestry:13,form:'ghost',desc:'미르 출신의 유령 참모. 이마의 작은 뿔 한 쌍과 해진 복식을 남긴 채 혼령으로 군정을 지휘한다.'},
};
for(const [id,identity] of Object.entries(necronomianForms))Object.assign(officers[+id],identity);
for(const id of [14,15,68,69,70,71])officers[id].appearance='blue-grey-irkein';
// Pirate identities inherit an allowed portrait and biology, while belonging to the pirate polity.
for(const o of [...officers].filter(o=>![4,8,12,14].includes(o.race)&&(o.id<28||o.id>=40&&o.id<96))){const id=officers.length;officers.push({...o,id,race:14,heritage:o.race,name:o.name+' · 자유 선단',leader:o.id<28,desc:species[o.race].name+' 출신 우주해적. '+o.desc});}
// Stable identities; only appearance and portraits are revised. Four of six nonleader Kingdom staff are monstrous.
for(const id of [38,72,74,75]){officers[id].form='monstrous';officers[id].desc=({38:'여러 감각안을 지닌 길쭉한 키틴질 괴물 악마 항해사. 생체 금속 항법 기관으로 균열 항로를 읽는다.',72:'거대한 뿔과 기계 척추를 지닌 포식성 괴물 악마. 지옥 군세의 진로를 계산한다.',74:'황동 기계와 융합된 부유형 안구 악마. 암흑 항로의 흐름을 감지한다.',75:'검은 기계 갑각과 여러 턱을 지닌 곤충형 악마 참모. 군정과 보급을 조율한다.'} as Record<number,string>)[id];}
for(const id of [8,9,56,57,58,59])officers[id].form='colonial-filter-feeder';
officers[16].form='humanoid';
officers[16].desc='잿빛 붉은 피부와 검은 뿔을 지닌 인간형 악마 지휘관. 균열 항로와 선봉 함대의 진군을 이끈다.';
officers[17].form='humanoid';
officers[17].desc='창백한 자줏빛 피부와 은빛 머리의 인간형 악마 지휘관. 냉철한 전략으로 군정과 궤도 방어를 통솔한다.';
export const isLeader=(id:number)=>id<28||!!officers[id]?.leader;
export const admiralCandidates=(race:number)=>officers.filter(o=>o.race===race&&isLeader(o.id));
export const admiralStats=(id:number)=>officers[id]?.role==='navigator'?{exploration:80,knowledge:55}:{exploration:55,knowledge:80};
export const ruins=[
 {name:'침묵의 모노리스',desc:'진공 속에서 노래하는 거석. 표면의 좌표는 아직 태어나지 않은 별들을 가리킨다.',difficulty:0,science:160,credits:600},
 {name:'닫힌 태양의 정원',desc:'항성을 감싼 다이슨 구조체 내부. 빛이 닿지 않는 대륙에 정체불명의 정원이 남아 있다.',difficulty:4,science:620,credits:2100},
 {name:'세대선 에테르',desc:'승무원들이 사라진 채 수천 년을 항해한 방주. 마지막 선장의 기록은 내일 날짜로 끝난다.',difficulty:1,science:230,credits:900},
 {name:'되감기는 회랑',desc:'중력과 시간의 방향이 방마다 다른 유적. 탐사대는 자신의 발자국을 앞에서 발견한다.',difficulty:5,science:800,credits:2800},
 {name:'심해 기억 도서관',desc:'대양 아래 잠긴 결정 기록고. 물결마다 멸망한 문명의 기억이 재생된다.',difficulty:2,science:350,credits:1300},
 {name:'닫힌 지평선',desc:'은하 바깥의 좌표를 가리키는 거대한 관문. 이쪽에서 보내지 않은 응답 신호가 돌아온다.',difficulty:3,science:460,credits:1700},
];
export const racialWeapons=[
 {name:'열핵 성간 탄두',tag:'인간 · 핵무기',effect:'nuclear',desc:'핵탄두로 적 궤도 전력을 제거하고 주둔군·개발도를 파괴한다.'},
 {name:'신성 심판광',tag:'헤테보잔 · 광휘 투사',effect:'radiance',desc:'심판광으로 적의 궤도 전력을 제거하고 I~III급 현상을 정화한다.'},
 {name:'행성 분쇄 포대',tag:'우주야만족 · 초중량 화포',effect:'kinetic',desc:'질량탄으로 적 함대를 제거하고 방어망과 주둔군을 무너뜨린다.'},
 {name:'에테르 에너지 폭풍',tag:'엘다 연합 · 에너지 폭풍',effect:'storm',desc:'에너지 폭풍으로 적 궤도 함대를 소거하고 방어망을 마비시킨다.'},
 {name:'행성 생체 폭격',tag:'카빌라 · 포자 강하',effect:'bio',desc:'생체 포자로 적 함대와 주둔군을 무력화하고 생체 물질을 합금으로 회수한다.'},
 {name:'이온 캐논',tag:'초신성 연맹 · 전자기 타격',effect:'ion',desc:'이온 포격으로 적 함대와 방어망을 소거한다. 도시 개발도는 보존된다.'},
 {name:'항성 추적탄 군집',tag:'브레나 · 정밀 추격',effect:'hunter',desc:'유도 군집탄으로 궤도 함대를 제거하고 현상금의 50%를 추가 회수한다.'},
 {name:'이르케인 공명파',tag:'이르케인 · 정신 파동',effect:'psionic',desc:'집단 정신 파동으로 적 함대와 주둔군을 붕괴시킨다.'},
 {name:'흑성 균열 파동',tag:'킹덤 선봉대 · 차원 침식',effect:'bio',desc:'차원 균열로 적 함대를 소거하고 주둔군을 침식한다. 잔해에서 합금 250 회수.'},
 {name:'중력 대장간',tag:'니다벨리르 · 중력 붕괴',effect:'kinetic',desc:'중력탄으로 적의 궤도 전력과 방어 구조를 분쇄한다.'},
 {name:'항성 플라스마 숨결',tag:'카카루쿠 · 플라스마',effect:'plasma',desc:'플라스마 구름으로 적 함대와 방어망을 녹이고 행성 안정도를 낮춘다.'},
 {name:'망령 공명포',tag:'네크로노미언 · 공명',effect:'resonance',desc:'공명파로 적 함대와 방어망을 분해하고 연구 자료 300을 회수한다.'},
 {name:'거신의 낙성추',tag:'우마르 · 거신 병기',effect:'kinetic',desc:'거인의 중력 병기가 적 방어망과 지각을 강타한다.'},
 {name:'용제의 성염',tag:'미르 · 성염',effect:'plasma',desc:'용의 압도적인 열과 마력을 응집해 적 방어망을 태운다.'},
 {name:'자유 선단 약탈 포격',tag:'우주해적 · 집중 포격',effect:'hunter',desc:'집중 포격으로 적 함대와 주둔군을 무력화하고 현상금을 더 회수한다.'},
] as const;
export const racialWeaponCost={cost:28000,alloy:900,science:800,rank:2,arms:3,physics:2,charge:25};

// Portrait city map: staggered small facility pins, with room for the caption.
export const mobileFacilityPositions=[[18,42],[51,32],[82,43],[50,53],[17,64],[82,65],[48,74],[22,86],[78,87]];
