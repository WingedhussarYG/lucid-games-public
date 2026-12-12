// Commands added with the staged insolvency, governance, support coupons and outlook work. empire-game.ts hands every
// command here first; a command this file does not know returns null and is handled there as before.
import type {State,NativeClub} from './empire-game';
import {distressStage,sellableClubs,divestClub,clubSaleValue,STAGE_RULES,reconcileFinance} from './empire-finance';
import {chooseGovernance,investorRelations,acceptOffer,settleGovernance} from './governance';
import {issueCoupon,cancelCoupon,releaseCoupon,settleCoupons,reconcileCoupons,creditDividends,autoCommitments} from './support-coupons';
import {OBJECTIVES,proposal,closeQuarter,objectiveBase,type Objective} from './empire-outlook';
import {linkedOwnership} from './enterprise';
import {hasControl} from './empire-sandbox';
export type ExtraAction={type:'governance';value:'owner'|'ceo'}|{type:'investorRelations'}|{type:'ceoOffer'}|{type:'sellClub';id:string}|{type:'autoStop';value:'on'|'off'}
 |{type:'coupon';command:'issue';id:string;purpose:'capital'|'sponsor'|'facility';amount?:number;years?:number;facilityKey?:string}|{type:'coupon';command:'cancel'|'release';id:string}
 |{type:'reviseGoal';id:string;value:Objective;weeks:13|26|52;accept?:'proposed'|'counter'}
 |{type:'clubObjective';id:string;value:Objective|'none'};
type Tools={entry:(s:State,label:string,amount:number)=>void;fresh:()=>State;roll:()=>number};
const TYPES=['governance','investorRelations','ceoOffer','sellClub','autoStop','coupon','clubObjective','reviseGoal'];
export const isExtra=(a:{type?:unknown}):a is ExtraAction=>TYPES.includes(a?.type as string);
// Commands that are allowed after a dismissal or liquidation.
export function operateClosed(s:State,a:ExtraAction,t:Tools):State|null{return a.type==='ceoOffer'?acceptOffer(s,t.fresh()):null;}
export function operateExtra(s:State,a:ExtraAction,t:Tools):State|null{
 if(!isExtra(a))return null;
 const book=(label:string,amount:number)=>t.entry(s,label,amount),pay=(label:string,n:number)=>{if(!s.sandbox&&s.cash<n)throw Error('그룹 가용 자금이 부족합니다.');t.entry(s,label,-n);};
 if(a.type==='governance')chooseGovernance(s,a.value);
 else if(a.type==='investorRelations')investorRelations(s,pay);
 else if(a.type==='autoStop'){if(a.value==='off')s.autoStop='off';else delete s.autoStop;}
 else if(a.type==='sellClub'){
  const c=s.clubs.find(x=>x.id===a.id);if(!c||linkedOwnership(s,c)||!sellableClubs(s).includes(c))throw Error('매각할 수 있는 보유 구단을 선택하세요.');
  if(c.board)throw Error('공동 의결 중인 투자를 먼저 확인하세요.');
  const price=divestClub(s,c,STAGE_RULES.sale.voluntary,book,'지분·운영권 매각');s.reputation=Math.max(0,s.reputation-2);
  s.reports.unshift({week:s.week,text:`${c.name} 매각 완료 · 평가액의 90% ${'$'+(price/1e6).toFixed(2)+'M'} 수령`});
 }
 else if(a.type==='coupon'){if(a.command==='issue')issueCoupon(s,a,book);else if(a.command==='cancel')cancelCoupon(s,a.id,book);else if(a.command==='release')releaseCoupon(s,a.id,book);else throw Error('지원하지 않는 지원 약정 명령입니다.');}
 else if(a.type==='reviseGoal'){
  const c=s.clubs.find(x=>x.id===a.id);
  if(!c||linkedOwnership(s,c)||!hasControl(c,s.sandbox)||!OBJECTIVES.includes(a.value)||![13,26,52].includes(a.weeks))throw Error('독립 구단의 목표와 기간을 확인하세요.');
  if(c.mandate?.accepted)throw Error('다음 분기 검토 후 변경할 수 있습니다.');
  if(!a.accept)c.mandate=proposal(c,a.value,s.week,a.weeks);
  else{
   const m=c.mandate;if(!m||m.revision.goal!==a.value||m.weeks!==a.weeks||!['counter','proposed'].includes(a.accept))throw Error('제안을 다시 확인하세요.');
   m.revision=objectiveBase(c,a.value,s.week);m.support=c.operations?.support||0;
   m.accepted=a.accept==='counter'?m.counter:m.weeks;c.objective={...m.revision};
  }
 }
 else if(a.type==='clubObjective'){
  const c=s.clubs.find(x=>x.id===a.id);if(!c||linkedOwnership(s,c)||!hasControl(c,s.sandbox))throw Error('운영 가능한 독립 구단의 경영권이 필요합니다.');
  if(c.mandate?.accepted)throw Error('다음 분기 검토 후 변경할 수 있습니다.');
  delete c.mandate;
  if(a.value==='none')delete c.objective;else if(OBJECTIVES.includes(a.value))c.objective=objectiveBase(c,a.value,s.week);else throw Error('경영 목표를 선택하세요.');
 }
 reconcileFinance(s);s.reports=s.reports.slice(0,100);return s;
}
// Weekly, after the solvency settlement.
export function weeklyExtra(s:State,t:Pick<Tools,'entry'|'roll'>){
 if(s.finance?.gameOver)return;for(const c of s.clubs)if(c.mandate&&!linkedOwnership(s,c))closeQuarter(c,s.week);settleGovernance(s,t.roll);settleCoupons(s,(label,amount)=>t.entry(s,label,amount));
}
export function reconcileExtra(s:State,t:Pick<Tools,'entry'>){const book=(label:string,amount:number)=>t.entry(s,label,amount);reconcileCoupons(s,book);creditDividends(s,book);}
// Weekly, after the settlement: plan-A support is concluded as commitments (autoCommitments in support-coupons.ts).
export function supportExtra(s:State,t:Pick<Tools,'entry'>){if(!s.finance?.gameOver)autoCommitments(s,(label,amount)=>t.entry(s,label,amount));}
export {distressStage,clubSaleValue};
export type {NativeClub};
