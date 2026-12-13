import {respond} from './staff-desk';
// Backlog CM-04 (work home) and CM-05 (delegation with conditional stop).
// One list of things that need the user, each with its deadline, who handles it, what happens if it is left, and the
// screen where it is done. Items of the same kind are grouped into one entry with a count (no duplicate notices).
// The same list decides when delegated auto-progress must stop: a new required item always stops it; the optional
// conditions are the user's delegation scope.
import type {Game} from './game';
import {mySquad,nextFixture,teamName,money} from './game';
import {selectionHealthy,injuryFor,injuryDay} from './injury-status';
import {windowOpen} from './competition-rules';
import {boardTrustView} from './board-trust';
import {readinessView} from './tactical-readiness';
import {clubUnavailable} from './player-development';

export type WorkKind='offer'|'lineup-plan'|'lineup'|'board'|'cash'|'cash-floor'|'injury'|'contract'|'window'|'payment'|'readiness'|'prep'|'sponsor';
export type WorkOwner='감독'|'구단주'|'재무 담당'|'의료진'|'스카우트'|'이사회';
export type WorkView='tactics'|'training'|'squad'|'transfers'|'finance'|'owner'|'home'|'office';
export type WorkItem={id:string;kind:WorkKind;required:boolean;title:string;detail:string;due?:string;assignee:WorkOwner;impact:string;action:{view:WorkView;label:string};count:number;key?:string};
export {DEFAULT_DELEGATION,delegationSchema,type Delegation} from './delegation';
import {DEFAULT_DELEGATION,type Delegation} from './delegation';
export const STOP_LABEL:Record<keyof Delegation['stopOn'],string>={injury:'주전 장기 부상',contract:'계약 만료 임박(30일)',window:'이적시장 마감 임박(7일)',readiness:'전술 변경 후 적응 필요'};

const addDays=(day:string,n:number)=>new Date(Date.parse(day)+n*86400000).toISOString().slice(0,10);
const daysBetween=(a:string,b:string)=>Math.round((Date.parse(b)-Date.parse(a))/86400000);
const managing=(g:Game)=>g.career?.clubJob!==null&&g.career?.mode!=='owner';
const owning=(g:Game)=>g.career?.mode==='owner'&&g.career?.clubJob!==null;
/** First day the transfer window of the user's league closes, within `horizon` days, or undefined. */
function windowCloses(g:Game,horizon:number){const league=g.teams.find(t=>t.id===g.teamId)?.league.replace('reserve:','');if(!league||!windowOpen(g.day,league))return;for(let i=1;i<=horizon;i++)if(!windowOpen(addDays(g.day,i),league))return addDays(g.day,i-1);}
export function workItems(g:Game):WorkItem[]{
 const out:WorkItem[]=[],add=(x:Omit<WorkItem,'count'>&{count?:number})=>out.push({count:1,...x});
 if(g.career?.clubJob===null||!g.teamId)return out;
 const squad=mySquad(g),f=nextFixture(g),fday=f?.date;
 // lineup: the next match cannot start with an injured or unavailable player in the eleven
 if(managing(g)&&f&&!g.match){const xi=g.tactics.lineup,bad=xi.filter(id=>{const p=squad.find(x=>x.id===id);return !p||!selectionHealthy(g,p)||clubUnavailable(g,p,fday||g.day);});
  if(xi.length!==11||bad.length)add({id:'lineup',kind:'lineup',required:true,title:'선발 명단 정리',detail:xi.length!==11?`선발 ${xi.length}명`:`출전할 수 없는 선수 ${bad.length}명`,due:fday,assignee:'감독',impact:'명단을 고치기 전에는 경기를 시작할 수 없습니다.',action:{view:'tactics',label:'전술에서 선발 정리'}});}
 const board=boardTrustView(g);
 if(board&&board.difficulty!=='off'&&!g.career?.sandbox){
  if(board.stage==='ultimatum'&&board.ultimatum)add({id:'board',key:'board:ultimatum',kind:'board',required:true,title:'이사회 최후통첩',detail:`${board.ultimatum.matches}경기에서 승점 ${board.ultimatum.target}점 이상 · 현재 ${board.ultimatum.points}점`,due:board.ultimatum.deadline,assignee:'이사회',impact:'기한 안에 목표를 채우지 못하면 경질됩니다.',action:{view:owning(g)?'owner':'home',label:'이사회 평가 보기'}});
  else if(board.stage==='vote'||board.stage==='crisis')add({id:'board',key:'board:vote',kind:'board',required:true,title:'이사회 신임 투표 단계',detail:`신뢰도 ${Math.round(board.score)}`,due:board.nextReview,assignee:'이사회',impact:'다음 평가에서 신뢰도가 더 낮으면 최후통첩 단계로 넘어갑니다.',action:{view:owning(g)?'owner':'home',label:'이사회 평가 보기'}});
 }
 const sandbox=!!g.career?.sandbox,weekly=squad.reduce((a,p)=>a+p.wage,0);
 if(!sandbox&&g.balance<0)add({id:'cash',kind:'cash',required:true,title:'구단 잔고 적자',detail:money(g.balance),assignee:owning(g)?'구단주':'재무 담당',impact:'적자가 이어지면 이사회 신뢰와 재정 규정 평가가 나빠집니다.',action:{view:'finance',label:'재무 확인'}});
 const floor=g.delegation?.cashFloor||0;
 if(!sandbox&&floor>0&&g.balance>=0&&g.balance<floor)add({id:'cash-floor',kind:'cash-floor',required:true,title:'설정한 최소 잔고 아래',detail:`${money(g.balance)} / 최소 ${money(floor)}`,assignee:'재무 담당',impact:'위임 조건에 따라 자동 진행이 멈춥니다.',action:{view:'finance',label:'재무 확인'}});
 else if(!sandbox&&g.balance>=0&&weekly>0&&g.balance<weekly*8)add({id:'cash-low',kind:'cash',required:false,title:'잔고가 주급 8주분 미만',detail:`${money(g.balance)} · 주급 ${money(weekly)}`,assignee:owning(g)?'구단주':'재무 담당',impact:'선수 영입이나 시설 투자가 어려워질 수 있습니다.',action:{view:'finance',label:'재무 확인'}});
 // injuries: one grouped entry; required only when a regular starter is out for two weeks or more
 const out_=(p:any)=>{const r=injuryFor(g,p);return Math.max(p.injury||0,r?r.until-injuryDay(g):0);},injured=squad.filter(p=>!selectionHealthy(g,p)||p.injury>0),starters=new Set(g.tactics.lineup);
 if(injured.length){const longest=Math.max(0,...injured.map(out_)),keyOut=injured.filter(p=>starters.has(p.id)&&out_(p)>=14);
  add({id:'injury',kind:'injury',required:false,title:'부상 선수',detail:`${injured.length}명 · 최장 ${longest}일`+(keyOut.length?` · 주전 ${keyOut.length}명 장기 이탈`:''),assignee:'의료진',key:'injury:'+keyOut.map(p=>p.id).sort().join(','),impact:keyOut.length?'주전 공백을 메울 선수와 전술을 정해야 합니다.':'회복 전까지 선발로 쓸 수 없습니다.',action:{view:'squad',label:'선수단 보기'},count:injured.length});}
 const contracts=(g.finance?.contracts||[]).filter(c=>c.club===g.teamId&&!c.loan&&c.end>=g.day&&daysBetween(g.day,c.end)<=90);
 if(contracts.length){const soonest=contracts.map(c=>c.end).sort()[0];add({id:'contract',kind:'contract',required:false,title:'계약 만료 예정',detail:`${contracts.length}명 · 가장 빠른 만료 ${soonest}`,due:soonest,key:'contract:'+contracts.filter(c=>daysBetween(g.day,c.end)<=30).map(c=>c.player).sort().join(','),assignee:'스카우트',impact:'재계약하지 않으면 이적료 없이 떠납니다.',action:{view:'transfers',label:'계약 확인'},count:contracts.length});}
 const closes=managing(g)||owning(g)?windowCloses(g,10):undefined;
 if(closes)add({id:'window',kind:'window',required:false,title:'이적시장 마감 임박',detail:`마감 ${closes}`,due:closes,assignee:'스카우트',impact:'마감 뒤에는 다음 이적시장까지 선수를 등록할 수 없습니다.',action:{view:'transfers',label:'이적 시장'}});
 const pay=(g.finance?.payments||[]).filter(p=>p.club===g.teamId&&!p.paid&&daysBetween(g.day,p.due)<=30);
 if(pay.length){const total=pay.reduce((a,p)=>a+p.amount,0);add({id:'payment',kind:'payment',required:false,title:'예정된 이적료 지급',detail:`${pay.length}건 · ${money(total)}`,due:pay.map(p=>p.due).sort()[0],assignee:'재무 담당',impact:'지급일에 잔고에서 빠집니다.',action:{view:'transfers',label:'지급 일정'},count:pay.length});}
 if(managing(g)){const r=readinessView(g),changed=r.parts.filter(p=>p.changed);
  if(changed.length)add({id:'readiness',kind:'readiness',required:false,title:'바뀐 전술 적응',detail:`${changed.length}개 부분 · 경기력 −${r.penalty.toFixed(1)}`,due:fday,assignee:'감독',impact:'전술 훈련이나 경기로 이해도가 오를 때까지 경기력이 조금 낮습니다.',action:{view:'training',label:'훈련'}});
  if(f&&fday&&daysBetween(g.day,fday)<=3){const opp=f.h===g.teamId?f.a:f.h;if(r.prep?.opponent!==opp)add({id:'prep',kind:'prep',required:false,title:'다음 경기 준비',detail:teamName(g.teams.find(t=>t.id===opp)),due:fday,assignee:'감독',impact:'경기 준비 훈련은 다음 상대에게만 효과가 있습니다.',action:{view:'training',label:'훈련'}});}}
 if(g.office&&owning(g)){const offers=g.office.sponsors.filter(s=>s.status==='offer');if(offers.length)add({id:'sponsor',kind:'sponsor',required:false,title:'스폰서 제안 검토',detail:`${offers.length}건`,assignee:'구단주',impact:'수락하지 않은 제안은 수입 전망에 넣지 않습니다.',action:{view:'office',label:'구단 사무국'},count:offers.length});}
 // MK-01/02: offers that wait for the user (a counter to answer, an agreement to sign) or for the other side.
 const offers=(g.offers?.offers||[]).filter(o=>o.club===g.teamId&&['countered','agreed','pending'].includes(o.status)),todo=offers.filter(o=>o.status!=='pending');
 if(offers.length&&managing(g))add({id:'offer',kind:'offer',required:false,title:todo.length?'영입 제안 응답 필요':'영입 제안 답변 대기',detail:todo.length?`처리할 제안 ${todo.length}건 · 대기 ${offers.length-todo.length}건`:`대기 ${offers.length}건`,due:offers.map(o=>o.status==='agreed'?o.expires||o.deadline:o.deadline).sort()[0],key:'offer:'+todo.map(o=>o.id+':'+o.status+':'+o.round).sort().join(','),assignee:'스카우트',impact:todo.length?'기한 안에 서명하거나 답하지 않으면 제안이 만료되고 예약이 풀립니다.':'답변이 올 때까지 예약된 예산은 다른 영입에 쓸 수 없습니다.',action:{view:'transfers',label:'이적 시장'},count:offers.length});
 // CM-06: today's exceptions to the planned eleven, with reasons
 const exceptions=g.lineupPlan?.exceptions||[];
 if(exceptions.length&&managing(g))add({id:'lineup-plan',kind:'lineup-plan',required:false,title:'오늘만 바뀐 선발',detail:`대체 ${exceptions.length}명 · 복귀하면 원래 계획으로`,assignee:'감독',impact:'원래 선발 계획은 보존됩니다. 빠진 선수가 다시 뛸 수 있으면 자동으로 돌아갑니다.',action:{view:'tactics',label:'전술 보기'},count:exceptions.length});
 return out.sort((a,b)=>Number(b.required)-Number(a.required)||(a.due||'9999').localeCompare(b.due||'9999'));
}
/** Recent messages with the same title folded into one line with a count (newest first). */
export function groupedMessages(g:Game,limit=8){const map=new Map<string,{title:string;body:string;day:string;count:number}>();for(const m of g.messages){const e=map.get(m.title);if(e)e.count++;else map.set(m.title,{title:m.title,body:m.body,day:m.day,count:1});}return [...map.values()].slice(0,limit);}
const delegationOf=(g:Game)=>({...DEFAULT_DELEGATION,...g.delegation,stopOn:{...DEFAULT_DELEGATION.stopOn,...g.delegation?.stopOn}});
/** Items that stop delegated auto-progress: every required item, plus the optional ones the user chose. The line-up is
 * not one of them: while the run is delegated the staff pick the eleven, as they always have. */
export function stopItems(g:Game){const d=delegationOf(g);return workItems(g).filter(x=>x.kind!=='lineup'&&(x.required||(x.kind==='injury'&&d.stopOn.injury&&x.detail.includes('주전'))||(x.kind==='contract'&&d.stopOn.contract&&!!x.due&&daysBetween(g.day,x.due)<=30)||(x.kind==='window'&&d.stopOn.window&&!!x.due&&daysBetween(g.day,x.due)<=7)||(x.kind==='readiness'&&d.stopOn.readiness)||(x.kind==='offer'&&x.key!=='offer:')));}
/** Keys of the stop items present when a run starts; only new ones (a new item, or a new player in a grouped one) stop it. */
const keyOf=(x:WorkItem)=>x.key||x.id;
export const stopKeys=(g:Game)=>stopItems(g).map(keyOf);
export function newStops(g:Game,known:string[]){const seen=new Set(known);return stopItems(g).filter(x=>!seen.has(keyOf(x))).map(x=>({kind:x.kind,title:x.title,detail:x.detail}));}
export function setDelegation(g:Game,patch:Partial<Delegation['stopOn']>&{response?:unknown;rules?:Delegation['rules'];cashFloor?:number}):Game{
 if('response' in patch){const copy=structuredClone(g);respond(copy,patch.response);return copy;}
 const d=delegationOf(g),{rules,cashFloor,...stop}=patch;if(cashFloor!==undefined&&(!Number.isFinite(cashFloor)||cashFloor<0))throw Error('최소 잔고를 확인하세요.');
 return {...g,delegation:{...d,...(rules?{rules}:{}),v:1,stopOn:{...d.stopOn,...stop},cashFloor:cashFloor??d.cashFloor}};
}
export const delegation=delegationOf;
