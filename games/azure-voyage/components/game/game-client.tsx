'use client';
import {PortableDownload} from '@/components/portable-download';
import {hydrateCargoNavigation} from '@/lib/cargo-navigation';
import {LanguageSelector} from '@/components/i18n/language-selector';
import {UiText,useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {PatronagePanel,EconomyHistory,FleetRefits} from './economy-development';
import {medicineUseQuote} from '@/lib/ship-service';
import {SandboxPortMenu,SandboxCombat,OccupationPanel,RaidSettlementHistory} from './sandbox-content';
import {experimentBusy} from '@/lib/raids';
import {PortWorkButton} from './port-work';
import {GameResetButton} from './reset-game';
import {GameConnection,GameRequestError,type GameSnapshot} from '@/lib/game-connection';
import {NegotiationDialog} from './negotiation';
import {AdmiralLoadout} from './equipment-panels';
import {PersonSkills} from './personnel';
import {FleetPersonnel} from './fleet-personnel';
import {languageBlocked,languageNotice} from '@/lib/languages';
import {activePorts} from '@/lib/world';
import {GrandStrategyPanel} from './grand-strategy-panel';
import {DeveloperConsole} from './developer-console';
import type {PlayMode,PlayRecord} from '@/lib/access-policy';
import {RulerRecordControl} from './ruler-record';
import {strategyLabels} from './strategy-labels';
import {provisionCapacity} from '@/lib/provisions';
import {accountLevel} from '@/lib/economy';
import {DiplomacyPanel} from '@/components/game/diplomacy';
import {admiralLevel,facilitiesBlocked,facilityRestriction,territoryLabel} from '@/lib/nations';
import {TradePanel,InvestmentPanel,AccountProgress,CrewRefill} from '@/components/game/economy-panels';
import {useCallback,useEffect,useRef,useState} from 'react';
import {Anchor,Compass,Ship,Coins,Package,Wind,Map,Store,Swords,BookOpen,Cloud,ArrowRight,Flag,Navigation,Shield,Plus,Check,ChevronRight,Utensils,GlassWater,Globe} from 'lucide-react';
import {Tabs,TabsList,TabsTrigger,TabsContent} from '@/components/ui/tabs';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {Progress} from '@/components/ui/progress';
import {Toaster,toast} from 'sonner';
import {Game,Action,activeHull,repairCost,hasFacility,supplyCost,crewHas,ports,goods,sailors,missions,progress,initial,price,capacity,used,maxHP,route,schema} from '@/lib/game';
import {googleAuthorize,driveLoad,driveSave,loadGoogleScript} from '@/lib/google-drive';
import {FleetManager} from '@/components/game/fleet-manager';
import {NavalBattle} from '@/components/game/naval-battle';
import {activeFleet,fleetPower,vessel} from '@/lib/fleets';
import {isRealtimeBattle} from '@/lib/naval-combat';
import {Voyage} from '@/components/game/voyage';
import {WorldMap} from '@/components/game/world-map';
import {Facilities,AdmiralSelector} from '@/components/game/facilities';
import {Portrait} from '@/components/game/portrait';
import {ExplorationPanel,DiscoveryCatalog} from '@/components/game/exploration';
import {AdmiralStats} from '@/components/game/admiralty';
import {landmarks} from '@/lib/landmarks';
import {discoveredLandmarks} from '@/lib/exploration';
import {ShipArt,GoodsArt} from '@/components/game/ship-art';
import {allShipIds} from '@/lib/fleets';
import {dualName} from '@/lib/place-names';
import {hullById,legacyHull} from '@/lib/ships';
import {HullStats,OwnedShips,ConstructionStatus} from '@/components/game/shipyard';
import {admirals,Facility} from '@/lib/world';
import {AntarcticQuest} from './antarctic-quest';
import {ANTARCTIC_PORT} from '@/lib/special-ports';
import {SoundControl,SoundCaption} from '@/components/sound-control';
import {useAzureSound} from '@/lib/sound-cues';
const fmt=(n:number)=>n.toLocaleString('ko-KR');
const RECORD_KEY='azure-voyage:sandbox-record';
// The sandbox can hold a second, separate ruler game. Remember which one was open on this device.
export default function GameClient(props:{developer:boolean;mode:PlayMode;email?:string}){
 const [record,setRecord]=useState<PlayRecord|null>(props.mode==='sandbox'?null:'main');
 useEffect(()=>{if(record!==null)return;let last:string|null=null;try{last=window.localStorage.getItem(RECORD_KEY);}catch{}setRecord(last==='ruler'?'ruler':'main');},[record]);
 function open(next:PlayRecord){try{window.localStorage.setItem(RECORD_KEY,next);}catch{}setRecord(next);}
 return record===null?null:<GameSession key={record} {...props} record={record} onRecord={open}/>;
}
function GameSession({developer,mode,record,onRecord}:{developer:boolean;mode:PlayMode;email?:string;record:PlayRecord;onRecord:(record:PlayRecord)=>void}){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,setProtectedNames,locale:uiLocale}=useUiLocale();
 const [runKey,setRunKey]=useState(0),[authRequired,setAuthRequired]=useState(false);
 const [connection]=useState(()=>new GameConnection(`/api/game?mode=${mode}${record==='ruler'?'&record=ruler':''}`));
 const [playerExploration,setPlayerExploration]=useState<number[]>([]);
 const [ruler,setRuler]=useState<GameSnapshot['rulerRecord']>(null);
 const [s,setS]=useState<Game>(initial),[ready,setReady]=useState(false),[working,setBusy]=useState(false),[syncPending,setSyncPending]=useState(false),[error,setError]=useState(''),[tab,setTab]=useState('port'),[destination,setDestination]=useState(1),[qty,setQty]=useState(5),[saved,setSaved]=useState('연결 중'),[settings,setSettings]=useState(false),[clientId,setClientId]=useState(''),[googleReady,setGoogleReady]=useState(false),[pending,setPending]=useState<Game|null>(null);
 const [mapFocus,setMapFocus]=useState<number|null>(null);
 const [facility,setFacility]=useState<Facility|null>(null),[choose,setChoose]=useState(false),[serverOffset,setServerOffset]=useState(0);
 const protectedNames=JSON.stringify([...Object.values(s.shipNames),...s.fleets.filter(f=>!/^청해 제\d+함대$/.test(f.name)).map(f=>f.name)]);
 useEffect(()=>{setProtectedNames(JSON.parse(protectedNames));},[protectedNames,setProtectedNames]);
 const lock=useRef(false),polling=useRef(false),resetRevision=useRef<number|null>(null),notified=useRef<string|null>(null),presentedDiscovery=useRef<string|null>(null);
 const busy=working||syncPending;
 function applySnapshot(d:GameSnapshot){
  hydrateCargoNavigation(d.state);
  const reset=d.state.saveControl.resetRevision;
  if(resetRevision.current!==null&&reset!==resetRevision.current){
   setSettings(false);setFacility(null);setMapFocus(null);setPending(null);setTab('port');setDestination(1);setQty(5);presentedDiscovery.current=null;setRunKey(key=>key+1);setChoose(d.state.admiral===null);
  }
  resetRevision.current=reset;
  setRuler(d.rulerRecord??null);setS(d.state);if(d.playerExploration!==undefined)setPlayerExploration(d.playerExploration);
  setServerOffset(d.serverNow-Date.now());setAuthRequired(false);setReady(true);setError('');setSaved('이 기기에 저장됨');setSyncPending(connection.hasPendingAction);
  if(d.state.admiral===null)setChoose(true);
  if(d.operation&&d.operation.id!==notified.current){notified.current=d.operation.id;if(d.operation.type!=='dismissExploration')toast.success(<UiText>{d.operation.message}</UiText>);}
 }
 function connectionFailed(error:unknown){
  if(error instanceof GameRequestError&&error.code==='NO_RULER_RECORD'){onRecord('main');return;}
  const pendingAction=connection.hasPendingAction;setSyncPending(pendingAction);
  const preparing=error instanceof GameRequestError&&error.code==='ROUTES_PREPARING';
  const message=preparing?error.message:pendingAction?'연결을 복구하며 이전 행동의 저장 결과를 확인하고 있습니다. 중복 실행되지 않도록 잠시 기다려 주세요.':error instanceof Error?error.message:'연결을 다시 확인합니다.';
  setError(message);setSaved(preparing?'항로 준비 중':pendingAction?'저장 결과 확인 중':'연결 재시도 중');
  if(error instanceof GameRequestError&&(error.status===401||error.status===403)){setReady(false);if(error.status===401){setAuthRequired(true);setSaved('연결 확인 필요');setError('플레이어 정보를 확인하지 못했습니다. 다시 연결해 저장된 항해를 이어가세요.');}}
 }
 async function load(){try{const d=await connection.refresh();applySnapshot(d);if(d.state.battle)setTab('battle');else if(d.state.voyage||d.state.exploration)setTab('port');return true;}catch(e){connectionFailed(e);return false;}}
 useEffect(()=>{void load();fetch('/api/config').then(r=>r.json() as Promise<{googleClientId:string}>).then(d=>{setClientId(d.googleClientId);if(d.googleClientId)loadGoogleScript().then(()=>setGoogleReady(true)).catch(()=>toast.error(<UiText>{'Google 연결을 준비하지 못했습니다.'}</UiText>));}).catch(()=>{});},[]);
 useEffect(()=>{
  const refresh=async()=>{if(polling.current||lock.current||document.visibilityState==='hidden'||navigator.onLine===false)return;polling.current=true;try{applySnapshot(await connection.refresh());}catch(e){connectionFailed(e);}finally{polling.current=false;}};
  const timer=authRequired?null:setInterval(refresh,!ready||syncPending?4000:s.voyage||isRealtimeBattle(s.battle)||s.exploration||experimentBusy(s)?2000:30000);
  window.addEventListener('online',refresh);window.addEventListener('focus',refresh);document.addEventListener('visibilitychange',refresh);
  return()=>{if(timer!==null)clearInterval(timer);window.removeEventListener('online',refresh);window.removeEventListener('focus',refresh);document.removeEventListener('visibilitychange',refresh);};
 },[ready,syncPending,authRequired,s.voyage?.startedAt,isRealtimeBattle(s.battle)?s.battle.id:null,s.exploration?.id,s.raid?.id,s.siege?.id]);
 const serverNow=useCallback(()=>Date.now()+serverOffset,[serverOffset]);
 useAzureSound({s,ready,tab,facility,locale:uiLocale,name:uiName,now:serverNow});
 async function action(a:Action,restore?:Game){
  if(lock.current||!ready||connection.hasPendingAction)return false;
  lock.current=true;setBusy(true);setSaved('저장 중');
  try{applySnapshot(await connection.act(a,restore));return true;}
  catch(e){
   if(e instanceof GameRequestError&&!e.retryable){
    if(e.status===409)await load();
    else if(e.status===401||e.status===403)connectionFailed(e);
    else setSaved('서버 기록 유지');
    toast.error(<UiText>{e.message}</UiText>);
   }else connectionFailed(e);
   return false;
  }finally{lock.current=false;setBusy(false);setSyncPending(connection.hasPendingAction);}
 }
 async function resetRun(){return await action({type:'reset',confirmed:true});}
 useEffect(()=>{const result=s.lastExploration;if(ready&&result?.success&&result.port===s.port&&result.id!==s.seenExploration&&result.id!==presentedDiscovery.current){presentedDiscovery.current=result.id;setTab('port');setFacility('ruins');}},[ready,s.lastExploration?.id,s.seenExploration,s.port]);
 function showPortOnMap(id:number){setMapFocus(id);setFacility(null);setTab('map');}
 function openFacility(next:Facility|null){setFacility(next);const result=s.lastExploration;if(next===null&&facility==='ruins'&&result&&result.id!==s.seenExploration){presentedDiscovery.current=result.id;void action({type:'dismissExploration',contactId:result.id});}}
 async function makeBackup(){
  if(lock.current||!ready||connection.hasPendingAction)return null;lock.current=true;setBusy(true);
  try{const d=await connection.act({type:'backupCreate'});applySnapshot(d);return d.state;}catch(e){connectionFailed(e);toast.error(<UiText>{e instanceof Error?e.message:'백업을 생성하지 못했습니다.'}</UiText>);return null;}finally{lock.current=false;setBusy(false);setSyncPending(connection.hasPendingAction);}
 }
 function readBackup(data:unknown){schema.parse(data);setPending(data as Game);}
 async function downloadBackup(){const backup=await makeBackup();if(!backup)return;const u=URL.createObjectURL(new Blob([JSON.stringify(backup,null,2)],{type:'application/json'})),link=document.createElement('a');link.href=u;link.download=record==='ruler'?'azure-voyage-ruler.json':mode==='sandbox'?'azure-voyage-sandbox.json':'azure-voyage-save.json';link.click();URL.revokeObjectURL(u);}
 async function google(mode:'save'|'load'){if(!clientId||!googleReady)return;setBusy(true);try{const token=await googleAuthorize(clientId);if(mode==='save'){const backup=await makeBackup();if(!backup)return;setBusy(true);await driveSave(token,backup);toast.success(<UiText>{'Google Drive에 저장했습니다.'}</UiText>);}else{const data=await driveLoad(token);readBackup(data);}}catch(e){toast.error(<UiText>{(e as Error).message}</UiText>);}finally{setBusy(false);}}
 const port=ports[s.port],r=route(s,destination),disabled=busy||!ready||experimentBusy(s)||!!s.voyage||!!s.exploration;const nav=[['port','항구',Anchor],['map','항해도',Map],['trade','교역소',Store],['fleet','함대',Ship],['battle','해전',Swords],['journal','항해 일지',BookOpen],['diplomacy','국가·외교',Globe]] as const;
 return <main className="game"><Toaster position="top-center" richColors/><SoundCaption locale={uiLocale}/><header className="top"><a className="brand" href="/"><Compass/><span>{uiText("청해의 항로")}<small>{uiText("AZURE VOYAGE")}</small></span></a><LanguageSelector/><SoundControl locale={uiLocale} fx={false}/><div className="resources"><span><Coins/><b>{uiText(fmt(s.gold))}</b><small>{uiText("두카트")}</small></span><span><Utensils/><b>{uiText(s.food)}</b><small>{uiText("식량")}</small></span><span><GlassWater/><b>{uiText(s.water)}</b><small>{uiText("식수")}</small></span><span><Flag/><b>{uiText(s.day)}</b><small>{uiText("항해일")}</small></span></div><button className="save-button" onClick={()=>setSettings(true)}><Cloud/><span>{uiText(saved)}</span></button></header>
 <div className={`account-mode-bar ${mode==='sandbox'?'sandbox-active':''}`}><span>{record==='ruler'?strategyLabels(uiLocale)('ruleActive'):uiText(mode==='sandbox'?'샌드박스 · 별도 저장':'싱글플레이 · 이 기기에 저장')}</span>{uiText(developer&&<a href={mode==='sandbox'?'/?mode=player':'/?mode=sandbox'}>{uiText(mode==='sandbox'?'일반 플레이로 전환':'개발자 모드로 전환')}</a>)}<GameResetButton key={`reset-control-${runKey}`} mode={mode} record={record} disabled={busy||!ready} onReset={resetRun}/>{mode==='sandbox'&&<RulerRecordControl s={s} record={record} summary={ruler??null} disabled={busy||!ready} act={action} onRecord={onRecord}/>}</div><PortableDownload blocked={busy} enabled={ready} mode={mode==='sandbox'?'sandbox':'player'}/>{uiText(mode==='sandbox'&&<DeveloperConsole s={s} act={action} disabled={busy||!ready||experimentBusy(s)}/>)}
 <Tabs key={`game-tabs-${runKey}`} value={tab} onValueChange={setTab} className="game-tabs"><div className="navline"><TabsList className="navigation">{nav.map(([id,label,Icon])=><TabsTrigger value={id} key={id}><Icon/>{uiText(label)}</TabsTrigger>)}<TabsTrigger value="strategy"><Globe/>{uiText('국가 대전략')}</TabsTrigger></TabsList></div>
 {uiText(error&&<div className="error">{uiText(error)} <button disabled={working} onClick={load}>{uiText(syncPending?'저장 결과 확인':'다시 연결')}</button></div>)}
 <div className="workspace"><aside className="left"><div className="captain"><div className="captain-art">{uiText(s.admiral!==null?<Portrait index={admirals[s.admiral].portrait} name={admirals[s.admiral].name}/>:<Compass size={40}/>)}</div><span className="eyebrow">{uiText(s.admiral!==null?admirals[s.admiral].role:"ADMIRAL")}</span><h2>{uiText(s.admiral!==null?admirals[s.admiral].name:"제독을 선택하세요")}</h2>{uiText(s.admiral===null&&<button onClick={()=>setChoose(true)}>{uiText("제독 선택")}</button>)}<button className="nation-link" onClick={()=>setTab("diplomacy")}><Flag size={14}/>{uiMessage("{0} · 국가·외교",[s.nationality])}</button><p>{uiMessage("제독 Lv.{0} · 선단 Lv.{1}",[admiralLevel(s,s.admiral),accountLevel(s)])}</p><Progress value={accountLevel(s)===50?100:(s.xp-(accountLevel(s)-1)**2*250)/(accountLevel(s)**2*250-(accountLevel(s)-1)**2*250)*100}/><small>{uiMessage("누적 {0} 경험치",[fmt(s.xp)])}</small></div><section className="side-section"><h3><Flag size={17}/>{uiText(" 항해 의뢰")}</h3>{missions.slice(0,3).map((m,i)=><div className="mission" key={m.name}><strong>{uiName(m.name)}</strong><p>{uiText(m.desc)}</p><Progress value={Math.min(100,progress(s,i)/m.goal*100)}/><div><small>{uiText(Math.min(progress(s,i),m.goal))} / {uiText(fmt(m.goal))}</small><button disabled={disabled||!hasFacility(s,'guild')||s.claimed.includes(i)||s.questContracts[i]?.status==='cancelled'||facilitiesBlocked(s)||progress(s,i)<m.goal} onClick={()=>action({type:'claim',index:i})}>{uiText(s.claimed.includes(i)?'완료':!hasFacility(s,'guild')?'조합에서 수령':`${fmt(m.reward)} D 보상`)}</button></div></div>)}</section><div className="tip"><Wind size={22}/><p>{uiText("첫 교역은 리스본의 소금.")}<br/>{uiText("세비야에서 판매해 보세요.")}</p></div></aside>
 <div className="center"><SandboxCombat s={s} serverOffset={serverOffset} act={action} disabled={busy||!ready}/>{uiText(!s.voyage&&s.admiral!==null&&<div className={languageBlocked(s)?"notice language-alert":"language-summary"}>{uiText(languageNotice(s))}</div>)}{uiText(s.battle&&s.voyage&&tab!=="battle"&&<div className="notice battle-alert"><b>{uiText("해상 교전 중 · 항해 일시 정지")}</b><button className="gold" onClick={()=>setTab("battle")}>{uiText("해전 지휘하기")}</button></div>)}{uiText(!s.voyage&&facilitiesBlocked(s)&&<div className="notice">{uiMessage("{0} · {1} 항해도에서 출항할 수 있습니다.",[territoryLabel(s.port,s),facilityRestriction(s,'guild',s.port,Date.now()+serverOffset)])}</div>)}
 <TabsContent value="port" className="port-view">{uiText(s.voyage?<Voyage s={s} act={action} busy={busy||!ready||experimentBusy(s)} serverOffset={serverOffset} onMap={()=>setTab("map")}/>:<>{uiText(s.admiral===null&&<button className="gold choose-mobile" onClick={()=>setChoose(true)}>{uiText("제독 선택")}</button>)}{uiText(s.exploration&&facility!=='ruins'&&<div className="notice"><span>{uiText("탐사대가 조사 중입니다.")}</span><button onClick={()=>setFacility('ruins')}>{uiText("탐사 진행 보기")}</button></div>)}<Facilities s={s} serverOffset={serverOffset} disabled={disabled||!!s.battle} act={action} onTab={setTab} onChoose={()=>setChoose(true)} opened={facility} onOpen={openFacility} onMapPort={showPortOnMap}/><SandboxPortMenu s={s} serverOffset={serverOffset} disabled={disabled||!!s.battle} act={action}/><OccupationPanel s={s} serverOffset={serverOffset} disabled={busy||!ready||experimentBusy(s)} act={action}/><ConstructionStatus s={s} serverOffset={serverOffset} disabled={disabled} act={action}/><section className="port-summary"><span className="eyebrow">{uiText("HARBOR BULLETIN")}</span><h3>{uiText("출항 전, 잠깐의 정비")}</h3><p>{uiText("교역품을 싣고 보급품을 채우세요. 항해도에서 목적지를 선택하면 항해 일수와 필요한 보급량을 확인할 수 있습니다.")}</p><button disabled={disabled||s.food>=provisionCapacity(s)&&s.water>=provisionCapacity(s)} onClick={()=>action({type:'supply'})}><Plus size={15}/>{uiMessage(" 보급품 충전 · {0} D",[fmt(supplyCost(s))])}</button></section></>)}</TabsContent>
 <TabsContent value="map"><WorldMap focusPort={mapFocus} onFocusHandled={()=>setMapFocus(null)} act={action} playerExploration={playerExploration} s={s} disabled={busy||!ready||experimentBusy(s)||!!s.exploration} serverOffset={serverOffset} onSail={async (id,canals,coast)=>{if(await action({type:s.voyage?'redirect':coast?'coastApproach':'sail',index:id,mode:coast?'coast':canals?'canals':'ocean'})){setFacility(null);setTab('port');}}}/></TabsContent>
 <TabsContent value="strategy"><GrandStrategyPanel s={s} act={action} disabled={busy||!ready||experimentBusy(s)}
  ready={ready} pending={syncPending} serverOffset={serverOffset} onMap={()=>setTab('map')} onFleet={()=>setTab('fleet')}/></TabsContent>
 <TabsContent value="trade"><TradePanel s={s} disabled={disabled||!!s.battle||facilitiesBlocked(s)} act={action}/></TabsContent>
 <TabsContent value="fleet"><div className="section-title"><span className="eyebrow">{uiText("FLEET & COMPANIONS")}</span><h1>{uiText("나의 함대")}</h1><p>{uiMessage("선단당 5개 함대 · 함대당 10척 · 현재 지휘: {0}",[activeFleet(s).name])}</p></div><AccountProgress s={s}/><FleetPersonnel s={s}/><FleetManager s={s} act={action} busy={busy||!ready||experimentBusy(s)} serverOffset={serverOffset}/>{uiText(s.admiral!==null&&<section className="fleet-admiral"><Portrait index={admirals[s.admiral].portrait} name={admirals[s.admiral].name}/><div><small>{uiMessage("{0} · 제독",[admirals[s.admiral].nation])}</small><h2>{uiName(admirals[s.admiral].name)}</h2><p>{uiText(admirals[s.admiral].bonus)}</p><AdmiralStats s={s} admiral={admirals[s.admiral]}/>{uiText(hasFacility(s,'office')?<button disabled={disabled||!!s.battle} onClick={()=>setChoose(true)}>{uiText("지휘권 변경")}</button>:<p>{uiText("제독 변경은 공관이 있는 항구에서 가능합니다.")}</p>)}</div></section>)}<AdmiralLoadout s={s} disabled={busy||!ready||experimentBusy(s)} act={action}/><section className="ship-card"><ShipArt hull={activeHull(s)}/><div><small>{uiMessage("기함 · {0}등급 · {1}",[activeHull(s).tier,activeHull(s).size])}</small><h2>{uiName(activeHull(s).name)}</h2><p>{uiMessage("{0} · {1} · 내구도 {2}/{3}",[activeHull(s).role,activeHull(s).armament,s.hp,maxHP(s)])}</p><p>{uiMessage("{0} · {1}/10척 · 전투력 {2}",[activeFleet(s).name,activeFleet(s).ships.length,fmt(fleetPower(s))])}</p></div></section><HullStats hull={activeHull(s)}/><CrewRefill s={s} disabled={disabled||!!s.battle} act={action}/><div className="two-actions"><button disabled={disabled||!!s.battle||!hasFacility(s,'shipyard')||s.hp===maxHP(s)||s.gold<repairCost(s)} onClick={()=>action({type:'repair'})}>{uiMessage("선체 수리 · {0} D",[fmt(repairCost(s))])}</button><button className="gold" disabled={disabled||!hasFacility(s,'shipyard')} onClick={()=>{setTab('port');setFacility('shipyard');}}>{uiText("조선소 · 선박 건조")}</button></div><ConstructionStatus s={s} serverOffset={serverOffset} disabled={disabled} act={action}/><FleetRefits s={s} disabled={disabled||!!s.battle||facilitiesBlocked(s)} act={action}/><h3 className="subheading">{uiMessage("보유 선박 · {0}척",[allShipIds(s).length])}</h3><OwnedShips s={s} disabled={busy||!ready||experimentBusy(s)} act={action}/><button onClick={()=>{setTab('port');setFacility('inn');}}>{uiText("현재 항구 여관 방문")}</button><h3 className="subheading">{uiMessage("항해사 도감 · {0}명",[sailors.length])}</h3><p className="crew-tip">{uiText("여러 시대의 인물을 함께 영입하는 역사 혼합 설정입니다. 초상화와 능력치는 창작 해석이며 학자·상인도 전문 항해사로 참가합니다. 같은 전문 효과는 중복되지 않습니다. 초상화 아래 출현 항구의 여관에서 고용할 수 있습니다.")}</p><div className="sailor-catalog">{sailors.map((c,i)=><article key={c.name}><Portrait index={c.portrait} name={c.name}/><div><small>{uiText(c.elite?'투자 400,000,000 D 전용 · ':'')}{uiText(c.role)} · {uiText(s.crew.includes(i)?'영입 완료':'미고용')}</small><h3>{uiName(c.name)}</h3><small>{uiText(c.origin)} · {uiText(c.gender)} · {uiText(c.historical?'역사 인물':'창작 인물')}</small><p>{uiText(c.bonus)}</p><PersonSkills s={s} personId={`sailor-${i}`}/><p className="sailor-bio">{uiText(c.bio)}</p><small>{uiText(c.ports.join(' · '))}</small></div></article>)}</div><h3 className="subheading">{uiText("보유 항해 도구")}</h3>{uiText(s.pirateTools.length>0&&<p>{uiMessage("해적 도구: {0}",[s.pirateTools.map(t=>({chart:'해도',medicine:'구급 상자',telescope:'망원경'}[t])).join(' · ')])}</p>)}<p>{uiText(s.tools.length?s.tools.map(t=>({chart:'정밀 해도',medicine:'구급 상자',telescope:'망원경'}[t])).join(' · '):'도구점에서 항해 도구를 구매할 수 있습니다.')}</p>{uiText((!!s.items['tool-medicine']||!!s.items['pirate-tool-medicine']||s.tools.includes('medicine')||s.pirateTools.includes('medicine'))&&<button disabled={disabled||!!s.battle||s.hp>=maxHP(s)} onClick={()=>action({type:'medicine'})}>{uiMessage("구급 상자 {0}개 사용 · 내구도 +{1}",[medicineUseQuote(s,!!s.items['pirate-tool-medicine']||s.pirateTools.includes('medicine')).units,s.items['pirate-tool-medicine']||s.pirateTools.includes('medicine')?100:50])}</button>)}</TabsContent>
 <TabsContent value="battle"><NavalBattle s={s} act={action} disabled={busy||!ready||experimentBusy(s)||!!s.exploration} serverOffset={serverOffset}/><div className="port-summary"><h3>{uiText("전투 기록")}</h3><p>{uiMessage("승리 {0}회 · 의뢰 목표 3회",[s.wins])}</p><button disabled={disabled||!!s.battle||!hasFacility(s,'guild')||s.wins<3||s.claimed.includes(3)} onClick={()=>action({type:'claim',index:3})}>{uiText(s.claimed.includes(3)?'보상 수령 완료':'토벌 의뢰 보상 3,000 D 받기')}</button></div></TabsContent>
 <TabsContent value="diplomacy"><DiplomacyPanel s={s} act={action} disabled={busy||!ready||experimentBusy(s)} serverOffset={serverOffset}/></TabsContent>
 <TabsContent value="journal"><div className="section-title"><span className="eyebrow">{uiText("CAPTAIN’S JOURNAL")}</span><h1>{uiText("항해 일지")}</h1><p>{uiMessage("방문 항구 {0}/{1} · 명소 {2}/{3} · 교역 차익 {4} D",[s.visited.length,activePorts.length,discoveredLandmarks(s).filter(l=>landmarks.some(x=>x.id===l.id)).length,landmarks.length,fmt(s.profit)])}</p></div><AccountProgress s={s}/><InvestmentPanel serverOffset={serverOffset} s={s} disabled={disabled||!!s.battle} act={action}/><PatronagePanel serverOffset={serverOffset} s={s} disabled={disabled||!!s.battle||facilitiesBlocked(s)} act={action}/><EconomyHistory s={s}/><OccupationPanel s={s} serverOffset={serverOffset} disabled={busy||!ready||experimentBusy(s)} act={action}/><RaidSettlementHistory s={s}/><h3 className="subheading">{uiText("항해 의뢰")}</h3>{uiText(s.antarcticCharter&&<AntarcticQuest s={s} disabled={disabled} act={action} onMap={()=>showPortOnMap(ANTARCTIC_PORT)}/>)}<div className="journal-missions">{missions.map((m,i)=><div key={m.name}><span>{uiName(m.name)}<small>{uiText(m.desc)} · {uiText(Math.min(progress(s,i),m.goal))} / {uiText(m.goal)}</small></span><button disabled={disabled||!hasFacility(s,'guild')||s.claimed.includes(i)||s.questContracts[i]?.status==='cancelled'||facilitiesBlocked(s)||progress(s,i)<m.goal} onClick={()=>action({type:"claim",index:i})}>{uiText(s.claimed.includes(i)?"완료":fmt(m.reward)+" D 받기")}</button></div>)}</div><h3 className="subheading">{uiText("발견물 도감")}</h3><DiscoveryCatalog s={s}/><h3 className="subheading">{uiText("최근 항해 기록")}</h3><ol className="journal">{s.log.map((l,i)=><li key={i}>{uiText(l)}</li>)}</ol></TabsContent>
 </div>
 <aside className="right"><section className="status-panel"><span className="eyebrow">{uiText("FLAGSHIP")}</span><h3><Ship size={22}/> {uiName(activeHull(s).name)}</h3><div className="meter-label"><span>{uiText("선체 내구도")}</span><b>{uiText(s.hp)} / {uiText(maxHP(s))}</b></div><Progress value={s.hp/maxHP(s)*100}/><div className="meter-label"><span>{uiText("식량")}</span><b>{uiText(s.food)} / {uiText(provisionCapacity(s))}</b></div><Progress value={Math.min(100,s.food/provisionCapacity(s)*100)}/><div className="meter-label"><span>{uiText("식수")}</span><b>{uiText(s.water)} / {uiText(provisionCapacity(s))}</b></div><Progress value={Math.min(100,s.water/provisionCapacity(s)*100)}/><div className="meter-label"><span>{uiText("적재 공간")}</span><b>{uiText(used(s))} / {uiText(capacity(s))}</b></div><Progress value={used(s)/capacity(s)*100}/><button disabled={disabled||s.food>=provisionCapacity(s)&&s.water>=provisionCapacity(s)||!!s.battle} onClick={()=>action({type:'supply'})}><Plus size={15}/>{uiMessage(" 보급 · {0} D",[fmt(supplyCost(s))])}</button></section><section className="side-section"><h3>{uiText("오늘의 교역 정보")}</h3><div className="price-tip"><span>{uiText("리스본")}</span><strong>{uiText("소금 ")}<small>{uiText("80 D 기준")}</small></strong><ArrowRight size={17}/><span>{uiText("알제")}</span><strong>{uiText("약 190 D 매각")}</strong></div><small className="muted">{uiText("실제 가격은 국적·평판·투자·날짜·동료에 따라 달라집니다.")}</small></section><section className="side-section latest"><h3><BookOpen size={16}/>{uiText(" 최근 기록")}</h3>{s.log.slice(0,3).map((l,i)=><p key={i}>{uiText(l)}</p>)}</section><PortWorkButton className="work-button" s={s} serverOffset={serverOffset} disabled={disabled||!!s.battle} act={action}/></aside></div>
 </Tabs><footer><span>{uiText("청해의 항로 ")}<i>◆</i>{uiMessage(" 세계 {0}항",[activePorts.length])}</span><span>{uiText("실시간 항해 · 10초 = 1일")}</span><button onClick={()=>setSettings(true)}>{uiText("저장 관리")}</button></footer>
 <NegotiationDialog s={s} disabled={busy||!ready||experimentBusy(s)} act={action}/><AdmiralSelector key={`admiral-selector-${runKey}`} s={s} open={choose} onOpen={setChoose} disabled={disabled||!!s.battle} act={action}/>
 <Dialog open={settings} onOpenChange={setSettings}><DialogContent className="save-dialog"><DialogHeader><DialogTitle>{uiText("항해 기록 저장")}</DialogTitle><DialogDescription>{uiText(mode==='sandbox'?'개발자 시험 기록을 별도로 자동 저장합니다. 일반 플레이에는 복원할 수 없습니다.':'싱글플레이 기록을 매 행동 후 이 기기에 자동 저장합니다.')}</DialogDescription></DialogHeader><LanguageSelector showNote/><div className="save-info"><Cloud/><span>{uiText(saved)}<small>{uiMessage("현재 항해 {0}일 · {1}",[s.day,port.name])}</small></span></div>{uiText(mode==='player'&&!!clientId&&<><h3>{uiText("Google Drive 추가 백업")}</h3><p>{uiText("현재 게임의 저장 기록과 별도로 저장합니다.")}</p><div className="two-actions"><button disabled={disabled||!googleReady} onClick={()=>google('save')}>{uiText("Google에 저장")}</button><button disabled={disabled||!googleReady} onClick={()=>google('load')}>{uiText("Google에서 불러오기")}</button></div></>)}<button onClick={downloadBackup} disabled={busy||!ready}>{uiText("백업 파일 내려받기")}</button><label className="backup-file-input">{uiText("백업 파일 불러오기")}<input type="file" accept="application/json,.json" disabled={busy||!ready} onChange={async e=>{const file=e.target.files?.[0];if(!file)return;try{if(file.size>2000000)throw Error('백업 파일이 너무 큽니다.');readBackup(JSON.parse(await file.text()));}catch(error){toast.error(<UiText>{error instanceof Error?error.message:'백업 파일을 확인하세요.'}</UiText>);}e.target.value='';}}/></label><p className="muted">{uiText("일반 플레이는 이 기기에서 생성한 최근 50개 백업만 복원합니다. 게임을 초기화하면 이전 백업의 복원 권한도 초기화됩니다. 파일을 직접 수정한 기록과 이전 형식의 백업은 샌드박스에서 확인할 수 있습니다.")}</p>{uiText(pending&&<div className="notice"><p>{uiMessage("백업 기록: {0}일 · {1} · {2} D. 현재 서버 기록을 이 기록으로 교체할까요? 잔액·선박·주문·투자·화물을 백업 시점으로 함께 되돌립니다. 이후 얻은 재산은 복원되지 않습니다. 징발·국적 변경·왕실 보상의 재사용 제한은 유지합니다.",[pending.day,ports[pending.port].name,fmt(pending.gold)])}</p><button disabled={disabled} onClick={async()=>{if(await action({type:'restore'},pending))setPending(null);}}>{uiText("이 기록으로 복원")}</button><button onClick={()=>setPending(null)}>{uiText("취소")}</button></div>)}</DialogContent></Dialog>
 </main>;
}
