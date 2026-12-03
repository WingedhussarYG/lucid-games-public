/** Historic financial benchmarks in a fixed simulation currency, not live exchange rates.
 * The annual amounts are per club. Settle each component independently, once per
 * period and club. Rank is one-based. Omit rank until a position has been secured.
 * A commercial title bonus is always a modelled club receipt, never a player's prize.
 */
export type PayoutContext = {
  sport: string;
  league: string;
  team?: string;
  conference?: string;
  market?: number;
  clubs?: number;
  rank?: number;
  previousRank?: number;
  season?: number;
  regionalStage?: number;
  partner?: boolean;
  currency?: 'EUR' | 'USD';
};

type DistributionAccount = 'broadcast' | 'central';
type MeritAccount = 'prize' | 'central' | 'sponsor';
type Denomination = 'EUR' | 'USD' | 'GBP' | 'JPY' | 'KRW' | 'TWD' | 'AUD' | 'CAD';
const usdPerUnit: Record<Denomination, number> = {
  USD: 1, EUR: 1.10, GBP: 1.28, JPY: 1 / 150, KRW: 1 / 1400, TWD: 1 / 32, AUD: .67, CAD: .73,
};
const million = 1_000_000;
const finite = (value: number | undefined, fallback: number) =>
  typeof value === 'number' && Number.isFinite(value) ? value : fallback;
const clamp = (value: number, lo: number, hi: number) => Math.max(lo, Math.min(value, hi));
const normalized = (s = '') => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').normalize('NFC').trim().toLowerCase();

/** Uses cumulative rounding so all 12 months or 52 weeks sum to the annual amount. */
export function periodShare(annual: number, index: number, periods: number): number {
  if (!Number.isFinite(annual) || annual <= 0 || !Number.isInteger(periods) || periods < 1 ||
      !Number.isInteger(index) || index < 0 || index >= periods) return 0;
  const total = Math.round(annual);
  return Math.round(total * (index + 1) / periods) - Math.round(total * index / periods);
}


const plFees: [string, string, number][] = [
  ['364','리버풀 채석꾼',24.9], ['359','이즐링턴 나침반',24.2], ['ltfc','런던 템즈 FC',20.9],
  ['363','켄싱턴 급류',21.8], ['361','뉴캐슬 스콜',20.9], ['362','애스턴 첨탑',22.6],
  ['393','노팅엄 유성',18.5], ['331','브라이턴 직조공',13.7], ['349','본머스 바다코끼리',14.6],
  ['337','브렌트퍼드 스콜',12.9], ['370','풀럼 포도주장이',12.1], ['384','크로이던 전령',15.4],
  ['368','월턴 삼각기',13.7], ['371','웨스트햄 목련',15.4], ['360','맨체스터 길손',23.4],
  ['380','울버햄프턴 고원',12.9], ['367','토트넘 쥐가오리',20.2], ['375','찰흙포구 짐꾼',12.1],
  ['373','입스위치 카라칼',8.9], ['376','사우샘프턴 순록',9.7],
];
const plMerit = [53.1,50.4,47.7,45,42.4,39.8,37.1,34.5,31.9,29.1,26.5,23.8,21.2,18.6,15.9,13.3,10.7,7.9,5.3,2.6];





type ClubAnchor = [id: string, name: string, cashMillions: number, referencePlace: number];
const rightsAnchors: Record<string, ClubAnchor[]> = {
  'esp.1': [
    ['86','마드리드 벼락',157.92-13.42,2], ['83','바르셀로나 길잡이별',156.45-13.30,1],
    ['1068','마드리드 돌풍',108.17-9.76,3], ['93','빌바오 통장이',72.26-6.14,4],
    ['102','비야레알 맥',57.81-5.22,5], ['244','세비야 서벌',64.67-5.84,6],
    ['85','비고 급류',45.77-4.13,7], ['101','바예카스 족제비',42.70-3.85,8],
    ['97','팜플로나 등불',48.09-4.34,9], ['84','팔마 따오기',43.89-3.96,10],
    ['89','산세바스티안 거상',67.80-6.12,11], ['94','발렌시아 폭풍',52.53-4.74,12],
    ['2922','헤타페 탐광꾼',45.46-4.10,13], ['88','코르네야 웜뱃',43.42-3.92,14],
    ['96','비토리아 도토리',43.46-3.92,15], ['9812','지로나 오릭스영양',55.64-5.02,16],
    ['243','세비야 봉화',63.95-5.77,17], ['17534','레가네스 길손',39.93-3.60,18],
    ['98','라스팔마스 임팔라',40.63-3.67,19], ['95','바야돌리드 왜가리',41.53-3.75,20],
  ],
  'ger.1': [['124','도르트문트 뒷부리장다리',89.250,4]],
  'ita.1': [['110','밀라노 나침반',81.9,2], ['114','나폴리 바다제비',67.8,1], ['111','토리노 노간주',67.7,4], ['103','밀라노 이안류',67.3,8]],
  'fra.1': [['160','파리 지도장이',35.1,1], ['3236','르아브르 선발대',7,15]],
};

const soccerEstimates: Record<string, [meanMediaEURm: number, firstMeritEURm: number]> = {
  'eng.2':[7.0,1.0], 'esp.1':[43,8], 'esp.2':[6,1.8], 'ger.1':[48,9], 'ger.2':[12,2.5],
  'ita.1':[37,7], 'ita.2':[4,1.1], 'fra.1':[12,3], 'fra.2':[3,.6], 'por.1':[7,1.5],
  'ned.1':[7,1.8], 'sco.1':[1.5,2.5], 'bel.1':[4,1], 'tur.1':[6,2],
  'bra.1':[14,5], 'arg.1':[1.8,.4], 'usa.1':[5,.12], 'jpn.1':[1.65,1.8],
  'ksa.1':[5,1.7], 'mex.1':[8,1.8], 'chn.1':[.9,.35], 'rsa.1':[.9,.85],
  'ind.1':[.6,.35], 'aus.1':[.55,.24], 'kor.1':[.7,.32], 'kor.2':[.25,.065], 'egy.1':[1.0,.4],
};
const soccerAliases: Record<string, string> = {
  'english crown division':'eng.1',
  'english second division':'eng.2',
  'spanish primera':'esp.1',
  'spanish segunda':'esp.2',
  'german erste liga':'ger.1',
  'german zweite liga':'ger.2',
  'italian prima serie':'ita.1',
  'italian seconda serie':'ita.2',
  'french division 1':'fra.1',
  'french division 2':'fra.2',
  'portuguese first division':'por.1',
  'dutch first division':'ned.1',
  'scottish first division':'sco.1',
  'belgian first division':'bel.1',
  'turkish first division':'tur.1',
  'brazilian primeira serie':'bra.1',
  'argentine primera division':'arg.1',
  'afd':'usa.1',
  'japanese first division':'jpn.1',
  'saudi first division':'ksa.1',
  'mexican primera division':'mex.1',
  'chinese first division':'chn.1',
  'south african first division':'rsa.1',
  'indian first division':'ind.1',
  'australian first division':'aus.1',
  'k디비전 1':'kor.1',
  'k디비전 2':'kor.2',
  '이집트 퍼스트 디비전':'egy.1',
};

type Raw = { units: Denomination; media: number; digital?: number; regular?: number; trophy?: number;
  distribution?: DistributionAccount; merit?: MeritAccount };
const zero: Raw = {units:'USD',media:0};
const placeShare = (rank: number, clubs: number) => rank ? (clubs + 1 - rank) / clubs : 0;
const teamMatches = (key: string, id: string, name: string) => key === normalized(id) || key === normalized(name);
function soccer(league: string, team: string, audience: number, rank: number, clubs: number): Raw {
  const code = soccerAliases[league.split('·').pop()!.trim()] || league;
  const share = placeShare(rank,clubs);
  if (code === 'eng.1') {
    const fee = plFees.find(([id,name]) => teamMatches(team,id,name))?.[2] ?? 8.9 + 8 * audience;


    return {units:'GBP', media:(89+fee)*million,
      regular:rank ? plMerit[Math.round((rank-1)/(clubs-1)*(plMerit.length-1))]*million : 0};
  }
  if (code === 'jpn.1') {


    return {units:'JPY',media:275*million,regular:([0,300,120,60][rank]??0)*million,distribution:'central'};
  }
  const projection = soccerEstimates[code];
  if (!projection) return zero;
  const [base,merit]=projection;
  const anchor=rightsAnchors[code]?.find(([id,name]) => teamMatches(team,id,name));
  const historicalField = code==='fra.1'||code==='ger.1' ? 18 : 20;
  const media=anchor ? anchor[2]-merit*placeShare(anchor[3],historicalField) : base*(.7+.6*audience);
  if(code==='kor.1'||code==='kor.2'){

    const awards=code==='kor.1' ? [0,500,200] : [0,100,50];
    return {units:'KRW',media:media*million*usdPerUnit.EUR/usdPerUnit.KRW,regular:(awards[rank]??0)*million};
  }
  if(['usa.1','mex.1','arg.1','aus.1'].includes(code))
    return {units:'EUR',media:media*million,regular:merit*.2*share*million,
      trophy:rank===1?merit*.8*million:0,merit:code==='usa.1'?'sponsor':'prize'};
  return {units:'EUR',media:media*million,regular:merit*share*million};
}


const localBaseballMarket: [code: string, name: string, localUSDm: number][] = [
  ['ART','애리조나 타작꾼',68], ['BAC','볼티모어 지도장이',61], ['BOB','보스턴 파도',97],
  ['CHH','시카고 추수꾼',99], ['CHB','시카고 꼬치고기',60], ['CIK','신시내티 물총새',48],
  ['CLP','클리블랜드 탐광꾼',55], ['COG','콜로라도 간헐천',57], ['DEH','디트로이트 미늘창',60],
  ['HOW','휴스턴 바다코끼리',73], ['KAC','캔자스시티 나침반',45], ['LOM','로스앤젤레스 마멋',112],
  ['LOR','로스앤젤레스 이안류',196], ['MAU','마이애미 오로라',49], ['MIS','밀워키 석공',33],
  ['MIF','미네소타 숲지기',42], ['NEI','뉴욕 아이벡스',88], ['NET','뉴욕 폭풍',143],
  ['SAW','Sacramento Wombats',53], ['PHO','필라델피아 범고래',125], ['PIW','피츠버그 길손',61],
  ['SAG','샌디에이고 골렘',47], ['SAL','샌프란시스코 길잡이별',92], ['SEG','시애틀 가젤',100],
  ['STN','세인트루이스 일각고래',59], ['TAM','탬파베이 고원',56], ['TEC','텍사스 켄타우로스',111],
  ['WAW','워싱턴 굴뚝새',61],
];
function baseball(league: string, team: string, audience: number, rank: number): Raw {
  if(league==='glb'){


    const local=localBaseballMarket.find(([code,name])=>teamMatches(team,'GLB_'+code,name))?.[2]??72;
    const media=teamMatches(team,'GLB_ATS','애틀랜타 스핑크스') ? 188.586 : 65+local*(.9+.2*audience);
    return {units:'USD',media:media*million,trophy:rank===1?(1+3*audience)*million:0,merit:'sponsor'};
  }
  if(league==='kdl'||league==='독립 야구'){



    const playoffShares = [0,.50,.24,.14,.09,.03];
    return {units:'KRW',media:99e9/10*.85,regular:rank===1?1.75e9:0,
      trophy:(playoffShares[rank]??0)*7e9};
  }
  if(league==='jdl'){

    const carp=team==='jdl_c'||/hiroshima|히로시마|도요 카프/.test(team);
    return {units:'JPY',media:(carp?1.4:.65+1.5*audience)*1e9,
      trophy:rank===1?45*million:0,merit:'sponsor'};
  }
  if(league==='tdl'){

    return {units:'TWD',media:41*million*(.8+.4*audience),trophy:rank===1?3*million:0,merit:'sponsor'};
  }
  return zero;
}

function americanFootball(league: string, conference:string, rank:number): Raw {

  if(league.startsWith('agl')) return {units:'USD',media:432.6*million,distribution:'central',
    trophy:rank===1?3*million:0,merit:'sponsor'};



  if(league.startsWith('cgl'))return {units:'CAD',media:6.9*million,distribution:'central',
    trophy:rank===1?260000:0,merit:'sponsor'};
  if(league.startsWith('arf'))return {units:'AUD',media:16.75*million,distribution:'central',
    trophy:rank===1?500000:0,merit:'sponsor'};
  if(league!=='cfb') return zero;


  const conferenceMeans:Record<string,number>={dsc:72.4,'lakes ten':77,'plains 12':43,asc:44,'coast-12':8,
    continental:8,'high range':6,'sun coast':3,mlc:2.3,ucc:2,cd2:.65,independent:12};
  const distribution=(conferenceMeans[conference]??4)*million*.68;
  return {units:'USD',media:distribution,distribution:'central',
    trophy:rank===1?Math.min(1e6,distribution*.04):0,merit:'sponsor'};
}

function racing(league:string,rank:number,clubs:number):Raw{
  if(league==='gp1'||league==='grand prix one'){

    const pool=1.4e9, base=Math.floor(pool*.55/clubs), performance=pool-base*clubs;
    const weight=clubs*(clubs+1)/2;
    const through=(i:number)=>i*(2*clubs+1-i)/2;
    const merit=rank?Math.round(performance*through(rank)/weight)-Math.round(performance*through(rank-1)/weight):0;
    return {units:'USD',media:base,regular:merit,distribution:'central'};
  }

  if(league.includes('usow'))return {units:'USD',media:1.2*million,regular:rank===1?250000:0,distribution:'central'};
  if(/wes|naes/.test(league))return {units:'USD',media:180000,regular:rank===1?125000:0,distribution:'central',merit:'sponsor'};
  return zero;
}

function esports(league:string, audience:number, previousRank:number, clubs:number, rank:number, input:PayoutContext):Raw{



  const baseline:Record<string,number>={lxk:702.2*million*usdPerUnit.KRW,lxn:600000,lxe:550000,
    lxc:650000,lxp:320000,lxb:280000};
  if(!(league in baseline))return zero;
  const partner=input.partner!==false;
  const stipend=partner?baseline[league]*.65:0, digitalPool=partner?baseline[league]-stipend:0;
  const performance=previousRank?2*(clubs+1-previousRank)/(clubs+1):1;
  const stage=input.regionalStage??3;
  if((input.season??2026)>=2026&&['lxk','lxe','lxn'].includes(league)){

    const domesticReserve=digitalPool*.35*.60;
    const digital=digitalPool*(.5+.35*.4*performance+.15*(.5+audience));
    const placement=[0,.45,.25,.18,.12];
    const trophy=stage===3?domesticReserve*clubs*(placement[rank]??0):0;
    return {units:'USD',media:stipend,digital,trophy,distribution:'central',merit:'central'};
  }
  const digital=digitalPool*(.5+.35*performance+.15*(.5+audience));






  const tables:Record<string,number[][]>={
    lxc:[[0,700,400,250,150,50,50],[0,1300,700,300,200,150,150],[0,1700,1000,600,300,200,200]],
    lxb:[[0,10,6,4],[0,18,14,10,8,6,4],[0,18,14,10,8,6,4]],
    lxp:[[0,26.4,16,11.2,8,5.6,5.6,4,3.2],[0,26.4,16,11.2,8,5.6,5.6,4,3.2],[0,26.4,16,12,8,5.6,4.8,4,3.2]],
  };
  if((input.season??2026)>=2026&&tables[league]){
    const prizes=tables[league][stage-1]??[];
    return {units:'USD',media:stipend,digital,trophy:(prizes[rank]??0)*1000/(league==='lxc'?7:1),distribution:'central'};
  }
  const lxk=stage===3?[0,300,150,75,37.5]:[];
  const regional=[0,1,.5,.25,.125];
  const trophy=league==='lxk'?(lxk[rank]??0)*million*usdPerUnit.KRW:
    (regional[rank]??0)*baseline[league]*.30;
  return {units:'USD',media:stipend,digital,trophy,distribution:'central'};
}

function otherPortfolio(sport:string,league:string,team:string,audience:number,rank:number):Raw{



  if(sport==='basketball'&&league==='apb')return {units:'USD',
    media:(155+(/new-york-impalas|뉴욕 임팔라/.test(team)?123.7:9+65*audience))*million,
    trophy:rank===1?2*million:0,merit:'sponsor'};
  if(sport==='hockey'&&league==='aph')return {units:'USD',
    media:(27+(/new-york-sextants|뉴욕 육분의/.test(team)?39.3:4+26*audience))*million,
    trophy:rank===1?750000:0,merit:'sponsor'};
  const otherUSDm:Record<string,number>={'khb':.65,'eurohoops':2.6,'j.hoops premier':1.6,
    'j.hoops one':.5,'j.hoops next':.17,eah:1.2,'asia ice circuit':.12,
    'england rugby premier':3.2,'france rugby elite':6.5,'france rugby d2':1.3,'union rugby series':2.8,
    'pacific rugby series':2.8,'north america rugby league':.25,'americas rugby series':.16,
    'japan rugby top division':.85,'new zealand provincial cup':.4,'south africa shield':.32,'cape provincial cup':.12,
    'korean rugby union league · 가상':.04};
  const mean=otherUSDm[league];
  return mean ? {units:'USD',media:mean*million*(.75+.50*audience),
    trophy:rank===1?mean*million*.15:0,merit:'sponsor'} : zero;
}

export function leaguePayout(input:PayoutContext) {
  const sport=normalized(input.sport),league=normalized(input.league);
  const team=normalized(input.team).replace(/^(touchline-manager|dugout-manager|gridiron-manager|e-champion-manager|pit-manager):/,'');
  const audience=clamp(finite(input.market,50),0,100)/100;
  const defaultTeams = sport==='racing'||sport==='esports'?10:20;
  const clubs=clamp(Math.trunc(finite(input.clubs,defaultTeams)),2,512);
  const validRank=(n:number|undefined)=>n!==undefined && Number.isInteger(n) && n>=1 && n<=clubs ? n:0;
  const rank=validRank(input.rank);
  let raw:Raw;
  switch(sport){
    case 'football': raw=soccer(league,team,audience,rank,clubs);break;
    case 'baseball': raw=baseball(league,team,audience,rank);break;
    case 'canadian-football': case 'australian-football': case 'football-us': raw=americanFootball(league,normalized(input.conference),rank);break;
    case 'racing': raw=racing(league,rank,clubs);break;
    case 'esports': raw=esports(league,audience,validRank(input.previousRank),clubs,rank,input);break;
    default: raw=otherPortfolio(sport,league,team,audience,rank);
  }
  const currency=input.currency??(sport==='football'?'EUR':'USD');
  const convert=(amount=0)=>Math.max(0,Math.round(amount*usdPerUnit[raw.units]/usdPerUnit[currency]));
  return {currency, annualMedia:convert(raw.media), annualDigital:convert(raw.digital),
    distributionAccount:raw.distribution??'broadcast' as DistributionAccount,
    regularAward:convert(raw.regular), championshipAward:convert(raw.trophy),
    meritAccount:raw.merit??'prize' as MeritAccount};
}
