// Backlog HR-01 (football): measurable playing-time promises. A promise names a measure (share of club matches started,
// or played), a target and a period. Every club match is counted; matches the player misses through injury or a national
// call-up are exceptions and leave the denominator. Halfway through, a promise that is clearly behind gets a grace period
// (warning, small morale cost) instead of breaking at once; it can be renegotiated once (lower target or longer period,
// recorded, morale cost). At the end it is kept or broken from the measured share. Every step is logged.
import {notify,type Game,type Match} from './game';
import {clubUnavailable} from './player-development';

export type PromiseKind='starts'|'apps';
export type PromiseState='active'|'grace'|'kept'|'broken'|'cancelled';
export type PromiseEvent='made'|'excused'|'grace'|'recovered'|'renegotiated'|'kept'|'broken'|'cancelled';
export type PlayPromise={id:string;player:string;kind:PromiseKind;target:number;from:string;to:string;checkpoint:string;checked?:boolean;
 matches:number;excused:number;starts:number;apps:number;state:PromiseState;graceUntil?:string;renegotiated:number;
 log:{day:string;event:PromiseEvent;note?:string}[]};
export type Promises={v:1;seq:number;list:PlayPromise[]};
export const PROMISE_KIND_LABEL:Record<PromiseKind,string>={starts:'선발 출전',apps:'출전'};
export const PROMISE_STATE_LABEL:Record<PromiseState,string>={active:'진행 중',grace:'유예 기간',kept:'이행',broken:'불이행',cancelled:'취소'};
export const PROMISE_EVENT_LABEL:Record<PromiseEvent,string>={made:'약속',excused:'예외(부상·차출)',grace:'유예 시작',recovered:'정상화',renegotiated:'재협상',kept:'이행',broken:'불이행',cancelled:'취소'};
const addDays=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
const book=(g:Game):Promises=>g.promises||{v:1,seq:0,list:[]};
const open=(p:PlayPromise)=>p.state==='active'||p.state==='grace';
export const promiseShare=(p:PlayPromise)=>p.matches?Math.round((p.kind==='starts'?p.starts:p.apps)/p.matches*100):100;
const morale=(g:Game,pid:string,by:number):Game=>({...g,players:g.players.map(x=>x.id===pid?{...x,morale:Math.max(0,Math.min(100,x.morale+by))}:x)});
const push=(p:PlayPromise,day:string,event:PromiseEvent,note?:string):PlayPromise=>({...p,log:[...p.log,{day,event,...(note?{note}:{})}].slice(-30)});
function tidy(list:PlayPromise[]){const live=list.filter(open),done=list.filter(p=>!open(p)).slice(-20);return [...done,...live].slice(-40);}
export function makePromise(g:Game,pid:string,kind:PromiseKind,target:number,weeks:number):Game{
 if(g.career?.mode==='owner'||g.career?.clubJob===null)throw Error('프로팀 감독직에서 출전 약속을 할 수 있습니다.');
 const p=g.players.find(x=>x.id===pid&&x.teamId===g.teamId);if(!p)throw Error('내 구단 선수를 선택하세요.');
 if(!['starts','apps'].includes(kind)||!(target>=20&&target<=90)||!(weeks>=4&&weeks<=40))throw Error('약속 조건을 확인하세요.');
 const b=book(g);if(b.list.some(x=>x.player===pid&&open(x)))throw Error('이미 진행 중인 출전 약속이 있습니다.');
 const seq=b.seq+1,days=Math.round(weeks*7);
 const item:PlayPromise={id:'pp'+seq,player:pid,kind,target:Math.round(target),from:g.day,to:addDays(g.day,days),checkpoint:addDays(g.day,Math.round(days/2)),matches:0,excused:0,starts:0,apps:0,state:'active',renegotiated:0,
  log:[{day:g.day,event:'made',note:`${target}% · ${weeks}w`}]};
 return morale({...g,promises:{v:1,seq,list:tidy([...b.list,item])}},pid,5);
}
/** After every club match of the user's team (league, cup or continental). */
export function recordPromiseMatch(g:Game,m:Match):Game{
 const b=g.promises;if(!b?.list.some(open)||(m.home!==g.teamId&&m.away!==g.teamId))return g;
 const started=new Set(m.startingXI?.length?m.startingXI:[...m.homeXI,...m.awayXI]),played=new Set([...m.homeXI,...m.awayXI,...(m.off||[]),...started]);
 const list=b.list.map(p=>{
  if(!open(p))return p;const pl=g.players.find(x=>x.id===p.player);if(!pl||pl.teamId!==g.teamId)return p;
  if(!played.has(p.player)&&(pl.injury>0||clubUnavailable(g,pl,g.day)&&pl.lastAppearance!==g.day))return push({...p,excused:p.excused+1},g.day,'excused',pl.injury>0?'injury':'national');
  return {...p,matches:p.matches+1,starts:p.starts+(started.has(p.player)?1:0),apps:p.apps+(played.has(p.player)?1:0)};
 });
 return {...g,promises:{...b,list}};
}
/** Daily: checkpoint, grace period, end of period, players who left. */
export function settlePromises(g:Game):Game{
 const b=g.promises;if(!b?.list.some(open))return g;
 let out=g;const msgs:[string,string][]=[];
 const list=b.list.map(p0=>{
  let p=p0;if(!open(p))return p;
  const pl=out.players.find(x=>x.id===p.player);
  if(!pl||pl.teamId!==out.teamId)return push({...p,state:'cancelled'},out.day,'cancelled','left');
  const share=promiseShare(p);
  if(out.day>=p.to){
   const kept=share>=p.target;
   out=morale(out,p.player,kept?6:-15);msgs.push([kept?'출전 약속 이행':'출전 약속 불이행',`${pl.name}: ${PROMISE_KIND_LABEL[p.kind]} ${share}% / 약속 ${p.target}% · 예외 ${p.excused}경기`]);
   return push({...p,state:kept?'kept':'broken',graceUntil:undefined},out.day,kept?'kept':'broken',`${share}%`);
  }
  if(p.state==='grace'&&p.graceUntil&&out.day>=p.graceUntil){
   if(share>=p.target-5)return push({...p,state:'active',graceUntil:undefined},out.day,'recovered',`${share}%`);
   out=morale(out,p.player,-15);msgs.push(['출전 약속 불이행',`${pl.name}: 유예 기간 뒤에도 ${PROMISE_KIND_LABEL[p.kind]} ${share}% / 약속 ${p.target}%`]);
   return push({...p,state:'broken',graceUntil:undefined},out.day,'broken',`${share}%`);
  }
  if(p.state==='active'&&!p.checked&&out.day>=p.checkpoint){
   p={...p,checked:true};
   if(p.matches>=3&&share<p.target-10){
    out=morale(out,p.player,-3);msgs.push(['출전 약속 유예',`${pl.name}: ${PROMISE_KIND_LABEL[p.kind]} ${share}% / 약속 ${p.target}% · 4주 안에 따라잡거나 재협상하세요.`]);
    return push({...p,state:'grace',graceUntil:addDays(out.day,28)},out.day,'grace',`${share}%`);
   }
  }
  return p;
 });
 out={...out,promises:{...b,list:tidy(list)}};
 for(const [t,body] of msgs)out=notify(out,t,body);
 return out;
}
/** Once per promise: lower target and/or a longer period. Costs morale; recorded. */
export function renegotiatePromise(g:Game,id:string,target:number,extraWeeks:number):Game{
 const b=book(g),p=b.list.find(x=>x.id===id);if(!p||!open(p))throw Error('진행 중인 약속이 아닙니다.');
 if(p.renegotiated>=1)throw Error('재협상은 한 번만 할 수 있습니다.');
 if(!(target>=20&&target<=p.target)||!(extraWeeks>=0&&extraWeeks<=12))throw Error('재협상 조건을 확인하세요.');
 const next=push({...p,target:Math.round(target),to:addDays(p.to,Math.round(extraWeeks*7)),state:'active',graceUntil:undefined,renegotiated:p.renegotiated+1},g.day,'renegotiated',`${p.target}%→${Math.round(target)}% · +${extraWeeks}w`);
 return morale({...g,promises:{...b,list:b.list.map(x=>x.id===id?next:x)}},p.player,-4);
}
export function promisesView(g:Game){return book(g).list;}
