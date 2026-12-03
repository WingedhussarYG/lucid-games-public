'use client';
import {galaxyOf,galaxyKindNames} from '@/lib/galaxy-data';
import {matchesLocalised} from '@/lib/i18n/translate';
import {useLanguage,useTranslator,Localise} from './localisation';

import {useMapView} from './use-map-view';
import {useMemo,useState} from 'react';
import {Crosshair,Minus,Plus,Navigation,Orbit,TriangleAlert,ArrowUpRight,Radar} from 'lucide-react';
import {biomes,goods,sectors,anomalies,anomalyGrades} from '@/lib/cosmos';
import {shipStats,travelPlan,reroutePlan,journeyPoints,journeyElapsed,journeyFuel,positionOnJourney,colonyCount,type State} from '@/lib/engine';
import {gateLocations,localGoods,orderPermission} from '@/lib/frontier';
import {buildTerritories,territoryGeometryKey,territoryNameLines} from '@/lib/territory';
import {MegaSite} from './mega-site';
import {megastructures,megaPosition,megaColour,megaOwnerName} from '@/lib/megastructures';
import {MapShip} from './space-animation';
import {WarpGate} from './planet-surface';
import {marketBlockReason} from '@/lib/contact';
import {Atlas} from './art';
import {factionsFor,resourceCost} from '@/lib/polity';
import {Btn,Choice,num,ownerName,ownerColor,type PlayProps} from './game-ui';
export function Galaxy({s,run,busy,selected,setSelected,fraction,go}:{s:State;selected:number;setSelected:(n:number)=>void;fraction:number;go:(tab:string)=>void}&PlayProps){const {planets,systems,lanes}=galaxyOf(s);
 const {locale}=useLanguage(),t=useTranslator();
 const [selectedMega,setSelectedMega]=useState<number|null>(null),[search,setSearch]=useState(''),[filter,setFilter]=useState('all');
 const {zoom,focus,setFocus,zoomBy,fit,props:mapProps}=useMapView();
 const selectPlanet=(id:number)=>{setSelectedMega(null);setSelected(id);};
 const p=planets[selected],w=s.worlds[selected],st=systems[p.system],currentSystem=planets[s.planet].system,stats=shipStats(s);
 const filtered=planets.filter(x=>(!search||matchesLocalised(`${x.name} ${systems[x.system].name}`,search,locale))&&(filter==='all'||filter==='owned'&&s.worlds[x.id].owner===0||filter==='gate'&&gateLocations(s).includes(x.id)||filter==='hostile'&&s.hostiles.some(h=>h.planet===x.id)||filter==='surveyed'&&s.worlds[x.id].surveyed));
 const plan=useMemo(()=>s.journey?reroutePlan(s,selected,fraction):travelPlan(s,selected),[s,selected,fraction]);
 const trace=s.journey||(plan?{...plan,from:s.planet,to:selected}:null),routePoints=trace?journeyPoints(trace,s).map(p=>`${p.x},${p.y}`).join(' '):undefined;
 const ownership=JSON.stringify(s.worlds.map(w=>w.owner)),geometry=territoryGeometryKey(systems);
 const territory=useMemo(()=>buildTerritories(JSON.parse(ownership) as number[],systems),[ownership,geometry]);
 const {systemOwners,ownersBySystem,regions}=territory;
 const hostile=s.hostiles.find(h=>h.planet===selected),remaining=s.journey?s.journey.days-journeyElapsed(s,fraction):0;
 const sameDestination=selected===s.journey?.to,routeDays=sameDestination?remaining:plan?.days??0,routeFuel=sameDestination?journeyFuel(s,s.journey!):plan&&'fuel' in plan&&typeof plan.fuel==='number'?plan.fuel:resourceCost(s,routeDays);
 const approval=orderPermission(s,{type:s.journey?'reroute':'travel',target:selected}),needsApproval=!!s.sovereignty[s.activeRealm];
 const preview=s.journey&&!sameDestination&&plan?journeyPoints({...plan,from:s.planet,to:selected},s).map(p=>`${p.x},${p.y}`).join(' '):undefined;
 return <Localise><div className="galaxy-layout">
  <aside className="system-sidebar">
   <div className="section-kicker"><Orbit size={15}/> 항성계 탐색</div>
   <input className="search" type="search" aria-label="성계 검색" placeholder="행성·성계 이름 검색" value={search} onChange={e=>setSearch(e.target.value)}/>
   <Choice label="항해도 행성 필터" value={filter} onChange={setFilter} options={[{value:'all',label:'전체 행성'},{value:'owned',label:'내 지배 행성'},{value:'gate',label:'워프게이트'},{value:'hostile',label:'적 출현 행성'},{value:'surveyed',label:'탐사한 행성'}]}/><button className="text-button current-location" onClick={()=>{setSelected(s.journey?.to??s.planet);setFocus(positionOnJourney(s,fraction));}}>현재 함대 위치로</button>
   {search||filter!=='all'?<div className="search-results">{filtered.slice(0,24).map(x=><button key={x.id} onClick={()=>{setSelected(x.id);setFocus(systems[x.system]);}}>{x.name}<small>{gateLocations(s).includes(x.id)?'워프게이트 · ':''}{sectors[systems[x.system].sector]}</small></button>)}{!filtered.length&&<p className="muted">조건에 맞는 행성이 없습니다.</p>}{filtered.length>24&&<p className="micro">이름을 검색해 {filtered.length}개 결과를 좁히세요.</p>}</div>:<>
    <div className="system-heading"><h2>{st.name}</h2><p>{st.spectral} · {sectors[st.sector]}</p></div>
    <div className="planet-options">{planets.filter(x=>x.system===p.system).map(x=><button className={`planet-option ${selected===x.id?'selected':''}`} key={x.id} onClick={()=>selectPlanet(x.id)}><Atlas type="planet" index={s.worlds[x.id].terraformed?0:x.biome} label={x.name}/><span><strong>{x.name}</strong><small style={{color:ownerColor(s,s.worlds[x.id].owner)}}>{s.worlds[x.id].owner===0?'지배 행성':s.worlds[x.id].surveyed?biomes[x.biome].name:'미탐사'}</small></span>{x.id===s.planet&&!s.journey&&<Navigation size={14}/>}</button>)}</div>
    <div className="side-divider"/><div className="section-kicker">내 거점 <b>{colonyCount(s)}</b></div>
    <div className="owned-mini">{planets.filter(x=>s.worlds[x.id].owner===0).slice(0,7).map(x=><button key={x.id} onClick={()=>selectPlanet(x.id)}><span className="mini-star">✧</span>{x.name}<small>Lv.{s.worlds[x.id].development}</small></button>)}</div>
    <button className="text-button" onClick={()=>go('planet')}>전체 지배 행성 <ArrowUpRight size={14}/></button>
    <div className="side-note"><Radar size={20}/><p>성계를 탐사하면 행성 3곳의 개발과 투자를 시작할 수 있습니다.</p></div>
   </>}
  </aside>
  <section className="starmap">
   <div className="map-header"><div><span className="section-kicker">GALACTIC ATLAS</span><h2>은하 항해도</h2><small>{galaxyKindNames[galaxyOf(s).kind]}</small></div><span className="map-count">64 성계 <i/> 192 행성</span></div>
   <svg {...mapProps} className="galaxy-svg" viewBox={`${focus.x-500/zoom} ${focus.y-365/zoom} ${1000/zoom} ${730/zoom}`} aria-label="선택 가능한 은하 전체 지도">
    <defs><pattern id="grid" width="60" height="60" patternUnits="userSpaceOnUse"><path d="M 60 0 L 0 0 0 60" fill="none" stroke="#142d43" strokeWidth=".7"/></pattern><radialGradient id="core"><stop stopColor="#1c5861" stopOpacity=".25"/><stop offset="1" stopColor="#0a1727" stopOpacity="0"/></radialGradient></defs>
    <rect x="-1000" y="-1000" width="3000" height="3000" fill="#060d18"/><rect x="0" y="0" width="1000" height="730" fill="url(#grid)"/><circle cx="500" cy="365" r="380" fill="url(#core)"/>
    {Array.from({length:180},(_,i)=><circle key={`b${i}`} cx={(i*719+53)%1000} cy={(i*311+91)%730} r={i%9===0?1.4:.7} fill="#6686a0" opacity={i%3===0?.45:.22}/>)}
    <g pointerEvents="none" opacity=".55">{systems.map(st=><circle key={st.id} cx={st.x} cy={st.y} r={territory.radius} fill="url(#core)"/>)}</g>
    <g className="territory-layer" aria-label="세력별 점령 영역" pointerEvents="none">{regions.map(region=><g key={region.owner} data-territory-owner={region.owner} aria-label={`${ownerName(s,region.owner)} 점령 영역`}><path d={region.path} fill={ownerColor(s,region.owner)} fillOpacity=".17"/><path d={region.border} fill="none" stroke={ownerColor(s,region.owner)} strokeWidth="1.35" strokeOpacity=".65" strokeLinejoin="round" strokeLinecap="round"/>{region.labels.map((label,i)=>{const lines=territoryNameLines(t(ownerName(s,region.owner))),fontSize=Math.max(14,Math.min(label.size,label.width/Math.max(...lines.map(l=>l.length))));return <text key={i} className="territory-label" x={label.x} y={label.y-(lines.length-1)*fontSize*.6} fill={ownerColor(s,region.owner)} fontSize={fontSize} textAnchor="middle" dominantBaseline="middle" aria-hidden="true">{lines.map((line,n)=><tspan data-localise="no" key={n} x={label.x} dy={n?fontSize*1.2:0}>{line}</tspan>)}</text>;})}</g>)}</g>
    {lanes.map(([a,b])=><line key={`${a}-${b}`} x1={systems[a].x} y1={systems[a].y} x2={systems[b].x} y2={systems[b].y} stroke={systemOwners[a]>=0&&systemOwners[a]===systemOwners[b]?ownerColor(s,systemOwners[a]):'#344d65'} strokeWidth="1" opacity=".42"/>)}
    {!s.journey&&<circle cx={systems[currentSystem].x} cy={systems[currentSystem].y} r={stats.range*7} fill="none" stroke="#87cdbc" strokeWidth=".7" strokeDasharray="3 8" opacity=".3"/>}
    {routePoints&&<polyline points={routePoints} fill="none" stroke={s.journey?'#9cf8db':'#dacb92'} strokeWidth="2" strokeDasharray={s.journey?'7 5':'4 7'} className={s.journey?'flight-path':''}/>}
    {preview&&<polyline points={preview} fill="none" stroke="#dacb92" strokeWidth="2" strokeDasharray="4 7" aria-label="변경할 항로 미리보기"/>}
    {systems.map((x,i)=>{const ownerLabel=ownersBySystem[i].length>1?'혼재: '+ownersBySystem[i].map(o=>ownerName(s,o)).join(' · '):ownerName(s,systemOwners[i]),danger=s.hostiles.some(h=>planets[h.planet].system===i),event=s.phenomena.some(e=>planets[e.planet].system===i),active=x.id===p.system;return <g key={i} role="button" tabIndex={0} aria-label={`${x.name}, ${ownerLabel}${danger?', 적 출현':''}${event?', 이상현상':''}`} onClick={()=>selectPlanet(i*3)} onKeyDown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();selectPlanet(i*3);}}} className="star-node"><title>{`${x.name} · ${ownerLabel}`}</title><circle cx={x.x} cy={x.y} r="14" fill="transparent"/>{active&&<circle cx={x.x} cy={x.y} r="14" fill="none" stroke="#f2d79c" strokeWidth="1.2"/>}<circle cx={x.x} cy={x.y} r={systemOwners[i]===0?5:3.8} fill={ownerColor(s,systemOwners[i])} stroke={active?'#fff2c4':'#102234'} strokeWidth="1.5"/>{danger&&<path d={`M${x.x+8},${x.y-12}l4,7h-8z`} fill="#e38b86"/>}{event&&<circle cx={x.x-9} cy={x.y-8} r="3.2" fill="#c8abf0"/>}{gateLocations(s).some(p=>Math.floor(p/3)===i)&&<circle cx={x.x} cy={x.y} r="9" fill="none" stroke="#c2a5fa" strokeWidth="1.5" strokeDasharray="3 2"/>}{(i%2===0||active||systemOwners[i]===0||zoom>1.5)&&<text x={x.x+9} y={x.y+16} fill={active?'#f0d99d':'#95aabc'} fontSize={active?'14':'12'}>{x.name}</text>}</g>})}
    <g className="mega-map-layer" aria-label="완공된 거대구조물">{s.megastructures.filter(m=>m.stage===3).map(m=>{const at=megaPosition(m,s),name=megastructures.find(d=>d.key===m.kind)!.name,color=megaColour(s,m);return <g key={m.id} role="button" tabIndex={0} className="star-node" aria-label={`${name} · ${megaOwnerName(s,m)}`} onClick={()=>{setSelectedMega(m.id);setSelected(m.system*3);}} onKeyDown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();setSelectedMega(m.id);setSelected(m.system*3);}}}><title>{`${name} · ${megaOwnerName(s,m)} · ${m.builderName||''}`}</title><circle cx={at.x} cy={at.y} r="18" fill="transparent"/><path d={`M${at.x},${at.y-10}l10,10l-10,10l-10,-10z`} fill={color} fillOpacity=".35" stroke={color} strokeWidth="2"/><ellipse cx={at.x} cy={at.y} rx="13" ry="4" fill="none" stroke={color}/>{m.condition==='destroyed'&&<path d={`M${at.x-7},${at.y-7}l14,14m0,-14l-14,14`} stroke="#f28484" strokeWidth="3"/>}<text x={at.x+16} y={at.y-5} fill={color} fontSize="11">{name}</text>{s.multiplayer&&<text data-localise="no" x={at.x+16} y={at.y+9} fill={color} fontSize="9">{m.builderName}</text>}</g>;})}</g>
    <MapShip s={s} fraction={fraction}/>
   </svg>
   <p className="map-gesture-hint">드래그로 이동 · 휠 또는 두 손가락으로 확대</p>
   <div className="map-controls"><button title="확대" aria-label="지도 확대" onClick={()=>{zoomBy(1.3);}}><Plus size={18}/></button><button title="축소" aria-label="지도 축소" onClick={()=>{zoomBy(1/1.3);}}><Minus size={18}/></button><button title="전체 은하" aria-label="전체 은하 보기" onClick={()=>{fit();}}><Crosshair size={18}/></button></div>
   <div className="map-legend"><span style={{color:ownerColor(s,0)}}>◆ {s.name} · 내 세력</span>{factionsFor(s).map((f,i)=>colonyCount(s,i+1)>0&&<span key={f.id} style={{color:f.color}} title={f.name}>◆ {f.name}</span>)}<small className="territory-key">색 면·국경선: 점령 영역 · 나뉜 색: 여러 세력이 점유한 성계 · 빈 영역: 미점령</small></div>
   <div className="voyage-strip"><Navigation size={22}/><div><b>{s.journey?`${s.journey.start?'항로 변경 지점':planets[s.journey.from].name} → ${planets[s.journey.to].name}`:`${planets[s.planet].name} · 궤도 정박`}</b><span>{s.journey?`${Math.max(1,Math.ceil(remaining*10))}초 후 도착 · 연료 ${resourceCost(s,1)}/일 소모${s.paused?' · 시간 정지 중':''}`:'목적지를 선택해 교역 항로를 개척하세요.'}</span></div>{s.journey?<div className="voyage-percent">{Math.min(100,Math.floor((1-remaining/s.journey.days)*100))}%</div>:<button className="text-button" onClick={()=>go('trade')}>교역소 <ArrowUpRight size={16}/></button>}</div>
  </section>
  <aside className="destination">
   {s.megastructures.some(m=>m.stage===3)&&<div className="panel-body"><Choice label="거대구조물 선택" value={selectedMega===null?'none':String(selectedMega)} onChange={v=>{setSelectedMega(v==='none'?null:+v);const m=s.megastructures.find(m=>m.id===+v);if(m){setSelected(m.system*3);setFocus(systems[m.system]);}}} options={[{value:'none',label:'행성 정보 보기'},...s.megastructures.filter(m=>m.stage===3).map(m=>({value:String(m.id),label:megastructures.find(d=>d.key===m.kind)!.name+' · '+megaOwnerName(s,m)}))]}/></div>}
   {selectedMega!==null&&s.megastructures.find(m=>m.id===selectedMega)&&<MegaSite m={s.megastructures.find(m=>m.id===selectedMega)!} s={s} run={run} busy={busy} fraction={fraction}/>}
   <div className="mobile-planet-choice"><input className="search" aria-label="모바일 행성 검색" placeholder="행성·성계 검색" value={search} onChange={e=>setSearch(e.target.value)}/><Choice label="모바일 항해도 필터" value={filter} onChange={setFilter} options={[{value:'all',label:'전체 행성'},{value:'owned',label:'내 지배 행성'},{value:'gate',label:'워프게이트'},{value:'hostile',label:'적 출현 행성'},{value:'surveyed',label:'탐사한 행성'}]}/><Choice label="항해 목적지 선택" value={String(selected)} onChange={v=>selectPlanet(+v)} options={filtered.map(p=>({value:String(p.id),label:p.name}))}/></div>
   <div className="destination-image"><Atlas type="planet" index={w.terraformed?0:p.biome} label={p.name}/><span className="pill">{selected===s.planet&&!s.journey?'현재 위치':'선택한 목적지'}</span></div>
   <div className="destination-body"><span className="section-kicker">{st.name} 항성계</span><h2>{p.name}</h2><p className="planet-owner" style={{color:ownerColor(s,w.owner)}}>{ownerName(s,w.owner)}</p><div className="planet-facts"><span>환경<b>{biomes[w.terraformed?0:p.biome].name}</b></span><span>수출품<b>{goods[localGoods(s,selected)[0]].name}</b></span><span>개발도<b>{w.development} / 8</b></span><span>탐사<b>{w.surveyed?'완료':'미탐사'}</b></span></div>
   {hostile&&<div className="inline-warning"><TriangleAlert size={16}/> 궤도 위협 · 토벌 필요</div>}
   {s.phenomena.filter(e=>planets[e.planet].system===p.system).slice(0,2).map(e=><button className="event-mini" key={e.id} onClick={()=>go('science')} style={{color:anomalyGrades[anomalies[e.kind].grade].color}}>{anomalies[e.kind].name} <ArrowUpRight size={14}/></button>)}
   {s.journey||selected!==s.planet?<><div className="route-summary"><span>{sameDestination?'현재 행선지':s.journey?'현재 위치에서 항로 변경':'예상 항해'}</span><b>{plan||sameDestination?`${Math.ceil(routeDays*10)}초 후 도착`:'항속거리 부족'}</b><small>{sameDestination?`남은 연료 소모 ${routeFuel}`:plan?`${plan.distance} ly · 도약 ${Math.max(1,plan.path.length-(s.journey?0:1))}회 · 필요 연료 ${routeFuel}`:'현재 위치에서 도달할 수 없습니다.'}</small></div><Btn disabled={busy||!!s.combat||sameDestination||!plan||s.fuel<routeFuel||approval?.status==='pending'} onClick={()=>run({type:s.journey?'reroute':'travel',target:selected})}><Navigation size={16}/> {sameDestination?'이 행성으로 항해 중':approval?.status==='pending'?'지배국 승인 대기':needsApproval&&!approval?'항해 명령 허가 요청':s.journey?'행선지 변경':'항로 설정 · 출항'}</Btn>{needsApproval&&!sameDestination&&<p className="notice" role="status">{approval?.status==='pending'?'항해 허가를 요청했습니다. 지배국 승인 후 같은 명령을 실행하세요.':approval?.status==='approved'?'항해가 승인되었습니다. 버튼을 눌러 명령을 실행하세요.':'속국 함대의 항해에는 지배국 승인이 필요합니다.'}</p>}{s.journey&&!sameDestination&&plan&&s.fuel<routeFuel&&<p className="inline-warning">연료가 부족합니다. 더 가까운 행성을 선택하세요.</p>}{s.journey?.warp&&!sameDestination&&<p className="micro">변경 시 현재 위치에서 일반 항해로 전환합니다. 사용한 관문 연료는 반환되지 않습니다.</p>}</>:<Btn disabled={busy||!!s.combat||!!s.journey||!s.worlds.slice(currentSystem*3,currentSystem*3+3).some(w=>!w.surveyed)} onClick={()=>run({type:'survey'})}><Radar size={16}/> {'성계 탐사 · 연료 '+resourceCost(s,5)}</Btn>}
   {!s.journey&&plan&&s.fuel<resourceCost(s,plan.days)&&<Btn kind="secondary" disabled={busy||!!s.combat||!!marketBlockReason(s,s.planet)||s.hostiles.some(h=>h.planet===s.planet)||s.credits<(stats.fuel-s.fuel)*3} onClick={()=>run({type:'refuel'})}>출항 전 연료 보급 · {num((stats.fuel-s.fuel)*3)} Cr</Btn>}
   <Btn kind="secondary" onClick={()=>go('planet')}>행성 표면 · 시설 <ArrowUpRight size={16}/></Btn>{hostile&&selected===s.planet&&<Btn kind="danger" onClick={()=>go('fleet')}>궤도 위협 토벌</Btn>}
   {selected===s.planet&&gateLocations(s).includes(s.planet)&&<details className="warp-disclosure"><summary>워프게이트 · 먼 성계로 도약</summary><WarpGate s={s} run={run} busy={busy}/></details>}<p className="micro">항해 중에도 다른 행성을 선택해 행선지를 변경할 수 있습니다. 10초 = 1일. 도약 항속거리 안의 성계를 경유합니다. 은하 지형은 게임용 가상 배치입니다.</p></div>
  </aside>
 </div></Localise>;
}
