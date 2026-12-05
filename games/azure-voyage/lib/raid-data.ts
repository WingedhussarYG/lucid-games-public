// Boss IDs and loot names. Lore labels distinguish history, folklore, public-domain literature and this studio's own setting.
export type RaidBoss={id:string;name:string;captain:string;portName:string;point:[number,number];loot:string;description:string;kind:'역사'|'전설'|'소설'|'이스터에그';multiplier:number};
export const raidBosses:RaidBoss[]=[
 {id:'teach',name:'앤여왕의복수 호',captain:'에드워드 티치',portName:'찰스턴',point:[-79.1,32.7],loot:'티치의 보물상자',kind:'역사',multiplier:1,description:'검은 수염 티치는 프랑스 노예무역선 라 콩코르드를 빼앗아 기함으로 삼았습니다. 1718년 찰스턴을 봉쇄한 해적의 함선을 역사 기록에서 착안해 재구성했습니다.'},
 {id:'tew',name:'아미티 호',captain:'토머스 튜',portName:'토아마시나',point:[50.15,-18.15],loot:'튜의 비밀금고',kind:'역사',multiplier:1,description:'17세기 말 대서양에서 인도양으로 향하는 해적 항로를 개척한 토머스 튜. 작은 슬루프 아미티를 이끌고 홍해 교역선들을 노렸습니다.'},
 {id:'hornigold',name:'마리안느 호',captain:'벤자민 호니골드',portName:'나소',point:[-76.65,25.1],loot:'호니골드의 노획물',kind:'역사',multiplier:1,description:'바하마에서 활동한 해적 선장으로 티치의 초기 동료였습니다. 훗날 사면을 받아 해적 사냥꾼이 되었습니다. 함선 모습과 무장은 게임용 재구성입니다.'},
 {id:'bellamy',name:'위다 호',captain:'새뮤얼 벨라미',portName:'보스턴',point:[-69.7,41.4],loot:'벨라미의 약탈 귀금속',kind:'역사',multiplier:1,description:'검은 샘 벨라미가 나포한 위다는 1717년 케이프코드 근해에서 침몰했습니다. 수중 발굴로 발견된 해적선 유물과 당대 범선에서 디자인을 착안했습니다.'},
 {id:'vane',name:'레인저 호',captain:'찰스 베인',portName:'산티아고데쿠바',point:[-75.82,19.3],loot:'베인의 금화 꾸러미',kind:'역사',multiplier:1,description:'사면을 거부하고 카리브해에서 활동한 해적 선장. 빠른 범선을 몰아 상선을 공격하던 베인의 레인저를 재해석했습니다.'},
 {id:'flint',name:'월러스 호',captain:'플린트 선장',portName:'베라크루스',point:[-95.25,19.17],loot:'보물섬에서 가져온 비밀들',kind:'소설',multiplier:1,description:'로버트 루이스 스티븐슨의 소설 『보물섬』(1883)에 나오는 가상의 해적 선장 플린트. 원작은 저작권이 만료된 공유 저작물이며, 월러스 호와 보물의 흔적은 원작에서 인용해 게임용으로 재구성했습니다.'},
 {id:'jones',name:'데비 존스의 유령선',captain:'데비 존스',portName:'말레',point:[73.5,3.25],loot:'데비 존스 로커',kind:'전설',multiplier:1,description:'데비 존스는 18세기 뱃사람들의 전승에서 바다 밑 죽음의 세계를 가리키던 이름으로, 공유 전승입니다. 썩어 가는 인간 선장과 유령선은 이 게임의 독자 해석이며 어떤 영화 속 인물과도 관계가 없습니다.'},
 {id:'hayreddin',name:'바르바리 기함',captain:'하이르 앗 딘',portName:'코르푸',point:[19.95,39.0],loot:'오스만 해군 전리품',kind:'역사',multiplier:1,description:'바르바로사로 불린 오스만 제독. 북아프리카와 동지중해를 무대로 활동한 함대의 노와 돛을 함께 갖춘 기함을 재구성했습니다.'},
 {id:'wangzhi',name:'해적왕국 대복선',captain:'왕직',portName:'나가사키',point:[124.7,31.5],loot:'왕직의 밀수품',kind:'역사',multiplier:1,description:'명대 동아시아 밀무역과 해상 세력의 중심에 있던 왕직. 중국과 일본을 잇던 해상 네트워크를 상징하는 대복선을 지휘합니다.'},
 {id:'gildong',name:'율도국 용선',captain:'홍길동',portName:'율도국',point:[129.2,25.35],loot:'율도국 교역물자',kind:'소설',multiplier:1,description:'조선 시대 소설 『홍길동전』의 가상 주인공 홍길동. 적서 차별에 맞서 조선을 떠나 바다 건너 율도국을 다스립니다. 원작은 저작권이 만료된 공유 저작물이며, 율도국을 지키는 용선은 이 게임의 독자 설계입니다.'},
 {id:'kraken',name:'크라켄',captain:'북해의 거대 오징어',portName:'베르겐',point:[3.9,60.4],loot:'크라켄의 살덩이',kind:'전설',multiplier:1,description:'북유럽 항해담 속 거대한 바다 괴물. 수십 미터의 촉수로 함대를 감싸는 초거대 오징어로 표현했습니다.'},
 {id:'serpent',name:'바다뱀',captain:'심해의 거대한 용',portName:'하갓냐',point:[143.65,13.48],loot:'바다뱀의 금속 비늘',kind:'전설',multiplier:1,description:'여러 문화의 항해담에 등장하는 길고 거대한 바다 괴물. 동양의 용을 연상시키는 금속 비늘의 거대 뱀으로 재해석했습니다.'},
 {id:'mocha',name:'모카 딕',captain:'태평양의 하얀 괴수',portName:'아카풀코',point:[-99.9,15.9],loot:'모카 딕의 정제 고래기름',kind:'역사',multiplier:1,description:'19세기 초 칠레 인근 해역에 서식하던 알비노 향유고래. 포악한 성질로 당시 선원들 사이에서 악명이 높았다. 1820년 포경선 에식스 호를 들이받아 침몰시킨 향유고래와 동일 개체라는 소문이 있다. 허먼 멜빌의 소설 『모비 딕』(1851)의 모티브로 알려져 있다. 등장 해역은 게임 설정.'},
 {id:'eltha',name:'엘다 연합 · 엘리야급 초계함',captain:'불시착한 성간 초계대',portName:'집행 전단 임시 주둔 기지',point:[147.33,-57],loot:'우주선 합금 자재',kind:'이스터에그',multiplier:2,description:'공간 도약 중 항법 장치가 고장 나 바다에 불시착했습니다. 레이저·미사일·음파 병기 등 주력 무기는 모두 고장 났으며, 남아 있는 현대식 실탄 자동 함포만 가동합니다. 신성 연대기 세계에서는 소형 초계함이지만 이곳의 전열함보다 몇 배 크고 잔존 화력만으로도 함대를 압도합니다. 집행 전단이 포상금을 지급합니다.'},
];
export const raidBoss=(id:string)=>raidBosses.find(b=>b.id===id);
// Chart markers and the introduction share one illustrated identity.
// Animated combat models are selected independently in raid-appearance.ts.
export const raidModel=(b:RaidBoss)=>`/images/v29/${b.id}-model.webp`;
export const raidPortrait=(b:RaidBoss)=>`/images/v29/${b.id}-${['kraken','serpent','mocha','eltha'].includes(b.id)?'model':'portrait'}.webp`;
export {WEEK_MS as RAID_WEEK_MS,weekNumber as raidWeek,nextWeeklyReset as raidResetAt} from './weekly-reset.ts';
// Deterministic seeded permutation, no repeated boss on adjacent weeks.
export const rotatingRaid=(seed:number,week:number)=>raidBosses[((seed%14)+week*5)%14];
// A seeded ring supplies three consecutive entries each week. Advancing three
// places guarantees no overlap with the previous week, including cycle edges.
// This is derived from the week, never from a click, reload or account progress.
export function rotatingRaids(seed:number,week:number){
 let random=seed>>>0;const order=[...raidBosses];
 for(let i=order.length-1;i>0;i--){random=(Math.imul(random,1664525)+1013904223)>>>0;const j=random%(i+1);[order[i],order[j]]=[order[j],order[i]];}
 const start=((week*3)%order.length+order.length)%order.length;
 return Array.from({length:3},(_,i)=>order[(start+i)%order.length]);
}
