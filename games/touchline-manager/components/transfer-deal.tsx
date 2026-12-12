'use client';
import {ARMY,recruitmentIssue} from '@/lib/recruitment-policy';
import {rivalBids} from '@/lib/ai-market';
import {useState} from 'react';
import {type Game,type Player,money} from '@/lib/game';
import {defaultDeal,quoteDeal,purchaseLoan,renewContract,type Deal} from '@/lib/transfers';
import {makeOffer,improveOffer,cancelOffer,signOffer,openOfferFor,myOffers,availableFunds,dealOf,STATUS_LABEL,REASON_LABEL,isOpen,type Offer} from '@/lib/transfer-offers';
import {askingPrice} from '@/lib/market-value';
import {DEFAULT_OFFER_RULES} from '@/lib/offer-ledger';
import {marketKnowledge,priceText,valueForRating} from '@/lib/scouting';
type Act=(fn:(g:Game)=>Game,success?:string)=>void;
const STAGE:Record<string,string>={club:'판매 구단과 이적료 협상',player:'선수와 개인 조건 협상'};
/** One offer: status, stage, deadline, terms, reservation, the other side's counter, and the actions that finish it here. */
export function OfferCard({g,o,act,compact}:{g:Game;o:Offer;act:Act;compact?:boolean}){
 const p=g.players.find(x=>x.id===o.target),d=dealOf(o.terms),open=isOpen(o);
 const last=[...o.history].reverse().find(h=>h.event!=='submitted'&&h.event!=='revised');
 return <div className={'offer-card offer-'+o.status}>
  <div className="offer-head"><b>{p?.name||o.target}</b><span className="offer-status">{STATUS_LABEL[o.status]}</span></div>
  <p className="offer-line">{open&&<span>{STAGE[o.stage]} · </span>}<span>{`협상 ${o.round}/${DEFAULT_OFFER_RULES.maxRounds}회`}</span>{open&&<> · <span>기한</span> <b>{o.status==='agreed'?o.expires:o.deadline}</b></>}</p>
  <p className="offer-line"><span>이적료</span> <b>{money(d.fee)}</b> · <span>주급</span> <b>{money(d.wage)}</b>{open&&<> · <span>예약</span> <b>{money(o.reserve.budget)}</b></>}</p>
  {o.status==='countered'&&o.counter&&<p className="offer-counter">{o.stage==='club'?`판매 구단 요구 이적료 ${money(o.counter.fee)}`:`선수 요구 주급 ${money(o.counter.wage)}`}{o.reason&&<><br/><small>{REASON_LABEL[o.reason]}</small></>}</p>}
  {!open&&o.reason&&<p className="offer-reason">{REASON_LABEL[o.reason]}</p>}
  {!compact&&last&&open&&o.status==='pending'&&<p className="data-note">{last.day} · {last.event==='accepted'?'앞 단계 합의':''}</p>}
  {open&&<div className="offer-actions">
   {o.status==='countered'&&<button type="button" className="primary" disabled={!!g.match} onClick={()=>act(x=>improveOffer(x,o.id),'요구 조건으로 다시 제안했습니다.')}>요구 조건 수락</button>}
   {o.status==='agreed'&&<button type="button" className="primary" disabled={!!g.match} onClick={()=>act(x=>signOffer(x,o.id),'계약을 완료했습니다.')}>계약 서명</button>}
   <button type="button" className="secondary" disabled={!!g.match} onClick={()=>act(x=>cancelOffer(x,o.id),'제안을 철회했습니다.')}>제안 철회</button>
  </div>}
 </div>;
}
export function TransferDeal({g,p,act}:{g:Game;p:Player;act:Act}){
 const price=p.teamId!==g.teamId?askingPrice(g,p,g.teamId):undefined,know=marketKnowledge(g,p),hidden=know.source!=='true';
 // In report mode the starting fee comes from the report's price range, never from the hidden true value.
 const est=know.range?valueForRating(Math.round((know.range[0]+know.range[1])/2)):0;
 const [d,setD]=useState<Deal>(()=>{const base=defaultDeal(p);if(p.teamId==='FREE'||!price)return base;return hidden?{...base,fee:est,purchase:est}:{...base,fee:price.ask};});
 const q=quoteDeal(p,d);
 function field(key:keyof Deal,label:string,min=0,max=1e12){return <label key={key}>{label}<input type="number" className="text-input" value={Number(d[key])} min={min} max={max} onChange={e=>setD({...d,[key]:Number(e.target.value)})}/></label>;}
 if(g.teamId===ARMY||p.teamId===ARMY)return null;
 const issue=g.career?.sandbox?null:recruitmentIssue(g,p);const owned=p.teamId===g.teamId,c=g.finance?.contracts.find(x=>x.player===p.id&&x.club===g.teamId);
 if(owned)return c?<section className="bid-panel"><h3>계약 · {c.end}까지</h3><p>{c.loan?`임대 만료 ${c.loan.until} · 완전 영입 ${money(c.loan.purchase)}`:`주급 ${money(c.wage)} · 재판매 ${c.sellOn}%`}</p>{c.loan?<button className="secondary full" onClick={()=>act(x=>purchaseLoan(x,p.id),'완전 영입했습니다.')}>완전 영입 옵션 행사</button>:<button className="secondary full" onClick={()=>act(x=>renewContract(x,p.id),'3년 재계약했습니다.')}>3년 재계약 · 주급 10% 인상</button>}</section>:null;
 const open=openOfferFor(g,p.id),funds=availableFunds(g),bids=rivalBids(g,p);
 return <section className="bid-panel"><h3>계약 협상</h3>{issue&&<p className="red-text">{issue}</p>}
  {price&&p.teamId!=='FREE'&&<div className="affiliation-card price-card"><b>판매 구단 요구 가격</b>
   {hidden?<p>{priceText(g,p)}<br/><small>관찰 보고서 기준 추정입니다. 실제 요구액은 제안에 대한 답변으로 확인합니다.</small></p>:<><p><strong>{money(price.ask)}</strong> <small>{`최저 ${money(price.floor)}`}</small></p>
   <ul className="price-factors">{price.factors.map(f=><li key={f.key}><span>{f.label}</span> <b>{`×${f.factor.toFixed(2)}`}</b></li>)}</ul>
   <small>{price.estimated?`계약 기록 없음 · 남은 기간 ${price.years.toFixed(1)}년으로 추정`:`계약 ${price.end}까지 · 남은 ${price.years.toFixed(1)}년`}</small></>}</div>}
  {bids.length>0&&<div className="affiliation-card"><b>경쟁 구단의 제안</b>{bids.map(b=><p key={b.team.id}>{b.team.short} · {hidden?<span>제안 금액 비공개</span>:<>이적료 {money(b.fee)} / 주급 {money(b.wage)}</>}<br/><small>{b.expires}까지 검토</small></p>)}</div>}
  {open?<OfferCard g={g} o={open} act={act}/>:<>
  <label>계약 방식<select className="text-input" value={d.kind} onChange={e=>setD({...d,kind:e.target.value as Deal['kind'],fee:p.teamId==='FREE'&&e.target.value==='permanent'?0:Math.ceil((price&&!hidden?price.ask:p.teamId==='FREE'?0:d.fee)*(e.target.value==='loan'?.15:1))})}><option value="permanent">완전 이적</option><option value="loan">임대</option></select></label><div className="deal-grid">{field('fee',d.kind==='loan'?'임대료 (€)':'이적료 (€)')}{field('wage','주급 (€)')}{field('signing','계약금 (€)')}{field('agentRate','에이전트 수수료 (%)',1,15)}<label>분할 납부<select className="text-input" value={d.months} onChange={e=>setD({...d,months:Number(e.target.value)})}>{[0,6,12,24].map(n=><option key={n} value={n}>{n?n+'개월':'일시불'}</option>)}</select></label>{!!d.months&&field('upfront','선지급 비율 (%)',25,100)}{field('years','계약 기간 (년)',1,5)}{field('sellOn','재판매 이적료 배분 (%)',0,50)}{field('appearance','출전 달성 옵션 (€)')}{field('appearanceTarget','필요 출전 수',1,300)}{field('goal','득점 달성 옵션 (€)')}{field('goalTarget','필요 득점 수',1,300)}</div><label className="checkbox-label"><input type="checkbox" checked={d.extension} onChange={e=>setD({...d,extension:e.target.checked})}/>구단의 1년 연장 옵션</label>{d.kind==='loan'&&<><div className="deal-grid">{field('loanMonths','임대 기간 (6·12개월)',6,12)}{field('purchase','완전 영입 금액 (€)')}</div><label className="checkbox-label"><input type="checkbox" checked={d.obligation} onChange={e=>setD({...d,obligation:e.target.checked})}/>만료 시 의무 영입</label></>}
  <p>지금 지출 <b>{money(q.cash)}</b><br/>보장 예산 <b>{money(q.guaranteed)}</b><br/>에이전트 <b>{money(q.agent)}</b></p>
  {!g.career?.sandbox&&<p className="data-note">{`사용 가능 예산 ${money(funds.budget)} · 진행 중인 제안 예약 ${money(funds.reserved.budget)}`}</p>}
  <p className="data-note">제안하면 보장 예산이 예약되고, 판매 구단(자유 계약 선수는 선수)이 3일 안에 답합니다. 합의 뒤 7일 안에 서명해야 하며 협상은 3회까지입니다. 달성하기 어려운 옵션은 제안 가치가 낮게 평가됩니다.</p>
  <button className="primary full" disabled={!!g.match||!!issue} onClick={()=>act(x=>makeOffer(x,p.id,d),'제안을 보냈습니다.')}>제안 보내기</button></>}
  {!open&&myOffers(g).filter(o=>o.target===p.id&&!isOpen(o)).slice(-1).map(o=><OfferCard key={o.id} g={g} o={o} act={act} compact/>)}
 </section>;
}
export function ContractLedger({g,act}:{g:Game;act?:Act}){const p=g.finance?.payments.filter(p=>p.club===g.teamId&&!p.paid)||[];const offers=myOffers(g),open=offers.filter(isOpen),funds=availableFunds(g);
 return <section className="panel career-section"><h2>이적 계약 · 지급 예정</h2>
  {act&&<div className="offer-board"><h3>{`진행 중인 영입 제안 ${open.length}건`}</h3>{!g.career?.sandbox&&<p className="muted">{`예산 ${money(g.budget)} · 예약 ${money(funds.reserved.budget)} · 사용 가능 ${money(funds.budget)}`}</p>}
   {open.length?<div className="offer-list">{open.map(o=><OfferCard key={o.id} g={g} o={o} act={act} compact/>)}</div>:<p className="muted">진행 중인 제안이 없습니다.</p>}
   {offers.some(o=>!isOpen(o))&&<details><summary>끝난 제안</summary><div className="offer-list">{offers.filter(o=>!isOpen(o)).slice(-8).reverse().map(o=><OfferCard key={o.id} g={g} o={o} act={act} compact/>)}</div></details>}</div>}
  <p>남은 분할금 <b>{money(p.reduce((s,p)=>s+p.amount,0))}</b> · {p.length}회</p>{p.slice(0,12).map(x=><div className="international-fixture" key={x.id}><span>{x.due}</span><span>{g.players.find(p=>p.id===x.player)?.short}</span><b>{money(x.amount)}</b></div>)}<details><summary>최근 정산 내역</summary>{g.finance?.ledger.filter(x=>x.club===g.teamId).slice(0,20).map(x=><p key={x.id}>{x.day} · {x.text} · {money(x.amount)}</p>)}</details></section>;}
