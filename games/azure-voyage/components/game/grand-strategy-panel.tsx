'use client';
import {useState,useRef,type ReactNode} from 'react';
import {Globe,Crown,Anchor,Landmark,Flag,ScrollText,Pause,Play,ChevronRight,LockKeyhole} from 'lucide-react';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {SeaLand} from './sea-land';
import type {Game,Action} from '@/lib/game';
import type {StrategyCommand} from '@/lib/grand-strategy-actions';
import {strategyRoles,strategyRoleNames,strategyPolicyNames,strategyTreatyNames,strategySubjectNames,strategyColonyNames,strategyMissionNames,strategyIntensities,strategyProposalNames,warMissionNames,canRule,PLAYER_STATE} from '@/lib/grand-strategy-state';
import {strategyMissionProgress} from '@/lib/grand-strategy';
import {strategyCosts,developmentCost,FULL_TREASURY,WEEKLY_GIFT,giftLeft,worksRevenue,outpostRevenue,outpostUpkeep,COMPANY_LICENCE,officeCosts,officeLevel,officeVolumes} from '@/lib/strategy-costs';
import {nextWeeklyReset} from '@/lib/weekly-reset';
import {useSeaClock} from './diplomacy';
import {strategyRelation,strategyWar,strategyPriceFactor,strategySupplyFactor,strategyEntryRestriction,strategyPass} from '@/lib/grand-strategy-effects';
import {warMissionOffers,routeDanger} from '@/lib/strategy-missions';
import {alliesOf} from '@/lib/strategy-wars';
import {fleetLockReason} from '@/lib/fleet-availability';
import {marketGoods,goods,products,culturalTradeBan} from '@/lib/commodities';
import {protectedAssaultPorts,isProtectedAssaultPort,protectedAssaultReason,ports} from '@/lib/world';

import {strategyChoices,colonyStep,independenceIssue,strategyBusyReason,leavingSummary,previousOffice} from '@/lib/strategy-guidance';
import {strategyLabels} from './strategy-labels';
import {PortFinder} from './port-finder';
import {NumberInput} from '@/components/ui/number-input';
import {crewCount,goodsRestriction} from '@/lib/economy';
import {hullHP,vessel} from '@/lib/fleets';
import {minimumCrew} from '@/lib/ships';

const sections=[['world','국가 현황',Globe],['diplomacy','외교·전쟁',Flag],['territory','지역 경제',Landmark],['colony','해외 거점',Anchor],['company','무역회사',Crown],['mission','국가 임무',ScrollText]] as const;
const treatyTerms={white:'무조건 평화',reparations:'전쟁 배상금',access:'항구 사용권',trade:'무역 특권',cession:'영토 할양',protectorate:'보호국',tributary:'조공국',vassal:'속국'} as const;
const ledgerKinds={buy:'매입',sell:'매각',cost:'보급·유지비',loss:'운송 손실',deposit:'공동 창고'};
type Role = typeof strategyRoles[number];
type Props = {
 s: Game;
 act: (a:Action)=>Promise<boolean|undefined>;
 disabled: boolean;
 pending?: boolean;
 ready?: boolean;
 serverOffset?: number;
 onMap?: ()=>void;
 onFleet?: ()=>void;
};
export function GrandStrategyPanel({s,act,disabled,pending=false,ready=true,serverOffset=0,onMap,onFleet}:Props){
 const {t,m,f,n,number:fmt,locale}=useUiLocale();
 const l=strategyLabels(locale);
 const officeRef=useRef<HTMLDivElement>(null);
 const [section,setSection]=useState('world');
 const [draft,setDraft]=useState<{nation:string;role:Role;port:number;back?:boolean}|null>(null);
 const [partner,setPartner]=useState('');
 const [target,setTarget]=useState(s.port);
 const [outpost,setOutpost]=useState(s.port);
 const [region,setRegion]=useState('전체');
 const [giving,setGiving]=useState(false),[gift,setGift]=useState(1000000),now=useSeaClock(serverOffset,30000);
 const [capital,setCapital]=useState(100000),[funds,setFunds]=useState(1000000);
 const [terms,setTerms]=useState<keyof typeof treatyTerms>('white');
 const [fleet,setFleet]=useState('fleet-2');
 const [from,setFrom]=useState(s.port),[to,setTo]=useState(1);
 const locked=(port:number,i:number)=>goodsRestriction({...s,port},i);
 const firstGood=(port:number)=>{const list=marketGoods(ports[port]).filter(i=>!products[i].sandboxOnly);return list.find(i=>!locked(port,i))??list[0]??-1;};
 const [good,setGood]=useState(()=>firstGood(s.port));
 const send=(command:StrategyCommand)=>act({type:'strategy',strategy:command});
 const g=s.grandStrategy;
 const busy=strategyBusyReason(!!s.raid,!!s.siege,pending,ready,disabled);
 const notice=busy && <p className="strategy-hint" role="status">{l(busy)}</p>;
 if(!g)return <section className="strategy-intro">
  <Globe size={52}/><h1>{t('항해에서 국가로')}</h1><p>{l('intro')}</p>
  {notice}<button className="gold" disabled={!!busy} onClick={()=>send({kind:'enable'})}>{t('국가 대전략 시작')}<ChevronRight size={17}/></button>
 </section>;
 const own=g.commission.nation, home=g.nations.find(x=>x.id===own)!;
 const rank=strategyRoles.indexOf(g.commission.role), isSovereign=g.commission.role==='sovereign';
 const established=g.nations.some(x=>x.id===PLAYER_STATE);
 const current={nation:own,role:g.commission.role,port:g.commission.port??-1};
 const edit=draft??current;
 const {visitedPorts,overseas,governorPorts,governorPort,others,counterpart:selected}=strategyChoices(g,s.visited,edit.nation,edit.port,partner);
 const territories=Object.values(g.territories);
 const territory=g.territories[target]??territories[0];
 const relation=strategyRelation(g,own,selected.id), war=strategyWar(g,own,selected.id);
 const localPorts=territories.filter(x=>region==='전체'||x.region===region);
 const freeFleets=s.fleets.filter(x=>x.id!==s.activeFleet&&x.ships.length&&!fleetLockReason(s,x));
 const protectedTarget=isProtectedAssaultPort(territory.port);
 const portOptions=(ids=territories,military=false)=>ids.map(x=><option key={x.port} value={x.port} disabled={military&&isProtectedAssaultPort(x.port)}>{n(ports[x.port].name)} · {t(x.owner)}</option>);
 const color=(owner:string)=>`hsl(${(g.nations.findIndex(x=>x.id===owner)*47)%360} 60% 65%)`;
 const need=(what:string)=>`${l('need')} · ${what}`;
 const required=(r:Role)=>rank<strategyRoles.indexOf(r)?(r==='sovereign'?need(t(strategyRoleNames[r])):l('minimum')+' · '+t(strategyRoleNames[r])):'';
 const money=(amount:number,amountHeld=home.treasury,account='국고')=>amountHeld<amount?need(`${t(account)} ${fmt(amountHeld)} / ${fmt(amount)} D`):'';
 const minister=required('minister'),charter=required('charter'),admiral=required('admiral'),sovereign=required('sovereign');
 const switchTo=(role:Role,nation=own,port=-1,back=false)=>{
  setDraft({nation,role,port,back});
  if(!draft)requestAnimationFrame(()=>officeRef.current?.scrollIntoView({block:'nearest'}));
 };
 const apply=async(command:StrategyCommand)=>{
  if(!(await send(command)))return;
  if(command.kind==='appoint'||command.kind==='return'||command.kind==='independence')setDraft(null);
  if(command.kind==='donate')setGiving(false);
 };
 // A locked order remains reachable by keyboard and touch. Its event handler
 // can only reveal the condition, never dispatch a command.
 const order=(label:ReactNode,command:StrategyCommand,reason='',style='',key:string=command.kind)=>(
  <button type="button" key={key} className={style+' strategy-order'} disabled={!!busy}
   aria-disabled={!!reason||!!busy} title={busy?l(busy):reason||undefined} aria-description={busy?l(busy):reason||undefined}
   onClick={e=>{if(busy)return;if(reason){e.currentTarget.focus();return;}void apply(command);}}>
   <span>{reason&&<LockKeyhole aria-hidden="true" size={13}/>} {label}</span>
   {reason&&<span aria-hidden="true" className="strategy-why">{reason}</span>}
  </button>
 );
 const officeMissing=edit.role==='governor'&&!governorPort;
 const scopeLost=edit.role==='governor'&&edit.port>=0&&governorPort?.port!==edit.port;
 // A post that was demoted and rebuilt needs its governor again, so that office is not "unchanged".
 const seated=g.colonies.some(c=>c.port===current.port&&c.nation===own&&c.governor);
 const unchanged=edit.nation===own&&edit.role===current.role&&(edit.role!=='governor'||governorPort?.port===current.port&&seated);
 const last=previousOffice(g);
 const moving=edit.nation!==own;
 const leaving=leavingSummary(g);
 const command:StrategyCommand={
  ...(draft?.back?{kind:'return' as const}:{kind:'appoint' as const,nation:edit.nation,role:edit.role}),
  ...(edit.role==='governor'&&governorPort?{port:governorPort.port}:{}),...(moving?{month:g.month}:{})};
 const roleSummary={
  merchant:['국가 임무'],privateer:['국가 임무','사략 제독'],charter:['해외 거점','무역회사'],
  admiral:['육군','해군','해상 봉쇄'],governor:['총독 관할 거점','지역 경제'],
  minister:['국가 정책과 군비','국가 간 외교','해외 거점','무역회사'],
  sovereign:['선전포고','전쟁과 평화협정']
 }[edit.role];
 const appointment=<div className="strategy-office" ref={officeRef}>
  <div className="strategy-actions">
   <button type="button" aria-expanded={!!draft} onClick={()=>setDraft(draft?null:current)}>{draft?l('cancel'):l('change')}</button>
   {!draft&&rank<5&&<button className="gold" onClick={()=>switchTo('minister')}>{l('start')}</button>}
   {!draft&&established&&!(isSovereign&&own===PLAYER_STATE)&&<button onClick={()=>switchTo('sovereign',PLAYER_STATE)}>{t('독립국 통치로 복귀')}</button>}
   {!draft&&g.ruler&&!(isSovereign&&own===g.ruler)&&<button onClick={()=>switchTo('sovereign',g.ruler)}>{l('resume')} · {t(g.ruler)}</button>}
   {!draft&&last&&<button className="strategy-back" onClick={()=>switchTo(last.role,last.nation,last.port??-1,true)}>{l('back')} · {t(last.nation)} · {t(strategyRoleNames[last.role])}{last.role==='governor'&&last.port!==null&&<> · {n(ports[last.port].name)}</>}</button>}
  </div>
  {draft&&<article className="strategy-card">
   <h2>{t('국가 임명장')}</h2>
   <div className="strategy-form">
    <label>{t('임명 국가')}<select value={edit.nation} onChange={e=>switchTo(edit.role==='sovereign'?'minister':edit.role,e.target.value)}>
     {g.nations.map(x=><option key={x.id} value={x.id}>{t(x.id)}</option>)}
    </select></label>
    <label>{t('임명 직책')}<select value={edit.role} onChange={e=>switchTo(e.target.value as Role,edit.nation,edit.port)}>
     {strategyRoles.filter(x=>x!=='sovereign'||canRule(g,edit.nation)).map(x=><option value={x} key={x}>{t(strategyRoleNames[x])}</option>)}
    </select></label>
   </div>
   {edit.role==='governor'&&<label>{t('총독 관할 거점')}
    <select disabled={officeMissing} value={scopeLost?'':governorPort?.port??''} onChange={e=>switchTo('governor',edit.nation,Number(e.target.value),draft.back)}>
     {officeMissing?<option value="">{t('교역 거점')} · 0</option>:scopeLost&&<option value="" disabled>{t('항구 선택')}</option>}{portOptions(governorPorts)}
    </select></label>}
   <div role="status" className="strategy-preview">
    {unchanged?l('same'):<>{t(own)} · {t(strategyRoleNames[current.role])} → {t(edit.nation)} · {t(strategyRoleNames[edit.role])}
    {edit.role==='governor'&&governorPort&&!scopeLost&&<> · {n(ports[governorPort.port].name)}</>}</>}
    {!unchanged&&<p>{l('unlock')} · {roleSummary.map(label=>t(label)).join(' · ')}</p>}
    {edit.role==='governor'&&governorPort&&<p>{l('localOnly')}</p>}
    {!unchanged&&!moving&&<p>{l('free')}</p>}
    {draft.back&&<p>{l('backNote')}</p>}
    {moving&&<div className="strategy-leaving">
     <b>{l('leaving')} · {t(own)}</b>
     <ul>
      <li>{l('openMissions')} · {leaving.missions?fmt(leaving.missions):l('nothing')}</li>
      {leaving.leases.length?leaving.leases.map(x=><li key={x.port}>{l('lease')} · {n(ports[x.port].name)} · {x.months} {l('months')}</li>):<li>{l('lease')} · {l('nothing')}</li>}
      <li>{l('wars')} · {leaving.opponents.length?leaving.opponents.map(x=>t(x)).join(', '):l('nothing')}</li>
     </ul>
     <p>{l('switchNation')}</p>
    </div>}
    {isSovereign&&edit.role!=='sovereign'&&<p>{l('leave')}</p>}
   </div>
   {draft.back&&last?.issue==='authority'?<p className="strategy-warning" role="alert">{l('backAuthority')}</p>:officeMissing?<><p className="strategy-warning">{l('noOffice')}</p>
    <p>{l('path')}</p><ol className="strategy-stages">{strategyColonyNames.slice(0,4).map((label,i)=><li key={label}>{i+1}. {t(label)}</li>)}</ol>
    <div className="strategy-actions">
     <button onClick={()=>switchTo('minister',edit.nation)}>{l('start')}</button>
     {edit.nation===own&&<button onClick={()=>{setDraft(null);setSection('colony');}}>{t('해외 거점')}</button>}
    </div></>:scopeLost?<p className="strategy-warning">{draft.back?l('backPost'):t('항구 선택')}</p>:!unchanged&&order(draft.back?l('back'):t('임명장 적용'),command,'','gold')}
  </article>}
 </div>;
 const diplomacyBlock=minister||(war?l('war'):home.subject==='vassal'||selected.subject==='vassal'?l('subject'):'');
 const diplomacyReason=(action:'improve'|'access'|'trade'|'alliance'|'cancel')=>{
  if(diplomacyBlock)return diplomacyBlock;
  if(action==='cancel')return !relation||relation.treaty==='none'?t(strategyTreatyNames.none):'';
  if(action==='improve')return relation?.value===100?l('limit'):money(strategyCosts.improve);
  if(relation?.treaty===action)return l('active');
  const threshold={access:20,trade:40,alliance:60}[action];
  return (relation?.value??0)<threshold?need(l('relation')+' ≥ '+threshold):money(strategyCosts.treaty);
 };
 const targetRelation=strategyRelation(g,own,territory.owner);
 const targetWar=strategyWar(g,own,territory.owner);
 const warReason=sovereign||(protectedTarget?t(protectedAssaultReason):territory.owner===own?l('foreign'):targetWar?l('war'):
  home.overlord?l('subject'):targetRelation?.treaty==='alliance'?t('협정 해지'):
  (targetRelation?.truceUntil??0)>g.month?f('휴전 종료: {0}개월',[targetRelation?.truceUntil]):
  g.wars.length>=8?l('limit')+' · 8':money(strategyCosts.war));
 const administered=g.colonies.some(c=>c.port===territory.port&&c.nation===own&&c.stage>=3&&c.governor);
 const adminReason=required('governor')||(current.role==='governor'&&current.port!==territory.port?
  need(t('총독 관할 거점')):territory.owner!==own&&!administered?l('admin'):'');
 const removing=territory.blockade===own;
 const blockadeReason=admiral||(protectedTarget?t(protectedAssaultReason):!targetWar?l('warOnly'):
  home.navy<20?need(t('해군')+' ≥ 20'):removing?'':territories.filter(x=>x.blockade===own).length>=Math.floor(home.navy/20)?l('limit')+' · '+Math.floor(home.navy/20):money(strategyCosts.blockade));
 const outpostChoices=territories.map(x=>({port:x.port,owner:x.owner,...(x.owner===own?{note:l('findOwn'),pick:()=>{setTarget(x.port);setSection('territory');}}:
  s.visited.includes(x.port)?{pick:()=>setOutpost(x.port)}:{note:l('findVisit')})}));
 const pick=overseas.find(x=>x.port===outpost)??(outpost!==-1&&overseas.length===1?overseas[0]:undefined);
 const emptyReason=overseas.length?'':(visitedPorts.length?l('local')+' ':'')+l('visit');
 const colonyBlock=(port:number)=>{
  const place=g.territories[port],c=g.colonies.find(x=>x.port===port);
  return (c&&c.nation!==own?l('occupied'):'')||charter||
   (!s.visited.includes(port)?l('visit'):place.owner===own?l('foreign'):strategyWar(g,own,place.owner)?l('war'):
   place.unrest>=90?t('불만')+' ≥ 90':!c&&g.colonies.length>=8?l('limit')+' · 8':'');
 };
 const advanceReason=(port:number)=>{
  const c=g.colonies.find(x=>x.port===port);
  const step=colonyStep(c,strategyRelation(g,own,g.territories[port].owner));
  return colonyBlock(port)||({
   '':'',maximum:l('limit'),access:need(l('relation')+' ≥ 20 · '+t(strategyTreatyNames.access)),
   governor:t('이 거점의 총독 취임'),supplies:need(l('supply')+' ≥ 30'),unrest:need(l('unrest')+' < 30')
  }[step.issue])||money(step.cost);
 };
 const colonyprompt=emptyReason||charter||(!pick?t('항구 선택'):g.colonies.some(c=>c.port===pick.port)?'':advanceReason(pick.port));
 // World news, and what each item touches: the player's nation, a company route, or the ship's own port.
 const news=g.events.filter(e=>e.kind&&e.kind!=='proposal').slice(0,10);
 const ownersOf=(ids:number[])=>new Set(ids.map(p=>g.territories[p]?.owner).filter(Boolean));
 const routeOwners=ownersOf(g.companies.flatMap(c=>[c.from,c.to])),hereOwners=ownersOf([s.port,...(s.voyage?[s.voyage.to]:[])]);
 const hits=(e:typeof news[number])=>{
  const sides=[e.a,e.b].filter((x):x is string=>!!x);
  return [sides.includes(own)&&'hitOwn',sides.some(x=>routeOwners.has(x))&&'hitCompany',sides.some(x=>hereOwners.has(x))&&'hitPort'].filter((x):x is 'hitOwn'|'hitCompany'|'hitPort'=>!!x);
 };
 const shortages=territories.filter(x=>strategyPriceFactor(s,x.port)>=1.12&&!strategyEntryRestriction(s,x.port)).sort((a,b)=>strategyPriceFactor(s,b.port)-strategyPriceFactor(s,a.port)).slice(0,4);
 const offers=(g.proposals??[]).filter(p=>p.to===own&&p.expires>g.month);
 const warWork=warMissionOffers(s,g),warOpen=(g.warMissions??[]).filter(x=>x.nation===own);
 const danger=routeDanger(g,from,to),risky=from!==to&&(danger.war.length||danger.tense.length||danger.blockade.length);
 const missionText={supply:l('doSupply'),runner:l('doRunner'),escort:l('doEscort')};
 const activeFleet=freeFleets.find(x=>x.id===fleet);
 const buyAt=(port:number)=>{setFrom(port);setGood(firstGood(port));};
 const companyReason=()=>{
  if(charter)return charter;
  if(g.companies.length>=4)return l('limit')+' · 4';
  if(!activeFleet)return freeFleets.length?t('함대 선택'):t('함대 화면에서 직접 지휘하지 않는 대기 함대를 편성하세요.');
  if(from===to)return l('different');
  if(!g.territories[from]||!g.territories[to])return t('항구 선택');
  if(!marketGoods(ports[from]).includes(good)||products[good]?.sandboxOnly)return need(t('교역품'));
  const blocked=locked(from,good)||culturalTradeBan(ports[to],good)||strategyEntryRestriction(s,from)||strategyEntryRestriction(s,to);
  if(blocked)return t(blocked);
  if(activeFleet.ships.some(id=>hullHP(s,id)<vessel(s,id).hp*.3||crewCount(s,id)<minimumCrew(vessel(s,id))))return l('repair');
  if(capital<1)return need('1 D');
  if(capital>1e8)return l('limit')+` · ${fmt(1e8)} D`;
  return money(capital+COMPANY_LICENCE,s.gold,'개인 자금');
 };
 const left=giftLeft(g,now);
 const fundsReason=funds<1?need('1 D'):funds>1e8?l('limit')+` · ${fmt(1e8)} D`:'';
 const missionReason=(key:string)=>g.missions.some(x=>x.nation===own&&x.kind===key&&!x.claimed&&x.expires>g.month)?l('active'):
   g.missions.filter(x=>!x.claimed&&x.expires>g.month).length>=12?l('limit')+' · 12':'';
 const hint=section==='world'&&rank<5&&!draft?l('intro'):section==='diplomacy'?diplomacyBlock:
  section==='territory'?adminReason:section==='company'?companyReason():section==='colony'?colonyprompt:'';
 return <section className="strategy-panel" aria-label={t('국가 대전략')}>
   <header className="strategy-heading">
   <div><h1>{t('국가 대전략')}</h1>
   <p>{m('{0} · {1}',[own,strategyRoleNames[g.commission.role]])}</p></div>
   <div className="strategy-clock"><strong>{m('전략 {0}개월',[g.month])}</strong><span>{t(g.paused?'국가 시간 정지':'5분 = 1개월')}</span><button disabled={!!busy} onClick={()=>send({kind:g.paused?'resume':'pause'})}>{g.paused?<Play size={14}/>:<Pause size={14}/>} {t(g.paused?'재개':'정지')}</button><button disabled={!!busy} onClick={()=>send({kind:'step',months:1})}>{t('1개월 결산')}</button><button disabled={!!busy} onClick={()=>send({kind:'step',months:3})}>{t('분기 결산')}</button></div></header>
  {notice}
  {appointment}
   <div className="strategy-metrics">
   <div><small>{t('국고')}</small><strong>{fmt(home.treasury)} D</strong><span>{m('수입 {0} / 유지비 {1}',[fmt(home.income),fmt(home.expense)])}</span><button type="button" className="strategy-give" aria-expanded={giving} aria-controls="strategy-donate" onClick={()=>setGiving(x=>!x)}>{l('donate')}</button></div>
   <div><small>{t('개인 자금')}</small><strong>{fmt(s.gold)} D</strong><span>{t('국고와 별도 장부')}</span></div>
   <div><small>{t('국가 군사력')}</small><strong>{m('육군 {0} · 해군 {1}',[home.army,home.navy])}</strong><span>{m('안정도 {0}',[home.stability])}</span></div>
   <div><small>{t('주권 영토')}</small><strong>{fmt(territories.filter(x=>x.owner===own).length)}</strong><span>{m('진행 중인 전쟁 {0}',[g.wars.filter(w=>w.a===own||w.b===own).length])}</span></div></div>
  {giving&&<article id="strategy-donate" className="strategy-card strategy-donate">
   <div className="strategy-card-title"><h2>{l('donate')}</h2><small>{t('개인 자금')} {fmt(s.gold)} D</small></div>
   <label>{l('donateAmount')}<NumberInput min={1} max={WEEKLY_GIFT} value={gift} onValueChange={setGift}/></label>
   <div className="strategy-actions">{[1000000,10000000].map(x=><button type="button" key={x} aria-pressed={gift===x} onClick={()=>setGift(x)}>{fmt(x)} D</button>)}<button type="button" disabled={!left} aria-pressed={left>0&&gift===left} onClick={()=>setGift(left)}>{l('donateAll')} · {fmt(left)} D</button></div>
   <p className="strategy-gift-left">{l('donateLeft')} <strong>{fmt(left)}</strong> / {fmt(WEEKLY_GIFT)} D · {l('donateReset')} {new Intl.DateTimeFormat(locale,{month:'short',day:'numeric',weekday:'short',hour:'2-digit',minute:'2-digit'}).format(nextWeeklyReset(now))}</p>
   <p>{t('국고')} {fmt(home.treasury)} → <strong>{fmt(home.treasury+gift)} D</strong></p>
   <small>{l('donateNote')}</small>
   {home.treasury+gift>FULL_TREASURY&&<small className="strategy-warning">{l('donateFull')} · {fmt(FULL_TREASURY)} D</small>}
   <div className="strategy-actions">{order(<>{l('donate')} · {fmt(gift)} D</>,{kind:'donate',amount:gift},gift<1?need('1 D'):gift>left?`${l('donateLeft')} · ${fmt(left)} D`:money(gift,s.gold,'개인 자금'),'gold')}
    <button type="button" onClick={()=>setGiving(false)}>{l('cancel')}</button></div>
  </article>}
  <nav className="strategy-nav" aria-label={t('국가 업무')}>{sections.map(([key,label,Icon])=><button key={key} aria-pressed={section===key} onClick={()=>setSection(key)}><Icon size={16}/>{t(label)}{key==='diplomacy'&&offers.length>0&&<span className="strategy-count" aria-label={`${l('offers')} ${offers.length}`}>{offers.length}</span>}</button>)}</nav>
  {!busy&&<div className="strategy-help-line">
   {hint&&<span role="status">{hint}</span>}
   <small>{l('blocked')}</small>
  </div>}
   {section==='world'&&<>
   <article className="strategy-card strategy-news">
    <div className="strategy-card-title"><h2>{l('news')}</h2>
     <label>{l('intensity')}<select value={g.intensity??'normal'} disabled={!!busy} onChange={e=>void send({kind:'intensity',level:e.target.value as typeof strategyIntensities[number]})}>{strategyIntensities.map(x=><option key={x} value={x}>{l(x)}</option>)}</select></label></div>
    <small>{l('intensityNote')}</small>
    {!news.length?<p className="strategy-empty">{l('newsEmpty')}</p>:<ul>{news.map((e,i)=>{const touched=hits(e);return <li key={`${e.month}-${i}`} data-kind={e.kind} data-hit={touched.length>0}>
     <small>{m('{0}개월',[e.month])}</small><span>{t(e.text)}</span>
     {touched.map(x=><b key={x}>{l(x)}</b>)}</li>;})}</ul>}
    {shortages.length>0&&<div><h3>{l('shortage')}</h3><div className="strategy-actions">{shortages.map(x=><button key={x.port} onClick={()=>{setTarget(x.port);setSection('territory');}}>{n(ports[x.port].name)} · ×{strategyPriceFactor(s,x.port).toFixed(2)}</button>)}</div></div>}
    {!!g.flows?.length&&<details><summary>{l('flows')} · {g.flows.length}</summary>{g.flows.map((x,i)=><p key={i}>{n(ports[x.from].name)} → {n(ports[x.to].name)} · {t('보급')} +{x.qty}</p>)}</details>}
   </article>
   <div className="strategy-map">
   <div className="strategy-card-title">
   <h2>{t('해양 세계의 정세')}</h2><small>{m('주요 AI 국가 {0} · 전체 정치체 {1}',[g.nations.filter(x=>x.active).length,g.nations.length])}</small></div>
   <svg viewBox="0 20 1000 420" role="img" aria-label={t('국가별 항구와 해상 봉쇄 지도')}><rect width="1000" height="500" fill="#102e3a"/><g opacity=".6"><SeaLand/></g>{territories.map(x=><g key={x.port} role="button" tabIndex={0} aria-label={f('{0} · {1}',[ports[x.port].name,x.owner])} onClick={()=>{setTarget(x.port);setSection('territory');}} onKeyDown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();setTarget(x.port);setSection('territory');}}}><circle cx={ports[x.port].x*10} cy={ports[x.port].y*5} r={x.owner===own?4:2.8} fill={color(x.owner)} stroke={x.blockade?'#ff6b64':x.controller?'#fff':'#122832'} strokeWidth={x.blockade?2:1}/><title>{f('{0} · {1}',[ports[x.port].name,x.owner])}</title></g>)}</svg>
   <p>{t('항구를 선택하면 영토 행정으로 이동합니다. 붉은 테두리는 봉쇄, 흰 테두리는 군사 점령입니다.')}</p></div>
   <article className="strategy-card">
   <h2>{t('국가 정책과 군비')}</h2>
   <p>{t(strategyPolicyNames[home.policy])}</p>
   <div className="strategy-actions">{Object.entries(strategyPolicyNames).map(([key,label])=>order(t(label),{kind:'policy',policy:key as typeof home.policy},minister||(home.policy===key?l('active'):money(strategyCosts.policy)),'',key))}</div>
   <p>{t('통상: 가격 안정·관세 인하 / 해군: 항해 위험 완화 / 보호무역: 관세 인상·외교 마찰')}</p><small>{t('정책 변경 5,000,000 D · 국고 지출')}</small>
   <div className="strategy-actions">{order(t('육군 +10 · 1,500,000 D'),{kind:'recruit',unit:'army'},admiral||(home.army>=100?l('limit'):money(strategyCosts.recruit)),'','army')}{order(t('해군 +10 · 1,500,000 D'),{kind:'recruit',unit:'navy'},admiral||(home.navy>=100?l('limit'):money(strategyCosts.recruit)),'','navy')}</div></article>
   <details className="strategy-help"><summary>{t('국가 대전략 진행 규칙')}</summary>
   <p>{m('공격과 봉쇄가 금지된 중심도시: {0}',[new Intl.ListFormat(locale).format(protectedAssaultPorts.map(id=>n(ports[id].name)))])}</p>
   <p>{t('항해 10초 = 1일을 유지합니다. 국가 시간은 30일마다 월간, 3개월마다 분기 결산합니다. 국가 시간을 정지해도 직접 항해와 교역은 가능합니다.')}</p>
   <p>{t('투자는 상업 영향력만 높입니다. 습격은 약탈, 군사 점령은 전시 통제이며 주권 이전은 평화협정의 영토 할양으로 확정합니다.')}</p>
   <p>{t('거점은 발견 → 탐사 → 교역권 → 교역 거점 → 자치 통치권 순으로 발전합니다. 현지국과 항구 사용권을 체결하고, 총독·보급·치안을 갖춘 뒤 동맹과 독립 협정으로 통치자가 됩니다.')}</p>
   <p>{t('개인 재산, 국가 국고, 회사 운전자금은 별도입니다. 국가 임무 보상, 국고 헌납, 회사 출자·인출만 명시적으로 장부 사이에서 이동합니다.')}</p>
   <p>{t('국가 시간의 한 번 갱신은 최대 3개월입니다. 더 오래 미접속한 시간은 건너뛰며 전쟁과 수익을 무제한 누적하지 않습니다.')}</p></details>
  </>}
   {section==='diplomacy'&&<>
   {offers.length>0&&<article className="strategy-card strategy-offers"><h2>{l('offers')}</h2>
    {offers.map(p=>{const enemy=g.wars.find(w=>w.id===p.war)?.a;return <div key={p.id} className="strategy-offer">
     <p><b>{t(p.from)}</b> · {t(strategyProposalNames[p.kind])}{enemy&&<> · {l('against')} {t(enemy)}</>}<br/><small>{l('answerBy')} · {m('{0}개월',[p.expires])}</small></p>
     <div className="strategy-actions">{order(l('accept'),{kind:'proposal',proposal:p.id,accept:true},minister,'gold','accept')}{order(l('decline'),{kind:'proposal',proposal:p.id,accept:false},minister,'','decline')}</div></div>;})}
    <small>{l('offerNote')}</small></article>}
   <p className="strategy-note">{l('reputation')}</p>
   <article className="strategy-card">
   <h2>{t('국가 간 외교')}</h2>
   <label>{t('외교 대상')}<select value={selected.id} onChange={e=>setPartner(e.target.value)}>{others.map(x=><option key={x.id} value={x.id}>{t(x.id)}</option>)}</select></label>
   <div className="strategy-statline"><span>{m('국가 관계 {0}',[relation?.value??0])}</span><span>{t(strategyTreatyNames[relation?.treaty??'none'])}</span><span>{t(strategySubjectNames[selected.subject])}{selected.overlord?` · ${t(selected.overlord)}`:''}</span><span>{m('휴전 종료: {0}개월',[relation?.truceUntil??0])}</span></div>
   <div className="strategy-actions">{(['improve','access','trade','alliance','cancel'] as const).map(key=>order(t(key==='improve'?'관계 개선 · 1,000,000 D':key==='cancel'?'협정 해지':strategyTreatyNames[key]),{kind:'diplomacy',nation:selected.id,treaty:key},diplomacyReason(key),'',key))}</div>
   <p>{t('관계 개선 +20. 항구 사용권은 관계 20, 무역 특권은 40, 동맹은 60 이상이 필요합니다. 협정 체결 비용은 국고 2,000,000 D입니다.')}</p></article>
   <article className="strategy-card">
   <h2>{t('선전포고')}</h2>
   <label>{t('목표 영토')}<select value={territory.port} onChange={e=>setTarget(Number(e.target.value))}>{portOptions(territories,true)}</select></label>{protectedTarget&&
   <p className="strategy-warning">{t(protectedAssaultReason)}</p>}
   {territory.owner!==own&&alliesOf(g,territory.owner).length>0&&<p className="strategy-warning">{l('allies')} {alliesOf(g,territory.owner).map(x=>t(x)).join(', ')}</p>}
   <details><summary>{t('국가 대전략 진행 규칙')}</summary><p>{l('courtRule')}</p>
   <p>{t('선전포고는 국고 3,000,000 D를 소비합니다. 동맹·휴전·종속 관계에서는 제한됩니다. 일반 해군 지휘관은 전쟁 중 봉쇄와 군사 지원만 명령할 수 있습니다.')}</p></details>
   {order(t('이 영토의 주권국에 선전포고'),{kind:'war',port:territory.port},warReason,'strategy-danger')}</article>
   <h2>{t('전쟁과 평화협정')}</h2>{!g.wars.length&&
   <p className="strategy-empty">{t('현재 전쟁이 없습니다.')}</p>}{g.wars.map(w=>{
   const opponent=w.a===own?w.b:w.a;
   const claims=territories.filter(x=>x.controller===own&&x.owner===opponent&&!isProtectedAssaultPort(x.port));
   const claim=claims.find(x=>x.port===target)??claims[0];
   const needed=terms==='white'?0:terms==='cession'||terms==='vassal'?60:30;
   const score=w.a===own?w.score:-w.score;
   const peaceReason=sovereign||(terms==='cession'&&!claim?t('직접 점령한 적국 영토만 할양받을 수 있습니다.'):
    needed&&score<needed?need(f('전쟁 점수 {0}',[needed])):
    ['protectorate','tributary','vassal'].includes(terms)&&(home.overlord||g.nations.find(x=>x.id===opponent)?.overlord)?l('subject'):'');
   return <article className="strategy-card" key={w.id}>
   <div className="strategy-card-title"><h3>{m('{0} · {1}',[w.a,w.b])}</h3><b>{m('전쟁 점수 {0}',[w.a===own?w.score:w.b===own?-w.score:w.score])}</b></div>
   <p>{w.target===null?m('영토 목표 없음 · 시작 {0}개월',[w.started]):m('전쟁 목표: {0} · 시작 {1}개월',[ports[w.target].name,w.started])}</p>
   <meter min={-100} max={100} value={w.score} aria-label={t('전쟁 점수')}/>
   <div className="strategy-statline"><span>{l('weary')} · {t(w.a)} {w.wearyA??0} · {t(w.b)} {w.wearyB??0}</span>{w.joined&&<span>{l('joined')}</span>}{(w.a===own||w.b===own)&&strategyPass(s,opponent)&&<span>{l('passes')}</span>}</div>{(w.a===own||w.b===own)&&<>
   <label>{t('평화 조건')}<select value={terms} onChange={e=>setTerms(e.target.value as typeof terms)}>{Object.entries(treatyTerms).map(([key,label])=><option key={key} value={key}>{t(label)}</option>)}</select></label>{terms==='cession'&&
   <label>{t('할양받을 영토')}<select value={claim?.port??''} onChange={e=>setTarget(Number(e.target.value))}>{portOptions(claims)}</select></label>}
   <details><summary>{t('국가 대전략 진행 규칙')}</summary>
   <p>{t('배상·통상·보호·조공 조건은 점수 30, 영토 할양·속국은 60 이상이 필요합니다. 영토는 직접 점령한 곳만 요구할 수 있습니다. 무조건 평화는 주권을 유지합니다.')}</p></details>
   {order(t('평화협정 체결'),{kind:'peace',war:w.id,terms,port:claim?.port},peaceReason)}</>}</article>
   ;})}</>}
   {section==='territory'&&<>
   <article className="strategy-card">
   <div className="strategy-card-title">
   <h2>{n(ports[territory.port].name)}</h2><span>{t(territory.region)}</span></div>
   <PortFinder key="territory" choices={territories.map(x=>({port:x.port,owner:x.owner,pick:()=>setTarget(x.port)}))}/>
   <label>{t('행정 대상')}<select value={territory.port} onChange={e=>setTarget(Number(e.target.value))}>{portOptions()}</select></label>
   <div className="strategy-statline"><span>{m('주권: {0}',[territory.owner])}</span><span>{m('군사 통제: {0}',[territory.controller??territory.owner])}</span><span>{m('봉쇄: {0}',[territory.blockade??'없음'])}</span></div>
   <div className="strategy-mini-grid">{[['인구',fmt(territory.population)],['개발 단계',`${territory.development}/5`],['보급',territory.supply],['번영',territory.prosperity],['불만',territory.unrest],['주요 생산',n(goods[territory.resource])]].map(([label,value])=>
   <div key={label}><small>{t(label)}</small><b>{value}</b></div>)}</div>
   <p>{m('교역 가격 ×{0} · 공급량 ×{1}',[strategyPriceFactor(s,territory.port).toFixed(2),strategySupplyFactor(s,territory.port).toFixed(2)])}</p>{worksRevenue(g,territory)>0&&
   <p>{m('개발 세수 {0} D/월',[fmt(worksRevenue(g,territory))])}</p>}{protectedTarget&&
   <p className="strategy-warning">{t(protectedAssaultReason)}</p>}{strategyEntryRestriction(s,territory.port)&&
   <p className="strategy-warning">{t(strategyEntryRestriction(s,territory.port))}</p>}
   <div className="strategy-actions">{order(m('개발 투자 · {0} D',[fmt(developmentCost(territory.development))]),{kind:'develop',port:territory.port,work:'infrastructure'},adminReason||(territory.development>=5?l('limit'):money(developmentCost(territory.development))),'','development')}{order(t('보급 +30 · 1,000,000 D'),{kind:'develop',port:territory.port,work:'supply'},adminReason||(territory.supply===100?l('limit'):money(strategyCosts.supply)),'','supply')}{order(t('불만 −30 · 1,500,000 D'),{kind:'develop',port:territory.port,work:'order'},adminReason||(territory.unrest===0&&!g.colonies.some(c=>c.port===territory.port&&administered&&c.unrest>0)?l('limit'):money(strategyCosts.order)),'','order')}{order(t(territory.blockade===own?'해상 봉쇄 해제':'해상 봉쇄 · 800,000 D'),{kind:'blockade',port:territory.port,enabled:territory.blockade!==own},blockadeReason)}</div>
   <details><summary>{t('국가 대전략 진행 규칙')}</summary>
   <p className="muted">{t('행정 지출은 국고에서 차감됩니다. 반란 불만 90 이상은 입항과 교역을 중단시킵니다. 봉쇄 1곳마다 해군 전력 20이 필요합니다.')} {t('개발에 쓴 국고의 0.5%가 매달 세수로 돌아옵니다.')}</p></details>
   </article>
   <label className="strategy-filter">{t('경제권')}<select value={region} onChange={e=>setRegion(e.target.value)}>{['전체',...new Set(territories.map(x=>x.region))].map(x=><option key={x} value={x}>{t(x)}</option>)}</select></label>
   <div className="strategy-table-wrap">
   <table><thead><tr>{['항구','주권국','개발','보급','불만'].map(x=><th key={x}>{t(x)}</th>)}</tr></thead><tbody>{localPorts.map(x=><tr key={x.port}><td><button onClick={()=>setTarget(x.port)}>{n(ports[x.port].name)}</button></td><td>{t(x.owner)}{x.controller&&<small>{m('점령: {0}',[x.controller])}</small>}</td><td>{x.development}</td><td>{x.supply}</td><td>{x.unrest}</td></tr>)}</tbody></table></div></>}
  {section==='colony'&&<>
   <article className="strategy-card">
    <h2>{t('해외 거점')} · {g.colonies.length}/8</h2>
    <PortFinder key="colony" choices={outpostChoices}/>
    <label>{t('해외 항구')} · {overseas.length}
     <select disabled={!overseas.length} value={pick?.port??-1} onChange={e=>setOutpost(Number(e.target.value))}>
      <option value={-1}>{t('항구 선택')}</option>{portOptions(overseas)}
     </select>
    </label>
    {emptyReason&&s.sandbox&&<small>{l('sandbox')}</small>}
    {!overseas.length&&onMap&&<button onClick={onMap}>{t('항해도')}</button>}
    {pick&&!g.colonies.some(c=>c.port===pick.port)&&order(t(strategyColonyNames[0]),{kind:'colony',port:pick.port,work:'advance'},advanceReason(pick.port),'gold')}
   </article>
   {[...g.colonies].sort((a,b)=>Number(b.port===pick?.port)-Number(a.port===pick?.port)).map(c=>{
    const place=g.territories[c.port],r=strategyRelation(g,own,place.owner);
    const common=colonyBlock(c.port);
    const step=colonyStep(c,r);
    const next=advanceReason(c.port);
    const issue=independenceIssue(c,current.role,r,g.month,established);
    const exit=c.nation!==own?l('occupied'):({
     '':'',established:l('completed'),autonomy:need(t(strategyColonyNames[4])),
     governor:t('이 거점의 총독 취임'),supplies:need(l('supply')+' ≥ 50'),unrest:need(l('unrest')+' < 20'),
     renew:t('임차 갱신 · 1,500,000 D'),alliance:need(l('relation')+' ≥ 60 · '+t(strategyTreatyNames.alliance))
    }[issue]||money(strategyCosts.independence));
    const office=current.role==='governor'&&current.port===c.port&&c.governor;
    const showDiplomacy=c.nation===own&&((!common&&step.issue==='access')||(c.stage===4&&issue==='alliance'));
    return <article className="strategy-card" key={c.port}>
     <div className="strategy-card-title"><h3>{n(ports[c.port].name)} · {t(c.nation)}</h3><strong>{t(strategyColonyNames[c.stage])}</strong></div>
     <ol className="strategy-stages">{strategyColonyNames.map((label,i)=><li key={label} data-done={i<=c.stage}>{i+1}. {t(label)}</li>)}</ol>
     <div className="strategy-statline">
      <span>{m('보급 {0} · 불만 {1}',[c.supplies,c.unrest])}</span>
      <span>{m('협정 종료: {0}개월',[c.leaseUntil===Number.MAX_SAFE_INTEGER?'∞':c.leaseUntil])}</span>
      <span>{t(c.governor?'총독 임명 완료':'총독 미임명')}</span>
     </div>
     {c.stage>=3&&<p>{m('거점 수입 {0} / 유지비 {1} D',[fmt(outpostRevenue(c,place.development)),fmt(outpostUpkeep(c.stage))])}</p>}
     {c.nation===own&&<p>{t(place.owner)} · {l('relation')} {r?.value??0} · {t(strategyTreatyNames[r?.treaty??'none'])}</p>}
     {(c.stage===4?exit:next)&&<p className="strategy-warning" role="status">{c.stage===4?exit:next}</p>}
     <div className="strategy-actions">
      {c.nation!==own?<button onClick={()=>switchTo('minister',c.nation)}>{l('change')} · {t(c.nation)}</button>:<>
       {c.stage<4&&order(t(strategyColonyNames[c.stage+1])+' · '+fmt(step.cost)+' D',{kind:'colony',port:c.port,work:'advance'},next,'gold','advance')}
       {showDiplomacy&&<button onClick={()=>{setPartner(place.owner);setSection('diplomacy');}}>{t('외교·전쟁')} · {t(place.owner)}</button>}
       {c.unrest>=20&&<button onClick={()=>{setTarget(c.port);setSection('territory');}}>{t('지역 경제')}</button>}
       {order(t('거점 보급 · 500,000 D'),{kind:'colony',port:c.port,work:'supply'},common||(c.supplies>=100?l('limit'):money(strategyCosts.outpost)),'','supply')}
       {order(t('임차 갱신 · 1,500,000 D'),{kind:'colony',port:c.port,work:'renew'},common||(c.leaseUntil>=g.month+12?l('active'):money(strategyCosts.lease)),'','renew')}
       {c.stage>=3&&!office&&<button onClick={()=>switchTo('governor',c.nation,c.port)}>{t('이 거점의 총독 취임')}</button>}
       {c.stage===4&&order(t('독립 협정 · 100,000,000 D'),{kind:'independence',port:c.port},exit)}
      </>}
     </div>
    </article>;
   })}
  </>}
   {section==='company'&&<>
   <article className="strategy-card">
   <h2>{t('왕실 특허 무역회사')}</h2>
   <details><summary>{t('무역회사')}</summary>
   <p>{t('대기 함대를 배정해 실제 시장 재고를 매입하고 운송합니다. 적재량·보급 항속거리·수요·관세·전쟁 위험과 선체 손상을 반영하며 수익은 회사 장부에 남습니다.')}</p></details>
   <div className="strategy-form">
   <label>{t('배정 함대')}<select value={activeFleet?.id??''} onChange={e=>setFleet(e.target.value)}><option value="">{t('함대 선택')}</option>{freeFleets.map(x=><option key={x.id} value={x.id}>{n(x.name)}</option>)}</select></label>
   <div className="port-pick"><PortFinder target="매입 항구" choices={territories.map(x=>({port:x.port,owner:x.owner,pick:()=>buyAt(x.port)}))}/>
   <label>{t('매입 항구')}<select value={g.territories[from]?from:-1} onChange={e=>buyAt(Number(e.target.value))}>{!g.territories[from]&&<option value={-1}>{t('항구 선택')}</option>}{portOptions()}</select></label></div>
   <div className="port-pick"><PortFinder target="판매 항구" choices={territories.map(x=>({port:x.port,owner:x.owner,pick:()=>setTo(x.port)}))}/>
   <label>{t('판매 항구')}<select value={to} onChange={e=>setTo(Number(e.target.value))}>{portOptions()}</select></label></div>
   <label>{t('교역품')}<select value={good} onChange={e=>setGood(Number(e.target.value))}>{good===-1&&<option value={-1}>—</option>}{marketGoods(ports[from]).filter(i=>!products[i].sandboxOnly).map(i=><option key={i} value={i}>{n(goods[i])}{locked(from,i)?' · '+l('need'):''}</option>)}</select></label>
   <label>{t('설립 자본금 (D)')}<NumberInput min={1} max={1e8} value={capital} onValueChange={setCapital}/></label></div>{risky?<div className="strategy-warning" role="status">{l('risky')}<ul>
    {danger.war.length>0&&<li>{l('war')} · {danger.war.map(x=>t(x)).join(', ')}</li>}
    {danger.tense.length>0&&<li>{l('riskTense')} · {danger.tense.map(x=>t(x)).join(', ')}</li>}
    {danger.blockade.length>0&&<li>{l('riskCut')} · {danger.blockade.map(x=>n(ports[x].name)).join(', ')}</li>}</ul></div>:null}{order(m('설립 · 개인 출자 {0} D + 허가비 {1} D',[fmt(capital),fmt(COMPANY_LICENCE)]),{kind:'companyCreate',fleetId:fleet,from,to,good,capital},companyReason())}{!freeFleets.length&&onFleet&&<button onClick={onFleet}>{t('함대')}</button>}
   <details><summary>{t('국가 대전략 진행 규칙')}</summary>
   <p className="muted">{t('회사에 배정된 함대는 해산 전까지 직접 지휘·다른 파견·편성 변경이 제한됩니다. 항속거리 계산은 설립할 때 한 번만 수행합니다.')}</p>
   <p className="muted">{t('상관을 확장하면 시장 재고와 별도로 직거래 물량을 확보해 한 번에 최대 2배까지 거래합니다. 함대 적재량은 넘지 못하며, 회사를 해산하면 확장비는 돌려받지 못합니다.')}</p></details>
   </article>
   {g.companies.map(c=>{const office=officeLevel(g,c.id),price=officeCosts[office];return (
   <article className="strategy-card" key={c.id}>
   <div className="strategy-card-title"><h3>{n(s.fleets.find(x=>x.id===c.fleetId)?.name)} · {t(c.name)}</h3><strong>{t(c.status)}</strong></div>
   <p>{m('{0} → {1} · {2}',[ports[c.from].name,ports[c.to].name,goods[c.good]])}</p>
   <div className="strategy-statline"><span>{m('회사 현금 {0} D',[fmt(c.capital)])}</span><span>{m('누적 손익 {0} D',[fmt(c.profit)])}</span><span>{m('운송 재고 {0}',[c.stock])}</span><span>{m('도착 예정: {0}개월',[c.arrives||g.month])}</span><span>{m('상관 {0}/3 · 거래 물량 ×{1}',[office,officeVolumes[office]])}</span></div>
   <label className="strategy-funds">{t('출자·인출 금액 (D)')}<NumberInput min={1} max={1e8} value={funds} onValueChange={setFunds}/></label>
   <div className="strategy-actions">{order(t(c.running?'다음 입항 후 중단':'운항 재개'),{kind:'companyManage',company:c.id,work:c.running?'recall':'resume'},'','','run')}{order(m('추가 출자 · {0} D',[fmt(funds)]),{kind:'companyManage',company:c.id,work:'fund',amount:funds},fundsReason||money(funds,s.gold,'개인 자금'),'','fund')}{order(m('현금 인출 · {0} D',[fmt(funds)]),{kind:'companyManage',company:c.id,work:'withdraw',amount:funds},fundsReason||money(funds,c.capital,'회사 현금'),'','withdraw')}{price!==undefined&&order(m('상관 확장 · {0} D',[fmt(price)]),{kind:'companyManage',company:c.id,work:'expand'},money(price,s.gold,'개인 자금'),'gold','expand')}{order(t('공동 창고 하역'),{kind:'companyManage',company:c.id,work:'unload'},c.running||c.arrives?l('wait'):!c.stock?l('stock')+' · 0':'','','unload')}{order(t('회사 해산·함대 반환'),{kind:'companyManage',company:c.id,work:'close'},c.running||c.arrives?l('wait'):c.stock?t('공동 창고 하역'):'','','close')}</div>
   <details><summary>{t('공유 재고·회계 장부')}</summary>
   <div className="strategy-table-wrap">
   <table><thead><tr>{['전략 월','항구','항목','수량','금액'].map(x=><th key={x}>{t(x)}</th>)}</tr></thead><tbody>{c.ledger.map((r,i)=><tr key={i}><td>{r.month}</td><td>{n(ports[r.port].name)}</td><td>{t(ledgerKinds[r.kind])}</td><td>{r.qty}</td><td>{fmt(r.amount)} D</td></tr>)}</tbody></table></div></details>
   </article>
   );})}</>}
   {section==='mission'&&<>
   <article className="strategy-card">
   <h2>{m('{0} 국가 임무',[own])}</h2>
   <details><summary>{t('국가 대전략 진행 규칙')}</summary>
   <p>{t('현재 국가가 교역·조사·해상 경비·거점 개발을 후원합니다. 수락 후 실적만 인정하고, 완료 보상은 해당 국가의 국고에서 지급합니다.')}</p></details>
   <div className="strategy-actions">{Object.entries(strategyMissionNames).map(([key,label])=>order(t(label),{kind:'mission',work:'accept',mission:key},missionReason(key),'',key))}</div></article>
   <article className="strategy-card"><h2>{l('warMissions')}</h2>
    {!warWork.length&&!warOpen.length&&<p className="strategy-empty">{l('noWar')}</p>}
    {warWork.map(o=><div key={o.id} className="strategy-offer"><p><b>{t(warMissionNames[o.kind])}</b> · {o.port===null?t(o.enemy):n(ports[o.port].name)} · {fmt(o.goal)}<br/><small>{missionText[o.kind]} {fmt(o.reward)} D</small></p>
     <div className="strategy-actions">{order(l('accept'),{kind:'warMission',work:'accept',mission:o.id},warOpen.filter(x=>!x.claimed&&x.expires>g.month).length>=6?l('limit')+' · 6':'')}</div></div>)}
    {warOpen.map(x=><div key={x.id} className="strategy-offer"><p><b>{t(warMissionNames[x.kind])}</b> · {x.port===null?t(x.enemy):n(ports[x.port].name)} · {fmt(x.progress)} / {fmt(x.goal)}<br/><small>{missionText[x.kind]}</small></p>
     <progress max={x.goal} value={x.progress} aria-label={t('국가 임무 진행률')}/><p>{m('보상 {0} D · 기한 {1}개월',[fmt(x.reward),x.expires])}</p>
     {order(t(x.claimed?'수령 완료':x.expires<=g.month?'기한 만료':'국가 임무 보상 수령'),{kind:'warMission',work:'claim',mission:x.id},x.claimed?t('수령 완료'):x.expires<=g.month?t('기한 만료'):x.progress<x.goal?fmt(x.progress)+' / '+fmt(x.goal):money(x.reward))}</div>)}
   </article>
   {g.missions.filter(x=>x.nation===own).map(x=>{const progress=Math.max(0,strategyMissionProgress(s,x.kind)-x.start);return <article className="strategy-card" key={x.id}>
   <div className="strategy-card-title"><h3>{t(strategyMissionNames[x.kind])}</h3><strong>{fmt(Math.min(progress,x.goal))} / {fmt(x.goal)}</strong></div>
   <progress max={x.goal} value={Math.min(progress,x.goal)} aria-label={t('국가 임무 진행률')}/>
   <p>{m('보상 {0} D · 기한 {1}개월',[fmt(x.reward),x.expires])}</p>{order(t(x.claimed?'수령 완료':x.expires<=g.month?'기한 만료':'국가 임무 보상 수령'),{kind:'mission',work:'claim',mission:x.id},x.claimed?t('수령 완료'):x.expires<=g.month?t('기한 만료'):progress<x.goal?fmt(progress)+' / '+fmt(x.goal):money(x.reward))}</article>
   ;})}</>}
  <details className="strategy-events"><summary>{t('국가 정세 기록')}</summary>{g.events.slice(0,16).map((e,i)=><p key={`${e.month}-${i}`}><small>{m('{0}개월',[e.month])}</small>{t(e.text)}</p>)}</details>
 </section>;
}
