import {respond} from './staff-desk';
// Backlog CM-04 (work home) and CM-05 (delegation with conditional stop), e-Champion side.
// Adapted from Touchline's work-items: one list of what needs the user, each with deadline, owner, impact and the screen
// where it is done. Items of the same kind are one entry with a count (no duplicate notices). The same list decides
// when delegated auto-progress stops: a new required item always stops it; the optional conditions are the user's scope.
import type {GameState,Player} from './types';
import {ownPlayers,lineupErrors,dateLabel} from './engine';
import {injuryFor,injuryDay,selectionHealthy} from './injury-status';
import {boardTrustView,pointsText} from './board-trust';
import {ensureFinance,financeDay,weeklyForecast,SPONSOR_KINDS} from './finance';
import {delegationOf,DEFAULT_DELEGATION,type Delegation} from './delegation';
import {pendingOffers,answeredOffers} from './market-offers';
import {lineupExceptions} from './lineup-plan';

export type WorkKind='job'|'lineup'|'exception'|'board'|'cash'|'cash-floor'|'injury'|'contract'|'staff-contract'|'window'|'offer'|'offer-answer'|'match'|'sponsor'|'request';
export type WorkOwner='감독'|'구단주'|'재무 담당'|'의료진'|'스카우트'|'이사회'|'단장';
export type WorkView='home'|'tactics'|'squad'|'market'|'finance'|'staff';
export type WorkItem={id:string;kind:WorkKind;required:boolean;title:string;detail:string;due?:string;assignee:WorkOwner;impact:string;action:{view:WorkView;label:string};count:number;key?:string};
export type WorkGroup='team'|'money'|'people';
export const WORK_GROUP:Record<WorkKind,WorkGroup>={job:'people',lineup:'team',exception:'team',board:'people',cash:'money','cash-floor':'money',injury:'team',contract:'people','staff-contract':'people',window:'people',offer:'money','offer-answer':'money',match:'team',sponsor:'money',request:'money'};
export const STOP_LABEL:Record<keyof Delegation['stopOn'],string>={injury:'주전 7일 이상 부상',contract:'선수 계약 만료 임박(30일)',window:'등록 창 마감 임박(7일)',offers:'영입 제안에 대한 답변 도착',match:'우리 팀 경기일(직접 지휘)'};
export {DEFAULT_DELEGATION};

/** Whole dollars, the way the finance screens show money. */
export const usd=(n:number)=>(n<0?'-$':'$')+Math.round(Math.abs(n)).toLocaleString('en-US');
const label=(s:GameState,day:number)=>dateLabel({year:s.year,day:Math.min(365,Math.max(0,day))});
const managing=(s:GameState)=>s.mode==='manager';
const daysTo=(s:GameState,date:string)=>Math.round((Date.parse(date)-Date.parse(dateLabel(s)))/86400000);
/** Registration windows of the league calendar (the same days the transfer rules use). */
export const registrationOpen=(day:number)=>day<13||day>=320||(day>=82&&day<92)||(day>=194&&day<202);
/** Last open day of the registration window that is open today, or undefined when it is closed or runs into next year. */
export function windowCloses(day:number){if(!registrationOpen(day)||day>=320)return;for(let d=day+1;d<=365;d++)if(!registrationOpen(d))return d-1;}
const isMine=(s:GameState,home:string,away:string)=>[home,away].includes(s.club)||!!s.national&&[home,away].includes('national:'+s.national);
export function nextOwnFixture(s:GameState){return s.fixtures.filter(f=>!f.result&&f.home&&f.away&&isMine(s,f.home,f.away)).sort((a,b)=>a.day-b.day)[0];}
const remaining=(s:GameState,p:Player)=>{const r=injuryFor(s,p);return r?Math.max(0,r.until-injuryDay(s)):0;};

export function workItems(s:GameState):WorkItem[]{
 const out:WorkItem[]=[],add=(x:Omit<WorkItem,'count'>&{count?:number})=>out.push({count:1,...x});
 const board=boardTrustView(s);
 if(board?.job){add({id:'job',kind:'job',required:true,title:'새 팀 찾기',detail:board.job.offers.length?`감독 제안 ${board.job.offers.length}건`:'제안 대기 중',assignee:'감독',impact:'부임하기 전에는 구단 업무와 경기 지휘를 할 수 없습니다.',action:{view:'home',label:'감독 제안 보기'},count:Math.max(1,board.job.offers.length)});return out;}
 const own=ownPlayers(s),next=nextOwnFixture(s),sandbox=!!s.sandbox;
 if(managing(s)){
  const errors=lineupErrors(s);
  if(errors.length)add({id:'lineup',kind:'lineup',required:true,title:'선발 명단 정리',detail:errors[0],due:next?label(s,next.day):undefined,assignee:'감독',impact:'명단을 고치기 전에는 직접 경기를 시작할 수 없습니다.',action:{view:'tactics',label:'전술에서 선발 정리'}});
  const ex=lineupExceptions(s).filter(x=>x.planned&&x.actual&&x.planned.id!==x.actual.id);
  if(ex.length)add({id:'exception',kind:'exception',required:false,title:'오늘의 선발 예외',detail:ex.map(x=>`${x.role} ${x.planned!.handle} → ${x.actual!.handle}`).join(' · '),due:next?label(s,next.day):undefined,key:'exception:'+ex.map(x=>x.planned!.id).sort().join(','),assignee:'감독',impact:'원래 선발 계획은 그대로 두고, 복귀하면 다시 계획대로 출전합니다.',action:{view:'tactics',label:'선발 계획 보기'},count:ex.length});
 }
 if(board&&board.difficulty!=='off'&&!sandbox){
  if(board.stage==='ultimatum'&&board.ultimatum)add({id:'board',key:'board:ultimatum',kind:'board',required:true,title:'이사회 최후통첩',detail:`${board.ultimatum.matches}경기에서 ${pointsText(board.ultimatum.target)} 이상 · 현재 ${pointsText(board.ultimatum.points)}`,due:board.ultimatum.deadline,assignee:'이사회',impact:'기한 안에 목표를 채우지 못하면 경질됩니다.',action:{view:'home',label:'이사회 평가 보기'}});
  else if(board.stage==='vote'||board.stage==='crisis')add({id:'board',key:'board:'+board.stage,kind:'board',required:true,title:board.stage==='crisis'?'재정 위기 단계':'이사회 신임 투표 단계',detail:`신뢰도 ${Math.round(board.score)}`,due:board.nextReview||undefined,assignee:'이사회',impact:board.stage==='crisis'?'위기 단계에서는 신규 영입과 임대가 동결됩니다.':'다음 평가에서 신뢰도가 더 낮으면 최후통첩 단계로 넘어갑니다.',action:{view:'home',label:'이사회 평가 보기'}});
 }
 if(!sandbox){
  const d=delegationOf(s),weekly=weeklyForecast(s).essential;
  if(s.cash<0)add({id:'cash',kind:'cash',required:true,title:'구단 잔액 적자',detail:usd(s.cash),assignee:s.mode==='owner'?'구단주':'재무 담당',impact:'적자가 이어지면 이사회 신뢰가 떨어지고 재정 위기 단계로 넘어갈 수 있습니다.',action:{view:'finance',label:'재정 확인'}});
  else if(d.cashFloor>0&&s.cash<d.cashFloor)add({id:'cash-floor',kind:'cash-floor',required:true,title:'설정한 최소 잔액 아래',detail:`${usd(s.cash)} / 최소 ${usd(d.cashFloor)}`,assignee:'재무 담당',impact:'위임 조건에 따라 자동 진행이 멈춥니다.',action:{view:'finance',label:'재정 확인'}});
  else if(weekly>0&&s.cash<weekly*4)add({id:'cash-low',kind:'cash',required:false,title:'잔액이 필수 운영비 4주분 미만',detail:`${usd(s.cash)} · 주당 ${usd(weekly)}`,assignee:s.mode==='owner'?'구단주':'재무 담당',impact:'잔액이 부족하면 마케팅 집행이 멈추고 영입이 어려워집니다.',action:{view:'finance',label:'재정 확인'}});
 }
 const injured=own.filter(p=>!selectionHealthy(s,p));
 if(injured.length){const starters=new Set(Object.values(s.lineup||{})),keyOut=injured.filter(p=>starters.has(p.id)&&remaining(s,p)>=7),longest=Math.max(0,...injured.map(p=>remaining(s,p)));
  add({id:'injury',kind:'injury',required:false,title:'부상 선수',detail:`${injured.length}명 · 최장 ${longest}일`+(keyOut.length?` · 주전 ${keyOut.length}명 7일 이상 이탈`:''),key:'injury:'+keyOut.map(p=>p.id).sort().join(','),assignee:'의료진',impact:keyOut.length?'주전 공백은 같은 포지션 선수가 대신하며, 복귀하면 원래 계획대로 돌아갑니다.':'회복 전까지 선발로 쓸 수 없습니다.',action:{view:'squad',label:'선수단 보기'},count:injured.length});}
 const ending=own.filter(p=>p.contractEnd&&!p.loan&&daysTo(s,p.contractEnd)>=0&&daysTo(s,p.contractEnd)<=90).sort((a,b)=>a.contractEnd!.localeCompare(b.contractEnd!));
 if(ending.length)add({id:'contract',kind:'contract',required:false,title:'선수 계약 만료 예정',detail:`${ending.length}명 · 가장 빠른 만료 ${ending[0].contractEnd}`,due:ending[0].contractEnd!,key:'contract:'+ending.filter(p=>daysTo(s,p.contractEnd!)<=30).map(p=>p.id).sort().join(','),assignee:s.mode==='owner'?'단장':'감독',impact:'재계약하지 않으면 계약 만료일에 자유계약 선수가 됩니다.',action:{view:'squad',label:'선수 계약 확인'},count:ending.length});
 const staffEnding=s.staff.filter(p=>p.team===s.club&&p.contractEnd&&daysTo(s,p.contractEnd)>=0&&daysTo(s,p.contractEnd)<=60);
 if(staffEnding.length)add({id:'staff-contract',kind:'staff-contract',required:false,title:'스태프 계약 만료 예정',detail:`${staffEnding.length}명`,due:staffEnding.map(p=>p.contractEnd!).sort()[0],assignee:s.mode==='owner'?'구단주':'단장',impact:'만료되면 해당 스태프 효과가 사라집니다.',action:{view:'staff',label:'스태프 보기'},count:staffEnding.length});
 const closes=windowCloses(s.day);
 if(closes!==undefined&&closes-s.day<=10)add({id:'window',kind:'window',required:false,title:'선수 등록 창 마감 임박',detail:`마감 ${label(s,closes)}`,due:label(s,closes),assignee:'스카우트',impact:'마감 뒤 영입한 선수는 다음 등록 창이 열려야 출전할 수 있습니다.',action:{view:'market',label:'이적 시장'}});
 const pending=pendingOffers(s);
 if(pending.length)add({id:'offer',kind:'offer',required:false,title:'답변 대기 중인 영입 제안',detail:`${pending.length}건 · 예약 ${usd(pending.reduce((a,o)=>a+o.fee,0))}`,due:label(s,Math.min(...pending.map(o=>o.respondBy))),assignee:'스카우트',impact:'답변이 올 때까지 이적료가 예약되어 다른 영입에 쓸 수 없습니다.',action:{view:'market',label:'제안 관리'},count:pending.length});
 const answered=answeredOffers(s);
 if(answered.length)add({id:'offer-answer',kind:'offer-answer',required:false,title:'영입 제안 답변 도착',detail:answered.map(o=>o.handle).join(' · '),key:'offer-answer:'+answered.map(o=>o.id+':'+o.status).join(','),assignee:'스카우트',impact:'거절된 제안은 이유를 확인하고 조건을 바꿔 다시 제안할 수 있습니다.',action:{view:'market',label:'제안 관리'},count:answered.length});
 if(next&&next.day-s.day<=2&&managing(s))add({id:'match',kind:'match',required:false,title:'다가오는 경기',detail:`BO${next.bo} · ${label(s,next.day)}`,due:label(s,next.day),key:'match:'+next.id,assignee:'감독',impact:'직접 지휘하지 않으면 자동 진행 때 코치진이 경기를 치릅니다.',action:{view:'tactics',label:'전술 확인'}});
 if(s.mode==='owner'&&!sandbox){const f=ensureFinance(s),today=financeDay(s),missing=(Object.keys(SPONSOR_KINDS) as (keyof typeof SPONSOR_KINDS)[]).filter(k=>!f.contracts.some(c=>c.kind===k&&c.status==='active'&&c.end>today));
  if(missing.length)add({id:'sponsor',kind:'sponsor',required:false,title:'후원 계약 공백',detail:missing.map(k=>SPONSOR_KINDS[k]).join(' · '),assignee:'구단주',impact:'계약하지 않은 후원 유형은 수입이 없습니다.',action:{view:'finance',label:'스폰서 보기'},count:missing.length});
  const requests=(s.board?.requests||[]).filter(r=>r.status==='pending'&&r.from==='manager');
  if(requests.length)add({id:'request',kind:'request',required:false,title:'감독 요청 결정',detail:`${requests.length}건`,assignee:'구단주',impact:'결정하지 않은 요청은 처리되지 않습니다.',action:{view:'home',label:'인사·사업실'},count:requests.length});}
 return out.sort((a,b)=>Number(b.required)-Number(a.required)||(a.due||'9999').localeCompare(b.due||'9999'));
}
/** Recent club news with the same text folded into one line with a count (newest first). */
export function groupedNews(s:GameState,limit=6){const map=new Map<string,{text:string;day:number;count:number}>();for(const n of s.news){const e=map.get(n.text);if(e)e.count++;else map.set(n.text,{text:n.text,day:n.day,count:1});}return [...map.values()].slice(0,limit);}
const keyOf=(x:WorkItem)=>x.key||x.id;
/** Items that stop delegated auto-progress: every required item, plus the optional ones the user chose. The line-up is
 * not one of them: while the run is delegated the coaches field the best available five. */
export function stopItems(s:GameState){const d=delegationOf(s),soon=(x:WorkItem,n:number)=>!!x.due&&daysTo(s,x.due)<=n;
 return workItems(s).filter(x=>x.kind!=='lineup'&&(x.required||(x.kind==='injury'&&d.stopOn.injury&&x.detail.includes('주전'))||(x.kind==='contract'&&d.stopOn.contract&&soon(x,30))||(x.kind==='window'&&d.stopOn.window&&soon(x,7))||(x.kind==='offer-answer'&&d.stopOn.offers)));}
export const stopKeys=(s:GameState)=>stopItems(s).map(keyOf);
/** Stop items that were not there when the run started (a new item, or a new player in a grouped one). */
export function newStops(s:GameState,known:string[]){const seen=new Set(known);return stopItems(s).filter(x=>!seen.has(keyOf(x))).map(x=>({kind:x.kind,title:x.title,detail:x.detail}));}
/** The stop test auto-progress runs at the start of each day. The match stop fires on the day of our own match. */
export function delegationStop(start:GameState){const known=stopKeys(start),d=delegationOf(start);let reason:{kind:string;title:string;detail:string}[]=[];
 const test=(s:GameState)=>{if(d.stopOn.match&&s.mode==='manager'){const f=s.fixtures.find(f=>!f.result&&f.day===s.day&&f.home&&f.away&&isMine(s,f.home,f.away));if(f){reason=[{kind:'match',title:'우리 팀 경기일',detail:'직접 지휘할 수 있도록 경기 전에 멈췄습니다.'}];return true;}}
  if(d.cashFloor>0&&!s.sandbox&&s.cash<d.cashFloor&&start.cash>=d.cashFloor){reason=[{kind:'cash-floor',title:'설정한 최소 잔액 아래',detail:usd(s.cash)}];return true;}
  const fresh=newStops(s,known);if(fresh.length){reason=fresh;return true;}return false;};
 return {test,reason:()=>reason};}
export function setDelegation(s:GameState,patch:Partial<Delegation['stopOn']>&{response?:unknown;rules?:Delegation['rules'];cashFloor?:number;rest?:number}){
 if('response' in patch){respond(s,patch.response);return;}
 const d=delegationOf(s),{rules,cashFloor,rest,...stop}=patch;
 if(cashFloor!==undefined&&(!Number.isFinite(cashFloor)||cashFloor<0||cashFloor>1e12))throw Error('최소 잔액을 확인하세요.');
 if(rest!==undefined&&(!Number.isInteger(rest)||rest<0||rest>90))throw Error('휴식 기준을 확인하세요.');
 s.delegation={...d,...(rules?{rules}:{}),v:1,stopOn:{...d.stopOn,...stop},cashFloor:cashFloor??d.cashFloor,rest:rest??d.rest};
}
export {delegationOf};
