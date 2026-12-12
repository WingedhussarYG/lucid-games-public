// Backlog CM-04 (work home), CM-05 (delegation with conditional stop) and CM-08 (work table) for Pit Manager.
// One list of things that need the user: each has a deadline, who handles it, what happens if it is left, and the screen
// where it is done. Items of the same kind are one entry with a count (no duplicate notices).
// The same list decides when delegated auto-progress stops: a new required item always stops it (except the race weekend
// steps the run itself carries out); the optional conditions are the user's delegation scope.
import type {Game} from './types';
import {teamOf,driverOf,trackOf,money,addDays} from './common';
import {CAP} from './data';
import {RESEARCH_SLOTS,occupiedSlots} from './game';
import {injuryFor,injuryDay,selectionHealthy} from './injury-status';
import {boardTrustView} from './board-trust';
import {DEFAULT_DELEGATION,readDelegation,type Delegation} from './delegation';
import {myOffers,offerTargetName,STAGE_LABEL} from './driver-market';
import {promisesOf,owed,roundsLeft} from './role-promises';
export {DEFAULT_DELEGATION,type Delegation};

export type WorkKind='offer'|'promise'|'weekend'|'confirm'|'season'|'next-gp'|'lineup'|'board'|'cash'|'cash-floor'|'cap'|'car'|'injury'|'contract'|'research'|'sponsor'|'partnership';
export type WorkOwner='감독'|'소유주'|'재무 담당'|'의료진'|'기술 책임자'|'이사회'|'상업 담당';
export type WorkView='race'|'drivers'|'garage'|'team'|'office'|'home'|'partners'|'calendar';
export type WorkItem={id:string;kind:WorkKind;required:boolean;title:string;detail:string;due?:string;assignee:WorkOwner;impact:string;action:{view:WorkView;label:string};count:number;key?:string};
export const STOP_LABEL:Record<keyof Delegation['stopOn'],string>={injury:'레이스 드라이버 부상',contract:'시즌 말 계약 미정(60일 이내)',research:'빈 연구 슬롯(소유주)',cap:'비용 상한 90% 사용'};
export const OWNER_LABEL:Record<WorkOwner,string>={'감독':'감독','소유주':'소유주','재무 담당':'재무 담당','의료진':'의료진','기술 책임자':'기술 책임자','이사회':'이사회','상업 담당':'상업 담당'};
const STAGE:Record<string,string>={practice:'연습 주행',sprintQualifying:'스프린트 예선',sprint:'스프린트',qualifying:'예선',race:'결승'};
const daysBetween=(a:string,b:string)=>Math.round((Date.parse(b)-Date.parse(a))/86400000);
const owner=(g:Game)=>g.career.mode==='owner';
/** Weekly payroll the team pays (drivers and research staff), used for the low-cash notice. */
const weeklyCost=(g:Game)=>{const t=teamOf(g);return g.drivers.filter(d=>d.team===t.id&&!d.retiredYear).reduce((n,d)=>n+d.salary,0)/52+t.hiredResearch*135000/52;};

export function workItems(g:Game):WorkItem[]{
 const out:WorkItem[]=[],add=(x:Omit<WorkItem,'count'>&{count?:number})=>out.push({count:1,...x});
 if(!g?.teamId||!g.teams?.length)return out;
 const t=teamOf(g),w=g.weekend,sandbox=!!g.career.sandbox,principal:WorkOwner='감독';
 // the race weekend in progress and the result still to confirm
 if(w&&w.stage!=='complete'){const date=g.calendar[w.round]?.date,track=trackOf(g).name;
  if(w.race?.finished&&!w.race.applied)add({id:'confirm',kind:'confirm',required:true,title:'레이스 결과 확정',detail:track,due:date,assignee:principal,impact:'결과를 확정하기 전에는 점수·상금이 기록되지 않고 다른 업무를 볼 수 없습니다.',action:{view:'race',label:'레이스 화면'}});
  else add({id:'weekend',kind:'weekend',required:true,title:'그랑프리 주말 진행 중',detail:`${track} · ${STAGE[w.stage]??w.stage}`,due:date,assignee:principal,impact:'주말 일정을 마칠 때까지 개발·계약 업무가 잠깁니다.',action:{view:'race',label:w.race?'레이스 복귀':'다음 세션'}});}
 else if(g.round>=g.calendar.length)add({id:'season',kind:'season',required:true,title:'다음 시즌 준비',detail:`${g.year} 시즌 종료`,assignee:owner(g)?'소유주':principal,impact:'새 시즌을 열어야 일정과 계약이 다음 해로 넘어갑니다.',action:{view:'calendar',label:'시즌 일정'}});
 else{const next=g.calendar[g.round];const start=addDays(next.date,-2);if(daysBetween(g.day,start)<=7)add({id:'next-gp',kind:'next-gp',required:false,title:'다음 그랑프리',detail:trackOf(g).name+(next.sprint?' · 스프린트 주말':''),due:start,assignee:principal,impact:'주말에 입장하면 연습 주행부터 진행합니다.',action:{view:'race',label:'레이스 화면'}});}
 // race drivers who cannot drive
 if(!owner(g)&&(!w||w.stage==='complete'||w.stage==='practice')){const bad=t.drivers.filter(id=>{const d=g.drivers.find(x=>x.id===id);return !d||!selectionHealthy(g,d);});
  if(bad.length)add({id:'lineup',kind:'lineup',required:true,key:'lineup:'+[...bad].sort().join(','),title:'레이스 드라이버 교체 필요',detail:bad.map(id=>g.drivers.find(x=>x.id===id)?.name??id).join(' · '),due:g.round<g.calendar.length?g.calendar[g.round].date:undefined,assignee:principal,impact:'출전할 수 없는 드라이버를 리저브나 새 드라이버로 바꿔야 합니다.',action:{view:'drivers',label:'드라이버 배치'}});}
 const board=g.boardTrust&&!sandbox?boardTrustView(g):null;
 if(board&&board.difficulty!=='off'){
  if(board.stage==='ultimatum'&&board.ultimatum)add({id:'board',key:'board:ultimatum',kind:'board',required:true,title:'이사회 최후통첩',detail:`${board.ultimatum.matches}라운드에서 ${board.ultimatum.target}점 이상 · 현재 ${board.ultimatum.points}점`,due:board.ultimatum.deadline,assignee:'이사회',impact:'기한 안에 목표를 채우지 못하면 경질됩니다.',action:{view:'office',label:'이사회 평가 보기'}});
  else if(board.stage==='vote'||board.stage==='crisis')add({id:'board',key:'board:vote',kind:'board',required:true,title:'이사회 신임 투표 단계',detail:`신뢰도 ${Math.round(board.score)}`,due:board.nextReview,assignee:'이사회',impact:'다음 평가에서 신뢰도가 더 낮으면 최후통첩 단계로 넘어갑니다.',action:{view:'office',label:'이사회 평가 보기'}});}
 const floor=readDelegation(g.delegation).cashFloor,weekly=weeklyCost(g),finance:WorkOwner=owner(g)?'소유주':'재무 담당';
 if(!sandbox&&t.budget<0)add({id:'cash',kind:'cash',required:true,title:'운영 자본 적자',detail:money(t.budget),assignee:finance,impact:'적자가 이어지면 급여·운영비 지급과 이사회 신뢰가 나빠집니다.',action:{view:'home',label:'재무 확인'}});
 else if(!sandbox&&floor>0&&t.budget<floor)add({id:'cash-floor',kind:'cash-floor',required:true,title:'설정한 최소 잔고 아래',detail:`${money(t.budget)} / 최소 ${money(floor)}`,assignee:'재무 담당',impact:'위임 조건에 따라 자동 진행이 멈춥니다.',action:{view:'home',label:'재무 확인'}});
 else if(!sandbox&&weekly>0&&t.budget<weekly*8)add({id:'cash-low',kind:'cash',required:false,title:'운영 자본이 주간 고정비 8주분 미만',detail:`${money(t.budget)} · 주간 ${money(weekly)}`,assignee:finance,impact:'개발 발주나 드라이버 영입이 어려워질 수 있습니다.',action:{view:'home',label:'재무 확인'}});
 if(!sandbox&&t.capSpent>=CAP*.9)add({id:'cap',kind:'cap',required:false,key:'cap:'+g.year,title:'비용 상한 90% 사용',detail:`${money(t.capSpent)} / ${money(CAP)}`,assignee:'기술 책임자',impact:'상한에 닿으면 연구진 급여·공장 운영비와 개발 발주가 멈춥니다.',action:{view:'garage',label:'차량·연구'}});
 const worst=Math.min(...t.car.condition);
 if(worst<70&&(!w||w.stage==='complete'))add({id:'car',kind:'car',required:false,title:'차량 정비 필요',detail:`최저 상태 ${worst.toFixed(0)}%`,assignee:'기술 책임자',impact:'자동 진행에서는 주말 사이 자동 정비하며 예산과 비용 상한을 씁니다.',action:{view:'garage',label:'정비'}});
 // injuries: one grouped entry
 const mine=g.drivers.filter(d=>d.team===t.id&&!d.retiredYear),hurt=mine.filter(d=>!!injuryFor(g,d));
 if(hurt.length){const day=injuryDay(g),longest=Math.max(0,...hurt.map(d=>(injuryFor(g,d)?.until??day)-day)),racers=hurt.filter(d=>t.drivers.includes(d.id));
  add({id:'injury',kind:'injury',required:false,key:'injury:'+racers.map(d=>d.id).sort().join(','),title:'부상 드라이버',detail:`${hurt.length}명 · 최장 ${longest}일`+(racers.length?` · 레이스 드라이버 ${racers.length}명`:''),assignee:'의료진',impact:racers.length?'복귀 전까지 레이스에 내보낼 수 없습니다.':'회복 전까지 출전할 수 없습니다.',action:{view:'drivers',label:'드라이버'},count:hurt.length});}
 // contracts that end with this season and have no renewal
 const ending=mine.filter(d=>d.contractEnd<=g.year&&!(d.nextContract?.team===t.id));
 if(ending.length&&!owner(g)){const due=`${g.year}-12-31`;add({id:'contract',kind:'contract',required:false,key:'contract:'+ending.map(d=>d.id).sort().join(','),title:'시즌 말 계약 만료',detail:`${ending.length}명 · ${ending.map(d=>d.name).slice(0,3).join(', ')}`,due,assignee:principal,impact:'재계약하지 않으면 다음 시즌에 팀을 떠납니다.',action:{view:'drivers',label:'계약 확인'},count:ending.length});}
 // MK-01/02 + UX-01: offers that wait for the user (sign or answer a counter) are required, with their deadline; pending ones are listed
 const offers=myOffers(g),agreed=offers.filter(o=>o.status==='agreed'),countered=offers.filter(o=>o.status==='countered'),pending=offers.filter(o=>o.status==='pending');
 if(agreed.length)add({id:'offer-sign',kind:'offer',required:true,key:'offer-sign:'+agreed.map(o=>o.id).join(','),title:'계약 서명 대기',detail:agreed.map(o=>offerTargetName(g,o.target)).slice(0,3).join(', '),due:agreed.map(o=>o.expires||o.deadline).sort()[0],assignee:principal,impact:'기한 안에 서명하지 않으면 제안이 만료되고 예약이 풀립니다.',action:{view:'drivers',label:'계약 서명'},count:agreed.length});
 if(countered.length)add({id:'offer-counter',kind:'offer',required:true,key:'offer-counter:'+countered.map(o=>o.id).join(','),title:'역제안 답변 필요',detail:countered.map(o=>offerTargetName(g,o.target)).slice(0,3).join(', '),due:countered.map(o=>o.deadline).sort()[0],assignee:principal,impact:'답하지 않으면 기한에 제안이 만료됩니다. 요구 조건 수락·조건 변경·철회 중 하나를 고르세요.',action:{view:'drivers',label:'제안 확인'},count:countered.length});
 if(pending.length)add({id:'offer-pending',kind:'offer',required:false,title:'답변 대기 중인 제안',detail:pending.map(o=>`${offerTargetName(g,o.target)} · ${STAGE_LABEL[o.stage]??o.stage}`).slice(0,2).join(' / '),due:pending.map(o=>o.deadline).sort()[0],assignee:principal,impact:'답변이 올 때까지 예약된 금액은 다른 지출에 쓸 수 없습니다.',action:{view:'drivers',label:'제안 확인'},count:pending.length});
 // HR-01: promises at risk (fewer rounds left than starts still owed) or broken
 const risky=promisesOf(g).filter(p=>p.status==='broken'||(p.status==='active'&&p.season===g.year&&owed(p)-p.starts>=roundsLeft(p)-1&&owed(p)>p.starts));
 if(risky.length)add({id:'promise',kind:'promise',required:false,key:'promise:'+risky.map(p=>p.id+p.status).join(','),title:'출전 약속 점검',detail:risky.map(p=>`${g.drivers.find(d=>d.id===p.driver)?.name??''} ${p.starts}/${owed(p)}`).join(', '),assignee:principal,impact:'약속을 지키지 못하면 드라이버 사기가 떨어지고 재협상해야 합니다.',action:{view:'drivers',label:'출전 약속'},count:risky.length});
 if(owner(g)){const used=occupiedSlots(t.projects,'research');
  if(used<RESEARCH_SLOTS)add({id:'research',kind:'research',required:false,key:'research:'+used,title:'빈 연구 슬롯',detail:`${RESEARCH_SLOTS-used} / ${RESEARCH_SLOTS}칸 비어 있음`,assignee:'기술 책임자',impact:'비어 있는 동안 차량 개발이 진행되지 않습니다.',action:{view:'garage',label:'개발 발주'},count:RESEARCH_SLOTS-used});
  const offers=(g.office?.sponsors||[]).filter(s=>s.status==='offer');
  if(offers.length)add({id:'sponsor',kind:'sponsor',required:false,title:'스폰서 제안 검토',detail:`${offers.length}건`,assignee:'상업 담당',impact:'수락하지 않은 제안은 수입 전망에 넣지 않습니다.',action:{view:'office',label:'인사·사업실'},count:offers.length});
  const expiring=(g.business?.contracts||[]).filter(p=>p.status==='active'&&p.end>=g.day&&daysBetween(g.day,p.end)<=30);
  if(expiring.length)add({id:'partnership',kind:'partnership',required:false,title:'제휴 만료 임박',detail:`${expiring.length}건`,due:expiring.map(p=>p.end).sort()[0],assignee:'상업 담당',impact:'만료되면 제휴 지원·할인이 끝납니다.',action:{view:'partners',label:'제휴 팀'},count:expiring.length});}
 return out.sort((a,b)=>Number(b.required)-Number(a.required)||(a.due||'9999').localeCompare(b.due||'9999'));
}
/** Recent news with the same text folded into one line with a count (newest first). */
export function groupedNews(g:Game,limit=8){const map=new Map<string,{text:string;day:string;count:number}>();for(const n of g.news||[]){const e=map.get(n.text);if(e)e.count++;else map.set(n.text,{text:n.text,day:n.day,count:1});}return [...map.values()].slice(0,limit);}
export const delegationOf=(g:Game)=>readDelegation(g.delegation);
/** Steps the delegated run carries out itself; they never stop it. */
const RUN_HANDLES=new Set<WorkKind>(['weekend','confirm','season','next-gp']);
export function stopItems(g:Game){const d=delegationOf(g),yearEnd=`${g.year}-12-31`;return workItems(g).filter(x=>!RUN_HANDLES.has(x.kind)&&(x.required||(x.kind==='injury'&&d.stopOn.injury&&x.detail.includes('레이스 드라이버'))||(x.kind==='contract'&&d.stopOn.contract&&daysBetween(g.day,yearEnd)<=60)||(x.kind==='research'&&d.stopOn.research)||(x.kind==='cap'&&d.stopOn.cap)));}
const keyOf=(x:WorkItem)=>x.key||x.id;
export const stopKeys=(g:Game)=>stopItems(g).map(keyOf);
/** Stop items that were not there when the run started (a new item, or a new driver in a grouped one). */
export function newStops(g:Game,known:string[]){const seen=new Set(known);return stopItems(g).filter(x=>!seen.has(keyOf(x))).map(x=>({kind:x.kind,title:x.title,detail:x.detail}));}
export {setDelegation} from './delegation';
