'use client';
import {useState} from 'react';
import {role,money,type Game} from '@/lib/game';
import {current,emptyRoutine,coaches,rehearse,advertise,type Routine} from '@/lib/club-preparation';
import {makeOffer} from '@/lib/transfer-offers';
import {defaultDeal} from '@/lib/transfers';
type Props={g:Game;act:(f:(x:Game)=>Game,msg?:string)=>void};
export function Routines({g,act}:Props){
 const prep=current(g),last=prep.last,[kind,setKind]=useState<'corner'|'free'>('corner');
 const [r,set]=useState<Routine>(prep.corner||emptyRoutine());
 const players=g.players.filter(p=>p.teamId===g.teamId&&!p.injury&&role(p.pos)!=='GK');
 return <details style={{padding:12,marginBlock:10}}><summary>세트피스 훈련 · 코너킥과 프리킥</summary>
 <div style={{display:'flex',gap:10,flexWrap:'wrap',alignItems:'center',paddingBlock:10}}>
 <select value={kind} onChange={e=>{const k=e.target.value==='free'?'free':'corner';setKind(k);set(prep[k]||emptyRoutine());}}><option value="corner">코너킥</option><option value="free">프리킥</option></select>
 <select value={r.area} onChange={e=>set({...r,area:e.target.value as Routine['area']})}><option value="near">가까운 쪽</option><option value="middle">중앙</option><option value="far">먼 쪽</option></select>
 {(['kicker','runner','target','guard','coach'] as const).map((key,i)=><label key={key}>{['키커','근거리 침투','공중 경합','역습 대비','전담 코치'][i]} <select value={r[key]} onChange={e=>set({...r,[key]:e.target.value})}><option value="">{i===4?'감독':'자동'}</option>{(i===4?coaches(g):players).map(p=><option key={p.id} value={p.id}>{p.name}</option>)}</select></label>)}
 <button type="button" className="primary" disabled={!!g.match} onClick={()=>act(x=>rehearse(x,kind,r),'이번 주 세트피스 훈련 완료')}>훈련 1.5시간 · 이번 주 강화</button></div>
 <p>교체된 선수의 역할은 경기 중 다시 배정합니다. {prep[kind]?.trained}</p>
 {last&&<p>{last.day} · 시도 {last.attempts} · 첫 접촉 {last.contacts} · 슈팅 {last.shots} · 역습 허용 {last.counters}</p>}</details>;
}
export function Vacancy({g,act}:Props){
 const a=current(g).call,[pos,setPos]=useState('MF'),[duty,setDuty]=useState<'attack'|'cover'>('attack'),[limit,setLimit]=useState(5000000),[days,setDays]=useState(14);
 return <details style={{minWidth:175,padding:8}}><summary>영입 공고 · 응답 {a?.responses?.length||0}</summary>
 <div style={{display:'flex',flexWrap:'wrap',gap:8}}><select value={pos} onChange={e=>setPos(e.target.value)}>{['GK','DF','MF','FW'].map(x=><option key={x}>{x}</option>)}</select>
 <select value={duty} onChange={e=>setDuty(e.target.value==='cover'?'cover':'attack')}><option value="attack">공격</option><option value="cover">수비</option></select>
 <label>이적료 상한 <input type="number" min="0" value={limit} onChange={e=>setLimit(Number(e.target.value))}/></label>
 <select value={days} onChange={e=>setDays(Number(e.target.value))}>{[7,14,28].map(x=><option key={x} value={x}>{x}일</option>)}</select>
 <button className="secondary" type="button" onClick={()=>act(x=>advertise(x,pos,duty,limit,days),'다음 날부터 응답이 도착합니다.')}>공고 게시</button></div>
 {a&&<p>{a.position} · {money(a.limit)} · {a.until}</p>}
 {a?.responses?.map(r=>{const p=g.players.find(x=>x.id===r.id&&x.teamId===r.seller);return p&&<p key={r.id}>{g.teams.find(t=>t.id===r.seller)?.name} · {p.name} · {r.loan?'임대':'이적'} {money(r.fee)} <button type="button" className="secondary" onClick={()=>act(x=>makeOffer(x,p.id,{...defaultDeal(p),kind:r.loan?'loan':'permanent',fee:r.fee}),'협상 제안 완료')}>협상 제안</button></p>;})}
 </details>;
}
