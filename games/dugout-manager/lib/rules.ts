import type {Rule,LeagueId,Game,Player,Stats,Strategy} from './baseball-types';
export const RULES:Rule[]=[
 {id:'GLB',name:'그랜드리그',country:'미국 · 캐나다',games:162,active:26,maxPitchers:13,extra:0,ghost:true,tradeDeadline:'08-03',reserve:['AAA','AA','A','Rookie'],description:'30개 구단 · AL/NL 6개 지구 · 12팀 포스트시즌 · 정규시즌 연장 2루 승부치기 · 2026 트레이드 마감 8월 3일',source:''},
 {id:'KDL',name:'KDL 리그',country:'대한민국',games:144,active:29,maxPitchers:29,extra:11,ghost:false,tradeDeadline:'07-31',reserve:['reserve'],description:'10개 구단 · 팀당 144경기 · 5팀 포스트시즌 · 정규시즌 11회 무승부',source:''},
 {id:'JDL',name:'일본 프로야구',country:'일본',games:143,active:31,maxPitchers:31,extra:12,ghost:false,tradeDeadline:'07-31',reserve:['reserve'],description:'센트럴 · 퍼시픽 각 6팀 · 교류전 18경기 · 스테이지 시리즈 · 재팬 파이널',source:''},
 {id:'TDL',name:'중화직업봉구대연맹',country:'대만',games:120,active:26,maxPitchers:26,extra:12,ghost:false,tradeDeadline:'08-31',reserve:['reserve'],description:'6개 구단 · 전후기 각 60경기 · 반기 우승팀 진출권 · 타이완 시리즈',source:''}
];
export const NATIONS:Record<string,string>={KOR:'대한민국',JPN:'일본',TPE:'대만',USA:'미국',DOM:'도미니카 공화국',VEN:'베네수엘라',MEX:'멕시코',PUR:'푸에르토리코',CAN:'캐나다',CUB:'쿠바',NED:'네덜란드',ITA:'이탈리아',AUS:'호주',PAN:'파나마',COL:'콜롬비아',GBR:'영국',ISR:'이스라엘',CZE:'체코',NCA:'니카라과',BRA:'브라질',CHN:'중국',PHI:'필리핀',HKG:'홍콩',THA:'태국',ESP:'스페인',GER:'독일',PAK:'파키스탄',FRA:'프랑스',SWE:'스웨덴',GRE:'그리스',SVK:'슬로바키아',SUI:'스위스',BEL:'벨기에',CRO:'크로아티아',AUT:'오스트리아',BUL:'불가리아',ZAF:'남아프리카공화국',UGA:'우간다',KEN:'케냐',TZA:'탄자니아',NZL:'뉴질랜드',GUM:'괌',PLW:'팔라우',PER:'페루',CUW:'퀴라소',GTM:'과테말라',SLV:'엘살바도르',HND:'온두라스',CRC:'코스타리카'};
// Display labels only: do not create additional national teams from this map.
export const PLAYER_NATIONS:Record<string,string>={...NATIONS,NIC:'니카라과',BHS:'바하마',GTM:'과테말라',HND:'온두라스',SGP:'싱가포르',SVN:'슬로베니아',LKA:'스리랑카',RUS:'러시아',IND:'인도',UGA:'우간다',ZAF:'남아프리카공화국'};
export const OWNER_STYLES=['부동산 재벌','대기업 오너','중동 왕족','스포츠 제국','컨소시엄','서포터 조합'];
export const WEALTH=['지역 자산가','중견 기업','대기업 재벌','글로벌 부호','초대형 자본'];
export const ZERO=():Stats=>({pa:0,ab:0,h:0,hr:0,r:0,rbi:0,bb:0,so:0,sb:0,outs:0,er:0,ha:0,bba:0,ks:0,w:0,l:0,sv:0});
export const DEFAULT_STRATEGY=():Strategy=>({approach:'balanced',running:'normal',hook:'normal'});
export const isPitcher=(p:Player)=>p.pos==='SP'||p.pos==='RP';
export const overall=(p:Player)=>Math.round(isPitcher(p)?p.stuff*.4+p.control*.35+p.stamina*.25:p.contact*.35+p.power*.25+p.eye*.2+p.fielding*.1+p.speed*.1);
export const addDays=(date:string,n:number)=>new Date(Date.parse(date+'T12:00:00Z')+n*86400000).toISOString().slice(0,10);
export const daysBetween=(a:string,b:string)=>Math.round((Date.parse(b)-Date.parse(a))/86400000);
export const rule=(id:LeagueId)=>RULES.find(r=>r.id===id)!;
export const money=(n:number)=>n>=1e9?`$${(n/1e9).toFixed(2)}B`:n>=1e6?`$${(n/1e6).toFixed(2)}M`:`$${Math.round(n/1000)}K`;
export const pct=(w:number,l:number)=>w+l?(w/(w+l)).toFixed(3).replace(/^0/,''):'.000';
export const avg=(p:Player)=>p.stats.ab?(p.stats.h/p.stats.ab).toFixed(3).replace(/^0/,''):'.000';
export const era=(p:Player)=>p.stats.outs?(p.stats.er*27/p.stats.outs).toFixed(2):'0.00';
export const ip=(outs:number)=>`${Math.floor(outs/3)}.${outs%3}`;
export function activeLimit(g:Game,league:LeagueId){return league==='GLB'&&g.day.slice(5)>='09-01'&&g.day.slice(5)<='09-30'?28:league==='KDL'&&g.day.slice(5)>='09-01'&&g.day.slice(5)<='09-30'?34:rule(league).active;}
export function random(state:{seed:number}){state.seed=(Math.imul(state.seed,1664525)+1013904223)>>>0;return state.seed/4294967296;}
export const clamp=(n:number,a:number,b:number)=>Math.max(a,Math.min(b,n));
export const teamName=(g:Game,id:string)=>g.teams.find(t=>t.id===id)?.name||id;
export const nationalId=(nation:string)=>'NAT_'+nation;
