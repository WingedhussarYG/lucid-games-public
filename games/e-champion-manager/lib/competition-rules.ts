import {club, LEAGUES} from './catalog';
import type {GameState} from './types';

export const COMPETITION_AUDIT_DATE='2026-10-16';
export const seasonDay=(s:Pick<GameState,'year'>,month:number,day:number)=>Math.round((Date.UTC(s.year,month-1,day)-Date.UTC(s.year,0,1))/86400000);
export const COMPETITION_RULES={
 'First-Clash':{name:'First Clash',window:'03.16–03.22',detail:'6개 지역 8팀. LXK·LXC 각 2팀, 나머지 각 1팀. 2개 조에서 4강 진출, 전 경기 BO5.',source:''},
 Americas:{name:'Americas Cup',window:'03.04–03.08',detail:'LXN·LXB 첫 대회 2·3위. 4팀 더블 엘리미네이션, 첫 경기 BO3·이후 BO5. 우승팀 부트캠프 성장 보상, 제니스 출전권 없음.',source:''},
 MSC:{name:'MSC',window:'06.28–07.12',detail:'11팀 중 7팀 본선 직행, 4팀 플레이인에서 1팀 진출. MSC 상위 두 지역의 제니스 출전권 추가.',source:''},
 GEC:{name:'Global Esports Cup',window:'07.15–07.19',detail:'6개 지역 예선과 직행 시드로 16팀 선발. 4개 GSL 조 → 8강·3위전·결승. 지역 예선은 수록 구단으로 축약합니다.',source:''},
 KEA:{name:'KEA Cup',window:'07.20–08.18',detail:'LXK 10팀. 조별리그 → 8팀 스위스 → 4팀 계단식 결선. 세부 경기 편성은 게임용으로 축약합니다.',source:''},
 'Pan-Asian':{name:'범아시아 대회',window:'06.12–06.14 / 09.28–10.02',detail:'14개 국가대표 예선에서 6팀 선발, 한국·대만 직행으로 본선 8팀. 세부 대진은 축약하며 미수록 포지션에는 가상 대표 선수를 제공합니다.',source:''},
 Valor:{name:'Autumn Lantern Cup Global Invitational',window:'10.03–10.17',detail:'제니스 미진출 12팀. MSC 지역 순위에 따라 3·3·2·2·1·1석 배분. 스위스 → 8강 BO5. 지역 선발은 게임의 최종 스플릿 성적, 스위스는 4라운드로 축약합니다.',source:''},
 Zenith:{name:'Zenith',window:'10.15–11.14',detail:'19팀 선발. 4팀 플레이인에서 1팀 진출 → 16팀 스위스 → 8강 BO5. 스위스 3승 진출·3패 탈락, 재대결 금지.',source:''},
 Invitational:{name:'Lantern Invitational',window:'12.05',detail:'지역별 대표팀 초청전. BO1 풀리그로 구성하며 제니스 출전권과 우승 상금은 없습니다.',source:''},
 NCX:{name:'Nations Clash',window:'2027.11',detail:'2027년부터 격년으로 열리는 축약 국가대표 대회입니다. 세부 형식은 게임 설정입니다.',source:''},
} as const;
export type CompetitionFamily=keyof typeof COMPETITION_RULES;
export function competitionRule(family:string){return COMPETITION_RULES[family as CompetitionFamily];}

/** Best finish per region, including play-in teams that never reach the bracket. */
export function mscRegions(s:GameState){
 const ranking=[...(s.competitions.find(c=>c.id==='MSC')?.ranking||[]),...(s.competitions.find(c=>c.id==='MSC-playin')?.ranking||[])];
 return [...new Set([...ranking.map(t=>club(t)?.league).filter((l):l is string=>!!l),...LEAGUES])];
}

type SwissRow={team:string;w:number;l:number};
/** Backtracking avoids the greedy last-pair rematch; score groups take priority. */
export function pairSwiss(rows:SwissRow[],played:[string,string][],crossRegion=false):[SwissRow,SwissRow][]{
 const seen=new Set(played.map(p=>p.slice().sort().join('|')));
 const pair=(pool:SwissRow[],sameScore:boolean):[SwissRow,SwissRow][]|null=>{
  if(!pool.length)return [];
  const [a,...rest]=pool;
  const candidates=rest.map((b,i)=>({b,i})).filter(({b})=>!seen.has([a.team,b.team].sort().join('|'))&&(!crossRegion||club(a.team)?.league!==club(b.team)?.league)&&(!sameScore||a.w===b.w)).sort((x,y)=>Math.abs(a.w-x.b.w)-Math.abs(a.w-y.b.w));
  for(const {b,i} of candidates){const tail=pair(rest.filter((_,j)=>i!==j),sameScore);if(tail)return [[a,b],...tail];}
  return null;
 };
 const result=pair(rows,true)||pair(rows,false);
 if(!result)throw Error('스위스 대진을 편성할 수 없습니다.');
 return result;
}

/** One seed from each pool; GEC allows only one team per region in each group. */
export function drawRegionalGroups(pools:string[][]){
 const groups:string[][]=pools[0].map(t=>[t]);
 const place=(pool:number,index:number,remaining:string[]):boolean=>{
  if(pool===pools.length)return true;
  if(index===groups.length)return place(pool+1,0,pools[pool+1]||[]);
  for(const team of remaining){if(groups[index].some(t=>club(t)?.league===club(team)?.league))continue;
   groups[index].push(team);if(place(pool,index+1,remaining.filter(t=>t!==team)))return true;groups[index].pop();
  }return false;
 };
 if(!place(1,0,pools[1]))throw Error('지역별 대진을 편성할 수 없습니다.');
 return groups;
}
