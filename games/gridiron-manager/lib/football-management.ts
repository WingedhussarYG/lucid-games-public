import {officeEntry} from './club-office';import {officePort,ensureGameOffice} from './office-adapter';
import type {Game,Team,Fixture} from './football-types';
import type {Affiliation,AffiliationKind,BusinessPolicy,Management,TeamRecords} from './management-types';
import {addDays,daysBetween,hash,money,news,teamOf} from './football-common';
import {capUsed,capYear,bonusCharge} from './football-cap';

export const AFFILIATION_TYPES:{value:AffiliationKind;label:string;description:string;base:number}[]=[
 {value:'ownership',label:'공통 소유·이사회',description:'프로 구단을 공통 기업집단으로 편입. 공동 비용·상업 사업을 운영하며 스포츠 엠파이어에서 그룹 계열 구단으로 집계합니다.',base:20000000},
 {value:'cooperation',label:'단순 협력 · 공동 훈련',description:'코칭 교류와 공개 스카우팅 보고서, 행사 운영비 분담',base:150000},
 {value:'camp',label:'훈련장·시설 이용',description:'시설 사용료를 지급하거나 받고 훈련 캠프 운영',base:600000},
 {value:'commercial',label:'사업·지역 마케팅',description:'공동 행사와 상품 판매, 협력 수수료 및 수익 배분',base:1000000},
 {value:'education',label:'대학 교육·연구 협력',description:'인턴십·교육·스포츠 연구와 지역사회 프로그램',base:300000},
 {value:'funding',label:'대학 프로그램 후원',description:'대학 프로그램 지원과 브랜드 노출. 선수 지명권은 별도',base:1200000},
];
export function ensureManagement(g:Game):Management{
 if(g.management){for(const a of g.management.affiliations)if(a.origin==='board'&&a.note&&a.note.includes('사례 기반'))a.note='커리어 이사회가 체결한 게임 내 교육 협력입니다.';return g.management;}
 if(!g.management){g.management={version:1,affiliations:[],reports:[],policies:{},ledger:[],offers:[],trades:[],lastAI:'',lastFinance:g.day,records:{},retired:[],generatorSerial:0};}
 const m=g.management;
 for(const t of g.teams){
  m.policies[t.id]??={ticketPrice:t.league==='AGL'?110:45,sponsorship:'balanced',investment:'stability',monthlyDevelopment:t.league==='AGL'?300000:100000,fans:65,lastMonth:g.day.slice(0,7)};
  t.playbooks??=[];t.tactics.assignments??={};t.capCarry??=0;t.deadCapNext??=0;
 }
 for(const p of g.players){p.contractStart??=capYear(g);p.bonusAnnual??=p.bonus/Math.max(1,Math.min(5,p.contractEnd-capYear(g)+1));}
 for(const f of g.fixtures.filter(f=>f.done&&f.score).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id)))recordClubResult(g,f);
 return m;
}
export function initializeBoardAffiliation(g:Game){
 const m=ensureManagement(g);if(m.affiliations.length)return;
 const own=teamOf(g);if(own.foundation)return;const pool=g.teams.filter(t=>t.playable&&t.league!==own.league);
 const target=pool[hash(own.id)%pool.length];if(!target)return;
 const a:Affiliation={id:`board-${own.id}`,club:own.id,partner:target.id,kind:'education',start:g.day,end:addDays(g.day,365),annualFee:300000,direction:own.league==='AGL'?'pay':'receive',frequency:'monthly',lastReport:'',status:'active',origin:'board',note:'커리어 이사회가 체결한 게임 내 교육 협력입니다.'};
 m.affiliations.push(a);makeReport(g,a);
}
function ownerOnly(g:Game){if(g.career.mode!=='owner'||g.career.job!==g.teamId)throw Error('제휴·경영 정책은 현직 구단주 또는 체육국장만 결정합니다.');if(g.match)throw Error('진행 중인 경기를 확정한 뒤 변경하세요.');}
export function activeAffiliations(g:Game,id=g.teamId){return (g.management?.affiliations??[]).filter(a=>a.club===id&&a.status==='active'&&a.start<=g.day&&a.end>g.day);}
export function affiliationQuote(g:Game,partner:string,kind:AffiliationKind){const other=teamOf(g,partner),base=AFFILIATION_TYPES.find(k=>k.value===kind)?.base??0;return Math.round(base*(.7+other.strength/100)/10000)*10000;}
export function createAffiliation(g:Game,input:{partner:string;kind:AffiliationKind;years:number;annualFee:number;direction:Affiliation['direction'];frequency:Affiliation['frequency']}){
 ownerOnly(g);const m=ensureManagement(g),t=teamOf(g),p=teamOf(g,input.partner);
 if(input.kind==='ownership'&&(t.league!=='AGL'||p.league!=='AGL'))throw Error('대학 프로그램은 인수할 수 없습니다. 교육·후원 제휴를 선택하세요.');
 if(t.id===p.id||!p.playable)throw Error('다른 플레이 가능 구단을 선택하세요.');
 if(!AFFILIATION_TYPES.some(k=>k.value===input.kind)||![1,2,3,4,5].includes(input.years)||!['weekly','monthly'].includes(input.frequency))throw Error('계약 조건을 확인하세요.');
 if(['education','funding'].includes(input.kind)&&t.league===p.league)throw Error('교육·대학 후원은 AGL과 대학 사이에서 체결합니다.');
 if(!['pay','receive','none'].includes(input.direction))throw Error('비용 방향을 선택하세요.');
 if(input.kind==='funding'&&input.direction!==(t.league==='AGL'?'pay':'receive'))throw Error('대학 후원금은 AGL 구단에서 대학 프로그램으로 지급합니다.');
 if(activeAffiliations(g).length>=8)throw Error('동시에 관리할 수 있는 제휴는 8개입니다.');
 if(activeAffiliations(g).some(a=>a.partner===p.id&&a.kind===input.kind))throw Error('같은 구단과 같은 유형의 제휴가 이미 있습니다.');
 const quote=affiliationQuote(g,p.id,input.kind),fee=input.direction==='none'?0:input.annualFee;
 if(!Number.isFinite(fee)||fee<0||fee>quote*2||fee>0&&fee<quote*.5)throw Error(`상대 구단 협상 범위는 연 ${money(quote*.5)}~${money(quote*2)}입니다.`);
 if(input.direction==='receive'&&fee>quote*1.25)throw Error('상대 이사회가 수수료를 거절했습니다. 기준 제안액의 125% 이하로 조정하세요.');
 if(fee<=0&&input.kind==='funding')throw Error('후원금액을 설정하세요.');
 const setup=quote*.1;if(t.budget<setup+(input.direction==='pay'?fee/12:0)&&!g.career.sandbox)throw Error('협약 비용과 첫 달 지급금을 감당할 운영 자본이 부족합니다.');
 const a:Affiliation={id:`aff-${g.year}-${++m.generatorSerial}`,club:t.id,partner:p.id,kind:input.kind,start:g.day,end:addDays(g.day,365*input.years),annualFee:fee,direction:input.direction,frequency:input.frequency,lastReport:'',status:'active',origin:'owner',note:input.kind==='ownership'?'공통 소유 이사회 · 그룹 계열':'게임 내 협상 계약 · 선수 우선 영입권과 공동 지배권 없음'};
 m.affiliations.push(a);book(g,t.id,-setup,'제휴 계약','협약 체결 비용');makeReport(g,a);news(g,`${p.name} · ${AFFILIATION_TYPES.find(k=>k.value===a.kind)!.label} 제휴 체결 (${a.end}까지)`);
}
export function endAffiliation(g:Game,id:string){ownerOnly(g);const a=activeAffiliations(g).find(a=>a.id===id);if(!a)throw Error('현재 구단의 유효한 제휴가 아닙니다.');const fee=a.annualFee*.2*Math.min(1,daysBetween(g.day,a.end)/365);if(teamOf(g).budget<fee&&!g.career.sandbox)throw Error('중도 해지 비용이 부족합니다.');book(g,g.teamId,-fee,'제휴 해지','잔여 계약 중도 해지 보상');a.status='ended';a.end=g.day;news(g,`${teamOf(g,a.partner).short} 제휴 종료 · 해지 비용 ${money(fee)}`);}
export function setBusinessPolicy(g:Game,p:BusinessPolicy){ownerOnly(g);const current=ensureManagement(g).policies[g.teamId];if(!Number.isFinite(p.ticketPrice)||p.ticketPrice<10||p.ticketPrice>300||!Number.isFinite(p.monthlyDevelopment)||p.monthlyDevelopment<0||p.monthlyDevelopment>5000000||!['community','balanced','premium'].includes(p.sponsorship)||!['stability','growth','winning'].includes(p.investment))throw Error('경영 정책 범위를 확인하세요.');Object.assign(current,{ticketPrice:p.ticketPrice,sponsorship:p.sponsorship,investment:p.investment,monthlyDevelopment:p.monthlyDevelopment});news(g,'이사회 경영 정책 변경 · 다음 월 결산부터 적용');}
function book(g:Game,team:string,amount:number,category:string,description:string){if(amount===0)amount=0;const m=g.management!;teamOf(g,team).budget+=amount;m.ledger.unshift({date:g.day,team,category,amount,description});m.ledger=m.ledger.slice(0,3000);if(team===g.teamId&&g.office)officeEntry(g.office,officePort(g),amount,category,description,false);}
function boardLabel(t:Team){return t.league==='AGL'?'구단 소유 이사회 · 풋볼 의사결정 독립':'대학 이사회·체육국 · 선수 모집 및 학사 운영 독립';}
function makeReport(g:Game,a:Affiliation){const m=g.management!,t=teamOf(g,a.partner),roster=g.players.filter(p=>p.team===t.id),entries=m.ledger.filter(e=>e.team===t.id&&daysBetween(e.date,g.day)<=31);m.reports.unshift({id:`${a.id}-${g.day}`,affiliation:a.id,date:g.day,club:a.club,partner:a.partner,cash:t.budget,payroll:t.league==='AGL'?capUsed(g,t.id):t.nilBudget,manager:t.manager,board:boardLabel(t),revenue:entries.filter(e=>e.amount>0).reduce((n,e)=>n+e.amount,0),cost:entries.filter(e=>e.amount<0).reduce((n,e)=>n-e.amount,0),players:roster.sort((x,y)=>y.potential-x.potential).slice(0,8).map(p=>({id:p.id,name:p.name,pos:p.pos,rating:p.rating,potential:p.potential,fitness:p.fitness,sharpness:p.sharpness}))});a.lastReport=g.day;m.reports=m.reports.slice(0,250);}
export function managementDay(g:Game){
 const m=ensureManagement(g),month=g.day.slice(0,7);
 // Month boundaries are traversed by the shared daily calendar, so settlement is idempotent.
 for(const t of g.teams.filter(t=>t.playable)){
  const p=m.policies[t.id];if(p.lastMonth===month)continue;
  const agl=t.league==='AGL',lastStart=p.lastMonth+'-01',monthStart=month+'-01';
  const finished=g.fixtures.filter(f=>f.done&&f.home===t.id&&f.date>=lastStart&&f.date<monthStart),wins=g.fixtures.filter(f=>f.done&&(f.home===t.id||f.away===t.id)&&f.date>=lastStart&&f.date<monthStart);
  const attendance=Math.max(.35,Math.min(.99,(p.fans/100+.28)*(agl?110:45)/p.ticketPrice));
  const gate=Math.round(finished.length*(agl?65000:45000)*attendance*p.ticketPrice);
  const commercial=Math.round((agl?34000000:2600000)*(p.sponsorship==='premium'?1.12:p.sponsorship==='community'?.92:1)*(0.8+p.fans/325));
  const payroll=agl?g.players.filter(x=>x.team===t.id).reduce((sum,x)=>sum+x.salary,0)/12:t.nilBudget/12;
  const operating=(agl?4500000:1000000)+Object.values(t.facilities).reduce((a,b)=>a+b,0)*45000;
  if(t.id!==g.teamId)book(g,t.id,commercial,'사업 수입','중계·스폰서·상품 수입');if(gate)book(g,t.id,gate,'입장 수입',`${finished.length}회 홈 경기 · 평균 점유율 ${Math.round(attendance*100)}%`);
  const pay=Math.round(payroll),development=Math.round(p.monthlyDevelopment),maintenance=Object.values(t.facilities).reduce((a,b)=>a+b,0)*45000,total=Math.round(payroll+operating+p.monthlyDevelopment);book(g,t.id,-pay,'선수 급여',agl?'선수 월 급여':'선수 NIL 지원');book(g,t.id,-development,'육성','선수 육성 예산');book(g,t.id,-maintenance,'시설 유지','시설 유지 운영');book(g,t.id,-(total-pay-development-maintenance),'경기 운영','경기·원정·행정 운영');
  const winRatio=wins.length?wins.filter(f=>f.winner===t.id).length/wins.length:.5;
  p.fans=Math.max(10,Math.min(100,p.fans+(winRatio-.5)*6+(p.sponsorship==='community'?1:p.sponsorship==='premium'?-1:0)-(p.ticketPrice>(agl?160:80)?2:0)));
  if(p.monthlyDevelopment>0&&p.investment!=='stability'){const candidates=g.players.filter(x=>x.team===t.id&&x.age<26&&x.rating<x.potential);for(const x of candidates){const gain=Math.min(.18,p.monthlyDevelopment/10000000);x.rating=Math.min(x.potential,x.rating+gain);x.skill=Math.min(100,x.skill+gain);}}
  p.lastMonth=month;
 }
 for(const a of m.affiliations){
  // A contract settling across its end date only pays for its active days.
  if(m.lastFinance!==g.day&&g.day.endsWith('-01')){const end=g.day,start=new Date(Date.parse(end)-86400000).toISOString().slice(0,7)+'-01',from=a.start>start?a.start:start,to=a.end<end?a.end:end,days=Math.max(0,daysBetween(from,to));if(days){const fee=a.annualFee*days/365,sign=a.direction==='pay'?-1:a.direction==='receive'?1:0;if(sign){book(g,a.club,sign*fee,a.kind==='funding'?'capital':'제휴 정산',teamOf(g,a.partner).short+' 협약 비용');book(g,a.partner,-sign*fee,a.kind==='funding'?'capital':'제휴 정산',teamOf(g,a.club).short+' 협약 비용');}const effect=a.kind==='commercial'?.8:a.kind==='funding'?.15:a.kind==='camp'?.24:.2,benefit=affiliationQuote(g,a.partner,a.kind)*effect*days/365;book(g,a.club,benefit,'제휴 사업 수익','공동 행사·브랜드·시설 활용');book(g,a.partner,benefit*.65,'제휴 사업 수익','공동 사업 배분');}}
  if(a.status==='active'&&g.day>=a.end){a.status='ended';if(a.club===g.teamId)news(g,`${teamOf(g,a.partner).short} 제휴 계약 만료`);}
  if(a.status==='active'&&daysBetween(a.lastReport||a.start,g.day)>=(a.frequency==='weekly'?7:30)){makeReport(g,a);if(a.club===g.teamId)news(g,`${teamOf(g,a.partner).short} 제휴 리포트 도착 · 선수단·이사회·재정`);}
 }
 m.lastFinance=g.day;
}
export function recordClubResult(g:Game,f:Fixture){if(f.stage==='preseason'||!f.score)return;const m=ensureManagement(g);for(const [index,id] of [f.home,f.away].entries()){const own=f.score[index],opp=f.score[1-index],r:TeamRecords=m.records[id]??={win:null,loss:null,streak:0,streakStart:f.date,bestWins:{count:0,from:'',to:''},bestLosses:{count:0,from:'',to:''}};const row={date:f.date,opponent:index===0?f.away:f.home,for:own,against:opp};if(own>opp&&(!r.win||own-opp>r.win.for-r.win.against))r.win=row;if(own<opp&&(!r.loss||opp-own>r.loss.against-r.loss.for))r.loss=row;const sign=Math.sign(own-opp);if(Math.sign(r.streak)!==sign)r.streakStart=f.date;r.streak=sign===0?0:Math.sign(r.streak)===sign?r.streak+sign:sign;if(r.streak>r.bestWins.count)r.bestWins={count:r.streak,from:r.streakStart,to:f.date};if(-r.streak>r.bestLosses.count)r.bestLosses={count:-r.streak,from:r.streakStart,to:f.date};}}
