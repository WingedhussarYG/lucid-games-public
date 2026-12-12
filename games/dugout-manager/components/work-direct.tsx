'use client';
// Backlog CM-08 (baseball): finish main decisions on the work item itself — send re-signing offers to the players whose
// contracts run out (at the salary each is expected to ask), without leaving the work home.
import type {Game} from '@/lib/game';
import type {WorkItem} from '@/lib/work-items';
import {money} from '@/lib/rules';
import {offerExtension,clubTalks} from '@/lib/trade-talks';
import {extensionAsk} from '@/lib/player-market-value';
import {STATUS_LABEL} from '@/lib/fa-offers';
import type {Mutate} from './roster-center';
export function WorkDirect({g,x,mutate,disabled}:{g:Game;x:WorkItem;mutate:Mutate;disabled?:boolean}){
 const off=disabled||!!g.match||g.career.mode==='owner';
 if(x.kind!=='contract')return null;
 const ids=(x.keys||[]).map(k=>k.slice(9)),players=ids.map(id=>g.players.find(p=>p.id===id)).filter(p=>!!p).slice(0,6);
 const talks=clubTalks(g);
 return <ul className="work-sublist">{players.map(p=>{const open=talks.find(o=>o.target===p!.id&&['pending','countered','agreed'].includes(o.status)),ask=extensionAsk(g,p!,2);
  return <li key={p!.id}><span>{p!.name} · <small className="muted">{p!.pos} · {money(p!.salary)}</small></span>{open?<small className="muted">{STATUS_LABEL[open.status]}</small>:<button type="button" className="desk-btn" disabled={off} onClick={()=>mutate(s=>offerExtension(s,p!.id,ask,2),'재계약 제안을 보냈습니다. 선수가 3일 안에 답합니다.')}>2년 {money(ask)} 제안</button>}</li>;})}</ul>;
}
