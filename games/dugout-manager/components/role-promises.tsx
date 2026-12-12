'use client';
// Backlog HR-01 (baseball): role and playing-time promises — make one with a measurable share and period, follow its
// progress (exceptions for injuries and national call-ups excluded), renegotiate once, and read its history.
import {useState} from 'react';
import {Award} from 'lucide-react';
import type {Game,Team} from '@/lib/game';
import {isPitcher} from '@/lib/rules';
import {makePromise,renegotiatePromise,cancelPromise,promiseProgress,clubPromises,PROMISE_LABEL,PROMISE_RULE,PROMISE_STATUS,PROMISE_EVENT,GRACE_DAYS,MAX_ACTIVE} from '@/lib/role-promises';
import type {PromiseKind} from '@/lib/club-desk';
import {Panel,EmptyState} from './game-ui';
import type {Mutate} from './roster-center';
import './club-desk.css';

const KINDS:PromiseKind[]=['regular','rotation','closer','roster'];
export function PromisePanel({g,team,mutate}:{g:Game;team:Team;mutate:Mutate}){
 const players=g.players.filter(p=>p.team===team.id&&p.contract?.status!=='restricted').sort((a,b)=>a.name.localeCompare(b.name));
 const [id,setId]=useState(''),[kind,setKind]=useState<PromiseKind>('regular'),[days,setDays]=useState(60),[share,setShare]=useState(70);
 if(team.league==='NAT'||g.career.clubJob!==team.id)return null;
 const control=g.career.mode!=='owner'&&!g.match,p=players.find(p=>p.id===id);
 const fits=(k:PromiseKind)=>!p||(k==='regular'?!isPitcher(p):k==='rotation'?p.pos==='SP':k==='closer'?p.pos==='RP':true);
 const list=clubPromises(g,team.id).slice(-12).reverse(),name=(pid:string)=>g.players.find(x=>x.id===pid)?.name||pid;
 return <Panel title="출전·역할 약속" className="mt-5 club-desk" aside={<Award size={18}/>}><div className="p-5 desk-dev">
  <p className="hint">약속은 기간과 비율로 측정합니다. 부상·대표팀 차출 기간은 계산에서 빠집니다. 처음 못 지키면 {GRACE_DAYS}일 유예, 다시 못 지키면 파기됩니다. 재협상은 한 번(비율 최대 15%p 낮춤 또는 기간 최대 30일 연장). 지킨 약속은 재계약 요구를 낮추고, 파기는 높이며, 두 번 파기하면 선수가 재계약 협상에 응하지 않습니다. 동시에 {MAX_ACTIVE}건까지.</p>
  <div className="desk-filters">
   <label>선수<select value={id} onChange={e=>setId(e.target.value)}><option value="">선택</option>{players.map(x=><option key={x.id} value={x.id}>{x.name} · {x.pos}</option>)}</select></label>
   <label>약속<select value={kind} onChange={e=>setKind(e.target.value as PromiseKind)}>{KINDS.filter(fits).map(k=><option key={k} value={k}>{PROMISE_LABEL[k]}</option>)}</select></label>
   <label>기간(일)<input type="number" min={14} max={180} value={days} onChange={e=>setDays(Number(e.target.value))}/></label>
   <label>비율(%)<input type="number" min={30} max={100} value={share} onChange={e=>setShare(Number(e.target.value))}/></label>
  </div>
  <p className="hint">측정 기준: {PROMISE_RULE[fits(kind)?kind:'roster']}</p>
  <button type="button" className="desk-btn primary" disabled={!control||!p||!fits(kind)} onClick={()=>mutate(s=>makePromise(s,id,kind,Math.round(days),share/100),'약속했습니다.')}>약속하기</button>
  {list.length?<div className="desk-scroll mt-4"><table className="desk-table"><thead><tr><th>선수</th><th>약속</th><th>진행</th><th>기한</th><th>상태</th><th>기록</th><th></th></tr></thead><tbody>
   {list.map(x=>{const pr=promiseProgress(g,x),open=x.status==='active'||x.status==='grace';return <tr key={x.id} className={x.status==='grace'?'desk-warn':''}><td>{name(x.player)}</td><td>{PROMISE_LABEL[x.kind]} {Math.round(x.share*100)}%</td><td>{Math.round(pr.ratio*100)}% <small className="block muted">계산 {x.days}일 · 예외 {x.exempt}일</small></td><td>{x.until}</td><td>{PROMISE_STATUS[x.status]}</td>
    <td><small>{x.history.map((h,i)=><span key={i} className="block">{h.day} {PROMISE_EVENT[h.event]}{h.note?<> · {h.note}</>:null}</span>)}</small></td>
    <td>{open&&<div className="flex flex-wrap gap-2"><button type="button" className="desk-btn" disabled={!control||x.renegotiated>=1} onClick={()=>mutate(s=>renegotiatePromise(s,x.id,Math.max(.3,Math.round((x.share-.1)*100)/100),14),'약속을 재협상했습니다.')}>재협상(−10%p · +14일)</button><button type="button" className="desk-btn" disabled={!control} onClick={()=>mutate(s=>cancelPromise(s,x.id),'약속을 취소했습니다.')}>취소</button></div>}</td></tr>;})}
  </tbody></table></div>:<EmptyState>한 약속이 없습니다.</EmptyState>}
 </div></Panel>;
}
