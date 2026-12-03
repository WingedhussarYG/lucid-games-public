import {CORPORATION_BY_ID,CORPORATE_NATIONS,type Corporation} from './corporations';
import {footballLeague,footballGovernance} from './football-rules';
import type {State,NativeClub} from './empire-game';
import type {Enterprise} from './enterprise';
// Korean subject particle after a company name: 가 after a vowel-final syllable, 이 otherwise (Latin names take 이).
const subjectParticle=(name:string)=>{const ch=name.charCodeAt(name.length-1);return ch>=0xAC00&&ch<=0xD7A3&&(ch-0xAC00)%28===0?'가':'이';};

export type CorporateRival={id:string;budget:number;pressure:number;relation:number;clubs:string[];lastResponse:number;technology?:number;businessAssets?:number;brand?:number;lastDecision?:number;lastAction?:string;lastProfit?:number};
export type CorporateBid={club:string;rival:string;premium:number;expires:number;cost?:number};
const clamp=(n:number,min=0,max=100)=>Math.max(min,Math.min(max,n));
const hash=(s:string)=>{let n=2166136261;for(const c of s)n=Math.imul(n^c.charCodeAt(0),16777619);return n>>>0;};
const random=(s:State,key:string)=>(hash(s.seed+':'+s.week+':'+key)%100000)/100000;
export function ensureCorporateAI(r:CorporateRival){r.technology??=0;r.businessAssets??=0;r.brand??=20;r.lastDecision??=0;r.lastAction??='사업 계획 검토';r.lastProfit??=0;return r;}
export function newCorporateRival(c:Corporation):CorporateRival{return ensureCorporateAI({id:c.id,budget:c.budget,pressure:20,relation:50,clubs:[],lastResponse:0});}
const committed=(e:Enterprise,r:CorporateRival,catalog:NativeClub[])=>e.bids.filter(b=>b.rival===r.id).reduce((n,b)=>n+(b.cost??(catalog.find(c=>c.id===b.club)?.price??0)*(1+b.premium)),0);

export function tickCorporation(s:State,e:Enterprise,c:Corporation,r:CorporateRival,catalog:NativeClub[]){
 ensureCorporateAI(r);
 const weekly=c.annualRevenue/52*c.operatingMargin*(.8+random(s,c.id+':sales')*.4)*(1+r.technology!*.025)*(1+(r.brand!-20)/250)+r.businessAssets!*.0015;
 r.lastProfit=Math.round(weekly);r.budget=Math.round(r.budget+weekly);
 if(s.week%4===hash(c.id)%4&&r.lastDecision!==s.week){
  r.lastDecision=s.week;
  const available=Math.max(0,r.budget-c.budget*c.reserve-committed(e,r,catalog));
  if(available<500000){r.lastAction='현금 유보 · 신규 지출 보류';}
  else {
   const research=r.technology!>=10?0:c.research,marketing=r.brand!>=100?0:c.marketing,total=research+c.investment+marketing,roll=random(s,c.id+':strategy')*total;
   if(roll<research){const cost=Math.min(available*.08,c.budget*.045);r.budget-=cost;r.technology=Math.min(10,r.technology!+.35+c.research*.6);r.lastAction='기술 연구개발 투자';}
   else if(roll<research+c.investment){const cost=Math.min(available*.12,c.budget*.06);r.budget-=cost;r.businessAssets!+=cost;r.lastAction=c.personality==='conservative'?'장기 수익 자산 투자':c.personality==='resource'?'자원·인프라 투자':'생산·사업 기반 확대';}
   else {const cost=Math.min(available*.04,c.budget*.02);r.budget-=cost;r.brand=clamp(r.brand!+2+c.marketing*6);r.lastAction='브랜드·시장 홍보 투자';}
  }
 }
 const target=12+c.acquisition*24+r.technology!*2.1+r.brand!*.12-Math.max(0,r.relation-50)*.45;
 r.pressure=clamp(r.pressure*.92+target*.08+(random(s,c.id+':pressure')-.5)*3);
 const market=(random(s,c.id+':stock')-.48)*2*c.volatility+(r.technology!*.00015)+(r.lastProfit!/Math.max(c.marketCap,1))*.12;
 e.prices[c.id]=Math.max(5,Math.round(e.prices[c.id]*(1+clamp(market,-.12,.12))*100)/100);
 r.budget=Math.round(Math.max(0,r.budget));
}

const LEAGUE_NATION:Record<string,string>={EPL:'GBR',ENL:'GBR',CHAMPIONSHIP:'GBR',Primera:'ESP',BUNDESLIGA:'GER',SERIE_A:'ITA',LIGUE_1:'FRA',AFD:'USA',K1:'KOR',K2:'KOR',KLEAGUE1:'KOR',KLEAGUE2:'KOR',KDL:'KOR',JDL:'JPN',J1:'JPN',J2:'JPN',CSL:'CHN',GLB:'USA',AGL:'USA',APB:'USA',APH:'USA',CGL:'CAN',ARF:'AUS',B_LEAGUE:'JPN',KHB:'KOR'};
const CITY_NATION:Record<string,string>={'서울':'KOR','부산':'KOR','도쿄':'JPN','런던':'GBR','마드리드':'ESP','뉴욕':'USA','오스틴':'USA','시카고':'USA','보스턴':'USA','밀라노':'ITA','옥스퍼드':'GBR'};
const FLAG_NATION:Record<string,string>={'🇰🇷':'KOR','🇯🇵':'JPN','🇨🇳':'CHN','🇺🇸':'USA','🇬🇧':'GBR','🇩🇪':'GER','🇫🇷':'FRA','🇮🇹':'ITA','🇪🇸':'ESP','🇳🇱':'NED','🇨🇭':'SUI','🇦🇺':'AUS','🇨🇦':'CAN','🇧🇷':'BRA','🇲🇽':'MEX','🇮🇳':'IND','🇦🇪':'UAE','🇸🇦':'SAU'};
const COUNTRY_NAMES:Record<string,string>={...Object.fromEntries(Object.entries(CORPORATE_NATIONS).map(([id,name])=>[name,id])),'한국':'KOR','잉글랜드':'GBR','스코틀랜드':'GBR','포르투갈':'POR','벨기에':'BEL','튀르키예':'TUR','아르헨티나':'ARG','남아프리카공화국':'RSA','이집트':'EGY'};
export function clubMarket(c:NativeClub){
 const league=c.league||'',prefix=league.split(' · ')[0],native=CITY_NATION[c.city]||FLAG_NATION[c.city]||COUNTRY_NAMES[c.city]||COUNTRY_NAMES[prefix];if(native)return native;
 if(['APB','APH','GLB'].includes(league)&&/Toronto|Vancouver|Montreal|Montréal|Ottawa|Calgary|Winnipeg|Edmonton|토론토|밴쿠버|몬트리올|오타와|캘거리|위니펙|에드먼턴/i.test(c.name+' '+c.city))return 'CAN';
 if(prefix==='AGL')return 'USA';if(prefix==='CGL')return 'CAN';if(prefix==='ARF')return 'AUS';if(league.startsWith('J.HOOPS'))return 'JPN';
 return LEAGUE_NATION[league.toUpperCase().replace(/[ -]/g,'_')]||'';
}
export function corporateClubFit(c:Corporation,club:NativeClub,s:State){
 const market=clubMarket(club),local=market===c.nation?1.8:c.markets.includes(market)?1.4:1,sport=c.sports.includes(club.sport)?1.6:1,sameLeague=club.league&&s.clubs.some(x=>x.league===club.league)?1.25:1;
 const value=c.personality==='turnaround'?Math.max(.5,Math.min(3,120e6/Math.max(club.price,1))):c.personality==='brand'?1+Math.min(2,club.fans/100000):1;
 return local*sport*sameLeague*value;
}
export function canCorporateOwn(club:NativeClub){return club.league!=='CFB'&&(!footballLeague(club)||footballGovernance(club)==='private');}
function weighted<T>(items:T[],weight:(item:T)=>number,roll:number){const total=items.reduce((n,x)=>n+weight(x),0);let cursor=roll*total;for(const x of items){cursor-=weight(x);if(cursor<0)return x;}return items.at(-1);}
export function settleCorporateBids(s:State,e:Enterprise,catalog:NativeClub[],linked:(club:NativeClub)=>boolean){
 const owned=new Set([...s.clubs.map(c=>c.id),...e.rivals.flatMap(r=>r.clubs)]);
 for(const b of e.bids.filter(b=>b.expires<=s.week)){
  const r=e.rivals.find(r=>r.id===b.rival),club=catalog.find(c=>c.id===b.club),company=CORPORATION_BY_ID.get(b.rival),cost=b.cost??(club?.price??0)*(1+b.premium);
  if(r&&club&&company&&!owned.has(club.id)&&!linked(club)&&canCorporateOwn(club)&&r.budget>=cost){r.budget=Math.round(r.budget-cost);r.clubs.push(club.id);owned.add(club.id);r.lastAction=club.name+' 인수 완료';r.lastDecision=s.week;s.reports.unshift({week:s.week,text:company.name+subjectParticle(company.name)+' '+club.name+' 인수전에서 승리했습니다.'});}
 }
 e.bids=e.bids.filter(b=>b.expires>s.week);
 if(s.week%4!==0)return;
 const used=new Set(e.bids.map(b=>b.rival));
 const pool=catalog.filter(c=>!owned.has(c.id)&&!linked(c)&&canCorporateOwn(c)&&!e.bids.some(b=>b.club===c.id));
 // Keep market pressure bounded as the number of companies grows.
 for(let slot=0;slot<2&&e.bids.length<3;slot++){
  const eligible=e.rivals.filter(r=>{const c=CORPORATION_BY_ID.get(r.id);return c&&!used.has(r.id)&&pool.some(club=>club.price*(1+c.premium)<r.budget-c.budget*c.reserve-committed(e,r,catalog));});
  const r=weighted(eligible,r=>CORPORATION_BY_ID.get(r.id)!.acquisition*(.75+random(s,r.id+':intent')*.5),random(s,'bidder:'+slot));if(!r)break;
  const c=CORPORATION_BY_ID.get(r.id)!,premium=Math.round(c.premium*(.85+random(s,c.id+':premium')*.3)*1000)/1000,available=r.budget-c.budget*c.reserve-committed(e,r,catalog);
  const choices=pool.filter(club=>club.price*(1+premium)<=available&&!e.bids.some(b=>b.club===club.id));
  const target=weighted(choices,club=>corporateClubFit(c,club,s),random(s,c.id+':target'));used.add(r.id);if(!target)continue;
  e.bids.push({club:target.id,rival:r.id,premium,expires:s.week+3,cost:Math.round(target.price*(1+premium))});r.lastAction=target.name+' 인수 입찰';r.lastDecision=s.week;
  s.reports.unshift({week:s.week,text:c.name+subjectParticle(c.name)+' '+target.name+' 인수전에 참여했습니다. '+Math.round(premium*100)+'% 경쟁 프리미엄 · 3주 안에 대응하세요.'});
 }
}
