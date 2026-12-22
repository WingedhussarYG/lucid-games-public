'use client';
import {useEffect,useMemo,useRef,useState,type ReactNode} from 'react';
import {Anchor,ArrowRight,Crosshair,Flag,Handshake,Plus,RotateCcw,Ship as ShipIcon,Swords,TriangleAlert,Wrench} from 'lucide-react';
import Localised from '@/components/i18n/Localised';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {CLASSES,DIFFICULTIES} from '@/lib/naval';
import type {BattleConfig} from '@/lib/engine';
import type {Boot} from '@/lib/state';
import {campaignShip,shipCost} from '@/lib/campaign-ships';
import {SCENARIOS,scenarioDef,zoneDef,type NationDef,type ScenarioDef} from '@/lib/campaign-data';
import {FLEET_LIMIT,LAND_CONTROL,LAND_HOLD,RALLY_COST,assigned,campaignIncome,canLand,commandable,controlFor,foeLine,foeReserve,friendlyPort,homeWaters,landCost,missionClasses,myLine,myReserve,mySide,nationDef,neighbours,other,planAt,planName,readyDate,recruitable,repairPrice,sideOf,turnDate,winChance,zoneOpen,type Campaign,type CampaignView,type Clash,type MissionType,type WarPlan} from '@/lib/campaign';
import {ClassBadge} from './ShipDetails';
import NationFlag from './NationFlag';
import '@/app/campaign.css';

type Act=(a:Record<string,unknown>,message?:string)=>Promise<any>;
const MISSION:Record<MissionType,{name:string;text:string}>={
 decisive:{name:'함대 결전',text:'거점을 확보하거나 적 함대를 무너뜨리면 이깁니다.'},
 landing:{name:'상륙 지원',text:'수송선이 가운데 거점에 30초 머물면 상륙합니다. 수송선 3척이 모두 가라앉으면 실패합니다.'},
 convoy:{name:'수송선단 호위',text:'3분 30초 동안 수송선 3척 가운데 2척 이상을 지키면 호위하는 쪽이 이깁니다.'},
};
const LAND_FLAGS:Record<string,[string,string]>={BE:['🇧🇪','벨기에'],GR:['🇬🇷','그리스'],PH:['🇵🇭','필리핀'],PT:['🇵🇹','포르투갈'],DK:['🇩🇰','덴마크'],NO:['🇳🇴','노르웨이'],PL:['🇵🇱','폴란드'],NL:['🇳🇱','네덜란드'],KR:['🇰🇷','한국'],CW:['🇦🇺','호주'],TR:['🇹🇷','튀르키예'],ROC:['🇨🇳','중국']};
const EUROPE:[number,number,number,number]=[250,35,370,335],PACIFIC:[number,number,number,number]=[655,70,475,275];
function NationMark({id}:{id:string}){const own=LAND_FLAGS[id];return own&&id!=='ROC'?<Localised><span className="nation-flag-emoji" role="img" aria-label={`${own[1]} 국기`} title={`${own[1]} 국기`}>{own[0]}</span></Localised>:<NationFlag nation={id==='FF'?'FR':id}/>;}
const nationName=(s:ScenarioDef,id:string)=>s.nations.find(n=>n.id===id)?.name??LAND_FLAGS[id]?.[1]??id;
const signed=(n:number)=>n>0?`+${n}`:n<0?`−${-n}`:'0';
const tone=(n:number)=>n>=LAND_CONTROL?'ours':n>=15?'lean-ours':n<=-LAND_CONTROL?'theirs':n<=-15?'lean-theirs':'contested';

export default function CampaignView({boot,busy,signedIn,act,onBattle}:{boot:Boot;busy:boolean;signedIn:boolean;act:Act;onBattle:(c:BattleConfig)=>void}){
 if(!signedIn)return <Localised><div className="empty-state"><Swords size={44}/><h2>저장 정보가 있어야 전역을 시작할 수 있습니다</h2><p>전역은 여러 턴에 걸쳐 저장됩니다.</p></div></Localised>;
 return boot.campaign?<War key={boot.campaign.id} view={boot.campaign} boot={boot} busy={busy} act={act} onBattle={onBattle}/>:<Setup boot={boot} busy={busy} act={act}/>;
}

function Setup({boot,busy,act}:{boot:Boot;busy:boolean;act:Act}){
 const [scenario,setScenario]=useState('pacific'),[nation,setNation]=useState('US'),[difficulty,setDifficulty]=useState(3);
 const s=scenarioDef(scenario),playable=s.nations.filter(n=>n.playable),picked=playable.find(n=>n.id===nation)??playable[0];
 return <Localised><div className="campaign-view">
  <div className="page-heading"><div><span className="eyebrow">WORLD WAR CAMPAIGN</span><h1>세계대전</h1><p>나라를 골라 함대를 움직이고, 해전에서 이겨 바다의 주도권을 가져오십시오. 제해권을 지킨 해역에는 상륙해 나라를 되찾을 수 있습니다.</p></div></div>
  <h2 className="camp-title">시나리오</h2>
  <div className="camp-scenarios">{SCENARIOS.map(x=><button key={x.id} className={`camp-scenario ${x.id===scenario?'chosen':''}`} aria-pressed={x.id===scenario} onClick={()=>{setScenario(x.id);setNation(x.nations.find(n=>n.playable)!.id);}}><small>{x.period}</small><b>{x.name}</b><p>{x.summary}</p><span>{`${x.turns}턴 · 해역 ${x.zones.length}곳`}</span></button>)}</div>
  <h2 className="camp-title">참전 국가</h2>
  <div className="camp-nations">{playable.map(n=><button key={n.id} className={`camp-nation ${n.id===picked.id?'chosen':''}`} aria-pressed={n.id===picked.id} onClick={()=>setNation(n.id)}><NationMark id={n.id}/><b>{n.name}</b>{n.fictional?<em>가상 시나리오</em>:n.free?<em>조국 탈환</em>:null}</button>)}</div>
  <section className="camp-brief"><div><h3><NationMark id={picked.id}/> <span>{picked.name}</span></h3><p>{picked.brief}</p><p className="camp-goal"><b>승리 조건</b><span>{picked.goalText}</span></p>{(picked.starts??1)>1&&<p className="camp-note">{`${dateText(s,picked.starts!)}에 참전합니다. 그때까지의 전황은 역사에 맞춰 반영됩니다.`}</p>}</div>
   <ul>{picked.fleets.map(f=><li key={f.name}><b>{f.name}</b><span>{zoneDef(f.zone).name}</span><small>{f.ships.split(' ').length}척</small></li>)}</ul></section>
  <div className="camp-start"><fieldset><legend>AI 난이도</legend>{DIFFICULTIES.map((d,i)=><button key={d} aria-pressed={difficulty===i+1} className={difficulty===i+1?'chosen':''} onClick={()=>setDifficulty(i+1)}>{d}</button>)}</fieldset><button className="gold-button" disabled={busy} onClick={()=>act({action:'campaignStart',scenario,nation:picked.id,difficulty})}>전역 시작<ArrowRight size={18}/></button></div>
  <Records boot={boot}/>
 </div></Localised>;
}
const dateText=(s:ScenarioDef,turn:number)=>{const d=turnDate(s,turn);return `${d.year}년 ${d.month}월`;};
const OUTCOME={victory:'승리',defeat:'패배',draw:'무승부',abandoned:'중단'} as const;
function Records({boot}:{boot:Boot}){
 if(!boot.campaignRecords.length)return null;
 return <Localised><section className="camp-records"><h2 className="camp-title">지난 전역</h2>{boot.campaignRecords.slice(0,8).map(r=>{const s=scenarioDef(r.scenario);return <div key={r.id}><b className={`camp-outcome ${r.outcome}`}>{OUTCOME[r.outcome]}</b><span><NationMark id={r.nation}/> <span>{nationName(s,r.nation)}</span></span><span>{s.name}</span><small>{`${r.turns}턴 · 해전 ${r.battles}회 중 ${r.wins}승`}</small></div>;})}</section></Localised>;
}

function War({view,boot,busy,act,onBattle}:{view:CampaignView;boot:Boot;busy:boolean;act:Act;onBattle:(c:BattleConfig)=>void}){
 // The view hides enemy positions; every helper below reads only what the player may know.
 const c=view as unknown as Campaign,s=scenarioDef(c.scenario),me=nationDef(c,c.nation)!,side=mySide(c),foe=other(side);
 const mine=c.fleets.filter(f=>f.nation===c.nation);
 const [zone,setZone]=useState(mine[0]?.zone??me.home),[theatre,setTheatre]=useState(zoneDef(zone).theatre),[picked,setPicked]=useState<string|null>(null),[reset,setReset]=useState(false),[ship,setShip]=useState<string|null>(null),[recruit,setRecruit]=useState<string|null>(null);
 const send=(action:string,extra:Record<string,unknown>={},message?:string)=>act({action,campaignId:c.id,turn:c.turn,...extra},message);
 const top=useRef<HTMLDivElement>(null),phase=`${c.turn}-${c.phase}`,seen=useRef(phase);
 useEffect(()=>{if(seen.current!==phase){seen.current=phase;setPicked(null);const next=c.phase==='clash'?c.clashes.find(commandable)?.zone:undefined;if(next){setZone(next);setTheatre(zoneDef(next).theatre);}top.current?.scrollIntoView({block:'start'});}},[phase]);
 const choose=(id:string)=>{
  const f=mine.find(f=>f.id===picked);
  if(f&&c.phase==='orders'&&(id===f.zone||neighbours(c,f.zone).includes(id))){void send('campaignOrder',{fleetId:f.id,target:id===f.zone?null:id});setPicked(null);}
  setZone(id);setTheatre(zoneDef(id).theatre);
 };
 const engage=async(id:string)=>{const d=await send('campaignEngage',{clashId:id});if(d?.boot.active)onBattle(d.boot.active);};
 const points=c.nations[c.nation].points,wide=s.id==='ww2';
 const orders=mine.filter(f=>f.order).length;
 return <Localised><div className="campaign-view" ref={top}>
  <header className="camp-head"><div className="camp-id"><NationMark id={c.nation}/><div><h1>{s.name}</h1><span>{me.name} · {dateText(s,c.turn)} · {`${c.turn} / ${s.turns}턴`}</span></div></div>
   <div className="camp-points"><span>지원점</span><b>{points}</b><small>{`턴마다 +${campaignIncome(c,c.nation)}`}</small></div>
   <button className="outline-button" onClick={()=>setReset(true)}><RotateCcw size={16}/>전역 초기화</button></header>
  {c.phase==='over'?<Ending c={c} s={s} me={me} busy={busy} act={act}/>:<>
  <Goals c={c} s={s} me={me}/>
  {c.phase==='clash'&&<Clashes c={c} busy={busy} onEngage={engage} onResolve={()=>send('campaignResolve')} onFlag={id=>send('campaignFlagship',{shipId:id})}/>}
  {c.phase==='battle'&&<section className="camp-waiting"><Anchor size={22}/><div>{boot.active&&!boot.pending.some(p=>p.id===boot.active!.id)?<><b>해전이 진행 중입니다</b><p>전투가 끝나면 전황에 반영됩니다. 위의 작전 재입장으로 이어서 지휘할 수 있습니다.</p></>:<><b>해전 결과를 정리하는 중입니다</b><p>잠시 뒤 전황이 저절로 바뀝니다.</p></>}</div></section>}
  {c.phase==='orders'&&<Situation c={c} s={s} onZone={id=>{setZone(id);setTheatre(zoneDef(id).theatre);}}/>}
  </>}
  {wide&&<div className="camp-theatres" role="group" aria-label="해역 지도 선택">{([['atlantic','대서양 · 지중해'],['pacific','태평양 · 인도양']] as const).map(([id,name])=><button key={id} aria-pressed={theatre===id} className={theatre===id?'chosen':''} onClick={()=>setTheatre(id)}>{name}</button>)}</div>}
  <div className="camp-board"><WarMap c={c} view={view} s={s} box={wide?(theatre==='pacific'?PACIFIC:EUROPE):s.view} zone={zone} picked={picked} onZone={choose}/>
   <ZonePanel c={c} view={view} s={s} zone={zone} busy={busy} onZone={choose} send={send}/></div>
  {c.phase!=='over'&&<section className="camp-fleets"><div className="camp-fleets-head"><h2 className="camp-title">내 함대</h2><p>{c.phase!=='orders'?'해전이 끝나면 다시 명령을 내릴 수 있습니다.':picked?'지도에서 이어진 해역을 누르면 이동 명령을 내립니다.':'추천 배치가 채워져 있습니다. 그대로 진행하거나 함대마다 바꿀 수 있습니다.'}</p>{c.phase==='orders'&&<button className="text-button" disabled={busy} onClick={()=>send('campaignSuggest')}>추천 배치로 되돌리기</button>}</div>
   <div className="camp-fleet-grid">{mine.map(f=>{const all=assigned(c,f),health=f.ships.length?f.ships.reduce((n,id)=>n+c.ships[id].hp,0)/f.ships.length:0;return <article key={f.id} className={`camp-fleet ${picked===f.id?'picked':''}`}>
    <div className="camp-fleet-top"><div><h3>{f.name}</h3><button onClick={()=>choose(f.zone)}>{zoneDef(f.zone).name}</button></div><span>{`출항 ${f.ships.length}척 · 상태 ${Math.round(health*100)}%`}</span></div>
    <div className="camp-ships">{all.sort((a,b)=>f.ships.indexOf(a)-f.ships.indexOf(b)).map(id=><ShipChip key={id} id={id} c={c} flag={id===f.ships[0]&&f===mine.find(k=>k.ships.length)} onClick={()=>setShip(id)}/>)}{all.length<FLEET_LIMIT&&c.phase==='orders'&&<button className="camp-ship add" onClick={()=>setRecruit(f.id)}><Plus size={16}/><span>증원</span></button>}</div>
    {c.phase==='orders'&&<div className="camp-orders"><label><span>명령</span><select value={f.order??''} disabled={busy||!f.ships.length} onChange={e=>send('campaignOrder',{fleetId:f.id,target:e.target.value||null})}><option value="">현 위치 대기</option>{friendlyPort(c,f)&&<option value="repair">정비</option>}{neighbours(c,f.zone).map(z=><option key={z} value={z}>{`이동 · ${zoneDef(z).name}`}</option>)}</select></label><button className="outline-button" disabled={!f.ships.length} aria-pressed={picked===f.id} onClick={()=>{setPicked(picked===f.id?null:f.id);setZone(f.zone);setTheatre(zoneDef(f.zone).theatre);}}>지도에서 지정</button></div>}
   </article>;})}</div>
   {c.phase==='orders'&&<div className="camp-end"><span>{orders?`명령을 받은 함대 ${orders}개`:'모든 함대가 자리를 지킵니다'}</span><button className="gold-button" disabled={busy} onClick={()=>send('campaignEndOrders')}>턴 진행<ArrowRight size={18}/></button></div>}
  </section>}
  <Standings c={c} view={view} s={s}/>
  <Journal c={c}/>
  <ResetDialog open={reset} onClose={()=>setReset(false)} c={c} me={me} s={s} busy={busy} act={act}/>
  <ShipDialog id={ship} onClose={()=>setShip(null)} c={c} busy={busy} send={send}/>
  <RecruitDialog fleetId={recruit} onClose={()=>setRecruit(null)} c={c} s={s} busy={busy} send={send}/>
 </div></Localised>;
}

function ShipChip({id,c,flag,onClick}:{id:string;c:Campaign;flag?:boolean;onClick?:()=>void}){
 const s=campaignShip(id),state=c.ships[id],hp=state?.hp??0,dock=(state?.repair??0)>0;
 const text=<><ClassBadge classId={s.classId}/><span>{s.name}</span><small>{dock?`${state.repair}턴 뒤 합류`:flag?'기함':`T${s.tier}`}</small><i><i style={{width:`${dock?0:Math.round(hp*100)}%`}}/></i></>;
 const label=`${s.name} · ${CLASSES[s.classId].name} · ${dock?`${state.repair}턴 뒤 합류`:`상태 ${Math.round(hp*100)}%`}`;
 return <Localised>{onClick?<button className={`camp-ship ${dock?'dock':''} ${flag?'flag':''}`} onClick={onClick} aria-label={label} title={label}>{text}</button>:<span className={`camp-ship ${dock?'dock':''} ${flag?'flag':''}`} title={label}>{text}</span>}</Localised>;
}

function Goals({c,s,me}:{c:Campaign;s:ScenarioDef;me:NationDef}){
 const side=me.side,items:{text:ReactNode;done:boolean}[]=[];
 for(const id of me.goal.lands||[]){const l=s.lands.find(l=>l.id===id)!;items.push({text:`${l.name} 확보`,done:sideOf(c,c.lands[id].controller)===side});}
 for(const [z,n] of me.goal.control||[])items.push({text:`${zoneDef(z).name} 제해권 ${signed(controlFor(c,z,side))} / ${n>0?`+${n}`:n}`,done:controlFor(c,z,side)>=n});
 if(me.goal.hold){const have=me.goal.hold.zones.filter(z=>controlFor(c,z,side)>0).length;items.push({text:`우세 해역 ${have} / ${me.goal.hold.count}곳`,done:have>=me.goal.hold.count});}
 return <Localised><section className="camp-goals" aria-label="승리 조건"><b>승리 조건</b><ul>{items.map((x,i)=><li key={i} className={x.done?'done':''}>{x.text}</li>)}</ul><small>{me.goal.hold?`마지막 턴까지 지켜야 합니다 · ${s.turns-c.turn}턴 남음`:`${s.turns-c.turn}턴 남음`}</small></section></Localised>;
}

/** What the other navies did last turn, and what both sides are preparing now. */
function Situation({c,s,onZone}:{c:Campaign;s:ScenarioDef;onZone:(id:string)=>void}){
 const side=mySide(c),mineTheatres=new Set(c.fleets.filter(f=>f.nation===c.nation).map(f=>zoneDef(f.zone).theatre)),plans=[...c.plans].sort((a,b)=>Number(mineTheatres.has(zoneDef(b.zone).theatre))-Number(mineTheatres.has(zoneDef(a.zone).theatre))||Number(a.side===side)-Number(b.side===side)),r=c.report;
 const urgent=(enemy:WarPlan)=>(s.lands.some(l=>l.zone===enemy.zone&&sideOf(c,c.lands[l.id].controller)===side)||c.fleets.some(f=>f.nation===c.nation&&f.zone===enemy.zone));
 const enemyPlan=(enemy:WarPlan)=><button key={enemy.zone} className={`camp-plan enemy ${urgent(enemy)?'urgent':''}`} onClick={()=>onZone(enemy.zone)}><TriangleAlert size={20}/><span><small>{`첩보 · 적 ${planName(enemy)}`}</small><b>{zoneDef(enemy.zone).name}</b><span><NationMark id={enemy.by}/> {nationName(s,enemy.by)} 주도</span></span></button>;
 const allyPlan=(ally:WarPlan)=><button key={ally.zone} className="camp-plan ally" onClick={()=>onZone(ally.zone)}><Handshake size={20}/><span><small>{`동맹 ${planName(ally)}`}</small><b>{zoneDef(ally.zone).name}</b><span><NationMark id={ally.by}/> {ally.by===c.nation?'우리나라 제안':ally.reason==='request'?`${nationName(s,ally.by)} 제안`:'함께 출격하면 지원점 +3'}</span></span></button>;
 return <Localised><section className={`camp-situation ${r?'':'opening'}`}>
  <div className="camp-plans">
   {plans.map(p=>p.side===side?allyPlan(p):enemyPlan(p))}
  </div>
  {r&&<div className="camp-report"><h2>지난 턴 전황</h2>{r.battles.length+r.lands.length+r.raids.length===0?<p>큰 충돌 없이 지나갔습니다.</p>:<ul>
   {r.battles.map((b,i)=><li key={`b${i}`} className={b.winner===side?'good':b.winner?'bad':''}><button onClick={()=>onZone(b.zone)}>{zoneDef(b.zone).name}</button><span className="camp-versus">{(side==='A'?b.aNations:b.bNations).map(n=><NationMark key={n} id={n}/>)}<Swords size={14}/>{(side==='A'?b.bNations:b.aNations).map(n=><NationMark key={n} id={n}/>)}</span><b>{b.winner===side?'아군 승리':b.winner?'적군 승리':'무승부'}</b><small>{`침몰 ${b.lost}척`}</small>{b.mine&&<em>우리 함대</em>}</li>)}
   {r.lands.map(l=>{const land=s.lands.find(x=>x.id===l.id)!,ours=sideOf(c,l.to)===side;return <li key={l.id} className={ours?'good':'bad'}><button onClick={()=>onZone(land.zone)}>{land.name}</button><span className="camp-versus"><NationMark id={l.from}/><ArrowRight size={14}/><NationMark id={l.to}/></span><b>{l.to===land.owner?'해방':'점령'}</b></li>;})}
   {r.raids.filter(x=>x.nation===c.nation||c.lands&&s.lands.some(l=>l.zone===x.zone&&(c.lands[l.id].aid??c.lands[l.id].controller)===c.nation)).map((x,i)=><li key={`r${i}`} className={sideOf(c,x.nation)===side?'good':'bad'}><button onClick={()=>onZone(x.zone)}>{zoneDef(x.zone).name}</button><span className="camp-versus"><NationMark id={x.nation}/></span><b>연안 포격</b><small>{`지원점 −${x.loss}`}</small></li>)}
  </ul>}</div>}
 </section></Localised>;
}

function WarMap({c,view,s,box,zone,picked,onZone}:{c:Campaign;view:CampaignView;s:ScenarioDef;box:[number,number,number,number];zone:string;picked:string|null;onZone:(id:string)=>void}){
 const [bx,by,bw,bh]=box,side=mySide(c),scroll=useRef<HTMLDivElement>(null),u=bw/475;
 const zones=s.zones.map(zoneDef).filter(z=>z.x>=bx&&z.x<=bx+bw&&z.y>=by&&z.y<=by+bh),shown=new Set(zones.map(z=>z.id));
 const reach=useMemo(()=>{const f=c.fleets.find(f=>f.id===picked);return new Set(f?[f.zone,...neighbours(c,f.zone)]:[]);},[c,picked]);
 useEffect(()=>{const el=scroll.current,z=zoneDef(zone);if(el&&el.scrollWidth>el.clientWidth&&shown.has(zone))el.scrollLeft=(z.x-bx)/bw*el.scrollWidth-el.clientWidth/2;},[zone,bx]);
 const arrow=(from:string,to:string,key:string,cls:string,bend=.12)=>{const a=zoneDef(from),b=zoneDef(to);if(!shown.has(from)||!shown.has(to))return null;const dx=b.x-a.x,dy=b.y-a.y,d=Math.hypot(dx,dy)||1,gap=13*u,x1=a.x+dx/d*gap,y1=a.y+dy/d*gap,x2=b.x-dx/d*gap*1.25,y2=b.y-dy/d*gap*1.25;return <path key={key} className={cls} markerEnd={`url(#tip-${cls.split(' ')[0]})`} d={`M${x1} ${y1} Q${(x1+x2)/2-dy*bend} ${(y1+y2)/2+dx*bend} ${x2} ${y2}`}/>;};
 return <Localised><div className="camp-map-scroll" ref={scroll}><div className="camp-map" style={{aspectRatio:`${bw} / ${bh}`}}>
  <svg viewBox={box.join(' ')} aria-hidden="true" preserveAspectRatio="none"><defs>{['move-ours','move-theirs','move-order'].map(id=><marker key={id} id={`tip-${id}`} viewBox="0 0 8 8" refX="6" refY="4" markerWidth="4.5" markerHeight="4.5" orient="auto"><path d="M0 0L8 4L0 8Z" className={id}/></marker>)}</defs>
   <rect x={bx} y={by} width={bw} height={bh} className="camp-sea"/><image href="/art/campaign-world.svg" x="0" y="25" width="1000" height="440"/><image href="/art/campaign-world.svg" x="1000" y="25" width="1000" height="440"/>
   <g strokeWidth={1.1*u}>{zones.flatMap(z=>z.links.filter(l=>shown.has(l)&&(l>z.id||!zoneDef(l).links.includes(z.id))).map(l=>{const b=zoneDef(l);return <line key={z.id+l} x1={z.x} y1={z.y} x2={b.x} y2={b.y} className="camp-lane"/>;}))}</g>
   <g strokeWidth={2.1*u} fill="none">{c.phase==='orders'&&c.report?.moves.map((m,i)=>arrow(m.from,m.to,`m${i}`,sideOf(c,m.nation)===side?'move-ours':'move-theirs'))}{c.phase==='orders'&&c.fleets.filter(f=>f.nation===c.nation&&f.order&&f.order!=='repair').map(f=>arrow(f.zone,f.order!,`o${f.id}`,'move-order',-.14))}</g></svg>
  {zones.map(z=>{const open=zoneOpen(c,z.id),control=controlFor(c,z.id,side),mine=c.fleets.filter(f=>f.zone===z.id&&f.nation===c.nation&&f.ships.length).length,ally=c.fleets.filter(f=>f.zone===z.id&&f.nation!==c.nation&&f.ships.length).length,enemy=view.sightings.find(x=>x.zone===z.id)?.count??0,op=s.ops.some(o=>o.zone===z.id&&o.from<=c.turn&&c.turn<=o.to);
   return <button key={z.id} disabled={!open} className={`camp-zone ${tone(control)} ${zone===z.id?'selected':''} ${picked?(reach.has(z.id)?'reach':'far'):''} ${c.plans.some(p=>p.side!==side&&p.zone===z.id)&&c.phase==='orders'?'threat':''}`} style={{left:`${(z.x-bx)/bw*100}%`,top:`${(z.y-by)/bh*100}%`,zIndex:Math.round(500-z.y)}} aria-pressed={zone===z.id} aria-label={`${z.name} · ${open?`제해권 ${signed(control)}`:'아직 평온한 바다'}${mine?` · 내 함대 ${mine}`:''}${enemy?` · 적 함선 약 ${enemy}척`:''}`} onClick={()=>onZone(z.id)}>
    <span className="camp-dot" translate="no">{open?signed(control):'·'}{op&&<i className="camp-op">★</i>}</span><span className="camp-label">{z.name.split(' · ')[0]}</span><span className="camp-forces" translate="no">{mine>0&&<i className="mine">{mine}</i>}{ally>0&&<i className="ally">{ally}</i>}{enemy>0&&<i className="foe">{enemy}</i>}</span></button>;})}
 </div></div><div className="camp-legend"><span className="mine">내 함대</span><span className="ally">동맹 함대</span><span className="foe">적 함선 수(추정)</span><span className="star">★ 역사 작전</span><span className="arrow">지난 턴 이동</span></div></Localised>;
}

function ZonePanel({c,view,s,zone,busy,onZone,send}:{c:Campaign;view:CampaignView;s:ScenarioDef;zone:string;busy:boolean;onZone:(id:string)=>void;send:(a:string,x?:Record<string,unknown>,m?:string)=>Promise<any>}){
 const z=zoneDef(zone),side=mySide(c),foe=other(side),control=controlFor(c,zone,side),hold=c.zones[zone].hold,fleets=c.fleets.filter(f=>f.zone===zone&&f.ships.length),enemy=view.sightings.find(x=>x.zone===zone),ops=s.ops.filter(o=>o.zone===zone&&o.from<=c.turn&&c.turn<=o.to),open=zoneOpen(c,zone),orders=c.phase==='orders';
 const allies=s.nations.some(n=>n.id!==c.nation&&n.side===side&&c.nations[n.id]?.joined),plan=planAt(c,side,zone),points=c.nations[c.nation].points;
 return <Localised><aside className="camp-panel"><h2>{z.name}</h2>
  {!open?<p>아직 전쟁이 닿지 않은 바다입니다.</p>:<><div className={`camp-control ${tone(control)}`}><div><span>제해권</span><b>{signed(control)}</b></div><i><i style={{left:`${Math.min(50,50+control/2)}%`,width:`${Math.abs(control)/2}%`}}/></i>{control>=LAND_CONTROL&&s.lands.some(l=>l.zone===zone&&!l.core&&sideOf(c,c.lands[l.id].controller)!==side)&&<small>{hold>=LAND_HOLD?'상륙할 수 있는 해역입니다.':`${LAND_HOLD-hold}턴 더 지키면 상륙할 수 있습니다.`}</small>}</div>
  {homeWaters(c,zone,foe)&&control<LAND_CONTROL&&<p className="camp-note"><b>적 본토 앞바다</b> <span>기뢰와 해안포 때문에 제해권이 60%만 움직입니다.</span></p>}
  {ops.map(o=><p className="camp-note" key={o.id}><b>{o.name}</b> <span>이 해역의 해전에서 이기면 제해권이 1.5배로 움직입니다.</span></p>)}
  {c.convoy?.zone===zone&&<p className="camp-note"><b>{c.convoy.side===side?'아군 수송선단 통과':'적 수송선단 통과'}</b> <span>{c.convoy.side===side?'지켜 내면 지원점을 얻습니다.':'공격에 성공하면 지원점을 얻습니다.'}</span></p>}
  <h3>육지</h3><ul className="camp-lands">{s.lands.filter(l=>l.zone===zone).map(l=>{const holder=c.lands[l.id].controller,ours=sideOf(c,holder)===side,can=canLand(c,c.nation,l),set=c.landing[l.id],free=sideOf(c,l.owner)===side;return <li key={l.id} className={ours?'ours':'theirs'}><div><NationMark id={holder}/><b>{l.name}</b><small>{l.core?'본토':`지원점 +${l.income}`}</small></div>{!l.core&&!ours&&orders&&(set?<button className="outline-button" disabled={busy} onClick={()=>send('campaignLand',{landId:l.id})}>상륙 취소</button>:<button className="gold-button" disabled={busy||!can||points<landCost(c,l)} onClick={()=>send('campaignLand',{landId:l.id})}>{`${free?'해방':'상륙'} · 지원점 ${landCost(c,l)}`}</button>)}</li>;})}</ul>
  <h3>함대</h3>{!fleets.length&&!enemy&&<p>확인된 함대가 없습니다.</p>}<ul className="camp-here">{fleets.map(f=><li key={f.id}><NationMark id={f.nation}/><span>{f.name}</span><small>{`${f.ships.length}척`}</small></li>)}{enemy&&<li className="foe">{enemy.nations.map(n=><NationMark key={n} id={n}/>)}<span>적 함대</span><small>{`약 ${enemy.count}척`}</small></li>}</ul>
  {orders&&allies&&<button className="outline-button camp-rally" disabled={busy||points<RALLY_COST||(plan?.reason==='request'&&(plan.zone===zone||plan.since===c.turn))} onClick={()=>send('campaignRally',{zone},'동맹 함대가 이 해역으로 모입니다.')}><Handshake size={16}/>{plan?.reason==='request'&&plan.zone===zone?'공동 작전 진행 중':`동맹에 공동 작전 제안 · 지원점 ${RALLY_COST}`}</button>}
  </>}
  <h3>이어진 해역</h3><div className="camp-links">{s.zones.filter(x=>x!==zone&&(z.links.includes(x)||zoneDef(x).links.includes(zone))).map(x=><button key={x} disabled={!zoneOpen(c,x)} onClick={()=>onZone(x)}>{zoneDef(x).name}</button>)}</div>
 </aside></Localised>;
}

function Clashes({c,busy,onEngage,onResolve,onFlag}:{c:Campaign;busy:boolean;onEngage:(id:string)=>void;onResolve:()=>void;onFlag:(id:string)=>void}){
 const list=c.clashes.filter(commandable).sort((a,b)=>Number(b.mine)-Number(a.mine)),others=c.clashes.length-list.length;
 return <Localised><section className="camp-clashes"><div className="camp-clash-head"><div><h2>{list.some(x=>x.mine)?'적 함대와 마주쳤습니다':'동맹이 지휘를 요청했습니다'}</h2><p>한 곳을 골라 직접 지휘하십시오. 나머지 해전은 참모가 결산합니다. 직접 이기면 제해권이 두 배로 움직입니다.</p></div><button className="outline-button" disabled={busy} onClick={onResolve}>모두 참모에게 맡기기</button></div>
  {list.map(x=><ClashCard key={x.id} c={c} x={x} busy={busy} onEngage={onEngage} onFlag={onFlag}/>)}
  {others>0&&<small>{`동맹과 적의 다른 해전 ${others}곳도 이번 턴에 함께 벌어집니다.`}</small>}</section></Localised>;
}
function ClashCard({c,x,busy,onEngage,onFlag}:{c:Campaign;x:Clash;busy:boolean;onEngage:(id:string)=>void;onFlag:(id:string)=>void}){
 const side=mySide(c),line=myLine(c,x),foes=foeLine(c,x),late=myReserve(c,x),foeLate=foeReserve(c,x),chance=winChance(c,x),own=new Set(c.fleets.filter(f=>f.nation===c.nation).flatMap(f=>f.ships)),m=MISSION[x.mission],escort=x.missionSide===side;
 return <Localised><article className="camp-clash"><header><div><small>{x.mission==='decisive'?m.name:escort?m.name:x.mission==='convoy'?'수송선단 공격':'상륙 저지'}{!x.mine&&<em>동맹 해전 지원</em>}</small><h3>{zoneDef(x.zone).name}</h3></div><div className="camp-odds"><small>참모 예상 승률</small><b>{`${Math.round(chance*100)}%`}</b></div></header>
  <p>{m.text} {x.mission!=='decisive'&&<span>{`유리한 함종 · ${missionClasses(x.mission).map(k=>CLASSES[k as keyof typeof CLASSES].name).join(', ')}`}</span>}</p>
  <div className="camp-lines"><div><b>{`아군 ${line.length}척`}{late.length>0&&<em>{`증원 ${late.length}척 접근 중`}</em>}</b><div className="camp-ships">{line.map((id,i)=><ShipChip key={id} id={id} c={c} flag={i===0} onClick={own.has(id)&&i>0&&!busy?()=>onFlag(id):undefined}/>)}</div></div>
   <div className="foe"><b>{`적군 ${foes.length}척`}{foeLate.length>0&&<em>적 증원 가능성 있음</em>}</b><div className="camp-ships">{foes.map(id=><ShipChip key={id} id={id} c={c}/>)}</div></div></div>
  <footer><small>{x.mine?'내 함선을 누르면 기함으로 삼아 직접 조종합니다.':'동맹 함대의 첫 함선을 맡아 지휘합니다.'}</small><button className="gold-button" disabled={busy} onClick={()=>onEngage(x.id)}><Crosshair size={17}/>직접 지휘</button></footer></article></Localised>;
}

function Standings({c,view,s}:{c:Campaign;view:CampaignView;s:ScenarioDef}){
 const side=mySide(c),rows=s.nations.filter(n=>c.nations[n.id]);
 return <Localised><section className="camp-standings"><h2 className="camp-title">국가별 전황</h2><div className="camp-table"><table><thead><tr><th>국가</th><th>함선</th><th>영토</th><th>격침</th><th>손실</th><th>상륙</th></tr></thead><tbody>{[side,other(side)].flatMap(k=>rows.filter(n=>n.side===k)).map(n=>{const x=c.nations[n.id];return <tr key={n.id} className={`${n.side===side?'ours':'theirs'} ${n.id===c.nation?'me':''}`}><th scope="row"><NationMark id={n.id}/> <span>{n.name}</span></th>{x.joined?<><td>{view.strength[n.id]}</td><td>{s.lands.filter(l=>c.lands[l.id].controller===n.id).length}</td><td>{x.sunk}</td><td>{x.lost}</td><td>{x.landed}</td></>:<td colSpan={5}>{`${dateText(s,n.joins)} 참전 예정`}</td>}</tr>;})}</tbody></table></div></section></Localised>;
}
function Journal({c}:{c:Campaign}){
 return <Localised><details className="camp-journal"><summary>전쟁 일지</summary><ol>{c.log.slice(0,40).map((e,i)=><li key={i} className={e.good===undefined?'':e.good?'good':'bad'}><small>{`${e.turn}턴`}</small><span>{e.text}</span></li>)}</ol></details></Localised>;
}

function Ending({c,s,me,busy,act}:{c:Campaign;s:ScenarioDef;me:NationDef;busy:boolean;act:Act}){
 const r=c.result!,x=c.nations[c.nation],held=s.zones.filter(z=>controlFor(c,z,me.side)>0).length;
 return <Localised><section className={`camp-ending ${r.outcome}`}><small>{s.name} · {me.name}</small><h2>{r.outcome==='victory'?'전역에서 승리했습니다':r.outcome==='draw'?'전역이 무승부로 끝났습니다':'전역에서 패배했습니다'}</h2><p>{r.reason}</p>
  <dl><div><dt>진행</dt><dd>{`${r.turn-c.startTurn+1}턴`}</dd></div><div><dt>해전</dt><dd>{`${c.battles}회 중 ${c.wins}승`}</dd></div><div><dt>격침 / 손실</dt><dd>{x.sunk} / {x.lost}</dd></div><div><dt>상륙</dt><dd>{`${x.landed}회`}</dd></div><div><dt>우세 해역</dt><dd>{held} / {s.zones.length}</dd></div></dl>
  <div className="camp-ending-actions"><button className="gold-button" disabled={busy} onClick={()=>act({action:'campaignRestart',campaignId:c.id},'전역을 처음부터 다시 시작합니다.')}><RotateCcw size={17}/>같은 국가로 다시 시작</button><button className="outline-button" disabled={busy} onClick={()=>act({action:'campaignAbandon',campaignId:c.id})}><Flag size={17}/>다른 국가 · 시나리오 선택</button></div></section></Localised>;
}
function ResetDialog({open,onClose,c,me,s,busy,act}:{open:boolean;onClose:()=>void;c:Campaign;me:NationDef;s:ScenarioDef;busy:boolean;act:Act}){
 const [difficulty,setDifficulty]=useState(c.difficulty),run=async(action:string,extra={},message?:string)=>{const d=await act({action,campaignId:c.id,...extra},message);if(d)onClose();};
 return <Localised><Dialog open={open} onOpenChange={v=>{if(!v)onClose();}}><DialogContent className="naval-dialog"><DialogHeader><DialogTitle>전역을 초기화하시겠습니까?</DialogTitle><DialogDescription>{c.phase==='battle'?'진행 중인 해전도 함께 사라집니다. 지금까지 받은 경험치와 달러, 보유 함선은 그대로입니다.':'지금까지의 전황이 사라지며 되돌릴 수 없습니다. 이미 받은 경험치와 달러, 보유 함선은 그대로입니다.'}</DialogDescription></DialogHeader>
  <fieldset className="camp-difficulty"><legend>다시 시작할 난이도</legend>{DIFFICULTIES.map((d,i)=><button key={d} aria-pressed={difficulty===i+1} className={difficulty===i+1?'chosen':''} onClick={()=>setDifficulty(i+1)}>{d}</button>)}</fieldset>
  <button className="gold-button" disabled={busy} onClick={()=>run('campaignRestart',{difficulty},'전역을 처음부터 다시 시작합니다.')}><RotateCcw size={17}/>처음부터 다시 시작</button><button className="outline-button" disabled={busy} onClick={()=>run('campaignAbandon')}><Flag size={17}/>그만두고 국가 · 시나리오 선택</button><button className="text-button camp-cancel" onClick={onClose}>계속 진행하기</button></DialogContent></Dialog></Localised>;
}
function ShipDialog({id,onClose,c,busy,send}:{id:string|null;onClose:()=>void;c:Campaign;busy:boolean;send:(a:string,x?:Record<string,unknown>,m?:string)=>Promise<any>}){
 const state=id?c.ships[id]:undefined;if(!id||!state)return null;const s=campaignShip(id),f=c.fleets.find(f=>f.id===state.fleet)!,orders=c.phase==='orders',price=repairPrice(c,id),damaged=state.repair>1||(state.repair===0&&state.hp<.995),others=c.fleets.filter(k=>k.nation===c.nation&&k.id!==f.id&&(k.zone===f.zone||state.repair>0)&&assigned(c,k).length<FLEET_LIMIT);
 const run=async(a:string,x:Record<string,unknown>)=>{const d=await send(a,x);if(d)onClose();};
 return <Localised><Dialog open onOpenChange={v=>{if(!v)onClose();}}><DialogContent className="naval-dialog"><DialogHeader><DialogTitle>{s.name}</DialogTitle><DialogDescription>{CLASSES[s.classId].name} · T{s.tier} · {state.repair>0?`${state.repair}턴 뒤 합류`:`상태 ${Math.round(state.hp*100)}%`}</DialogDescription></DialogHeader>
  <button className="gold-button" disabled={busy||!orders||state.repair>0} onClick={()=>run('campaignFlagship',{shipId:id})}><Flag size={17}/>이 함선을 앞세워 직접 조종</button>
  {damaged&&<button className="outline-button" disabled={busy||!orders||c.nations[c.nation].points<price||(state.repair===0&&!friendlyPort(c,f))} onClick={()=>run('campaignRepair',{shipId:id})}><Wrench size={17}/>{`긴급 수리 · 지원점 ${price}`}</button>}
  {others.map(k=><button key={k.id} className="outline-button" disabled={busy||!orders} onClick={()=>run('campaignTransfer',{shipId:id,fleetId:k.id})}><ShipIcon size={17}/>{k.name} 편입</button>)}</DialogContent></Dialog></Localised>;
}
function RecruitDialog({fleetId,onClose,c,s,busy,send}:{fleetId:string|null;onClose:()=>void;c:Campaign;s:ScenarioDef;busy:boolean;send:(a:string,x?:Record<string,unknown>,m?:string)=>Promise<any>}){
 const list=useMemo(()=>fleetId?recruitable(c,c.nation):[],[fleetId,c]);if(!fleetId)return null;const points=c.nations[c.nation].points,f=c.fleets.find(f=>f.id===fleetId)!;
 return <Localised><Dialog open onOpenChange={v=>{if(!v)onClose();}}><DialogContent className="naval-dialog camp-recruit"><DialogHeader><DialogTitle>{f.name} 증원</DialogTitle><DialogDescription>{`보유 지원점 ${points} · 다음 턴에 합류합니다.`}</DialogDescription></DialogHeader>
  {list.length?<ul>{list.map(x=>{const cost=shipCost(x),date=readyDate(s,x);return <li key={x.id}><ClassBadge classId={x.classId}/><div><b>{x.name}</b><small>{CLASSES[x.classId].name} · T{x.tier} · {`${Math.floor(date/100)}년 취역`}</small></div><button className="gold-button" disabled={busy||points<cost} onClick={async()=>{const d=await send('campaignRecruit',{shipId:x.id,fleetId});if(d)onClose();}}>{`지원점 ${cost}`}</button></li>;})}</ul>:<p>지금 합류할 수 있는 함선이 없습니다. 시간이 지나 새 함선이 취역하면 나타납니다.</p>}</DialogContent></Dialog></Localised>;
}
