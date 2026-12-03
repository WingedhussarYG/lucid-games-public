import {rememberInvestment} from './economy-progress.ts';
import type {Game,Action} from './game.ts';
import {courtAccess} from './courts.ts';
import {ports} from './world.ts';
import {diplomaticNationIds,facilityRestriction,entryRestriction,changeReputation,reputation,tierFor,portNation} from './nations.ts';
import {recordNationalInvestment} from './national-investment.ts';
import {ensureInvestmentClock,portAutomaticCap} from './investment-decay.ts';
import {investmentLevel} from './investment-rules.ts';
import {nextDividendAt} from './economy.ts';
import {fleetLanguage} from './languages.ts';
import {weekNumber} from './weekly-reset.ts';
import {secretPortReason} from './mythic-ports.ts';
import {overseasAccessReason} from './national-routes.ts';
import {ROYAL_DAY,royalRewardRules,royalWeekStatus,refreshRoyalRewards,type RewardKind} from './royal-rewards.ts';

export function investAt(s:Game,port:number,amount:number,now:number,grant=0,fee=0){
 if(!Number.isSafeInteger(amount)||amount<100||amount>1e9||(s.invested[port]||0)+amount+grant>1e9)throw Error('투자금은 100 D 이상, 지원금 포함 항구 누적 한도는 10억 D입니다.');
 if(s.gold<amount+fee)throw Error('본인 투자금과 수수료를 낼 두카트가 부족합니다.');
 s.gold-=amount+fee;recordNationalInvestment(s,amount,now,port);ensureInvestmentClock(s,port,now);
 if(grant){s.nationalInvestments[port]??={};s.nationalInvestments[port][s.nationality]=(s.nationalInvestments[port][s.nationality]||0)+grant;s.royalInvestmentCredits[port]=(s.royalInvestmentCredits[port]||0)+grant;}
 s.invested[port]=(s.invested[port]||0)+amount+grant;
 const ledger=s.automaticInvestments[port],cap=portAutomaticCap(s,port);if(ledger?.balance>=cap){ledger.balance=cap;ledger.remainder=0;}
 s.dividendDays[port]??=s.day;s.dividendEligibleAt[port]??=nextDividendAt(now);s.investments[port]=Math.min(3,investmentLevel(s.invested[port]));
 rememberInvestment(s,port);s.xp=Math.min(1e9,s.xp+Math.floor(amount/15));
}
export function remoteInvestmentReason(s:Game,port:number,now:number){
 if(!ports[port]||ports[port].retired||!s.visited.includes(port))return '직접 방문한 항구만 원격 투자할 수 있습니다.';
 if(!ports[port].facilities.includes('office'))return '공관이 없는 항구에는 투자할 수 없습니다.';
 return secretPortReason(s,port)||overseasAccessReason(s,port)||entryRestriction(s,port,now)||facilityRestriction(s,'office',port,now)||(tierFor(s,portNation(port,s,now))<4?'적대 항구에는 원격 투자할 수 없습니다.':'')||(!fleetLanguage(s,port).allowed?'대상 항구의 언어를 익히거나 통역 항해사를 배치하세요.':'');
}
export function royalRewardAction(s:Game,a:Action,now:number){
 refreshRoyalRewards(s,now);const r=s.royalRewards;
 if(a.type==='claimRoyalRewards'){
  if(!courtAccess(s))throw Error('현재 국적의 왕궁에서 수령하세요.');const status=royalWeekStatus(s,now);
  if(!status.eligible)throw Error('이번 주에 현재 국적의 왕궁 칙령을 한 건 완료하세요.');
  const available=status.rows.filter(row=>row.available>0);if(!available.length)throw Error('이번 주 지급분을 모두 받았거나 보유한도가 가득합니다. 만료 전에 공간을 만든 뒤 다시 수령하세요.');
  for(const row of available){for(let i=0;i<row.available;i++)r.inventory.push({id:crypto.randomUUID(),kind:row.kind,issuedAt:now,expiresAt:now+royalRewardRules[row.kind].days*ROYAL_DAY});r.issued[row.kind]=(r.issued[row.kind]||0)+row.available;}
  if(r.countedWeek!==weekNumber(now)){r.countedWeek=weekNumber(now);r.claimedWeeks++;}
  return `왕실 주간 보상 수령 · ${available.map(x=>`${royalRewardRules[x.kind].name} ${x.available}장`).join(' · ')}.`;
 }
 if(a.type==='royalRemoteInvest'){
  const active=r.remote;if(!active||active.until<=now||active.remaining<=0)throw Error('은행에서 원격 투자권을 먼저 사용하세요.');
  const port=a.index??s.port,amount=a.qty??0,reason=remoteInvestmentReason(s,port,now);if(reason)throw Error(reason);
  if(!Number.isSafeInteger(amount)||amount<100||amount>active.remaining)throw Error('투자권의 남은 대행 한도 내 금액을 입력하세요.');
  const fee=Math.ceil(amount*.005);investAt(s,port,amount,now,0,fee);active.remaining-=amount;r.stats.remoteFees+=fee;
  if(!active.remaining){active.until=now;r.cooldowns.remote=now+12*3600000;}
  return `${ports[port].name} 원격 투자 ${amount.toLocaleString()} D · 수수료 ${fee.toLocaleString()} D.`;
 }
 const item=r.inventory.find(i=>i.id===a.itemId);if(!item)throw Error('사용 가능한 왕실 보상 아이템을 선택하세요.');const kind:RewardKind=item.kind;
 if((r.cooldowns[kind]||0)>now)throw Error('이 보상의 재사용 대기시간이 남아 있습니다.');
 if(kind==='investment'){
  if(r.voucherWeek===weekNumber(now))throw Error('투자 어음은 한국 시간 주간마다 한 장만 사용할 수 있습니다.');
  const amount=a.qty??0;if(!Number.isSafeInteger(amount)||amount<100||amount>10_000_000)throw Error('본인 투자금 100~10,000,000 D를 입력하세요. 같은 금액을 왕실에서 지원합니다.');
  investAt(s,s.port,amount,now,amount);r.voucherWeek=weekNumber(now);r.stats.matched+=amount;r.stats.grant+=amount;
 }else if(kind==='remote'){
  if(r.remote)throw Error('진행 중인 원격 투자를 마친 뒤 사용하세요.');r.remote={until:now+2*3600000,remaining:30_000_000};r.cooldowns.remote=now+14*3600000;
 }else if(kind==='tariff'){
  if(r.tariff)throw Error('관세 면제 효과는 중첩할 수 없습니다.');r.tariff={until:now+30*60000,remaining:3_000_000};r.cooldowns.tariff=now+30*60000+ROYAL_DAY;
 }else if(kind==='privateer'){
  if(r.permit)throw Error('두 사략 허가 효과를 동시에 사용할 수 없습니다.');
  if(!['combat','reputation'].includes(a.mode??''))throw Error('전투 지원 또는 평판 보호를 선택하세요.');
  const nation=diplomaticNationIds[a.index??-1];
  if(a.mode==='reputation'){
   if(!nation||nation==='독립'||nation===s.nationality||nation==='집행 전단')throw Error('보호할 타국 한 곳을 선택하세요.');
   if(r.guaranteeAt&&now<r.guaranteeAt+3*ROYAL_DAY)throw Error('보증 칙령 사용 후 72시간 동안 평판 보호를 사용할 수 없습니다.');
   r.protectionUntil=now+30*60000;
  }
  r.permit={kind:a.mode as 'combat'|'reputation',until:now+30*60000,remaining:a.mode==='combat'?10:3,fleetId:s.activeFleet,nation:nation??''};r.cooldowns.privateer=now+30*60000+ROYAL_DAY;
 }else{
  const nation=diplomaticNationIds[a.index??-1];
  if(!nation||nation==='독립'||nation==='해적'||nation==='집행 전단'||nation===s.nationality||tierFor(s,nation)>=4)throw Error('해적·집행 전단·자국을 제외한 적대 국가를 선택하세요.');
  if((r.guaranteeTargets[nation]||0)>now)throw Error('같은 국가에는 28일 뒤 다시 사용할 수 있습니다.');
  if(r.protectionUntil&&now<r.protectionUntil+3*ROYAL_DAY)throw Error('평판 보호가 끝난 뒤 72시간이 지나야 보증 칙령을 사용할 수 있습니다.');
  if(s.gold<1_000_000)throw Error('공관 처리비 1,000,000 D가 필요합니다.');
  s.gold-=1_000_000;changeReputation(s,nation,-reputation(s,nation),'국왕 보증 칙령');r.cooldowns.guarantee=now+14*ROYAL_DAY;r.guaranteeTargets[nation]=now+28*ROYAL_DAY;r.guaranteeAt=now;r.stats.guaranteeFees+=1_000_000;
 }
 r.inventory=r.inventory.filter(i=>i.id!==item.id);
 return `${royalRewardRules[kind].name} 사용${kind==='investment'?` · 본인 ${a.qty!.toLocaleString()} D + 왕실 ${a.qty!.toLocaleString()} D 투자 · 미사용 액면 소멸`:kind==='guarantee'?' · 처리비 1,000,000 D · 중립 복구':''}.`;
}
