import {EXTRA_CUP_RULES} from './extra-cup-rules';
export type CupRule={id:string;name:string;conf:string;size:number;kind:'league'|'groups'|'knockout'|'regional'|'pro';matches:number;legs:number;yearCycle?:number;first?:number;start:string;finish:string;source:string;note:string;national?:boolean;third?:number;thirdPlace?:boolean;last?:number;local?:boolean;groupSize?:number;skipQualification?:boolean;qualificationRequired?:boolean;ageLimit?:number;overAge?:number;rosterLimit?:number;allocation?:Record<string,number>;hosts?:string[]};
export const CUP_RULES:CupRule[]=[
 ...EXTRA_CUP_RULES,
 {id:'eufc.masters',name:'EUFC 마스터스리그',conf:'EUFC',size:36,kind:'league',matches:8,legs:2,start:'09-08',finish:'06-05',source:'',note:'36팀 · 서로 다른 8팀과 경기 · 상위 8팀 16강 직행 · 9~24위 플레이오프 · 25~36위 탈락. 결승 단판, 원정 다득점 없음.'},
 {id:'eufc.continental',name:'EUFC 콘티넨털리그',conf:'EUFC',size:36,kind:'league',matches:8,legs:2,start:'09-16',finish:'05-26',source:'',note:'36팀 · 8경기 · 상위 8팀 직행, 9~24위 플레이오프. 리그 페이즈 탈락 팀의 하위 대회 이동 없음.'},
 {id:'eufc.frontier',name:'EUFC 프런티어리그',conf:'EUFC',size:36,kind:'league',matches:6,legs:2,start:'10-15',finish:'06-02',source:'',note:'36팀 · 서로 다른 6팀과 경기 · 상위 8팀 직행, 9~24위 플레이오프. 16강 이후 홈·원정, 결승 단판.'},
 {id:'safc.sun',name:'코파 델 솔',conf:'SAFC',size:32,kind:'groups',matches:6,legs:2,start:'04-07',finish:'11-28',source:'',note:'32팀 · 8개 조 홈·원정 · 조별 상위 2팀 16강. 3위는 코파 델 마르 플레이오프로 이동. 결승 단판.'},
 {id:'safc.sea',name:'코파 델 마르',conf:'SAFC',size:32,kind:'groups',matches:6,legs:2,start:'04-08',finish:'11-21',source:'',note:'8개 조 · 조 1위 16강 직행. 조 2위와 코파 델 솔 3위가 홈·원정 플레이오프. 결승 단판.'},
 {id:'asfc.masters_elite',name:'ASFC 마스터스리그 엘리트',conf:'ASFC',size:32,kind:'regional',matches:8,legs:2,start:'09-15',finish:'04-30',source:'',note:'2026/27 확대: 동·서 각 16팀 · 지역 내 8경기(홈4/원정4) · 각 상위 8팀 16강. 16강 홈·원정, 8강부터 집중 단판. 동일 협회 조별 맞대결 제외.'},
 {id:'asfc.masters_two',name:'ASFC 마스터스리그 투',conf:'ASFC',size:32,kind:'groups',matches:6,legs:2,start:'09-16',finish:'05-16',source:'',note:'동·서 4개 조씩, 32팀 · 조별 홈·원정 상위 2팀 16강. 결승 전까지 동·서 지역 유지, 결승 단판.'},
 {id:'asfc.challenge',name:'ASFC 챌린지리그',conf:'ASFC',size:20,kind:'groups',matches:3,legs:2,start:'10-27',finish:'05-08',source:'',note:'20팀 · 서부 3개 조, 동부 2개 조 집중 개최. 서부 조 1위와 최상위 2위, 동부 조 상위 2팀이 8강. 결승 단판.'},
 {id:'affc.masters',name:'AFFC 마스터스리그',conf:'AFFC',size:16,kind:'groups',matches:6,legs:2,start:'11-20',finish:'05-30',source:'',note:'16팀 · 4개 조 홈·원정 · 상위 2팀 8강. 8강부터 결승까지 홈·원정.'},
 {id:'affc.continental',name:'AFFC 콘티넨털컵',conf:'AFFC',size:16,kind:'groups',matches:6,legs:2,start:'11-22',finish:'05-23',source:'',note:'16팀 · 4개 조 홈·원정 · 상위 2팀 8강. 결승까지 홈·원정.'},
 {id:'nafc.masters',name:'NAFC 마스터스컵',conf:'NAFC',size:27,kind:'knockout',matches:0,legs:2,start:'02-03',finish:'05-30',source:'',note:'27팀 · 5팀 16강 직행, 나머지 22팀 1라운드. 결승 전까지 홈·원정, 결승 단판. 중미컵 6장·카리브컵 3장 반영. 미수록 북미 하부리그 출전권과 중복 자격 승계는 수록 국내 성적으로 축약.'},
 {id:'ocfc.champions',name:'OCFC 마스터스리그',conf:'OCFC',size:8,kind:'groups',matches:3,legs:1,start:'05-10',finish:'05-24',source:'',note:'8팀 · 2개 조 단일 라운드 · 상위 2팀 준결승, 결승 단판.'},
 {id:'wfa.club_world',name:'WFA 클럽 세계선수권',conf:'WORLD',size:32,kind:'groups',matches:3,legs:1,yearCycle:4,first:2029,start:'06-15',finish:'07-13',source:'',note:'32팀 · 8개 조 상위 2팀 16강 · 단판 토너먼트 · 4년 주기. 차기 대회 세부 규정 확정 전에는 2025 방식과 대륙 배분을 적용.'},
 {id:'wfa.world',name:'WFA 세계선수권',conf:'WORLD',size:48,kind:'groups',matches:3,legs:1,yearCycle:4,first:2026,start:'06-11',finish:'07-19',national:true,third:8,thirdPlace:true,source:'',note:'48개국 · 12개 조 · 각 조 상위 2팀과 3위 상위 8팀 32강 · 연장·승부차기 · 3위 결정전.'},
 {id:'eufc.nations_cup',name:'EUFC 대륙선수권',conf:'EUFC',size:24,kind:'groups',matches:3,legs:1,yearCycle:4,first:2028,start:'06-09',finish:'07-09',national:true,third:4,source:'',note:'24개국 · 6개 조 · 상위 2팀과 3위 상위 4팀 16강. 2028 본선 6월 9일~7월 9일.'},
 {id:'asfc.nations_cup',name:'ASFC 대륙선수권',conf:'ASFC',size:24,kind:'groups',matches:3,legs:1,yearCycle:4,first:2027,start:'01-07',finish:'02-05',national:true,third:4,source:'',note:'24개국 · 6개 조 · 상위 2팀과 3위 상위 4팀 16강 · 단판 토너먼트.'},
 {id:'safc.nations_cup',name:'SAFC 대륙선수권',conf:'SAFC',size:16,kind:'groups',matches:3,legs:1,yearCycle:4,first:2028,start:'06-20',finish:'07-14',national:true,thirdPlace:true,source:'',note:'최종 확정된 2024 방식 적용: SAFC 10팀+초청 6팀 · 4개 조 상위 2팀 8강. 결승만 연장, 나머지 토너먼트 동점은 승부차기. 차기 개최·초청 구성은 게임 내 가정.'},
 {id:'affc.nations_cup',name:'AFFC 대륙선수권',conf:'AFFC',size:24,kind:'groups',matches:3,legs:1,yearCycle:4,first:2028,start:'06-15',finish:'07-15',national:true,third:4,thirdPlace:true,source:'',note:'24개국 · 6개 조 · 16강 · 3위 결정전. 2027 대회 후 2028부터 4년 주기, 미확정 개최일은 게임 일정.'},
 {id:'nafc.nations_cup',name:'NAFC 대륙선수권',conf:'NAFC',size:16,kind:'groups',matches:3,legs:1,yearCycle:2,first:2027,start:'06-19',finish:'07-11',national:true,source:'',note:'16개국 · 4개 조 상위 2팀 8강. 국가대항리그 A 8강 승자 4팀+B 조 1위 4팀+14팀 최종 예선 승자 7팀+2027 사우디 초청. 플레이인과 최종 예선은 홈·원정. 이후 초청 1장은 B 차순위에 배정하는 잠정 게임 규정.'},
 {id:'ocfc.nations',name:'OCFC 대륙선수권',conf:'OCFC',size:8,kind:'groups',matches:3,legs:1,yearCycle:4,first:2028,start:'06-15',finish:'06-30',national:true,thirdPlace:true,source:'',note:'8개국 · 2개 조 · 상위 2팀 준결승, 결승 및 3위 결정전.'},
];
export const cupRule=(id:string)=>CUP_RULES.find(c=>c.id===id);
export const ENTRY_NOTE='첫 시즌 확정 본선과 대진은 유지합니다. 이후 클럽 예선과 국가대표 지역 예선을 경기로 진행하며, 국내 성적·최근 5시즌 커리어 계수·게임 내 자격 심사로 출전권을 배정합니다. 미수록 하부 예선·법적 심사·일부 추첨과 등록 예외는 게임용 규칙으로 조정합니다.';
