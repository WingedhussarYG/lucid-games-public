'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {RoyalRewardStatus} from './royal-rewards';
import {dualName} from '@/lib/place-names';
import {WarehousePanel} from './warehouse';
import {NumberInput} from '@/components/ui/number-input';
import {useState,useMemo} from 'react';
import {useTradeRoutes,TradeRouteStatus,cargoRouteOrigins} from './trade-route-ready';
import {Game,Action,used,capacity,price} from '@/lib/game';
import {goods,products,commodityCategories,marketGoods,productOrigins,culturalTradeBan} from '@/lib/commodities';
import {ports} from '@/lib/world';
import {availableGoods,goodsRestriction} from '@/lib/economy';
import {languageBlocked,languageNotice} from '@/lib/languages';
import {tariffs,territoryLabel} from '@/lib/nations';
import {negotiationOdds,bulkSaleQuote,saleTotal,tradeRouteKm,tradeSettlementQuote,affordableTradeQuantity} from '@/lib/trade';
import {marketItem,MARKET_TICK_MS,marketRefreshQuote} from '@/lib/market-stock';
import {GoodsArt} from './ship-art';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
const fmt=(n:number)=>n.toLocaleString('ko-KR');
const clock=(at:number)=>new Date(at).toLocaleTimeString('ko-KR',{timeZone:'Asia/Seoul',hour:'2-digit',minute:'2-digit',hour12:false});
type Props={s:Game;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>};
export function TradePanel({s,disabled,act}:Props){
 const {t:uiText,m:uiMessage,number:fmt,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();const clock=(at:number)=>new Date(at).toLocaleTimeString(uiLocale,{timeZone:'Asia/Seoul',hour:'2-digit',minute:'2-digit',hour12:false});
 const [side,setSide]=useState<'buy'|'sell'>('buy'),[category,setCategory]=useState('전체'),[selected,setSelected]=useState<{good:number;side:'buy'|'sell';port:number}|null>(null),[qty,setQty]=useState(1),[pending,setPending]=useState(false),[bulk,setBulk]=useState<{port:number;fleet:string}|null>(null);
 const saleRoutes=useTradeRoutes(s.port,side==='sell'?cargoRouteOrigins(s):[],1);
 const refresh=marketRefreshQuote(s),p=ports[s.port],local=marketGoods(p),available=availableGoods(s),locked=disabled||languageBlocked(s)||pending,held=s.cargo.map((n,i)=>n?i:-1).filter(i=>i>=0),listed=side==='buy'?local:held;
 const batch=useMemo(()=>side==='sell'&&saleRoutes.ready?bulkSaleQuote(s):null,[s,side,saleRoutes.ready]);
 const bulkLocked=locked||!!s.negotiation||!batch?.quantity||!saleRoutes.ready;
 async function sellBulk(){if(!bulk||bulkLocked)return;setPending(true);try{if(await act({type:'sellCargo',index:bulk.port,fleetId:bulk.fleet}))setBulk(null);}finally{setPending(false);}}
 const maxFor=(i:number,sell:boolean)=>{const item=marketItem(s,i);return sell?culturalTradeBan(p,i)?0:Math.min(s.cargo[i],item.demand):available.includes(i)?Math.max(0,Math.min(item.stock,capacity(s)-used(s),affordableTradeQuantity(s,i,Math.min(item.stock,capacity(s)-used(s))))):0;};
 const open=(i:number)=>{setSelected({good:i,side,port:s.port});setQty(1);};
 const i=selected?.good??0,sell=selected?.side==='sell',max=selected?maxFor(i,sell):0,valid=Number.isInteger(qty)&&qty>=1&&qty<=max,total=sell&&!saleRoutes.ready?0:tradeSettlementQuote(s,i,valid?qty:0,sell).total;
 async function trade(amount:number){if(!selected||locked||amount<1||amount>max)return;setPending(true);try{if(await act({type:'trade',index:i,qty:amount,mode:selected.side}))setSelected(null);}finally{setPending(false);}}
 return <>
  <div className="section-title"><span className="eyebrow">{uiText("MERCHANT EXCHANGE")}</span><h1>{uiMessage("{0} 교역소",[dualName(p)])}</h1><p>{uiMessage("{0} · 관세 {1}% · 보유금 {2} D",[territoryLabel(p.id),Math.round(tariffs(s).rate*100),fmt(s.gold)])}</p></div>
  <RoyalRewardStatus s={s}/><div className="trade-tools"><span>{uiText("함대 화물 ")}<b>{uiText(used(s))} / {uiText(capacity(s))}</b></span><span>{uiText("품목을 눌러 거래 수량 선택")}</span></div>
  <p className={languageBlocked(s)?'notice':'muted'}>{uiText(languageNotice(s))}</p>
  <div className="trade-side-switch" aria-label={uiText("교역 물품 구분")}><button aria-pressed={side==='buy'} onClick={()=>{setSide('buy');setCategory('전체');setSelected(null);}}>{uiMessage("교역소 판매품 · {0}종",[local.length])}</button><button aria-pressed={side==='sell'} onClick={()=>{setSide('sell');setCategory('전체');setSelected(null);}}>{uiMessage("내 함대 화물 · {0}종",[held.length])}</button></div>
  {side==='sell'&&<div className="notice"><button className="gold" disabled={bulkLocked} onClick={()=>setBulk({port:s.port,fleet:s.activeFleet})}>{uiText("화물 일괄 판매")}</button><p>{uiText("현재 함대의 판매 가능한 모든 품목을 개별 협상 없이 정산합니다. 거래 금지품과 수요 초과분은 화물칸에 남습니다.")}</p>{batch&&<small>{uiMessage("{0}종 · {1}개 · 예상 대금 {2} D",[batch.items.length,fmt(batch.quantity),fmt(batch.total)])}</small>}</div>}
  <Dialog open={!!bulk&&bulk.port===s.port&&bulk.fleet===s.activeFleet&&!s.negotiation} onOpenChange={open=>{if(!open&&!pending)setBulk(null);}}><DialogContent showCloseButton={!pending}><DialogHeader><DialogTitle>{uiText("현재 함대의 화물을 일괄 판매할까요?")}</DialogTitle><DialogDescription>{uiText("품목 분류 필터와 관계없이 판매 가능한 화물을 모두 정산합니다. 창고와 다른 함대의 화물은 포함하지 않습니다.")}</DialogDescription></DialogHeader><p>{uiMessage("{0}종 · {1}개 · 예상 대금 {2} D",[batch?.items.length??0,fmt(batch?.quantity??0),fmt(batch?.total??0)])}</p><p>{uiMessage("판매 후 남는 화물 {0}개",[fmt(batch?.remaining??0)])}</p><button className="gold" disabled={bulkLocked} onClick={sellBulk}>{uiText("일괄 판매 확정")}</button></DialogContent></Dialog>
  <p className="market-schedule">{uiMessage("재고·매입 가능량은 30분마다 일괄 갱신 · 소진 품목도 같은 시각에 보충{0}",[s.markets[s.port]&&` · 다음 변동 ${clock((s.markets[s.port].epoch+1)*MARKET_TICK_MS)} (한국 시간)`])}</p>
  <button disabled={locked||!refresh.remaining||s.gold<refresh.cost||!!s.negotiation} onClick={()=>act({type:'resetMarket'})}>{uiMessage("교역소 갱신 · {0} D · {1}/3회 남음",[fmt(refresh.cost),refresh.remaining])}</button><p className="muted">{uiText("수동 갱신은 30분마다 3회, 비용은 500·1,000·2,000 D입니다. 같은 품목의 구매·판매 협상은 각각 자연 갱신마다 한 번만 제안될 수 있습니다. 협상을 취소해도 기회는 복구되지 않습니다.")}</p><div className="category-filters"><button aria-pressed={category==='전체'} onClick={()=>setCategory('전체')}>{uiText("전체")}</button>{commodityCategories.filter(c=>listed.some(i=>products[i].category===c)).map(c=><button key={c} aria-pressed={category===c} onClick={()=>setCategory(c)}>{uiText(c)}</button>)}</div>
  {side==='sell'&&!saleRoutes.ready?<TradeRouteStatus state={saleRoutes}/>:<div className="goods-grid trade-goods">{listed.filter(i=>category==='전체'||products[i].category===category).map(i=>{const x=marketItem(s,i),selling=side==='sell',count=selling?s.cargo[i]:x.stock,refill=selling?x.demandAt:x.stockAt;return <button className="good trade-good" key={i} onClick={()=>open(i)} aria-label={uiFormat("{0} {1} 수량 선택",[goods[i],selling?'판매':'구매'])}>
   <GoodsArt index={i} name={goods[i]}/><small>{uiText(products[i].specialty?'◆ 고가 특산품 · ':'')}{uiText(products[i].category)}</small><h2>{uiText(goods[i])}</h2>
   <div className="quote"><span>{uiText(selling?'매각 단가':'구매 단가')}</span><b>{uiText(fmt(tradeSettlementQuote(s,i,1,selling).total))}{uiText(" D")}</b></div>
   <div className="quote market-count"><span>{uiText(selling?'함대 보유':'교역소 재고')}</span><b>{uiMessage("{0}개",[fmt(count)])}</b></div>
   <small>{uiText(selling?culturalTradeBan(p,i)||`교역소 매입 가능 ${fmt(x.demand)}개`:`내 함대 보유 ${fmt(s.cargo[i])}개`)}</small>
   {uiText(refill>0&&<small className="stock-empty">{uiMessage("{0} 일괄 보충 (한국 시간)",[clock(refill)])}</small>)}
   {uiText(!selling&&!available.includes(i)&&<small className="unlock-note">{uiText(goodsRestriction(s,i))}</small>)}
   <span className="trade-open-label">{uiText(selling?'판매 수량 선택':'구매 수량 선택')}</span>
  </button>;})}</div>}
  {uiText(!listed.length&&<p className="notice">{uiText("판매할 화물이 없습니다. 교역소 판매품에서 물품을 구매하세요.")}</p>)}
  <Dialog open={!!selected&&selected.port===s.port&&!s.negotiation&&(!sell||saleRoutes.ready)} onOpenChange={open=>{if(!open&&!pending)setSelected(null);}}><DialogContent className="trade-quantity-dialog" showCloseButton={!pending}><DialogHeader><DialogTitle>{uiText(goods[i])} {uiText(sell?'판매':'구매')}</DialogTitle><DialogDescription>{uiMessage("{0} 재고·적재 공간·보유금 범위에서 거래할 수 있습니다.",[sell?'보유 화물을 교역소에 판매합니다.':'교역소 재고를 함대에 싣습니다.'])}</DialogDescription></DialogHeader>
   <div className="trade-limit"><span>{uiMessage("교역소 {0} ",[sell?'매입 가능':'재고'])}<b>{uiText(fmt(sell?marketItem(s,i).demand:marketItem(s,i).stock)+'개')}</b></span><span>{uiText(sell?'함대 보유':'남은 적재 공간')} <b>{uiMessage("{0}개",[fmt(sell?s.cargo[i]:Math.max(0,capacity(s)-used(s)))])}</b></span><span>{uiText("이번 거래 가능 ")}<b>{uiMessage("{0}개",[fmt(max)])}</b></span></div>
   <label className="trade-quantity-label">{uiText("거래 수량")}<NumberInput aria-label={uiText("거래 수량")} min={1} max={Math.max(1,max)} value={qty} onValueChange={setQty}/></label>
   <input aria-label={uiText("거래 수량 조절")} type="range" min="1" max={Math.max(1,max)} value={Math.max(1,Math.min(max,qty||1))} disabled={!max||locked} onChange={e=>setQty(Number(e.target.value))}/>
   <div className="trade-quantity-shortcuts">{[1,10,50].map(n=><button key={n} disabled={n>max||locked} onClick={()=>setQty(n)}>{uiMessage("{0}개",[n])}</button>)}<button disabled={!max||locked} onClick={()=>setQty(max)}>{uiMessage("최대 {0}개",[fmt(max)])}</button></div>
   <div className="trade-total"><span>{uiMessage("협상 전 {0} · 관세 포함",[sell?'수령액':'결제액'])}</span><strong>{uiText(fmt(total))}{uiText(" D")}</strong></div>
   <small className="trade-origin">{uiText(sell&&saleRoutes.ready&&s.cargoLots[i]?.length?s.cargoLots[i].map(l=>`${ports[l.port].name} ${l.qty}개 · 해상 ${Math.round(tradeRouteKm(l.port,s.port)).toLocaleString(uiLocale)} km`).join(' / '):productOrigins(i))}</small>
   <small>{uiMessage("협상 제안 {0}% · 협상 성공 {1}%",[Math.round(negotiationOdds(s,i).offer*100),Math.round(negotiationOdds(s,i).success*100)])}</small>
   {uiText(max===0&&<p className="notice">{uiText(!sell&&!available.includes(i)?goodsRestriction(s,i):sell?culturalTradeBan(p,i)||(marketItem(s,i).demand===0?'교역소 매입 한도 소진 · 갱신 후 판매할 수 있습니다.':'판매할 화물이 없습니다.'):marketItem(s,i).stock===0?'재고가 소진됐습니다. 재입고를 기다리세요.':'적재 공간이나 두카트가 부족합니다.')}</p>)}
   <div className="trade-dialog-actions"><button className="gold" disabled={locked||!valid} onClick={()=>trade(qty)}>{uiMessage("{0}개 {1}",[fmt(qty||0),sell?'판매':'구매'])}</button><button disabled={locked||!max} onClick={()=>trade(max)}>{uiMessage("{0} {1} · {2}개",[sell&&max===s.cargo[i]?'전량':!sell&&max===marketItem(s,i).stock?'재고 전량':'가능 수량 전부',sell?'판매':'구매',fmt(max)])}</button></div>
  </DialogContent></Dialog>
  <p className="notice">{uiText("원산지에서 해상 항로가 멀수록 판매 가격이 높아집니다. 육로와 운하를 제외한 바닷길을 기준으로 하며, 카리브와 동아시아·동남아 사이 교역에 가장 높은 거리 보너스를 적용합니다. 같은 항구에서 다시 판매하면 구매 원가의 90% 이하로 정산합니다.")}</p>
  <WarehousePanel s={s} disabled={locked} act={act}/>
 </>;
}
