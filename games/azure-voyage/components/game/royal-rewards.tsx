'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {useState} from 'react';
import type {Game,Action} from '@/lib/game';
import {ports} from '@/lib/world';
import {diplomaticNationIds,tierFor} from '@/lib/nations';
import {royalRewardRules,royalWeekStatus,royalAllocation,royalHonor,rewardKinds,type RewardKind} from '@/lib/royal-rewards';
import {remoteInvestmentReason} from '@/lib/royal-reward-actions';
import {nextWeeklyReset} from '@/lib/weekly-reset';
import {NumberInput} from '@/components/ui/number-input';
const fmt=(n:number)=>n.toLocaleString('ko-KR');
const when=(n:number)=>new Date(n).toLocaleString('ko-KR',{timeZone:'Asia/Seoul',month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false});
type Props={s:Game;act:(a:Action)=>Promise<boolean|undefined>;disabled:boolean;now:number};

export function RoyalWeeklyPanel({s,act,disabled,now}:Props){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale,number:fmt}=useUiLocale();const when=(n:number)=>new Date(n).toLocaleString(uiLocale,{timeZone:'Asia/Seoul',month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false});
 const status=royalWeekStatus(s,now),available=status.rows.reduce((n,r)=>n+r.available,0),weeks=s.royalRewards.claimedWeeks;
 return <section className="royal-weekly"><header><span>{uiText("왕실 주간 보상")}</span><h3>{uiText(royalHonor(weeks))}</h3><p>{uiMessage("활동 {0}주 · 누적 기록은 쉬어도 줄지 않습니다. 명예 칭호는 능력치에 영향을 주지 않습니다.",[weeks])}</p></header>
  <p>{uiMessage("한국 시간 월요일 00:00 갱신 · 다음 {0}. 이번 주 자국 칙령 1건을 완료하고 왕궁에서 수령하세요.",[when(nextWeeklyReset(now))])}</p>
  <p className="notice">{uiMessage("{0} · 승급하면 차액만 추가 지급합니다.",[status.eligible?'이번 주 수령 조건 달성':status.rank?'이번 주 자국 칙령 수행 보고가 필요합니다.':'첫 칙령을 마쳐 1단계 작위를 받으세요.'])}</p>
  <div className="portfolio-scroll"><table><thead><tr><th>{uiText("보상")}</th><th>{uiText("이번 주 지급")}</th><th>{uiText("이미 수령")}</th><th>{uiText("보유 / 한도")}</th></tr></thead><tbody>{status.rows.map(row=><tr key={row.kind}><td>{uiName(royalRewardRules[row.kind].name)}</td><td>{uiMessage("{0}장",[row.total])}</td><td>{uiMessage("{0}장",[row.issued])}</td><td>{uiText(row.held)} / {uiText(royalRewardRules[row.kind].cap)}</td></tr>)}</tbody></table></div>
  <button className="gold" disabled={disabled||!available} onClick={()=>act({type:'claimRoyalRewards'})}>{uiMessage("주간 보상 {0}수령",[available?`${available}장 `:''])}</button>
  <p className="muted">{uiMessage("현재 지급 주기 {0}주차. 보증 칙령: 8~9단계는 4주마다, 10단계는 2주마다. 보유한도가 차면 이번 주 안에 공간을 만든 뒤 다시 수령할 수 있습니다. 미수령분은 이월하지 않습니다.",[status.cycle])}</p>
  <details><summary>{uiText("1~10단계 지급표와 보관 규칙")}</summary><div className="portfolio-scroll"><table><thead><tr><th>{uiText("단계")}</th><th>{uiText("투자")}</th><th>{uiText("원격")}</th><th>{uiText("사략")}</th><th>{uiText("면세")}</th><th>{uiText("보증")}</th></tr></thead><tbody>{uiText(Array.from({length:10},(_,i)=>{const a=royalAllocation(i+1);return <tr key={i}><th>{uiText(i+1)}</th><td>{uiText(a.investment)}</td><td>{uiText(a.remote)}</td><td>{uiText(a.privateer)}</td><td>{uiText(a.tariff)}</td><td>{uiText(i>=9?'2주마다 1':i>=7?'4주마다 1':'—')}</td></tr>;}))}</tbody></table></div>
   {rewardKinds.map(kind=><p key={kind}><b>{uiName(royalRewardRules[kind].name)}</b> · {uiText(royalRewardRules[kind].description)}<br/>{uiMessage("수령 후 {0}일 유효 · 최대 {1}장 보관",[royalRewardRules[kind].days,royalRewardRules[kind].cap])}</p>)}
   <p>{uiText("모든 아이템은 판매·양도·환급 불가. 시간은 현실 시간이며 로그아웃해도 흐릅니다. 보유·지급·재사용 기록은 국적을 바꾸어도 공유됩니다. 건조 슬롯이나 무료 고급 장비는 추가 지급하지 않습니다.")}</p>
   <p>{uiText("누적 4·12·26·52주에 명예 칭호가 바뀝니다. 연속 접속은 요구하지 않습니다. 교역·탐험·해적 토벌·투자 중 원하는 칙령을 고를 수 있습니다.")}</p>
  </details>
  <RoyalInventory s={s} act={act} disabled={disabled} now={now} location="palace"/>
 </section>;
}

export function RoyalRewardStatus({s,now=Date.now()}:{s:Game;now?:number}){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();const when=(n:number)=>new Date(n).toLocaleString(uiLocale,{timeZone:'Asia/Seoul',month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false});
 const r=s.royalRewards,permit=r.permit,tariff=r.tariff,remote=r.remote;
 if(![permit,tariff,remote].some(a=>a&&a.until>now&&a.remaining>0))return null;
 return <aside className="royal-status" aria-live="polite">
  {uiText(permit&&permit.until>now&&permit.remaining>0&&<p><b>{uiMessage("사략 {0}",[permit.kind==='combat'?'전투 지원':'평판 보호'])}</b>{uiMessage(" · {0}{1} · {2}회 · {3}까지{4}",[s.fleets.find(f=>f.id===permit.fleetId)?.name??'지정 함대',permit.kind==='reputation'?` · ${permit.nation}`:' · 최대 +3%p',permit.remaining,when(permit.until),permit.kind==='combat'?' · 징발과 중첩 불가':''])}</p>)}
  {uiText(tariff&&tariff.until>now&&tariff.remaining>0&&<p><b>{uiText("교역 관세 면제")}</b>{uiMessage(" · 남은 절감액 {0} D · {1}까지. 상한을 넘는 관세는 정상 납부하며, 시설·수리·건조·운하 비용은 그대로 지불합니다.",[fmt(tariff.remaining),when(tariff.until)])}</p>)}
  {uiText(remote&&remote.until>now&&remote.remaining>0&&<p><b>{uiText("원격 투자 대행")}</b>{uiMessage(" · 남은 투자 한도 {0} D · {1}까지 · 은행에서 이용",[fmt(remote.remaining),when(remote.until)])}</p>)}
 </aside>;
}

export function RoyalInventory({s,act,disabled,now,location}:{location:'palace'|'bank'|'office'}&Props){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();const when=(n:number)=>new Date(n).toLocaleString(uiLocale,{timeZone:'Asia/Seoul',month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false});
 const [amount,setAmount]=useState(10_000_000),[remoteAmount,setRemoteAmount]=useState(1_000_000),[target,setTarget]=useState(s.port),[mode,setMode]=useState<'combat'|'reputation'>('combat'),[nationIndex,setNationIndex]=useState(1);
 const r=s.royalRewards,items=r.inventory.filter(i=>i.expiresAt>now).sort((a,b)=>a.expiresAt-b.expiresAt),kinds=rewardKinds.filter(kind=>location==='palace'||location==='bank'&&kind==='remote'||location==='office'&&kind!=='remote');
 const nations=diplomaticNationIds.map((n,i)=>({n,i})).filter(({n})=>n!=='독립'&&n!=='집행 전단'&&n!==s.nationality),guarantees=nations.filter(({n})=>n!=='해적'&&tierFor(s,n)<4);
 const nation=nations.some(x=>x.i===nationIndex)?nationIndex:nations[0]?.i??-1,guaranteeNation=guarantees.some(x=>x.i===nationIndex)?nationIndex:guarantees[0]?.i??-1;
 const remotePorts=s.visited.filter(id=>!remoteInvestmentReason(s,id,now)),remoteTarget=remotePorts.includes(target)?target:remotePorts[0]??s.port,remote=r.remote;
 const picker=(list:typeof nations,value:number)=><label>{uiText("대상 국가")}<select aria-label={uiText("왕실 칙령 대상 국가")} value={value} onChange={e=>setNationIndex(Number(e.target.value))}>{list.map(x=><option key={x.i} value={x.i}>{uiText(x.n)}</option>)}</select></label>;
 const use=(kind:RewardKind)=>{const item=items.find(i=>i.kind===kind);if(item)void act({type:'useRoyalReward',itemId:item.id,qty:amount,mode,index:kind==='guarantee'?guaranteeNation:nation});};
 return <section className="royal-inventory"><h3>{uiText("왕실 보상 보관함")}</h3><RoyalRewardStatus s={s} now={now}/>
  {uiText(!items.length&&<p>{uiText("보유 중인 보상이 없습니다. 자국 왕궁에서 주간 보상을 받으세요.")}</p>)}
  <div className="royal-reward-grid">{kinds.map(kind=>{const matching=items.filter(i=>i.kind===kind),item=matching[0],rule=royalRewardRules[kind],cooldown=r.cooldowns[kind]||0;if(!item)return null;return <article key={kind}><h4>{uiMessage("{0} · {1}장",[rule.name,matching.length])}</h4><p>{uiText(rule.description)}</p><small>{uiMessage("가장 먼저 만료: {0} (한국 시간)",[when(item.expiresAt)])}</small>
   {uiText(location==='palace'?<p>{uiMessage("{0}에서 사용하세요.",[kind==='remote'?'은행':'공관'])}</p>:<>
    {uiText(kind==='investment'&&<><label>{uiText("본인 투자금")}<NumberInput aria-label={uiText("어음 본인 투자금")} min={100} max={10_000_000} value={amount} onValueChange={setAmount}/></label><p>{uiMessage("본인 {0} D + 왕실 {1} D. 한 번 사용하면 남은 액면은 소멸합니다. 지원금은 현금·특산품 배당·경험치·평판·칙령 실적에서 제외하고 투자 혜택에만 반영합니다. 두 투자금 모두 매주 10% 감소합니다.",[fmt(amount||0),fmt(amount||0)])}</p></>)}
    {uiText(kind==='privateer'&&<><label>{uiText("허가 유형")}<select aria-label={uiText("사략 허가 유형")} value={mode} onChange={e=>setMode(e.target.value as typeof mode)}><option value="combat">{uiText("전투 지원 · +3%p / 10회")}</option><option value="reputation">{uiText("평판 보호 · 지정국 공격 3회")}</option></select></label>{uiText(mode==='reputation'&&picker(nations,nation))}<p>{uiText("현재 지휘 함대에 적용. 전투 지원은 기존 확률을 낮추지 않고 95%까지만 더하며 자국 공격에는 적용하지 않습니다. 평판 보호와 보증 칙령 사이에는 양방향 72시간 간격이 필요합니다.")}</p></>)}
    {uiText(kind==='guarantee'&&<>{uiText(picker(guarantees,guaranteeNation))}<p>{uiText("현재 평판에서 0으로 복구합니다. 점령·전쟁·현상금·이미 납부한 배상금은 지우거나 환급하지 않습니다. 처리비 1,000,000 D.")}</p>{uiText(guaranteeNation>=0&&(r.guaranteeTargets[diplomaticNationIds[guaranteeNation]]||0)>now&&<p>{uiMessage("이 국가 재사용: {0}",[when(r.guaranteeTargets[diplomaticNationIds[guaranteeNation]])])}</p>)}</>)}
    {uiText(cooldown>now&&<p>{uiMessage("재사용 가능: {0}",[when(cooldown)])}</p>)}
    <button disabled={disabled||cooldown>now||kind==='guarantee'&&(!guarantees.length||s.gold<1_000_000)||kind==='investment'&&(!Number.isInteger(amount)||amount<100||amount>10_000_000||s.gold<amount)} onClick={()=>use(kind)}>{uiMessage("{0} 사용",[rule.name])}</button>
   </>)}
  </article>;})}</div>
  {uiText(location==='bank'&&remote&&remote.until>now&&remote.remaining>0&&<article className="royal-remote"><h4>{uiText("은행 원격 투자 대행")}</h4><label>{uiText("방문한 투자 가능 항구")}<select aria-label={uiText("원격 투자 항구")} value={remoteTarget} onChange={e=>setTarget(Number(e.target.value))}>{remotePorts.map(id=><option key={id} value={id}>{uiMessage("{0} · 현재 {1} D",[ports[id].name,fmt(s.invested[id]||0)])}</option>)}</select></label><label>{uiText("본인 투자금")}<NumberInput aria-label={uiText("원격 투자금")} min={100} max={remote.remaining} value={remoteAmount} onValueChange={setRemoteAmount}/></label><p>{uiMessage("본인 투자 {0} + 수수료 {1} D. 은행 예금이 아닌 보유 두카트를 사용합니다. 일반 투자와 같은 평판·감가·항구 한도를 적용합니다.",[fmt(remoteAmount||0),fmt(Math.ceil((remoteAmount||0)*.005))])}</p><button disabled={disabled||!remotePorts.length||!Number.isInteger(remoteAmount)||remoteAmount<100||remoteAmount>remote.remaining||remoteAmount+Math.ceil(remoteAmount*.005)>s.gold} onClick={()=>act({type:'royalRemoteInvest',index:remoteTarget,qty:remoteAmount})}>{uiText("원격 투자 실행")}</button></article>)}
 </section>;
}
