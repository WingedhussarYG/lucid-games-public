import {setDelegation} from './delegation';
import {recordRaceSeat} from './player-event-facts';
import {clubPayout} from './club-payout';
import {periodShare} from './league-payouts';
import {selectionHealthy} from './injury-status';
import {healthDay} from './health-adapter';
import {applyMediaAction,type MediaAction} from './world-media';
import {syncMedia} from './media-adapter';
import {appointCaptain} from './manager-features';
import {checkMarket,recordMarket,checkWages} from './board-room';
import {coachProfile,coachFit} from './coaching-profiles';
import {officeEntry} from './club-office';
import {officePort,migratePeople,officeDay,officeAction,changeNumber} from './office-adapter';import type {OfficeAction} from './club-office';
import {ownerEffects,investmentLimits} from './owner-styles';
import {foundClub,redesignClub,releaseDriver} from './club-founding';
import {reviewDriverPool} from './retired-drivers';
export * from './types';
export * from './common';
export * from './race';
import type {Command,Component,CreateOptions,Facility,Game,Project,StaffRole,Tyre} from './types';
import {CAP,COMPONENTS,FACILITIES,OWNERSHIP,TRACKS,defaultStrategy,emptyStats,initialWorld,makeDriver} from './data';
import {gameId,addDays,assertDriver,assertOwner,clamp,driverControl,driverOf,driverRanking,idleOnly,money,news,ownerControl,random,staffSkill,teamOf,teamRanking,trackOf} from './common';
import {advanceRealtime,confirmRace,instantRace,practice,prepareWeekend,qualify,restartRace,startRace} from './race';
import {ageDrivers,currentAbility,ensurePopulation,generateDriver,replenishDrivers,DRIVER_SKILLS} from './driver-development';
import {partnerYouthIntake,agePartnerDrivers,assertBusinessOwner,businessEffects,changePartnership,ensureBusiness,settleBusiness,signPartnership} from './partnerships';
import type {PartnershipKind,PracticeProgram} from './types';
import {PRACTICE_PROGRAMS} from './race';
import {supportSeason,facilityFund,useFacilityFund,supportContext,EDITION as SUPPORT_EDITION,GAME_ID as SUPPORT_GAME} from './support-coupons';
import {seasonDividend} from './parent-dividend';
import {DEVELOPMENT_OPTIONS,optionEffects,type DevelopmentOption} from './development-options';
import {submitDriverOffer,reviseDriverOffer,withdrawDriverOffer,signDriverOffer,submitStaffOffer,marketDay,aiMarketWeek,closeSeasonOffers,signingBonus,fundsOf} from './driver-market';
import {ensureScouting,scoutDriver,setInfoMode,pruneReports} from './driver-scouting';
import {conditionDay,developmentWeek,setTrainingPlan,startProgramme,cancelProgramme,FOCUS_PLAN} from './driver-growth';
import {reviewPromises,renegotiatePromise} from './role-promises';
import {setLineupPlan,noteExceptions,restorePlan} from './lineup-plan';
import {emptyBook} from './offer-ledger';
import {ensureBoardTrust,boardDay,boardSeasonClose,boardSeasonOpen,setBoardTrustDifficulty,acceptJobOffer,jobSearch,financialCrisis} from './board-trust';
export {boardTrustView,boardTrustPreview} from './board-trust';
// Between jobs the old team runs under a caretaker: time may pass, club business is closed until an offer is accepted.
const JOB_SEARCH_COMMANDS=new Set(['nextWeekend','advanceDays','practice','qualify','start','speed','pause','sync','media','instant','restart','confirm','newSeason','jobAccept']);
/** A new job: the office, accounts, partnerships and affiliations belong to the club, not the person. */
function rebuildClub(g:Game){(g as {office?:Game['office']}).office=undefined;g.business=undefined as unknown as Game['business'];if(g.managerFeatures)g.managerFeatures.affiliations=[];migratePeople(g);ensureBusiness(g);ensureRosters(g);}
export function createGame(o:CreateOptions,seed=Date.now()>>>0):Game{const g=createGameBase(o,seed);ensureBoardTrust(g);g.offers=emptyBook();ensureScouting(g,'reports');return syncMedia(g);}
function createGameBase(o:CreateOptions,seed:number):Game{
 if(o.foundingCountry!==undefined&&(!o.founding||o.mode!=='owner'))throw Error('창단 팀 국적은 구단주 모드의 새 팀 창단에서 선택하세요.');
 if(!['manager','owner'].includes(o.mode))throw Error('커리어 모드를 선택하세요.');const world=initialWorld();if(!world.teams.some(t=>t.id===o.team))throw Error('팀을 선택하세요.');
 const g:Game={business:undefined as unknown as Game['business'],population:{nextId:1,retiredCount:0,lastIntakeYear:2026},schema:1,id:gameId(),title:'피트 매니저',manager:o.manager.trim().slice(0,30)||'팀 디렉터',year:2026,day:'2026-02-16',teamId:o.team,seed,round:0,...world,calendar:TRACKS.map((t,i)=>({id:`2026-${i+1}`,track:t.id,date:t.date,sprint:t.sprint,done:false,results:{}})),weekend:null,career:{mode:o.mode,sandbox:!!o.sandbox,wealth:clamp(Math.round(o.wealth??3),1,5),style:OWNERSHIP.includes(o.style??'')?o.style!:OWNERSHIP[0],principal:gPrincipal(world.staff,o.team),joined:'2026-02-16',invested:0,history:[]},news:[],training:{focus:'recovery',lastDay:''},ledger:[]};
 ensurePopulation(g);replenishDrivers(g);ensureBusiness(g);const t=teamOf(g);if(o.mode==='owner'){t.ownership=g.career.style;t.budget=[80,120,180,280,450][g.career.wealth-1]*1e6;}news(g,`${t.name} ${o.mode==='owner'?'소유주':'감독'} 커리어를 시작했습니다.`);migratePeople(g);if(o.founding)foundClub(g,o.founding,o.foundingCountry);return g;
}
function gPrincipal(staff:Game['staff'],team:string){return staff.find(s=>s.team===team&&s.role==='principal')?.id??'';}
export function spend(g:Game,t:Game['teams'][number],cost:number,label:string,cap=true,category='운영·영입 지출'){if(!Number.isFinite(cost)||cost<0)throw Error('올바르지 않은 비용입니다.');if(!g.career.sandbox||t.id!==g.teamId){if(t.budget<cost)throw Error('사용 가능한 예산이 부족합니다.');if(cap&&t.capSpent+cost>CAP)throw Error('시즌 비용 상한을 초과합니다. 투자금을 늘려도 비용 상한은 유지됩니다.');t.budget-=cost;}if(cap)t.capSpent+=cost;if(t.id===g.teamId){g.ledger.unshift({day:g.day,label,amount:-cost,cap});g.ledger=g.ledger.slice(0,80);if(g.office)officeEntry(g.office,officePort(g),-cost,category,label,false);}}
/** Money from the parent company (support coupons): owner's equity raises the capital basis like an owner investment, but does not use the season's investment limit. */
export function creditOwner(g:Game,amount:number,label:string,equity:boolean){if(!Number.isFinite(amount)||amount<=0)return;const t=teamOf(g);if(equity&&g.office)g.office.capitalBasis=(g.office.capitalBasis??t.budget)+amount;receive(g,t,amount,label);}
export function receive(g:Game,t:Game['teams'][number],value:number,label:string){t.budget+=value;if(t.id===g.teamId){g.ledger.unshift({day:g.day,label,amount:value,cap:false});g.ledger=g.ledger.slice(0,80);if(g.office){officeEntry(g.office,officePort(g),value,label==='시즌 성과 배당'?'central':'구단 수입',label,false);if(label.includes('드라이버 계약 해지'))recordMarket(g.office.board,0,value);}}}
export function developmentAllowance(g:Game,id:string){const rank=teamRanking(g).findIndex(t=>t.id===id)+1;return Math.min(115,65+rank*5);}
/** GP-05: quote with a development option (upgrade and research). The option scales gain, cost and days and may move other areas. */
export function projectQuote(g:Game,type:Project['type'],area:Component|Facility,variant:DevelopmentOption='standard'){const base=projectBaseQuote(g,type,area);if((type!=='upgrade'&&type!=='research')||variant==='standard'||!DEVELOPMENT_OPTIONS[variant])return {...base,variant:'standard' as DevelopmentOption,effects:undefined as Partial<Record<Component,number>>|undefined};const o=DEVELOPMENT_OPTIONS[variant],effects=optionEffects(variant,area as Component,base.gain);return {...base,cost:Math.round(base.cost*o.cost),days:Math.max(1,Math.ceil(base.days*o.days)),gain:effects[area as Component]??base.gain,name:`${base.name} · ${o.label}`,variant,effects};}
function projectBaseQuote(g:Game,type:Project['type'],area:Component|Facility){const t=teamOf(g),factory=t.facilities.factory,research=t.hiredResearch,owner=ownerEffects(g),partners=businessEffects(g);
 if(type==='facility'){if(!(area in FACILITIES))throw Error('시설을 선택하세요.');const lv=t.facilities[area as Facility],baseCost=(lv+1)*6e6,baseDays=35+lv*7;return {cost:Math.round(baseCost*(1-owner.facilityDiscount)),days:Math.max(1,Math.ceil(baseDays*(1-owner.facilityReduction))),baseCost,baseDays,gain:1,name:`${FACILITIES[area as Facility]} Lv.${lv+1}`,units:0};}
 if(!(area in COMPONENTS))throw Error('개발 부문을 선택하세요.');const tech=staffSkill(g,t,type==='research'?'aero':'technical'),factor=(1+(factory-1)*.08+(research-40)*.006),isResearch=type==='research';
 const baseCost=type==='car'?24e6:isResearch?6e6:8e6,baseDays=Math.ceil((type==='car'?65:isResearch?30:22)/factor);
 const cost=Math.round(baseCost*(1-owner.vehicleDiscount)*(1-partners.developmentDiscount));
 const days=Math.max(1,Math.ceil((type==='car'?65:isResearch?30:22)/factor/(1+partners.technical)*(isResearch?(1-owner.researchReduction)*(1-partners.researchReduction):1)));
 if(type==='car')return {cost,days,baseCost,baseDays,gain:3+tech*.015,name:`${t.short}-${String(g.year+1).slice(2)} 차세대 차량`,units:2};
 const atr=area==='aero'?developmentAllowance(g,t.id)/100:1;
 return {cost,days,baseCost,baseDays,gain:(isResearch?3.3:2.1)*(tech/80)*atr*(area==='aero'?1+(t.facilities.windTunnel-2)*.07:1)*(isResearch?(1+owner.researchGain)*(1+partners.researchGain):1),name:`${COMPONENTS[area as Component]} ${isResearch?'차기 시즌 연구':'업그레이드'}`,units:type==='upgrade'?2:0};
}
/** Vehicle work (upgrade, next-season research, next car) shares four slots. Facility expansion uses no slot: one step per facility at a time. */
export const RESEARCH_SLOTS=4;
export function occupiedSlots(projects:Project[],type:Project['type']){
 const facility=type==='facility';
 return projects.filter(project=>(project.type==='facility')===facility).length;
}
export function startProject(g:Game,type:Project['type'],area:Component|Facility,variant:DevelopmentOption='standard'){assertOwner(g);idleOnly(g);const t=teamOf(g);if(type!=='facility'&&occupiedSlots(t.projects,type)>=RESEARCH_SLOTS)throw Error('연구·개발 슬롯 네 개를 모두 사용 중입니다.');if(t.projects.some(p=>p.type===type&&p.area===area))throw Error('같은 개발이 진행 중입니다.');if(type==='facility'&&t.facilities[area as Facility]>=5)throw Error('최대 시설 등급입니다.');if(type==='car'&&t.projects.some(p=>p.type==='car'))throw Error('차세대 차량을 이미 제작 중입니다.');if((type==='car'||type==='facility')&&financialCrisis(g)&&!g.career.sandbox)throw Error('재정 위기 단계에서는 시설 확충과 차세대 차량 제작이 동결됩니다. 이사회 신뢰를 회복하세요.');const {variant:option,effects,...q}=projectQuote(g,type,area,variant);const fund0=type==='facility'?Math.min(facilityFund(g,area as Facility),q.cost):0;assertFunds(g,q.cost-fund0);const fund=type==='facility'?Math.min(facilityFund(g,area as Facility),q.cost):0;spend(g,t,q.cost-fund,q.name,type!=='facility',type==='facility'?'facilities':type==='car'?'manufacturing':'research');if(fund>0){useFacilityFund(g,area as Facility,fund);news(g,`모기업 시설 지원금 ${money(fund)} 사용`);}t.projects.push({id:gameId(),type,area,...q,remaining:q.days,...(effects?{variant:option,effects}:{})});news(g,`${q.name} 착수 · ${q.days}일`);}
function projectsDay(g:Game,t:Game['teams'][number]){
 // The summer shutdown pauses vehicle development but not building construction.
 const shutdown=g.day.slice(5)>='08-03'&&g.day.slice(5)<='08-16';
 for(const p of t.projects){if(shutdown&&p.type!=='facility')continue;p.remaining--;if(p.remaining>0)continue;if(p.type==='facility'){const f=p.area as Facility;if(t.facilities[f]>=5){receive(g,t,p.cost,'시설 확충 환급 · 최대 단계');continue;}t.facilities[f]=Math.min(5,t.facilities[f]+1);}else if(p.type==='research'){const area=p.area as Component;if(p.effects)for(const [k,v] of Object.entries(p.effects))t.research[k as Component]+=v??0;else t.research[area]+=p.gain;}else if(p.type==='car'){for(const area of Object.keys(COMPONENTS) as Component[])t.research[area]+=p.gain;t.car.spares+=2;}else{const area=p.area as Component;if(p.effects)for(const [k,v] of Object.entries(p.effects))t.car[k as Component]=clamp(t.car[k as Component]+(v??0),20,99);else t.car[area]=clamp(t.car[area]+p.gain,20,99);t.car.level++;t.car.spares+=2;}if(t.id===g.teamId)news(g,`${p.name} 완료${p.type==='research'||p.type==='car'?' · 다음 시즌 차량에 적용됩니다.':''}`);}
 t.projects=t.projects.filter(p=>p.remaining>0);
}
export function advanceDays(g:Game,days:number,calendarOnly=false){if(!calendarOnly)idleOnly(g);const target=addDays(g.day,clamp(Math.round(days),1,90));const weekendDate=g.round<g.calendar.length?addDays(g.calendar[g.round].date,-2):`${g.year}-12-31`;const end=calendarOnly?target:target<weekendDate?target:weekendDate;if(end<=g.day)return;
 while(g.day<end){g.day=addDays(g.day,1);for(const t of g.teams){projectsDay(g,t);for(const id of g.drivers.filter(d=>d.team===t.id&&!d.retiredYear).map(d=>d.id)){const d=driverOf(g,id);conditionDay(g,t,d);if(t.id===g.teamId&&d.age<28&&currentAbility(d)<d.potential){const boost=(businessEffects(g).academy+ownerEffects(g).academy)*.004;for(const skill of DRIVER_SKILLS)d[skill]=clamp(d[skill]+boost);}}
   if(new Date(g.day+'T12:00:00Z').getUTCDay()===1){const drivers=g.drivers.filter(d=>d.team===t.id).reduce((n,d)=>n+d.salary,0)/52,staff=g.staff.filter(s=>s.team===t.id&&t.id!==g.teamId).reduce((n,s)=>n+s.salary,0)/52;const operations=(t.hiredResearch*135000+12e6)/52;if(t.id!==g.teamId)receive(g,t,(100+t.reputation)*1e6/52,'주간 스폰서·운영 수익');const pay=Math.min(t.budget,drivers+staff),driverPay=Math.min(pay,drivers);spend(g,t,driverPay,'드라이버 주간 급여',false,'players');spend(g,t,pay-driverPay,'책임자 주간 급여',false,'staff');const op=Math.min(t.budget,operations,Math.max(0,CAP-t.capSpent));const researchers=Math.min(op,t.hiredResearch*135000/52);spend(g,t,researchers,'연구진 급여',true,'research');spend(g,t,op-researchers,'공장 운영비',true,'maintenance');}
   if(g.day.endsWith('-01')&&t.id!==g.teamId)receive(g,t,periodShare(clubPayout(g,undefined,t.id).annualMedia,Number(g.day.slice(5,7))-1,12),'리그 중앙 배분금');
   if(g.day.endsWith('-01')&&(t.id!==g.teamId||g.career.mode==='manager')&&occupiedSlots(t.projects,'upgrade')<RESEARCH_SLOTS&&t.capSpent+8e6<CAP&&t.budget>15e6){const area=t.id===g.teamId?t.development:(['aero','chassis','power','reliability'] as Component[])[Math.floor(random(g)*4)];if(t.projects.some(p=>p.type==='upgrade'&&p.area===area))continue;spend(g,t,7e6,`이사회 승인 ${COMPONENTS[area]} 개발`);t.projects.push({id:`ai-${g.day}-${t.id}`,type:'upgrade',area,name:`${COMPONENTS[area]} 개발`,cost:7e6,days:25,remaining:25,gain:2.4,units:2});if(t.id===g.teamId)news(g,`이사회가 ${COMPONENTS[area]} 개발 요청을 승인했습니다.`);}
  }healthDay(g);settleBusiness(g);officeDay(g);reviewDriverPool(g);boardDay(g);marketDay(g);if(new Date(g.day+'T12:00:00Z').getUTCDay()===1){developmentWeek(g);aiMarketWeek(g);}reviewPromises(g);}g.training.lastDay=g.day;
}
export function nextWeekend(g:Game){idleOnly(g);if(g.round>=g.calendar.length)throw Error('다음 시즌을 준비하세요.');const start=addDays(g.calendar[g.round].date,-2);const days=Math.ceil((Date.parse(start)-Date.parse(g.day))/86400000);if(days>0)advanceDays(g,days);automatedTeamOperations(g);prepareWeekend(g);}
export function maintenanceRate(g:Game){return 1-businessEffects(g).maintenanceDiscount;}
/** Only repair between weekends; reuse the same costs, parts and cap as manual maintenance. */
export function autoMaintainCars(g:Game){
 if(g.weekend&&g.weekend.stage!=='complete')return;
 const t=teamOf(g);if(!t.car.condition.some(condition=>condition<70))return;
 const cost=repairCost(g),blocked=!g.career.sandbox&&(t.budget<cost||t.capSpent+cost>CAP);
 if(blocked){const warning='자동 정비 보류 · 예산과 시즌 비용 상한을 확인하세요.';if(g.news.find(n=>n.text===warning||n.text==='차량 상태 70% 미만 · 두 차량을 자동 정비했습니다.')?.text!==warning)news(g,warning);return;}
 repairCars(g,true);
}
export function repairCost(g:Game){const t=teamOf(g),missing=200-t.car.condition.reduce((a,b)=>a+b,0);return Math.round(Math.max(0,missing*20000-Math.min(t.car.spares,Math.ceil(missing/20))*150000)*maintenanceRate(g));}
export function repairCars(g:Game,automatic=false){idleOnly(g);const t=teamOf(g),missing=200-t.car.condition.reduce((a,b)=>a+b,0);if(missing<1)throw Error('두 차량 모두 정비가 완료돼 있습니다.');const parts=Math.min(t.car.spares,Math.ceil(missing/20));spend(g,t,repairCost(g),automatic?'자동 차량 정비':'차량 정비');t.car.spares-=parts;t.car.condition=[100,100];news(g,automatic?'차량 상태 70% 미만 · 두 차량을 자동 정비했습니다.':'두 차량의 손상 부품을 정비했습니다.');}
export function replaceEngine(g:Game,seat:number){idleOnly(g);if(seat!==0&&seat!==1)throw Error('차량을 선택하세요.');const t=teamOf(g);spend(g,t,Math.round(2e6*maintenanceRate(g)),`${seat+1}호차 엔진 교체`);t.car.engines[seat]++;t.car.engineUses[seat]=0;t.car.condition[seat]=100;if(t.car.engines[seat]>4)t.car.gridPenalty[seat]+=t.car.engines[seat]===5?10:5;news(g,`${seat+1}호차 ${t.car.engines[seat]}번째 엔진 장착${t.car.gridPenalty[seat]?` · 다음 그랑프리 그리드 ${t.car.gridPenalty[seat]}칸 페널티`:''}`);}
export function contractQuote(g:Game,driver:string,salary:number,years:number,start:'now'|'next',role:'race'|'reserve'){
 const d=driverOf(g,driver),t=teamOf(g);const annual=Math.max(d.salary*.9,(d.pace-55)*150000)*(d.team&&d.team!==t.id?1.12:1)*(role==='reserve'&&d.role==='race'?1.35:1);const overlap=d.contractEnd-g.year+(start==='now'?1:0);const buyout=d.team&&d.team!==t.id&&overlap>0?d.salary*overlap*.75:0;const bonus=Math.max(200000,salary*.1);const fee=salary*.05;const chance=clamp(45+(salary/annual-1)*65+(t.reputation-d.pace)*1.3+(start==='next'?8:0),5,98);return {annual,buyout,bonus,fee,total:buyout+bonus+fee,chance};
}
/** MK-01/02: a contract request is an offer in the ledger (answered on a later day); see driver-market.ts. */
export function offerContract(g:Game,id:string,salary:number,years:number,start:'now'|'next',role:'race'|'reserve',fee=0,promise=0){
 assertDriver(g);idleOnly(g);if(!Number.isFinite(fee)||fee<0)throw Error('계약 해지 합의금 제안을 확인하세요.');return submitDriverOffer(g,g.teamId,id,{salary,years,start,role,fee,bonus:signingBonus(salary),promise});
}
/** Money a new order may use: the budget minus open offer reservations (sandbox: unlimited). */
function assertFunds(g:Game,cost:number){if(g.career.sandbox)return;if(fundsOf(g).available<cost)throw Error('진행 중인 계약 제안의 예약액을 빼면 예산이 부족합니다.');}
export function ensureRosters(g:Game){
 for(const t of g.teams){
  t.facilities.medical??=1;const prior=[...t.drivers],replaced=new Set<string>();for(const d of g.drivers.filter(d=>d.team===t.id&&!selectionHealthy(g,d)))d.role='reserve';
  t.drivers=t.drivers.filter(id=>g.drivers.some(d=>d.id===id&&d.team===t.id&&d.role==='race'&&!d.retiredYear&&selectionHealthy(g,d)&&d.superLicence&&d.age>=18)) as [string,string];
  const hire=(role:'race'|'reserve')=>{
   const used=g.drivers.filter(d=>d.team===t.id).reduce((n,d)=>n+d.salary,0);
   const available=Math.max(300000,t.managementBudget-used);
   const skill=staffSkill(g,t,'principal');
   const candidates=g.drivers.filter(d=>!d.team&&!d.nextContract&&!d.retiredYear&&selectionHealthy(g,d)&&d.superLicence&&d.salary<=available).map(d=>({d,score:d.pace*.65+d.potential*.15+d.consistency*.2+random(g)*(100-skill)*.15}));
   candidates.sort((a,b)=>role==='race'?b.score-a.score:a.d.salary-b.d.salary);
   let d=candidates[0]?.d;
   if(!d){d=generateDriver(g);d.salary=Math.min(d.salary,available);g.drivers.push(d);}
   spend(g,t,Math.min(t.budget,d.salary*.15),`${d.name} 감독 추천 계약금`,false);
   d.team=t.id;d.role=role;d.contractEnd=g.year+1;
   if(t.id===g.teamId)news(g,`${g.career.mode==='owner'?'고용한 감독':'이사회'}이 ${d.name}과 ${role==='race'?'정규':'리저브'} 계약을 체결했습니다. 연봉 ${money(d.salary)}`);
   return d.id;
  };
  while(t.drivers.length<2){const reserve=g.drivers.filter(d=>d.team===t.id&&!t.drivers.includes(d.id)&&!d.retiredYear&&d.superLicence&&selectionHealthy(g,d)).sort((a,b)=>b.pace-a.pace)[0];const id=reserve?.id||hire('race');if(reserve){recordRaceSeat(g,t,reserve);reserve.role='race';}t.drivers.push(id);const old=prior.find(x=>!t.drivers.includes(x)&&!replaced.has(x));if(old)replaced.add(old);if(g.weekend&&old){g.weekend.tyres[id]=structuredClone(g.weekend.tyres[old]||{S:6,M:3,H:2,I:4,W:2});g.weekend.strategies[id]=structuredClone(g.weekend.strategies[old]||defaultStrategy(55,false,false));for(const row of [...g.weekend.grid,...g.weekend.sprintGrid])if(row.driver===old)row.driver=id;}}
  if(!t.reserve||!g.drivers.some(d=>d.id===t.reserve&&d.team===t.id&&d.role==='reserve'&&!d.retiredYear))t.reserve=g.drivers.find(d=>d.team===t.id&&d.role==='reserve'&&!d.retiredYear)?.id??'';
 }
 noteExceptions(g);
}
function automatedTeamOperations(g:Game){
 restorePlan(g);ensureRosters(g);
 for(const t of g.teams){
  const directed=t.id!==g.teamId||g.career.mode==='owner'||!!jobSearch(g);
  if(directed){
   const skill=staffSkill(g,t,'principal'),head=t.id===g.teamId?g.office?.staff.find(p=>p.role==='manager'):undefined,profile=coachProfile(head?.name||g.staff.find(s=>s.team===t.id&&s.role==='principal')?.name,head?.style);
   const current=g.drivers.filter(d=>d.team===t.id&&!d.retiredYear&&d.superLicence&&d.age>=18&&selectionHealthy(g,d)).map(d=>({d,score:d.pace*.55+d.fitness*.3+d.sharpness*.15+coachFit(profile,d)+random(g)*(100-skill)*.06})).sort((a,b)=>b.score-a.score);
   const before=t.drivers.join(',');t.drivers=current.slice(0,2).map(x=>x.d.id) as [string,string];t.reserve=current[2]?.d.id??'';
   for(const {d} of current){if(t.drivers.includes(d.id))recordRaceSeat(g,t,d);d.role=t.drivers.includes(d.id)?'race':'reserve';}
   if(t.id===g.teamId&&before!==t.drivers.join(','))news(g,'고용한 감독이 컨디션을 고려해 이번 주말 드라이버를 재배치했습니다.');
  }
  // Car preparation belongs to the owner's organization. Opponents and the manager's board maintain their cars.
  if(t.id!==g.teamId||g.career.mode==='manager'){
   const cost=(200-t.car.condition[0]-t.car.condition[1])*20000;
   if(cost>0&&t.budget>=cost&&t.capSpent+cost<=CAP){spend(g,t,cost,'주말 전 차량 정비');t.car.condition=[100,100];}
   for(const seat of [0,1] as const)if(t.car.engineUses[seat]>=6&&t.budget>=2e6&&t.capSpent+2e6<=CAP){spend(g,t,2e6,'엔진 순환 교체');t.car.engines[seat]++;t.car.engineUses[seat]=0;if(t.car.engines[seat]>4)t.car.gridPenalty[seat]+=t.car.engines[seat]===5?10:5;}
  }
 }
}
// Team operating reserves are settled locally after the existing parent ledger closes.
export function settleAiReserve(team:Game['teams'][number],rank:number,field:number,ai=false){
 const reserve=(160+(ai?72*Math.max(0,field-rank)/Math.max(1,field-1):Math.max(0,field-rank)*8))*1e6;
 const surplus=Math.max(0,team.budget-reserve);
 const distribution=Math.round(surplus*.97);
 team.budget-=distribution;
 return distribution;
}
export function newSeason(g:Game){if(g.round<g.calendar.length||g.weekend?.stage!=='complete')throw Error('시즌의 모든 그랑프리를 마치세요.');const tr=teamRanking(g),dr=driverRanking(g),mine=teamOf(g);tr[0].titles++;dr[0].titles++;teamOf(g,dr[0].team??tr[0].id).driverTitles++;
 g.career.history.unshift({year:g.year,team:g.teamId,driverChampion:dr[0].name,constructorChampion:tr[0].name,position:tr.findIndex(t=>t.id===g.teamId)+1,points:mine.stats.points});g.career.history=g.career.history.slice(0,500);boardSeasonClose(g,g.career.history[0].position);
 for(let i=0;i<tr.length;i++){
  const team=tr[i],key=[g.year,'constructors','clinch',team.id].join(':');
  if(team.id===g.teamId&&g.managerFeatures?.paidAwards?.[key]!==undefined)continue;
  receive(g,team,clubPayout(g,i+1,team.id).regularAward,'시즌 성과 배당');
 }
 g.day=g.day>`${g.year}-12-31`?g.day:`${g.year}-12-31`;closeSeasonOffers(g);settleBusiness(g);payParentDividend(g);tr.forEach((team,i)=>{const amount=settleAiReserve(team,i+1,tr.length,team.id!==g.teamId);
 const rec=drill(team);rec.reserve=amount;rec.count=rec.slow=rec.sum=0;
 if(team.id===g.teamId&&amount)news(g,'시즌 이월 한도 초과분 · 팀 시설 및 장기 운영 적립 '+amount.toLocaleString());});const promised=new Set(g.drivers.filter(d=>d.nextContract).map(d=>d.id));g.career.invested=0;g.year++;g.day=`${g.year}-02-16`;g.round=0;g.weekend=null;g.calendar=TRACKS.map((t,i)=>({id:`${g.year}-${i+1}`,track:t.id,date:`${g.year}${t.date.slice(4)}`,sprint:t.sprint,done:false,results:{}}));
 healthDay(g);ageDrivers(g);g.business.seasonIncome=0;g.business.seasonCosts=0;g.business.commercialIncome=0;g.business.commercialSpent=0;agePartnerDrivers(g);partnerYouthIntake(g);
 for(const t of g.teams){const contracted=g.drivers.filter(d=>d.team===t.id&&d.role==='race');if(contracted.length>2){const keep=contracted.sort((a,b)=>Number(promised.has(b.id))-Number(promised.has(a.id))||b.contractEnd-a.contractEnd||b.salary-a.salary).slice(0,2);for(const d of contracted)if(!keep.includes(d)){d.team=null;d.role='free';}}const reserves=g.drivers.filter(d=>d.team===t.id&&d.role==='reserve').sort((a,b)=>Number(promised.has(b.id))-Number(promised.has(a.id))||b.contractEnd-a.contractEnd);for(const d of reserves.slice(t.foundation?2:1)){d.team=null;d.role='free';}t.reserve=reserves[0]?.id??'';t.drivers=g.drivers.filter(d=>d.team===t.id&&d.role==='race').map(d=>d.id) as [string,string];t.stats=emptyStats();t.capSpent=60e6;t.projects=t.projects.filter(p=>p.type==='facility');for(const area of Object.keys(COMPONENTS) as Component[]){t.car[area]=clamp(t.car[area]*.96+t.research[area],40,99);t.research[area]=0;}t.car.name=`${t.short}-${String(g.year).slice(2)}`;t.car.condition=[100,100];t.car.engines=[1,1];t.car.engineUses=[0,0];t.car.gridPenalty=[0,0];t.car.spares=4;}
 reviewDriverPool(g);replenishDrivers(g,true);ensureRosters(g);pruneReports(g);settleBusiness(g);officeDay(g);boardSeasonOpen(g);supportSeason(g,(amount,label,equity)=>creditOwner(g,amount,label,equity));news(g,`${g.year} 시즌 개막 준비. 이후 시즌은 2026 개최지를 유지한 커리어용 달력을 사용합니다.`);
}
/** Season settlement: the parent dividend to the group that supports this owner career (parent-dividend.ts). */
function payParentDividend(g:Game){const t=teamOf(g),y=g.year;
 const r=seasonDividend(g,{edition:SUPPORT_EDITION,game:SUPPORT_GAME,mode:g.career.sandbox?'sandbox':'player',clubId:g.teamId,owned:supportContext(g,0).owned,career:g.id},{season:y,from:`${y}-01-01`,to:`${y}-12-31`,cash:t.budget,currency:'USD',day:g.day,blocked:financialCrisis(g)},(amount,label)=>spend(g,t,amount,label,false,'모기업 배당'));
 if(r)news(g,`모기업 배당 지급 · ${y} 시즌 · ${r.amount.toLocaleString('en-US')} ${r.currency}`);}
function text(v:unknown){if(typeof v!=='string'||v.length>100)throw Error('입력값을 확인하세요.');return v;}
function number(v:unknown){if(typeof v!=='number'||!Number.isFinite(v))throw Error('숫자를 입력하세요.');return v;}
import {drill} from './crew';
// A session may advance the display date. Settle every crossed day exactly once.
// Scheduled simulation already settles these days before invoking a command.
function session(g:Game,scheduled:boolean,fn:()=>void){
 const from=g.day;fn();
 const days=Math.round((Date.parse(g.day)-Date.parse(from))/86400000);
 if(!scheduled&&days>0){g.day=from;advanceDays(g,days,true);}
}
export function applyCommand(g:Game,c:Command,isDeveloper=false,now=Date.now(),scheduled=false){migratePeople(g);ensurePopulation(g);ensureBusiness(g);ensureBoardTrust(g);advanceRealtime(g,now);const t=teamOf(g),w=g.weekend;
 if(jobSearch(g)&&!JOB_SEARCH_COMMANDS.has(c.type))throw Error('새 팀에 부임하기 전에는 구단 업무를 볼 수 없습니다. 인사·사업실에서 감독 제안을 확인하세요.');
 switch(c.type){
 case 'boardDifficulty':setBoardTrustDifficulty(g,text(c.value));break;
 case 'jobAccept':acceptJobOffer(g,text(c.team),rebuildClub);break;
 case 'release':releaseDriver(g,text(c.driver));break;
 case 'redesign':redesignClub(g,c.design as import('./team-design').TeamDesign);break;
 case 'nextWeekend':nextWeekend(g);break;
 case 'advanceDays':advanceDays(g,number(c.days));break;
 case 'crewDrill':{
  if(w?.stage!=='practice'||w.practiceDone||!['speed','precision','rest'].includes(String(c.mode)))throw Error('연습 전에 크루 일정을 선택하세요.');
  drill(t).mode=c.mode as 'speed'|'precision'|'rest';break;
 }
 case 'practiceProgram':{if(!w||w.stage!=='practice')throw Error('연습 주행 전에 프로그램을 고르세요.');const program=text(c.program) as PracticeProgram;if(!PRACTICE_PROGRAMS.includes(program))throw Error('연습 프로그램을 확인하세요.');w.practicePlan=program;break;}
 case 'practice':session(g,scheduled,()=>practice(g));break;
 case 'qualify':session(g,scheduled,()=>qualify(g));break;
 case 'start':session(g,scheduled,()=>startRace(g,now));break;
 case 'speed':{const r=w?.race;if(!r)throw Error('레이스를 먼저 시작하세요.');const speed=number(c.speed);if(![1,2,4,8,16,32,64].includes(speed))throw Error('지원하지 않는 배속입니다.');r.speed=speed;r.wallTime=now;break;}
 case 'pause':if(!w?.race||w.race.finished)throw Error('진행 중인 레이스가 없습니다.');w.race.paused=!w.race.paused;break;
 case 'sync':break;
 case 'delegation':setDelegation(g,(c.value&&typeof c.value==='object'?c.value:{}) as Record<string,unknown>);break;
 case 'media':syncMedia(g);applyMediaAction(g,c.action as MediaAction);break;
 case 'instant':{if(!w)nextWeekend(g);let guard=0;while(g.weekend&&guard++<8){const stage=g.weekend.stage;if(stage==='practice')session(g,scheduled,()=>practice(g));else if(stage==='qualifying'||stage==='sprintQualifying')session(g,scheduled,()=>qualify(g));else if(stage==='race'||stage==='sprint'){if(!g.weekend.race)session(g,scheduled,()=>startRace(g,now));instantRace(g);break;}else break;}break;}
 case 'restart':restartRace(g,now);break;
 case 'confirm':confirmRace(g);break;
 case 'captain':{appointCaptain(g,g.teamId,text(c.driver),g.drivers.filter(d=>d.team===g.teamId),!!w?.race&&!w.race.finished);break;}
 case 'strategy':{assertDriver(g);if(!w)throw Error('레이스 주말에 설정하세요.');const id=text(c.driver);if(!t.drivers.includes(id))throw Error('내 팀 드라이버만 지휘할 수 있습니다.');const car=w.race?.cars.find(x=>x.driver===id),s=car?.strategy??w.strategies[id];if(w.race?.finished)throw Error('이미 종료된 레이스입니다.');const field=text(c.field),v=c.value;
  if(field==='startTyre'&&!car&&['S','M','H','I','W'].includes(String(v))){if(w.tyres[id][v as Tyre]<=0)throw Error('해당 타이어가 없습니다.');s.startTyre=v as Tyre;}else if(field==='pace'&&['save','balanced','push'].includes(String(v)))s.pace=v as typeof s.pace;else if(field==='energy'&&['harvest','balanced','deploy'].includes(String(v)))s.energy=v as typeof s.energy;else if(field==='teamOrder'&&['race','hold','swap'].includes(String(v)))s.teamOrder=v as typeof s.teamOrder;else if(field==='autoPit'&&typeof v==='boolean')s.autoPit=v;else if(field==='pitNext'&&['S','M','H','I','W'].includes(String(v))){if(!car)throw Error('레이스 시작 후 피트를 지시하세요.');if(car.stock[v as Tyre]<=0)throw Error('해당 타이어가 남아 있지 않습니다.');s.pitNext=v as Tyre;}else if(field==='cancelPit')s.pitNext=null;else if(field==='startPlan'){if(car)throw Error('레이스 시작 전에만 전략 전망을 적용할 수 있습니다.');const o=v as {start?:unknown;plan?:unknown};const start=text(o?.start) as Tyre;if(!['S','M','H','I','W'].includes(start)||w.tyres[id][start]<=0)throw Error('해당 타이어가 없습니다.');if(!Array.isArray(o.plan)||o.plan.length>3)throw Error('최대 3회 피트 계획을 입력하세요.');const plan=o.plan.map(p=>{const lap=number(p?.lap),tyre=text(p?.tyre) as Tyre;if(!['S','M','H','I','W'].includes(tyre)||lap<2||lap>=trackOf(g).laps)throw Error('피트 랩과 타이어를 확인하세요.');return {lap:Math.round(lap),tyre};}).sort((a,b)=>a.lap-b.lap);s.startTyre=start;s.plan=plan;}else if(field==='plan'){if(!Array.isArray(v)||v.length>3)throw Error('최대 3회 피트 계획을 입력하세요.');s.plan=v.map(p=>{const lap=number(p.lap),tyre=text(p.tyre) as Tyre;if(!['S','M','H','I','W'].includes(tyre)||lap<2||lap>=trackOf(g).laps)throw Error('피트 랩과 타이어를 확인하세요.');return {lap:Math.round(lap),tyre};}).sort((a,b)=>a.lap-b.lap);}else throw Error('전략 입력을 확인하세요.');break;}
 case 'training':idleOnly(g);if(!['recovery','simulator','racecraft'].includes(String(c.focus)))throw Error('훈련을 선택하세요.');g.training.focus=c.focus as Game['training']['focus'];g.training.plan=structuredClone(FOCUS_PLAN[g.training.focus]);break;
 case 'trainingPlan':idleOnly(g);setTrainingPlan(g,c.plan);break;
 case 'programme':assertDriver(g);idleOnly(g);startProgramme(g,text(c.driver),text(c.kind));break;
 case 'programmeCancel':cancelProgramme(g,text(c.id));break;
 case 'promiseRenegotiate':assertDriver(g);idleOnly(g);renegotiatePromise(g,text(c.id),number(c.target));break;
 case 'scout':assertDriver(g);scoutDriver(g,text(c.driver),text(c.scope) as 'video'|'live'|'full');break;
 case 'infoMode':setInfoMode(g,text(c.value));break;
 case 'offerRevise':{assertDriver(g);const o=g.offers?.offers.find(x=>x.id===text(c.id));if(!o||o.club!==g.teamId)throw Error('제안을 찾을 수 없습니다.');const base=o.counter||o.terms;reviseDriverOffer(g,o.id,c.salary===undefined&&c.fee===undefined?undefined:{salary:c.salary===undefined?base.wage:number(c.salary),fee:c.fee===undefined?base.fee:number(c.fee),years:base.years,bonus:signingBonus(c.salary===undefined?base.wage:number(c.salary)),start:base.extra?.next?'next':'now',role:base.extra?.reserve?'reserve':'race',promise:base.extra?.promise||0});break;}
 case 'offerWithdraw':withdrawDriverOffer(g,text(c.id));break;
 case 'offerSign':{assertDriver(g);const o=g.offers?.offers.find(x=>x.id===text(c.id));if(!o||o.club!==g.teamId)throw Error('제안을 찾을 수 없습니다.');signDriverOffer(g,o.id);break;}
 case 'office':{const a=c.action as OfficeAction;if(a?.type==='hire'&&g.career.mode==='owner'&&typeof a.id==='string'){idleOnly(g);submitStaffOffer(g,a.id);}else officeAction(g,a);break;}
 case 'number':changeNumber(g,text(c.driver),number(c.number));break;
 case 'lineup':{assertDriver(g);idleOnly(g);const id=text(c.driver),seat=number(c.seat);if(seat!==0&&seat!==1)throw Error('차량을 선택하세요.');const d=driverOf(g,id);if(d.team!==t.id)throw Error('계약된 드라이버만 배치할 수 있습니다.');if(!selectionHealthy(g,d))throw Error('의료진의 복귀 승인을 기다리세요.');const old=t.drivers[seat],other=t.drivers.indexOf(id);t.drivers[seat]=id;recordRaceSeat(g,t,d);d.role='race';if(other>=0)t.drivers[other]=old;else{t.reserve=old;driverOf(g,old).role='reserve';}setLineupPlan(g);news(g,`${seat+1}호차 드라이버: ${d.name}`);break;}
 case 'autoLineup':{assertDriver(g);idleOnly(g);ensureRosters(g);const chosen=g.drivers.filter(d=>d.team===t.id&&!d.retiredYear&&d.superLicence&&d.age>=18&&selectionHealthy(g,d)).sort((a,b)=>(b.fitness*.55+b.sharpness*.2+b.pace*.25)-(a.fitness*.55+a.sharpness*.2+a.pace*.25));t.drivers=chosen.slice(0,2).map(d=>d.id) as [string,string];t.reserve=chosen[2]?.id??t.reserve;for(const d of chosen){if(t.drivers.includes(d.id))recordRaceSeat(g,t,d);d.role=t.drivers.includes(d.id)?'race':'reserve';}setLineupPlan(g);break;}
 case 'contract':offerContract(g,text(c.driver),number(c.salary),number(c.years),c.start==='next'?'next':'now',c.role==='reserve'?'reserve':'race',c.fee===undefined?0:number(c.fee),c.promise===undefined?0:number(c.promise));break;
 case 'project':{const type=text(c.projectType);if(!['upgrade','research','car','facility'].includes(type))throw Error('개발 종류를 확인하세요.');const variant=c.variant===undefined?'standard':text(c.variant);if(!(variant in DEVELOPMENT_OPTIONS))throw Error('개발안을 확인하세요.');startProject(g,type as Project['type'],text(c.area) as Component|Facility,variant as DevelopmentOption);break;}
 case 'development':{idleOnly(g);const area=text(c.area) as Component;if(!(area in COMPONENTS))throw Error('개발 방향을 선택하세요.');t.development=area;news(g,`개발 우선순위: ${COMPONENTS[area]}`);break;}
 case 'repair':repairCars(g);break;
 case 'engine':replaceEngine(g,number(c.seat));break;
 case 'hire':{officeAction(g,{type:'hire',id:text(c.staff)});break;}
 case 'researchers':{assertOwner(g);idleOnly(g);const count=number(c.count);if(!Number.isInteger(count)||count<10||count>t.facilities.factory*30)throw Error('연구진은 최소 10명이며 공장 등급당 30명까지 고용할 수 있습니다.');if(count>t.hiredResearch){assertFunds(g,(count-t.hiredResearch)*50000);spend(g,t,(count-t.hiredResearch)*50000,'연구진 채용');}t.hiredResearch=count;break;}
 case 'invest':{assertOwner(g);idleOnly(g);const amount=number(c.amount);if(amount<=0||amount>investmentLimits(g).perAction)throw Error('재산 등급에 따른 투자 한도를 확인하세요.');const label=`${g.year} 소유주 자본 투입`;const invested=g.career.invested;if(!g.career.sandbox&&invested+amount>investmentLimits(g).perSeason)throw Error('이번 시즌 추가 투자 한도에 도달했습니다.');if(g.office)g.office.capitalBasis=(g.office.capitalBasis??t.budget)+amount;receive(g,t,amount,label);g.career.invested+=amount;break;}
 case 'managementBudget':assertOwner(g);idleOnly(g);t.managementBudget=clamp(number(c.amount),5e6,150e6);news(g,`감독에게 드라이버 운영 예산 ${money(t.managementBudget)} 배정`);break;
 case 'partnershipSign':signPartnership(g,text(c.partner),text(c.kind) as PartnershipKind,number(c.tier),text(c.direction) as 'provide'|'receive',number(c.years));break;
 case 'partnershipRenew':changePartnership(g,text(c.id),'renew',number(c.years));break;
 case 'partnershipCancel':changePartnership(g,text(c.id),'cancel');break;
 case 'businessPolicy':{assertBusinessOwner(g);idleOnly(g);const amount=number(c.budget);if(!Number.isInteger(amount)||amount<0||amount>2e6||!['balanced','growth','profit'].includes(String(c.objective)))throw Error('사업 예산과 경영 목표를 확인하세요.');g.business.commercialBudget=amount;g.business.objective=c.objective as Game['business']['objective'];news(g,`월간 사업 예산 ${money(amount)} · 경영 방침 변경`);break;}
 case 'newSeason':newSeason(g);break;
 default:throw Error('알 수 없는 요청입니다.');
 }reviewPromises(g);boardDay(g);settleBusiness(g);return syncMedia(g);
}
