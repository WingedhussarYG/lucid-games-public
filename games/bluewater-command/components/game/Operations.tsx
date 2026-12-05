'use client';
import {useLanguage} from '@/components/i18n/LanguageProvider';
import Localised from '@/components/i18n/Localised';

import {PHYSICS_VERSION} from '@/lib/ship-collision';
import {useEffect,useMemo,useState} from 'react';
import {Clock,Shield,Target,Trophy} from 'lucide-react';
import {OFFICERS} from '@/lib/naval';
import {RAID_BOSSES} from '@/lib/operations';
import RaidFlag from './RaidFlag';
import type {Boot} from '@/lib/state';
import type {BattleConfig} from '@/lib/engine';
import {ShipPreview} from './ShipDetails';
import {Choice,shipLabel} from './OperationControls';
import DispatchBoard from './DispatchBoard';
import {DispatchShipArt} from './DispatchArtwork';
export {Choice,timeLeft} from './OperationControls';
export default function Operations({mode,boot,busy,signedIn,act,onBattle}:{mode:'dispatch'|'raid';boot:Boot;busy:boolean;signedIn:boolean;act:(a:Record<string,unknown>,message?:string)=>Promise<any>;onBattle:(battle:BattleConfig)=>void}){
 const {locale}=useLanguage();
 const money=(n:number)=>n.toLocaleString(locale);
 const dateKst=(ms:number)=>new Date(ms).toLocaleString(locale,{timeZone:'Asia/Seoul',month:'numeric',day:'numeric',weekday:'short',hour:'2-digit',minute:'2-digit',hour12:false});


 const op=boot.operations,l=op.ledger;
 const [selectedBossId,setSelectedBossId]=useState(op.boss.id);
 const boss=boot.sandbox?(RAID_BOSSES.find(b=>b.id===selectedBossId)||op.boss):op.boss;
 const [clock,setClock]=useState(()=>({received:Date.now(),server:op.serverNow})),[now,setNow]=useState(op.serverNow),[raidShips,setRaidShips]=useState<string[]>([]);
 useEffect(()=>{setClock({received:Date.now(),server:op.serverNow});setNow(op.serverNow);},[op.serverNow]);
 useEffect(()=>{const t=setInterval(()=>setNow(clock.server+Date.now()-clock.received),1000);return()=>clearInterval(t);},[clock]);
 const locked=new Set(op.reservedShipIds);
 const crewLocked=new Set(op.reservedOfficerIds);
 const owned=boot.catalog.filter(s=>op.fleets[s.era].owned.includes(s.id)),free=owned.filter(s=>!locked.has(s.id)&&![op.fleets[s.era].admiral,op.fleets[s.era].captains[s.id]].some(id=>id&&crewLocked.has(id)));
 const ready=!busy&&signedIn&&!boot.active&&!op.pvpRoomId;
 const recommended=useMemo(()=>[...free].sort((a,b)=>b.tier-a.tier||Object.values(op.fleets[b.era].upgrades[b.id]||{}).reduce((a,b)=>a+b,0)-Object.values(op.fleets[a.era].upgrades[a.id]||{}).reduce((a,b)=>a+b,0)).slice(0,5).map(s=>s.id),[boot.revision,boot.sandbox]);
 useEffect(()=>{setRaidShips(recommended);},[recommended]);
 const reset=mode==='dispatch'?op.nextDailyReset:op.nextWeeklyReset;
 return <Localised><div className="operations-view"><div className="page-heading"><div><span className="eyebrow">{mode==='dispatch'?'FLEET DISPATCH':'WEEKLY ADVERSARY'}</span><h1>{mode==='dispatch'?'해역 파견':'강적 토벌'}</h1><p>{mode==='dispatch'?'세계 지도에서 열린 해역을 선택하고 함선과 지휘관을 편성하십시오.':'플레이어 기함과 아군 AI 4척으로 맞섭니다. 강적은 파괴되지 않으며 함대가 입힌 총 피해량으로 보상을 받습니다.'}</p></div><div className="op-reset"><Clock size={18}/><span>{mode==='dispatch'?'매일 00:00':'매주 월요일 00:00'} 갱신 · 한국 시간<b>{dateKst(reset)}</b></span></div></div>
 {!signedIn&&<div className="op-notice">플레이어 정보가 연결되면 파견과 토벌 기록이 저장됩니다.</div>}
 {!!op.pvpRoomId&&<div className="op-notice">PvP 참가 중입니다. 대전 종료 후 다시 출전할 수 있습니다.</div>}
 {mode==='dispatch'?<DispatchBoard boot={boot} now={now} ready={ready} act={act}/>:<>
 <div className={`raid-feature ${boss.archetype==='ghost'?'ghost':''}`}><div className="raid-art">{boss.image?<img src={boss.image} alt={boss.name}/>:<ShipPreview ship={boot.catalog.find(s=>s.id===(boss.id==='advanced-carrier'?'modern-CV-20':boss.id==='kriegsmarine'?'historical-BB-17':'historical-BB-20'))||boot.catalog[0]}/>}</div><div><span className="eyebrow">{boot.sandbox?'샌드박스 · 자유 토벌':'이번 주의 강적'}</span><h2>{boss.flag&&<><RaidFlag boss={boss}/> </>}{boss.name}</h2><p>{boss.description}</p><div className="op-summary"><span><Target size={20}/><b>{boot.sandbox?'무제한':`${l.raidAttempts} / 3`}</b> {boot.sandbox?'자유 도전':'주간 도전'}</span><span><Trophy size={20}/><b>{money(l.raidDamage)}</b> 주간 누적 피해</span></div><div className="op-notice">권장 전력: 20티어 5척 · 선체·화력·기관·방공 모두 5단계 개량. 낮은 전력은 집중 공격을 오래 버티기 어렵습니다.</div><p>무작위 전장 · 함대 총 피해 1만당 $6,500 / 180 XP · 생존할수록 적의 제압 공격이 강해집니다.</p></div></div>
 <section className="op-section"><h2>{boot.sandbox?'상대할 강적 선택':'강적 도감'}</h2>{boot.sandbox&&<p className="op-footnote">강적을 선택하면 위 토벌 대상이 변경됩니다. 모든 강적은 무작위 해역에서 출현합니다.</p>}<div className="raid-boss-list">{RAID_BOSSES.map(b=><article className={b.id===boss.id?'current':''} key={b.id}>{b.image?<img src={b.image} alt="" loading="lazy"/>:<Shield size={22}/>}<b>{b.flag&&<><RaidFlag boss={b}/> </>}{b.name}</b><small>{boot.sandbox?(b.id===boss.id?'선택한 강적':'자유 도전 가능'):(b.id===boss.id?'이번 주 출현':'주간 순환 대상')}</small>{boot.sandbox&&<button aria-pressed={b.id===boss.id} onClick={()=>setSelectedBossId(b.id)}>{b.id===boss.id?'선택됨':'이 강적 선택'}</button>}</article>)}</div></section>
 <section className="op-section"><div className="section-line"><h2>토벌 함대 편성</h2><button className="text-button" onClick={()=>setRaidShips(recommended)}>상위 전력 자동 편성</button></div><div className="raid-fleet">{Array.from({length:5},(_,i)=>{const sh=boot.catalog.find(s=>s.id===raidShips[i]),u=sh?op.fleets[sh.era].upgrades[sh.id]:undefined;return <article className="op-card" key={i}><span className="eyebrow">{i===0?'직접 조종 · 기함':`아군 AI · ${i+1}번함`}</span><Choice label={`${i+1}번 토벌 함선`} value={raidShips[i]||''} onChange={id=>setRaidShips(v=>Array.from({length:5},(_,j)=>j===i?id:v[j]||''))} options={free.map(s=>({value:s.id,label:shipLabel(s),disabled:raidShips.some((id,j)=>id===s.id&&i!==j)}))}/>{sh&&<><DispatchShipArt ship={sh}/><b>개량 {u?Object.values(u).reduce((a,b)=>a+b,0):0} / 20</b><p className="raid-commander">함장 {OFFICERS.find(o=>o.id===op.fleets[sh.era].captains[sh.id])?.name||'미배치'}<br/>제독 {OFFICERS.find(o=>o.id===op.fleets[sh.era].admiral)?.name||'미배치'}</p></>}</article>;})}</div><button className="gold-button op-launch" disabled={!ready||(!boot.sandbox&&l.raidAttempts>=3)||raidShips.filter(Boolean).length!==5||new Set(raidShips).size!==5} onClick={async()=>{const d=await act({action:'startRaid',physicsVersion:PHYSICS_VERSION,bossId:boss.id,week:l.raidWeek,shipIds:raidShips});if(d?.boot.active)onBattle(d.boot.active);}}>{boot.sandbox?'토벌 출항 · 횟수 제한 없음':`토벌 출항 · 남은 도전 ${Math.max(0,3-l.raidAttempts)}회`}</button><p className="op-footnote">{boot.sandbox?'샌드박스에서는 도감의 모든 강적을 제한 없이 상대할 수 있습니다. 일반 모드의 횟수와 보상에는 영향을 주지 않습니다.':'출항할 때 도전 횟수가 차감됩니다.'} 포기하면 보상이 없으며, 재접속 시 진행 중인 토벌에 다시 입장할 수 있습니다. 토벌로 보유 함선을 잃지는 않습니다.</p></section>

 </>}

 </div></Localised>;
}
