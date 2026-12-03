import type {Building} from './cosmos';
import type {Hull} from './ships';

export const newBiomes=[
 {name:'정기의 숲',color:'#97eec7',races:[1,3],desc:'수백 미터의 세계수가 하늘까지 뻗은 정기의 숲. 공명 종족에게 도시·병력·함대 +30%, 생산 +35%. 다른 종족은 추출 +80%, 도시·병력 −35%; 함대 변화 없음.'},
 {name:'신들의 무덤',color:'#b48ac8',races:[8],desc:'화강암과 흑요석의 거대 피라미드에 고대신들이 봉인된 행성. 킹덤의 도시·병력·함대 +30%, 생산 +35%. 다른 종족은 추출 +80%, 도시·병력 −35%; 함대 변화 없음.'},
 {name:'버려진 이동식 우주 거주지',color:'#93bacc',races:[5],desc:'정지한 이동 거주지의 기계망. 초신성 연맹 도시·병력·함대 +25%, 자원 +30%.'},
 {name:'고대 몰락한 제국 유적 행성',color:'#c0aa8c',races:[12,13],desc:'황무지에 파괴된 도시와 신전들이 흩어져 있다. 우마르·미르 도시·병력·함대 +25%, 자원 +30%.'},
 {name:'광산 행성',color:'#b7a497',races:[0],desc:'인류가 지배하면 합금 생산만 +45%.'},
 {name:'비옥한 행성',color:'#b6d995',races:[0],desc:'인류가 지배하면 식량 교역품 생산량만 +50%.'},
 {name:'공업 행성',color:'#d6ae82',races:[0],desc:'인류 도시·병력·함대 +20%, 자원 +25%.'},
];
export const facilityNames:Record<number,Partial<Record<Building,string>>>={
 4:{cantina:'고급 부화장',lab:'변이 진화체',archive:'유적 잠식',office:'복합 신경망',government:'군체 의식 집합체',forge:'진화 군락지',shield:'생체 방어망',port:'상륙 둥지',exchange:'자원 추출 군체'},
 8:{government:'판데모니움',office:'혼돈의 성채',forge:'지옥 대장간',archive:'신들의 무덤',cantina:'초공간 차원 관문',exchange:'조공품 기지',lab:'기술 이단의 첨탑',shield:'귀신들린 공중포대'},
 2:{cantina:'선술집 및 여관',government:'부족 연맹 의회',lab:'주술사 마을',forge:'대장간',office:'세계수 궁정',archive:'정령의 성소'},
 6:{cantina:'선술집 및 여관',government:'부족 연맹 의회',lab:'주술사 마을',forge:'대장간',office:'세계수 궁정',archive:'정령의 성소'},
 // Azure Voyage's actual port-facility names, matched to the services here.
 10:{port:'출항소',lab:'도서관',forge:'조선소',shield:'조합',government:'왕궁',exchange:'교역소',cantina:'여관·선술집',office:'공관',archive:'유적'},
 1:{government:'은빛 전당',cantina:'조화의 연회장',lab:'지혜의 도서관',office:'영광의 탑',forge:'강인함의 요새',exchange:'부유의 광장',archive:'기억의 낙원',shield:'성스러운 결계'},
 3:{government:'은빛 전당',cantina:'조화의 연회장',lab:'지혜의 도서관',office:'영광의 탑',forge:'강인함의 요새',exchange:'부유의 광장',archive:'기억의 낙원',shield:'성스러운 결계'},
};
facilityNames[11]=facilityNames[8];
export const cityArt=(race:number)=>race===4?0:[8,11].includes(race)?1:[2,6,10].includes(race)?2:[1,3].includes(race)?3:-1;
export const troopTypes=[
 {key:'infantry',name:'보병부대',count:100,power:45,cost:450,alloy:35,cap:20,desc:'다수의 일반 보병으로 방어선을 유지합니다.'},
 {key:'elite',name:'중장갑 특수부대',count:12,power:125,cost:1500,alloy:120,cap:8,desc:'밀폐 강화복과 중화기를 갖춘 최정예 궤도 강하병.'},
 {key:'armor',name:'기갑·포병부대',count:8,power:240,cost:2800,alloy:220,cap:6,desc:'소수의 중전차와 장거리 포대로 강습을 저지합니다.'},
 {key:'air',name:'지상 공군',count:4,power:400,cost:4600,alloy:360,cap:4,desc:'행성 대기권의 정밀 타격·요격 비행단.'},
] as const;
export type TroopKey=typeof troopTypes[number]['key'];
export const troopDescriptions:Record<number,Partial<Record<TroopKey,string>>>={
 10:{armor:'등에 투석기를 장착한 각룡류가 행성 방어선을 지킵니다.',air:'배에 폭탄을 매단 거대 익룡류가 상공에서 강습을 저지합니다.'},
 11:{armor:'낡은 기갑·포병 장비에서 망령의 에너지가 흘러나옵니다.',air:'유령 에너지로 움직이는 낡은 항공 전력이 대기권을 지킵니다.'},
 13:{armor:'거대한 뱀 형태의 괴물이 지상 강습군을 압도합니다.',air:'날개와 뒷다리 한 쌍만 가진 와이번이 대기권을 방어합니다.'},
};
export const troopDescription=(race:number,key:TroopKey)=>troopDescriptions[race]?.[key]??troopTypes.find(t=>t.key===key)!.desc;
export const orbitalWeapons=[
 {key:'laser',name:'레이저 포대',power:130,bonus:.35,desc:'정밀 광선으로 전투기·폭격기에 대응합니다. 해당 함종 비율에 따라 전력 최대 +35%.'},
 {key:'missile',name:'유도 미사일 포대',power:145,bonus:.25,desc:'추적 탄두로 우주함선을 타격합니다. 해당 함종 비율에 따라 전력 최대 +25%.'},
 {key:'sonic',name:'공명 음파 포대',power:125,bonus:.4,desc:'공명장으로 방어막을 교란합니다. 방어막 부품 장착함 비율에 따라 전력 최대 +40%.'},
 {key:'kinetic',name:'중장거리 함포',power:165,bonus:.3,desc:'중량 포탄으로 수송선·이동 요새를 저지합니다. 해당 함종 비율에 따라 전력 최대 +30%.'},
] as const;
export type OrbitalWeapon=typeof orbitalWeapons[number]['key'];
export type OrbitalBattery={weapon:OrbitalWeapon;level:number};
export const orbitalBatteryCost=(level:number,switching=false)=>switching
 ?{credits:300+150*level,alloy:25*level,science:15*level}
 :{credits:Math.round(900*level**1.5),alloy:90*level,science:45*level};
export const moduleTypes=[
 {key:'weapon',name:'공격 무기',desc:'단계당 화력 +8%'},
 {key:'shield',name:'방어막',desc:'단계당 선체 +6%'},
 {key:'armor',name:'추가 장갑',desc:'단계당 선체 +4%, 장갑 +1'},
 {key:'engine',name:'추진 장치',desc:'단계당 속도·항속거리 +5%'},
 {key:'warp',name:'단거리 워프 엔진',desc:'단계당 도약 거리 +3광년 · 재사용 20일'},
 {key:'special',name:'요새 특수 무기',desc:'동시 요격 · 광역 포격 · 아군 방벽 · 적 마비 · 재사용 25일'},
] as const;
export type ModuleKey=typeof moduleTypes[number]['key'];
export type Gear={key:ModuleKey;level:number};
export function moduleSlots(h:Hull):ModuleKey[]{return h.category==='fortress'?['weapon','shield','armor','special','warp']:['fighter','bomber'].includes(h.category)?['weapon','shield','armor','engine']:['weapon','shield','armor','engine','warp'];}
export const moduleCost=(level:number)=>({credits:Math.round(400*level**1.7),alloy:25*level,science:15*level});
export const investmentThresholds=[0,2000,6000,14000,30000,60000];
export const investmentTier=(total:number)=>Math.min(5,investmentThresholds.filter(n=>total>=n).length-1);
export const invasionTypes=[{name:'외우주 포식 군세',kind:'괴물',power:300},{name:'허공의 망자 함대',kind:'언데드',power:420},{name:'차원 악마 선봉군',kind:'악마',power:550}];
export const humanNationNames=['에바 제국','벨로키아 왕국','크라시아 공화국','오르도스 연방','카파시아 왕국','레오나드 왕국','집행 전단','자유의 아들들'];
export const eldaNationNames=['차원 의회','에트루리아 제국','가빈 신성 제국','원로원 직할령','헤테보잔 자치령','자유의 아들들','킹덤의 아이들'];
// Each featured name has 4 weights; each additional name has 1 weight.
export function generatedNationName(race:number,roll:number){const featured=race===0?humanNationNames:race===3?eldaNationNames:[],other=race===0?['항성 개척국','자유 행성 공동체','은하 자치연맹']:race===3?['별빛 계승국','고대 유산 의회','은빛 성간 연합']:[];const pool=[...featured.flatMap(n=>[n,n,n,n]),...other];return pool.length?pool[Math.min(pool.length-1,Math.floor(roll*pool.length))]:'';}

export function foundingNationName(race:number,roll:number){return generatedNationName(race,roll)||["테라 변경 공화국","아우렐리안 성약회","붉은 송곳니 군벌","엘다 유산 연합","카빌라 군체","제로 합의체","야민 부족 연맹","이르케인 원정단","킹덤 선봉대","니다벨리르 원정단","카카루쿠 원정단","네크로노미언 원정단","우마르 고왕국","미르 용제국","자유 항성 약탈단"][race]||"신성 원정단";}
