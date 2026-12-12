'use client';
import {Agency,Bid,type Listing} from './free-agency';
import {lexicon} from './market-words';
import {useLanguage as useMarketLanguage} from './language-provider';


// MK-01/02/03/04 + SC-01/02 screens: open offers with their stage, deadline, reservation and answers; the offer dialog
// with the estimated asks from what is known (report ranges), the cash it reserves and how the process works; observation
// controls and the information setting.
import {useState} from 'react';
import {Button} from '@/components/ui/button';import {Input} from '@/components/ui/input';
import {Dialog,DialogContent,DialogDescription,DialogHeader,DialogTitle,DialogTrigger} from '@/components/ui/dialog';
import type {Driver,Game} from '@/lib/types';
import {money,teamOf} from '@/lib/common';
import {myOffers,offerPreview,offerTargetName,dealOf,signingBonus,STAGE_LABEL,STATUS_LABEL,REASON_LABEL,FACTOR_LABEL,isOpen,OFFER_RULES,type Offer} from '@/lib/driver-market';
import {driverKnown,driverAdvice,infoMode,usedThisWeek,WEEKLY_CAPACITY,SCOPE_COST,SCOPE_LABEL,MODE_LABEL,VERDICT_LABEL,reportAge,SKILL_LABEL} from '@/lib/driver-scouting';
import {promiseWindow} from '@/lib/role-promises';
import {Panel,Pick,Stat,type Act} from './pit-ui';

const EVENT_LABEL:Record<string,string>={submitted:'제안',revised:'조건 변경',accepted:'단계 수락',countered:'역제안',rejected:'거절',agreed:'합의',completed:'계약 완료',withdrawn:'철회',expired:'만료'};
const range=(r?:[number,number])=>r?`${Math.round(r[0])}–${Math.round(r[1])}`:'—';
/** Funds, info setting and the list of the user's offers with every action the stage allows. */
export function MarketDesk({g,act,busy,locked}:{g:Game;act:Act;busy:boolean;locked:boolean}){
 const tMarket=lexicon(useMarketLanguage());
 const rows:Listing[]=g.drivers.filter(d=>!d.retiredYear&&!d.nextContract&&(!d.team||d.contractEnd<=g.year+1)).map(d=>{
  const v=offerPreview(g,d,{salary:d.salary,bonus:signingBonus(d.salary),start:'next',role:'race',years:2,fee:0,promise:0});
  return {id:d.id,tab:d.team?'watch':'market',name:d.name,pos:tMarket(d.role),age:d.age,own:d.team===g.teamId,rating:knownCells(g,d).current,end:d.team?d.contractEnd:undefined,ask:[...new Set(v.salary.map(n=>money(n)))].join('–'),detail:(g.teams.find(t=>t.id===d.team)?.name||'')+' · '+d.stats.points+' PTS',status:v.offer?.status};
 });
 const offers=myOffers(g),t=teamOf(g),reserved=offers.filter(isOpen).reduce((a,o)=>a+o.reserve.cash,0),mode=infoMode(g);
 return <Panel className="market-desk"><div className="row justify-between mb-3"><h3 className="panel-title">계약 제안 장부</h3><span className="small muted">진행 중 {offers.filter(isOpen).length}건 · 응답 {OFFER_RULES.responseDays}일 · 서명 기한 {OFFER_RULES.completeDays}일 · 협상 {OFFER_RULES.maxRounds}회까지</span></div>
  <Agency rows={rows.concat(offers.filter(o=>!o.target.startsWith('staff:')).map((o):Listing=>({id:o.id,tab:isOpen(o)?'mine':'results',name:offerTargetName(g,o.target),pos:tMarket(dealOf(o.terms).role),ask:money(o.terms.wage)+' × '+o.terms.years,status:o.status,deadline:isOpen(o)?o.expires||o.deadline:'',rivals:o.rival?1:0})))} detail={r=>{
    const o=offers.find(x=>x.id===r.id||x.target===r.id&&isOpen(x)),d=g.drivers.find(x=>x.id===r.id);
    return o?<OfferRow g={g} o={o} act={act} busy={busy} locked={locked}/>:d?<><small>{tMarket('years')} 2 · {tMarket('bonus')} {money(signingBonus(d.salary))}</small><div><OfferDialog g={g} driver={d} act={act} disabled={busy||locked}/></div></>:null;
  }}/>
  <div className="stat-grid"><Stat label="운영 자본" value={g.career.sandbox?'무제한':money(t.budget)}/><Stat label="제안 예약액" value={money(reserved)} sub="서명 시 지급 · 그 전에는 다른 지출에 쓸 수 없음"/><Stat label="사용 가능" value={g.career.sandbox?'무제한':money(t.budget-reserved)}/><Stat label="선수 정보 방식" value={<span className="text-base">{MODE_LABEL[mode]}</span>} sub={mode==='reports'?`이번 주 관찰 ${usedThisWeek(g)}/${WEEKLY_CAPACITY}`:'모든 드라이버의 실제 능력이 보입니다.'}/></div>
  <div className="row mt-3 small"><span className="muted">정보 방식</span><Button size="sm" variant={mode==='reports'?'default':'outline'} disabled={busy||mode==='reports'} onClick={()=>act({type:'infoMode',value:'reports'},'정보 방식을 바꿨습니다.')}>관찰 보고서 기반</Button><Button size="sm" variant={mode==='full'?'default':'outline'} disabled={busy||mode==='full'} onClick={()=>act({type:'infoMode',value:'full'},'정보 방식을 바꿨습니다.')}>완전 정보</Button></div>
  {!offers.length?<p className="small muted mt-4">진행 중인 제안이 없습니다. 아래 드라이버 계약 표에서 계약 제안을 보내면 이곳에서 답변과 기한을 확인합니다.</p>:<div className="stack mt-4">{offers.slice(0,12).map(o=><OfferRow key={o.id} g={g} o={o} act={act} busy={busy} locked={locked}/>)}</div>}
 </Panel>;
}
function OfferRow({g,o,act,busy,locked}:{g:Game;o:Offer;act:Act;busy:boolean;locked:boolean}){
 const x=dealOf(o.terms),staff=o.target.startsWith('staff:'),c=o.counter?dealOf(o.counter):undefined,[salary,setSalary]=useState(String(x.salary)),[fee,setFee]=useState(String(x.fee)),open=isOpen(o);
 const next=o.status==='agreed'?`${o.expires}까지 서명하세요.`:o.status==='countered'?`${o.deadline}까지 답하세요.`:o.status==='pending'?`${o.deadline}까지 답변 예정`:'';
 return <div className="news-item" data-offer={o.status}><div className="row justify-between"><b>{offerTargetName(g,o.target)}</b><span className={'small '+(o.status==='agreed'||o.status==='countered'?'text-amber-300':'muted')}>{STATUS_LABEL[o.status]}</span></div>
  <p className="small muted mt-1">{staff?'책임자 채용':`${x.start==='next'?'다음 시즌':'즉시 합류'} · ${x.role==='race'?'정규 드라이버':'리저브'} · ${x.years}년 · 연봉 ${money(x.salary)}${x.fee?` · 계약 해지 합의금 ${money(x.fee)}`:''}${x.promise?` · 출전 약속 ${x.promise}회`:''}`}</p>
  <p className="small mt-1">{open&&<>{STAGE_LABEL[o.stage]??o.stage} · 협상 {o.round}/{OFFER_RULES.maxRounds}회 · 예약 {money(o.reserve.cash)} · </>}{next}{o.reason&&<span className="text-amber-300"> {REASON_LABEL[o.reason]}</span>}</p>
  {c&&o.status==='countered'&&<p className="small mt-1">요구 조건: {o.stage==='team'?`계약 해지 합의금 ${money(c.fee)}`:`연봉 ${money(c.salary)}`}</p>}
  {open&&!staff&&<div className="row mt-2 flex-wrap">
   {o.status==='agreed'&&<Button size="sm" disabled={busy||locked} onClick={()=>act({type:'offerSign',id:o.id},'계약을 체결했습니다.')}>계약 서명</Button>}
   {o.status==='countered'&&<Button size="sm" disabled={busy||locked} onClick={()=>act({type:'offerRevise',id:o.id},'요구 조건으로 다시 제안했습니다.')}>요구 조건 수락</Button>}
   {(o.status==='countered'||o.status==='pending')&&o.round<OFFER_RULES.maxRounds&&<><label className="small muted">연봉<Input className="w-32" type="number" min={100000} step={100000} value={salary} onChange={e=>setSalary(e.target.value)}/></label>{o.stage==='team'&&<label className="small muted">합의금<Input className="w-36" type="number" min={0} step={100000} value={fee} onChange={e=>setFee(e.target.value)}/></label>}<Button size="sm" variant="outline" disabled={busy||locked} onClick={()=>act({type:'offerRevise',id:o.id,salary:Number(salary),...(o.stage==='team'?{fee:Number(fee)}:{})},'조건을 바꿔 다시 제안했습니다.')}>조건 변경 제안</Button></>}
   <Button size="sm" variant="outline" disabled={busy} onClick={()=>act({type:'offerWithdraw',id:o.id},'제안을 철회했습니다.')}>제안 철회</Button></div>}
  <details className="small mt-2"><summary className="muted">협상 기록</summary>{o.history.map((h,i)=><p key={i} className="muted">{h.day} · {STAGE_LABEL[h.stage]??h.stage} · {EVENT_LABEL[h.event]??h.event}{h.terms?` · ${money(h.stage==='team'?h.terms.fee:h.terms.wage)}`:''}{h.reason?` · ${REASON_LABEL[h.reason]}`:''}</p>)}</details>
 </div>;
}
/** Known values of one driver for the table: exact numbers, report ranges, or nothing. */
export function knownCells(g:Game,d:Driver){const k=driverKnown(g,g.teamId,d),show=(key:string)=>k.exact?Math.round(k.exact[key]).toString():range(k.attrs?.[key]);
 return {k,current:k.source==='true'?`${k.current} / ${k.potential}`:k.source==='report'?`${range(k.range)} / ${range(k.potentialRange)}`:'관찰 필요',pace:show('pace'),racecraft:show('racecraft'),tyre:show('tyreManagement')};}
export function ScoutButton({g,d,act,disabled}:{g:Game;d:Driver;act:Act;disabled:boolean}){
 const [scope,setScope]=useState<'video'|'live'|'full'>('video'),k=driverKnown(g,g.teamId,d),left=WEEKLY_CAPACITY-usedThisWeek(g);if(k.source==='true'||infoMode(g)==='full')return null;
 const age=k.day?reportAge({day:k.day,confidence:k.confidence||0} as never,g.day):undefined;
 return <div className="row small"><select aria-label="관찰 방식" className="bg-transparent border border-border rounded px-1 h-8" value={scope} onChange={e=>setScope(e.target.value as 'video')}>{(['video','live','full'] as const).map(s=><option key={s} value={s}>{SCOPE_LABEL[s]} ({SCOPE_COST[s]})</option>)}</select><Button size="sm" variant="outline" disabled={disabled||SCOPE_COST[scope]>left} onClick={()=>act({type:'scout',driver:d.id,scope},'관찰 보고서를 받았습니다.')}>관찰</Button>{k.source==='report'&&<span className="muted">확신 {age?.confidence}%{age?.stale?' · 오래된 보고서':''}</span>}</div>;
}
export function Advice({g,d}:{g:Game;d:Driver}){const a=driverAdvice(g,d);return <span title={a.reason} className={a.verdict==='sign'?'text-primary':'muted'}>{VERDICT_LABEL[a.verdict]}</span>;}
/** The offer dialog: terms, estimated asks (from the report when the driver is not ours), reservation, the process. */
export function OfferDialog({g,driver:d,act,disabled}:{g:Game;driver:Driver;act:Act;disabled:boolean}){
 const [salary,setSalary]=useState(String(d.salary)),[years,setYears]=useState('2'),[start,setStart]=useState('next'),[role,setRole]=useState('race'),[fee,setFee]=useState(''),[promise,setPromise]=useState('0'),[open,setOpen]=useState(false);
 const deal={salary:Number(salary)||0,years:Number(years),start:start as 'now'|'next',role:role as 'race'|'reserve',fee:Number(fee)||0,bonus:signingBonus(Number(salary)||0),promise:role==='race'?Number(promise):0};
 const p=offerPreview(g,d,deal),k=p.known,existing=p.offer;
 return <Dialog open={open} onOpenChange={o=>{setOpen(o);if(o&&!fee&&p.fee)setFee(String(Math.round((p.fee[0]+p.fee[1])/2)));}}><DialogTrigger asChild><Button variant="outline" size="sm" disabled={disabled||!!existing}>{existing?STATUS_LABEL[existing.status]:'계약 제안'}</Button></DialogTrigger><DialogContent className="max-h-[90vh] overflow-y-auto"><DialogHeader><DialogTitle>{d.name} 계약 제안</DialogTitle><DialogDescription>제안하면 서명 때 낼 금액이 예약되고, {p.teamStage?'현 소속 팀이 먼저 계약 해지 합의금에, 이어서 드라이버가 개인 조건에':'드라이버가 개인 조건에'} {OFFER_RULES.responseDays}일 안에 답합니다. 합의 뒤 {OFFER_RULES.completeDays}일 안에 서명해야 하며 협상은 {OFFER_RULES.maxRounds}회까지입니다.</DialogDescription></DialogHeader>
  <div className="stack"><div><label htmlFor={`salary-${d.id}`} className="small muted">연봉 (USD)</label><Input id={`salary-${d.id}`} type="number" min={100000} max={150000000} step={100000} value={salary} onChange={e=>setSalary(e.target.value)}/></div>
   <div className="grid2"><Pick label="계약 기간" value={years} options={[1,2,3,4,5].map(n=>({value:String(n),label:`${n}년`}))} onChange={setYears}/><Pick label="합류 시점" value={start} options={[{value:'next',label:'다음 시즌'},{value:'now',label:'즉시 합류'}]} onChange={setStart}/></div>
   <div className="grid2"><Pick label="드라이버 역할" value={role} options={[{value:'race',label:'정규 드라이버'},{value:'reserve',label:'리저브'}]} onChange={setRole}/>{role==='race'&&<Pick label="출전 약속" value={promise} options={[0,3,5,8,12].map(n=>({value:String(n),label:n?`${promiseWindow(n)}라운드 중 ${n}회 이상 결승 출전`:'약속 없음'}))} onChange={setPromise}/>}</div>
   {p.teamStage&&<div><label htmlFor={`fee-${d.id}`} className="small muted">현 소속 팀에 제안할 계약 해지 합의금 (USD)</label><Input id={`fee-${d.id}`} type="number" min={0} step={100000} value={fee} onChange={e=>setFee(e.target.value)}/></div>}
   <div className="small space-y-2">
    <p className="row justify-between"><span className="muted">정보 출처</span><span>{k.source==='true'?'실제 능력(내 팀·정보 공유 팀)':k.source==='report'?`관찰 보고서 · ${k.day} · 확신 ${k.confidence}%`:'관찰 보고서 없음 · 공개 연봉 기준 추정'}</span></p>
    {k.attrs&&<p className="muted">{Object.entries(k.attrs).map(([a,r])=>`${SKILL_LABEL[a as keyof typeof SKILL_LABEL]} ${range(r)}`).join(' · ')}</p>}
    {p.fee&&<p className="row justify-between"><span className="muted">현 소속 팀 요구 합의금(추정)</span><span className="mono">{p.fee[0]===p.fee[1]?money(p.fee[0]):`${money(p.fee[0])} – ${money(p.fee[1])}`}</span></p>}
    {p.teamStage&&<p className="muted">{p.valuation.factors.map(f=>`${FACTOR_LABEL[f.key]} ×${f.factor.toFixed(2)}`).join(' · ')}</p>}
    <p className="row justify-between"><span className="muted">드라이버 요구 연봉(추정)</span><span className="mono">{p.salary[0]===p.salary[1]?money(p.salary[0]):`${money(p.salary[0])} – ${money(p.salary[1])}`}</span></p>
    <p className="row justify-between"><span className="muted">서명 시 지급(예약액)</span><span className="mono">{money(g.career.sandbox?0:p.due)}</span></p>
    <p className="row justify-between"><span className="muted">예약 후 사용 가능 자금</span><span className="mono">{g.career.sandbox?'무제한':money(p.funds.available-p.due)}</span></p>
    <p className="muted">{p.estimate?'관찰 보고서 기준 추정입니다. 실제 요구액은 제안에 대한 답변으로 확인합니다.':'계약 기록과 현재 능력 기준 금액입니다.'} 급여는 계약이 시작되는 시즌부터 매주 지급되며 현금 전망의 조건부 항목에 표시됩니다.</p>
    {start==='now'&&role==='race'&&!teamOf(g).drivers.includes(d.id)&&<p className="text-amber-300">즉시 합류로 서명하면 현재 2호차 드라이버 계약을 종료하고 해당 좌석에 배치합니다. 기존 연봉의 30%가 종료 합의금으로 예약액에 포함됩니다.</p>}
   </div>
   <Button disabled={disabled||!!existing} onClick={()=>{act({type:'contract',driver:d.id,salary:deal.salary,years:deal.years,start,role,fee:p.teamStage?deal.fee:0,promise:deal.promise},'제안을 보냈습니다.');setOpen(false);}}>제안 보내기</Button></div></DialogContent></Dialog>;
}
