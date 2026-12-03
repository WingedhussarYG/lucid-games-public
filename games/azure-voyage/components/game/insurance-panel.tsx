'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {NumberInput} from '@/components/ui/number-input';
import {activeFleet} from '@/lib/fleets';
import {useState} from 'react';
import type {Game,Action} from '@/lib/game';
import {insuranceLevels,premium,insuranceQuote,endorsementQuote,policyMatchesFleet} from '@/lib/economy';
import {ports} from '@/lib/world';
import {useSeaClock} from './diplomacy';

const fmt=(n:number)=>n.toLocaleString('ko-KR'),pct=(n:number)=>`${Math.round(n*100)}%`;
const categories=[['hull','선체 수리비'],['crew','최소 선원 보충비'],['cargo','손실 교역품 구매 원가'],['cash','소지금 손실']] as const;
export function InsuranceLossDetails({loss}:{loss:NonNullable<Game['pendingLoss']>}){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 return <div className="insurance-loss-details"><div className="portfolio-scroll"><table><thead><tr><th>{uiText("손실 항목")}</th><th>{uiText("이번 피해 평가액")}</th><th>{uiText("요율 적용액")}</th></tr></thead><tbody>{categories.map(([key,label])=><tr key={key}><td>{uiText(label)}</td><td>{uiText(fmt(loss[key]))}{uiText(" D")}</td><td>{uiText(loss.covered?`${fmt(loss.covered[key])} D`:'세부 기록 없음')}</td></tr>)}</tbody></table></div>{uiText(loss.covered&&<p>{uiMessage("요율 적용 합계 {0} D · 잔여 보장 한도 적용 후 ",[fmt(Object.values(loss.covered).reduce((a,b)=>a+b,0))])}<b>{uiText(fmt(loss.payout))}{uiText(" D")}</b></p>)}</div>;
}
export function InsurancePanel({s,disabled,act}:{s:Game;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [tier,setTier]=useState(s.insurance?.tier??1),[budget,setBudget]=useState(s.insurance?.cargoLimit||insuranceQuote(s,s.insurance?.tier??1).cargoLimit),now=useSeaClock(0),policy=s.insurance,q=insuranceLevels[tier-1],valid=Number.isSafeInteger(budget)&&budget>=0&&budget<=100_000_000,quote=insuranceQuote(s,tier,valid?budget:0),endorsement=endorsementQuote(s,now,valid?budget:0);
 const reserved=(s.pendingLoss?.payout??0)+(s.pendingCombatLoss?.payout??0),remaining=policy?Math.max(0,(policy.limit??insuranceLevels[policy.tier-1].limit)-policy.paid-reserved):0;
 return <section className="insurance-panel"><h3>{uiText("해상 보험")}</h3>
  <p>{uiText(policy?`${policy.tier}단계 · ${policy.expiresAt<=now?'보장 만료':`${Math.ceil((policy.expiresAt-now)/3600000)}시간 남음`} · 지급 누계 ${fmt(policy.paid)} D`:'가입한 보험이 없습니다.')}</p>
  {uiText(policy&&<p>{uiText("추가 사고 보장 잔액 ")}<b>{uiText(fmt(remaining))}{uiText(" D")}</b>{uiMessage(" · 지급 대기액 {0} D는 이미 한도에서 확보했습니다.",[fmt(reserved)])}</p>)}
  <div className="tier-filter">{insuranceLevels.map(p=><button key={p.tier} aria-pressed={p.tier===tier} onClick={()=>setTier(p.tier)}>{uiMessage("{0}단계",[p.tier])}</button>)}</div>
  <div className="coverage-grid"><span>{uiText("적재물 ")}<b>{uiText(pct(q.cargo))}</b></span><span>{uiText("선체 수리비 ")}<b>{uiText(pct(q.hull))}</b></span><span>{uiText("최소 선원 보충비 ")}<b>{uiText(pct(q.crew))}</b></span><span>{uiText("소지금 ")}<b>{uiText(pct(q.cash))}</b></span></div>
  <div className="insurance-budget"><label>{uiText("사고당 적재물 구매 원가 한도 ")}<NumberInput aria-label={uiText("보험 적재물 보장 한도")} min={0} max={100000000} value={budget} onValueChange={setBudget}/></label></div>
  <p>{uiMessage("새 계약 대상: {0} · {1}척 · 소지금 손실 평가 상한 {2} D",[activeFleet(s).name,quote.shipIds.length,fmt(quote.cashLimit)])}</p>
  <p>{uiMessage("현실 시간 7일 총 {0} D 한도 · 보험료 {1} D",[fmt(quote.limit),fmt(quote.premium)])}</p>
  {uiText(policy&&<p className={policyMatchesFleet(s)?'muted':'notice'}>{uiMessage("현재 계약: {0} {1}척 · 적재물 {2} D · {3}",[s.fleets.find(f=>f.id===policy.fleetId)?.name??policy.fleetId,policy.shipIds.length,fmt(policy.cargoLimit),policyMatchesFleet(s)?'현재 함대 구성과 일치':'현재 지휘 함대·구성과 다릅니다. 계약을 변경하기 전에는 이 함대의 새 사고를 보장하지 않습니다.'])}</p>)}
  <button className="gold" disabled={disabled||!valid||!quote.risk||s.gold<quote.premium} onClick={()=>act({type:'insure',index:tier,qty:budget})}>{uiText(policy?'기존 계약을 종료하고 새로 가입':'보험 가입')} · {uiText(fmt(quote.premium))}{uiText(" D")}</button>
  {uiText(endorsement&&<button disabled={disabled||!valid||s.gold<endorsement.cost} onClick={()=>act({type:'endorseInsurance',qty:budget})}>{uiMessage("현재 함대·적재 한도로 계약 변경 · {0} D",[fmt(endorsement.cost)])}</button>)}
  <div className="insurance-rules"><p><b>{uiText("해전·항구 공격:")}</b>{uiText(" 승리·패배·퇴각 모두 실제 피해를 계산해 교전 종료 직후 자동 지급합니다. 항해 중 전투도 즉시 지급합니다.")}</p><p><b>{uiText("해상 재난·난파·보급 고갈:")}</b>{uiText(" 피해가 발생할 때마다 보험금을 확정하고, 피해 후 첫 입항 시 합산 지급합니다. 외해 대기는 입항으로 계산하지 않습니다.")}</p><p>{uiText("선체는 이번 사고로 늘어난 수리비, 선원은 이번 사고로 늘어난 최소 운항 인원 미달분의 보충비를 보장합니다. 최소 인원 이상 남아 있으면 선원 보충 보상은 0 D입니다. 선체 보상은 가장 저렴한 정비 조건의 자재비를 기준으로 계산하며, 회피할 수 있는 항구 할증은 제외합니다. 여관 수리와 구급 상자도 같은 자재 기준을 사용합니다.")}</p><p>{uiText("교역품은 손실 수량에 해당하는 실제 매입 원가를 사용합니다. 계약한 적재물 한도 안에서 같은 원산지·보관 위치의 평균 원가를 사용하고, 무료 획득품의 원가는 0 D입니다.")}</p><p>{uiText("항목별 평가액 × 사고 당시 보험 요율의 소수점 이하를 버려 합산한 뒤 남은 보장 한도를 적용합니다. 1~2단계는 선체 미보장, 1~4단계는 선원 미보장입니다. 미가입·만료·한도 소진 시 추가 보험금은 없습니다. 만료 전에 확정된 지급 대기액은 입항이 늦어져도 지급합니다.")}</p><p>{uiText("새 계약은 보장 기간과 한도를 다시 시작하며 기존 보험료를 환급하지 않습니다. 계약 변경은 만기와 지급 누계를 유지하고 추가 보장에 대한 남은 기간의 차액만 받습니다. 함대를 바꾸거나 선박을 편입·제외하면 대상 구성을 다시 확인하세요. 지급은 두카트로 이루어지며 수리·선원 보충은 별도로 진행합니다.")}</p></div>
  {uiText(s.pendingLoss&&<details className="insurance-claim" open><summary>{uiText("첫 입항 시 지급 예정 ")}<b>{uiText(fmt(s.pendingLoss.payout))}{uiText(" D")}</b> · {uiText(s.pendingLoss.causes.join(' · '))}</summary><InsuranceLossDetails loss={s.pendingLoss}/></details>)}
  <h3>{uiText("세계 공통 보험금 내역")}</h3>{uiText(s.claims.length?s.claims.slice(0,8).map((c,i)=><details className="insurance-claim" key={i}><summary>{uiMessage("{0}일 · {1} · {2} ",[c.day,c.settlement==='battle'?'해전 종료':c.settlement==='siege'?'항구 공격 종료':`${ports[c.port].name} 입항`,c.causes.join(' · ')])}<b>{uiText(fmt(c.payout))}{uiText(" D")}</b></summary><InsuranceLossDetails loss={c}/></details>):<p>{uiText("아직 정산한 사고가 없습니다.")}</p>)}
 </section>;
}
