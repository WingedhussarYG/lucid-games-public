import investmentCities from './data/investment-cities.json';
import {CORPORATIONS,CORPORATION_BY_ID,CORPORATE_NATIONS,corporateDealMultiplier} from './corporations';
import {ensureCorporateAI,newCorporateRival,tickCorporation,settleCorporateBids,type CorporateRival,type CorporateBid} from './corporate-ai';
import {changeBrand,firstCompanyIdentity,recognitionMultiplier,ensureBrand} from './empire-brand';
import type {State,NativeClub} from './empire-game';

// Fixed simulated market sizes and costs, not live census data.
export const CITIES=[{id:'seoul',name:'서울',nation:'KOR',population:9400000,cost:1.1,demand:1.15},{id:'busan',name:'부산',nation:'KOR',population:3300000,cost:.8,demand:.92},{id:'tokyo',name:'도쿄',nation:'JPN',population:14000000,cost:1.3,demand:1.3},{id:'london',name:'런던',nation:'GBR',population:9000000,cost:1.25,demand:1.23},{id:'newyork',name:'뉴욕',nation:'USA',population:8400000,cost:1.35,demand:1.3},{id:'madrid',name:'마드리드',nation:'ESP',population:3300000,cost:.9,demand:1.02},{id:'singapore',name:'싱가포르',nation:'SGP',population:6000000,cost:1.2,demand:1.15},{id:'berlin',name:'베를린',nation:'GER',population:3700000,cost:1,demand:1.05},...investmentCities];
export const NATIONS:Record<string,string>={...CORPORATE_NATIONS,KOR:'대한민국',USA:'미국',JPN:'일본',GBR:'영국',GER:'독일',FRA:'프랑스',ESP:'스페인',ITA:'이탈리아',CAN:'캐나다',AUS:'호주',CHN:'중국',SGP:'싱가포르',BRA:'브라질',IND:'인도',UAE:'아랍에미리트',SAU:'사우디아라비아'};
export const STYLES=[
 {id:'builder',name:'산업 개척가',description:'건물·지역개발 투자비 10% 절감. 장기 사업 기반을 넓힙니다.'},
 {id:'innovator',name:'기술 혁신가',description:'연구 기간 25% 단축, 기술 라이선스 수입 15% 증가.'},
 {id:'financier',name:'투자 전문가',description:'주식 거래 수수료 0.2% → 0.1%, 부동산·기업 지분 배당 8% 증가.'},
 {id:'marketer',name:'브랜드 경영자',description:'스폰서·광고의 홍보 효과 25%, 상업 수입 8% 증가.'},
 {id:'diplomat',name:'협상 전문가',description:'기업 제휴 계약금 20% 절감, 경쟁사 견제 대응 효과 증가.'},
 {id:'community',name:'지역 상생가',description:'지역개발 수입 8% 증가. 가동 중인 지역개발 사업이 평판 회복에 도움을 줍니다.'}
] as const;
export const PROJECTS=[
 {id:'office',kind:'property',name:'업무용 빌딩 매입',cost:14000000,weeks:1,yield:.004,risk:.07,sector:'property',description:'임대료 수입. 공실과 지역 경기의 영향을 받습니다.'},
 {id:'hotel',kind:'property',name:'호텔·스포츠 관광',cost:22000000,weeks:4,yield:.005,risk:.16,sector:'hospitality',description:'경기·관광 수요를 이용한 숙박 사업. 평판에 민감합니다.'},
 {id:'housing',kind:'property',name:'주거 임대 단지',cost:18000000,weeks:3,yield:.0035,risk:.05,sector:'property',description:'안정적인 임대료와 도시 성장에 따른 자산 가치 변화.'},
 {id:'district',kind:'city',name:'경기장 주변 상권 개발',cost:26000000,weeks:12,yield:.0055,risk:.1,sector:'property',description:'상업지·보행 공간 개발. 완공 후 도시 수요와 구단 마케팅 수입 증가.'},
 {id:'transit',kind:'city',name:'교통·지역 기반 시설',cost:32000000,weeks:16,yield:.0045,risk:.08,sector:'transport',description:'도시 접근성과 인구 수요를 개선하고 운영권 수입을 받습니다.'},
 {id:'mall',kind:'building',name:'복합 쇼핑몰 건설',cost:24000000,weeks:10,yield:.006,risk:.12,sector:'retail',description:'건설 기간에는 수입이 없으며 완공 후 임대·판매 수입 발생.'},
 {id:'factory',kind:'building',name:'스마트 공장 건설',cost:36000000,weeks:14,yield:.0065,risk:.15,sector:'industrial',description:'기계·신소재 기술과 결합해 제조업 매출을 높입니다.'},
 {id:'datacenter',kind:'building',name:'데이터 센터 건설',cost:48000000,weeks:18,yield:.007,risk:.18,sector:'computing',description:'컴퓨터공학 연구의 효과를 받는 클라우드 인프라 사업.'},
 {id:'retail',kind:'venture',name:'글로벌 유통 기업 지분',cost:10000000,weeks:1,yield:.0045,risk:.12,sector:'retail',description:'소매 기업에 출자하고 주간 이익을 배당받습니다.'},
 {id:'media',kind:'venture',name:'스포츠 미디어 기업 투자',cost:16000000,weeks:2,yield:.005,risk:.18,sector:'media',description:'콘텐츠·중계 유통 사업. 기업 평판과 광고 집행에 반응합니다.'},
 {id:'logistics',kind:'venture',name:'물류 기업 지분',cost:18000000,weeks:2,yield:.0048,risk:.1,sector:'transport',description:'국제 물류 기업의 이익을 배당받습니다. 운송 기술 연구의 영향을 받습니다.'},
{"id": "food-factory", "kind": "building", "name": "식품·발효 공장", "cost": 28000000, "weeks": 12, "yield": 0.0055, "risk": 0.15, "sector": "food", "description": "준공 후 주간 영업 수입. food 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "smart-farm", "kind": "venture", "name": "스마트팜 운영", "cost": 16000000, "weeks": 8, "yield": 0.0055, "risk": 0.15, "sector": "food", "description": "준공 후 주간 영업 수입. food 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "production-studio", "kind": "building", "name": "영화·가상 제작 스튜디오", "cost": 32000000, "weeks": 14, "yield": 0.0055, "risk": 0.15, "sector": "entertainment", "description": "준공 후 주간 영업 수입. entertainment 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "talent-label", "kind": "venture", "name": "음악 레이블·매니지먼트", "cost": 14000000, "weeks": 6, "yield": 0.0055, "risk": 0.15, "sector": "entertainment", "description": "준공 후 주간 영업 수입. entertainment 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "streaming-platform", "kind": "building", "name": "영상·중계 플랫폼", "cost": 24000000, "weeks": 10, "yield": 0.0055, "risk": 0.15, "sector": "media", "description": "준공 후 주간 영업 수입. media 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "battery-plant", "kind": "building", "name": "배터리·전력 저장 공장", "cost": 45000000, "weeks": 18, "yield": 0.0055, "risk": 0.15, "sector": "energy", "description": "준공 후 주간 영업 수입. energy 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "renewable-grid", "kind": "building", "name": "재생에너지 단지", "cost": 38000000, "weeks": 20, "yield": 0.0055, "risk": 0.15, "sector": "energy", "description": "준공 후 주간 영업 수입. energy 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "aerospace-campus", "kind": "building", "name": "항공우주 부품 단지", "cost": 60000000, "weeks": 22, "yield": 0.0055, "risk": 0.15, "sector": "aerospace", "description": "준공 후 주간 영업 수입. aerospace 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "defense-systems", "kind": "building", "name": "방위 센서·통신 사업", "cost": 42000000, "weeks": 18, "yield": 0.0055, "risk": 0.15, "sector": "defense", "description": "준공 후 주간 영업 수입. defense 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "biotech-campus", "kind": "building", "name": "바이오·의료 연구 단지", "cost": 48000000, "weeks": 20, "yield": 0.0055, "risk": 0.15, "sector": "biotech", "description": "준공 후 주간 영업 수입. biotech 분야 연구 단계에 따라 생산성과 수익이 증가합니다."},
{"id": "automated-retail", "kind": "building", "name": "자동화 유통·매장망", "cost": 21000000, "weeks": 9, "yield": 0.0055, "risk": 0.15, "sector": "retail", "description": "준공 후 주간 영업 수입. retail 분야 연구 단계에 따라 생산성과 수익이 증가합니다."}
] as const;
export const TECHNOLOGIES=[
 {id:'mechanical',name:'기계공학',sector:'industrial',description:'제조 사업 생산성 향상과 기계 설계 라이선스 수입.'},
 {id:'materials',name:'신소재공학',sector:'industrial',description:'소재 라이선스 수입과 제조 사업 생산성 향상.'},
 {id:'aerospace',name:'항공우주',sector:'aerospace',description:'항공·우주 부품의 산업 연구 및 라이선스 사업.'},
 {id:'transport',name:'운송 기술',sector:'transport',description:'도시 교통·물류 사업 생산성과 라이선스 수입 향상.'},
 {id:'defense',name:'방위산업',sector:'defense',description:'공공 조달·산업 기술 사업. 계약 심사 비용과 평판 변동이 큽니다.'},
 {id:'computing',name:'컴퓨터공학',sector:'computing',description:'소프트웨어 라이선스와 데이터 센터 수익 향상.'},
{"id": "retail-ai", "name": "소매 수요 예측", "sector": "retail", "description": "수요 예측·재고 최적화 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "checkout", "name": "무인 결제·매장 자동화", "sector": "retail", "description": "매장 운영·배송 효율 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "food-science", "name": "식품공학", "sector": "food", "description": "보존·영양·공정 연구 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "fermentation", "name": "발효·대체 단백질", "sector": "food", "description": "정밀발효·대체 식품 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "coldchain", "name": "콜드체인·포장", "sector": "food", "description": "저온 유통·친환경 포장 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "agritech", "name": "스마트 농업", "sector": "food", "description": "센서·정밀 관개·작물 관리 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "virtual-production", "name": "가상 제작·VFX", "sector": "entertainment", "description": "가상 촬영·실시간 렌더링 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "music-tech", "name": "음원·공연 기술", "sector": "entertainment", "description": "음향·공연 연출·음원 제작 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "content-localization", "name": "콘텐츠 현지화", "sector": "media", "description": "자막·더빙·판권 유통 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "rights-analytics", "name": "IP·관객 분석", "sector": "entertainment", "description": "IP 관리·관객 수요 분석 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "streaming", "name": "영상 압축·스트리밍", "sector": "media", "description": "배포 효율·중계 품질 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "semiconductors", "name": "차세대 반도체", "sector": "computing", "description": "반도체 공정·칩 설계 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "cloud-ai", "name": "클라우드·인공지능", "sector": "computing", "description": "분산 컴퓨팅·업무 자동화 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "cybersecurity", "name": "정보 보안", "sector": "computing", "description": "인증·침입 탐지·복원력 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "quantum", "name": "양자 컴퓨팅", "sector": "computing", "description": "양자 소자·오류 정정 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "robotics", "name": "로보틱스", "sector": "industrial", "description": "공장·물류 자동화 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "digital-twin", "name": "디지털 트윈", "sector": "industrial", "description": "설비 모델·예측 정비 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "battery", "name": "차세대 배터리", "sector": "energy", "description": "전력 저장·배터리 소재 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "renewables", "name": "재생에너지·전력망", "sector": "energy", "description": "발전 효율·송배전 제어 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "hydrogen", "name": "수소·연료전지", "sector": "energy", "description": "저탄소 산업 에너지 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "satellites", "name": "위성·우주 통신", "sector": "aerospace", "description": "위성 탑재체·지상국 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "aviation", "name": "항공 추진·경량 구조", "sector": "aerospace", "description": "항공 효율·소재 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "sensing", "name": "방위 센서·통신", "sector": "defense", "description": "감지·통신 체계의 산업 연구 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "medical-devices", "name": "의료기기", "sector": "biotech", "description": "진단·영상·재활 장비 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "biomanufacturing", "name": "바이오 제조", "sector": "biotech", "description": "바이오 공정·품질 관리 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "smart-building", "name": "스마트 건축", "sector": "property", "description": "건물 에너지·시설 관리 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "tourism-tech", "name": "관광 서비스 기술", "sector": "hospitality", "description": "예약·개인화 서비스 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."},
{"id": "autonomous-logistics", "name": "자율 물류", "sector": "transport", "description": "배차·창고·운송 최적화 · 해당 업종 사업 생산성과 기술 라이선스 수입 증가."}
] as const;
export {CORPORATIONS} from './corporations';
export const ALLIANCE_TYPES=[
 {id:'distribution',name:'유통·판매 제휴',description:'공동 유통망으로 상품 수입과 시장 도달률을 높입니다.',cost:180000,income:260000,reach:2},
 {id:'jointventure',name:'합작 사업',description:'양사가 공동 출자합니다. 높은 매출과 운영비를 분담합니다.',cost:450000,income:600000,reach:1},
 {id:'research',name:'공동 기술 개발',description:'연구비 분담, 진행 중인 연구 일정 단축 및 라이선스 유통.',cost:280000,income:240000,reach:1},
 {id:'media',name:'미디어·콘텐츠 제휴',description:'상호 광고·콘텐츠 노출. 기업 평판이 수익에 반영됩니다.',cost:220000,income:290000,reach:4},
 {id:'logistics',name:'물류·조달 제휴',description:'공급망 공동 이용으로 교역 원가를 5% 절감합니다.',cost:160000,income:185000,reach:1}
] as const;
export const CAMPAIGN_TYPES=[
 {id:'kit',name:'유니폼·리버리 후원',description:'유니폼과 차량에 기업 브랜드 노출.',cost:180000,reach:5},
 {id:'stadium',name:'경기장 네이밍 후원',description:'독립 보유 구단의 경기장 표기에도 기업명이 반영됩니다.',cost:300000,reach:8},
 {id:'digital',name:'디지털 광고',description:'구단 채널·SNS 광고로 지역과 글로벌 팬에게 도달.',cost:65000,reach:3},
 {id:'broadcast',name:'중계 광고',description:'경기 중계 광고 집행. 대규모 시청자 노출.',cost:240000,reach:7},
 {id:'community',name:'지역·사회공헌 후원',description:'유소년·지역 행사 지원. 신뢰와 브랜드 인지도 개선.',cost:45000,reach:2}
] as const;
export const COMMODITIES=[{id:'steel',name:'산업 소재',price:900},{id:'composites',name:'첨단 복합소재',price:8000},{id:'chips',name:'반도체 모듈',price:2400},{id:'equipment',name:'산업 장비',price:30000},{id:'merchandise',name:'스포츠 상품',price:80}];
type Asset={id:string;project:string;city:string;cost:number;ready:number;value:number;lastProfit:number;opened:number};
type Research={id:string;level:number;ready:number;cost:number};
type Alliance={id:string;company:string;kind:string;scale:number;start:number;end:number;incoming:boolean;status:'offer'|'active'|'ended'};
type Campaign={id:string;club:string;name:string;kind:string;scale:number;start:number;end:number;reach:number};
export type Enterprise={version:1;catalogRevision?:number;nationality:string;style:string;profileSet:boolean;lastStyle:number;assets:Asset[];research:Research[];stocks:Record<string,{units:number;basis:number}>;prices:Record<string,number>;inventory:Record<string,number>;commodityPrices:Record<string,number>;alliances:Alliance[];campaigns:Campaign[];rivals:CorporateRival[];bids:CorporateBid[];press:{week:number;title:string;delta:number;kind:string}[];reputationHistory:{week:number;brand:number;trust:number;reach:number}[];trust:number;reach:number;hearing:number;lastHearing:number;lastPR:number;cityGrowth:Record<string,number>;lastProfit:number};
export type EnterpriseAction={type:'enterprise';command:'profile'|'project'|'sellAsset'|'research'|'stock'|'trade'|'alliance'|'endAlliance'|'campaign'|'endCampaign'|'respond'|'pr'|'hearing';id?:string;company?:string;name?:string;nationality?:string;style?:string;city?:string;quantity?:number;side?:'buy'|'sell';kind?:string;scale?:number;weeks?:number;club?:string};
const hash=(s:string)=>{let n=2166136261;for(const c of s)n=Math.imul(n^c.charCodeAt(0),16777619);return n>>>0;};
const clamp=(n:number,min=0,max=100)=>Math.max(min,Math.min(max,n));
const random=(s:State,key:string)=>(hash(s.seed+':'+s.week+':'+key)%100000)/100000;
const money=(s:State,label:string,amount:number)=>{if(!Number.isFinite(amount))throw Error('거래 금액을 확인하세요.');if(!s.sandbox&&amount<0&&s.cash<-amount)throw Error('가용 자금이 부족합니다.');if(!s.sandbox)s.cash=Math.round(s.cash+amount);s.ledger.unshift({week:s.week,label,amount:Math.round(amount)});s.ledger=s.ledger.slice(0,300);};
const expense=(s:State,label:string,amount:number)=>{if(!s.sandbox)s.cash=Math.round(s.cash-amount);s.ledger.unshift({week:s.week,label,amount:-Math.round(amount)});s.ledger=s.ledger.slice(0,300);};
const id=(s:State,tag:string)=>`${tag}:${s.week}:${hash(JSON.stringify(s.enterprise)+s.seed)}`;
export function ensureEnterprise(s:State):Enterprise{
 const isNew=!s.enterprise;
 const e:Enterprise=s.enterprise??{version:1,nationality:'KOR',style:'builder',profileSet:false,lastStyle:-20,assets:[],research:[],stocks:{},prices:{},inventory:{},commodityPrices:Object.fromEntries(COMMODITIES.map(c=>[c.id,c.price])),alliances:[],campaigns:[],rivals:[],bids:[],press:[],reputationHistory:[{week:s.week,brand:s.reputation,trust:55,reach:10}],trust:55,reach:10,hearing:0,lastHearing:-20,lastPR:0,cityGrowth:{},lastProfit:0};
 s.enterprise=e;
 if((e.catalogRevision||0)<2){
  const old=e.stocks.hanseong;if(old){const proceeds=Math.round(old.units*(e.prices.hanseong||50));if(!s.sandbox)s.cash+=proceeds;s.ledger.unshift({week:s.week,label:'한성 테크놀로지 상장 종료 · 보유 주식 현금 정산',amount:proceeds});delete e.stocks.hanseong;}
  const retired=e.rivals.find(r=>r.id==='hanseong');if(retired&&!e.rivals.some(r=>r.id==='hanseong-group'))e.rivals.push(newCorporateRival(CORPORATIONS.find(c=>c.id==='hanseong-group')!));const successor=e.rivals.find(r=>r.id==='hanseong-group');if(retired&&successor)successor.clubs=[...new Set([...successor.clubs,...retired.clubs])];
  e.rivals=e.rivals.filter(r=>r.id!=='hanseong');e.bids=e.bids.filter(b=>b.rival!=='hanseong');
  for(const a of e.alliances)if(a.company==='hanseong')a.company='hanseong-group';delete e.prices.hanseong;e.catalogRevision=2;
  if(old)s.reports.unshift({week:s.week,text:'한성 테크놀로지 목록 종료: 보유 주식을 기존 저장 가격으로 현금 정산했습니다. 기존 제휴는 한성그룹이 승계합니다.'});
 }

 // Add new market participants to existing saves without replacing holdings or rival progress.
 for(const c of CORPORATIONS){
  e.prices[c.id]??=c.initialPrice;
  const rival=e.rivals.find(r=>r.id===c.id);if(rival)ensureCorporateAI(rival);else e.rivals.push(newCorporateRival(c));
 }
 if(isNew)incomingOffers(s);
 return e;
}
function sectorPressure(e:Enterprise,sector:string){
 // Conglomerates compete across industries; the strongest competitor sets the bounded penalty.
 return Math.max(0,...e.rivals.filter(r=>CORPORATION_BY_ID.get(r.id)?.sectors.includes(sector)).map(r=>r.pressure*(CORPORATION_BY_ID.get(r.id)!.markets.includes(e.nationality)?1:.7)));
}
function incomingOffers(s:State){const e=s.enterprise!;for(let i=0;i<4;i++){const c=CORPORATIONS[(Math.floor(s.week/8)*4+i)%CORPORATIONS.length];if(e.alliances.some(a=>a.company===c.id&&a.status==='active'))continue;e.alliances.push({id:`offer:${s.week}:${c.id}`,company:c.id,kind:c.preferredAlliance,scale:1+(Math.floor(random(s,c.id+':offer')*c.scale)%3),start:0,end:s.week+8,incoming:true,status:'offer'});}e.alliances=e.alliances.filter(a=>a.status==='active'||a.status==='offer'&&a.end>=s.week).slice(-120);}
export function projectQuote(s:State,project:string,city:string){const e=ensureEnterprise(s),p=PROJECTS.find(p=>p.id===project),c=CITIES.find(c=>c.id===city);if(!p||!c)throw Error('사업과 도시를 선택하세요.');return Math.round(p.cost*c.cost*(e.style==='builder'&&['building','city'].includes(p.kind)?.9:1));}
export function researchQuote(s:State,technology:string){const e=ensureEnterprise(s),r=e.research.find(r=>r.id===technology);return {cost:(r?.level??0)*8e6+12e6,weeks:Math.ceil((8+(r?.level??0)*4)*(e.style==='innovator'?.75:1))};}
export function brandMultiplier(s:State){const e=ensureEnterprise(s);return (.35+s.reputation/100)*(1+e.reach/500)*(e.style==='marketer'?1.08:1)*recognitionMultiplier(s);}
export function corporateAllianceRevenue(s:State,companyId:string,kind:string,scale:number){const e=ensureEnterprise(s),c=CORPORATION_BY_ID.get(companyId),k=ALLIANCE_TYPES.find(k=>k.id===kind);if(!c||!k)return 0;return k.income*scale*brandMultiplier(s)*corporateDealMultiplier(c,kind,e.nationality)*(1+(kind==='research'?(e.rivals.find(r=>r.id===c.id)?.technology??0):0)*.015);}
export function enterpriseValue(s:State){const e=ensureEnterprise(s);return e.assets.reduce((n,a)=>n+a.value,0)+Object.entries(e.stocks).reduce((n,[key,v])=>n+v.units*(e.prices[key]||0),0)+Object.entries(e.inventory).reduce((n,[key,v])=>n+v*(e.commodityPrices[key]||0),0);}
function terms(a:EnterpriseAction){if(!Number.isInteger(a.scale)||a.scale!<1||a.scale!>3||![13,26,52].includes(a.weeks!))throw Error('규모 1~3과 기간 13·26·52주를 선택하세요.');return {scale:a.scale!,weeks:a.weeks!};}
export function operateEnterprise(s:State,a:EnterpriseAction,catalog:NativeClub[]){const e=ensureEnterprise(s);
 if(a.command==='profile'){if(!a.name?.trim()||a.name.trim().length>40||!NATIONS[a.nationality!]||!STYLES.some(x=>x.id===a.style))throw Error('기업명·국적·경영 스타일을 확인하세요.');if(e.profileSet&&(e.style!==a.style||e.nationality!==a.nationality)){if(s.week-e.lastStyle<13)throw Error('경영 방침은 13주에 한 번 변경할 수 있습니다.');money(s,'경영 방침 재편',-1e6);e.lastStyle=s.week;}changeBrand(s,a.name,undefined,s.week,firstCompanyIdentity(s));e.style=a.style!;e.nationality=a.nationality!;e.profileSet=true;}
 else if(a.command==='project'){if(e.assets.length>=60)throw Error('사업장은 최대 60개입니다.');const p=PROJECTS.find(p=>p.id===a.id),city=CITIES.find(c=>c.id===a.city);if(!p||!city)throw Error('사업 대상을 선택하세요.');const cost=projectQuote(s,p.id,city.id);money(s,city.name+' · '+p.name,-cost);e.assets.push({id:id(s,p.id),project:p.id,city:city.id,cost,ready:s.week+p.weeks,value:cost,lastProfit:0,opened:s.week});}
 else if(a.command==='sellAsset'){const asset=e.assets.find(x=>x.id===a.id);if(!asset)throw Error('매각할 자산을 선택하세요.');money(s,'사업 자산 매각',Math.round(asset.value*(asset.ready>s.week?.65:.9)));e.assets=e.assets.filter(x=>x.id!==a.id);}
 else if(a.command==='research'){if(!TECHNOLOGIES.some(t=>t.id===a.id))throw Error('연구 분야를 선택하세요.');let r=e.research.find(r=>r.id===a.id);if(r&&r.ready>s.week)throw Error('이 분야는 연구가 진행 중입니다.');if((r?.level??0)>=5)throw Error('최고 기술 단계입니다.');const q=researchQuote(s,a.id!);money(s,'기술 연구 · '+TECHNOLOGIES.find(t=>t.id===a.id)!.name,-q.cost);if(!r){r={id:a.id!,level:0,ready:0,cost:0};e.research.push(r);}r.ready=s.week+q.weeks;r.cost=q.cost;}
 else if(a.command==='stock'||a.command==='trade'){const stock=a.command==='stock',list=stock?CORPORATIONS:COMMODITIES;if(!list.some(x=>x.id===a.id)||!Number.isInteger(a.quantity)||a.quantity!<1||a.quantity!>1e7||!['buy','sell'].includes(a.side!))throw Error('거래 대상·방향·수량을 확인하세요.');if(!stock&&!CORPORATIONS.some(c=>c.id===a.company))throw Error('교역 상대 기업을 선택하세요.');const q=a.quantity!,key=a.id!,price=stock?e.prices[key]:e.commodityPrices[key],fee=stock?(e.style==='financier'?.001:.002):.015;const held=stock?e.stocks[key]?.units??0:e.inventory[key]??0;if(a.side==='sell'&&held<q)throw Error('보유 수량이 부족합니다.');const logistics=e.alliances.some(x=>x.kind==='logistics'&&x.status==='active'&&x.end>s.week),discount=!stock&&logistics?.005:0;const amount=price*q*(a.side==='buy'?1+fee-discount:1-fee);money(s,(stock?'주식 ':CORPORATIONS.find(c=>c.id===a.company)!.name+' 교역 ')+list.find(x=>x.id===key)!.name+' '+(a.side==='buy'?'매수':'매도'),amount*(a.side==='buy'?-1:1));if(stock){const old=e.stocks[key]??{units:0,basis:0};e.stocks[key]={units:held+(a.side==='buy'?q:-q),basis:a.side==='buy'?old.basis+amount:old.basis*(held-q)/Math.max(1,held)};}else e.inventory[key]=held+(a.side==='buy'?q:-q);}
 else if(a.command==='alliance'){const t=terms(a),c=CORPORATIONS.find(c=>c.id===a.id),k=ALLIANCE_TYPES.find(k=>k.id===a.kind);if(!c||!k)throw Error('기업과 제휴 유형을 선택하세요.');const active=e.alliances.find(x=>x.company===c.id&&x.status==='active'),fee=active?ALLIANCE_TYPES.find(k=>k.id===active.kind)!.cost*active.scale*Math.max(0,active.end-s.week)*.1:0;money(s,c.name+' 제휴 계약·변경 정산',-(k.cost*t.scale*2*(e.style==='diplomat'?.8:1)+fee));e.alliances.forEach(x=>{if(x.company===c.id)x.status='ended';});e.alliances.push({id:id(s,c.id),company:c.id,kind:k.id,scale:t.scale,start:s.week,end:s.week+t.weeks,status:'active',incoming:!!a.club});const rival=e.rivals.find(x=>x.id===c.id)!;rival.relation=clamp(rival.relation+10);}
 else if(a.command==='endAlliance'){const p=e.alliances.find(x=>x.id===a.id&&x.status==='active');if(!p)throw Error('활성 제휴를 선택하세요.');money(s,'제휴 종료 정산',-ALLIANCE_TYPES.find(k=>k.id===p.kind)!.cost*p.scale*Math.max(0,p.end-s.week)*.1);p.status='ended';}
 else if(a.command==='campaign'){const t=terms(a),c=s.clubs.find(c=>c.id===a.club)||catalog.find(c=>c.id===a.club),linked=s.links.find(l=>l.id===a.club),k=CAMPAIGN_TYPES.find(k=>k.id===a.kind);if((!c&&!linked)||!k)throw Error('후원 구단과 방식을 선택하세요.');if(e.campaigns.length>=12&&!a.id)throw Error('동시 캠페인은 최대 12개입니다.');const old=e.campaigns.find(x=>x.id===a.id),exit=old?CAMPAIGN_TYPES.find(k=>k.id===old.kind)!.cost*old.scale*Math.max(0,old.end-s.week)*.1:0;money(s,'스포츠 마케팅 계약·변경 정산',-(k.cost*t.scale+exit));if(old)e.campaigns=e.campaigns.filter(x=>x.id!==old.id);e.campaigns.push({id:id(s,'campaign'),club:c?.id||linked!.id,name:c?.name||linked!.snapshot.name,kind:k.id,scale:t.scale,start:s.week,end:s.week+t.weeks,reach:k.reach*t.scale*(e.style==='marketer'?1.25:1)*(c?Math.min(2,.7+c.fans/1e5):1)});const own=s.clubs.find(x=>x.id===c?.id);if(own&&k.id==='stadium')own.stadium=s.name+' '+own.city+' Arena';}
 else if(a.command==='endCampaign'){const p=e.campaigns.find(x=>x.id===a.id);if(!p)throw Error('계약을 선택하세요.');money(s,'스폰서 종료 정산',-CAMPAIGN_TYPES.find(k=>k.id===p.kind)!.cost*p.scale*Math.max(0,p.end-s.week)*.1);e.campaigns=e.campaigns.filter(x=>x.id!==a.id);}
 else if(a.command==='respond'){const r=e.rivals.find(x=>x.id===a.id);if(!r)throw Error('경쟁 기업을 선택하세요.');if(r.lastResponse===s.week)throw Error('이번 주 대응을 이미 진행했습니다.');money(s,'경쟁사 대응·고객 유지 캠페인',-750000);r.pressure=clamp(r.pressure-(e.style==='diplomat'?25:15));r.relation=clamp(r.relation+5);r.lastResponse=s.week;}
 else if(a.command==='pr'){if(e.lastPR===s.week)throw Error('이번 주 홍보를 이미 진행했습니다.');money(s,'기업 소통·브랜드 홍보',-400000);s.reputation=clamp(s.reputation+3);e.trust=clamp(e.trust+2);e.reach=clamp(e.reach+3);e.lastPR=s.week;ensureBrand(s).awareness=Math.min(100,ensureBrand(s).awareness+8);}
 else if(a.command==='hearing'){if(!e.hearing)throw Error('응답할 소환이 없습니다.');money(s,'국회 소환 대응·사업 개선',-2e6);e.hearing=0;e.trust=clamp(e.trust+12);s.reputation=clamp(s.reputation+8);e.press.unshift({week:s.week,title:'경영진이 청문에 출석하고 사업 개선 계획을 발표했습니다.',delta:8,kind:'청문 대응'});}
 else throw Error('지원하지 않는 기업 경영 명령입니다.');
 return s;
}
export function settleEnterprise(s:State,catalog:NativeClub[]){const e=ensureEnterprise(s),cash=s.cash;let net=0;const book=(label:string,amount:number)=>{if(amount>=0)money(s,label,amount);else expense(s,label,-amount);net+=amount;};
 for(const c of CORPORATIONS){const r=e.rivals.find(r=>r.id===c.id)!;tickCorporation(s,e,c,r,catalog);const held=e.stocks[c.id];if(held?.units)book(c.name+' 주식 배당',held.units*e.prices[c.id]*c.dividend/52*(e.style==='financier'?1.08:1));}
 for(const c of COMMODITIES)e.commodityPrices[c.id]=Math.max(c.price*.45,Math.min(c.price*2,e.commodityPrices[c.id]*(.94+random(s,c.id+':commodity')*.12)));
 for(const r of e.research){if(r.ready>0&&r.ready<=s.week){r.level++;r.ready=0;s.reports.unshift({week:s.week,text:TECHNOLOGIES.find(t=>t.id===r.id)!.name+' Lv.'+r.level+' 연구 완료 · 라이선스 사업 개시'});}if(r.level){const income=r.level*65000*(e.style==='innovator'?1.15:1);book(TECHNOLOGIES.find(t=>t.id===r.id)!.name+' 기술 라이선스',income);book('기술 연구·유지 운영비',-r.level*18000);}}
 for(const a of e.assets){const p=PROJECTS.find(p=>p.id===a.project)!,city=CITIES.find(c=>c.id===a.city)!;if(a.ready>s.week){a.lastProfit=0;continue;}const tech=e.research.filter(r=>TECHNOLOGIES.find(t=>t.id===r.id)?.sector===p.sector).reduce((n,r)=>n+r.level,0),pressure=sectorPressure(e,p.sector);const income=a.cost*p.yield*city.demand*(1+(e.cityGrowth[a.city]||0))*(.7+s.reputation/200)*(1+tech*.06)*(1-pressure/500)*(1+(random(s,a.id)-.5)*p.risk*2)*(e.nationality===city.nation?1.05:1)*(e.style==='financier'&&['venture','property'].includes(p.kind)?1.08:e.style==='community'&&p.kind==='city'?1.08:1),cost=a.cost*.0011;a.lastProfit=Math.round(income-cost);book(city.name+' '+p.name+' 매출',income);book(city.name+' '+p.name+' 운영비',-cost);a.value=Math.max(a.cost*.5,a.value*(1+(random(s,a.id+':value')-.45)*.006));if(p.kind==='city'){e.cityGrowth[a.city]=Math.min(.4,(e.cityGrowth[a.city]||0)+.001);if(e.style==='community')s.reputation=clamp(s.reputation+.15);}}
 for(const a of e.alliances.filter(a=>a.status==='active')){if(a.end<s.week){a.status='ended';continue;}const k=ALLIANCE_TYPES.find(k=>k.id===a.kind)!,company=CORPORATIONS.find(c=>c.id===a.company)!;book(company.name+' '+k.name+' 매출',corporateAllianceRevenue(s,company.id,k.id,a.scale));book(company.name+' 제휴 분담금',-k.cost*a.scale);e.reach=clamp(e.reach+k.reach*a.scale*.1);if(k.id==='research'&&s.week%4===0)for(const r of e.research)if(r.ready>s.week+1)r.ready--;}
 e.campaigns=e.campaigns.filter(p=>p.end>=s.week);for(const p of e.campaigns){const k=CAMPAIGN_TYPES.find(k=>k.id===p.kind)!;book(p.name+' '+k.name+' 집행',-k.cost*p.scale);e.reach=clamp(e.reach+p.reach*.13);s.reputation=clamp(s.reputation+p.reach*.025);if(p.kind==='community')e.trust=clamp(e.trust+.5*p.scale);}
 settleCorporateBids(s,e,catalog,club=>!!linkedOwnership(s,club));
 if(s.week%8===0)incomingOffers(s);
 if(s.week%2===0){const severe=e.research.some(r=>r.id==='defense'&&r.level>0),roll=random(s,'press'),delta=roll<.26?-(severe?5:3):roll>.57?3:1,title=delta<0?(severe?'방위산업 계약 심사·사업 투명성 논란':'기업의 가격 정책과 사업 확장에 대한 비판 보도'):(e.assets.some(a=>a.ready<=s.week)?'지역 투자와 고용 성과에 대한 긍정 보도':'스포츠 포트폴리오와 브랜드 활동 보도');s.reputation=clamp(s.reputation+delta);e.trust=clamp(e.trust+delta*.6);e.press.unshift({week:s.week,title,delta,kind:delta<0?'비판 보도':'기업 뉴스'});}
 if(s.reputation<=8&&s.week-e.lastHearing>=13){e.hearing=s.week;e.lastHearing=s.week;e.press.unshift({week:s.week,title:'국회 소환 통지: 기업 경영과 지역 사업에 관한 청문 출석을 요청받았습니다.',delta:0,kind:'국회 소환'});s.reports.unshift({week:s.week,text:'기업 평판이 심각하게 악화되어 국회 소환 통지를 받았습니다. 기업·언론 화면에서 대응하세요.'});}if(e.hearing&&s.week>e.hearing+3){book('국회 소환 미대응·사업 감사 비용',-500000);s.reputation=clamp(s.reputation-1);}
 e.reach=clamp(e.reach*.992);e.reputationHistory.push({week:s.week,brand:s.reputation,trust:e.trust,reach:e.reach});e.reputationHistory=e.reputationHistory.slice(-104);e.press=e.press.slice(0,100);e.lastProfit=Math.round(net);return Math.round(net);
}
export function linkedOwnership(s:State,c:NativeClub){for(const l of s.links){if(l.game!==c.source)continue;if(!l.snapshot.founded&&l.snapshot.teamId===c.sourceId)return {label:'연동 구단 · 완전 소유',kind:'full',link:l.id};const a=l.snapshot.affiliates?.find(a=>a.teamId===c.sourceId);if(a)return {label:'공동 이사회 · '+(a.ownership==='consortium'?'공동 투자':'그룹 계열'),kind:a.ownership,link:l.id};}return null;}
export function acquisitionBlock(s:State,c:NativeClub){const linked=linkedOwnership(s,c);if(linked)return linked.label;if(s.clubs.some(o=>o.id===c.id))return '보유 구단';const e=ensureEnterprise(s),r=e.rivals.find(r=>r.clubs.includes(c.id));return r&&!s.sandbox?CORPORATIONS.find(c=>c.id===r.id)!.name+' 소유':null;}
export function rivalLeaguePressure(s:State,c:NativeClub,catalog:NativeClub[]){const e=ensureEnterprise(s);return e.rivals.reduce((sum,r)=>sum+r.clubs.filter(id=>catalog.find(x=>x.id===id)?.league===c.league).length*r.pressure/1500,0);}
