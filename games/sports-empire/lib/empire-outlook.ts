// Read-only views for the player's decisions: the cash outlook of headquarters and each club (three scenarios), what a
// decision would do before it is taken, a report by sport, why internal support is allocated the way it is, how fresh
// the linked careers' snapshots are, and the reasons a multi-week advance stops early. Nothing here changes the state
// except afterWeek(), which records the stop and the forecast check on the state it is given.
import type {State,NativeClub,Link,Sport} from './empire-game';
import {financeSnapshot,distressStage,ownerShare,STAGE_RULES} from './empire-finance';
import {linkedOwnership} from './enterprise';
import {holdingValue,distributionRate} from './empire-sandbox';
import {clubDistribution} from './empire-clubs';
import {footballAssetShare} from './football-rules';
import {SUPPORT_RULES,supportStatus,supportCap,supportEfficiency,supportActive} from './parent-support';
export const OUTLOOK_RULES={band:.3,sample:26,horizons:[4,13,26,52],runwayWarn:4,contractWarn:4,log:26,fresh:7,aging:30};
export type Scenario='conservative'|'base'|'optimistic';
const mean=(a:number[])=>a.length?a.reduce((n,x)=>n+x,0)/a.length:0;
const native=(s:State)=>s.clubs.filter(c=>!linkedOwnership(s,c));
const shortRate=(c:NativeClub)=>c.acquisition?.kind==='management'?0:c.acquisition?.kind==='foundation'?1:distributionRate(c);
const scale=(n:number,k:Scenario)=>k==='base'?n:n*(k==='optimistic'?(n>=0?1+OUTLOOK_RULES.band:1-OUTLOOK_RULES.band):(n>=0?1-OUTLOOK_RULES.band:1+OUTLOOK_RULES.band));
export function clubOutlook(s:State,c:NativeClub){
 const reports=c.operations?.reports||[],sample=reports.slice(0,OUTLOOK_RULES.sample),avg=mean(sample.map(r=>r.profit)),group=mean(sample.map(r=>r.groupProfit));
 const left=c.expired?0:c.acquisition?.expires?Math.max(0,c.acquisition.expires-s.week+1):Infinity,q=clubDistribution(c);
 return {id:c.id,name:c.name,sport:c.sport,treasury:c.treasury??0,avg:Math.round(avg),group:Math.round(group),weeksLeft:left,expires:c.acquisition?.expires,recoverable:q.amount,rate:shortRate(c),samples:sample.length};
}
// Recurring weekly cash of headquarters. Club profits stay in the clubs until the player withdraws them.
export function hqFlow(s:State){
 const b=financeSnapshot(s),enterprise=s.enterprise?.lastProfit||0,overhead=100000+s.clubs.length*25000;
 // The old weekly return on internal support was replaced by the clubs' own season dividends (irregular, not a weekly flow).
 const support=0;
 return {enterprise,support,overhead,interest:b.interest,net:enterprise+support-overhead-b.interest};
}
export type Planned={week:number;label:string;amount:number;kind:'fixed'|'conditional'|'reserved';club?:string};
// Known future events: 'fixed' will happen, 'conditional' depends on someone else, 'reserved' is money already set aside.
export function plannedEvents(s:State):Planned[]{
 const out:Planned[]=[];
 for(const c of native(s))if(c.acquisition?.expires&&!c.expired)out.push({week:c.acquisition.expires+1,label:'운영 계약 만료 · 주간 배분 종료',amount:0,kind:'fixed',club:c.name});
 for(const c of s.clubs)if(c.board)out.push({week:c.board.week+1,label:'공동 의결 · 부결 시 투자금 환급',amount:c.board.cost,kind:'conditional',club:c.name});
 for(const c of s.coupons?.list||[])if(c.status==='pending')out.push(c.se?.hold?{week:Math.max(s.week,c.expiresWeek),label:'확인 필요 · 이행 기록이 없음을 확인하면 약정 대기금 환불',amount:c.amount,kind:'reserved',club:c.clubName}:{week:c.expiresWeek,label:'지원 약정 이행 수령이 없으면 약정 대기금 환불',amount:c.amount,kind:'reserved',club:c.clubName});
 const d=s.finance?.distress;if(d?.stage===2&&d.repayDue)out.push({week:d.repayDue,label:'채권단 상환 요구 기한',amount:-Math.max(0,(d.repayTarget||0)-(d.repaid||0)),kind:'fixed'});
 if(d)out.push({week:d.deadline,label:['','약정 위반 해소 기한','워크아웃 졸업 기한','회생 계획 종료'][d.stage],amount:0,kind:'fixed'});
 const g=s.governance;if(g?.mode==='ceo'&&g.voteWeek)out.push({week:g.voteWeek,label:'주주총회 표 대결',amount:0,kind:'fixed'});
 return out.sort((a,b)=>a.week-b.week).slice(0,40);
}
// Cash and liquidity t weeks ahead. `change` previews a decision: a cash and debt change applied now.
export function projection(s:State,k:Scenario,change:{cash?:number;debt?:number}={}){
 const flow=hqFlow(s),clubs=native(s).map(c=>clubOutlook(s,c)),cash0=s.cash+(change.cash||0),debt=s.debt+(change.debt||0),rate=financeSnapshot(s).weeklyRate;
 const weekly=scale(flow.enterprise+flow.support,k)-flow.overhead-Math.round(debt*rate);
 const at=(t:number)=>{const cash=cash0+weekly*t,short=clubs.reduce((n,c)=>n+Math.max(0,-(c.treasury+scale(c.avg,k)*Math.min(t,c.weeksLeft)))*c.rate,0);return {week:s.week+t,cash:Math.round(cash),liquidity:Math.round(cash-short)};};
 let runway:number|null=null;for(let t=1;t<=52;t++)if(at(t).liquidity<0){runway=t;break;}
 return {weekly:Math.round(weekly),points:OUTLOOK_RULES.horizons.map(at),runway};
}
export function outlook(s:State){
 const clubs=native(s).map(c=>clubOutlook(s,c)),log=s.outlookLog||[],err=log.length?Math.round(mean(log.map(x=>Math.abs(x.actual-x.predicted)))):null;
 return {flow:hqFlow(s),clubs,scenarios:{conservative:projection(s,'conservative'),base:projection(s,'base'),optimistic:projection(s,'optimistic')},planned:plannedEvents(s),log,error:err,
  recoverable:clubs.reduce((n,c)=>n+c.recoverable,0),clubFlow:clubs.reduce((n,c)=>n+(c.weeksLeft>0?c.avg:0),0)};
}
export type DecisionKind='loan'|'repay'|'acquire'|'coupon'|'clubSupport'|'withdraw';
// The same numbers the finance screen shows, after a decision of this size, without taking it.
export function previewDecision(s:State,kind:DecisionKind,amount:number){
 const asked=Math.max(0,Math.round(Number(amount)||0)),b=financeSnapshot(s),recoverable=native(s).reduce((t,c)=>t+clubDistribution(c).amount,0);
 // a withdrawal can only bring back what the clubs can pay out now
 const n=kind==='withdraw'?Math.min(asked,recoverable):asked;
 const cash={loan:n,repay:-n,acquire:-n,coupon:-n,clubSupport:-n,withdraw:n}[kind],debt=kind==='loan'?n:kind==='repay'?-Math.min(n,s.debt):0;
 // Buying a club or setting money aside turns cash into another asset; a club grant leaves the books; a withdrawal moves club cash to headquarters.
 const assets=b.assets+(kind==='loan'?n:kind==='repay'?-n:0),liabilities=Math.max(0,b.liabilities+debt),equity=assets-liabilities,ratio=assets>0?liabilities/assets:liabilities>0?1:0;
 const before=projection(s,'base'),after=projection(s,'base',{cash,debt}),R=STAGE_RULES.covenant;
 const affordable=kind==='loan'?n<=b.loanAmount||!!s.sandbox:kind==='withdraw'||!!s.sandbox||s.cash+cash>=0;
 const risk=distressStage(s)?'stage':after.runway!==null&&after.runway<=OUTLOOK_RULES.runwayWarn?'runway':ratio>=R.debtRatio&&s.debt+debt>0?'covenant':ratio>=R.cureDebtRatio?'ratio':'';
 // SE-02: where the money sits before and after: headquarters, the group's share of club cash, coupons set aside.
 const club=kind==='clubSupport'?n:kind==='withdraw'?-n:0,reserve=kind==='coupon'?n:0,before13=before.points[1],after13=after.points[1];
 const split={hq:[s.cash,s.cash+cash],clubs:[b.clubCash,Math.max(0,b.clubCash+club)],reserve:[b.escrow,b.escrow+reserve],hq13:[before13.cash,after13.cash],
  // what leaves the group for good: a club grant stays in the club (group share), an acquisition becomes an asset, a coupon leaves once claimed
  becomes:kind==='acquire'?'asset':kind==='coupon'?'reserve':kind==='clubSupport'?'club':kind==='withdraw'?'hq':kind==='loan'?'debt':'debtDown'};
 return {amount:n,asked,recoverable,split,affordable,cash:s.cash+cash,liquidity:b.liquidity+cash,debt:s.debt+debt,equity,debtRatio:ratio,interest:Math.round((s.debt+debt)*b.weeklyRate),runwayBefore:before.runway,runwayAfter:after.runway,weeklyAfter:after.weekly,risk};
}
// SE-03: one row per sport. Payback is the weeks until what the group put in comes back at the current weekly group profit.
export const OBJECTIVES=['contend','rebuild','growth','cash'] as const;
export type Objective=typeof OBJECTIVES[number];
export type ClubObjective={goal:Objective;week:number;fans:number;value:number;wins:number;played:number;levels:number;distributed:number};
export const objectiveBase=(c:NativeClub,goal:Objective,week:number):ClubObjective=>({goal,week,fans:c.fans,value:Math.round(holdingValue(c)),wins:c.wins,played:c.played,levels:c.facilities+c.commercial+c.academy+c.staff,distributed:c.operations?.distributed||0});
export function objectiveReview(c:NativeClub,week:number){
 const o=c.objective;if(!o)return null;const weeks=Math.max(1,week-o.week),played=c.played-o.played,rate=played>0?(c.wins-o.wins)/played:0;
 const fans=o.fans>0?(c.fans-o.fans)/o.fans:0,value=o.value>0?(holdingValue(c)-o.value)/o.value:0,levels=c.facilities+c.commercial+c.academy+c.staff-o.levels,back=(c.operations?.distributed||0)-o.distributed,years=weeks/52;
 const score=o.goal==='contend'?rate/.55:o.goal==='rebuild'?(levels+Math.max(0,fans*10))/Math.max(1,years*2):o.goal==='growth'?Math.max(fans,value)/Math.max(.02,years*.08):back/Math.max(1,(c.acquisition?.cost||c.price)*.04*years);
 const progress=Math.max(0,Math.min(100,Math.round(score*100))),verdict=played<4&&weeks<8?'early':progress>=90?'onTrack':progress>=50?'mixed':'behind';
 return {goal:o.goal,weeks,progress,verdict,rate,fans,value,levels,back};
}
export function sportReport(s:State){
 const rows=new Map<Sport,{sport:Sport;clubs:number;invested:number;value:number;weekly:number;year:number;returned:number;support:number;negative:number;expiring:number;peak:number;goals:Partial<Record<Objective,number>>;progress:number[]}>();
 for(const c of native(s)){const o=c.operations,reports=o?.reports||[],r=rows.get(c.sport)??{sport:c.sport,clubs:0,invested:0,value:0,weekly:0,year:0,returned:0,support:0,negative:0,expiring:0,peak:0,goals:{},progress:[]};
  const review=objectiveReview(c,s.week);if(c.objective)r.goals[c.objective.goal]=(r.goals[c.objective.goal]||0)+1;if(review&&review.verdict!=='early')r.progress.push(review.progress);
  const year=reports.slice(0,52),quarters=[0,13,26,39].map(i=>year.slice(i,i+13).reduce((n,x)=>n+Math.max(0,x.revenue),0)),total=quarters.reduce((n,x)=>n+x,0);
  r.clubs++;r.invested+=c.acquisition?.cost??c.price;r.value+=holdingValue(c);r.weekly+=mean(reports.slice(0,OUTLOOK_RULES.sample).map(x=>x.groupProfit));r.year+=year.reduce((n,x)=>n+x.groupProfit,0);r.returned+=o?.distributed||0;r.support+=o?.support||0;
  if((c.treasury??0)<0)r.negative++;if(c.acquisition?.expires&&!c.expired&&c.acquisition.expires-s.week<=26)r.expiring++;r.peak=Math.max(r.peak,total>0?Math.max(...quarters)/total:0);rows.set(c.sport,r);}
 const list=[...rows.values()],total=list.reduce((n,r)=>n+r.value,0)||1;
 const out=list.map(r=>{const net=r.invested+r.support-r.returned,share=r.value/total;return {...r,progress:r.progress.length?Math.round(mean(r.progress)):null,weekly:Math.round(r.weekly),share,payback:r.weekly>0&&net>0?Math.ceil(net/r.weekly):net<=0?0:null,risks:[share>=.5&&list.length>1||share>=.999&&r.clubs>1?'concentration':'',r.negative?'shortfall':'',r.expiring?'expiry':'',r.peak>=.5?'seasonal':'',r.weekly<0?'loss':''].filter(Boolean)};}).sort((a,b)=>b.value-a.value);
 return {rows:out,hhi:Math.round(out.reduce((n,r)=>n+r.share*r.share,0)*10000),linked:s.links.length};
}
// SE-04: why each linked club gets what it gets from the internal support, and how old its snapshot is.
export function freshness(l:Link,now=Date.now()){
 const saved=Date.parse(l.snapshot.savedAt||''),synced=Date.parse(l.syncedAt||''),day=86400000,age=Number.isFinite(saved)?Math.max(0,Math.floor((now-saved)/day)):null,syncAge=Number.isFinite(synced)?Math.max(0,Math.floor((now-synced)/day)):null;
 const level=l.status?'flagged':age===null?'unknown':age<=OUTLOOK_RULES.fresh?'fresh':age<=OUTLOOK_RULES.aging?'aging':'stale';
 return {age,syncAge,level,revision:String(l.snapshot.revision||'').slice(0,8)||'—',origin:l.origin??'online',day:l.snapshot.day||''};
}
export function supportAllocation(s:State){
 const st=supportStatus(s),p=s.support,due=s.links.filter(l=>{const r=p?.links?.[l.id];return supportActive(l,r)&&r?.season!==st.season;}),share=due.length?st.pool/due.length:0;
 return {status:st,rows:s.links.map(l=>{const r=p?.links?.[l.id],cap=supportCap(l),eff=supportEfficiency(l,r?.paid||0),isDue=due.includes(l),amount=isDue&&st.eligible?Math.round(Math.min(share,cap)):0;
  const coupon=(s.coupons?.list||[]).find(c=>c.se?.linkId===l.id&&c.seasonKey==='S'+st.season);
  const reason=l.status?'flagged':r?.policy==='off'?'off':coupon?'coupon':r?.season===st.season?'paid':!st.eligible?(st.crisis?'crisis':st.streak<SUPPORT_RULES.periods?'streak':!st.reserveOk?'reserve':'profit'):amount>=cap?'cap':'share';
  return {id:l.id,name:l.snapshot.name,game:l.game,cap,efficiency:eff,amount,value:Math.round(amount*eff),reason,paid:r?.paid||0,fresh:freshness(l)};})};
}
// SE-01: reasons to stop a multi-week advance, from the week that just ended. Each is raised once, when it first becomes true.
export type HaltReason={code:string;name?:string};
export type Halt={week:number;from:number;requested:number;reasons:HaltReason[]};
export function haltReasons(prev:State,next:State):HaltReason[]{
 const out:HaltReason[]=[];if(next.sandbox)return out;
 const a=distressStage(prev),b=distressStage(next);if(next.finance?.gameOver)return out;
 if(a!==b)out.push({code:b>a?'stage-'+b:'stage-0'});
 const ga=prev.governance,gb=next.governance;if(gb?.mode==='ceo'){if(gb.dismissed&&!ga?.dismissed)out.push({code:'gov-dismissed'});else if((ga?.stage||0)!==gb.stage)out.push({code:gb.stage>(ga?.stage||0)?'gov-'+gb.stage:'gov-0'});}
 const fa=prev.finance,fb=next.finance;
 if(!b){if(fb?.liquidityWeeks&&!fa?.liquidityWeeks)out.push({code:'liquidity'});if(fb?.insolvencyWeeks&&!fa?.insolvencyWeeks)out.push({code:'equity'});if((fb?.lossWeeks||0)>=4&&(fa?.lossWeeks||0)<4)out.push({code:'loss'});}
 if(next.autoStop!=='off'){
  const low=(s:State)=>{const r=projection(s,'conservative').runway;return r!==null&&r<=OUTLOOK_RULES.runwayWarn;};
  if(!fb?.liquidityWeeks&&low(next)&&!low(prev))out.push({code:'runway'});
  for(const c of next.clubs){if(linkedOwnership(next,c)||!c.acquisition?.expires)continue;const left=c.acquisition.expires-next.week,was=prev.clubs.find(x=>x.id===c.id);
   if(c.expired&&!was?.expired)out.push({code:'contract-expired',name:c.name});else if(!c.expired&&left===OUTLOOK_RULES.contractWarn)out.push({code:'contract-soon',name:c.name});}
  const closed=(s:State)=>(s.coupons?.list||[]).filter(c=>c.status!=='pending').length;if(closed(next)>closed(prev))out.push({code:'coupon'});
 }
 return out;
}
// Called after each week of a multi-week advance. Records the forecast check, and the stop when the advance should end early.
export function afterWeek(prev:State,next:State,from:number,requested:number,last:boolean){
 if(!next.sandbox){const predicted=hqFlow(prev).net;(next.outlookLog??=[]).unshift({week:next.week,predicted:Math.round(predicted),actual:Math.round(next.cash-prev.cash)});next.outlookLog=next.outlookLog.slice(0,OUTLOOK_RULES.log);}
 const reasons=haltReasons(prev,next);if(!reasons.length)return false;
 next.halt={week:next.week,from,requested,reasons};return !last;
}
export const groupOwnerValue=(s:State)=>Math.round(financeSnapshot(s).equity*ownerShare(s));

// CM-07 as it applies to the group: what is cash now, what is set aside, what will certainly be paid, and what is only an
// estimate, over the next `weeks`. Income that depends on no contract (club profits, which stay in the clubs) and
// conditional events are not counted as certain; an operating contract earns nothing after it ends.
export function cashBuckets(s:State,weeks=13){
 const f=hqFlow(s),b=financeSnapshot(s),until=s.week+weeks,planned=plannedEvents(s);
 const running=(f.overhead+f.interest)*weeks,dated=planned.filter(e=>e.kind==='fixed'&&e.amount<0&&e.week<=until).reduce((n,e)=>n-e.amount,0);
 const est=f.enterprise+f.support,estimated={low:Math.round(scale(est,'conservative')*weeks),base:Math.round(est*weeks),high:Math.round(scale(est,'optimistic')*weeks)};
 const conditional=planned.filter(e=>e.kind==='conditional'&&e.week<=until).reduce((n,e)=>n+e.amount,0);
 // commitments in 'check needed' come back only once a fresh save is read, and the sandbox never moved the cash
 const refunds=s.sandbox?0:(s.coupons?.list||[]).filter(c=>c.status==='pending'&&!c.se?.hold&&c.expiresWeek<=until).reduce((n,c)=>n+c.amount,0);
 return {weeks,cash:s.cash,reserved:b.escrow,refunds,fixed:running+dated,running,dated,estimated,conditional,shortfall:b.clubShortfall,
  // what is left after everything certain, before any estimate
  committedFree:Math.round(s.cash-b.clubShortfall-running-dated)};
}
// SE-02: headquarters and clubs side by side for the base scenario. Group net cash = headquarters cash + the group's share
// of club cash + coupons set aside - what the group must cover for clubs in deficit. Moving money between headquarters and
// a club (support, withdrawal) changes the two sides and leaves the total as it was, apart from the owner's share.
export function reconciliation(s:State,k:Scenario='base'){
 const p=projection(s,k),clubs=native(s),reserve=financeSnapshot(s).escrow;
 const at=(t:number,hq:number)=>{let cash=0,short=0;for(const c of clubs){const o=clubOutlook(s,c),v=o.treasury+scale(o.avg,k)*Math.min(t,o.weeksLeft);cash+=Math.max(0,v)*footballAssetShare(c);short+=Math.max(0,-v)*o.rate;}
  const back=s.sandbox?0:(s.coupons?.list||[]).filter(c=>c.status==='pending'&&!c.se?.hold&&c.expiresWeek<=s.week+t).reduce((n,c)=>n+c.amount,0);
  return {week:s.week+t,hq:Math.round(hq),clubs:Math.round(cash),reserve,refundable:back,shortfall:Math.round(short),net:Math.round(hq+cash+reserve-short),liquidity:Math.round(hq-short)};};
 const now=at(0,s.cash),cols=p.points.map(x=>at(x.week-s.week,x.cash));
 // the projection and this table must agree on liquidity (headquarters cash less shortfall); `gap` is any difference
 const gap=Math.max(0,...cols.map((c,i)=>Math.abs(c.liquidity-p.points[i].liquidity)));
 return {now,cols,gap,recoverable:clubs.reduce((n,c)=>n+clubDistribution(c).amount,0)};
}

// Local management goals and a read-only pricing scenario. No cash or link action.
export type Mandate={first:ClubObjective;revision:ClubObjective;weeks:number;counter:number;accepted?:number;
 support:number;check?:{week:number;before:number;after:number;extra:number;missed:boolean}};
export function proposal(c:NativeClub,goal:Objective,week:number,weeks:number):Mandate{
 const first=c.objective||objectiveBase(c,goal,week);
 const stretch=goal==='contend'&&c.strength<75||goal==='rebuild'&&c.academy<3||goal==='cash'&&(c.lastProfit||0)<0;
 return {first:{...first},revision:objectiveBase(c,goal,week),weeks,counter:weeks+(stretch?13:0),support:c.operations?.support||0};
}
export function closeQuarter(c:NativeClub,week:number){
 const m=c.mandate;if(!m||!m.accepted||m.check||week<m.revision.week+13)return;
 const before=objectiveReview({...c,objective:m.first},week)!,after=objectiveReview({...c,objective:m.revision},week)!;
 m.check={week,before:before.progress,after:after.progress,extra:(c.operations?.support||0)-m.support,missed:before.verdict==='behind'};
 c.reviews=[{...m},...(c.reviews||[])].slice(0,8);delete c.mandate;
}
export function ticketExperiment(c:NativeClub,delta:number){
 const sample=(c.operations?.reports||[]).filter(r=>r.attendance>0).slice(0,8);
 const loyalty=Math.max(.1,Math.min(.95,(c.morale+(c.operations?.popularity??50))/200));
 const interest=(c.brand?.awareness??100)/100;
 const crowd=sample.length?mean(sample.map(r=>r.attendance)):c.fans*.26*(.7+c.morale/200)*(.8+.2*interest);
 const base=sample.length?mean(sample.map(r=>r.gate/r.attendance))||c.ticket:c.ticket;
 const price=Math.max(1,Math.round(c.ticket*(1+delta/100))),change=(price-base)/Math.max(1,base);
 const demand=Math.max(.2,1-change*(1.6-loyalty)),lag=Math.max(.45,1-change*(1-loyalty)*1.4);
 const next=Math.round(crowd*demand),later=Math.round(next*lag);
 return {price,loyalty,interest,n:sample.length,next,later,gate:next*price,quarter:Math.round((next+later)/2*price*13)};
}
