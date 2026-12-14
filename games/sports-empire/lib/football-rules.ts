import type {NativeClub} from './empire-game';

export type FootballLeague='CGL'|'ARF';
export type FootballSport='canadian-football'|'australian-football';
export const FOOTBALL_RULES={
 CGL:{version:'CGL-2026.1',sport:'canadian-football' as FootballSport,label:'캐나다식 축구',currency:'CAD',fxUSD:.74,teams:9,games:18,rounds:21,startWeek:23,finalWeek:46,fieldPlayers:12,matchRoster:45,playerCap:6330514,capBase:6280514,capAdjustment:50000,asaCap:110000,softCap:0,
  field:'110 × 65야드 · 엔드존 각 20야드',clock:'15분 × 4쿼터 · 3다운 10야드',scoring:'터치다운 6 · 필드골 3 · 세이프티 2 · 루주 1 · 컨버트 1/2',
  rosterNote:'45명·QB 3명·National 22명·Global 2명을 확보하는 보수적 AI 편성. National 선발 8명을 사용하며 Nationalized American 예외를 소모하지 않습니다. 세부 2026 비율·예외는 추가 확인 대상입니다.',
  capNote:'C$6,330,514 · 게임 설정 상한.',
  sources:[['2026 경기규칙',''],['2026 연장전 확정',''],['선수 캡 기준',''],['2027 변경 예정','']]
 },
 ARF:{version:'ARF-2026.1',sport:'australian-football' as FootballSport,label:'호주식 축구',currency:'AUD',fxUSD:.66,teams:18,games:23,rounds:25,startWeek:10,finalWeek:39,fieldPlayers:18,matchRoster:23,playerCap:18293194,capBase:18293194,capAdjustment:0,asaCap:1267304,softCap:8425000,
  field:'타원형 · 경기장별 치수',clock:'20분 × 4쿼터 + 중단시간 · 교체 벤치 5명',scoring:'골 6 · 비하인드 1 · 골.비하인드 (총점)',
  rosterNote:'Primary 38명 + Category A 4명 + Category B 2명. Category B는 승격 후 출전. 18명 출전·5명 교체. 국적 쿼터 없이 등록 경로와 아카데미 권리를 구분합니다.',
  capNote:'2026 CBA TPP·ASA. 경기부서 기본 soft cap A$8.425M. 구단별 특별 조정·제외와 부담금 세율은 간소화한 게임 규칙을 사용합니다.',
  sources:[['2026 ARF 선수·등록 규정',''],['2026 와일드카드',''],['CBA 2023–2027',''],['경기부서 캡 조정','']]
 }
} as const;

export function footballLeague(c:Pick<NativeClub,'id'|'league'>):FootballLeague|undefined{
 // Stable catalog IDs remain authoritative after a club is renamed.
 if(c.id.startsWith('football-us:CGL:'))return 'CGL';
 if(c.id.startsWith('football-us:ARF:'))return 'ARF';
 return undefined;
}
export function footballCalendar(week:number){return {season:2026+Math.floor((Math.max(1,week)-1)/52),week:(Math.max(1,week)-1)%52+1};}
export function footballDate(week:number){const c=footballCalendar(week);return new Date(Date.UTC(c.season,0,1+(c.week-1)*7)).toISOString().slice(0,10);}
export const footballMoney=(n:number,league:FootballLeague)=>new Intl.NumberFormat('en-US',{style:'currency',currency:FOOTBALL_RULES[league].currency,maximumFractionDigits:0}).format(n);
export function footballDivision(id:string){return /:(hamilton|toronto|ottawa|montreal)-/.test(id)?'동부':'서부';}
export function footballGovernance(c:Pick<NativeClub,'id'|'league'>){
 const league=footballLeague(c);
 if(league==='CGL')return /:(saskatchewan-roughriders|winnipeg-blue-bombers)$/.test(c.id)?'community':'private';
 if(league==='ARF')return /:(gold-coast-suns|greater-western-sydney-giants|adelaide-crows)$/.test(c.id)?'league':/:(fremantle-dockers|west-coast-eagles)$/.test(c.id)?'commission':'members';
 return 'private';
}
export const GOVERNANCE_LABEL={private:'민간 소유',community:'지역사회 소유',league:'리그 기반 운영',commission:'지역 위원회 소유',members:'회원 기반 운영'};
export function footballForms(c:Pick<NativeClub,'id'|'league'>){return footballGovernance(c)==='private'?null:['supporters','management','foundation'];}
export function footballFictional(c:NativeClub){return c.footballOwnership==='legacy-fictional'||c.footballOwnership==='sandbox-fictional';}
export function footballDistributionRate(c:NativeClub):number|undefined{
 if(!footballLeague(c)||footballGovernance(c)==='private'||footballFictional(c))return undefined;
 return c.acquisition?.kind==='management'?Math.min(.2,(c.acquisition.profitShare??20)/100):0;
}
export function footballAssetShare(c:NativeClub){return footballLeague(c)&&footballGovernance(c)!=='private'&&!footballFictional(c)?0:(c.acquisition?.share??100)/100;}
export const clamp=(x:number,lo:number,hi:number)=>Math.max(lo,Math.min(hi,x));
// Ratings, fatigue and staff levels are stored to 4 decimals; float noise beyond that only made saves larger.
export const r4=(x:number)=>Math.round(x*1e4)/1e4;
// Players retire at the end of their contract from this age. Released players who find no club within a game year (52 weeks) leave too.
export const RETIREMENT_AGE=35,FREE_AGENT_WEEKS=52;
export function seededRandom(key:string){let seed=2166136261;for(const c of key)seed=Math.imul(seed^c.charCodeAt(0),16777619)>>>0;return ()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296;};}

export type FootballPlayer={number?:number;id:string;name:string;age:number;nationality:string;role:string;rating:number;potential:number;eligibility:'National'|'American'|'Global'|'Open';nationalizedAmerican:boolean;list:'active'|'practice'|'primary'|'rookieA'|'rookieB';route:string;salary:number;capCharge:number;asa:number;contractEnd:number;injuryWeeks:number;fatigue:number;academyRight?:string;generated:true};
// A released player keeps only a name until the free-agent review; since is the absolute game week of the release.
export type FreeAgent={id:string;name:string;team:string;since:number};
export type DraftPick={id:string;league:FootballLeague;season:number;round:number;originalClub:string;owner:string;kind:'Canadian'|'Global'|'National'|'Rookie';used?:boolean;playerId?:string};
export type FootballPolicy={playerBudget:number;departmentBudget:number;asaBudget:number;recruitment:'balanced'|'youth'|'contend';membershipPrice:number;headCoach:number;generalManager:number};
export type FootballTeam={renewBy?:'coach'|'gm';id:string;players:FootballPlayer[];policy:FootballPolicy;members:number;seasonTicketHolders:number;memberRetention:number;memberNew:number;memberLost:number;lastMembershipSeason?:number;fatigue:number;cashFloorWeeks:number;footballDebt:number;footballDebtInterest:number;priorRank:number;draftRights:{playerId:string;kind:string;season:number}[];transactions:{week:number;text:string}[];titles:number;authority:'empire'|'linked-manager'};
export type ScoreKind='TD'|'FG'|'S'|'R'|'C1'|'C2'|'G'|'B'|'MISS'|'TURNOVER';
export type ScoreEvent=[number,0|1,ScoreKind];
export type FootballScore={points:number;goals:number;behinds:number;quarters:number[]};
export type FootballMatch={id:string;week:number;round:string;home:string;away:string;phase:'regular'|'playoff';neutral?:boolean;result?:{home:FootballScore;away:FootballScore;events:ScoreEvent[];overtime:number;winner:string|null;attendance:number;injuries:{playerId:string;teamId:string;weeks:number}[];authority:'empire'|'linked-manager'}};
export type FootballStanding={id:string;played:number;wins:number;draws:number;losses:number;for:number;against:number;points:number;percentage:number};
export type FootballSeason={league:FootballLeague;season:number;rulesVersion:string;lastWeek:number;teams:Record<string,FootballTeam>;fixtures:FootballMatch[];picks:DraftPick[];playoffSeeds?:string[];champion?:string;offseasonDone?:boolean;freeAgents?:FreeAgent[];history:{season:number;champion:string;table?:FootballStanding[];draftOrder?:string[]}[]};
export type FootballState={version:1;leagues:Partial<Record<FootballLeague,FootballSeason>>};
