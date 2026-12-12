// Backlog HR-01 (baseball): measurable playing-time and role promises. A promise names a player, a role, a share and
// a period inside the current season:
// - 'regular' (position player): plate appearances of at least share × 3.1 per team game played in the period;
// - 'rotation' (starting pitcher): in the five-man rotation on at least share of the days;
// - 'closer' (reliever): set as closer on at least share of the days;
// - 'roster' (any player): on the active roster on at least share of the days.
// Days (and, for plate appearances, the matching share of games) when the player is injured or called up to a
// national team do not count either way and are recorded as exceptions. At the end a promise is kept, or — the first
// time it falls short — gets a 14-day grace period; falling short again breaks it. A promise may be renegotiated once
// (lower share or a longer period) if the player still trusts the club. Every step is kept in the promise's history.
// Effects: an open promise and a kept one make the player easier to re-sign (extension ask), a broken one harder,
// and a player who has lost trust (two broken promises) refuses to negotiate an extension.
import type {Game,Player} from './baseball-types';
import {addDays,clamp,isPitcher,daysBetween} from './rules';
import {desk,trimDesk,type PromiseKind,type RolePromise} from './club-desk';
export const PROMISE_LABEL:Record<PromiseKind,string>={regular:'주전 출장',rotation:'선발 로테이션',closer:'마무리 투수',roster:'1군 등록'};
export const PROMISE_RULE:Record<PromiseKind,string>={regular:'팀 경기당 3.1타석 기준 타석 비율',rotation:'5인 선발 로테이션에 든 날의 비율',closer:'마무리로 지정된 날의 비율',roster:'1군 등록 일수의 비율'};
export const PROMISE_STATUS:Record<RolePromise['status'],string>={active:'이행 중',grace:'유예 기간',kept:'이행 완료',broken:'약속 파기',cancelled:'취소'};
export const PROMISE_EVENT:Record<RolePromise['history'][number]['event'],string>={made:'약속',exempt:'예외(부상·대표팀 차출)',grace:'유예 14일',renegotiated:'재협상',kept:'이행',broken:'파기',cancelled:'취소'};
export const GRACE_DAYS=14,MAX_ACTIVE=6;
const open=(x:RolePromise)=>x.status==='active'||x.status==='grace';
export const clubPromises=(g:Game,team=g.career.clubJob)=>(g.desk?.promises||[]).filter(x=>g.players.find(p=>p.id===x.player)?.team===team||!open(x));
export const promiseFor=(g:Game,id:string)=>(g.desk?.promises||[]).find(x=>x.player===id&&open(x));
const teamGames=(g:Game,team:string,from:string,to:string)=>g.fixtures.filter(f=>f.done&&(f.home===team||f.away===team)&&f.date>from&&f.date<=to&&f.league!=='NAT').length;
const seasonLast=(g:Game,team:string)=>g.fixtures.filter(f=>!f.done&&(f.home===team||f.away===team)&&f.league!=='NAT').map(f=>f.date).sort().at(-1);
const fits=(p:Player,kind:PromiseKind)=>kind==='regular'?!isPitcher(p):kind==='rotation'?p.pos==='SP':kind==='closer'?p.pos==='RP':true;
function control(g:Game){if(g.match)throw Error('경기 결과를 확정한 후 진행하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 선수와 약속합니다.');const t=g.teams.find(t=>t.id===g.career.clubJob);if(!t||t.league==='NAT')throw Error('클럽에 부임한 후 진행하세요.');return t;}
export function makePromise(g:Game,id:string,kind:PromiseKind,days:number,share=kind==='roster'?.8:kind==='regular'?.7:.8):Game{
 const t=control(g),p=g.players.find(p=>p.id===id&&p.team===t.id);if(!p)throw Error('관리할 수 있는 선수가 아닙니다.');
 if(!PROMISE_LABEL[kind]||!fits(p,kind))throw Error('이 선수에게 맞지 않는 약속입니다.');
 if(!Number.isFinite(share)||share<.3||share>1)throw Error('약속 비율은 30~100%입니다.');
 if(promiseFor(g,id))throw Error('이미 진행 중인 약속이 있습니다. 재협상하세요.');
 if((g.desk?.promises||[]).filter(x=>open(x)&&g.players.find(q=>q.id===x.player)?.team===t.id).length>=MAX_ACTIVE)throw Error(`동시에 지킬 수 있는 약속은 ${MAX_ACTIVE}건입니다.`);
 const last=seasonLast(g,t.id);if(!last)throw Error('남은 시즌 경기가 없습니다. 시즌 중에 약속하세요.');
 if(!Number.isInteger(days)||days<14||days>180)throw Error('약속 기간은 14~180일입니다.');
 const until=[addDays(g.day,days),last].sort()[0];
 const d=desk(g);d.promises=[...(d.promises||[]),{id:`pr-${id}-${g.day}`,player:id,kind,made:g.day,until,share,days:0,met:0,exempt:0,pa0:p.stats.pa,games0:teamGames(g,t.id,'0000',g.day),status:'active',renegotiated:0,history:[{day:g.day,event:'made',note:`${Math.round(share*100)}% · ${until}`}]}];trimDesk(d);
 g.news.unshift({date:g.day,text:`역할 약속 · ${p.name} · ${PROMISE_LABEL[kind]} ${Math.round(share*100)}% · ${until}까지`});return g;
}
const mood=(g:Game,id:string,delta:number)=>{const d=desk(g);d.mood={...d.mood,[id]:clamp((d.mood?.[id]||0)+delta,-3,3)};};
export function renegotiatePromise(g:Game,promiseId:string,share:number,extraDays:number):Game{
 control(g);const x=g.desk?.promises?.find(x=>x.id===promiseId&&open(x));if(!x)throw Error('진행 중인 약속이 아닙니다.');
 if(x.renegotiated>=1)throw Error('재협상은 한 번만 할 수 있습니다.');
 if((g.desk?.mood?.[x.player]||0)<=-2)throw Error('선수가 구단을 신뢰하지 않아 재협상에 응하지 않습니다.');
 if(!Number.isFinite(share)||share<Math.max(.3,x.share-.15)||share>x.share)throw Error('약속 비율은 최대 15%p까지만 낮출 수 있습니다.');
 if(!Number.isInteger(extraDays)||extraDays<0||extraDays>30)throw Error('기간은 최대 30일까지 늘릴 수 있습니다.');
 const t=g.teams.find(t=>t.id===g.career.clubJob)!,last=seasonLast(g,t.id)||x.until;
 x.share=share;x.until=[addDays(x.until,extraDays),last>x.until?last:x.until].sort()[0];x.renegotiated++;x.history.push({day:g.day,event:'renegotiated',note:`${Math.round(share*100)}% · ${x.until}`});mood(g,x.player,-1);return g;
}
export function cancelPromise(g:Game,promiseId:string):Game{control(g);const x=g.desk?.promises?.find(x=>x.id===promiseId&&open(x));if(!x)throw Error('진행 중인 약속이 아닙니다.');x.status='cancelled';x.history.push({day:g.day,event:'cancelled'});mood(g,x.player,-2);return g;}
/** Progress of a promise: the share reached so far against the share promised. */
export function promiseProgress(g:Game,x:RolePromise){
 const p=g.players.find(p=>p.id===x.player);if(!p)return {ratio:0,need:x.share};
 if(x.kind==='regular'){const team=p.team,games=Math.max(0,teamGames(g,team,'0000',g.day)-x.games0),counted=games*(x.days+x.exempt?x.days/(x.days+x.exempt):1),pa=Math.max(0,p.stats.pa-x.pa0);return {ratio:counted?pa/(counted*3.1):1,need:x.share};}
 return {ratio:x.days?x.met/x.days:1,need:x.share};
}
/** Daily: count the day (or record the exception), settle promises whose period ended. */
export function promiseDay(g:Game){
 const list=g.desk?.promises;if(!list?.some(open))return;
 const called=new Set<string>();for(const t of g.tournaments.filter(t=>t.date<=g.day&&t.end>=g.day))for(const ids of Object.values(t.rosters))ids.forEach(id=>called.add(id));
 for(const x of list){if(!open(x))continue;const p=g.players.find(p=>p.id===x.player);
  if(!p||p.team!==g.career.clubJob){x.status='cancelled';x.history.push({day:g.day,event:'cancelled',note:'이적'});continue;}
  const t=g.teams.find(t=>t.id===p.team)!;
  if(p.injuryUntil>g.day||called.has(p.id)){x.exempt++;const lastEv=x.history.at(-1);if(lastEv?.event!=='exempt'||daysBetween(lastEv.day,g.day)>1)x.history.push({day:g.day,event:'exempt',note:p.injuryUntil>g.day?'부상':'대표팀 차출'});else lastEv.day=g.day;x.history=x.history.slice(-20);}
  else{x.days++;if(x.kind==='rotation'?t.lineup.rotation.includes(p.id):x.kind==='closer'?t.lineup.bullpen?.closer===p.id:x.kind==='roster'?p.level==='active':false)x.met++;}
  if(g.day<x.until)continue;
  const {ratio,need}=promiseProgress(g,x);
  if(ratio>=need){x.status='kept';x.history.push({day:g.day,event:'kept',note:`${Math.round(ratio*100)}%`});mood(g,p.id,1);g.news.unshift({date:g.day,text:`약속 이행 · ${p.name} · ${PROMISE_LABEL[x.kind]}`});}
  else if(x.status==='active'&&seasonLast(g,t.id)){x.status='grace';x.until=addDays(g.day,GRACE_DAYS);x.history.push({day:g.day,event:'grace',note:`${Math.round(ratio*100)}% / ${Math.round(need*100)}%`});g.news.unshift({date:g.day,text:`약속 유예 · ${p.name} · ${GRACE_DAYS}일 안에 채우지 못하면 파기됩니다`});}
  else{x.status='broken';x.history.push({day:g.day,event:'broken',note:`${Math.round(ratio*100)}% / ${Math.round(need*100)}%`});mood(g,p.id,-2);g.news.unshift({date:g.day,text:`약속 파기 · ${p.name} · ${PROMISE_LABEL[x.kind]} · 재계약 요구가 높아집니다`});}
 }
 trimDesk(desk(g));
}
