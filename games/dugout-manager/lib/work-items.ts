import {respond} from './staff-desk';
// Backlog CM-04 (work home) and CM-05 (delegation with conditional stop), baseball version of the Touchline design.
// One list of things that need the user, each with its deadline, who handles it, what happens if it is left, and the
// screen where it is done. Items of the same kind are grouped into one entry with a count (no duplicate notices).
// The same list decides when delegated auto-progress must stop: a new required item always stops it; the optional
// conditions are the user's delegation scope. Drafts, the line-up and roster repairs are handled by the staff while a
// run is delegated (as the simulation always has), so they never stop it.
import type {Game,Player} from './baseball-types';
import {money,addDays} from './rules';
import {roster,registrationIssues} from './roster';
import {boardTrustView} from './board-trust';
import {pendingDraft} from './draft';
import {pendingRedistribution} from './redistribution';
import {payroll,cbtTax} from './finances';
import {DEFAULT_DELEGATION,type Delegation} from './delegation';
import {clubOffers,isOpen,faCost} from './fa-offers';
import {clubTalks,talkKind,packageOf} from './trade-talks';
import {promiseProgress,PROMISE_LABEL} from './role-promises';
import {clubSuccession} from './succession';
import {extensionAsk} from './player-market-value';
export {DEFAULT_DELEGATION,delegationSchema,type Delegation} from './delegation';

export type WorkKind='draft'|'redistribution'|'board'|'cash'|'cash-floor'|'lineup'|'injury'|'contract'|'window'|'offer'|'sponsor'|'tax'|'fa-offer'|'talk'|'promise'|'succession';
export type WorkOwner='감독'|'구단주'|'재무 담당'|'의료진'|'스카우트'|'이사회';
export type WorkView='draft'|'market'|'career'|'owner'|'lineup'|'roster'|'office'|'home'|'training';
/** `quick` names a change the work home can make in place (CM-08): the line-up repair or accepting the best sponsor offer. */
export type WorkItem={id:string;kind:WorkKind;required:boolean;title:string;detail:string;due?:string;assignee:WorkOwner;impact:string;action:{view:WorkView;label:string};count:number;key?:string;keys?:string[];quick?:'lineup'|'sponsor'|'sign'|'sign-talk'|'meet-counter';target?:string;
 /** UX-01: what is not certain about the item (estimates, the other side's answer, chances). */
 uncertainty?:string};
export const STOP_LABEL:Record<keyof Delegation['stopOn'],string>={injury:'주전 장기 부상(14일 이상)',contract:'시즌 후 계약 만료 선수 발생',window:'트레이드 마감 임박(7일)',offer:'새 감독직 제안'};
/** Kinds the staff settle by themselves during a delegated run. */
const STAFF_KINDS=new Set<WorkKind>(['draft','redistribution','lineup']);

const daysBetween=(a:string,b:string)=>Math.round((Date.parse(b)-Date.parse(a))/86400000);
const clubOf=(g:Game)=>{const id=g.career.clubJob,t=id?g.teams.find(t=>t.id===id):undefined;return t&&t.league!=='NAT'?t:undefined;};
const managing=(g:Game)=>g.career.mode!=='owner';
const owning=(g:Game)=>g.career.mode==='owner';
/** Last day of the current contract year: contracts that end this year run out when the next season opens. */
export const contractExpiry=(g:Game)=>addDays(`${g.year+1}-03-01`,-1);
const injuredDays=(g:Game,p:Player)=>p.injuryUntil>g.day?daysBetween(g.day,p.injuryUntil):0;

export function workItems(g:Game):WorkItem[]{
 const out:WorkItem[]=[],add=(x:Omit<WorkItem,'count'>&{count?:number})=>out.push({count:1,...x});
 const club=clubOf(g);
 if(!club)return out;
 const sandbox=!!g.career.sandbox,mine=g.players.filter(p=>p.team===club.id);
 const draft=pendingDraft(g);
 if(draft)add({id:'draft',kind:'draft',required:true,title:'신인 드래프트 지명',detail:`${draft.league} · ${draft.date}`,due:g.day,assignee:'스카우트',impact:'지명을 마치거나 스카우트에게 위임해야 날짜를 진행할 수 있습니다.',action:{view:'draft',label:'지명 회의 입장'}});
 const redistribution=pendingRedistribution(g);
 if(redistribution)add({id:'redistribution',kind:'redistribution',required:true,title:'재분배 드래프트',detail:redistribution.date,due:g.day,assignee:'스카우트',impact:'지명하거나 위임해야 날짜를 진행할 수 있습니다.',action:{view:'market',label:'이적 시장으로'}});
 const board=boardTrustView(g);
 if(board&&board.difficulty!=='off'&&!sandbox){
  if(board.stage==='ultimatum'&&board.ultimatum)add({id:'board',key:'board:ultimatum',kind:'board',required:true,title:'이사회 최후통첩',detail:`${board.ultimatum.matches}경기에서 ${board.ultimatum.target}승 이상 · 현재 ${board.ultimatum.points}승`,due:board.ultimatum.deadline,assignee:'이사회',impact:'기한 안에 목표를 채우지 못하면 경질됩니다.',action:{view:'career',label:'이사회 평가 보기'}});
  else if(board.stage==='vote'||board.stage==='crisis')add({id:'board',key:'board:'+board.stage,kind:'board',required:true,title:board.stage==='vote'?'이사회 신임 투표 단계':'구단 재정 위기',detail:`신뢰도 ${Math.round(board.score)}`,due:board.nextReview,assignee:'이사회',impact:'다음 평가에서 신뢰도가 더 낮으면 최후통첩 단계로 넘어갑니다.',action:{view:'career',label:'이사회 평가 보기'}});
 }
 const monthly=mine.filter(p=>p.contract?.status!=='restricted').reduce((a,p)=>a+p.salary,0)/12;
 if(!sandbox&&club.budget<0)add({id:'cash',kind:'cash',required:true,title:'구단 잔고 적자',detail:money(club.budget),assignee:owning(g)?'구단주':'재무 담당',impact:'적자가 이어지면 이사회 신뢰와 재정 평가가 나빠집니다.',action:{view:'owner',label:'구단 경영에서 재무 확인'}});
 const floor=g.delegation?.cashFloor||0;
 if(!sandbox&&floor>0&&club.budget>=0&&club.budget<floor)add({id:'cash-floor',kind:'cash-floor',required:true,title:'설정한 최소 잔고 아래',detail:`${money(club.budget)} / 최소 ${money(floor)}`,assignee:'재무 담당',impact:'위임 조건에 따라 자동 진행이 멈춥니다.',action:{view:'owner',label:'구단 경영에서 재무 확인'}});
 else if(!sandbox&&club.budget>=0&&monthly>0&&club.budget<monthly*2)add({id:'cash-low',kind:'cash',required:false,title:'잔고가 선수 급여 2개월분 미만',detail:`${money(club.budget)} · 월 급여 ${money(monthly)}`,assignee:owning(g)?'구단주':'재무 담당',impact:'선수 영입이나 시설 투자가 어려워질 수 있습니다.',action:{view:'owner',label:'구단 경영에서 재무 확인'}});
 // line-up: unavailable starters are replaced on the day by depth backups; the user may want to set them himself
 const next=g.fixtures.filter(f=>!f.done&&(f.home===club.id||f.away===club.id)).sort((a,b)=>a.date.localeCompare(b.date))[0];
 if(managing(g)&&next&&!g.match){const ok=new Set(roster(g,club.id).map(p=>p.id)),bad=club.lineup.order.filter(id=>!ok.has(id)).length,issues=registrationIssues(g,club.id);
  if(bad||issues.length||club.lineup.order.length<9)add({id:'lineup',kind:'lineup',required:false,title:'라인업 정리',detail:issues.length?issues[0]:club.lineup.order.length<9?`선발 타자 ${club.lineup.order.length}명`:`출전할 수 없는 선발 타자 ${bad}명`,due:next.date,assignee:'감독',impact:'경기 당일 수비 뎁스의 백업 선수로 자동 교체됩니다. 직접 정하려면 라인업을 고치세요.',action:{view:'lineup',label:'라인업 · 작전'},quick:issues.length?undefined:'lineup'});}
 // injuries: one grouped entry; the key names the regular starters out for two weeks or more
 const injured=mine.filter(p=>injuredDays(g,p)>0&&(p.level==='active'||p.level==='IL'||p.forty));
 if(injured.length){const starters=new Set([...club.lineup.order,...club.lineup.rotation]),longest=Math.max(...injured.map(p=>injuredDays(g,p))),keyOut=injured.filter(p=>starters.has(p.id)&&injuredDays(g,p)>=14);
  add({id:'injury',kind:'injury',required:false,title:'부상 선수',detail:`${injured.length}명 · 최장 ${longest}일`+(keyOut.length?` · 주전 ${keyOut.length}명 장기 이탈`:''),assignee:'의료진',key:'injury:'+keyOut.map(p=>p.id).sort().join(','),keys:keyOut.map(p=>'injury:'+p.id),impact:keyOut.length?'주전 공백을 메울 선수와 라인업을 정해야 합니다.':'회복 전까지 경기에 나설 수 없습니다.',action:{view:'roster',label:'선수단 보기'},count:injured.length});}
 // contracts that run out when the next season opens (registered players only; minor depth is left to the staff)
 const expiry=contractExpiry(g),expiring=mine.filter(p=>!p.internationalOnly&&p.contractEnd<=g.year&&(p.level==='active'||p.level==='IL'||p.forty)&&p.contract?.status!=='restricted');
 if(expiring.length&&daysBetween(g.day,expiry)<=150)add({id:'contract',kind:'contract',required:false,title:'계약 만료 예정',detail:`${expiring.length}명 · 만료 ${expiry}`,due:expiry,key:'contract:'+expiring.map(p=>p.id).sort().join(','),keys:expiring.map(p=>'contract:'+p.id),assignee:'스카우트',impact:'재계약하지 않으면 다음 시즌 개막 때 자유계약 선수가 됩니다.',action:{view:'market',label:'계약 확인'},count:expiring.length,uncertainty:`예상 요구 연봉 합계 ${money(expiring.reduce((a,p)=>a+extensionAsk(g,p,2),0))} · 선수가 답하기 전까지는 추정입니다`});
 const rule=g.leagues.find(l=>l.id===club.league),deadline=rule?`${g.year}-${rule.tradeDeadline}`:'';
 if(deadline&&g.day<=deadline&&daysBetween(g.day,deadline)<=10)add({id:'window',kind:'window',required:false,title:'트레이드 마감 임박',detail:`마감 ${deadline}`,due:deadline,assignee:'스카우트',impact:'마감 뒤에는 시즌이 끝날 때까지 트레이드할 수 없습니다.',action:{view:'market',label:'트레이드 · 계약'}});
 // MK-01: free-agent offers. An agreed offer must be signed and a counter answered before their deadline (required).
 for(const o of clubOffers(g,club.id).filter(isOpen)){const p=g.players.find(p=>p.id===o.target),name=p?.name||o.target;
  if(o.status==='agreed')add({id:'fa-'+o.id,key:`fa:${o.id}:agreed`,kind:'fa-offer',required:true,title:'FA 계약 서명',detail:`${name} · ${money(o.terms.wage)} × ${o.terms.years}년`,due:o.expires,assignee:'감독',impact:'기한 안에 서명하지 않으면 합의가 만료되고 예약한 예산이 풀립니다.',action:{view:'market',label:'FA · 재계약'},quick:'sign',target:o.id});
  else if(o.status==='countered')add({id:'fa-'+o.id,key:`fa:${o.id}:countered:${o.round}`,kind:'fa-offer',required:true,title:'FA 역제안 답변',detail:`${name} · 연봉 ${money(o.counter?.wage||0)} 요구`,due:o.deadline,assignee:'감독',impact:'기한 안에 조건을 수정하지 않으면 제안이 만료됩니다.',action:{view:'market',label:'FA · 재계약'}});}
 const waiting=clubOffers(g,club.id).filter(o=>o.status==='pending');
 if(waiting.length)add({id:'fa-pending',kind:'fa-offer',required:false,title:'FA 제안 답변 대기',detail:`${waiting.length}건 · 예약 ${money(waiting.reduce((a,o)=>a+faCost(o.terms.wage,o.terms.years),0))}`,due:waiting.map(o=>o.deadline).sort()[0],assignee:'스카우트',impact:'선수가 답할 때까지 첫해 연봉과 에이전트 수수료가 예산에서 예약됩니다.',action:{view:'market',label:'FA · 재계약'},count:waiting.length});
 // MK-02: trade and extension negotiations
 for(const o of clubTalks(g,club.id).filter(isOpen)){const kind=talkKind(o),p=g.players.find(p=>p.id===o.target),label=kind==='trade'?`${g.teams.find(t=>t.id===o.seller)?.short||o.seller} · ${(packageOf(g,o)?.in||[o.target]).map(id=>g.players.find(p=>p.id===id)?.name||id).join(', ')}`:p?.name||o.target;
  if(o.status==='agreed')add({id:'talk-'+o.id,key:`talk:${o.id}:agreed`,kind:'talk',required:true,title:kind==='trade'?'트레이드 서명':'재계약 서명',detail:label,due:o.expires,assignee:'감독',impact:'기한 안에 서명하지 않으면 합의가 만료되고 예약한 예산이 풀립니다.',action:{view:'market',label:'협상 보기'},quick:'sign-talk',target:o.id});
  else if(o.status==='countered')add({id:'talk-'+o.id,key:`talk:${o.id}:countered:${o.round}`,kind:'talk',required:true,title:kind==='trade'?'트레이드 역제안 답변':'재계약 역제안 답변',detail:kind==='trade'?`${label} · 현금 ${money(o.counter?.fee||0)} 요구`:`${label} · 연봉 ${money(o.counter?.wage||0)} 요구`,due:o.deadline,assignee:'감독',impact:'기한 안에 조건을 수정하지 않으면 제안이 만료됩니다.',action:{view:'market',label:'협상 보기'},quick:'meet-counter',target:o.id,uncertainty:'요구 조건을 그대로 받아들이면 합의됩니다. 다른 조건은 다시 거절될 수 있습니다.'});}
 const talking=clubTalks(g,club.id).filter(o=>o.status==='pending');
 if(talking.length)add({id:'talk-pending',kind:'talk',required:false,title:'협상 답변 대기',detail:`${talking.length}건 · 예약 ${money(talking.reduce((a,o)=>a+o.reserve.cash,0))}`,due:talking.map(o=>o.deadline).sort()[0],assignee:'스카우트',impact:'상대가 답할 때까지 트레이드 현금과 재계약 수수료가 예산에서 예약됩니다.',action:{view:'market',label:'협상 보기'},count:talking.length,uncertainty:'상대 구단은 선수 가치·필요도와 경쟁 제안으로 판단하므로 결과는 답변 전까지 알 수 없습니다.'});
 // HR-01: promises in grace or at risk
 for(const x of (g.desk?.promises||[]).filter(x=>(x.status==='active'||x.status==='grace')&&mine.some(p=>p.id===x.player))){const p=mine.find(p=>p.id===x.player)!,pr=promiseProgress(g,x);
  if(x.status==='grace'||(pr.ratio<pr.need&&daysBetween(g.day,x.until)<=14))add({id:'promise-'+x.id,key:`promise:${x.id}:${x.status}`,kind:'promise',required:x.status==='grace',title:x.status==='grace'?'약속 유예 기간':'약속 이행 위험',detail:`${p.name} · ${PROMISE_LABEL[x.kind]} ${Math.round(pr.ratio*100)}% / ${Math.round(pr.need*100)}%`,due:x.until,assignee:'감독',impact:'기한까지 비율을 채우지 못하면 약속이 파기되고 재계약 요구가 높아집니다.',action:{view:'lineup',label:'라인업 · 작전'},uncertainty:'부상·대표팀 차출 기간은 계산에서 빠집니다.'});}
 // DV-01: a regular position with a gap this season and no ready successor
 if(managing(g)){const gaps=clubSuccession(g,club.id).filter(r=>r.severity===2&&!r.successors.some(s=>s.readyIn===0));
  if(gaps.length)add({id:'succession',key:'succession:'+gaps.map(r=>r.role).sort().join(','),kind:'succession',required:false,title:'포지션 공백',detail:gaps.map(r=>r.label||r.role).join(', '),assignee:'스카우트',impact:'이번 시즌 안에 주전이 빠지는 포지션입니다. 영입·육성·재계약 중 대안을 정하세요.',action:{view:'training',label:'후계·육성 계획'},count:gaps.length,uncertainty:'준비 기간은 성장 속도 평균으로 낸 추정입니다.'});}
 const offers=g.offers.filter(o=>o.expires>=g.day);
 if(offers.length)add({id:'offer',kind:'offer',required:false,title:'감독직 제안',detail:`${offers.length}건`,due:offers.map(o=>o.expires).sort()[0],key:'offer:'+offers.map(o=>o.id).sort().join(','),keys:offers.map(o=>'offer:'+o.id),assignee:'감독',impact:'기한이 지나면 제안이 사라집니다.',action:{view:'career',label:'커리어 · 오퍼'},count:offers.length});
 if(g.office&&owning(g)){const open=g.office.sponsors.filter(s=>s.status==='offer');if(open.length){const best=[...open].sort((a,b)=>b.annual-a.annual)[0];add({id:'sponsor',kind:'sponsor',required:false,title:'스폰서 제안 검토',detail:`${open.length}건 · 최고 연 ${money(best.annual)}`,assignee:'구단주',impact:'수락하지 않은 제안은 수입 전망에 넣지 않습니다.',action:{view:'office',label:'인사·사업실'},count:open.length,quick:'sponsor',target:best.id});}}
 if(club.league==='GLB'){const f=g.world?.finances?.[club.id],tax=cbtTax(payroll(g,club.id),f?.cbtYears||0,f?.surchargeYears||0);
  if(tax.over>0)add({id:'tax',kind:'tax',required:false,title:'경쟁균형세 기준 초과',detail:`초과 ${money(tax.over)} · 예상 세금 ${money(tax.tax)}`,due:contractExpiry(g),assignee:'재무 담당',impact:'시즌 평균 연봉 총액으로 다음 시즌 전에 정산됩니다. 40M 이상 초과하면 드래프트 순번도 밀립니다.',action:{view:'owner',label:'구단 경영'}});}
 return out.sort((a,b)=>Number(b.required)-Number(a.required)||(a.due||'9999').localeCompare(b.due||'9999'));
}
/** Recent news with the same text folded into one line with a count (newest first). */
export function groupedNews(g:Game,limit=5){const map=new Map<string,{text:string;date:string;count:number}>();for(const m of g.news){const e=map.get(m.text);if(e)e.count++;else map.set(m.text,{text:m.text,date:m.date,count:1});}return [...map.values()].slice(0,limit);}
export const delegation=(g:Game):Delegation=>({...DEFAULT_DELEGATION,...g.delegation,stopOn:{...DEFAULT_DELEGATION.stopOn,...g.delegation?.stopOn}});
/** Items that stop delegated auto-progress: every required item the staff cannot settle, plus the optional ones the user chose. */
export function stopItems(g:Game){const d=delegation(g),until=(x:WorkItem,n:number)=>!!x.due&&daysBetween(g.day,x.due)<=n;
 return workItems(g).filter(x=>!STAFF_KINDS.has(x.kind)&&(x.required||(x.kind==='injury'&&d.stopOn.injury&&!!x.keys?.length)||(x.kind==='contract'&&d.stopOn.contract)||(x.kind==='window'&&d.stopOn.window&&until(x,7))||(x.kind==='offer'&&d.stopOn.offer)));}
/** Keys of the stop items present when a run starts; only new ones stop it: a new item, or a new member (player, offer)
 * of a grouped one. A member leaving the group (a player recovers, an offer lapses) does not. */
const keysOf=(x:WorkItem)=>x.keys||[x.key||x.id];
export const stopKeys=(g:Game)=>stopItems(g).flatMap(keysOf);
export function newStops(g:Game,known:string[]){const seen=new Set(known);return stopItems(g).filter(x=>keysOf(x).some(k=>!seen.has(k))).map(x=>({kind:x.kind,title:x.title,detail:x.detail}));}
export function setDelegation(g:Game,patch:Partial<Delegation['stopOn']>&{response?:unknown;rules?:Delegation['rules'];cashFloor?:number}):Game{
 if('response' in patch){respond(g,patch.response);return g;}
 const d=delegation(g),{rules,cashFloor,...stop}=patch;if(cashFloor!==undefined&&(!Number.isFinite(cashFloor)||cashFloor<0))throw Error('최소 잔고를 확인하세요.');
 g.delegation={...d,...(rules?{rules}:{}),v:1,stopOn:{...d.stopOn,...stop},cashFloor:cashFloor??d.cashFloor};return g;
}
