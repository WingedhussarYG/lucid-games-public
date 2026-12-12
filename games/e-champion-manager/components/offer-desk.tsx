'use client';
import {Agency,Bid,type Listing} from './free-agency';
import {lexicon} from './market-words';
import {useLanguage as useMarketLanguage} from './language-provider';
import {wageDemand} from '@/lib/market-offers';
import {knownOf} from '@/lib/scouting';

// Backlog MK-01/02: the offers this manager sent. Open offers with their reserved fee and answer day; answers with
// the reason; withdraw, or offer again at the wage the player named (at most three rounds per player and season).
import {Handshake} from 'lucide-react';
import type {GameState} from '@/lib/types';
import {offerRoom,makeOffer,withdrawOffer,markOffersSeen,answeredOffers,OFFER_STATUS,OFFER_KIND,MAX_ROUNDS,MAX_PENDING} from '@/lib/market-offers';
import {dateLabel} from '@/lib/engine';
import {nameOf} from '@/lib/catalog';
import {usd} from './game-ui';
import {PROMISE_RULE} from '@/lib/role-promises';
import './work-home.css';

type Props={game:GameState;change:(fn:(s:GameState)=>void,notice?:string)=>void;disabled?:boolean};
export function OfferDesk({game:s,change,disabled}:Props){
 const list=(s.offers?.list||[]).filter(o=>o.year===s.year).slice(0,20);
 const t=lexicon(useMarketLanguage());
 if(s.mode!=='manager')return null;
 const pool=s.players.filter(p=>!p.team||p.team===s.club||Number(p.contractEnd?.slice(0,4))===s.year).sort((a,b)=>Number(b.team===s.club)-Number(a.team===s.club));
 const rows:Listing[]=pool.map(p=>{
  const k=knownOf(s,p),own=p.team===s.club,active=s.offers?.list.find(o=>o.player===p.id&&o.status==='pending');
  return {id:p.id,tab:p.team?'watch':'market',name:p.handle,pos:p.role,rating:String(k.current??k.range?.join('–')??'?'),own,end:p.contractEnd||'',ask:usd(wageDemand(s,p,own?'renew':'transfer')),status:active?.status,detail:p.team?nameOf(p.team):'',rivals:active?.rival?1:0};
 });
 for(const o of s.offers?.list||[])if(o.year===s.year&&(!o.from||o.kind==='renew'))rows.push({id:o.id,tab:o.status==='pending'?'mine':'results',name:o.handle,pos:s.players.find(p=>p.id===o.player)?.role||'—',status:o.status,ask:usd(o.salary)+' × '+o.years,detail:o.reason||'',deadline:o.status==='pending'?dateLabel({year:s.year,day:o.respondBy}):undefined,rivals:o.rival?1:0});
 const room=offerRoom(s),unread=answeredOffers(s).length,day=(d:number)=>dateLabel({year:s.year,day:d});
 return <section className="panel offer-desk" aria-label="영입 제안" data-offers={list.length}>
  <Agency rows={rows} detail={r=>{
   const o=s.offers?.list.find(v=>v.id===r.id),p=s.players.find(v=>v.id===(o?.player||r.id));
   if(o?.status==='pending')return <button type="button" disabled={disabled} onClick={()=>change(g=>withdrawOffer(g,o.id))}>{t('retract')}</button>;
   if(!p||r.status==='pending'||(p.team&&p.team!==s.club)||o&&o.status!=='rejected')return null;
   const own=p.team===s.club,kind=own?'renew':'transfer';
   return <Bid salary={o?.ask||wageDemand(s,p,kind)} own={own} es disabled={disabled} onOffer={(salary,years,b,pr)=>change(g=>{makeOffer(g,p.id,kind,salary,years,pr===1?'rotation':pr===2?'starter':pr===3?'prospect':undefined);})}/>;
  }}/>
  <div className="panel-title"><h3><Handshake size={17}/> 영입 제안</h3><span className="tag">답변 대기 {room.reserved.count} / {MAX_PENDING}</span>{unread>0&&<button type="button" className="secondary" disabled={disabled} onClick={()=>change(markOffersSeen,'답변을 확인했습니다.')}>답변 {unread}건 확인 완료</button>}</div>
  {!s.sandbox&&<div className="offer-room"><span>예약된 금액 <b>{usd(room.reserved.fee)}</b></span><span>예약 뒤 쓸 수 있는 잔액 <b>{usd(room.cash)}</b></span><span>예약 뒤 영입 예산 <b>{usd(Math.max(0,room.budget))}</b></span><span>예약 뒤 급여 여유 <b>{usd(room.wageRoom)}</b></span></div>}
  {list.map(o=><div key={o.id} className="offer-row" data-offer-status={o.status}>
   <div className="offer-main"><strong><span translate="no">{o.handle}</span> · {OFFER_KIND[o.kind]} · {OFFER_STATUS[o.status]}</strong>
    <span>{o.from&&o.kind!=='renew'?nameOf(o.from):o.kind==='renew'?'우리 구단':'자유계약'} · 연봉 {usd(o.salary)} · {o.years}시즌 · 이적료·계약금 {usd(o.fee)}</span><span>{o.round}/{MAX_ROUNDS}차</span>{o.promise&&<span>{PROMISE_RULE[o.promise].label}</span>}
    {o.status==='pending'&&<span>답변 예정 {day(o.respondBy)}</span>}
    {o.status==='pending'&&o.rival&&<span className="offer-reason">다른 구단도 이 선수에게 관심이 있습니다. 조건이 낮으면 그쪽을 고를 수 있습니다.</span>}
    {o.reason&&o.status!=='pending'&&<span className="offer-reason">{o.reason}</span>}</div>
   <div className="work-actions">
    {o.status==='pending'&&<button type="button" className="secondary" disabled={disabled} onClick={()=>change(t=>withdrawOffer(t,o.id),'제안을 철회했습니다. 예약을 해제했습니다.')}>철회</button>}
    {o.status==='rejected'&&o.ask&&o.round<MAX_ROUNDS&&!list.some(x=>x.player===o.player&&x.status==='pending')&&<button type="button" disabled={disabled} onClick={()=>change(t=>{makeOffer(t,o.player,o.kind,o.ask!,o.years,o.promise);},'새 조건으로 다시 제안했습니다.')}>요구 연봉 {usd(o.ask)}으로 다시 제안</button>}
   </div>
  </div>)}
 </section>;
}
