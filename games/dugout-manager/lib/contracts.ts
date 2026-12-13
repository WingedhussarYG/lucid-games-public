import {recordCash} from './accounting';
import contractRosters from './data/contract-rosters.json';
import type {Game,Player,Team} from './baseball-types';
import type {ContractKind,PlayerContract,WaiverCase} from './contract-types';
import {CONTRACT_REVISION,contractLimits,KRW_PER_GAME_DOLLAR,JPY_PER_GAME_DOLLAR} from './contract-rules';
import {addDays,daysBetween,overall,isPitcher,activeLimit} from './rules';
import {careerEvidence} from './player-career';
import {repairLineup} from './roster';
import {standings} from './schedule';
import {countsOnFortyMan,isLongTermIL} from './forty-man';

export function contractState(g:Game){return g.contracts??={revision:CONTRACT_REVISION,lastDay:'',waivers:[],drafts:[],debts:[],events:[]};}
export function contractOf(g:Game,p:Player):PlayerContract{
 if(p.contract)return p.contract;
 const league=g.teams.find(t=>t.id===p.team)?.league||p.draft?.league||'GLB',e=careerEvidence(p),years=e?.rows.map(r=>r.year)||[];
 const first=p.draft?.year||(years.length?Math.min(...years):Math.max(2026,p.age<22?g.year:g.year-(p.age-22)));
 // Real professional signing date, option usage and service days are not in a
 // box-score feed. Do not present these simulation initializers as verified facts.
 return p.contract={kind:league==='GLB'?(p.forty?'major':'minor'):(league==='JDL'||league==='KDL')&&((contractRosters as Record<string,{kind:string}>)[p.id]?.kind==='development'||p.number>=100)?'development':'standard',status:'normal',league,signedYear:first,signedAge:Math.max(16,p.age-(g.year-first)),historyEstimated:!p.draft,outrights:0,minorDays:0,serviceDays:0,countYear:g.year,lastDay:g.day,consentUntil:'',refusedUntil:'',restrictedUntil:'',playerRequest:false,noSignUntil:'',noWaiveUntil:'',developmentSince:(league==='JDL'||league==='KDL')&&((contractRosters as Record<string,{kind:string}>)[p.id]?.kind==='development'||p.number>=100)?g.year:0,priorRegistered:p.forty||!!e?.rows.length,postseasonBlockedYear:0,militaryYears:0,faYear:0,guaranteed:!!(p.majorContract||p.forty||league!=='GLB'||p.contractEnd>g.year),optionStart:p.forty&&p.level!=='active'&&p.level!=='IL'?g.day:'',proDays:0,fullSeasons:Math.max(0,g.year-first),extraOptionUsed:false};
}
export function ensureContracts(g:Game){contractState(g);if(g.match)return g;for(const p of g.players){
 const c=contractOf(g,p);
 if(c.league==='GLB'&&p.level==='IL'&&c.sixtyDayIL===undefined)c.sixtyDayIL=isLongTermIL(g.day,p);
}return g;}
export function canParticipate(p:Player){return !p.contract||p.contract.status==='normal';}
export function canRegister(p:Player){return canParticipate(p)&&p.contract?.kind!=='development';}
export function registerMajor(g:Game,p:Player){const c=contractOf(g,p);p.forty=true;p.majorContract=true;c.kind='major';c.guaranteed=true;c.priorRegistered=true;c.optionStart='';p.salary=Math.max(p.salary,780000);p.contractAav=Math.max(p.contractAav||0,p.salary);}
export function contractNote(g:Game,p:Player,text:string){const state=contractState(g);state.events.unshift({date:g.day,player:p.id,team:p.team,text:p.name+' · '+text});state.events=state.events.slice(0,240);if(p.team===g.career.clubJob)g.news.unshift({date:g.day,text:p.name+' · '+text});g.news=g.news.slice(0,150);}
export function checkRegistrationFreeze(g:Game,league:string){if(league!=='KDL'||g.year%2===0)return;const dates=g.fixtures.filter(f=>f.league==='KDL'&&!f.series).map(f=>f.date).sort();const last=dates.at(-1);if(last&&g.day>last&&g.day<`${g.year}-11-20`)throw Error('KDL 2차 드래프트 전 신분 변경 동결 기간입니다. 보호명단을 확정하고 지명을 마치세요.');}
function clubPlayer(g:Game,id:string){if(g.match)throw Error('진행 중인 경기를 확정하세요.');const p=g.players.find(p=>p.id===id&&p.team===g.career.clubJob),t=g.teams.find(t=>t.id===p?.team);if(!p||!t||t.league==='NAT')throw Error('내 프로 구단 선수를 선택하세요.');return {p,t,c:contractOf(g,p)};}
export function registeredCount(g:Game,t:Team,except=''){return g.players.filter(p=>p.team===t.id&&p.id!==except&&(t.league==='GLB'?countsOnFortyMan(g.day,p):contractOf(g,p).kind==='standard'&&contractOf(g,p).status!=='restricted')).length;}
export function registrationSpace(g:Game,t:Team,p:Player){if(t.league==='NAT'||t.league==='TDL')return;if(registeredCount(g,t,p.id)>=contractLimits[t.league])throw Error(`${t.league} 정식 명단 ${contractLimits[t.league]}명에 빈자리가 필요합니다.`);}
export function minorRefusalRight(g:Game,p:Player){return contractOf(g,p).league==='GLB'&&p.service>=5;}
export function requestMinorConsent(g:Game,id:string){const {p,c}=clubPlayer(g,id);if(c.league!=='GLB'||!minorRefusalRight(g,p))throw Error('마이너 거부권이 있는 선수만 동의를 요청할 수 있습니다.');if(c.refusedUntil>g.day)throw Error(`${c.refusedUntil}까지는 재협상할 수 없습니다.`);
 const teammates=g.players.filter(x=>x.team===p.team&&x.pos===p.pos&&canRegister(x));const accepts=p.injuryUntil>g.day||teammates.some(x=>overall(x)>overall(p)+5)||overall(p)<58;
 if(accepts){c.consentUntil=addDays(g.day,30);contractNote(g,p,'선수가 30일간 마이너 배정에 동의했습니다.');}else{c.refusedUntil=addDays(g.day,30);contractNote(g,p,'선수가 마이너 배정을 거부했습니다. 1군 유지·트레이드·정식 방출 절차를 검토하세요.');}return g;}
export function checkMinorAssignment(g:Game,p:Player){const c=contractOf(g,p);if(!canParticipate(p))throw Error('현재 공시·제한 상태를 먼저 해결하세요.');if(c.rule5&&!c.rule5.complete)throw Error('Rule 5 지명 선수는 웨이버와 원소속 구단 반환 절차 없이 마이너로 보낼 수 없습니다.');if(minorRefusalRight(g,p)&&c.consentUntil<g.day)throw Error('GLB 서비스 5년 이상 선수입니다. 선수의 마이너 배정 동의가 필요합니다.');if(p.options<=0&&p.optionYear!==g.year&&!(c.fullSeasons<5&&!c.extraOptionUsed))throw Error('옵션이 없습니다. DFA 후 아웃라이트 웨이버를 진행하세요.');if(p.demotions>=5)throw Error('시즌 5회 옵션 배정을 사용했습니다. 다음 배정에는 웨이버가 필요합니다.');}
export function optionAssignment(g:Game,p:Player){checkMinorAssignment(g,p);p.demotions++;const c=contractOf(g,p);if(p.options<=0&&p.optionYear!==g.year&&c.fullSeasons<5&&!c.extraOptionUsed){p.options=1;c.extraOptionUsed=true;}c.optionStart=g.day;}
export function remainingGuarantee(g:Game,p:Player){const c=contractOf(g,p);if(!c.guaranteed)return 0;const fraction=Math.max(0,Math.min(1,daysBetween(g.day,`${g.year+1}-01-01`)/365));return Math.round(p.salary*(Math.max(0,p.contractEnd-g.year)+fraction));}
export function makeFreeAgent(g:Game,p:Player,payGuarantee=true){const c=contractOf(g,p),from=p.team,t=g.teams.find(t=>t.id===from),owed=payGuarantee?remainingGuarantee(g,p):0;if(t&&owed){t.budget-=owed;recordCash(g,-owed,'severance',p.name,true,t.id);contractState(g).debts.push({team:from,player:p.id,year:g.year,amount:owed,through:p.contractEnd,aav:p.contractAav??p.salary});}contractNote(g,p,`자유계약 전환 · 잔여 보장액 정산 $${owed.toLocaleString()}`);p.team='FA';p.freeSince=g.day;p.forty=false;p.level='reserve';p.contractEnd=g.year-1;p.majorContract=false;p.contractAav=0;p.returnDate='';c.status='normal';c.guaranteed=false;g.postings=g.postings.filter(x=>x.player!==p.id);if(t)repairLineup(g,t.id);}
function leavePlayable(g:Game,p:Player){const left=g.players.filter(q=>q.team===p.team&&q.id!==p.id&&canRegister(q));if(left.filter(q=>!isPitcher(q)).length<9||!left.some(isPitcher))throw Error('이 절차를 진행하려면 타자 9명과 투수를 확보해야 합니다.');}
export function designatePlayer(g:Game,id:string){const {p,t,c}=clubPlayer(g,id);if(t.league!=='GLB'||!p.forty||c.status!=='normal')throw Error('GLB 40인 명단의 정상 등록 선수만 DFA할 수 있습니다.');leavePlayable(g,p);c.status='dfa';p.forty=false;p.level='AAA';p.returnDate=addDays(g.day,7);contractNote(g,p,`DFA · 40인 제외 · ${p.returnDate}까지 처리. 5일째 미처리 시 아웃라이트 웨이버 자동 신청.`);repairLineup(g,p.team);return g;}
export function placeWaivers(g:Game,id:string,kind:'outright'|'release'='release',ai=false){const p=ai?g.players.find(p=>p.id===id):clubPlayer(g,id).p;if(!p)throw Error('선수가 없습니다.');const t=g.teams.find(t=>t.id===p.team)!,c=contractOf(g,p);if(g.match)throw Error('경기를 먼저 확정하세요.');if(!t||t.league==='NAT'||c.status==='restricted'||c.status==='waivers')throw Error('현재 웨이버를 신청할 수 없습니다.');if(c.noWaiveUntil>g.day)throw Error(`${c.noWaiveUntil} 이후 다시 웨이버를 신청할 수 있습니다.`);if(t.league!=='GLB'&&kind==='outright')throw Error('아웃라이트는 GLB 절차입니다.');checkRegistrationFreeze(g,t.league);leavePlayable(g,p);
 if(t.league==='TDL')throw Error('TDL은 계약 종료 협의를 이용하세요. GLB·KDL 웨이버를 적용하지 않습니다.');
 const state=contractState(g),w:WaiverCase={id:`waiver_${p.id}_${g.day}_${state.waivers.length}`,player:p.id,from:p.team,league:t.league,kind,opened:g.day,deadline:addDays(g.day,t.league==='GLB'?2:8),status:'open',claims:[]};
 state.waivers.push(w);c.status='waivers';if(t.league==='GLB')p.forty=false;p.level=t.league==='GLB'?'AAA':'reserve';contractNote(g,p,`${kind==='outright'?'아웃라이트':'계약 해지'} 웨이버 · ${w.deadline} 처리`);repairLineup(g,p.team);return g;
}
export function releaseProcedure(g:Game,id:string){const {p,t,c}=clubPlayer(g,id);if(!canParticipate(p))throw Error('공시 또는 제한 상태를 먼저 해결하세요.');checkRegistrationFreeze(g,t.league);if(c.rule5&&!c.rule5.complete)return placeWaivers(g,id,'outright');if(t.league==='GLB')return placeWaivers(g,id,'release');if(t.league==='KDL'||t.league==='JDL'){const inSeason=g.day.slice(5)>='02-01'&&g.day.slice(5)<='10-31';if(inSeason&&c.kind==='standard')return placeWaivers(g,id,'release');}leavePlayable(g,p);makeFreeAgent(g,p);return g;}
export function claimWaiver(g:Game,id:string,withdraw=false){if(g.match)throw Error('경기를 먼저 확정하세요.');const w=contractState(g).waivers.find(w=>w.id===id&&w.status==='open'&&g.day<w.deadline),t=g.teams.find(t=>t.id===g.career.clubJob);if(!w||!t||w.from===t.id||w.league!==t.league)throw Error('청구할 수 없는 웨이버입니다.');const p=g.players.find(p=>p.id===w.player)!;if(withdraw){w.claims=w.claims.filter(x=>x!==t.id);return g;}registrationSpace(g,t,p);if(!claimSpace(g,t,p))throw Error('해당 선수의 1군 등록 자리를 먼저 확보하세요.');if(t.budget<p.salary+waiverFee(w.league))throw Error('계약 인수 예산이 부족합니다.');if(!w.claims.includes(t.id))w.claims.push(t.id);return g;}
export function waiverFee(league:string){return league==='KDL'?3e6/KRW_PER_GAME_DOLLAR:league==='JDL'?3.9e6*1.1/JPY_PER_GAME_DOLLAR:0;}
export function reversePriority(g:Game,league:string,from?:string){const rows=standings(g,league as 'GLB'),old=g.history.filter(x=>x.year===g.year-1),pct=(id:string,previous=false)=>{const r=(previous?old:rows).find(x=>x.team===id);return r?r.w/(r.w+r.l||1):.5;};return g.teams.filter(t=>t.league===league).sort((a,b)=>(league==='JDL'&&from?Number(b.division===g.teams.find(t=>t.id===from)?.division)-Number(a.division===g.teams.find(t=>t.id===from)?.division):0)||pct(a.id)-pct(b.id)||pct(a.id,true)-pct(b.id,true)||a.id.localeCompare(b.id));}
// Check the actual post-transaction roster before touching contracts or cash.
// September has two extra roster places, but only one extra pitching place.
// Automated moves must leave a legal path back to the ordinary October limits.
export function fitsActiveRoster42(g:Game,active:Player[],automatic:boolean){
 const limit=activeLimit(g,'GLB'),pitchers=active.filter(isPitcher);
 if(active.length>limit||pitchers.length>(limit===28?14:13))return false;
 if(!automatic||limit!==28||active.length<=26&&pitchers.length<=13)return true;
 const october={...g,day:g.day.slice(0,4)+'-10-01'};
 let flexible=0,arms=0;
 for(const p of active){
  try{checkMinorAssignment(october,p);}catch{continue;}
  flexible++;if(isPitcher(p))arms++;
  if(flexible>=active.length-26&&arms>=pitchers.length-13)return true;
 }
 return false;
}
export function exchangeContracts(g:Game,packages:[Player[],Team][]){
 const moving=new Set(packages.flatMap(([ps])=>ps.map(p=>p.id)));
 for(const [ps,t]of packages){
  checkRegistrationFreeze(g,t.league);for(const p of ps){const c=contractOf(g,p);if(c.status==='restricted'||c.status==='waivers')throw Error('공시·제한 선수는 일반 트레이드로 이동할 수 없습니다.');if(c.second&&!c.second.complete&&c.second.round<3&&g.day<`${c.second.year+1}-11-20`)throw Error('2차 드래프트 의무 등록 전 1년간 계약 양도가 제한됩니다.');}
  const retained=g.players.filter(p=>p.team===t.id&&!moving.has(p.id)),incoming=packages.filter(x=>x[1].id===t.id).flatMap(x=>x[0]);
  if(t.league==='GLB'&&retained.filter(p=>countsOnFortyMan(g.day,p)).length+incoming.filter(p=>countsOnFortyMan(g.day,p)||p.contract?.status==='dfa').length>contractLimits.GLB)throw Error('트레이드 후 40인 명단에 빈자리가 부족합니다.');
  if(t.league==='GLB'){
   const projected=retained.filter(p=>p.level==='active').concat(incoming.filter(p=>p.level==='active'||p.contract?.status==='dfa'));
   if(!fitsActiveRoster42(g,projected,t.id!==g.career.clubJob||g.career.mode==='owner'))throw Error('트레이드에 앞서 영입 선수의 1군 등록 자리를 확보하세요.');
  }
  if(retained.filter(p=>p.level==='active').length+incoming.filter(p=>p.level==='active'||p.contract?.status==='dfa').length>activeLimit(g,t.league as 'GLB'))throw Error('트레이드에 앞서 영입 선수의 1군 등록 자리를 확보하세요.');
 }
 for(const [ps,t]of packages)for(const p of ps){const c=contractOf(g,p),dfa=c.status==='dfa';p.team=t.id;c.league=t.league;c.status='normal';if(dfa){p.forty=true;p.level='active';}p.returnDate='';if(p.forty)c.kind='major';}
}
export function promoteDevelopment(g:Game,id:string){const {p,t,c}=clubPlayer(g,id);if(c.kind!=='development'||c.status!=='normal')throw Error('정상 육성 계약 선수를 선택하세요.');if(t.league==='KDL'&&g.day.slice(5)<'05-01')throw Error('KDL 육성선수는 5월 1일부터 정식 등록할 수 있습니다.');if(t.league==='JDL'&&g.day.slice(5)>'07-31'&&g.day.slice(5)<'11-01')throw Error('JDL 정식 계약 전환 기한은 7월 31일입니다.');registrationSpace(g,t,p);c.kind='standard';c.priorRegistered=true;p.salary=Math.max(p.salary,t.league==='KDL'?(g.year>=2027?33e6:30e6)/KRW_PER_GAME_DOLLAR:4.4e6/JPY_PER_GAME_DOLLAR);contractNote(g,p,'육성 계약 → 정식 선수 등록 · 1군 콜업 가능');return g;}
export function requestVoluntary(g:Game,id:string){const {p,t,c}=clubPlayer(g,id);if(!['KDL','JDL'].includes(t.league)||c.status!=='normal')throw Error('KDL 임의해지 또는 JDL 임의은퇴 상담 대상이 아닙니다.');if(p.age<35&&p.injuryUntil<=addDays(g.day,90)){contractNote(g,p,'선수가 현역 활동을 계속하겠다는 의사를 밝혔습니다.');return g;}c.playerRequest=true;contractNote(g,p,'선수가 자발적인 활동 중단을 요청했습니다. 구단 승인 후 공시됩니다.');return g;}
export function approveVoluntary(g:Game,id:string){const {p,t,c}=clubPlayer(g,id);if(!c.playerRequest||!['KDL','JDL'].includes(t.league))throw Error('선수 본인의 활동 중단 요청이 먼저 필요합니다.');leavePlayable(g,p);checkRegistrationFreeze(g,t.league);c.status='restricted';c.restrictedUntil=t.league==='KDL'?`${g.year+1}${g.day.slice(4)}`:g.day;c.playerRequest=false;p.level='reserve';p.forty=false;contractNote(g,p,t.league==='KDL'?`임의해지 공시 · ${c.restrictedUntil}부터 복귀 신청 가능`:'임의은퇴 공시 · 보류권 유지 · 복귀 시 구단 승인 필요');repairLineup(g,p.team);return g;}
export function reinstateVoluntary(g:Game,id:string){const {p,t,c}=clubPlayer(g,id);if(c.status!=='restricted'||c.restrictedUntil>g.day)throw Error(`${c.restrictedUntil}부터 복귀할 수 있습니다.`);registrationSpace(g,t,p);c.status='normal';p.contractEnd=Math.max(p.contractEnd,g.year);contractNote(g,p,'선수 복귀 신청·구단 승인 완료');return g;}
export function configureSignedContract(g:Game,p:Player,t:Team,kind:ContractKind){checkRegistrationFreeze(g,t.league);if(t.league==='GLB'&&!['major','minor'].includes(kind)||t.league!=='GLB'&&!['standard','development'].includes(kind))throw Error('이 리그에서 사용할 수 없는 계약 유형입니다.');const c=contractOf(g,p);if(c.noSignUntil>g.day&&c.league===t.league)throw Error(`${c.noSignUntil}까지 해당 리그와 계약할 수 없습니다.`);if(t.league==='JDL'&&kind==='standard'&&g.day.slice(5)>'07-31'&&g.day.slice(5)<'11-01')throw Error('JDL 정식 계약 기한은 7월 31일입니다.');if(kind==='development'&&t.league==='KDL'&&g.world?.drafts.some(d=>d.candidates.some(x=>x.player.id===p.id&&x.path==='대학 조기 참가'&&!x.selectedBy)))throw Error('대학 조기 참가 미지명 선수는 육성 계약을 맺을 수 없습니다.');if(kind==='major'||kind==='standard')registrationSpace(g,t,p);c.kind=kind;c.status='normal';c.league=t.league;c.guaranteed=kind==='major'||kind==='standard';if(kind==='development')c.developmentSince||=g.year;p.majorContract=kind==='major';p.forty=kind==='major';p.level=t.league==='GLB'?'AAA':'reserve';p.returnDate='';}
function claimSpace(g:Game,t:Team,p:Player){const c=contractOf(g,p),activeRequired=t.league==='GLB'&&(p.options===0||p.service>=5||!!c.rule5&&!c.rule5.complete);return registeredCount(g,t)<contractLimits[t.league as 'GLB']&&(!activeRequired||fitsActiveRoster42(g,[...g.players.filter(x=>x.team===t.id&&x.level==='active'),p],t.id!==g.career.clubJob||g.career.mode==='owner'));}
function resolveWaiver(g:Game,w:WaiverCase){const p=g.players.find(p=>p.id===w.player&&p.team===w.from);if(!p){w.status='cancelled';return;}const c=contractOf(g,p),fee=waiverFee(w.league);const clubs=reversePriority(g,w.league,w.from);
 for(const t of clubs){if(t.id===w.from||t.id===g.career.clubJob)continue;const pool=g.players.filter(x=>x.team===t.id&&x.pos===p.pos);if(t.budget>=p.salary+fee&&claimSpace(g,t,p)&&(pool.length<2||overall(p)>Math.max(...pool.map(overall))+3)&&!w.claims.includes(t.id))w.claims.push(t.id);}
 const winner=clubs.find(t=>w.claims.includes(t.id)&&t.budget>=fee&&claimSpace(g,t,p));
 if(winner){const from=g.teams.find(t=>t.id===w.from)!;winner.budget-=fee;from.budget+=fee;recordCash(g,-fee,'playerPurchases',p.name,true,winner.id);recordCash(g,fee,'playerSales',p.name,true,from.id);c.status='normal';p.team=winner.id;p.forty=w.league==='GLB';c.kind=w.league==='GLB'?'major':'standard';p.majorContract=w.league==='GLB';p.level=w.league==='GLB'&&(p.options===0||p.service>=5||c.rule5&&!c.rule5.complete)?'active':w.league==='GLB'?'AAA':'reserve';p.returnDate='';c.noWaiveUntil=addDays(g.day,w.league==='GLB'?2:60);if(w.league==='KDL'&&g.day.slice(5)>='08-01')c.postseasonBlockedYear=g.year;w.status='claimed';w.to=winner.id;w.result='계약·잔여 연봉 인수';contractNote(g,p,`웨이버 청구 승인 · ${winner.name}`);repairLineup(g,from.id);return;}
 w.status='cleared';c.status='normal';
 if(c.rule5&&!c.rule5.complete){const home=g.teams.find(t=>t.id===c.rule5!.from);if(home&&home.budget>=50000&&overall(p)>=45){home.budget-=50000;g.teams.find(t=>t.id===p.team)!.budget+=50000;recordCash(g,-50000,'playerPurchases',p.name,true,home.id);recordCash(g,50000,'playerSales',p.name,true,p.team);p.team=home.id;p.forty=false;p.level='AAA';c.rule5.complete=true;w.result='Rule 5 원소속 구단 반환 · $50,000';contractNote(g,p,w.result);return;}c.rule5.complete=true;}
 if(w.kind==='outright'&&w.league==='GLB'){
  const elect=(p.service>=3||c.outrights>0)&&overall(p)>=60,refuse=p.service>=5&&c.consentUntil<g.day;
  if(elect||refuse){w.result='선수의 아웃라이트 거부 · FA 선택';makeFreeAgent(g,p,p.service>=5);return;}
  c.outrights++;p.forty=false;p.level='AAA';c.kind='minor';c.optionStart='';p.returnDate='';w.result='아웃라이트 완료 · 계약 보유';contractNote(g,p,w.result);return;
 }
 if(['KDL','JDL'].includes(w.league))c.noSignUntil=`${g.year+1}-01-01`;
 w.result=c.noSignUntil>g.day?'미청구 · 다음 연도부터 계약 가능':'자유계약';makeFreeAgent(g,p);
}
export function processContractDay(g:Game){if(g.match)return g;const state=contractState(g);if(state.lastDay===g.day)return g;state.lastDay=g.day;
 for(const p of g.players){const c=contractOf(g,p);if(c.countYear!==g.year){c.countYear=g.year;c.minorDays=0;c.proDays=0;c.serviceDays=0;p.demotions=0;}if(c.lastDay!==g.day){c.lastDay=g.day;const season=g.day.slice(5)>='03-20'&&g.day.slice(5)<='10-01';if(season&&canParticipate(p)&&p.team!=='FA'){if(p.level!=='IL')c.proDays++;if(c.league==='GLB'&&p.forty&&['active','IL'].includes(p.level)&&c.serviceDays<172){p.service+=1/172;c.serviceDays++;}if(c.league==='GLB'&&p.forty&&p.level!=='active'&&p.level!=='IL'&&c.optionStart){c.minorDays++;if(c.minorDays>=20&&p.optionYear!==g.year){if(p.options<=0&&c.fullSeasons<5&&!c.extraOptionUsed){p.options=1;c.extraOptionUsed=true;}p.options=Math.max(0,p.options-1);p.optionYear=g.year;contractNote(g,p,'마이너 누적 20일 · 옵션 1년 사용');}}if(c.rule5&&!c.rule5.complete&&g.year>c.rule5.year&&p.level==='active')c.rule5.activeDays++;if(c.second&&!c.second.complete&&g.year>c.second.year){const key=String(g.year);if(p.level==='active'||p.level==='IL')c.second.days[key]=(c.second.days[key]||0)+1;if(p.level==='IL'||p.injuryUntil>g.day)c.second.injuryDays[key]=(c.second.injuryDays[key]||0)+1;const needed=c.second.round===1?50:c.second.round===2?30:0;if((c.second.days[key]||0)>=needed&&(c.second.injuryDays[key]||0)<30)c.second.complete=true;}}
  if(c.status==='restricted'&&c.second&&!c.second.complete)c.second.pausedDays++;
 }
 // The first Rule 5 season requires a full season on the roster. When injury
 // carries the restriction into another year, it ends at the cumulative 90th
 // active day; the second season does not need to be completed as well.
 if(c.rule5&&!c.rule5.complete&&g.year>c.rule5.year+1&&c.rule5.activeDays>=90)c.rule5.complete=true;
 if(c.rule5&&!c.rule5.complete&&g.year>c.rule5.year&&g.day.slice(5)>='03-20'&&g.day.slice(5)<='10-01'&&c.status==='normal'&&!['active','IL'].includes(p.level))placeWaivers(g,p.id,'outright',true);
 if(c.status==='restricted'&&c.league==='JDL'&&g.day>=addDays(c.restrictedUntil,365*3))makeFreeAgent(g,p,false);
 if(c.status==='dfa'&&g.day>=addDays(p.returnDate,-2))placeWaivers(g,p.id,'outright',true);
 if(g.day.slice(5)==='11-01'&&c.rule5&&g.year>c.rule5.year&&c.rule5.activeDays>=90)c.rule5.complete=true;
 if(p.team!=='FA'&&g.day.slice(5)==='11-30'&&c.league==='JDL'&&c.kind==='development'&&(g.year-c.developmentSince>=2||c.priorRegistered))makeFreeAgent(g,p);
 }
 // AI front offices make the same public waiver decisions when a full reserve
 // list blocks a clearly better player. Limit churn to genuine roster needs.
 if(g.day.slice(-2)==='08'&&g.day.slice(5)>='03-01'&&g.day.slice(5)<='09-30'){
  for(const t of g.teams.filter(t=>t.league==='GLB'&&t.id!==g.career.clubJob)){
   const own=g.players.filter(p=>p.team===t.id&&canParticipate(p)),replacement=own.filter(p=>!p.forty&&p.injuryUntil<=g.day).sort((a,b)=>overall(b)-overall(a))[0];
   const fringe=own.filter(p=>p.forty&&p.level!=='active'&&p.level!=='IL'&&(!p.contract?.rule5||p.contract.rule5.complete)).sort((a,b)=>overall(a)-overall(b))[0];
   if(replacement&&fringe&&registeredCount(g,t)>=40&&overall(replacement)>overall(fringe)+7)try{placeWaivers(g,fringe.id,'outright',true);}catch{}
  }
 }
 for(const w of state.waivers.filter(w=>w.status==='open'&&w.deadline<=g.day))resolveWaiver(g,w);
 state.waivers=state.waivers.filter(w=>w.status==='open'||w.deadline>=addDays(g.day,-365));state.debts=state.debts.filter(x=>x.through>=g.year-1);return g;
}
