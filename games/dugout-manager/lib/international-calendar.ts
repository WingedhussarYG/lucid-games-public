import {developmentCalendar} from './development-calendar';
import type {Game,Tournament,Team} from './baseball-types';
import {NATIONS,DEFAULT_STRATEGY,nationalId} from './rules';
export const INTERNATIONAL_REVISION=2;
export const TOURNAMENT_KINDS=['WDC','TOP12','ASIAN','ASIA_CHAMP','APDC','AMERICAS','EURO','CAC','CENTRAL','TOP12_QUAL','AFRICA','OCEANIA','GLOBALGAME_QUAL','GLOBALGAMES','U23','U18','U15','U12','WOMEN_QUAL','WOMEN'] as const;
export type TournamentKind=typeof TOURNAMENT_KINDS[number];
export type InternationalState={revision:number;results:{id:string;kind:TournamentKind;year:number;ranking:string[]}[]};
export const GLOBALGAME_SOURCE='';
const names:Record<TournamentKind,string>={U23:'U23 야구 세계선수권',U18:'U18 야구 세계선수권',U15:'U15 야구 세계선수권',U12:'U12 야구 세계선수권',WOMEN_QUAL:'여자 야구 세계선수권 예선',WOMEN:'여자 야구 세계선수권',WDC:'월드 다이아몬드 클래식',TOP12:'톱12',ASIAN:'범아시아 대회',ASIA_CHAMP:'아시아야구선수권',APDC:'아시아 프로 교류전',AMERICAS:'범아메리카 대회',EURO:'유럽야구선수권',CAC:'중미·카리브 대회',CENTRAL:'중미 야구컵',TOP12_QUAL:'톱12 예선',AFRICA:'아프리카선수권 · 글로벌 게임즈 진출 경로',OCEANIA:'오세아니아 글로벌 게임즈 지역 예선',GLOBALGAME_QUAL:'글로벌 게임즈 최종 예선',GLOBALGAMES:'글로벌 게임즈 야구'};
export const ASIA=['JPN','TPE','KOR','CHN','PHI','HKG','THA','PAK'];
export const EUROPE=['CZE','GER','SWE','GRE','NED','GBR','FRA','SVK','ESP','ISR','SUI','BEL','ITA','CRO','AUT','BUL'];
const AMERICAS=['USA','DOM','VEN','MEX','PUR','CAN','CUB','PAN','COL','NCA','BRA','PER'];
const OCEANIA=['AUS','NZL','GUM','PLW'];
const WDC=[['PUR','CUB','CAN','PAN','COL'],['USA','MEX','ITA','GBR','BRA'],['JPN','AUS','KOR','TPE','CZE'],['VEN','DOM','NED','ISR','NCA']];
const TOP12_GROUPS=[['JPN','NED','AUS','CZE'],['TPE','MEX','DOM','ITA'],['USA','PUR','PAN','COL'],['KOR','VEN','CUB','NCA']];
const ASIAN=[['KOR','TPE','HKG','THA'],['JPN','CHN','PHI','PAK']];
const savedRanking=(g:Game|undefined,kind:TournamentKind,year:number)=>g?.international?.results.find(t=>t.kind===kind&&t.year===year)?.ranking||[];
const ranked=(g:Game|undefined,kind:TournamentKind,year:number,fallback:string[])=>[...new Set([...savedRanking(g,kind,year),...fallback.map(nationalId)])];
export function globalGamesDirect(g?:Game){
 const selected=['NAT_USA'];
 selected.push(...ranked(g,'WDC',2026,AMERICAS).filter(id=>AMERICAS.includes(id.slice(4))&&!selected.includes(id)).slice(0,2));
 const premier=ranked(g,'TOP12',2027,TOP12_GROUPS.flat());
 for(const region of [ASIA,[...EUROPE,...OCEANIA]]){const id=premier.find(id=>region.includes(id.slice(4))&&!selected.includes(id));if(id)selected.push(id);}
 return selected;
}
export function tournamentCalendar(year:number,g?:Game):Tournament[]{
 const ts:Tournament[]=[];
 const add=(kind:TournamentKind,date:string,end:string,groups:string[][],projected:boolean,source:string,extra:Partial<Tournament>={})=>ts.push({id:`${kind}_${year}`,kind,name:`${year} ${names[kind]}`,date:`${year}-${date}`,end:`${year}-${end}`,projected,groups:groups.map(x=>x.map(nationalId)),teams:groups.flat().map(nationalId),stage:0,champion:null,rosters:{},source,...extra});
 if(year===2026||(year>=2029&&(year-2029)%4===0))add('WDC','03-05','03-17',WDC,year!==2026,'');
 if(year===2026||year>=2030&&(year-2030)%4===0)add('ASIAN','09-21','09-27',ASIAN,true,'');
 if(year>=2027&&(year-2027)%4===0){
  const qs=(g?.international?.results||[]).filter(t=>t.kind==='TOP12_QUAL'&&t.year===year-1).sort((a,b)=>a.id.localeCompare(b.id)).flatMap(t=>t.ranking.slice(0,2)).map(id=>id.slice(4));
  const groups=TOP12_GROUPS.map((ids,i)=>[...ids.slice(0,3),qs[i]||ids[3]]);
  add('TOP12','11-08','11-24',groups,true,'',{note:'16개국 · 1라운드 → 2라운드 → 슈퍼라운드 → 메달전. 조 추첨·세부 일정은 게임 편성. '+(qs.length===4?'전년도 예선 상위 2팀씩 진출.':'예선 기록이 없는 저장은 예상 참가국 사용.')});
 }
 if(year===2026||(year>2026&&(year-2026)%3===0))add('APDC',(year-2027)%4===0?'12-01':'11-12',(year-2027)%4===0?'12-04':'11-15',[['KOR','AUS','TPE','JPN']],year!==2026,'');
 if(year>=2027&&year%2===1)add('ASIA_CHAMP','09-22','09-28',ASIAN,true,'');
 if(year>=2027&&(year-2027)%4===0)add('AMERICAS','07-21','07-31',[['PER','CUB','COL','VEN'],['MEX','PAN','BRA','DOM']],true,'',{rosterSize:24,note:year===2027?'리마 2027 야구 개최 기간 반영. 참가국·조 편성·라운드별 일정은 예상 편성.':'후속 개최·참가국·일정은 게임 편성.'});
 if(year>=2027&&year%2===1)add('EURO','09-04','09-11',[EUROPE.slice(0,4),EUROPE.slice(4,8),EUROPE.slice(8,12),EUROPE.slice(12,16)],true,'',{format:'quarterfinal',rosterSize:24,note:year===2027?'2027 16개국 조 편성. 경기별 일정과 결선은 조별 상위 2팀의 8강 토너먼트로 단순화.':'후속 개최·조 편성은 게임 일정.'});
 if(year>=2026&&(year-2026)%4===0)add('CAC','07-31','08-07',[['PUR','DOM','CUB','CUW'],['MEX','PAN','COL','NCA']],year!==2026,'',{advancePerGroup:3,regulationInnings:7,rosterSize:24,note:year===2026?'정규 7이닝·8개국 조 편성. 조별 상위 3팀 → 슈퍼라운드(대전 성적 승계) → 8월 7일 메달전.':'후속 개최·참가국·일정은 게임 편성.'});
 if(year===2026)add('CENTRAL','06-11','06-14',[['GTM','SLV','HND','CRC']],false,'',{format:'round-final',rosterSize:24,note:'과테말라·엘살바도르·온두라스·코스타리카 풀리그 후 결승·3위전. 정규 이닝 규정은 미확인으로 게임 기본 9이닝 적용.'});
 if(year>=2026&&(year-2026)%4===0){
  add('TOP12_QUAL','10-09','10-11',[['COL','GER','ITA','ESP']],year!==2026,'',{id:`TOP12_QUAL_${year}_A`,name:`${year} 톱12 예선 · Barcelona Lodestars`,format:'qualifier',qualifyCount:2,note:'4개국 풀리그 상위 2팀이 다음 톱12로 진출.'});
  add('TOP12_QUAL','11-26','11-28',[['CZE','NCA','CHN','GBR']],year!==2026,'',{id:`TOP12_QUAL_${year}_B`,name:`${year} 톱12 예선 · 중산`,format:'qualifier',qualifyCount:2,note:'4개국 풀리그 상위 2팀이 다음 톱12로 진출.'});
 }
 // The qualification pathway is official. Regional dates/fields are explicitly
 // game projections; do not present an unannounced continental event as confirmed.
 if(year===2027){
  add('AFRICA','10-01','10-03',[['ZAF','UGA','KEN','TZA']],true,GLOBALGAME_SOURCE,{format:'qualifier',qualifyCount:1,rosterSize:24,note:'아프리카 진출 경로를 플레이하기 위한 게임 편성. 개최일·참가국은 게임 설정.'});
  add('OCEANIA','10-05','10-07',[OCEANIA],true,GLOBALGAME_SOURCE,{format:'qualifier',qualifyCount:1,rosterSize:24,note:'오세아니아 진출 경로를 플레이하기 위한 게임 편성. 개최일·참가국은 게임 설정.'});
 }
 if(year===2028){
  const direct=globalGamesDirect(g),take=(kind:TournamentKind,region:string[],n:number)=>ranked(g,kind,2027,region).filter(id=>region.includes(id.slice(4))&&!direct.includes(id)).slice(0,n).map(id=>id.slice(4));
  const qualifiers=[...take('ASIA_CHAMP',ASIA,2),...take('EURO',EUROPE,2),...take('AFRICA',['ZAF','UGA','KEN','TZA'],1),...take('OCEANIA',OCEANIA,1)];
  add('GLOBALGAME_QUAL','03-01','03-05',[qualifiers],true,GLOBALGAME_SOURCE,{format:'qualifier',qualifyCount:1,rosterSize:24,note:'아시아 2·유럽 2·아프리카 1·오세아니아 1, 이미 진출한 국가 제외. 2028년 3월 이내 개최 규정 반영. 날짜·풀리그 방식은 게임 편성.'});
  const final=savedRanking(g,'GLOBALGAME_QUAL',2028).find(id=>!direct.includes(id))||nationalId(qualifiers[0]);const ids=[...direct,final].map(id=>id.slice(4));
  add('GLOBALGAMES','07-13','07-19',[ids.slice(0,3),ids.slice(3)],true,GLOBALGAME_SOURCE,{format:'semifinal',rosterSize:24,note:'6개국·24명·18세 이상. 미국 개최국 + WDC 미주 2 + 톱12 아시아 1/유럽·오세아니아 1 + 최종예선 1. 최종예선 종료 전에는 예상 참가국 표시. 조 편성·결선은 게임용 4강 방식. 2032년 이후 개최는 자동 가정하지 않음.'});
 }
 return [...ts,...developmentCalendar(year,g)].sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
}
export function ensureNationalTeams(g:Game){
 for(const [nation,name]of Object.entries(NATIONS))if(!g.teams.some(t=>t.id===nationalId(nation))){
  const t:Team={id:nationalId(nation),name:name+' 국가대표',short:name,league:'NAT',nation,division:'국가대표',color:'#679cc0',stadium:'국제대회 구장',budget:0,strength:50,manager:'대표팀 감독',training:'recovery',lineup:{order:[],positions:[],rotation:[],strategy:DEFAULT_STRATEGY()},facilities:{training:2,medical:2,scouting:2,stadium:2},staff:{manager:65,coach:60,scout:60}};g.teams.push(t);
 }
}
export const rosterLimit=(t?:Tournament)=>t?.rosterSize??(t?.kind==='WDC'?30:t?.kind==='ASIAN'||t?.kind==='ASIA_CHAMP'?24:28);
// Distinguish the federation shortlist from the final roster. Where the
// organiser does not prescribe a shortlist, use a small replacement group.
export function reserveLimit(t?:Tournament,day=''){
 if(!t)return 35;
 if(t.kind==='WDC')return day&&Date.parse(t.date)-Date.parse(day)>95*86400000?50:35;
 if(t.kind==='TOP12')return 60;
 return rosterLimit(t)+(t.squad&&t.squad!=='SENIOR'?4:6);
}
export const pitcherQuota=(t?:Tournament)=>t?.kind==='WDC'?14:t?.squad&&t.squad!=='SENIOR'?Math.min(9,rosterLimit(t)-9):rosterLimit(t)===24?10:13;
export const INTERNATIONAL_COVERAGE=[
 {name:'세계·아시아·미주·유럽',status:'대회 진행 지원',detail:'WDC, 톱12와 예선, 범아시아 대회, 아시아선수권, APDC, 범아메리카 대회, 유럽선수권, 중미·카리브 대회, 중미 야구컵.'},
 {name:'· 아프리카 · 오세아니아',status:'진출 경로 지원',detail:'WDC·톱12·지역 대회 결과를 연결합니다. 미확정 예선 개최일·참가국은 게임 편성입니다.'},
 {name:'남미야구선수권 · 태평양 미니게임',status:'차기 야구 일정 확인 대기',detail:'확인된 이전 대회는 각각 2024·2025년. 차기 성인 야구 일정이 확인되지 않아 확정 대회로 편성하지 않았습니다. 산타페 2026 남미게임·타히티 2027 태평양게임의 야구도 편성하지 않습니다.'},
 {name:'U23·U18·U15·U12 · 여자 세계선수권',status:'별도 대표팀·경기 진행 지원',detail:'연령·성별·선수 정원·이닝·유소년 투구 제한을 분리합니다. 커리어에서 해당 대표팀 감독직에 지원할 수 있습니다. 여자·미수록 유소년 명단은 생성 선수이며, 미확정 일정·참가국은 게임 예상 편성입니다.'},
 {name:'카리브해 시리즈 · 클럽 국제대회',status:'현재 미구현',detail:'겨울리그·클럽 챔피언 출전 대회는 국가대표 대회에 포함하지 않습니다. 소프트볼·베이스볼5는 별도 종목입니다.'}
];
