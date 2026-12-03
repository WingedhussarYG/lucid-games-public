import {unlockedInvestmentLevel,operatingInvestment} from './economy-progress.ts';
import {serviceCost,tariffs} from './nations.ts';
import {paidInvestment} from './royal-rewards.ts';
import {investmentThresholds,investmentLevel,investmentTariffDiscount} from './investment-rules.ts';
export {investmentThresholds} from './investment-rules.ts';
import {takeLots,addLot} from './trade.ts';
import {regionalBuildRestriction} from './shipbuilding.ts';
import {z} from 'zod';
import {portNation,tierFor,nationBonus} from './nations.ts';
import {ports} from './world.ts';
import {goods,marketGoods,specialty,baseValues} from './commodities.ts';
import {activeFleet,vessel,fleetCargo} from './fleets.ts';
import {shipRepairQuote,insurableRepairCost,hullMaterialCost} from './ship-service.ts';
import {shipComplement,minimumCrew,isSandboxHull,MAX_PLAYER_TIER,MAX_SANDBOX_TIER,type Hull} from './ships.ts';
import type {Game} from './game.ts';
export const investmentTier=unlockedInvestmentLevel;
export const tariffDiscount=(s:Game,id:number)=>tariffs(s,id).investment;
import {accountLevel} from './account-level.ts';
export {accountLevel} from './account-level.ts';
export const requiredLevel=(tier:number)=>Math.max(1,2*tier-1);
export const buildLimit=(s:Pick<Game,'xp'>&Partial<Pick<Game,'sandbox'>>)=>s.sandbox?MAX_SANDBOX_TIER:Math.min(MAX_PLAYER_TIER,Math.floor((accountLevel(s)+1)/2));
export function buildRestriction(s:Game,h:Hull){if(s.sandbox)return '';if(isSandboxHull(h))return '샌드박스 전용 선박입니다.';const region=regionalBuildRestriction(h,s.port);if(region)return region;if(accountLevel(s)<requiredLevel(h.tier))return `선단 Lv.${requiredLevel(h.tier)} 필요 (현재 ${accountLevel(s)})`;const n=portNation(s.port,s);if(n!=='독립'&&n!==s.nationality&&h.tier>=6&&tierFor(s,n)<(h.tier>=9?7:6))return `${n} 평판 ${h.tier>=9?'매우우호적':'우호적'} 필요`;if(h.id.startsWith('charter-')&&(investmentTier(s,s.port)<5||charterForPort(s.port)!==h.id))return '지정 항구 투자 1,000,000,000 D 필요';return '';}
export function charterForPort(id:number){const p=ports[id];return p.region==='동아시아'?'charter-treasure':p.region==='유럽'?'charter-indiaman':'charter-corsair';}
export function goodsRestriction(s:Game,i:number){const local=marketGoods(ports[s.port]),n=portNation(s.port,s),tier=tierFor(s,n);if(!local.includes(i))return '현지 미생산';if(s.sandbox)return '';if(baseValues[i]>=1100){if(investmentTier(s,s.port)<2)return '고가 교역품: 현지 투자 50,000,000 D 필요';if(n!=='독립'&&tier<5)return '고가 교역품: 약간우호적 평판 필요';}if(i===specialty(ports[s.port])&&investmentTier(s,s.port)<2&&(n==='독립'||tier<7))return '현지 투자 50,000,000 D 또는 매우우호적 평판 필요';if(i===local[3]&&n!=='독립'&&tier<5)return '약간우호적 평판 필요';return '';}
export const availableGoods=(s:Game)=>marketGoods(ports[s.port]).filter(i=>!goodsRestriction(s,i));
export const REAL_DAY_MS=86400000,INSURANCE_WEEK_MS=7*REAL_DAY_MS;
export const DAILY_DIVIDEND_CAP=100_000;
export const dividendCycle=(now:number)=>Math.floor((now+9*3600000)/REAL_DAY_MS);
export const nextDividendAt=(now:number)=>(dividendCycle(now)+1)*REAL_DAY_MS-9*3600000;
export const warehouseCapacity=(s:Pick<Game,'sandbox'|'warehouseUpgrades'>)=>s.sandbox?Infinity:10+s.warehouseUpgrades*10;
export const warehouseUsed=(s:Pick<Game,'warehouse'>&Partial<Pick<Game,'warehouseShipments'>>)=>s.warehouse.reduce((a,b)=>a+b,0)+(s.warehouseShipments??[]).reduce((n,x)=>n+x.lots.reduce((a,l)=>a+l.qty,0),0);
const pendingBatch=z.object({port:z.number().int().min(0).max(ports.length-1),good:z.number().int().min(0).max(goods.length-1),qty:z.number().int().positive(),expiresAt:z.number().nonnegative().nullable()});
function pendingTotals(s:Game){s.pendingDividends={};for(const b of s.pendingDividendBatches??[]){const key=`${b.port}:${b.good}`;s.pendingDividends[key]=(s.pendingDividends[key]??0)+b.qty;}}
export function refreshPendingDividends(s:Game,now:number){
 // Older saves did not record grant times. Start one explicit 24-hour grace
 // period at their first server update, never on subsequent loads or claims.
 if(s.pendingDividendBatches===undefined){const migratedAt=s.pendingDividendMigrationAt??now;s.pendingDividendMigrationAt=migratedAt;s.pendingDividendBatches=Object.entries(s.pendingDividends).filter(([,qty])=>qty>0).map(([key,qty])=>{const [port,good]=key.split(':').map(Number);return{port,good,qty,expiresAt:migratedAt+REAL_DAY_MS};});}
 const expired=s.pendingDividendBatches.filter(b=>b.expiresAt!==null&&b.expiresAt<=now).reduce((n,b)=>n+b.qty,0);
 s.pendingDividendBatches=s.pendingDividendBatches.filter(b=>b.expiresAt===null||b.expiresAt>now);pendingTotals(s);
 if(expired)s.log=[`${s.day}일 · 창고 초과 배당품 ${expired}개가 현실 시간 24시간 경과로 삭제되었습니다.`,...s.log].slice(0,40);
 return expired;
}
export function storeDividend(s:Game,good:number,port:number,qty:number,now=Date.now(),investment=false){
 refreshPendingDividends(s,now);
 const n=Math.min(qty,Math.max(0,warehouseCapacity(s)-warehouseUsed(s)));s.warehouse[good]+=n;if(n)addLot(s.warehouseLots,good,port,n,0,port);
 if(qty>n){const expiresAt=investment?now+REAL_DAY_MS:null,b=s.pendingDividendBatches!.find(b=>b.port===port&&b.good===good&&b.expiresAt===expiresAt);if(b)b.qty+=qty-n;else s.pendingDividendBatches!.push({port,good,qty:qty-n,expiresAt});pendingTotals(s);}return n;
}
export function claimPendingDividends(s:Game,now:number){
 refreshPendingDividends(s,now);let count=0;
 for(const b of s.pendingDividendBatches!.sort((a,b)=>(a.expiresAt??Infinity)-(b.expiresAt??Infinity))){const n=Math.min(b.qty,Math.max(0,warehouseCapacity(s)-warehouseUsed(s)));if(!n)break;s.warehouse[b.good]+=n;addLot(s.warehouseLots,b.good,b.port,n,0,b.port);b.qty-=n;count+=n;}
 s.pendingDividendBatches=s.pendingDividendBatches!.filter(b=>b.qty>0);pendingTotals(s);return count;
}
export function dividendQuote(s:Game,id:number,now=Date.now()){
 const eligible=(p:number)=>paidInvestment(s,p)>0&&(s.dividendEligibleAt[p]??Infinity)<=now;
 const periods=eligible(id)&&s.lastDividendCycle<dividendCycle(now)?1:0,tier=investmentLevel(operatingInvestment(s,id,now,true));
 const all=Object.keys(s.invested).map(Number).filter(eligible),total=all.reduce((n,p)=>n+paidInvestment(s,p),0),pool=Math.min(DAILY_DIVIDEND_CAP,Math.floor(total*.01*(1+nationBonus(s).dividend)));
 return {periods,gold:periods&&total?Math.floor(pool*paidInvestment(s,id)/total):0,good:specialty(ports[id]),quantity:id===308?0:periods*(tier>=2?tier:0),through:dividendCycle(now)};
}
export const insuranceLevels=Array.from({length:10},(_,i)=>{const tier=i+1;return {tier,cargo:tier*9/100,hull:tier>=3?(tier-2)*10/100:0,crew:tier>=5?(tier-4)*15/100:0,cash:tier>=8?(tier-7)*10/100:0,limit:tier*tier*6000};});
export function insuranceQuote(s:Game,tier:number,cargoBudget?:number){
 const f=activeFleet(s),coverage=insuranceLevels[tier-1];if(!coverage)throw Error('보험 단계를 확인하세요.');
 const cargoLimit=Math.min(100_000_000,Math.max(0,Math.floor(cargoBudget??Math.max(fleetCargo(s)*1000,s.costs.reduce((a,b)=>a+b,0))))),cashLimit=100_000;
 const hull=f.ships.reduce((n,id)=>n+Math.floor(hullMaterialCost(s,id,vessel(s,id).hp-1)*.7*(1-nationBonus(s).repair)),0);
 const crew=f.ships.reduce((n,id)=>n+minimumCrew(vessel(s,id))*20,0);
 const risk=Math.ceil(hull*coverage.hull+crew*coverage.crew+cargoLimit*coverage.cargo+cashLimit*coverage.cash),limit=Math.max(coverage.limit,risk*2);
 const premium=Math.min(Math.floor(limit*.2),serviceCost(s,Math.max(100,Math.ceil(risk*.12))));
 return {premium,limit,risk,cargoLimit,cashLimit,fleetId:f.id,shipIds:[...f.ships]};
}
export const premium=(s:Game,tier:number,cargoBudget?:number)=>insuranceQuote(s,tier,cargoBudget).premium;
export function policyMatchesFleet(s:Game){const p=s.insurance;if(!p)return false;if(p.version!==2)return true;const f=activeFleet(s);return p.fleetId===f.id&&f.ships.length===p.shipIds.length&&f.ships.every(id=>p.shipIds.includes(id));}
export function refreshInsurance(s:Game){const p=s.insurance;if(p&&p.version!==2){const q=insuranceQuote(s,p.tier);Object.assign(p,{version:2,fleetId:q.fleetId,shipIds:q.shipIds,cargoLimit:q.cargoLimit,cashLimit:q.cashLimit,limit:insuranceLevels[p.tier-1].limit});}}
export function insureFleet(s:Game,tier:number,now:number,cargoBudget?:number){
 if(cargoBudget!==undefined&&(!Number.isSafeInteger(cargoBudget)||cargoBudget<0||cargoBudget>100_000_000))throw Error('적재물 보장액은 0~1억 D입니다.');
 const q=insuranceQuote(s,tier,cargoBudget);if(!q.risk)throw Error('선택한 보험 단계에서 보장할 자산이 없습니다. 적재 한도 또는 보험 단계를 조정하세요.');if(s.gold<q.premium)throw Error('보험료가 부족합니다.');s.gold-=q.premium;
 s.insurance={tier,startDay:s.day,expiresDay:s.day+30,startedAt:now,expiresAt:now+INSURANCE_WEEK_MS,paid:0,version:2,...q};return q;
}
export function endorsementQuote(s:Game,now:number,cargoBudget?:number){
 const p=s.insurance;if(!p||p.expiresAt<=now||p.fleetId!==s.activeFleet)return null;
 const q=insuranceQuote(s,p.tier,cargoBudget??p.cargoLimit),cost=Math.max(0,Math.ceil((q.premium-p.premium)*Math.min(1,(p.expiresAt-now)/INSURANCE_WEEK_MS)));
 return {...q,cost};
}
export function endorseInsurance(s:Game,now:number,cargoBudget?:number){
 if(cargoBudget!==undefined&&(!Number.isSafeInteger(cargoBudget)||cargoBudget<0||cargoBudget>100_000_000))throw Error('적재물 보장액은 0~1억 D입니다.');
 const p=s.insurance,q=endorsementQuote(s,now,cargoBudget);if(!p||!q)throw Error('계약한 함대를 직접 지휘하고 만료 전에 변경하세요.');if(s.gold<q.cost)throw Error('보험 변경료가 부족합니다.');
 s.gold-=q.cost;p.premium=Math.max(p.premium,q.premium);p.shipIds=q.shipIds;p.cargoLimit=q.cargoLimit;p.cashLimit=q.cashLimit;p.limit=Math.max(p.paid+(s.pendingLoss?.payout||0)+(s.pendingCombatLoss?.payout||0),q.limit);return q;
}
const money=z.number().int().min(0).max(9e12);
const lossAmounts=z.object({cargo:money,hull:money,crew:money,cash:money});
const lossSchema=lossAmounts.extend({payout:money,causes:z.array(z.string().max(40)).max(8),covered:lossAmounts.optional(),settlement:z.enum(['arrival','battle','siege']).optional()});
export const economyFields={pendingDividendMigrationAt:z.number().nonnegative().optional(),pendingDividendBatches:z.array(pendingBatch).optional(),ownerSupport27:z.boolean().default(false),warehouseUpgrades:z.number().int().nonnegative().default(0),pendingDividends:z.record(z.number().int().nonnegative()).default({}),lastDividendCycle:z.number().int().nonnegative().default(0),dividendEligibleAt:z.record(z.number().nonnegative()).default({}),invested:z.record(z.number().int().min(0).max(Number.MAX_SAFE_INTEGER)).default({}),dividendDays:z.record(z.number().int().nonnegative()).default({}),warehouse:z.array(z.number().int().nonnegative().max(Number.MAX_SAFE_INTEGER)).length(goods.length).default(()=>goods.map(()=>0)),fame:money.default(0),shipCrew:z.record(z.number().int().min(0).max(10000)).default({}),items:z.record(z.number().int().min(0).max(99)).default({}),insurance:z.object({tier:z.number().int().min(1).max(10),version:z.number().int().optional(),fleetId:z.string().default(''),shipIds:z.array(z.string()).max(10).default([]),limit:money.optional(),cargoLimit:money.default(0),cashLimit:money.default(0),startDay:money,expiresDay:money,startedAt:z.number().nonnegative().default(0),expiresAt:z.number().nonnegative().default(0),premium:money,paid:money}).nullable().default(null),pendingLoss:lossSchema.nullable().default(null),pendingCombatLoss:lossSchema.nullable().default(null),claims:z.array(lossSchema.extend({day:money,port:z.number().int().min(0).max(ports.length-1)})).max(30).default([]),lastRescue:z.object({port:z.number().int(),day:money,cargo:money,cash:money}).nullable().default(null)};
export function complement(s:Game,id:string){return shipComplement(vessel(s,id));}
export const crewCount=(s:Game,id:string)=>Math.min(complement(s,id),s.shipCrew[id]??complement(s,id));
export const refillCost=(s:Game)=>serviceCost(s,activeFleet(s).ships.reduce((n,id)=>n+(complement(s,id)-crewCount(s,id))*20,0));
/** Snapshot the cost of existing damage so a new accident cannot claim it twice. */
export function damageBasis(s:Game,ids=activeFleet(s).ships){
 return ids.map(id=>({id,repair:insurableRepairCost(s,id),crew:Math.max(0,minimumCrew(vessel(s,id))-crewCount(s,id))*20}));
}
export function damageLoss(s:Game,before:ReturnType<typeof damageBasis>){
 return before.reduce((loss,b)=>({hull:loss.hull+Math.max(0,insurableRepairCost(s,b.id)-b.repair),crew:loss.crew+Math.max(0,Math.max(0,minimumCrew(vessel(s,b.id))-crewCount(s,b.id))*20-b.crew)}),{hull:0,crew:0});
}
type Loss=z.infer<typeof lossSchema>;
type Settlement='arrival'|'battle'|'siege'|'legacy';
const lossKeys=['cargo','hull','crew','cash'] as const;
const zeroLoss=()=>({cargo:0,hull:0,crew:0,cash:0});
function mergeLoss(target:Loss|null,loss:Loss):Loss{
 if(!target)return loss;
 for(const key of lossKeys)target[key]+=loss[key];
 if(target.covered&&loss.covered)for(const key of lossKeys)target.covered[key]+=loss.covered[key];
 else delete target.covered; // Earlier saves do not contain a per-category calculation.
 target.payout+=loss.payout;
 target.causes=[...new Set([...target.causes,...loss.causes])].slice(0,8);
 return target;
}
function payInsurance(s:Game,loss:Loss,settlement:'arrival'|'battle'|'siege'){
 s.gold=Math.min(9e12,s.gold+loss.payout);
 if(s.insurance)s.insurance.paid+=loss.payout;
 s.claims=[{...loss,settlement,day:s.day,port:s.port},...s.claims].slice(0,30);
 const label=settlement==='arrival'?`${ports[s.port].name} 첫 입항`:settlement==='battle'?'해전 종료':'항구 공격 종료';
 s.log=[`${s.day}일 · ${label} 정산: 보험금 ${loss.payout.toLocaleString()} D (${loss.causes.join('·')}).`,...s.log].slice(0,40);
 return loss.payout;
}
/** Accident-time coverage is reserved now; only disaster claims wait for landfall. */
export function recordLoss(s:Game,cause:string,loss:{cargo?:number;hull?:number;crew?:number;cash?:number},now=Date.now(),settlement:Settlement='arrival'){
 const values=Object.fromEntries(lossKeys.map(key=>[key,Math.max(0,Math.floor(loss[key]||0))])) as ReturnType<typeof zeroLoss>;
 if(!Object.values(values).some(Boolean))return 0;
 const policy=s.insurance,coverage=policy&&now>=policy.startedAt&&now<policy.expiresAt&&policyMatchesFleet(s)?insuranceLevels[policy.tier-1]:null;
 const covered=Object.fromEntries(lossKeys.map(key=>[key,Math.floor((key==='cargo'&&policy?.version===2?Math.min(values[key],policy.cargoLimit):key==='cash'&&policy?.version===2?Math.min(values[key],policy.cashLimit):values[key])*(coverage?.[key]??0))])) as ReturnType<typeof zeroLoss>;
 const reserved=(s.pendingLoss?.payout||0)+(s.pendingCombatLoss?.payout||0);
 const payout=coverage&&policy?Math.min(Math.max(0,(policy.limit??coverage.limit)-policy.paid-reserved),Object.values(covered).reduce((a,b)=>a+b,0)):0;
 const claim:Loss={...values,covered,payout,causes:[cause]};
 if(settlement==='arrival')s.pendingLoss=mergeLoss(s.pendingLoss,claim);
 else if(settlement==='legacy')s.pendingCombatLoss=mergeLoss(s.pendingCombatLoss,claim);
 else return payInsurance(s,claim,settlement);
 return payout;
}
export function settleInsurance(s:Game){const loss=s.pendingLoss;if(!loss)return 0;s.pendingLoss=null;return payInsurance(s,loss,'arrival');}
export function settleCombatInsurance(s:Game){const loss=s.pendingCombatLoss;if(!loss)return 0;s.pendingCombatLoss=null;return payInsurance(s,loss,'battle');}
export function loseCargo(s:Game,ratio:number){let value=0,count=0;s.cargo.forEach((qty,i)=>{const lost=Math.min(qty,Math.ceil(qty*ratio));if(!lost)return;const removed=takeLots(s.cargoLots,i,lost),paid=removed.reduce((n,l)=>n+l.paid,0);value+=paid;count+=lost;s.cargo[i]-=lost;s.costs[i]=s.cargo[i]?(s.cargoLots[i]??[]).reduce((n,l)=>n+l.paid,0):0;});return {value:Math.floor(value),count};}
