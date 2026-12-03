import type {Game,Tournament} from './baseball-types';
import {squadTeamId,type NationalSquad} from './national-squads';
export const WDSF_YOUTH_RULES='';
const cohortNote='연령은 대회 연도 말 기준. 자격 선수와 부족 포지션의 생성 선수를 사용합니다. 선수 명단·능력치는 게임 설정입니다.';
export function developmentCalendar(year:number,g?:Game):Tournament[]{
 const tours:Tournament[]=[];
 const add=(squad:NationalSquad,kind:Tournament['kind'],start:string,end:string,groups:string[][],source:string,note:string,extra:Partial<Tournament>={})=>{
  const ids=groups.map(xs=>xs.map(n=>squadTeamId(n,squad)));
  tours.push({id:`${kind}_${year}`,kind,squad,name:`${year} ${squad==='WOMEN'?'여자':squad} 야구 세계선수권`,date:`${year}-${start}`,end:`${year}-${end}`,groups:ids,teams:ids.flat(),stage:0,champion:null,rosters:{},projected:true,source,note,rosterSize:squad==='U23'?24:squad==='U12'?18:20,regulationInnings:squad==='U12'?6:7,advancePerGroup:3,...extra});
 };
 if(year%2===0){
  add('U23','U23','11-06','11-15',[['TPE','PUR','PAN','AUS','NCA','CZE'],['JPN','KOR','VEN','CUB','GBR','ZAF']],'',(year===2026?'니카라과 개최 · 11월 6~15일 · 12개국 조 편성.':'후속 일정·참가국·조 편성은 게임 예상 편성. ')+cohortNote);
  add('U15','U15','09-25','10-04',[['JPN','MEX','DOM','CUB','GER','ZAF'],['TPE','USA','VEN','AUS','NCA','CZE']],'',(year===2026?'멕시코 개최 · 9월 25일~10월 4일 · 12개국 조 편성.':'후속 일정·참가국·조 편성은 게임 예상 편성. ')+cohortNote);
 }else{
  add('U18','U18','09-17','09-26',[['CHN','KOR','ITA','USA','AUS','MEX'],['JPN','TPE','GER','CAN','VEN','ZAF']],'',(year===2027?'중국 핑탄 9월 17~26일. 현행 WDSF 규칙 적용. 개최국·확인된 아시아/유럽 진출국을 포함하며 미확정 나머지 참가국·조 편성은 예상. ':'후속 일정·참가국·조 편성은 게임 예상 편성. ')+cohortNote);
  add('U12','U12','08-01','08-10',[['TPE','USA','MEX','GER','AUS','CUB'],['JPN','KOR','VEN','CZE','DOM','PAN']],'','정확한 개최일·전체 참가국·조 편성 미확정. 8월 1~10일은 게임 일정. 11~12세·18명·6이닝·DH 없음. 현행 WDSF 규칙 적용. '+cohortNote);
 }
 // Subsequent women's editions are a stated four-year game cycle; only the
 // 2026 group stage and 2027 finals have confirmed dates in this data snapshot.
 if((year-2026)%4===0){
  add('WOMEN','WOMEN_QUAL','07-22','07-26',[['USA','KOR','MEX','AUS','CAN','HKG']],'','6팀 풀리그 상위 3팀이 다음 해 본선 진출. 여자 선수만 등록하며 미수록 선수는 생성 선수. '+(year===2026?'록퍼드 개최 · 날짜·참가국은 게임 설정.':'후속 4년 주기·참가국·일정은 게임 편성.'),{id:`WOMEN_QUAL_${year}_A`,name:`${year} 여자 야구 세계선수권 예선 · 록퍼드`,format:'qualifier',qualifyCount:3});
  add('WOMEN','WOMEN_QUAL','08-23','08-27',[['JPN','VEN','TPE','CUB','GBR','PHI']],'','6팀 풀리그 상위 3팀이 다음 해 본선 진출. 여자 선수만 등록하며 미수록 선수는 생성 선수. '+(year===2026?'타이난 개최 · 대회 기간·참가국은 게임 설정. 우천 순연·더블헤더는 단순화.':'후속 4년 주기·참가국·일정은 게임 편성.'),{id:`WOMEN_QUAL_${year}_B`,name:`${year} 여자 야구 세계선수권 예선 · 타이난`,format:'qualifier',qualifyCount:3});
 }
 if((year-2027)%4===0){
  const previous=g?.international?.results.filter(t=>t.kind==='WOMEN_QUAL'&&t.year===year-1).sort((a,b)=>a.id.localeCompare(b.id))||[];
  const qualifiers=previous.flatMap(t=>t.ranking.slice(0,3)),fallback=['USA','AUS','CAN','JPN','VEN','TPE'].map(n=>squadTeamId(n,'WOMEN'));
  const ids=[...new Set([...qualifiers,...fallback])].slice(0,6).map(id=>id.split('_').at(-1)!);
  add('WOMEN','WOMEN','07-19','07-25',[ids],'',(year===2027?'록퍼드 7월 19~25일 게임 편성. ':'후속 4년 주기·날짜는 게임 편성. ')+(previous.length===2?'전년도 게임 예선 상위 3팀씩 진출.':'예선 기록이 없는 저장은 게임 기본 6팀으로 편성. ')+'새 풀리그 후 결승·동메달전. 여자 선수는 별도 생성 명단.',{format:'round-final'});
 }
 return tours;
}
