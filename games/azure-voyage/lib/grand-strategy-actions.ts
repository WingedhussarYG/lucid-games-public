import {z} from 'zod';
import type {Game} from './game.ts';
import {ports,isProtectedAssaultPort,protectedAssaultReason} from './world.ts';
import {marketGoods,culturalTradeBan,products} from './commodities.ts';
import {fleetLockReason} from './fleet-availability.ts';
import {fleetCargo,baseFleetSpeed,vessel,hullHP} from './fleets.ts';
import {minimumCrew} from './ships.ts';
import {crewCount,storeDividend,goodsRestriction} from './economy.ts';
import {strategyCosts,developmentCost,colonyCost,INDEPENDENT_TREASURY,COMPANY_LICENCE,officeCosts,officeLevel,raiseOffice,closeOffice,giftLeft,recordGift,recordWorks} from './strategy-costs.ts';
import {addLot} from './trade.ts';
import {oceanRoute,portAnchorage} from './sea-route.ts';
import {strategyOf,strategyIntensities,strategyRoles,strategyRoleNames,strategyPolicyNames,canRule,PLAYER_STATE,type GrandStrategy,type StrategyOffice} from './grand-strategy-state.ts';
import {strategyWar,strategyRelation,strategyEntryRestriction} from './grand-strategy-effects.ts';
import {answerProposal} from './strategy-world.ts';
import {acceptWarMission,claimWarMission} from './strategy-missions.ts';
import {createGrandStrategy,advanceGrandStrategy,strategicEvent,strategicNation,relationFor,beginStrategyWar,endStrategyWar,clamp,strategyMissionProgress} from './grand-strategy.ts';

const id=z.string().min(1).max(60),port=z.number().int().min(0).max(ports.length-1),cash=z.number().int().min(1).max(1e8);
export const strategyCommandSchema=z.discriminatedUnion('kind',[
 z.object({kind:z.literal('enable')}),z.object({kind:z.literal('pause')}),z.object({kind:z.literal('resume')}),z.object({kind:z.literal('step'),months:z.number().int().min(1).max(3)}),
 z.object({kind:z.literal('appoint'),nation:id,role:z.enum(strategyRoles),port:port.optional(),month:z.number().int().min(0).optional()}),
 z.object({kind:z.literal('return'),port:port.optional(),month:z.number().int().min(0).optional()}),
 z.object({kind:z.literal('policy'),policy:z.enum(['balanced','commerce','naval','protection'])}),
 z.object({kind:z.literal('diplomacy'),nation:id,treaty:z.enum(['improve','access','trade','alliance','cancel'])}),
 z.object({kind:z.literal('war'),port}),z.object({kind:z.literal('peace'),war:id,terms:z.enum(['white','access','trade','reparations','cession','protectorate','tributary','vassal']),port:port.optional()}),
 z.object({kind:z.literal('recruit'),unit:z.enum(['army','navy'])}),z.object({kind:z.literal('blockade'),port,enabled:z.boolean()}),
 z.object({kind:z.literal('develop'),port,work:z.enum(['infrastructure','supply','order'])}),
 z.object({kind:z.literal('colony'),port,work:z.enum(['advance','supply','renew'])}),z.object({kind:z.literal('independence'),port}),
 z.object({kind:z.literal('companyCreate'),fleetId:id,from:port,to:port,good:z.number().int().min(0).max(products.length-1),capital:cash}),
 z.object({kind:z.literal('companyManage'),company:id,work:z.enum(['recall','resume','unload','close','fund','withdraw','expand']),amount:cash.optional()}),
 z.object({kind:z.literal('mission'),work:z.enum(['accept','claim']),mission:id}),
 z.object({kind:z.literal('warMission'),work:z.enum(['accept','claim']),mission:id}),
 z.object({kind:z.literal('proposal'),proposal:id,accept:z.boolean()}),
 z.object({kind:z.literal('donate'),amount:z.number().int().min(1).max(1e9)}),
 z.object({kind:z.literal('intensity'),level:z.enum(strategyIntensities)})
]);
export type StrategyCommand=z.infer<typeof strategyCommandSchema>;
function spendNational(g:GrandStrategy,cost:number){const n=g.nations.find(n=>n.id===g.commission.nation)!;if(n.treasury<cost)throw Error('국고가 부족합니다.');n.treasury-=cost;return n;}
function requireRole(g:GrandStrategy,role:typeof strategyRoles[number]){if(strategyRoles.indexOf(g.commission.role)<strategyRoles.indexOf(role))throw Error('이 명령을 내릴 국가 임명 권한이 없습니다.');}
function sovereign(g:GrandStrategy){if(g.commission.role!=='sovereign')throw Error('선전포고와 평화협정은 독립국 통치자의 권한입니다.');}
// The confirmation shows missions, leases and wars as of one month. A settlement in between must be read again.
export class StrategyChanged extends Error{status=409;code='SAVE_CHANGED';}
function takeOffice(g:GrandStrategy,office:StrategyOffice,month?:number){
 const {nation,role}=office,port=role==='governor'?office.port:null,now=g.commission;
 if(role==='sovereign'&&!canRule(g,nation))throw Error('선전포고와 평화협정은 독립국 통치자의 권한입니다.');
 if(!g.nations.some(n=>n.id===nation))throw Error('국가를 선택하세요.');
 const post=role==='governor'?g.colonies.find(c=>c.nation===nation&&c.port===port&&c.stage>=3):undefined;
 if(role==='governor'&&!post)throw Error(g.colonies.some(c=>c.nation===nation&&c.stage>=3)?'이 거점은 더 이상 총독을 둘 수 없습니다. 새 관할 거점을 선택하세요.':'먼저 교역 거점을 설립한 뒤 총독을 임명하세요.');
 if(month!==undefined&&month!==g.month&&nation!==now.nation)throw new StrategyChanged('월간 결산으로 임무·임차·전쟁 상황이 바뀌었습니다. 요약을 다시 확인하세요.');
 const same=now.nation===nation&&now.role===role&&(role!=='governor'||now.port===port);
 // Choosing the current office again keeps the one office a player can return to.
 if(!same){g.previous={nation:now.nation,role:now.role,port:now.role==='governor'?now.port:null};g.commission={nation,role,port};}
 if(post)post.governor=true;
 if(!same)strategicEvent(g,`${nation} · ${strategyRoleNames[role]} 임명.`);
}
export function strategyCompanyQuote(s:Game,fleetId:string,from:number,to:number){const fleet=s.fleets.find(f=>f.id===fleetId);if(!fleet||!ports[from]||!ports[to])throw Error('함대와 교역 항구를 선택하세요.');const route=oceanRoute(portAnchorage(from),portAnchorage(to),false),days=Math.ceil(route.km/Math.max(1,baseFleetSpeed(s,fleet)));return {km:route.km,days,capacity:fleetCargo(s,fleet),months:Math.max(1,Math.ceil(days/30))};}
export function grandStrategyAction(s:Game,input:unknown,now:number){
 const parsed=strategyCommandSchema.safeParse(input);if(!parsed.success)throw Error('국가 명령의 대상과 수치를 확인하세요.');const a=parsed.data;
 if(a.kind==='enable'){if(s.grandStrategy)throw Error('국가 대전략이 이미 활성화되어 있습니다.');s.grandStrategy=createGrandStrategy(s,now);return '국가 대전략을 시작했습니다. 개인 재산과 국고는 별도로 결산합니다.';}
 const g=strategyOf(s);if(!g)throw Error('국가 대전략을 먼저 시작하세요.');
 const own=g.commission.nation,n=g.nations.find(n=>n.id===own)!;
 if(a.kind==='pause'||a.kind==='resume'){g.paused=a.kind==='pause';g.lastAt=now;return g.paused?'국가 시간 정지. 항해와 교역은 계속할 수 있습니다.':'국가 시간 재개. 5분마다 1개월을 결산합니다.';}
 if(a.kind==='step'){advanceGrandStrategy(s,now,a.months);return '국가 월간 결산을 완료했습니다.';}
 if(a.kind==='appoint'){takeOffice(g,{nation:a.nation,role:a.role,port:a.port??null},a.month);return '국가 임명장을 적용했습니다. 작위와 지휘권은 별도입니다.';}
 if(a.kind==='return'){
  // Only the office comes back. Nation, authority and post are checked against today's state;
  // money, missions, leases, wars and territory stay as they are.
  const last=g.previous;if(!last)throw Error('복귀할 직전 직책이 없습니다.');
  takeOffice(g,{...last,port:a.port??last.port},a.month);return '직전 직책으로 복귀했습니다. 자산과 정세는 현재 상태를 유지합니다.';
 }
 if(a.kind==='policy'){requireRole(g,'minister');spendNational(g,strategyCosts.policy);n.policy=a.policy;strategicEvent(g,`${own} · ${strategyPolicyNames[a.policy]} 시행.`);return '국가 정책을 변경했습니다.';}
 if(a.kind==='diplomacy'){
  requireRole(g,'minister');const other=g.nations.find(n=>n.id===a.nation);if(!other||own===other.id||strategyWar(g,own,other.id)||n.subject==='vassal'||other.subject==='vassal')throw Error('전쟁·종속 관계와 외교 대상을 확인하세요.');const r=relationFor(g,own,other.id);
  if(a.treaty==='improve'){spendNational(g,strategyCosts.improve);r.value=clamp(r.value+20,-100,100);}
  else if(a.treaty==='cancel'){r.treaty='none';r.value=clamp(r.value-20,-100,100);}
  else {if(r.value<({access:20,trade:40,alliance:60}[a.treaty]))throw Error('협정을 체결하기에는 국가 관계가 부족합니다.');spendNational(g,strategyCosts.treaty);r.treaty=a.treaty;}
  strategicEvent(g,`${own} · ${other.id} 외교 관계 갱신.`);return '외교 명령을 반영했습니다.';
 }
 if(a.kind==='war'){sovereign(g);const t=g.territories[a.port];if(!t)throw Error('목표 영토를 선택하세요.');beginStrategyWar(g,own,t.owner,a.port);return '선전포고를 전달했습니다. 적국 항구의 교역이 중단됩니다.';}
 if(a.kind==='peace'){sovereign(g);const war=g.wars.find(w=>w.id===a.war&&(w.a===own||w.b===own));if(!war)throw Error('참전 중인 전쟁을 선택하세요.');endStrategyWar(g,war,own,a.terms,a.port);return '평화협정을 체결했습니다. 군사 점령을 해제하고 합의 조건을 반영했습니다.';}
 // A gift to the state: any office, no refund, and neither merit nor reputation in return. The weekly
 // limit follows the player, not the nation, so changing sides does not renew it.
 if(a.kind==='donate'){if(s.gold<a.amount||n.treasury+a.amount>9e12)throw Error('헌납 금액과 개인 잔액을 확인하세요.');if(a.amount>giftLeft(g,now))throw Error('이번 주 헌납 한도를 넘었습니다.');s.gold-=a.amount;n.treasury+=a.amount;recordGift(g,a.amount,now);return '개인 자금을 국고에 헌납했습니다.';}
 if(a.kind==='recruit'){requireRole(g,'admiral');spendNational(g,strategyCosts.recruit);n[a.unit]=clamp(n[a.unit]+10);return '국가 병력을 증강했습니다. 개인 함대와 별도로 유지비를 지불합니다.';}
 if(a.kind==='blockade'){requireRole(g,'admiral');if(a.enabled&&isProtectedAssaultPort(a.port))throw Error(protectedAssaultReason);const t=g.territories[a.port];if(!t||!strategyWar(g,own,t.owner)||n.navy<20)throw Error('참전 중인 적국 항구와 해군 전력 20 이상이 필요합니다.');if(a.enabled){const committed=Object.values(g.territories).filter(t=>t.blockade===own).length;if(committed>=Math.floor(n.navy/20))throw Error('봉쇄에 배치할 해군 전력이 부족합니다.');spendNational(g,strategyCosts.blockade);t.blockade=own;}else if(t.blockade===own)t.blockade=null;return '해상 봉쇄 명령을 반영했습니다.';}
 if(a.kind==='develop'){
  requireRole(g,'governor');const t=g.territories[a.port],colony=g.colonies.find(c=>c.port===a.port&&c.nation===own&&c.governor&&c.stage>=3);
  if(!t||t.owner!==own&&!colony||g.commission.role==='governor'&&g.commission.port!==a.port)throw Error('임명받은 영토와 거점에서만 행정 명령을 내릴 수 있습니다.');
  if(a.work==='infrastructure'){if(t.development>=5)throw Error('지역 개발이 최고 단계입니다.');const cost=developmentCost(t.development);spendNational(g,cost);recordWorks(g,t,cost);t.development++;t.prosperity=clamp(t.prosperity+10);g.developmentWork++;}
  if(a.work==='supply'){spendNational(g,strategyCosts.supply);t.supply=clamp(t.supply+30);}
  if(a.work==='order'){spendNational(g,strategyCosts.order);t.unrest=clamp(t.unrest-30);if(colony)colony.unrest=clamp(colony.unrest-30);}
  return '지역 행정 명령을 반영했습니다.';
 }
 if(a.kind==='colony'){
  requireRole(g,'charter');const t=g.territories[a.port];if(!t||!s.visited.includes(a.port))throw Error('직접 방문한 항구에서 거점을 개척하세요.');if(t.owner===own)throw Error('해외 현지국의 항구를 선택하세요.');if(strategyWar(g,own,t.owner)||t.unrest>=90)throw Error('전쟁·반란 중에는 거점 협정을 체결할 수 없습니다.');
  let c=g.colonies.find(c=>c.port===a.port);if(c&&c.nation!==own)throw Error('다른 국가의 특허 거점입니다.');
  if(!c){if(a.work!=='advance'||g.colonies.length>=8)throw Error('새 거점은 최대 8곳까지 개척할 수 있습니다.');c={port:a.port,nation:own,stage:0,supplies:50,unrest:0,investment:0,leaseUntil:g.month+12,governor:false};g.colonies.push(c);return '해외 거점을 발견했습니다. 다음 단계는 현지 탐사입니다.';}
  if(a.work==='supply'){spendNational(g,strategyCosts.outpost);c.supplies=clamp(c.supplies+50);return '거점에 보급품을 전달했습니다.';}
  if(a.work==='renew'){spendNational(g,strategyCosts.lease);c.leaseUntil=g.month+12;return '현지국과 거점 임차 협정을 갱신했습니다.';}
  if(c.stage>=4)throw Error('이미 자치 통치권을 확보한 거점입니다.');
  const r=relationFor(g,own,t.owner);if(c.stage>=1&&(r.value<20||!['access','trade','alliance'].includes(r.treaty)))throw Error('국가 관계 20 이상과 항구 사용권 협정이 필요합니다.');
  if(c.stage===3&&(!c.governor||c.supplies<30||c.unrest>=30))throw Error('총독 임명·보급 30 이상·불만 30 미만이 필요합니다.');
  const cost=colonyCost(c.stage);spendNational(g,cost);c.investment+=cost;c.stage++;c.leaseUntil=g.month+12;g.developmentWork++;return '거점 개발 단계를 높였습니다. 현지국의 주권은 유지됩니다.';
 }
 if(a.kind==='independence'){
  if(g.commission.role!=='governor'&&g.commission.role!=='minister')throw Error('총독 또는 고위 대신의 임명이 필요합니다.');const c=g.colonies.find(c=>c.port===a.port&&c.nation===own),t=g.territories[a.port];
  if(!c||c.stage!==4||!c.governor||c.supplies<50||c.unrest>=20||c.leaseUntil<=g.month||!t)throw Error('안정된 자치 거점과 보급 50 이상이 필요합니다.');
  if(g.nations.some(n=>n.id==='플레이어 독립국'))throw Error('이미 독립국이 존재합니다.');const r=strategyRelation(g,own,t.owner);if(!r||r.value<60||r.treaty!=='alliance')throw Error('현지국과 관계 60 이상의 동맹 및 독립 협정이 필요합니다.');
  spendNational(g,strategyCosts.independence);g.nations.push({...strategicNation('플레이어 독립국',false),treasury:INDEPENDENT_TREASURY,army:20,navy:20});const formerOwner=t.owner;t.owner='플레이어 독립국';t.controller=null;g.colonies=g.colonies.filter(x=>x.port!==c.port);const independence=relationFor(g,'플레이어 독립국',formerOwner);independence.value=60;independence.treaty='alliance';g.previous={nation:own,role:g.commission.role,port:g.commission.role==='governor'?g.commission.port:null};g.commission={nation:PLAYER_STATE,role:'sovereign',port:a.port};strategicEvent(g,'현지국과 독립 협정을 체결하고 독립국 통치권을 수립했습니다.');return '독립국을 수립했습니다. 외교·전쟁·국고·정책의 통치권을 획득했습니다.';
 }
 if(a.kind==='companyCreate'){
  requireRole(g,'charter');const f=s.fleets.find(f=>f.id===a.fleetId);if(!f||f.id===s.activeFleet||!f.ships.length||fleetLockReason(s,f)||g.companies.length>=4)throw Error('사용 가능한 대기 함대를 선택하세요. 무역회사는 최대 4개입니다.');
  if(a.from===a.to||!g.territories[a.from]||!g.territories[a.to]||!marketGoods(ports[a.from]).includes(a.good)||products[a.good].sandboxOnly||culturalTradeBan(ports[a.to],a.good))throw Error('생산 항구·판매 항구·교역품을 확인하세요.');
  // A new company buys what its owner could buy there in person.
  const locked=goodsRestriction({...s,port:a.from},a.good);if(locked)throw Error(locked);
  if(strategyEntryRestriction(s,a.from)||strategyEntryRestriction(s,a.to))throw Error('전쟁·봉쇄 중인 항구에는 회사를 설립할 수 없습니다.');
  if(f.ships.some(id=>hullHP(s,id)<vessel(s,id).hp*.3||crewCount(s,id)<minimumCrew(vessel(s,id))))throw Error('회사 함대의 내구도와 선원을 정비하세요.');
  if(s.gold<a.capital+COMPANY_LICENCE)throw Error('두카트가 부족합니다.');const q=strategyCompanyQuote(s,f.id,a.from,a.to);if(q.days>Math.min(...f.ships.map(id=>vessel(s,id).provisions)))throw Error('회사 함대의 보급 항속거리를 초과합니다. 가까운 항구를 선택하세요.');
  s.gold-=a.capital+COMPANY_LICENCE;g.companies.push({id:`company-${now}-${f.id}`,name:'특허 무역회사',fleetId:f.id,nation:own,from:a.from,to:a.to,good:a.good,capital:a.capital,stock:0,basis:0,location:a.from,target:a.to,arrives:0,km:q.km,running:true,recall:false,profit:0,trips:0,status:'다음 월간 결산에 출항',ledger:[]});return '실제 함대를 무역회사에 배정했습니다. 매월 재고·운임·위험을 결산합니다.';
 }
 if(a.kind==='companyManage'){
  const c=g.companies.find(c=>c.id===a.company);if(!c)throw Error('무역회사를 선택하세요.');
  if(a.work==='recall'){c.recall=true;if(c.arrives){const f=s.fleets.find(f=>f.id===c.fleetId)!;c.target=c.location;c.arrives=g.month+Math.max(1,Math.ceil(c.km/Math.max(1,baseFleetSpeed(s,f))/30));}if(!c.arrives){c.running=false;c.status='운항 중단';}return '다음 입항 후 회사 운항을 중단합니다.';}
  if(a.work==='resume'){if(c.running)throw Error('이미 운항 중입니다.');c.recall=false;c.running=true;return '회사 운항을 재개했습니다.';}
  if(a.work==='fund'){const amount=a.amount??0;if(!amount||s.gold<amount||c.capital+amount>9e12)throw Error('출자 금액과 개인 잔액을 확인하세요.');s.gold-=amount;c.capital+=amount;return '개인 자금을 회사 운전자금에 출자했습니다.';}
  if(a.work==='withdraw'){const amount=a.amount??0;if(!amount||c.capital<amount)throw Error('회사의 현금 잔액이 부족합니다.');c.capital-=amount;s.gold=Math.min(9e12,s.gold+amount);return '회사 현금을 개인 계정으로 인출했습니다.';}
  if(a.work==='expand'){const cost=officeCosts[officeLevel(g,c.id)];if(!cost)throw Error('상관이 이미 최고 단계입니다.');if(s.gold<cost)throw Error('두카트가 부족합니다.');s.gold-=cost;raiseOffice(g,c.id);return '상관을 확장했습니다. 회사가 한 번에 사고파는 물량이 늘어납니다.';}
  if(c.running||c.arrives)throw Error('회사가 입항하고 운항을 중단한 뒤 처리하세요.');
  if(a.work==='unload'){if(!c.stock)throw Error('하역할 회사 화물이 없습니다.');s.warehouse[c.good]+=c.stock;addLot(s.warehouseLots,c.good,c.from,c.stock,c.basis,c.location);c.stock=0;c.basis=0;return '회사 화물을 공동 창고에 하역했습니다.';}
  if(a.work==='close'){if(c.stock)throw Error('회사 화물을 공동 창고에 먼저 하역하세요.');s.gold=Math.min(9e12,s.gold+c.capital);g.companies=g.companies.filter(x=>x.id!==c.id);closeOffice(g,c.id);return '회사를 해산하고 현금과 함대를 회수했습니다.';}
 }
 if(a.kind==='mission'){
  if(a.work==='accept'){const kind=a.mission;if(!['trade','explore','escort','develop'].includes(kind)||g.missions.some(m=>m.nation===own&&m.kind===kind&&!m.claimed&&m.expires>g.month))throw Error('진행 중인 국가 임무를 확인하세요.');g.missions=g.missions.filter(m=>!m.claimed&&m.expires>g.month);if(g.missions.length>=12)throw Error('진행 중인 국가 임무를 먼저 완료하세요.');const goal=kind==='trade'?50000:kind==='explore'?3:kind==='escort'?2:2;g.missions.push({id:`mission-${own}-${kind}-${g.month}`,nation:own,kind:kind as GrandStrategy['missions'][number]['kind'],start:strategyMissionProgress(s,kind),goal,reward:25000,expires:g.month+12,claimed:false});return '국가 임무를 수락했습니다. 12개월 안에 목표를 달성하세요.';}
  const m=g.missions.find(m=>m.id===a.mission);if(!m||m.nation!==own||m.claimed||m.expires<=g.month||strategyMissionProgress(s,m.kind)-m.start<m.goal)throw Error('국가 임무의 목표·기한·보상 수령 여부를 확인하세요.');spendNational(g,m.reward);m.claimed=true;s.gold=Math.min(9e12,s.gold+m.reward);s.fame=Math.min(1e9,s.fame+100);s.royalMerit=Math.min(1e9,s.royalMerit+100);return '국가 임무 완료. 국고에서 보상금을 지급하고 명성과 공적을 높였습니다.';
 }
 if(a.kind==='warMission'){
  if(a.work==='accept'){acceptWarMission(s,g,a.mission);return '전시 임무를 수락했습니다. 12개월 안에 목표를 달성하세요.';}
  claimWarMission(s,g,a.mission);return '국가 임무 완료. 국고에서 보상금을 지급하고 명성과 공적을 높였습니다.';
 }
 if(a.kind==='proposal'){requireRole(g,'minister');answerProposal(g,a.proposal,a.accept);return a.accept?'제안을 받아들였습니다.':'제안을 거절했습니다.';}
 if(a.kind==='intensity'){g.intensity=a.level;return '국제 정세의 활발함을 바꿨습니다.';}
 throw Error('알 수 없는 국가 명령입니다.');
}
