'use client';
import {PortableDownload} from '@/components/portable-download';
import {SoundControl,SoundCaption} from '@/components/sound-control';
import {useChronicaSound} from '@/lib/sound-cues';
import {SectorRebellionAlerts} from './sector-rebellion';
import {isGeneratedFleetName,isGeneratedNationName,localiseNationName} from '@/lib/i18n/nation-names';
import {Localise,LanguagePicker,PreserveNames,useLanguage} from './localisation';

import {CrisisPanel,ResetProgress} from './frontier-panels';
import {foundingNationName} from '@/lib/frontier-data';
import {startingFood} from '@/lib/polity';
import {orderPermission} from '@/lib/frontier';
import {PermissionNotices} from './permission-notice';
import {speciesContactText,visibleSpecies} from '@/lib/species';
import {SandboxSovereignty,OutcomePrompt} from './civilization-controls';
import {useCallback,useEffect,useRef,useState} from 'react';
import {Orbit,Globe2,ShoppingBag,Rocket,Crown,FlaskConical,Coins,Gem,Sparkles,Pause,Play,CircleHelp,RefreshCw,TriangleAlert,ChevronRight,Flag} from 'lucide-react';
import {Tabs,TabsList,TabsTrigger,TabsContent} from '@/components/ui/tabs';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {AlertDialog,AlertDialogContent,AlertDialogHeader,AlertDialogTitle,AlertDialogDescription,AlertDialogFooter,AlertDialogAction,AlertDialogCancel} from '@/components/ui/alert-dialog';
import {RadioGroup,RadioGroupItem} from '@/components/ui/radio-group';
import {Skeleton} from '@/components/ui/skeleton';
import {Toaster} from '@/components/ui/sonner';
import {toast} from './localised-toast';
import {Galaxy} from '@/components/galaxy';
import {Colony,Trade} from '@/components/economy';
import {Fleet,FleetSummary} from '@/components/fleet';
import {Empire,type ConfirmRequest} from '@/components/empire';
import {Science} from '@/components/science';
import {DeveloperConsole,Megastructures} from './command-deck';
import {VoyageConsole} from './voyage-console';
import {accountLevel} from '@/lib/command';
import type {PlayMode} from '@/lib/account';
import {admiralCandidates,admiralStats} from '@/lib/expansion';
import {Atlas} from '@/components/art';
import {gameRequest,GameRequestError,GameRequestQueue,olderGameSnapshot} from '@/lib/game-request';
import {Btn,Choice,Panel,Bar,num} from '@/components/game-ui';
import {type State,type Action,dailyYield,shipStats,colonyCount} from '@/lib/engine';
import {galaxyOf} from '@/lib/galaxy-data';
import {species,governments,ranks,DAY_MS,anomalies} from '@/lib/cosmos';

type Envelope={mode:PlayMode;developer:boolean;state:State;revision:number;syncVersion?:number;serverNow:number};
type BrowserTool={name:string;description:string;inputSchema:object;annotations:{readOnlyHint:boolean;untrustedContentHint:boolean};execute:(input:unknown)=>unknown|Promise<unknown>};
export default function Game({mode='player',multiplayerRoom}:{mode?:PlayMode;multiplayerRoom?:string}){
 const endpoint=multiplayerRoom?'/api/pvp/campaign?room='+multiplayerRoom:undefined;
 const [data,setData]=useState<Envelope|null>(null),[busy,setBusy]=useState(false),[error,setError]=useState(''),[tab,setTab]=useState('galaxy'),[selected,setSelected]=useState(0),[help,setHelp]=useState(false),[newGame,setNewGame]=useState(false),[confirm,setConfirm]=useState<ConfirmRequest|null>(null),[clock,setClock]=useState(0),[connecting,setConnecting]=useState(false),[needsLogin,setNeedsLogin]=useState(false);
 const [surfaceFocus,setSurfaceFocus]=useState(0);
 const {locale:soundLocale}=useLanguage();
 useChronicaSound({s:data?.state,tab,selected,locale:soundLocale,faction:i=>{const f=data?.state.factions[i];return f?isGeneratedNationName(f.name)?localiseNationName(f.name,soundLocale):f.name:'';}});
 const [permissionPrompt,setPermissionPrompt]=useState<{id:number;version:number}|null>(null);
 const [requests]=useState(()=>new GameRequestQueue());
 const current=useRef<Envelope|null>(null),mounted=useRef(false),offset=useRef(0),hadJourney=useRef(false),authRequired=useRef(false);
 const accept=useCallback((next:Envelope)=>{if(olderGameSnapshot(next,current.current))return;offset.current=next.serverNow-Date.now();if(!current.current)setSelected(next.state.planet);if(hadJourney.current&&!next.state.journey){setSelected(next.state.planet);setTab('planet');toast.success(`${galaxyOf(data?.state).planets[next.state.planet].name}에 도착했습니다.`);}hadJourney.current=!!next.state.journey;current.current=next;setData(next);setClock(Date.now()+offset.current);},[]);
 const fetchLatest=useCallback(async(manual=false)=>{
  if(authRequired.current&&!manual)return false;
  if(manual)authRequired.current=false;
  try{
   const result=await gameRequest<Envelope>({},12000,mode,endpoint);
   if(mounted.current){accept(result);setError('');setNeedsLogin(false);authRequired.current=false;}
   return true;
  }catch(e){
   if(mounted.current){setError(e instanceof Error?e.message:'저장 서버에 연결하지 못했습니다.');const needsAuth=e instanceof GameRequestError&&e.status===401;setNeedsLogin(needsAuth);authRequired.current=needsAuth;}
   return false;
  }finally{if(mounted.current)setConnecting(false);}
 },[accept,mode,endpoint]);
 const load=useCallback((manual=false)=>requests.read(async()=>{await fetchLatest(manual);}),[fetchLatest,requests]);
 useEffect(()=>{mounted.current=true;const boot=setTimeout(()=>{void load();},0);const poll=setInterval(()=>{if(!document.hidden)void load();},2500);const animate=setInterval(()=>setClock(Date.now()+offset.current),100);const visible=()=>{if(!document.hidden)void load(true);};document.addEventListener('visibilitychange',visible);return()=>{mounted.current=false;clearTimeout(boot);clearInterval(poll);clearInterval(animate);document.removeEventListener('visibilitychange',visible);};},[load]);
 const reconnect=()=>{if(requests.busy)return;setConnecting(true);void load(true);};
 const run=useCallback(async(action:Action)=>{
  if(requests.writing||!current.current)return false;
  const revision=current.current.revision;setBusy(true);
  try{return await requests.write(async()=>{
   if(!mounted.current||authRequired.current)return false;
   // Never rebase a click onto another tab's fleet, faction or new campaign.
   if(current.current?.revision!==revision){toast.info('최신 진행 상황을 반영했습니다. 내용을 확인한 뒤 명령을 다시 실행하세요.');return false;}
   try{
    const result=await gameRequest<Envelope>({method:'POST',headers:{'Content-Type':'application/json',...(multiplayerRoom?{'x-game-request-id':crypto.randomUUID()}:{})},body:JSON.stringify({revision,action})},12000,mode,endpoint);
    if(!mounted.current)return false;
    if(['resetProgress','start','reset','emigrate','devControlFaction','switchFleet'].includes(action.type))hadJourney.current=false;
    accept(result);setError('');
    const permission=orderPermission(result.state,action);
    if(permission?.status==='pending'){setPermissionPrompt(p=>({id:permission.id,version:(p?.version??0)+1}));return false;}
    if(['devTeleport','switchFleet','devControlFaction'].includes(action.type))setSelected(result.state.planet);
    if(action.type==='travel'&&result.state.journey)setSelected(result.state.journey.to);
    if(action.type==='reroute'&&result.state.journey)setSelected(result.state.journey.to);
    if(['resetProgress','start','reset','emigrate'].includes(action.type)){setSelected(result.state.planet);setTab('galaxy');}
    if(!['pause','attack','invade','travel'].includes(action.type)){const latest=result.state.log[0];if(latest?.kind==='danger')toast.warning(latest.text);else toast.success(latest?.text||'명령이 반영되었습니다.');}
    return true;
   }catch(e){
    if(!mounted.current)return false;
    if(e instanceof GameRequestError){
     if(e.status===409){if(await fetchLatest(true))toast.info('최신 진행 상황을 반영했습니다. 내용을 확인한 뒤 명령을 다시 실행하세요.');return false;}
     if(e.status===401){authRequired.current=true;setNeedsLogin(true);setError(e.message);}
    }
    toast.error(e instanceof Error?e.message:'명령을 완료하지 못했습니다.');return false;
   }
  })??false;}finally{if(mounted.current)setBusy(false);}
 },[accept,fetchLatest,mode,requests,endpoint,multiplayerRoom]);
 const selectDestination=useCallback((id:number)=>{setSelected(id);setTab('galaxy');},[]);
 useEffect(()=>{const context=(document as Document&{modelContext?:{registerTool:(tool:BrowserTool,options:{signal:AbortSignal})=>void|Promise<void>}}).modelContext;if(!context?.registerTool)return;const life=new AbortController();const register=(tool:BrowserTool)=>{try{void Promise.resolve(context.registerTool(tool,{signal:life.signal})).catch(()=>console.warn('Optional browser tool registration unavailable'));}catch{}};
 register({name:'get_campaign_status',description:'Read the current space campaign, fleet, resources, territory and active anomalies. Does not advance time.',inputSchema:{type:'object',properties:{},additionalProperties:false},annotations:{readOnlyHint:true,untrustedContentHint:false},execute:(input)=>{if(!input||typeof input!=='object'||Array.isArray(input)||Object.keys(input).length)throw Error('Expected an empty object');const s=current.current?.state;if(!s)return{error:'Campaign has not loaded'};return{name:s.name,day:s.day,paused:s.paused,location:{id:s.planet,name:galaxyOf(data?.state).planets[s.planet].name},resources:{credits:s.credits,alloy:s.alloy,science:s.science,influence:s.influence},fleet:shipStats(s),journey:s.journey,colonies:colonyCount(s),rank:ranks[s.rank].name,anomalies:s.phenomena.map(e=>({id:e.id,name:anomalies[e.kind].name,grade:anomalies[e.kind].grade+1}))};}});
 register({name:'issue_fleet_order',description:'Complete a travel, survey, refuel or pause-toggle command in the current campaign using the same saved game rules as the visible controls. Travel starts the game clock and costs fuel as days pass.',inputSchema:{type:'object',properties:{action:{type:'string',enum:['travel','reroute','survey','refuel','pause']},planetId:{type:'integer',minimum:0,maximum:191}},required:['action'],additionalProperties:false},annotations:{readOnlyHint:false,untrustedContentHint:false},execute:async(input)=>{if(!input||typeof input!=='object')throw Error('Expected an order object');const a=input as Record<string,unknown>;if(!['travel','reroute','survey','refuel','pause'].includes(String(a.action))||Object.keys(a).some(k=>!['action','planetId'].includes(k)))throw Error('Invalid fleet order');if((a.action==='travel'||a.action==='reroute'||a.planetId!==undefined)&&(!Number.isInteger(a.planetId)||Number(a.planetId)<0||Number(a.planetId)>191))throw Error('Travel needs a valid planetId');const ok=await run({type:String(a.action),...(a.action==='travel'||a.action==='reroute'?{target:Number(a.planetId)}:{})});if(!ok)throw Error('Order could not be completed; check the visible game notification');if(a.action==='travel'||a.action==='reroute')selectDestination(Number(a.planetId));await new Promise<void>(r=>requestAnimationFrame(()=>r()));const s=current.current!.state;return{completed:true,day:s.day,paused:s.paused,location:s.planet,journey:s.journey,fuel:s.fuel};}});
 return()=>life.abort();},[run,selectDestination]);
 if(!data)return <Localise><main className="loading-screen"><LanguagePicker/><div className="wordmark"><Orbit size={25}/> Chronica Divina</div><h1>신성 연대기</h1><p>{error||'저장된 원정과 은하 지도를 불러오는 중입니다.'}</p>{error?<div className="reconnect-actions"><Btn disabled={connecting} onClick={reconnect}><RefreshCw size={16}/>{connecting?'연결 중…':'다시 연결'}</Btn><a className="reload-link" href={multiplayerRoom?'/pvp/galaxy?room='+multiplayerRoom:mode==='sandbox'?'/?mode=sandbox':'/'} target="_top">페이지 다시 열기</a></div>:<div className="loading-bars"><Skeleton className="h-3 w-full"/><Skeleton className="h-3 w-3/4"/></div>}<Toaster theme="dark"/></main></Localise>;
 const s=data.state,income=dailyYield(s),fraction=s.paused?0:Math.max(0,Math.min(.999,(clock-s.lastAt)/DAY_MS)),count=colonyCount(s),next=ranks[s.rank+1];
 const views=[{key:'galaxy',name:'은하도',Icon:Orbit},{key:'planet',name:'행성 표면',Icon:Globe2},{key:'trade',name:'교역소',Icon:ShoppingBag},{key:'fleet',name:'함대·인재',Icon:Rocket},{key:'empire',name:'제국·외교',Icon:Crown},{key:'science',name:'이상·연구',Icon:FlaskConical},{key:'mega',name:'거대구조물',Icon:Globe2}];
 return <PreserveNames names={[s.name,...s.fleets.map(f=>f.name),...(s.factions??[]).map(f=>f.name)].filter(n=>!isGeneratedNationName(n)&&!isGeneratedFleetName(n))}><Localise><main className="game-app"><header className="topbar"><button className="brand" onClick={()=>setTab('galaxy')} aria-label="신성 연대기 은하도로"><Orbit size={30}/><span><b>신성 연대기</b><small>Chronica Divina</small></span></button><div className="resource-bar">{[{key:'credits' as const,name:'크레딧',Icon:Coins},{key:'alloy' as const,name:'합금',Icon:Gem},{key:'science' as const,name:'연구',Icon:FlaskConical},{key:'influence' as const,name:'영향력',Icon:Sparkles}].map(r=><div key={r.key} className={`resource resource-${r.key}`} title={`${r.name} · 하루 ${income[r.key]} 생산`}><r.Icon size={18}/><div><span>{r.name}</span><b>{num(s[r.key])}</b></div><small>{income[r.key]>=0?'+':''}{income[r.key]}<i>/일</i></small></div>)}</div><LanguagePicker/><SoundControl locale={soundLocale} fx={false}/><button className="help-button" aria-label="게임 안내" onClick={()=>setHelp(true)}><CircleHelp size={21}/></button></header>
 {<PortableDownload blocked={busy||connecting} enabled={!s.multiplayer} mode={s.sandbox?'sandbox':'player'}/>}<div className={`account-mode-bar ${s.sandbox?"sandbox-active":""}`}><span>{s.multiplayer?"공유 은하 원정":s.sandbox?"샌드박스 · 독립 저장":"일반 플레이 · 이 기기에 저장"} · Lv.{accountLevel(s)}</span><a className="pvp-entry" href="/pvp">멀티플레이</a>{data.developer&&<a href={s.sandbox?"/?mode=player":"/?mode=sandbox"}>{s.sandbox?"일반 플레이로 전환":"개발자 샌드박스로 전환"}</a>}</div><SandboxSovereignty key={s.activeRealm} s={s} run={run} busy={busy}/><DeveloperConsole key={`developer:${s.emigrations}:${s.activeRealm}`} s={s} run={run} busy={busy}/><VoyageConsole s={s} fraction={fraction} go={setTab}/><PermissionNotices key={`permissions:${s.emigrations}:${s.activeRealm}`} s={s} prompt={permissionPrompt}/>{s.surface?.operation&&<div className="ground-operation-banner" role="status"><span><b>행성 섹터전</b> · {galaxyOf(data?.state).planets[s.surface.operation.planet].name} · {s.surface.operation.battle.mode==='manual'?'수동 · 은하 시간 정지':'자동 · 2일마다 진행'} · R{s.surface.operation.battle.round}/36</span><Btn kind="secondary" onClick={()=>{setSelected(s.surface!.operation!.planet);setSurfaceFocus(n=>n+1);setTab('planet');}}>전황 보기</Btn></div>}
 {s.multiplayer&&s.outcome==='lost'&&<div className="connection-error" role="alert">세력이 소멸했습니다. 대기실로 돌아가 새 원정을 시작하세요.<a href={'/pvp?room='+s.multiplayer.room}>멀티플레이 대기실로</a></div>}
 <SectorRebellionAlerts s={s} open={p=>{setSelected(p);setSurfaceFocus(n=>n+1);setTab('planet');}}/>
 <Tabs key={`${s.emigrations}:${s.activeRealm}`} value={tab} onValueChange={setTab} className="game-tabs"><div className="commandbar"><TabsList className="main-tabs" aria-label="게임 화면">{views.map(({key,name,Icon})=><TabsTrigger key={key} value={key}><Icon size={17}/><span>{name}</span>{key==='science'&&s.phenomena.length>0&&<b className="tab-count">{s.phenomena.length}</b>}</TabsTrigger>)}</TabsList><div className="time-control"><div><b>{2200+Math.floor(s.day/360)}년 <span>D+{String(s.day%360).padStart(3,'0')}</span></b><small>{s.paused?'시간 정지':'실시간 · 10초 / 1일'}</small></div><button disabled={busy||!!s.multiplayer||s.surface?.operation?.battle.mode==='manual'} onClick={()=>run({type:'pause'})} aria-label={s.paused?'시간 진행':'시간 정지'} title={s.paused?'시간 진행':'시간 정지'}>{s.paused?<Play size={18}/>:<Pause size={18}/>}</button></div></div>
 {error&&<div className="connection-error" role="alert"><TriangleAlert size={18}/>{error}<button disabled={connecting} onClick={reconnect}>{connecting?'연결 중…':'다시 연결'}</button></div>}
 <TabsContent value="galaxy"><Galaxy key={s.galaxy?.seed??"legacy"} s={s} run={run} busy={busy} selected={selected} setSelected={setSelected} fraction={fraction} go={setTab}/><div className="galaxy-bottom"><Panel title={<><Flag size={16}/> 원정 목표</>} className="mission-panel"><div className="mission-content"><div><h3>{next?`${next.name}로 도약`:'은하 제국 수립'}</h3><p>{next?`지배 행성 ${next.planets}곳${next.systems?`, 완전 지배 성계 ${next.systems}곳`:''}을 확보하세요.`:'남은 행성을 통합하고 은하의 위협에 대응하세요.'}</p></div><div className="mission-progress"><Bar label="행성 지배권" value={next?Math.min(count,next.planets):count} max={next?.planets||192}/></div><Btn kind="secondary" onClick={()=>setTab('empire')}>제국 관리 <ChevronRight size={16}/></Btn></div></Panel><FleetSummary s={s} onOpen={()=>setTab('fleet')}/></div></TabsContent>
 <TabsContent value="planet"><Colony key={surfaceFocus} surfaceFocus={surfaceFocus} s={s} run={run} busy={busy} selected={selected} setSelected={setSelected} go={setTab} fraction={fraction}/></TabsContent>
 <TabsContent value="trade"><Trade s={s} run={run} busy={busy} selectDestination={selectDestination}/></TabsContent>
 <TabsContent value="fleet"><Fleet s={s} run={run} busy={busy} selectDestination={selectDestination} fraction={fraction}/></TabsContent>
 <TabsContent value="empire"><Empire key={`${s.activeRealm}:${s.government}`} s={s} run={run} busy={busy} confirm={setConfirm} selectDestination={selectDestination}/></TabsContent>
 <TabsContent value="science"><Science s={s} run={run} busy={busy} confirm={setConfirm} selectDestination={selectDestination}/></TabsContent>
 {<TabsContent value="mega"><Megastructures s={s} run={run} busy={busy} fraction={fraction}/></TabsContent>}
 </Tabs>
 <section className="activity-log"><div className="activity-heading"><span>함교 기록</span><small>{busy?'명령 저장 중':error?'연결 확인 필요':s.sandbox?'개발자 기록 자동 저장됨':'일반 플레이 자동 저장됨'}</small></div><div className="log-lines">{s.log.slice(0,4).map((l,i)=><p key={`${i}-${l.day}-${l.text}`} className={`log-${l.kind}`}><time>D+{l.day}</time><span>{l.text}</span></p>)}</div></section>
 <CrisisPanel s={s} run={run} busy={busy}/><footer className="game-footer">{!s.multiplayer&&<ResetProgress s={s} run={run} busy={busy}/>}<span>{s.multiplayer?'공유 은하 원정':'신성 연대기 · 싱글 플레이 원정'}</span><button onClick={()=>setHelp(true)}>항해 지침</button><button className="exodus-button" onClick={()=>s.multiplayer?window.location.assign('/pvp?room='+s.multiplayer.room):setNewGame(true)}>{s.multiplayer?'멀티플레이 대기실로':'은하 탈출 이민 · 새 원정'}</button></footer>
 {!s.multiplayer&&<><OutcomePrompt s={s} run={run} busy={busy} newGame={newGame} onEmigrate={()=>setNewGame(true)}/><Creation sandbox={s.sandbox} open={!s.started||newGame} allowClose={s.started} onClose={()=>setNewGame(false)} busy={busy} reset={s.started} run={run}/></>}
 <Dialog open={help} onOpenChange={setHelp}><DialogContent className="help-dialog"><DialogHeader><DialogTitle>성해 항해 지침</DialogTitle><DialogDescription>교역에서 시작해 은하를 지배하는 순서</DialogDescription></DialogHeader><div className="help-copy">{s.multiplayer&&<p className="notice">공유 은하에서는 시간이 모든 참가자에게 함께 흐르며 개인이 정지할 수 없습니다. 각 세력은 자기 국가만 지휘합니다. 대기실에서 나가면 AI가 지휘를 이어받습니다.</p>}<ol><li><b>탐사와 교역</b><p>은하도에서 아레스를 선택해 출항하세요. 함대 화면에서 잿빛 해적을 토벌한 뒤 싣고 온 식량을 판매할 수 있습니다. 성계 탐사는 행성 3곳을 함께 조사하며 연료 5를 사용합니다.</p></li><li><b>행성 지배권</b><p>독립 행성은 탐사 후 개발에 3회 투자하고 지배권 확보를 누릅니다. 외국 행성은 교역협정·호감도·5회 투자가 필요합니다. 지배 행성에서는 우주항, 연구단지, 주조소와 방어망을 건설할 수 있습니다.</p></li><li><b>함대와 전쟁</b><p>성간 추진 연구부터 시작하면 초계함과 대형 무역선이 열립니다. 적의 약점에 맞는 무장을 사용하세요. 선체가 파괴되면 수도로 긴급 귀환하고 크레딧 10%와 화물 절반을 잃습니다. 함대는 10개까지, 각 함대는 10척까지 편성합니다. 대기 함대는 자원 수집에 파견할 수 있습니다. 행성 라운지에서 항해사와 참모를 고용하고 배치하세요.</p></li><li><b>국가의 성장</b><p>지배 행성 3곳에서 행성 국가, 9곳·2성계에서 성계 연합, 18곳·4성계에서 성간 제국, 96곳·18성계에서 은하 제국을 선포합니다. 통치 체제는 10종이며 인간만 모두 선택할 수 있습니다. 다른 종족은 고유 선택 제한이 적용됩니다. 모든 상대가 소멸하면 승리하며 은하 탈출 이민으로 새 판을 시작하거나 그대로 통치할 수 있습니다.</p></li><li><b>시간과 저장</b><p>실시간 10초가 게임의 1일입니다. 이동 중 매일 연료 1을 사용하고, 행성 생산·연구·경쟁 세력도 진행됩니다. 일시정지는 이 모든 시간을 멈춥니다. 접속하지 않은 동안은 최대 120일(20분)까지 진행을 반영합니다. 세력별 원정은 자동 저장됩니다.</p></li><li><b>이상현상과 슈퍼무기</b><p>하루에 한 번 총 7.95% 확률로 발생하며 큰 현상일수록 희귀합니다. 조사로 해결하거나 봉쇄로 시간을 벌 수 있습니다. 항성 창·행성 조율기·차원 봉합기와 종족별 슈퍼무기를 운용할 수 있습니다. 유적 탐사는 행성의 유적 탐사국에서 진행합니다.</p></li></ol><p className="reference-note">신성 연대기 소설 시리즈를 바탕으로 한 게임이다. 소설에 없는 진영과 설정은 다른 작품에서 모티브를 얻어 독자적으로 구성했다.</p></div></DialogContent></Dialog>
 <AlertDialog open={!!confirm} onOpenChange={v=>{if(!v)setConfirm(null);}}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>{confirm?.title}</AlertDialogTitle><AlertDialogDescription>{confirm?.description}</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel>취소</AlertDialogCancel><AlertDialogAction onClick={()=>{if(confirm)void run(confirm.action);}}>실행</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog>
 <Toaster theme="dark" position="bottom-right" richColors closeButton/><SoundCaption locale={soundLocale}/>
 </main></Localise></PreserveNames>;
}
function Creation({sandbox,open,allowClose,onClose,busy,reset,run}:{sandbox:boolean;open:boolean;allowClose:boolean;onClose:()=>void;busy:boolean;reset:boolean;run:(a:Action)=>Promise<boolean>}){const [race,setRace]=useState('0'),[government,setGovernment]=useState('0'),[baseName,setBaseName]=useState('성해 원정단'),[customName,setCustomName]=useState<string|null>(null),[admiral,setAdmiral]=useState('0'),[resetConfirm,setResetConfirm]=useState(false),[opponents,setOpponents]=useState('8');const {locale}=useLanguage(),name=customName??localiseNationName(baseName,locale);const chooseRace=(v:string)=>{setRace(v);setGovernment(String(species[+v].governments[0]));const candidates=admiralCandidates(+v);setAdmiral(String(candidates[Math.floor(Math.random()*candidates.length)].id));setBaseName(foundingNationName(+v,Math.random()));setCustomName(null);};const start=async()=>{const ok=await run({type:reset?'emigrate':'start',locale,name,race:+race,government:+government,admiral:+admiral,confirm:reset,opponents:+opponents});if(ok){setResetConfirm(false);onClose();}};return <Localise><><Dialog open={open} onOpenChange={v=>{if(!v&&allowClose)onClose();}}><DialogContent className="creation-dialog" showCloseButton={allowClose} onEscapeKeyDown={e=>{if(!allowClose)e.preventDefault();}} onInteractOutside={e=>{if(!allowClose)e.preventDefault();}}><DialogHeader><LanguagePicker/><span className="section-kicker">A NEW CIVILIZATION</span><DialogTitle>{reset?'은하 탈출 이민':'문명 창설'}</DialogTitle><DialogDescription>종족·제독·출신 세력과 통치 체제를 선택합니다.</DialogDescription><a className="pvp-entry" href="/pvp">멀티플레이로 이동 · 혼자서도 AI와 대전</a></DialogHeader><div className="creation-layout"><div><RadioGroup className="race-grid" value={race} onValueChange={chooseRace} aria-label="종족 선택">{visibleSpecies(sandbox).map(r=>{const i=r.id;return <label key={r.name} className={`race-card ${+race===i?'selected':''}`} htmlFor={`race-${i}`}><Atlas type="race" index={i} label={r.name}/><div><RadioGroupItem id={`race-${i}`} value={String(i)}/><b>{r.name}</b></div></label>;})}</RadioGroup></div><aside className="creation-details"><span className="section-kicker">{species[+race].origin}</span><h2>{species[+race].name}</h2><p>{species[+race].desc}</p><div className="race-bonus">{species[+race].bonus}</div><p className="species-contact-rule">{speciesContactText(+race)}</p><label className="field-label">제독 선택</label><button className="text-button" onClick={()=>{const choices=admiralCandidates(+race);setAdmiral(String(choices[Math.floor(Math.random()*choices.length)].id));}}>지도자 무작위 생성 ↻</button><div className="admiral-choices">{admiralCandidates(+race).map(o=><button type="button" key={o.id} className={+admiral===o.id?"selected":""} aria-pressed={+admiral===o.id} onClick={()=>setAdmiral(String(o.id))}><Atlas type="crew" index={o.portrait} label={o.name}/><b>{o.name}</b><small>탐사 {admiralStats(o.id).exploration} · 지식 {admiralStats(o.id).knowledge}</small></button>)}</div><p className="micro">은하의 모양·성계·행성·시작 위치는 매번 무작위로 생성됩니다. 중심부부터 가장자리까지 모두 출발지가 될 수 있습니다.</p><label className="field-label" htmlFor="empire-name">문명 이름</label><input id="empire-name" maxLength={64} value={name} onChange={e=>setCustomName(e.target.value)} className="name-input"/><label className="field-label">통치 체제</label><Choice value={government} onChange={setGovernment} label="통치 체제 선택" options={species[+race].governments.map(i=>({value:String(i),label:governments[i].name}))}/><p className="government-desc">{governments[+government].desc}</p><div className="government-bonus">{governments[+government].bonus}</div><label className="field-label">상대 세력 수</label><Choice label="상대 세력 수" value={opponents} onChange={setOpponents} options={Array.from({length:10},(_,i)=>({value:String(i+1),label:`${i+1}개 세력`}))}/><p className="micro">상대 세력과 출발 위치는 매번 무작위로 생성됩니다. 종족은 중복되지 않으며 히든 종족은 상대 세력으로 등장하지 않습니다.</p><Btn disabled={busy||!name.trim()} onClick={()=>reset?setResetConfirm(true):start()}><Flag size={17}/> {busy?'원정 준비 중':'문명 창설 · 출항'}</Btn><p className="micro">{sandbox?'최대 레벨·자원·연구로 시작합니다.':`탐사정 · 6,500 Cr · 식량 ${startingFood(+race,+government)}단위로 시작합니다.`}</p></aside></div></DialogContent></Dialog><AlertDialog open={resetConfirm} onOpenChange={setResetConfirm}><AlertDialogContent><AlertDialogHeader><AlertDialogTitle>현재 은하를 떠날까요?</AlertDialogTitle><AlertDialogDescription>현재 은하의 영토·함대·연구를 떠나 선택한 문명과 상대 세력 수로 새 판을 시작합니다. 일반 플레이와 샌드박스의 다른 저장 슬롯은 유지됩니다. 이 원정 교체는 되돌릴 수 없습니다.</AlertDialogDescription></AlertDialogHeader><AlertDialogFooter><AlertDialogCancel>돌아가기</AlertDialogCancel><AlertDialogAction disabled={busy} onClick={()=>start()}>은하 탈출 · 새 원정 시작</AlertDialogAction></AlertDialogFooter></AlertDialogContent></AlertDialog></></Localise>}
