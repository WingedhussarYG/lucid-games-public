'use client';
import {useLanguage} from '@/components/i18n/LanguageProvider';
import {searchTranslated,translate} from '@/lib/i18n/translate';
import Localised from '@/components/i18n/Localised';

import {useState} from 'react';
import {Search,Users,Shield,Anchor} from 'lucide-react';
import {OFFICERS,NATIONS,CLASSES,levelOf} from '@/lib/naval';
import type {Boot} from '@/lib/state';
import NationFlag from './NationFlag';
type Props={boot:Boot;busy:boolean;signedIn:boolean;act:(a:Record<string,unknown>,message?:string)=>Promise<any>};
export default function OfficerCorps({boot,busy,signedIn,act}:Props){
 const {locale}=useLanguage();

 const [role,setRole]=useState<'admiral'|'captain'>('admiral'),[nation,setNation]=useState('all'),[status,setStatus]=useState('all'),[query,setQuery]=useState(''),[page,setPage]=useState(0);
 const p=boot.profile,op=boot.operations,fleet=op.fleets,ship=boot.catalog.find(sh=>sh.id===p.selected)!,hired=new Set([...fleet.historical.officers,...fleet.modern.officers]);
 const locked=new Set(op.reservedOfficerIds),shipLocked=op.reservedShipIds.includes(ship.id),level=Math.max(levelOf(fleet.historical.xp),levelOf(fleet.modern.xp));
 const assignedShip=(id:string)=>boot.catalog.find(sh=>fleet[sh.era].captains[sh.id]===id);
 const roster=OFFICERS.filter(o=>o.type===role);
 const filtered=roster.filter(o=>{const specialty=boot.catalog.find(s=>s.id===o.shipId);return (nation==='all'||o.nation===nation)&&(status==='all'||status==='hired'&&hired.has(o.id)||status==='free'&&hired.has(o.id)&&!locked.has(o.id)||status==='deployed'&&locked.has(o.id)||status==='recruit'&&!hired.has(o.id))&&searchTranslated(`${o.name} ${o.title} ${NATIONS[o.nation]?.name} ${specialty?.name||''} ${specialty?.english||''}`,query,locale);});
 const lastPage=Math.max(0,Math.ceil(filtered.length/24)-1),shownPage=Math.min(page,lastPage),ready=signedIn&&!busy&&!boot.active&&!op.pvpRoomId;
 const change=(fn:()=>void)=>{fn();setPage(0);};
 return <Localised><div className="officer-corps"><div className="page-heading"><div><span className="eyebrow">OFFICER CORPS</span><h1>함장 · 제독</h1><p>국가마다 제독 한 명, 함선마다 전문 함장 한 명. 영입한 지휘관은 두 시대에서 함께 운용하며, 함장은 다른 함급에도 배치할 수 있습니다.</p></div><span className="subtle-tag">현재 지휘함 · {ship.name}</span></div>
 <div className="base-summary"><span><Shield size={20}/><b>{OFFICERS.filter(o=>o.type==='admiral').length}</b> 제독</span><span><Anchor size={20}/><b>{OFFICERS.filter(o=>o.type==='captain').length}</b> 함장</span><span><Users size={20}/><b>{hired.size}</b> 영입 · <b>{locked.size}</b> 작전 중</span></div>
 <div className="crew-assignment"><div><span>현재 함대 제독</span><b>{OFFICERS.find(o=>o.id===p.admiral)?.name||'미배치'}</b>{p.admiral&&<button className="text-button" disabled={!ready} onClick={()=>act({action:'unassignOfficer',role:'admiral'})}>배치 해제</button>}</div><div><span>{ship.name} 함장</span><b>{OFFICERS.find(o=>o.id===p.captains[ship.id])?.name||'미배치'}</b>{p.captains[ship.id]&&<button className="text-button" disabled={!ready||shipLocked} onClick={()=>act({action:'unassignOfficer',role:'captain'})}>배치 해제</button>}</div></div>
 <div className="management-tools"><div className="management-segments" aria-label="지휘관 역할">{(['admiral','captain'] as const).map(r=><button key={r} aria-pressed={role===r} onClick={()=>change(()=>setRole(r))}>{r==='admiral'?'국가별 제독':'함선별 함장'}</button>)}</div><label className="management-search"><Search size={17}/><input aria-label="지휘관 또는 전문 함선 검색" placeholder="이름 · 전문 함선 검색" value={query} onChange={e=>change(()=>setQuery(e.target.value))}/></label><select aria-label="지휘관 국가" value={nation} onChange={e=>change(()=>setNation(e.target.value))}><option value="all">모든 국가</option>{Object.entries(NATIONS).map(([id,n])=><option key={id} value={id}>{n.name}</option>)}</select><select aria-label="지휘관 상태" value={status} onChange={e=>change(()=>setStatus(e.target.value))}><option value="all">모든 지휘관</option><option value="hired">영입 완료</option><option value="free">작전 대기</option><option value="deployed">작전 중</option><option value="recruit">영입 가능 명단</option></select></div>
 <div className="section-line"><h2>{role==='admiral'?'제독':'함장'} 명부</h2><span>{filtered.length}명</span></div>
 <div className="officer-grid expanded-roster">{filtered.slice(shownPage*24,shownPage*24+24).map(o=>{const own=hired.has(o.id),deployed=locked.has(o.id),assigned=role==='admiral'?p.admiral===o.id:p.captains[ship.id]===o.id,specialty=boot.catalog.find(s=>s.id===o.shipId),posting=role==='captain'?assignedShip(o.id):null;return <article className={`officer-card ${assigned?'assigned':''}`} key={o.id}>
 <div className="officer-header"><span className="officer-portrait"><img src={o.portrait} alt={`${o.name} 지휘관 일러스트`} width={88} height={108} loading="lazy" decoding="async"/></span><span><NationFlag nation={o.nation}/><small>{NATIONS[o.nation].name}</small><small>{deployed?'작전 중':own?'영입 완료':`LV. ${o.level} 해금`}</small></span></div><div className="eyebrow">{o.title}</div><h3>{o.name}</h3>{specialty&&<div className="officer-specialty">{specialty.era==='historical'?'역사':'현대'} · T{specialty.tier} {CLASSES[specialty.classId].name}<b>{specialty.name} 전문 함장</b></div>}<p>{o.description}</p><small className="crew-posting">{deployed?'파견 또는 전투 복귀 대기':posting?`${posting.name} 배치 중`:assigned?'현재 함대 지휘 중':'대기 중'} · 파견 {(op.ledger.officerXp[o.id]||0).toLocaleString(locale)} XP</small>
 <button disabled={!ready||deployed||(own&&(assigned||role==='captain'&&shipLocked))||(!own&&(level<o.level||p.dollars<o.price))} className={assigned?'outline-button':'gold-outline-button'} onClick={()=>act({action:own?'officer':'hireOfficer',officerId:o.id},own?'지휘관을 배치했습니다.':'지휘관을 영입했습니다. 파견 또는 전투에 배치할 수 있습니다.')}>{deployed?'작전 중':assigned?'배치 중':!own?level<o.level?`LV. ${o.level} 해금`:`영입 · $${o.price.toLocaleString(locale)}`:role==='captain'?'현재 함선에 배치':'현재 함대에 배치'}</button></article>;})}</div>
 {!filtered.length&&<div className="empty-state"><Users/><h3>조건에 맞는 지휘관이 없습니다.</h3><button onClick={()=>change(()=>{setQuery('');setNation('all');setStatus('all');})}>필터 초기화</button></div>}
 {lastPage>0&&<div className="management-pagination"><button disabled={!shownPage} onClick={()=>setPage(shownPage-1)}>이전</button><span>{shownPage+1} / {lastPage+1}</span><button disabled={shownPage>=lastPage} onClick={()=>setPage(shownPage+1)}>다음</button></div>}
 <p className="op-footnote">함장을 다른 함선에 배치하면 이전 배치가 해제됩니다. 작전 중인 지휘관은 복귀 후 다시 사용할 수 있습니다. 영입과 파견 기록은 일반 모드와 샌드박스에 각각 저장됩니다.</p></div></Localised>;
}
