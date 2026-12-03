'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {useEffect,useState} from 'react';
import {Flag,Timer,Plus,ArrowRight} from 'lucide-react';
import {Select,SelectContent,SelectItem,SelectTrigger,SelectValue} from '@/components/ui/select';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {Progress} from '@/components/ui/progress';
import {Game,Action,hasFacility,used} from '@/lib/game';
import {fleetPower,fleetRepairCost,fleetCargo,fleetOfShip,allShipIds,orderedFleetShipIds,vessel,hullHP,dispatchRegions,expeditionQuote,dispatchExpediteQuote} from '@/lib/fleets';
import {fleetLockReason,shipLockReason} from '@/lib/fleet-availability';
import {aboardPeople} from '@/lib/personnel';
import {accountHomePort} from '@/lib/account-home';
import {ports} from '@/lib/world';
import {durationLabel} from '@/lib/ships';
import {provisionCapacity,shipProvisionCapacity} from '@/lib/provisions';
import {crewCount} from '@/lib/economy';
import {ShipArt} from './ship-art';
import {DispatchMap} from './dispatch-map';
import {FleetLeaderSelect,CrewAssignments} from './personnel';
import {ShipPartSlots} from './equipment-panels';
import {ShipNameEditor} from './ship-name';
import {CrewPolicyButtons} from './crew-policy';
const fmt=(n:number)=>n.toLocaleString('ko-KR');
type Props={s:Game;act:(a:Action)=>Promise<boolean|undefined>;busy:boolean;serverOffset:number};
export function FleetManager({s,act,busy,serverOffset}:Props){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [time,setTime]=useState(Date.now()),[selected,setSelected]=useState<string|null>(null),[region,setRegion]=useState('mediterranean');
 useEffect(()=>{const t=setInterval(()=>setTime(Date.now()),1000);return()=>clearInterval(t);},[]);
 const now=time+serverOffset,home=accountHomePort(s),activeLocked=!!(s.voyage||s.battle||s.exploration),f=s.fleets.find(x=>x.id===selected),destination=dispatchRegions.find(r=>r.id===region)!,quote=f?.ships.length?expeditionQuote(s,f,region):null;
 const open=(id:string)=>{setSelected(id);setRegion(s.fleets.find(f=>f.id===id)?.lastDispatchRegion??'mediterranean');};
 return <section className="fleet-manager">
  <div className="fleet-manager-title"><h2>{uiText("함대 사령부 ")}<span>{uiText(s.fleets.length)}/5</span></h2><button disabled={busy||s.fleets.length>=5} onClick={()=>act({type:'createFleet'})}><Plus size={16}/>{uiText("함대 창설")}</button></div>
  <DispatchMap s={s} now={now}/>
  <div className="fleet-cards">{s.fleets.map(f=>{
   const d=f.dispatch,ready=!!d&&now>=d.readyAt,current=f.id===s.activeFleet,lock=fleetLockReason(s,f),repair=fleetRepairCost(s,f),last=f.lastDispatchRegion??d?.region;
   const repeat=last&&f.ships.length?expeditionQuote(s,f,last):null;
   return <article key={f.id} className={current?'commanded':''}>
    <header><Flag size={17}/><h3>{uiName(f.name)}</h3><span>{uiText(current?'직접 지휘':d?ready?'귀환 완료':'파견 중':'대기')}</span></header>
    {uiText(f.flagship?<ShipArt hull={vessel(s,f.flagship)}/>:<div className="empty-fleet"><p>{uiText("선박을 편성하세요")}</p></div>)}
    <div className="fleet-numbers"><span><b>{uiText(f.ships.length)}/10</b>{uiText("선박")}</span><span><b>{uiText(fmt(fleetPower(s,f)))}</b>{uiText("전투력")}</span><span><b>{uiText(fmt(fleetCargo(s,f)))}</b>{uiText("적재량")}</span></div>
    <p className="fleet-location">{uiText(current?s.voyage?`${ports[s.voyage.to].name}으로 항해 중`:ports[s.port].name:d?ready?`${ports[d.returnPort??d.originPort].name} 귀환`:dispatchRegions.find(r=>r.id===d.region)?.name:'대기 함대 · 위치 제한 없음')}</p>
    {uiText(d?<div className="dispatch-progress"><strong>{uiMessage("{0} 파견",[dispatchRegions.find(r=>r.id===d.region)?.name])}</strong><Progress value={Math.min(100,Math.max(0,(now-d.startedAt)/Math.max(1,d.readyAt-d.startedAt)*100))}/><span><Timer size={14}/>{uiText(ready?'귀환 완료 · 보상 수령 후 편성 가능':`${durationLabel(Math.ceil((d.readyAt-now)/1000))} 남음`)}</span><p>{uiMessage("출발·귀환 기지: {0} · {1}",[d.homeNation??s.nationality,ports[d.returnPort??d.originPort].name])}</p><p>{uiMessage("{0} D · 경험치 {1}",[fmt(d.gold),d.xp])}</p>
     {uiText(ready?<><button className="gold" disabled={busy} onClick={()=>act({type:'claimDispatch',fleetId:f.id})}>{uiText("파견 보상 수령")}</button>{uiText(repeat&&<button disabled={busy||s.gold+d.gold<repeat.fee} onClick={()=>act({type:'redispatch',fleetId:f.id})}>{uiMessage("보상 수령하고 같은 해역 재파견 · {0} D",[fmt(repeat.fee)])}</button>)}</>:<div className="dispatch-expedite"><p>{uiText("단축한 시간만큼 두캇·경험치 보상이 줄어듭니다. 정상 대기하면 표시된 전체 보상을 받습니다.")}</p><button disabled={busy||s.gold<Math.ceil(dispatchExpediteQuote(d,now,'finish',s).cost/2)} onClick={()=>act({type:'cancelDispatch',fleetId:f.id})}>{uiMessage("중단 후 복귀 · {0} D · 보상 없음",[fmt(Math.ceil(dispatchExpediteQuote(d,now,'finish',s).cost/2))])}</button>{(['half','finish'] as const).map(mode=>{const q=dispatchExpediteQuote(d,now,mode,s);return <button key={mode} disabled={busy||s.gold<q.cost} onClick={()=>act({type:'expediteDispatch',fleetId:f.id,mode})}>{uiText(mode==='half'?'남은 시간 50% 단축':'즉시 귀환')} · {uiText(fmt(q.cost)+' D')}<small>{uiMessage("단축 후 보상 {0} D · 경험치 {1}",[fmt(q.gold),q.xp])}</small></button>;})}</div>)}
    <button disabled={busy} onClick={()=>open(f.id)}>{uiText("함대 정보 · 이름 변경")}</button></div>:<div className="fleet-card-actions"><button disabled={busy} onClick={()=>open(f.id)}>{uiText("편성 · 항해사 · 부품")}</button>{uiText(!current&&<><button disabled={busy||activeLocked||!f.flagship||fleetCargo(s,f)<used(s)} onClick={()=>act({type:'activateFleet',fleetId:f.id})}>{uiText("직접 지휘")}</button><button className="gold" disabled={busy||!f.ships.length} onClick={()=>open(f.id)}>{uiText("지역 파견")}</button>{uiText(repeat&&<button disabled={busy||s.gold<repeat.fee} onClick={()=>act({type:'redispatch',fleetId:f.id})}>{uiMessage("같은 해역 재파견 · {0} · {1} D",[dispatchRegions.find(r=>r.id===last)?.name,fmt(repeat.fee)])}</button>)}</>)}{uiText(repair>0&&<button disabled={busy||!!lock||activeLocked||!hasFacility(s,'shipyard')||s.gold<repair} onClick={()=>act({type:'repairFleet',fleetId:f.id})}>{uiMessage("전체 수리 · {0} D",[fmt(repair)])}</button>)}</div>)}
   </article>;
  })}</div>
  <p className="fleet-help">{uiText("대기 함대와 예비선은 정박 항구가 없습니다. 제독·항해사·선원·부품을 어디서든 편성할 수 있습니다. 항해·파견 중인 함대만 복귀할 때까지 잠깁니다. 파견은 접속 종료 후에도 진행됩니다. 두카트·경험치 보상은 기존의 10배이며 진행 중인 파견에도 적용됩니다. 파견 비용과 시간 단축 비용은 기존 기준을 유지합니다.")}</p>
  <Dialog open={!!f} onOpenChange={value=>{if(!value)setSelected(null);}}><DialogContent className="fleet-dialog"><DialogHeader><DialogTitle>{uiMessage("{0} · 함대 편성",[f?.name])}</DialogTitle><DialogDescription>{uiText("함대와 함선 이름은 무료로 변경할 수 있습니다. 선원을 함대 전체에 일괄 배치하고, 선박별 항해사·부품을 관리합니다. 함선을 다른 함대로 옮기면 승선 인원과 부품도 함께 이동합니다.")}</DialogDescription></DialogHeader>{uiText(f&&<>
   <FleetNameEditor key={f.id+f.name} fleetId={f.id} name={f.name} busy={busy} act={act}/>
   <FleetLeaderSelect s={s} fleetId={f.id} disabled={busy} act={act}/>
   {uiText(!!fleetLockReason(s,f)&&<p className="notice">{uiText(fleetLockReason(s,f))}</p>)}
   <h3>{uiMessage("편성 선박 · {0}/10",[f.ships.length])}</h3><p>{uiMessage("함대 보급 용량 {0}일분 · 편성 함선 전체의 평균 기준",[f.ships.length?provisionCapacity({...s,activeFleet:f.id}):0])}</p>
   <CrewPolicyButtons s={s} fleetId={f.id} disabled={busy||!!fleetLockReason(s,f)} act={act}/>
   <div className="fleet-ship-list">{orderedFleetShipIds(f).map(id=>{const h=vessel(s,id),locked=busy||!!shipLockReason(s,id);return <div className="fleet-ship-management" key={id}><article><ShipArt hull={h}/><div><b>{uiName(h.name)}{uiText(id===f.flagship?' · 기함':'')}</b><small>{uiMessage("{0}등급 · 내구도 {1}/{2} · 보급 {3}일분",[h.tier,hullHP(s,id),h.hp,shipProvisionCapacity(s,id)])}</small><small>{uiMessage("제독·항해사 {0}명 · 선원 {1}명",[aboardPeople(s,[id]).length,crewCount(s,id)])}</small></div><Select value={f.id} disabled={locked||id===s.flagship} onValueChange={fleetId=>act({type:'assignShip',hullId:id,fleetId})}><SelectTrigger aria-label={uiFormat("{0} 편성 함대",[h.name])}><SelectValue/></SelectTrigger><SelectContent>{s.fleets.map(other=><SelectItem key={other.id} value={other.id} disabled={!!fleetLockReason(s,other)||other.id!==f.id&&other.ships.length>=10}>{uiName(other.name)}</SelectItem>)}<SelectItem value="reserve">{uiText("예비선")}</SelectItem></SelectContent></Select></article>{uiText(id!==f.flagship&&<button disabled={locked} onClick={()=>act({type:'flagship',hullId:id,fleetId:f.id})}>{uiText("이 함대 기함으로 지정")}</button>)}<ShipNameEditor id={id} name={h.name} act={act} disabled={busy}/><details><summary>{uiMessage("{0} · 항해사·선원·부품 관리",[h.name])}</summary><CrewPolicyButtons s={s} hullId={id} disabled={locked} act={act}/><ShipPartSlots s={s} id={id} disabled={locked} act={act}/><CrewAssignments s={s} id={id} disabled={busy} act={act}/></details></div>;})}</div>
   {uiText(!f.dispatch&&<><h3>{uiText("예비선 추가")}</h3><div className="available-ships">{allShipIds(s).filter(id=>!fleetOfShip(s,id)).map(id=><div key={id}><span>{uiName(vessel(s,id).name)}<small>{uiText("예비선 · 위치 제한 없음")}</small></span><button disabled={busy||!!fleetLockReason(s,f)||f.ships.length>=10} onClick={()=>act({type:'assignShip',hullId:id,fleetId:f.id})}>{uiText("편성")}</button></div>)}</div></>)}
   {uiText(f.id!==s.activeFleet&&!f.dispatch&&<section className="dispatch-order"><h3>{uiText("타 지역 파견")}</h3><DispatchMap s={s} now={now} selected={region} onSelect={setRegion}/><p><b>{uiName(destination.name)}</b> · {uiText(destination.description)}</p>{uiText(quote?<><dl><div><dt>{uiText("출발·귀환 중심도시")}</dt><dd>{uiText(s.nationality)} · {uiName(home.name)}</dd></div><div><dt>{uiText("왕복 해상 거리")}</dt><dd>{uiText(fmt(Math.round(quote.roundTripKm)))}{uiText(" km")}</dd></div><div><dt>{uiText("실제 파견 시간")}</dt><dd>{uiText(durationLabel(quote.seconds))}</dd></div><div><dt>{uiText("파견 비용")}</dt><dd>{uiText(fmt(quote.fee))}{uiText(" D")}</dd></div><div><dt>{uiText("귀환 보상")}</dt><dd>{uiMessage("{0} D + 경험치 {1}",[fmt(quote.gold),quote.xp])}</dd></div><div><dt>{uiText("순수익")}</dt><dd>{uiText(fmt(quote.gold-quote.fee))}{uiText(" D")}</dd></div></dl><p>{uiText("선단 국적의 중심도시에서 목적 해역으로 갔다가 같은 도시로 귀환합니다. 현지 활동 30분에 왕복 해상 거리 1,000km당 6분을 더하고 5분 단위로 올림합니다. 독립 국적은 제노바를 기준으로 합니다. 출발 시 국적과 일정을 확정하며, 국적 변경은 다음 파견부터 적용합니다.")}</p><p>{uiText("승선 제독 중 함대 지휘관은 경험치 100%, 나머지 제독은 50%를 받습니다. 파견 식량·식수는 비용에 포함됩니다.")}</p><button className="gold" disabled={busy||s.gold<quote.fee||f.ships.some(id=>hullHP(s,id)<vessel(s,id).hp*.3)} onClick={async()=>{if(await act({type:'dispatch',fleetId:f.id,region}))setSelected(null);}}><ArrowRight size={16}/>{uiText("파견 출발")}</button></>:<p>{uiText("선박을 한 척 이상 편성하세요.")}</p>)}</section>)}
  </>)}</DialogContent></Dialog>
 </section>;
}

function FleetNameEditor({fleetId,name,busy,act}:{fleetId:string;name:string;busy:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {n,t}=useUiLocale(),[draft,setDraft]=useState<string|null>(null);
 return <form className="fleet-rename" onSubmit={e=>{e.preventDefault();if(!busy&&draft!==null&&draft.trim()&&draft.trim()!==name)void act({type:'renameFleet',fleetId,name:draft});}}><input name="name" value={draft??n(name)} onChange={e=>setDraft(e.target.value)} maxLength={24} aria-label={t('함대 이름')}/><button disabled={busy||draft===null||!draft.trim()||draft.trim()===name}>{t('이름 변경')}</button></form>;
}
