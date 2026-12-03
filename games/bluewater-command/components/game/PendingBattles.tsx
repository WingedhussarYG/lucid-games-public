'use client';
import Localised from '@/components/i18n/Localised';

import {useEffect,useState} from 'react';
import {Anchor,Clock3} from 'lucide-react';
import {MAPS} from '@/lib/naval';
import type {PendingSummary} from '@/lib/state';
export default function PendingBattles({battles}:{battles:PendingSummary[]}){
 const [now,setNow]=useState(Date.now());
 useEffect(()=>{const timer=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(timer);},[]);
 if(!battles.length)return null;
 return <Localised><section className="pending-battles" aria-label="복귀한 전투 자동 정산"><div className="pending-heading"><Anchor size={20}/><div><b>복귀한 전투 · 자동 정산 대기 {battles.length}건</b><p>남은 함대가 전투 중입니다. 종료 후 보상이 지급되며, 다른 작전 출항이나 재접속 후에도 정산됩니다.</p></div></div><div className="pending-list">{battles.slice(0,3).map(b=>{const seconds=Math.max(0,Math.ceil((b.readyAt-now)/1000));return <div className="pending-item" key={b.id}><span>{b.ship}<small>{b.era==='historical'?'역사전':'현대전'} · {MAPS.find(m=>m.id===b.map)?.name||b.map}</small></span><b><Clock3 size={14}/>{b.processing?'전투 기록 처리 중…':seconds?`${Math.floor(seconds/60)}:${String(seconds%60).padStart(2,'0')} 후 정산`:'결과 정산 중…'}</b></div>;})}</div></section></Localised>;
}
