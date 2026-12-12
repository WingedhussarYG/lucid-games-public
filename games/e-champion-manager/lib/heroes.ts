import {Hero,HeroSource,Role} from './types';
export const ROLES:Role[]=['TOP','JGL','MID','ADC','SUP'];
export const ROLE_NAMES:Record<Role,string>={TOP:'탑',JGL:'정글',MID:'미드',ADC:'바텀',SUP:'서포터'};
const names=['아르덴','벨카','세리스','카일론','오르비','테르곤','니브라','엘시온','바스카','미렐','크라딘','루카르','이실라','제르카','나브린','모르반','킨드라','로테온','베일린','아스텔','헬그림','타르벨','아리온','카르베','오릴','이르칸','실바트','세피라','라티스','유니르','볼테르','자라크','네리아','드레일','코린','브라칸','벨드린','루미아','아테론','에린','스톤가르','세르카','녹시엘','엘드릭','리엔','바리온','레크샨','칼리온','베스퍼','메이론','드라칸','이베르','소리엘','카이렌','오르텔','베르단','샤르코','아르시온','테리온','노비르','가르돈','리베카','이오란','벨시르'];
const kinds=['선봉대','추적자','비전술사','명사수','수호자'];
const epithets=['새벽의 파수꾼','황혼의 사냥꾼','별빛의 직조자','잿빛의 저격수','꿈의 인도자','빙하의 방랑자','불씨의 수호자','잊힌 왕국의 후예'];
/** Original champions keep their IDs ("hero-N") so saved drafts still resolve. Ones replaced
 * by story characters stay as hidden data: excluded from the draft pool only. */
/** AOS-overlap audit (2026-12): originals whose name, look or concept sat too close to a champion of another
 * AOS game were re-made as new originals. Ids, roles and stats stay put so saved drafts keep resolving;
 * icon swaps reuse unused cells of the hidden part of the sheet. */
const REVISED:Record<number,Partial<Pick<Hero,'name'|'epithet'|'skills'|'icon'>>>={
 12:{name:'하넬리'},16:{name:'카델린'},27:{name:'델페나'},37:{name:'오르니스'},39:{name:'시안테'},
 46:{name:'카스펠',epithet:'청록 회로의 추적자',skills:['회로 추적 신호','청록 섬광 돌입']},
 51:{name:'무르솔',epithet:'밤덤불의 표범',skills:['덤불 매복','그늘 발톱 연격'],icon:8},
 55:{name:'드루살',epithet:'금빛 계약의 용병',skills:['계약 이행 돌진','어깨 갑주 밀치기'],icon:2},
 56:{name:'아메틴',epithet:'깨어난 정동의 거인',skills:['정동 껍질 깨기','보랏빛 공명']},
};
const ORIGINAL:Hero[]=names.map((name,i)=>({id:'hero-'+i,name,epithet:epithets[Math.floor(i/8)],role:ROLES[i%5],secondary:ROLES[(i+2)%5],kind:kinds[i%5],damage:(i%5===2||i%5===4?'마법':'물리'),early:54+(i*17)%40,late:54+(i*23)%40,cc:35+(i*13)%60,range:i%5===3?650:i%5===2?525:i%5===4?450:175,health:i%5===0?1600:i%5===4?1300:1050,icon:i,skills:[['파열의 일격','서리 발걸음','수호의 맹세','왕국의 부름'][i%4],['잔광 표식','그림자 질주','침묵의 결계','흩어지는 별'][i%4]],counter:kinds[(i+1)%5],source:'original' as const,...REVISED[i]}));
/** Characters from 신성 연대기 (portraits reuse that game's officer art; officer = its officer ID). */
const CHRONICA:Hero[]=[
 {id:'cd-24',name:'트라톤 국왕',epithet:'신들과 화평한 거인왕',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:80,late:90,cc:62,range:175,health:1600,icon:0,skills:['거신의 낙성추','파열의 일격'],counter:'추적자',source:'chronica',sheet:'chronica',officer:24,replaces:'hero-0'},
 {id:'cd-12',name:'나스카',epithet:'야민의 곰 전사',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:87,late:83,cc:61,range:175,health:1600,icon:1,skills:['부족의 유대','서리 발걸음'],counter:'추적자',source:'chronica',sheet:'chronica',officer:12,replaces:'hero-5'},
 {id:'cd-0',name:'에이드리언 콜',epithet:'테라 개척 사령관',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:56,late:76,cc:60,range:175,health:1600,icon:2,skills:['열핵 돌파','수호의 맹세'],counter:'추적자',source:'chronica',sheet:'chronica',officer:0,replaces:'hero-10'},
 {id:'cd-18',name:'브란 돌손',epithet:'중력 대장간의 장인',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:93,late:83,cc:89,range:175,health:1600,icon:3,skills:['중력 대장간','왕국의 부름'],counter:'추적자',source:'chronica',sheet:'chronica',officer:18,replaces:'hero-15'},
 {id:'cd-107',name:'벨카리아',epithet:'차원 요새의 군주',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:87,late:75,cc:79,range:175,health:1600,icon:4,skills:['차원 요새 강림','잔광 표식'],counter:'추적자',source:'chronica',sheet:'chronica',officer:107,replaces:'hero-20'},
 {id:'cd-34',name:'바르카엘',epithet:'균열 항로의 악마 군주',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:71,late:75,cc:72,range:175,health:1600,icon:5,skills:['흑성 균열 파동','그림자 질주'],counter:'추적자',source:'chronica',sheet:'chronica',officer:34,replaces:'hero-25'},
 {id:'cd-16',name:'공허 발톱',epithet:'선봉 함대의 악마 지휘관',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:72,late:88,cc:65,range:175,health:1600,icon:6,skills:['균열 진군','침묵의 결계'],counter:'추적자',source:'chronica',sheet:'chronica',officer:16,replaces:'hero-30'},
 {id:'cd-96',name:'제이미 코르비누스',epithet:'노련한 야전 지휘관',role:'TOP',secondary:'JGL',kind:'선봉대',damage:'물리',early:57,late:91,cc:46,range:175,health:1600,icon:7,skills:['최후 방어선','흩어지는 별'],counter:'추적자',source:'chronica',sheet:'chronica',officer:96,replaces:'hero-35'},
 {id:'cd-13',name:'카즈야',epithet:'주술을 쓰는 호랑이 전사',role:'JGL',secondary:'TOP',kind:'추적자',damage:'마법',early:69,late:61,cc:84,range:175,health:1250,icon:8,skills:['호랑이 주술','파열의 일격'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:13,replaces:'hero-1'},
 {id:'cd-27',name:'카리우스 섭정',epithet:'인간으로 변신한 용의 섭정',role:'JGL',secondary:'TOP',kind:'추적자',damage:'물리',early:64,late:56,cc:54,range:175,health:1250,icon:9,skills:['용린 돌진','서리 발걸음'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:27,replaces:'hero-6'},
 {id:'cd-1',name:'엘레나 워드',epithet:'테라 연방의 정찰 지휘관',role:'JGL',secondary:'TOP',kind:'추적자',damage:'물리',early:57,late:83,cc:39,range:175,health:1250,icon:10,skills:['장거리 수색','수호의 맹세'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:1,replaces:'hero-11'},
 {id:'cd-20',name:'사르칸',epithet:'공룡 전력의 지휘관',role:'JGL',secondary:'TOP',kind:'추적자',damage:'물리',early:57,late:93,cc:69,range:175,health:1250,icon:11,skills:['플라스마 숨결','왕국의 부름'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:20,replaces:'hero-16'},
 {id:'cd-2',name:'하르온',epithet:'빛을 걷는 신성 혈족',role:'JGL',secondary:'TOP',kind:'추적자',damage:'물리',early:58,late:68,cc:62,range:175,health:1250,icon:12,skills:['신성 심판광','잔광 표식'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:2,replaces:'hero-21'},
 {id:'cd-10',name:'AX-17',epithet:'초신성 연맹의 전투 연산체',role:'JGL',secondary:'TOP',kind:'추적자',damage:'물리',early:85,late:83,cc:81,range:175,health:1250,icon:13,skills:['이온 캐논','그림자 질주'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:10,replaces:'hero-26'},
 {id:'cd-17',name:'균열 심장',epithet:'냉철한 악마 전략가',role:'JGL',secondary:'TOP',kind:'추적자',damage:'마법',early:73,late:57,cc:44,range:175,health:1250,icon:14,skills:['암흑 파동','침묵의 결계'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:17,replaces:'hero-31'},
 {id:'cd-99',name:'데카르',epithet:'고글을 쓴 레오나드 왕자',role:'JGL',secondary:'TOP',kind:'추적자',damage:'물리',early:60,late:66,cc:82,range:175,health:1250,icon:15,skills:['왕자의 기습','흩어지는 별'],counter:'비전술사',source:'chronica',sheet:'chronica',officer:99,replaces:'hero-36'},
 {id:'cd-101',name:'이세벨',epithet:'시공의 여신',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:81,late:63,cc:40,range:525,health:1050,icon:16,skills:['시공 역행','파열의 일격'],counter:'명사수',source:'chronica',sheet:'chronica',officer:101,replaces:'hero-2'},
 {id:'cd-26',name:'이졸데 여제',epithet:'미르 용제국의 용 여제',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:63,late:57,cc:86,range:525,health:1050,icon:17,skills:['용제의 성염','서리 발걸음'],counter:'명사수',source:'chronica',sheet:'chronica',officer:26,replaces:'hero-7'},
 {id:'cd-22',name:'오닉시스',epithet:'죽은 별의 영혼 인도자',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:78,late:74,cc:38,range:525,health:1050,icon:18,skills:['망령 공명','수호의 맹세'],counter:'명사수',source:'chronica',sheet:'chronica',officer:22,replaces:'hero-12'},
 {id:'cd-14',name:'에노시온',epithet:'이르케인의 정신 공명자',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:89,late:79,cc:41,range:525,health:1050,icon:19,skills:['이르케인 공명파','왕국의 부름'],counter:'명사수',source:'chronica',sheet:'chronica',officer:14,replaces:'hero-17'},
 {id:'cd-100',name:'세위카를',epithet:'고대 제국의 지식을 간직한 자',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:80,late:62,cc:83,range:525,health:1050,icon:20,skills:['에테르 에너지 폭풍','잔광 표식'],counter:'명사수',source:'chronica',sheet:'chronica',officer:100,replaces:'hero-22'},
 {id:'cd-104',name:'사이린',epithet:'자유 선단의 요정 마법사',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:65,late:65,cc:43,range:525,health:1050,icon:21,skills:['요정 성광','그림자 질주'],counter:'명사수',source:'chronica',sheet:'chronica',officer:104,replaces:'hero-27'},
 {id:'cd-36',name:'세라벨',epithet:'성간 균열을 읽는 악마',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:92,late:80,cc:41,range:525,health:1050,icon:22,skills:['균열 독해','침묵의 결계'],counter:'명사수',source:'chronica',sheet:'chronica',officer:36,replaces:'hero-32'},
 {id:'cd-6',name:'에리안',epithet:'잊힌 왕관의 후계자',role:'MID',secondary:'SUP',kind:'비전술사',damage:'마법',early:81,late:57,cc:77,range:525,health:1050,icon:23,skills:['고대 의식 장치','흩어지는 별'],counter:'명사수',source:'chronica',sheet:'chronica',officer:6,replaces:'hero-37'},
 {id:'cd-103',name:'란 에브',epithet:'몰락한 제국의 마지막 황손',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:83,late:73,cc:75,range:650,health:1050,icon:24,skills:['약탈 포격','파열의 일격'],counter:'수호자',source:'chronica',sheet:'chronica',officer:103,replaces:'hero-3'},
 {id:'cd-98',name:'브랜든',epithet:'크라시아 공화국 군사령관',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:59,late:87,cc:81,range:650,health:1050,icon:25,skills:['황금 눈의 조준','서리 발걸음'],counter:'수호자',source:'chronica',sheet:'chronica',officer:98,replaces:'hero-8'},
 {id:'cd-105',name:'빅토리아 애쉬포드',epithet:'원정 함대의 제독',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:85,late:61,cc:44,range:650,health:1050,icon:26,skills:['함대 일제 사격','수호의 맹세'],counter:'수호자',source:'chronica',sheet:'chronica',officer:105,replaces:'hero-13'},
 {id:'cd-21',name:'이실라',epithet:'카카루쿠의 비늘 사수',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:58,late:66,cc:81,range:650,health:1050,icon:27,skills:['비늘 관통탄','왕국의 부름'],counter:'수호자',source:'chronica',sheet:'chronica',officer:21,replaces:'hero-18'},
 {id:'cd-19',name:'프레이야',epithet:'니다벨리르의 대장장이 사수',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:75,late:89,cc:90,range:650,health:1050,icon:28,skills:['룬 철탄','잔광 표식'],counter:'수호자',source:'chronica',sheet:'chronica',officer:19,replaces:'hero-23'},
 {id:'cd-11',name:'LYRA-9',epithet:'초신성 연맹의 정밀 연산체',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:86,late:56,cc:38,range:650,health:1050,icon:29,skills:['전자기 타격','그림자 질주'],counter:'수호자',source:'chronica',sheet:'chronica',officer:11,replaces:'hero-28'},
 {id:'cd-7',name:'실비엘',epithet:'엘다 연합의 별빛 궁수',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:63,late:73,cc:45,range:650,health:1050,icon:30,skills:['별빛 화살','침묵의 결계'],counter:'수호자',source:'chronica',sheet:'chronica',officer:7,replaces:'hero-33'},
 {id:'cd-97',name:'뱅상 디토마소',epithet:'은하의 귀공자',role:'ADC',secondary:'MID',kind:'명사수',damage:'물리',early:58,late:68,cc:91,range:650,health:1050,icon:31,skills:['귀공자의 결투','흩어지는 별'],counter:'수호자',source:'chronica',sheet:'chronica',officer:97,replaces:'hero-38'},
 {id:'cd-102',name:'제노아',epithet:'시공 여신의 연인',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:82,late:74,cc:52,range:450,health:1300,icon:32,skills:['시공의 맹약','파열의 일격'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:102,replaces:'hero-4'},
 {id:'cd-25',name:'이니그마 여왕',epithet:'거인족 지식의 수호 여왕',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:62,late:62,cc:41,range:450,health:1300,icon:33,skills:['거인의 옛 지식','서리 발걸음'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:25,replaces:'hero-9'},
 {id:'cd-23',name:'루미나',epithet:'유령도시의 통치자',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:79,late:85,cc:50,range:450,health:1300,icon:34,skills:['망령의 기억','수호의 맹세'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:23,replaces:'hero-14'},
 {id:'cd-15',name:'이루메아',epithet:'이르케인의 정신 수호자',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:90,late:90,cc:53,range:450,health:1300,icon:35,skills:['정신 결계','왕국의 부름'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:15,replaces:'hero-19'},
 {id:'cd-106',name:'아엘도르',epithet:'소실된 과학과 마법의 원로',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:86,late:88,cc:45,range:450,health:1300,icon:36,skills:['고대 방벽','잔광 표식'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:106,replaces:'hero-24'},
 {id:'cd-3',name:'루세아',epithet:'신성 혈족의 치유자',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:78,late:74,cc:63,range:450,health:1300,icon:37,skills:['신성 재생','그림자 질주'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:3,replaces:'hero-29'},
 {id:'cd-37',name:'아르베인',epithet:'암흑신정의 의식 관장자',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:93,late:91,cc:53,range:450,health:1300,icon:38,skills:['암흑 의식','침묵의 결계'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:37,replaces:'hero-34'},
 {id:'cd-35',name:'네리사',epithet:'궤도 방어의 악마 여군주',role:'SUP',secondary:'MID',kind:'수호자',damage:'마법',early:72,late:76,cc:62,range:450,health:1300,icon:39,skills:['궤도 방어망','흩어지는 별'],counter:'선봉대',source:'chronica',sheet:'chronica',officer:35,replaces:'hero-39'},
];
/** Characters from 마지막 기사단 go here with source:'lastknights' and a replaces:'hero-N' of the same role. */
const LAST_KNIGHTS:Hero[]=[];
export const HERO_SOURCES:Record<HeroSource,string>={chronica:'신성 연대기',lastknights:'마지막 기사단',original:'독자 창작'};
// One original per role returns to the draft. Keep both sets of IDs for ongoing series.
const RETURNING=new Set(['hero-25', 'hero-26', 'hero-17', 'hero-28', 'hero-24']);
const STORY=[...CHRONICA,...LAST_KNIGHTS].map(h=>h.replaces&&RETURNING.has(h.replaces)?{...h,hidden:true}:h);
const REPLACED=new Set(STORY.filter(h=>!h.hidden).map(h=>h.replaces).filter(Boolean));
export const HEROES:Hero[]=[...STORY,...ORIGINAL.map(h=>REPLACED.has(h.id)?{...h,hidden:true}:h)];
/** The champions offered in ban/pick. Hidden champions remain resolvable through hero(id). */
export const DRAFT_POOL:Hero[]=HEROES.filter(h=>!h.hidden);
export const HERO_SHEETS:Record<NonNullable<Hero['sheet']>,{src:string;columns:number;rows:number}>={original:{src:'/art/heroes.webp',columns:8,rows:8},chronica:{src:'/art/champions-chronica.webp',columns:8,rows:5}};
export const hero=(id:string)=>HEROES.find(h=>h.id===id)!;
export const DRAFT_ORDER:{side:number;type:'ban'|'pick'}[]=[0,1,0,1,0,1].map(side=>({side,type:'ban' as const})).concat([0,1,1,0,0,1].map(side=>({side,type:'pick' as any})),[1,0,1,0].map(side=>({side,type:'ban' as const})),[1,0,0,1].map(side=>({side,type:'pick' as any})));
