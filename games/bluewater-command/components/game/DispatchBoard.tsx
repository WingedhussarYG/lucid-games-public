'use client';
import {useLanguage} from '@/components/i18n/LanguageProvider';
import Localised from '@/components/i18n/Localised';

import {useEffect,useRef,useState} from 'react';
import {Anchor,Check,Clock,Compass,MapPin,Shield,Users} from 'lucide-react';
import {CLASSES,OFFICERS} from '@/lib/naval';
import type {DispatchMember,DispatchMission} from '@/lib/operations';
import type {Boot} from '@/lib/state';
import {Choice,shipLabel,timeLeft} from './OperationControls';
import {DispatchOfficerArt,DispatchShipArt} from './DispatchArtwork';
import DispatchWorldMap from './DispatchWorldMap';

const officerName=(id:string)=>OFFICERS.find(o=>o.id===id)?.name||'미배치';
type Props={boot:Boot;now:number;ready:boolean;act:(a:Record<string,unknown>,message?:string)=>Promise<any>};

export default function DispatchBoard({boot,now,ready,act}:Props){
 const {locale}=useLanguage();
 const money=(n:number)=>n.toLocaleString(locale);
 const shortDate=(n:number)=>new Date(n).toLocaleString(locale,{timeZone:'Asia/Seoul',month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false});


 const {operations:op}=boot,l=op.ledger;
 const [selectedId,setSelectedId]=useState(''),[members,setMembers]=useState<DispatchMember[]>([]),[admiral,setAdmiral]=useState('');
 const panel=useRef<HTMLElement>(null),mapArea=useRef<HTMLDivElement>(null);
 const entries=[...l.dispatches.map(r=>r.mission),...op.missions.filter(m=>!l.dispatches.some(r=>r.mission.id===m.id))];
 const m=entries.find(m=>m.id===selectedId)||l.dispatches.find(r=>r.readyAt<=now)?.mission||entries[0];
 const run=l.dispatches.find(r=>r.mission.id===m?.id),complete=!!m&&l.completed.includes(m.id),expired=!!m&&!run&&now>=op.nextDailyReset;
 const locked=new Set(op.reservedShipIds),crewLocked=new Set(op.reservedOfficerIds);
 const hired=new Set([...op.fleets.historical.officers,...op.fleets.modern.officers]);
 const free=boot.catalog.filter(s=>op.fleets[s.era].owned.includes(s.id)&&!locked.has(s.id));
 const officers=OFFICERS.filter(o=>hired.has(o.id)&&!crewLocked.has(o.id));
 const getShip=(id:string)=>boot.catalog.find(s=>s.id===id);
 function prepare(mission:DispatchMission){
  const pool=free.filter(s=>s.tier>=mission.minTier).sort((a,b)=>a.tier-b.tier),first=pool.find(s=>mission.requiredShipId?s.id===mission.requiredShipId:mission.classes.includes(s.classId));
  const chosen=[...(first?[first]:[]),...pool.filter(s=>s.id!==first?.id)].slice(0,mission.shipCount),captains=officers.filter(o=>o.type==='captain');
  const used=new Set<string>();
  setMembers(Array.from({length:mission.shipCount},(_,i)=>{const ship=chosen[i],assigned=ship&&op.fleets[ship.era].captains[ship.id];const captain=captains.find(o=>!used.has(o.id)&&o.id===assigned)||captains.find(o=>!used.has(o.id)&&o.shipId===ship?.id)||captains.find(o=>!used.has(o.id)&&!Object.values(op.fleets).some(p=>p.captains[p.selected]===o.id))||captains.find(o=>!used.has(o.id));if(captain)used.add(captain.id);return {shipId:ship?.id||'',captainId:captain?.id||''};}));
  setAdmiral(officers.find(o=>o.type==='admiral'&&o.id!==boot.profile.admiral)?.id||officers.find(o=>o.type==='admiral')?.id||'');
 }
 // A server refresh updates mission status without resetting an in-progress formation.
 useEffect(()=>{if(m)prepare(m);if(panel.current)panel.current.scrollTop=0;},[m?.id,boot.sandbox]);
 function chooseRegion(regionId:string){
  const selectedRun=l.dispatches.find(r=>r.mission.regionId===regionId&&r.readyAt<=now)||l.dispatches.find(r=>r.mission.regionId===regionId);
  const target=selectedRun?.mission||op.missions.find(m=>m.regionId===regionId);if(!target)return;
  setSelectedId(target.id);
  if(window.innerWidth<=1100)requestAnimationFrame(()=>panel.current?.scrollIntoView({behavior:'smooth',block:'start'}));
 }
 const selection=(run?.members||members).map(member=>({member,ship:getShip(member.shipId)}));
 const selectedAdmiral=run?.admiralId||admiral;
 const uniqueShips=new Set(members.map(member=>member.shipId)).size===members.length,uniqueCaptains=new Set(members.map(member=>member.captainId)).size===members.length;
 const shipsReady=!!m&&members.length===m.shipCount&&members.every(member=>free.some(s=>s.id===member.shipId&&s.tier>=m.minTier))&&uniqueShips;
 const classReady=!!m&&members.some(member=>{const ship=getShip(member.shipId);return !!ship&&m.classes.includes(ship.classId);});
 const exactReady=!m?.requiredShipId||members.some(member=>member.shipId===m.requiredShipId);
 const crewReady=officers.some(o=>o.id===admiral&&o.type==='admiral')&&uniqueCaptains&&members.every(member=>officers.some(o=>o.id===member.captainId&&o.type==='captain'));
 const canStart=ready&&!run&&!complete&&!expired&&l.dispatches.length<3&&shipsReady&&classReady&&exactReady&&crewReady;
 const requirementShips=m?.requiredShipId?[getShip(m.requiredShipId)!]:m?.classes.map(c=>boot.catalog.find(s=>s.classId===c&&s.tier===m.minTier)!).filter(Boolean)||[];
 const otherEntries=entries.filter(e=>e.regionId===m?.regionId);

 return <Localised><>
  <div className="dispatch-overview"><span><Compass size={18}/><b>{op.missions.length}</b> 오늘의 임무</span><span><Anchor size={18}/><b>{l.dispatches.length} / 3</b> 파견 전대</span><span><Check size={18}/><b>{l.completed.length}</b> 오늘 완료</span><span><Clock size={18}/><b>{l.dispatches.filter(r=>r.readyAt<=now).length}</b> 귀환 완료</span></div>
  <div className="dispatch-workspace">
   <div className="dispatch-map-column" ref={mapArea}>
    <DispatchWorldMap missions={op.missions} runs={l.dispatches} completed={l.completed} selected={m?.regionId} now={now} onSelect={chooseRegion}/>
    {!!l.dispatches.length&&<div className="dispatch-fleet-dock" aria-label="파견 전대 바로 선택"><h2>작전 중인 전대</h2><div>{l.dispatches.map(r=>{const ship=getShip(r.members[0].shipId);return <button key={r.id} className={m?.id===r.mission.id?'selected':''} onClick={()=>{setSelectedId(r.mission.id);if(window.innerWidth<=1100)panel.current?.scrollIntoView({behavior:'smooth',block:'start'});}} aria-label={`${r.mission.region} 전대 · ${timeLeft(r.readyAt-now)}`}><DispatchShipArt ship={ship}/><div><b>{r.mission.region}</b><span>{r.members.length}척 · {r.readyAt<=now?'귀환 완료':timeLeft(r.readyAt-now)}</span></div><DispatchOfficerArt id={r.admiralId} role="admiral"/></button>;})}</div></div>}
    <p className="op-footnote">역사·현대 함선을 함께 편성할 수 있습니다. 파견 중인 함선과 지휘관은 보상 수령 전까지 중복 투입할 수 없으며, 자금과 경험치는 참가 함선 수에 따라 시대별 함대에 나누어 지급합니다.</p>
   </div>
   <section className="dispatch-detail" ref={panel} aria-label="선택한 해역의 파견 편성">
    <button className="dispatch-back-map text-button" onClick={()=>mapArea.current?.scrollIntoView({behavior:'smooth',block:'start'})}><Compass size={17}/>다른 해역 선택</button>
    {m?<>
     <header className="dispatch-detail-heading"><div><span><MapPin size={15}/>{m.region} · {m.port}</span><h2>{m.name}</h2></div><b className={`dispatch-state ${run?run.readyAt<=now?'returned':'deployed':complete?'completed':'available'}`}>{run?run.readyAt<=now?'귀환 완료':'파견 중':complete?'임무 완료':'편성 대기'}</b></header>
     {otherEntries.length>1&&<div className="dispatch-local-missions" aria-label="이 해역의 임무">{otherEntries.map(e=><button key={e.id} aria-pressed={m.id===e.id} className={m.id===e.id?'selected':''} onClick={()=>setSelectedId(e.id)}>{l.dispatches.some(r=>r.mission.id===e.id)?'진행 전대':'오늘의 새 임무'} · {e.name}</button>)}</div>}
     <div className="dispatch-mission-facts"><span><Clock size={15}/>{m.durationMs/3600000}시간</span><span><Users size={15}/>{m.shipCount}척 · 제독 1명</span><span><Shield size={15}/>전 함선 T{m.minTier}+</span></div>
     <div className="dispatch-requirement"><b>{m.requiredShipId?`지정 함급 · ${getShip(m.requiredShipId)?.name}`:`${m.classes.map(c=>CLASSES[c].name).join(' / ')} 중 1척 이상`}</b>{(!run&&!complete)&&<span className={classReady&&exactReady?'satisfied':''}>{classReady&&exactReady?'함종·함급 조건 충족':'필수 함선 편성 필요'}</span>}</div>
     <div className="dispatch-rewards"><b>${money(m.dollars)}</b><span>+{money(m.xp)} XP</span></div>
     {complete?<div className="dispatch-completed"><Check size={30}/><h3>이 임무를 완료했습니다</h3><p>지도에서 다른 해역의 임무를 선택하십시오.</p></div>:<>
      <div className="dispatch-command"><DispatchOfficerArt id={selectedAdmiral} role="admiral"/><div><span className="eyebrow">파견 전대 지휘</span>{run?<><h3>{officerName(selectedAdmiral)}</h3><p>제독 · {selection.length}척 지휘</p></>:<Choice label="파견 제독" value={admiral} onChange={setAdmiral} disabled={!ready} options={officers.filter(o=>o.type==='admiral').map(o=>({value:o.id,label:o.name}))}/>}</div></div>
      <div className="dispatch-formation-title"><h3>{run?'파견 함선과 함장':'함선과 함장 편성'}</h3>{!run&&<button className="text-button" disabled={!ready} onClick={()=>prepare(m)}>자동 편성</button>}</div>
      <div className="dispatch-formation">{selection.map(({member,ship},i)=><article className="dispatch-vessel-card" key={i}>
       <div className="dispatch-vessel-visual"><div><DispatchShipArt ship={ship}/><div className="dispatch-vessel-name"><span>{i+1}번함 · {ship?`${ship.era==='historical'?'역사':'현대'} · T${ship.tier} · ${CLASSES[ship.classId].name}`:'미선택'}</span><b>{ship?.name||'함선을 선택하십시오'}</b></div></div><div className="dispatch-captain"><DispatchOfficerArt id={member.captainId} role="captain"/><span>함장</span><b>{officerName(member.captainId)}</b></div></div>
       {!run&&<div className="dispatch-vessel-selectors"><Choice label={`${i+1}번 파견 함선`} value={member.shipId} disabled={!ready} onChange={id=>setMembers(v=>v.map((x,j)=>i===j?{...x,shipId:id}:x))} options={free.filter(s=>s.tier>=m.minTier).map(s=>({value:s.id,label:shipLabel(s),disabled:members.some((x,j)=>x.shipId===s.id&&i!==j)}))}/><Choice label={`${i+1}번 함장`} value={member.captainId} disabled={!ready} onChange={id=>setMembers(v=>v.map((x,j)=>i===j?{...x,captainId:id}:x))} options={officers.filter(o=>o.type==='captain').map(o=>({value:o.id,label:o.name,disabled:members.some((x,j)=>x.captainId===o.id&&i!==j)}))}/></div>}
      </article>)}</div>
      {!run&&!shipsReady&&<div className="dispatch-required-ships"><p>필요 전력 · T{m.minTier} 이상 {m.shipCount}척</p><div>{requirementShips.map(ship=><figure key={ship.id}><DispatchShipArt ship={ship}/><figcaption>{m.requiredShipId?ship.name:CLASSES[ship.classId].name}</figcaption></figure>)}</div></div>}
      {run?<div className="dispatch-return"><div className="op-progress" role="progressbar" aria-label="파견 진행률" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(Math.max(0,Math.min(100,(now-run.startedAt)/(run.readyAt-run.startedAt)*100)))}><i style={{width:`${Math.max(0,Math.min(100,(now-run.startedAt)/(run.readyAt-run.startedAt)*100))}%`}}/></div><strong aria-live="off">{timeLeft(run.readyAt-now)}</strong><p>{shortDate(run.readyAt)} 귀환 예정 · 한국 시간</p><button className="gold-button" disabled={!ready||now<run.readyAt} onClick={()=>act({action:'dispatchClaim',dispatchId:run.id},'파견 보상을 수령했습니다.')}><Anchor size={18}/>보상 수령 · ${money(m.dollars)}</button></div>:<div className="dispatch-launch">{!crewReady&&<p>대기 중인 제독 1명과 각 함선의 함장을 배치하십시오. 지휘관은 ‘함장 · 제독’에서 영입할 수 있습니다.</p>}{l.dispatches.length>=3&&<p>현재 3개 전대가 모두 파견 중입니다.</p>}{expired&&<p>새 일일 임무를 불러오는 중입니다.</p>}<button className="gold-button" disabled={!canStart} onClick={async()=>{await act({action:'dispatchStart',missionId:m.id,members,admiralId:admiral},'전대를 파견했습니다.');}}><Anchor size={18}/>파견 시작 · {m.durationMs/3600000}시간</button></div>}
     </>}
    </>:<div className="empty-state"><Compass size={38}/><h2>열린 임무를 확인하고 있습니다</h2></div>}
   </section>
  </div>
  {!!l.dispatchHistory.length&&<details className="dispatch-history"><summary>최근 파견 기록 · {l.dispatchHistory.length}건</summary>{l.dispatchHistory.slice(0,5).map(r=><div className="op-history" key={r.id}><span>{r.name}</span><b>+${money(r.dollars)} · {money(r.xp)} XP</b></div>)}</details>}
 </></Localised>;
}
