import {cacheLeagueBulletins} from './portfolio-bulletins';
import {migrateThamesClubs} from './thames-club';
import {ensureEnterprise,operateEnterprise,settleEnterprise,acquisitionBlock,linkedOwnership,brandMultiplier,type Enterprise,type EnterpriseAction} from './enterprise';
import {SANDBOX_CLUBS,acquisition,customClub,distributionRate,ownershipLabel,standardAcquisition,hasControl,type Acquisition,type AcquisitionInput,type CustomClubInput} from './empire-sandbox';
import type {ClubSnapshot} from './empire-protocol';
import {ensureBrand,changeBrand,firstCompanyIdentity,recoverBrands,type Brand,type BrandAction} from './empire-brand';
import {ensureFinance,assertOperating,reconcileFinance,settleSolvency,financeSnapshot,type Finance} from './empire-finance';
import {ensureClubOperations,clubDistribution,settleClub,type ClubOperations} from './empire-clubs';
import {ensureFootball,advanceFootball,footballClubContext} from './football-season';
import {footballLeague,footballGovernance,type FootballState,type FootballPolicy} from './football-rules';
import {setFootballPolicy} from './football-roster';
import {setSupportPolicy,dropSupport,type ParentSupport} from './parent-support';
import {guardAction} from './empire-finance';
import {operateExtra,operateClosed,weeklyExtra,reconcileExtra,supportExtra,isExtra,type ExtraAction} from './empire-extra';
import {afterWeek,type Halt,type ClubObjective} from './empire-outlook';
import type {Governance} from './governance';
import type {CouponBook} from './support-coupons';
import {migrateCouponWording} from './support-coupons';
export type Sport='football'|'baseball'|'football-us'|'racing'|'basketball'|'hockey'|'esports'|'rugby';
export const SPORTS:Record<Sport,string>={football:'축구',baseball:'야구','football-us':'미식축구',racing:'레이싱',basketball:'농구',hockey:'아이스하키',esports:'이스포츠',rugby:'럭비 유니온'};
export type NativeClub={mandate?:import('./empire-outlook').Mandate;reviews?:import('./empire-outlook').Mandate[];objective?:ClubObjective;legacyNames?:string[];nation?:string;catalogNote?:string;leagues?:string[];logoCrop?:{x:number;y:number;width:number;height:number;sourceWidth:number;sourceHeight:number};footballOwnership?:'realistic'|'legacy-fictional'|'sandbox-fictional';brand?:Brand;operations?:ClubOperations;logo?:string;sourceUrl?:string;stadium?:string;treasury?:number;expired?:boolean;board?:{area:'facilities'|'commercial'|'academy'|'staff';cost:number;week:number};searchNames?:string;league?:string;source?:string;sourceId?:string;acquisition?:Acquisition;id:string;name:string;city:string;sport:Sport;price:number;fans:number;strength:number;facilities:number;commercial:number;academy:number;staff:number;ticket:number;sponsor:string|null;contractWeeks:number;lastProfit:number;wins:number;played:number;morale:number};
export const CATALOG:NativeClub[]=[];
export const SPONSORS=[{id:'local',name:'지역 파트너',pay:110000,weeks:12,threshold:0},{id:'national',name:'전국 브랜드',pay:260000,weeks:16,threshold:2},{id:'global',name:'글로벌 파트너',pay:560000,weeks:24,threshold:4}];
// origin: 'device' = a career read from this device's saves, 'file' = from a unified save file, 'online' = a link made
// by the earlier online bridge (kept as it was, no longer refreshed). status flags a device link whose slot is gone or now runs another club.
export type Link={id:string;game:string;snapshot:ClubSnapshot;syncedAt:string;origin?:'device'|'file'|'online';status?:'missing'|'changed'};
export type State={governance?:Governance;coupons?:CouponBook;dividends?:import('./support-coupons').DividendBook;halt?:Halt;autoStop?:'off';outlookLog?:{week:number;predicted:number;actual:number}[];support?:ParentSupport;clubNews?:import('./season-bulletin').Bulletin[];portfolioSeasons?:Record<string,import('./portfolio-season').PortfolioSeason>;football?:FootballState;runId?:string;brand?:Brand;finance?:Finance;enterprise?:Enterprise;sandbox?:boolean;name:string;week:number;cash:number;debt:number;reputation:number;seed:number;clubs:NativeClub[];links:Link[];ledger:{week:number;label:string;amount:number}[];reports:{week:number;text:string}[];history:{week:number;cash:number;profit:number}[];pending:{kind?:'invest'|'dividend';id:string;game:string;linkId:string;amount:number;cost:number}[]};
export type Action=ExtraAction|{type:'squad43';id:string;assignment:'gm'|'coach'|'default'|{player:string;number:number}}|{type:'parentSupport';id:string;value:'auto'|'off'}|{type:'footballPolicy';id:string;policy:FootballPolicy}|EnterpriseAction|BrandAction|{weeks?:1|4|26|52;form?:string;type:'acquire'|'upgrade'|'sponsor'|'ticket'|'advance'|'loan'|'repay'|'rename'|'unlink'|'ownership'|'renew'|'reset'|'clubSupport'|'clubDistribution';id?:string;area?:string;value?:number|string;acquisition?:AcquisitionInput;customClub?:CustomClubInput};
export function initialState(sandbox=false):State{return {runId:crypto.randomUUID(),brand:{awareness:100},finance:{version:1,liquidityWeeks:0,insolvencyWeeks:0,lossWeeks:0,lastInterest:0},sandbox,name:sandbox?'EMPIRE SANDBOX':'EMPIRE SPORTS GROUP',week:1,cash:160000000,debt:0,reputation:20,seed:619937,clubs:[],links:[],ledger:[],reports:[{week:1,text:sandbox?'개발자 샌드박스 · 자본 무제한. 구단과 인수 형태를 자유롭게 선택하세요.':'그룹 설립 자본 $160M이 입금되었습니다. 첫 구단을 인수하거나 기존 구단주 커리어를 연결하세요.'}],history:[{week:1,cash:160000000,profit:0}],pending:[]};}
export function ensureState(s:State){s.runId??='legacy';migrateLinks(s);migrateCouponWording(s);migrateThamesClubs(s);ensureEnterprise(s);ensureBrand(s);ensureFinance(s);for(const c of s.clubs){if(c.reviews)c.reviews=c.reviews.slice(0,8);const reference=SANDBOX_CLUBS.find(x=>x.id===c.id);if(reference?.logo&&!c.brand?.emblem)c.logo=reference.logo;if(reference?.sport==='esports'){c.source=reference.source;c.sourceId=reference.sourceId;}if(reference&&reference.legacyNames?.includes(c.name)&&c.brand?.changedWeek===undefined)c.name=reference.name;if(footballLeague(c)&&!c.footballOwnership)c.footballOwnership=footballGovernance(c)!=='private'&&((c.acquisition?.share??100)>0||!['supporters','management','foundation'].includes(c.acquisition?.kind||'full'))?'legacy-fictional':'realistic';ensureClubOperations(c);}ensureFootball(s,[...CATALOG,...SANDBOX_CLUBS]);return s;}
// Links of the earlier online bridge keep their snapshot and are marked 'online'. Funding and dividend requests that
// waited for that bridge can never complete now: their reserved cash is returned once and the requests are closed.
export function migrateLinks(s:State){
 for(const l of s.links)if(!l.origin)l.origin='online';
 if(s.pending?.length){for(const p of s.pending)if(p.cost>0)entry(s,'미반영 자금 지원 환급',p.cost);s.reports.unshift({week:s.week,text:'온라인 연동 자금 요청을 종료하고 예약금을 환급했습니다.'});s.pending=[];}
}
export const money=(n:number)=>'$'+(Math.abs(n)>=1e9?(n/1e9).toFixed(2)+'B':Math.abs(n)>=1e6?(n/1e6).toFixed(2)+'M':Math.abs(n)>=1000?(n/1000).toFixed(0)+'K':n.toFixed(0));
export const upgradeCost=(c:NativeClub,area:string)=>Math.round(c.price*.016*(Number(c[area as keyof NativeClub])+1));
export function entry(s:State,label:string,amount:number){if(!s.sandbox)s.cash=Math.round(s.cash+amount);s.ledger.unshift({week:s.week,label,amount});s.ledger=s.ledger.slice(0,300);}
const rand=(s:State)=>{s.seed=(Math.imul(s.seed,1664525)+1013904223)>>>0;return s.seed/4294967296;};
function pay(s:State,label:string,n:number){if(!Number.isFinite(n)||n<0||(!s.sandbox&&s.cash<n))throw Error('그룹 가용 자금이 부족합니다.');entry(s,label,-n);}
export function operate(source:State,a:Action){const s=ensureState(structuredClone(source));const market=[...CATALOG,...SANDBOX_CLUBS];
 const tools={entry,fresh:()=>ensureState(initialState(false)),roll:()=>rand(s)};
 if(!a||typeof a!=='object')throw Error('경영 명령을 확인하세요.');
 if(a.type==='reset'){if(a.value!=='RESET')throw Error('새 게임 시작을 확인하세요.');return initialState(!!s.sandbox);}
 if(isExtra(a)){const closed=operateClosed(s,a,tools);if(closed)return closed;}
 assertOperating(s);reconcileExtra(s,tools);guardAction(s,a);
 if(isExtra(a)){const extra=operateExtra(s,a,tools);if(extra)return extra;throw Error('지원하지 않는 경영 명령입니다.');}
 if(a.type==='advance'&&a.weeks!==undefined){
  if(![1,4,26,52].includes(a.weeks))throw Error('진행 기간을 선택하세요.');
  delete s.halt;let next=s;const from=s.week;
  for(let i=0;i<a.weeks&&!next.finance?.gameOver&&!next.governance?.dismissed;i++){const before=next;next=operate(next,{type:'advance'});if(afterWeek(before,next,from,a.weeks,i===a.weeks-1))break;}
  next.reports.unshift({week:next.week,text:`기간 결산: W${from} → W${next.week} · 자금 변동 ${money(next.cash-s.cash)}`});
  next.reports=next.reports.slice(0,100);return next;
 }

 if(a.type==='squad43'){const c=s.clubs.find(x=>x.id===a.id);if(!c||c.expired||linkedOwnership(s,c)||!hasControl(c,s.sandbox))throw Error('운영 가능한 독립 구단의 경영권이 필요합니다.');const f=footballClubContext(s,c);if(!f)throw Error('CGL 또는 ARF 구단을 선택하세요.');
  if(f.team.authority!=='empire')throw Error('Control required');
  const v=a.assignment;
  if(v==='default')delete f.team.renewBy;
  else if(v==='gm'||v==='coach')f.team.renewBy=v;
  else{
   const p=f.team.players.find(p=>p.id===v?.player);
   if(!p||!Number.isInteger(v.number)||v.number<0||v.number>99)throw Error('0–99');
   const q=f.team.players.find(x=>x.id!==p.id&&x.number===v.number);
   if(q){if(p.number==null)delete q.number;else q.number=p.number}
   p.number=v.number;
  }
  return s;
 }
 if(a.type==='footballPolicy'){const c=s.clubs.find(x=>x.id===a.id);if(!c||c.expired||linkedOwnership(s,c)||!hasControl(c,s.sandbox))throw Error('운영 가능한 독립 구단의 경영권이 필요합니다.');const f=footballClubContext(s,c);if(!f)throw Error('CGL 또는 ARF 구단을 선택하세요.');if(f.team.cashFloorWeeks>=4&&a.policy?.departmentBudget>f.team.policy.departmentBudget)throw Error('운영자금을 지원한 뒤 예산을 늘리세요.');setFootballPolicy(f.team,f.league,a.policy);s.reports.unshift({week:s.week,text:c.name+' 선수 예산·경기부서·회원 정책을 단장에게 전달했습니다.'});return s;}
 if(a.type==='parentSupport'){setSupportPolicy(s,a.id,a.value);return s;}
 if(a.type==='enterprise'){operateEnterprise(s,a,market);reconcileFinance(s);s.reports=s.reports.slice(0,100);return s;}
 if(a.type==='rebrand'||a.type==='brandPromotion'){
  const target=a.id?s.clubs.find(c=>c.id===a.id):s;if(!target)throw Error('보유 구단을 선택하세요.');
  if(a.id){const c=target as NativeClub;if(c.expired||linkedOwnership(s,c))throw Error('활성 독립 경영 구단만 브랜드를 변경할 수 있습니다.');if(!s.sandbox&&(!hasControl(c)||(c.acquisition?.share??100)<50))throw Error('구단 브랜드 변경·홍보는 지분 50% 이상의 경영권이 필요합니다.');}
  const b=ensureBrand(target);
  if(a.type==='rebrand'){if(changeBrand(target,a.name,a.emblem,s.week,!a.id&&firstCompanyIdentity(s))){s.reports.unshift({week:s.week,text:`${target.name} 브랜드 변경 · 인지도 ${b.awareness.toFixed(0)}%. 상품·광고·후원 수입이 전파 속도에 따라 회복됩니다.`});if(a.id)for(const p of s.enterprise!.campaigns)if(p.club===a.id)p.name=target.name;}}
  else{if(b.lastPromotion===s.week)throw Error('이번 주 브랜드 전파 캠페인을 이미 진행했습니다.');if(b.awareness>=100)throw Error('브랜드 인지도가 이미 회복되었습니다.');pay(s,target.name+' 브랜드 전파 캠페인',a.id?250000:400000);b.awareness=Math.min(100,b.awareness+12);b.lastPromotion=s.week;}
  reconcileFinance(s);return s;
 }
 const c=s.clubs.find(c=>c.id===a.id);if(c&&['upgrade','ticket','sponsor','clubSupport','clubDistribution'].includes(a.type)){if(c.expired)throw Error('운영 계약이 종료되었습니다. 계약을 갱신하세요.');if(linkedOwnership(s,c))throw Error('연결된 원본 매니저 게임에서 구단을 운영하세요.');}
 if(!s.sandbox&&(a.customClub||a.acquisition||a.type==='ownership'))throw Error('계약 수치 직접 입력은 개발자 샌드박스 전용입니다.');
 if(a.type==='acquire'){
  const target=a.customClub?customClub(a.customClub):market.find(c=>c.id===a.id);
  if(!target||acquisitionBlock(s,target))throw Error('인수할 수 없는 구단입니다. 연동 소유권과 경쟁사 보유 상태를 확인하세요.');
  const purchased=structuredClone(target),bid=s.enterprise!.bids.find(b=>b.club===target.id);
  purchased.acquisition=s.sandbox?acquisition(a.acquisition,purchased,s.week,s.name):standardAcquisition(a.form,purchased,s.week,s.name,bid?.premium||0);
  if(footballLeague(purchased))purchased.footballOwnership=s.sandbox&&footballGovernance(purchased)!=='private'?'sandbox-fictional':'realistic';
  pay(s,target.name+' 인수',purchased.acquisition.cost);ensureClubOperations(purchased);s.clubs.push(purchased);ensureFootball(s,market);s.reputation=Math.min(100,s.reputation+3);
  if(bid){s.enterprise!.bids=s.enterprise!.bids.filter(b=>b.club!==target.id);const rival=s.enterprise!.rivals.find(r=>r.id===bid.rival)!;rival.pressure=Math.min(100,rival.pressure+10);s.reports.unshift({week:s.week,text:target.name+' 경쟁 인수전 승리 · 프리미엄 '+Math.round(bid.premium*100)+'%'});}
  if(s.sandbox)for(const r of s.enterprise!.rivals)r.clubs=r.clubs.filter(id=>id!==target.id);
  s.reports.unshift({week:s.week,text:target.name+' 인수 완료 · '+ownershipLabel(purchased)});
 }
 else if(a.type==='renew'){if(!c||!c.acquisition?.expires||!['management','lease'].includes(c.acquisition.kind))throw Error('기간제 운영 계약을 선택하세요.');if(linkedOwnership(s,c))throw Error('원본 매니저에서 운영하는 구단입니다.');const deal=standardAcquisition(c.acquisition.kind,c,s.week,s.name);pay(s,c.name+' 운영 계약 갱신',deal.cost);c.acquisition=deal;c.expired=false;s.reports.unshift({week:s.week,text:c.name+' 운영 계약 갱신 · W'+deal.expires+'까지'});}
 else if(a.type==='ownership'){
  if(!c)throw Error('보유 구단을 선택하세요.');c.acquisition=acquisition(a.acquisition,c,s.week,s.name);if(footballLeague(c))c.footballOwnership=footballGovernance(c)!=='private'?'sandbox-fictional':'realistic';s.reports.unshift({week:s.week,text:c.name+' 소유 구조 변경 · '+ownershipLabel(c)});
 }
 else if(a.type==='upgrade'){
  if(!c||!['facilities','commercial','academy','staff'].includes(a.area||''))throw Error('투자 대상을 선택하세요.');if(!hasControl(c,s.sandbox))throw Error('소수 지분 구단은 경영진이 직접 운영합니다.');if(!s.sandbox&&c.acquisition?.kind==='management'&&['facilities','academy'].includes(a.area!))throw Error('위탁 경영은 시설 소유권 투자를 할 수 없습니다.');
  const area=a.area as 'facilities'|'commercial'|'academy'|'staff';if(c[area]>=5)throw Error('이미 최고 등급입니다.');if(c.board)throw Error('공동 의결 중인 투자를 먼저 확인하세요.');const amount=upgradeCost(c,area);pay(s,c.name+' '+({facilities:'시설',commercial:'상업',academy:'육성',staff:'운영진'}[area])+' 투자',amount);
  if(!s.sandbox&&['consortium','supporters'].includes(c.acquisition?.kind||'')){c.board={area,cost:amount,week:s.week};s.reports.unshift({week:s.week,text:c.name+' 투자안 제출 · 다음 주 공동 의결 후 승인 또는 환급'});}else c[area]++;
 }
 else if(a.type==='ticket'){if(!c||!Number.isInteger(a.value)||Number(a.value)<20||Number(a.value)>120)throw Error('관람료는 $20~120입니다.');if(!hasControl(c,s.sandbox))throw Error('소수 지분 구단은 관람료를 직접 설정할 수 없습니다.');if(!s.sandbox&&c.acquisition?.kind==='supporters'&&Number(a.value)>70)throw Error('회원 공동 소유 구단의 관람료 상한은 $70입니다.');c.ticket=Number(a.value);}
 else if(a.type==='sponsor'){const p=SPONSORS.find(p=>p.id===a.value);if(!c||!p||c.commercial<p.threshold||c.contractWeeks>0)throw Error('스폰서 계약 조건을 확인하세요.');if(!hasControl(c,s.sandbox))throw Error('소수 지분 구단은 후원을 직접 설정할 수 없습니다.');c.sponsor=p.id;c.contractWeeks=p.weeks;const o=ensureClubOperations(c),bonus=Math.round(p.pay*2*brandMultiplier(s)*(.45+.55*ensureBrand(c).awareness/100));c.treasury!+=bonus;o.retainedEarnings+=bonus;o.transfers.unshift({week:s.week,kind:'sponsor',amount:bonus,gross:bonus});o.transfers=o.transfers.slice(0,60);}
 else if(a.type==='clubSupport'||a.type==='clubDistribution'){
  if(!c||!Number.isSafeInteger(a.value)||Number(a.value)<=0||Number(a.value)>1e12)throw Error('구단과 1달러 이상의 정수 금액을 입력하세요.');const amount=Number(a.value),o=ensureClubOperations(c);
  if(a.type==='clubSupport'){pay(s,c.name+' 운영자금 지원',amount);c.treasury!+=amount;o.support+=amount;o.transfers.unshift({week:s.week,kind:'support',amount,gross:amount});}
  else{const q=clubDistribution(c);if(amount>q.amount||q.rate<=0)throw Error('운영 예비자금과 누적 이익을 고려한 회수 가능 금액을 초과했습니다.');const gross=Math.ceil(amount/q.rate);c.treasury!-=gross;o.retainedEarnings-=gross;o.distributed+=amount;entry(s,c.name+' 운영 이익 회수',amount);o.transfers.unshift({week:s.week,kind:'distribution',amount,gross});}
  o.transfers=o.transfers.slice(0,60);s.reports.unshift({week:s.week,text:c.name+(a.type==='clubSupport'?' 운영자금 지원 ':' 모기업 이익 회수 ')+money(amount)+' · 구단 잔고 '+money(c.treasury!)});
 }
 else if(a.type==='loan'){const amount=s.sandbox?20e6:financeSnapshot(s).loanAmount;if(amount<=0)throw Error('현재 순자산과 부채에 따른 차입 한도에 도달했습니다.');s.debt+=amount;entry(s,'운영 대출 실행',amount);}
 else if(a.type==='repay'){if(!s.debt)throw Error('상환할 대출이 없습니다.');const amount=Math.min(s.debt,20000000);pay(s,'대출 원금 상환',amount);s.debt-=amount;}
 else if(a.type==='rename'){if(typeof a.value!=='string')throw Error('그룹 이름을 입력하세요.');changeBrand(s,a.value,undefined,s.week,firstCompanyIdentity(s));}
 else if(a.type==='unlink'){if(s.pending.some(p=>p.linkId===a.id))throw Error('처리 중인 자금 요청을 먼저 확인하세요.');s.links=s.links.filter(l=>l.id!==a.id);dropSupport(s,String(a.id));reconcileExtra(s,tools);}
 else if(a.type==='advance'){
  s.week++;advanceFootball(s,market);let total=0;
  for(const club of s.clubs){
   if(linkedOwnership(s,club))continue;
   if(club.acquisition?.expires&&club.acquisition.expires<s.week){if(!club.expired){club.expired=true;s.reports.unshift({week:s.week,text:club.name+' 운영 계약 만료 · 운영권과 주간 배분 종료'});}club.lastProfit=0;continue;}
   if(club.board&&club.board.week<s.week){const b=club.board,approved=rand(s)<.55+s.reputation/250;if(approved)club[b.area]++;else entry(s,club.name+' 공동 의결 부결·투자금 환급',b.cost);s.reports.unshift({week:s.week,text:club.name+' '+(club.acquisition?.kind==='supporters'?'회원 투표':'이사회 의결')+' · '+(approved?'투자 승인':'투자 부결·환급')});delete club.board;}
   total+=settleClub(s,club,market,()=>rand(s));
  }
  cacheLeagueBulletins(s);
  total+=settleEnterprise(s,market);const interest=financeSnapshot(s).interest,overhead=100000+s.clubs.length*25000;
  entry(s,'본사 운영비',-overhead);entry(s,'대출 이자',-interest);s.finance!.lastInterest=interest;total-=overhead+interest;
  recoverBrands(s);s.history.push({week:s.week,cash:s.cash,profit:total});s.history=s.history.slice(-104);settleSolvency(s,total,(label,n)=>entry(s,label,n));weeklyExtra(s,tools);
  supportExtra(s,tools);
 }else throw Error('지원하지 않는 경영 명령입니다.');reconcileFinance(s);s.reports=s.reports.slice(0,100);return s;
}
