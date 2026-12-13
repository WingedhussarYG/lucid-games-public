import {respond} from './staff-desk';
// Backlog CM-04 (work home) and CM-05 (delegation with conditional stop), adapted from the touchline design.
// One list of things that need the user, each with its deadline, who handles it, what happens if it is left, and the
// screen where it is done. Items of the same kind are grouped into one entry with a count (no duplicate notices).
// The same list decides when delegated auto-progress must stop: a new required item always stops it; the optional
// conditions are the user's delegation scope.
import type {Game,Player,Position} from './football-types';
import {addDays,autoDepth,available,daysBetween,money,teamOf} from './football-common';
import {nextFixture} from './football-season';
import {capBreakdown,capYear} from './football-cap';
import {tradingOpen} from './football-transactions';
import {boardTrustView} from './board-trust';
import {DEFAULT_DELEGATION,type Delegation} from './delegation';
import {myOffers} from './fa-offers';
import {myTalks} from './trade-talks';
import {promisesOf,promiseProgress,PROMISE_LABEL} from './promises';
export {DEFAULT_DELEGATION,delegationSchema,type Delegation} from './delegation';

export type WorkKind='trade'|'promise'|'offer'|'match'|'draft'|'depth'|'board'|'cash'|'cash-floor'|'cap'|'injury'|'contract'|'window'|'portal'|'job'|'sponsor';
export type WorkOwner='감독'|'구단주'|'체육국장'|'단장'|'재무 담당'|'의료진'|'스카우트'|'이사회';
export type WorkView='home'|'match'|'roster'|'tactics'|'market'|'club'|'office'|'career'|'schedule';
/** A fix the work list can apply in place (CM-08): the same rule the screen behind `action` would apply. */
export type WorkFix='depth';
export type WorkItem={id:string;kind:WorkKind;required:boolean;title:string;detail:string;due?:string;assignee:WorkOwner;impact:string;action:{view:WorkView;label:string};fix?:{id:WorkFix;label:string};count:number;key?:string};
export const STOP_LABEL:Record<keyof Delegation['stopOn'],string>={injury:'주전 2주 이상 부상',contract:'계약 만료 임박(30일)',window:'트레이드 마감 임박(7일)',job:'새 감독직 제안'};
/** Starters per position in the base sets; the depth chart's first entries at each position. */
export const STARTER_SLOTS:Record<Position,number>={QB:1,RB:1,WR:3,TE:1,OT:2,OG:2,C:1,DL:4,LB:3,CB:2,S:2,K:1,P:1};
const managing=(g:Game)=>!!g.career.job&&g.career.job===g.teamId&&g.career.mode!=='owner';
const owning=(g:Game)=>!!g.career.job&&g.career.job===g.teamId&&g.career.mode==='owner';
const ownerTitle=(g:Game):WorkOwner=>teamOf(g).league==='CFB'?'체육국장':'구단주';
const injuredUntil=(g:Game,p:Player)=>p.injuryUntil&&p.injuryUntil>g.day?p.injuryUntil:'';
/** League-year rollover day on which contracts ending in season `capYear` expire. */
export const contractExpiry=(g:Game)=>`${capYear(g)+1}-03-11`;
/** Depth-chart starters who cannot play today. */
export function depthProblems(g:Game){const t=teamOf(g),squad=new Map(g.players.filter(p=>p.team===t.id).map(p=>[p.id,p]));const out:Player[]=[];
 for(const [pos,n] of Object.entries(STARTER_SLOTS) as [Position,number][])for(const id of (t.tactics.depth[pos]||[]).slice(0,n)){const p=squad.get(id);if(!p||!available(p,g.day,g))out.push(p||({id,name:id} as Player));}
 return out;}
/** Highest-rated players at each starter slot, injured or not: the regulars whose absence matters. */
function regulars(g:Game){const squad=g.players.filter(p=>p.team===g.teamId),out=new Set<string>();for(const [pos,n] of Object.entries(STARTER_SLOTS) as [Position,number][])squad.filter(p=>p.pos===pos).sort((a,b)=>b.rating-a.rating).slice(0,n).forEach(p=>out.add(p.id));return out;}
/** Last day the trade window is open, if it closes within `horizon` days. */
function windowCloses(g:Game,horizon:number){if(!tradingOpen(g))return;for(let i=1;i<=horizon;i++)if(!tradingOpen({...g,day:addDays(g.day,i)}))return addDays(g.day,i-1);}
function portalCloses(g:Game){const md=g.day.slice(5);if(md>='01-02'&&md<='01-16')return g.day.slice(0,4)+'-01-16';}
export function workItems(g:Game):WorkItem[]{
 const out:WorkItem[]=[],add=(x:Omit<WorkItem,'count'>&{count?:number})=>out.push({count:1,...x});
 if(!g.career.job||g.career.job!==g.teamId)return out;
 const t=teamOf(g),agl=t.league==='AGL',sandbox=g.career.sandbox,f=nextFixture(g),fday=f?.date;
 if(g.match)add({id:'match',kind:'match',required:true,title:'진행 중인 경기',detail:`${teamOf(g,g.match.home).short} ${g.match.score.join(':')} ${teamOf(g,g.match.away).short}`,due:g.day,assignee:'감독',impact:'경기를 마치기 전에는 일정 진행·영입·자동 진행을 할 수 없습니다.',action:{view:'match',label:'경기 화면으로'}});
 if(agl&&g.draft.active&&!g.draft.complete)add({id:'draft',kind:'draft',required:true,title:'신인 드래프트 진행 중',detail:`${g.draft.index+1}번째 지명 차례`,due:g.day,assignee:'단장',impact:'드래프트를 마치기 전에는 다음 시즌으로 넘어갈 수 없습니다.',action:{view:'market',label:'드래프트로'}});
 if(managing(g)&&!g.match&&f){const bad=depthProblems(g);if(bad.length)add({id:'depth',kind:'depth',required:false,title:'뎁스 차트 정리',detail:`주전 자리에 뛸 수 없는 선수 ${bad.length}명`,due:fday,assignee:'감독',impact:'경기에서는 다음 순번 선수가 대신 나섭니다. 순번을 직접 정하면 의도한 선수가 먼저 나섭니다.',action:{view:'tactics',label:'플레이북에서 확인'},fix:{id:'depth',label:'출전 가능한 선수로 자동 정리'},count:bad.length,key:'depth:'+bad.map(p=>p.id).sort().join(',')});}
 // MK-01/02: answers from free agents wait for a decision before their deadline
 const answered=myOffers(g).filter(o=>o.status==='countered'||o.status==='agreed');
 if(answered.length){const agreed=answered.filter(o=>o.status==='agreed').length;add({id:'offer',kind:'offer',required:true,title:'자유계약 협상 답변',detail:`합의 ${agreed}건 · 역제안 ${answered.length-agreed}건`,due:answered.map(o=>o.deadline).sort()[0],key:'offer:'+answered.map(o=>o.id+o.status+o.round).sort().join(','),assignee:'단장',impact:'기한 안에 서명하거나 다시 제안하지 않으면 협상이 끝나고 예약한 금액이 풀립니다.',action:{view:'market',label:'협상 보기'},count:answered.length});}
 // MK-02: a club answered a trade proposal (agreed: complete within 7 days; countered: revise or let it lapse)
 const talks=myTalks(g).filter(o=>o.status==='countered'||o.status==='agreed');
 if(talks.length){const agreed=talks.filter(o=>o.status==='agreed').length;add({id:'trade',kind:'trade',required:true,title:'트레이드 협상 답변',detail:`합의 ${agreed}건 · 역제안 ${talks.length-agreed}건`,due:talks.map(o=>o.deadline).sort()[0],key:'trade:'+talks.map(o=>o.id+o.status+o.round).sort().join(','),assignee:'단장',impact:'기한 안에 확정하거나 다시 제안하지 않으면 협상이 끝나고 묶어 둔 연봉 상한 공간이 풀립니다.',action:{view:'market',label:'협상 보기'},count:talks.length});}
 // HR-01: role promises that can no longer be kept without changes
 const risky=promisesOf(g).filter(x=>(x.status==='active'||x.status==='grace')&&promiseProgress(x).atRisk);
 if(risky.length)add({id:'promise',kind:'promise',required:false,title:'출전 약속 위험',detail:risky.map(x=>`${g.players.find(p=>p.id===x.player)?.name??x.player} · ${PROMISE_LABEL[x.kind]}`).join(', '),due:fday,key:'promise:'+risky.map(x=>x.id).sort().join(','),assignee:'감독',impact:'남은 경기를 모두 뛰어도 약속을 채울 수 없습니다. 재협상하지 않으면 불이행으로 기록되고 다음 계약에서 더 높은 연봉을 요구합니다.',action:{view:'roster',label:'약속 확인'},count:risky.length});
 const board=boardTrustView(g);
 if(board&&board.difficulty!=='off'&&!sandbox){
  if(board.stage==='ultimatum'&&board.ultimatum)add({id:'board',key:'board:ultimatum',kind:'board',required:true,title:'이사회 최후통첩',detail:`${board.ultimatum.matches}경기에서 ${board.ultimatum.target}승 이상 · 현재 ${board.ultimatum.points}승`,due:board.ultimatum.deadline,assignee:'이사회',impact:'기한 안에 목표를 채우지 못하면 경질됩니다.',action:{view:'career',label:'이사회 평가 보기'}});
  else if(board.stage==='vote'||board.stage==='crisis')add({id:'board',key:'board:vote',kind:'board',required:true,title:'이사회 신임 투표 단계',detail:`신뢰도 ${Math.round(board.score)}`,due:board.nextReview||undefined,assignee:'이사회',impact:'다음 평가에서 신뢰도가 더 낮으면 최후통첩 단계로 넘어갑니다.',action:{view:'career',label:'이사회 평가 보기'}});
 }
 const payroll=agl?g.players.filter(p=>p.team===t.id).reduce((a,p)=>a+p.salary,0)/12:t.nilBudget/12,floor=g.delegation?.cashFloor||0;
 if(!sandbox&&t.budget<0)add({id:'cash',kind:'cash',required:true,title:'운영 자본 적자',detail:money(t.budget),assignee:owning(g)?ownerTitle(g):'재무 담당',impact:'적자가 이어지면 이사회 신뢰가 떨어지고 영입 예산이 막힙니다.',action:{view:'club',label:'재무 확인'}});
 else if(!sandbox&&floor>0&&t.budget<floor)add({id:'cash-floor',kind:'cash-floor',required:true,title:'설정한 최소 잔고 아래',detail:`${money(t.budget)} / 최소 ${money(floor)}`,assignee:'재무 담당',impact:'위임 조건에 따라 자동 진행이 멈춥니다.',action:{view:'club',label:'재무 확인'}});
 else if(!sandbox&&payroll>0&&t.budget<payroll*2)add({id:'cash-low',kind:'cash',required:false,title:'운영 자본이 선수 급여 2개월분 미만',detail:`${money(t.budget)} · 월 급여 ${money(payroll)}`,assignee:owning(g)?ownerTitle(g):'재무 담당',impact:'계약금·시설 투자를 감당하기 어려울 수 있습니다.',action:{view:'club',label:'재무 확인'}});
 if(agl&&!sandbox){const cap=capBreakdown(g,t.id);if(cap.total>cap.limit)add({id:'cap',kind:'cap',required:false,title:'연봉 상한 초과',detail:`${money(cap.total)} / 상한 ${money(cap.limit)}`,assignee:'단장',impact:'상한 공간이 생길 때까지 자유계약 영입과 몸값이 늘어나는 트레이드를 할 수 없습니다.',action:{view:'roster',label:'선수단 보기'}});
  else if(cap.limit-cap.total<cap.limit*.02)add({id:'cap-tight',kind:'cap',required:false,title:'연봉 상한 공간 부족',detail:`남은 공간 ${money(cap.limit-cap.total)}`,assignee:'단장',impact:'최저 연봉 선수 한 명을 더 쓰기도 어려울 수 있습니다.',action:{view:'roster',label:'선수단 보기'}});}
 // injuries: one grouped entry; flagged when a regular starter is out for two weeks or more
 const injured=g.players.filter(p=>p.team===t.id&&injuredUntil(g,p)),reg=regulars(g);
 if(injured.length){const days=(p:Player)=>daysBetween(g.day,injuredUntil(g,p)),longest=Math.max(0,...injured.map(days)),keyOut=injured.filter(p=>reg.has(p.id)&&days(p)>=14);
  add({id:'injury',kind:'injury',required:false,title:'부상 선수',detail:`${injured.length}명 · 최장 ${longest}일`+(keyOut.length?` · 주전 ${keyOut.length}명 장기 이탈`:''),assignee:'의료진',key:'injury:'+keyOut.map(p=>p.id).sort().join(','),impact:keyOut.length?'주전 공백을 메울 선수와 뎁스 차트를 정해야 합니다.':'회복 전까지 경기에 나설 수 없습니다.',action:{view:'roster',label:'선수단 보기'},count:injured.length});}
 if(agl){const expiry=contractExpiry(g),left=daysBetween(g.day,expiry);if(left>=0&&left<=120){const ending=g.players.filter(p=>p.team===t.id&&p.contractEnd<=capYear(g));
  if(ending.length)add({id:'contract',kind:'contract',required:false,title:'계약 만료 예정',detail:`${ending.length}명 · 만료 ${expiry}`,due:expiry,key:'contract:'+(left<=30?ending.map(p=>p.id).sort().join(','):''),assignee:'단장',impact:'새 리그연도가 시작되면 자유계약 선수가 되어 떠납니다. 대체 선수를 미리 확보하세요.',action:{view:'roster',label:'계약 확인'},count:ending.length});}}
 const closes=agl&&managing(g)?windowCloses(g,10):undefined;
 if(closes)add({id:'window',kind:'window',required:false,title:'트레이드 마감 임박',detail:`마감 ${closes}`,due:closes,assignee:'단장',impact:'마감 뒤에는 다음 리그연도(3월)까지 트레이드를 할 수 없습니다.',action:{view:'market',label:'트레이드'}});
 const portal=!agl&&managing(g)?portalCloses(g):undefined;
 if(portal)add({id:'portal',kind:'portal',required:false,title:'전학 포털 마감 임박',detail:`마감 ${portal}`,due:portal,assignee:'스카우트',impact:'포털이 닫히면 다음 해 1월까지 전학 선수를 데려올 수 없습니다.',action:{view:'market',label:'대학 모집'}});
 const jobs=g.offers.filter(o=>o.expires>=g.day&&o.team!==g.teamId);
 if(jobs.length&&g.career.mode==='manager')add({id:'job',kind:'job',required:false,title:'감독직 제안',detail:`${jobs.length}건`,due:jobs.map(o=>o.expires).sort()[0],key:'job:'+jobs.map(o=>o.team).sort().join(','),assignee:'감독',impact:'기한이 지나면 제안이 사라집니다. 수락하면 지금 팀을 떠납니다.',action:{view:'career',label:'제안 보기'},count:jobs.length});
 if(g.office&&owning(g)){const offers=g.office.sponsors.filter(s=>s.status==='offer');if(offers.length)add({id:'sponsor',kind:'sponsor',required:false,title:'스폰서 제안 검토',detail:`${offers.length}건`,assignee:ownerTitle(g),impact:'수락하지 않은 제안은 수입 전망에 넣지 않습니다.',action:{view:'office',label:'인사·사업실'},count:offers.length});}
 return out.sort((a,b)=>Number(b.required)-Number(a.required)||(a.due||'9999').localeCompare(b.due||'9999'));
}
/** Recent news with the same text folded into one line with a count (newest first). */
export function groupedNews(g:Game,limit=5){const map=new Map<string,{text:string;date:string;count:number}>();for(const n of g.news){const e=map.get(n.text);if(e)e.count++;else map.set(n.text,{text:n.text,date:n.date,count:1});}return [...map.values()].slice(0,limit);}
export const delegation=(g:Game):Delegation=>({...DEFAULT_DELEGATION,...g.delegation,stopOn:{...DEFAULT_DELEGATION.stopOn,...g.delegation?.stopOn}});
/** Items that stop delegated auto-progress: every required item, plus the optional ones the user chose. The match,
 * the draft and the depth chart are not among them: while the run is delegated the staff handle those, as before. */
export function stopItems(g:Game){const d=delegation(g),soon=(x:WorkItem,n:number)=>!!x.due&&daysBetween(g.day,x.due)<=n;
 return workItems(g).filter(x=>!['match','draft','depth'].includes(x.kind)&&(x.required||(x.kind==='injury'&&d.stopOn.injury&&x.detail.includes('주전'))||(x.kind==='contract'&&d.stopOn.contract&&soon(x,30))||(x.kind==='window'&&d.stopOn.window&&soon(x,7))||(x.kind==='job'&&d.stopOn.job)));}
/** Keys of the stop items present when a run starts; only new ones (a new item, or a new player in a grouped one) stop it. */
const keyOf=(x:WorkItem)=>x.key||x.id;
export const stopKeys=(g:Game)=>stopItems(g).map(keyOf);
export function newStops(g:Game,known:string[]){const seen=new Set(known);return stopItems(g).filter(x=>!seen.has(keyOf(x))).map(x=>({kind:x.kind,title:x.title,detail:x.detail}));}
export function setDelegation(g:Game,patch:Partial<Delegation['stopOn']>&{response?:unknown;rules?:Delegation['rules'];cashFloor?:number}):Game{
 if('response' in patch){const copy=structuredClone(g);respond(copy,patch.response);return copy;}
 const d=delegation(g),{rules,cashFloor,...stop}=patch;if(cashFloor!==undefined&&(!Number.isFinite(cashFloor)||cashFloor<0))throw Error('최소 잔고를 확인하세요.');
 return {...g,delegation:{...d,...(rules?{rules}:{}),v:1,stopOn:{...d.stopOn,...stop},cashFloor:cashFloor??d.cashFloor}};
}
/** CM-08: apply a work item's in-place fix. */
export function applyWorkFix(g:Game,fix:WorkFix):Game{
 if(fix==='depth'){if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(!managing(g))throw Error('구단 운영 모드에서는 감독이 뎁스 차트를 정합니다.');autoDepth(g,g.teamId);return g;}
 throw Error('지원하지 않는 작업입니다.');
}
