import type {CupRule} from './cup-rules';
export const COMPETITION_REVISION='competitions-2026-10-v1';
export const ASIAN_GAMES_GROUPS=['JPN THA KGZ HKG','CHN UAE IRN PRK','VIE UZB PHI KUW','KORS KSA QAT'].map(s=>s.split(' ').map(c=>'NT:'+c));
export const EXTRA_CUP_RULES:CupRule[]=[
 {id:'affc.nations_cup.2027',name:'AFFC 대륙선수권 2027',conf:'AFFC',size:24,kind:'groups',matches:3,legs:1,yearCycle:1,first:2027,last:2027,start:'06-19',finish:'07-17',national:true,third:4,thirdPlace:true,source:'',note:'2027 동아프리카 대회 · 24팀 · 6개 조 · 16강. 2028 대회와 별도로 진행합니다. 첫 시즌 참가국은 게임 내 대표팀 전력으로 배정합니다.'},
 {id:'asian.games',name:'범아시아 대회 남자축구',conf:'ASFC',size:15,kind:'groups',matches:3,legs:1,yearCycle:4,first:2026,start:'09-15',finish:'10-03',national:true,thirdPlace:true,skipQualification:true,ageLimit:23,overAge:3,rosterLimit:23,source:'',note:'15팀·4개 조 · 상위 2팀 8강 · U23+와일드카드 3명 · 명단 23명. 참가국·개최일은 게임 일정입니다.'},
 {id:'americas.games',name:'범아메리카 대회 남자축구',conf:'AMERICAS',size:8,kind:'groups',matches:3,legs:1,yearCycle:4,first:2027,start:'07-25',finish:'08-06',national:true,thirdPlace:true,qualificationRequired:true,ageLimit:23,overAge:3,rosterLimit:18,allocation:{NAFC:4,SAFC:3},hosts:['PER'],source:'',note:'2027 · 8팀·2개 조·준결승·메달전. U23+3명·18명 명단과 대륙별 예선은 직전 대회에 기초한 게임용 잠정 규정입니다.'},
 {id:'wfa.globalGames',name:'글로벌 게임즈 남자축구',conf:'WORLD',size:12,kind:'groups',matches:3,legs:1,yearCycle:4,first:2028,start:'07-10',finish:'07-28',national:true,third:2,thirdPlace:true,qualificationRequired:true,ageLimit:23,overAge:3,rosterLimit:18,allocation:{EUFC:3,ASFC:2,AFFC:2,SAFC:2,NAFC:1,OCFC:1},hosts:['USA'],source:'',note:'남자 12팀 · 대륙 배분·개최국 출전권·경기일은 게임 설정. 3개 조 상위 2팀+3위 상위 2팀, U23+3명·18명 명단·연령별 통합 예선은 게임용 규정입니다. 이후 개최국은 미국을 유지하는 잠정 설정입니다.'},
 {id:'nafc.central',name:'NAFC 중미컵',conf:'NAFC',size:20,kind:'groups',matches:4,legs:2,groupSize:5,start:'07-28',finish:'12-03',local:true,source:'',note:'20팀·5팀씩 4개 조 · 4경기(홈2/원정2) · 8강부터 홈·원정. 4강 4팀+8강 탈락팀 플레이인 승자 2팀이 다음 챔피언스컵 진출. 미수록 국내 예선은 생략하고 수록 참가 구단을 유지합니다.'},
 {id:'nafc.caribbean',name:'NAFC 카리브컵',conf:'NAFC',size:10,kind:'groups',matches:4,legs:2,groupSize:5,start:'08-04',finish:'12-05',thirdPlace:true,local:true,source:'',note:'10팀·5팀씩 2개 조 · 4경기(홈2/원정2) · 준결승·결승·3위전 홈·원정. 상위 3팀이 다음 챔피언스컵 진출. CFU 클럽 실드·미수록 국내 예선은 생략하고 수록 참가 구단을 유지합니다.'},
 {id:'ocfc.pro',name:'OCFC 프로리그',conf:'OCFC',size:8,kind:'pro',matches:14,legs:1,start:'01-17',finish:'05-24',local:true,source:'',note:'8팀·14경기 후 상하위 4팀 스플릿. 상위조 1~3위 준결승, 상위조 4위와 하위조 1위 플레이오프. 준결승·결승 단판. 우승은 인터컨티넨털컵·클럽세계선수권 출전권에 반영. 상세 순회 개최일은 게임 일정입니다.'}
];
export const PLANNED_NATIONS=[
 {id:'asfc.nations.planned',name:'ASFC 국가대항리그',source:''},
 {id:'affc.nations.planned',name:'AFFC 국가대항리그',source:''}
];
export const plannedCup=(id:string)=>{const r=PLANNED_NATIONS.find(r=>r.id===id);return r?{...r,note:'창설 예정 · 규정 확정 대기. 참가국·방식·개최 일정이 정해지지 않아 경기를 생성하지 않습니다.'}:undefined;};
