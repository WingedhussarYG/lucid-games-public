// Backlog HR-01 (measurable playing-time and role promises), e-Champion.
// A transfer, loan or renewal offer can carry a promise: starter (60% of the club's series), rotation (30%) or
// prospect (10%). A player accepts a little less money for it. The promise runs for a fixed period (150 days) from the
// signing and is measured on real line-ups: every club series counts as a chance, unless he could not play — injured,
// not yet registered, called up by his national team the same day — which is recorded as an exception and leaves the
// share untouched. Every 28 days the share is checked: below the target it first goes into a 21-day grace period
// (a warning), and if it is still below at the end of the grace the promise is broken (morale falls and he asks to
// renegotiate). The manager can renegotiate (a lower promise, or the same promise for 60 more days with a bonus); every
// step is kept in the promise's record. At the end of the period the promise is kept or broken.
import type {GameState,Player,Fixture} from './types';
import {lineupFor,money,log} from './engine';

export type PromiseKind='starter'|'rotation'|'prospect';
export const PROMISE_RULE:Record<PromiseKind,{label:string;share:number;wageCut:number}>={
 starter:{label:'주전 보장',share:.6,wageCut:.08},
 rotation:{label:'로테이션 기용',share:.3,wageCut:.04},
 prospect:{label:'유망주 출전 기회',share:.1,wageCut:.02},
};
export type PromiseStatus='active'|'grace'|'broken'|'kept'|'ended';
export const PROMISE_STATUS:Record<PromiseStatus,string>={active:'이행 중',grace:'유예 기간',broken:'불이행 · 재협상 요구',kept:'이행 완료',ended:'종료 · 이적'};
export type PromiseEvent={y:number;d:number;k:'made'|'warning'|'recovered'|'broken'|'renegotiated'|'kept'|'ended'|'exception';note:string};
export type RolePromise={id:string;player:string;handle:string;kind:PromiseKind;start:number;until:number;status:PromiseStatus;
 /** series he could play, series he played, series he could not play (by reason) */
 chances:number;played:number;excused:Record<'injury'|'registration'|'callup',number>;graceUntil?:number;checked:number;renegotiated:number;log:PromiseEvent[]};
export type PromiseBook={v:1;list:RolePromise[]};
export const PROMISE_DAYS=150,CHECK_DAYS=28,GRACE_DAYS=21,MIN_CHANCES=4;
export const EXCUSE_LABEL={injury:'부상',registration:'등록 대기',callup:'대표팀 차출'};
/** Absolute day across seasons (the season is the calendar year). */
export const absDay=(s:Pick<GameState,'year'|'day'>)=>s.year*366+s.day;
export const dayOf=(abs:number)=>({year:Math.floor(abs/366),day:abs%366});
export function promiseBook(s:GameState):PromiseBook{return s.promises&&s.promises.v===1&&Array.isArray(s.promises.list)?s.promises:(s.promises={v:1,list:[]});}
export function validPromises(v:unknown){if(v===undefined)return true;const b=v as PromiseBook;return !!b&&b.v===1&&Array.isArray(b.list)&&b.list.length<=60&&b.list.every(p=>typeof p.id==='string'&&typeof p.player==='string'&&p.kind in PROMISE_RULE&&p.status in PROMISE_STATUS&&Number.isFinite(p.chances)&&Number.isFinite(p.played)&&Array.isArray(p.log));}
const open=(p:RolePromise)=>p.status==='active'||p.status==='grace'||p.status==='broken';
export const openPromises=(s:GameState)=>(s.promises?.list||[]).filter(open);
export const promiseOf=(s:GameState,player:string)=>openPromises(s).find(p=>p.player===player);
export const shareOf=(p:RolePromise)=>p.chances?p.played/p.chances:1;
const note=(s:GameState,p:RolePromise,k:PromiseEvent['k'],text:string)=>{p.log=[...p.log,{y:s.year,d:s.day,k,note:text}].slice(-14);};
const pct=(n:number)=>Math.round(n*100)+'%';
/** Wage the player gives up for the promise (the offer's demand is lowered by this share). */
export const promiseWageCut=(kind?:PromiseKind)=>kind?PROMISE_RULE[kind].wageCut:0;
export function makePromise(s:GameState,p:Player,kind:PromiseKind){
 const book=promiseBook(s);for(const old of book.list.filter(x=>x.player===p.id&&open(x))){old.status='ended';note(s,old,'ended','새 약속으로 대체');}
 const now=absDay(s),pr:RolePromise={id:`${s.year}-${s.day}-${p.id}`,player:p.id,handle:p.handle,kind,start:now,until:now+PROMISE_DAYS,status:'active',chances:0,played:0,excused:{injury:0,registration:0,callup:0},checked:now,renegotiated:0,log:[]};
 note(s,pr,'made',`${PROMISE_RULE[kind].label} · 목표 출전 ${pct(PROMISE_RULE[kind].share)} · ${PROMISE_DAYS}일`);
 book.list=[pr,...book.list.filter(open),...book.list.filter(x=>!open(x)).slice(0,12)].slice(0,40);
 log(s,`${p.handle} 출전 약속 · ${PROMISE_RULE[kind].label}`);
 return pr;
}
function calledUp(s:GameState,p:Player,day:number){if(!p.nationality)return false;const team='national:'+p.nationality;return s.fixtures.some(f=>f.day===day&&(f.home===team||f.away===team));}
/** After a club series (engine.recordResult): count the chance, the appearance or the exception. */
export function promisesAfterSeries(s:GameState,f:Fixture){
 if(!s.promises||![f.home,f.away].includes(s.club))return;const lineup=new Set(lineupFor(s,s.club).map(p=>p.id));
 for(const pr of openPromises(s)){
  const p=s.players.find(x=>x.id===pr.player);if(!p||p.team!==s.club)continue;
  if(lineup.has(p.id)){pr.chances++;pr.played++;continue;}
  const why=p.injuredUntil>s.day?'injury':(p.availableDay||0)>s.day?'registration':calledUp(s,p,f.day)?'callup':null;
  if(why){pr.excused[why]++;note(s,pr,'exception',`${EXCUSE_LABEL[why]} · 집계 제외`);}else pr.chances++;
 }
}
/** Daily (engine.dayEconomy): departures, 28-day checks, grace periods and the end of the period. */
export function promisesDay(s:GameState){
 if(!s.promises)return;const now=absDay(s);
 for(const pr of openPromises(s)){
  const p=s.players.find(x=>x.id===pr.player),target=PROMISE_RULE[pr.kind].share;
  if(!p||p.team!==s.club){pr.status='ended';note(s,pr,'ended','선수가 팀을 떠나 약속 종료');continue;}
  const below=pr.chances>=MIN_CHANCES&&shareOf(pr)<target;
  if(now>=pr.until&&pr.status!=='broken'){
   if(below){pr.status='broken';p.morale=Math.max(30,p.morale-10);note(s,pr,'broken',`기간 종료 · 출전 ${pct(shareOf(pr))} (목표 ${pct(target)})`);log(s,`${p.handle} 출전 약속 불이행 · 재협상 요구`);}
   else{pr.status='kept';p.morale=Math.min(100,p.morale+4);note(s,pr,'kept',`기간 종료 · 출전 ${pct(shareOf(pr))}`);}
   continue;
  }
  if(pr.status==='grace'&&pr.graceUntil!==undefined&&now>=pr.graceUntil){
   if(below){pr.status='broken';p.morale=Math.max(30,p.morale-10);note(s,pr,'broken',`유예 종료 · 출전 ${pct(shareOf(pr))} (목표 ${pct(target)})`);log(s,`${p.handle} 출전 약속 불이행 · 재협상 요구`);}
   else{pr.status='active';delete pr.graceUntil;note(s,pr,'recovered',`유예 중 회복 · 출전 ${pct(shareOf(pr))}`);}
   continue;
  }
  if(pr.status==='active'&&now-pr.checked>=CHECK_DAYS){pr.checked=now;
   if(below){pr.status='grace';pr.graceUntil=now+GRACE_DAYS;p.morale=Math.max(30,p.morale-3);note(s,pr,'warning',`점검 · 출전 ${pct(shareOf(pr))} (목표 ${pct(target)}) · 유예 ${GRACE_DAYS}일`);log(s,`${p.handle} 출전 약속 경고 · 유예 ${GRACE_DAYS}일`);}}
 }
}
export type Renegotiation='lower'|'extend';
/** Renegotiate a promise in grace or broken: a lower promise (no cost), or the same one for 60 more days with a
 *  bonus of 10% of his wage. The new period starts now; the old record stays in the log. */
export function renegotiatePromise(s:GameState,id:string,how:Renegotiation){
 if(s.mode!=='manager')throw Error('선수 면담은 감독이 맡습니다.');
 const pr=openPromises(s).find(x=>x.id===id);if(!pr)throw Error('약속을 찾지 못했습니다.');
 if(pr.status==='active')throw Error('이행 중인 약속은 재협상할 필요가 없습니다.');
 const p=s.players.find(x=>x.id===pr.player);if(!p)throw Error('선수를 찾지 못했습니다.');
 const before=PROMISE_RULE[pr.kind].label;
 if(how==='lower'){const next:PromiseKind|null=pr.kind==='starter'?'rotation':pr.kind==='rotation'?'prospect':null;if(!next)throw Error('더 낮출 수 있는 약속이 없습니다.');pr.kind=next;p.morale=Math.min(100,p.morale+3);}
 else{const bonus=Math.round(p.salary*.1/1000)*1000;if(!s.sandbox&&s.cash<bonus)throw Error('재협상 보너스를 지급할 자금이 부족합니다.');money(s,-bonus,p.handle+' 출전 약속 재협상 보너스','playerContract');p.morale=Math.min(100,p.morale+6);}
 const now=absDay(s);pr.start=now;pr.until=now+(how==='extend'?60:PROMISE_DAYS);pr.checked=now;pr.chances=0;pr.played=0;pr.excused={injury:0,registration:0,callup:0};delete pr.graceUntil;pr.status='active';pr.renegotiated++;
 note(s,pr,'renegotiated',how==='extend'?`${before} → ${PROMISE_RULE[pr.kind].label} · 60일 연장`:`${before} → ${PROMISE_RULE[pr.kind].label}`);
 log(s,`${p.handle} 출전 약속 재협상`);
}
