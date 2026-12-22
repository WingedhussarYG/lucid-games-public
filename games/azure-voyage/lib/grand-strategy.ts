import {ports,activePorts,isProtectedAssaultPort,protectedAssaultReason} from './world.ts';
import {portNation,tariffs,nationIds} from './nations.ts';
import {tradeRegion} from './trade-regions.ts';
import {citySize} from './port-culture.ts';
import {marketGoods,culturalTradeBan,products} from './commodities.ts';
import {marketItem,refreshMarket,settleMarket} from './market-stock.ts';
import {fleetCargo,baseFleetSpeed,vessel,hullHP} from './fleets.ts';
import {minimumCrew} from './ships.ts';
import {crewCount} from './economy.ts';
import {strategyRoles,strategyOf,playerRules,STRATEGY_MONTH_MS,MAX_STRATEGY_CATCHUP,type GrandStrategy,type StrategicNation,type StrategyCompany} from './grand-strategy-state.ts';
import {strategyRelation,strategyWar,strategyEntryRestriction,strategyPriceFactor,strategyRisk,strategyAffiliation,recordStrategyTrade} from './grand-strategy-effects.ts';
import type {Game} from './game.ts';

// These are game polities, not a claim that every port shares one historical date.
export const strategicMajorNations=['베네치아','프랑스','스페인','포르투갈','잉글랜드','네덜란드','오스만','중국','일본','한국','해적','러시아','스웨덴','덴마크·노르웨이','독일 제후국','이탈리아 제후국','모로코','무굴','사파비','오만','아유타야','아체','조호르','베트남','동아프리카 항만국'];
const countryPolity:Record<string,string>={러시아:'러시아',우크라이나:'러시아',스웨덴:'스웨덴',핀란드:'스웨덴',덴마크:'덴마크·노르웨이',노르웨이:'덴마크·노르웨이',아이슬란드:'덴마크·노르웨이',독일:'독일 제후국',폴란드:'독일 제후국',라트비아:'독일 제후국',에스토니아:'독일 제후국',이탈리아:'이탈리아 제후국',모로코:'모로코',인도:'무굴',방글라데시:'무굴',파키스탄:'무굴',이란:'사파비',오만:'오만',태국:'아유타야',캄보디아:'아유타야',인도네시아:'아체',말레이시아:'조호르',베트남:'베트남',케냐:'동아프리카 항만국',탄자니아:'동아프리카 항만국'};
export const clamp=(n:number,min=0,max=100)=>Math.max(min,Math.min(max,Math.round(n)));
export const strategyHash=(n:number)=>{n=Math.imul(n^n>>>16,0x45d9f3b);n=Math.imul(n^n>>>16,0x45d9f3b);return (n^n>>>16)>>>0;};
export function strategicEvent(g:GrandStrategy,text:string){g.events.unshift({month:g.month,text});g.events=g.events.slice(0,40);}
export function strategicNation(id:string,active=true):StrategicNation{return {id,legacy:nationIds.includes(id as typeof nationIds[number])?id:'독립',active,treasury:600000,tradeIncome:0,army:35,navy:30,stability:75,policy:'balanced',income:0,expense:0,overlord:null,subject:'none'};}
export function createGrandStrategy(s:Game,now:number):GrandStrategy{
 const g:GrandStrategy={version:1,month:0,lastAt:now,paused:false,skipped:0,seed:s.seed,nations:strategicMajorNations.map(n=>strategicNation(n)),territories:{},relations:[],wars:[],colonies:[],companies:[],missions:[],commission:{nation:s.nationality!=='독립'?s.nationality:'포르투갈',role:'merchant',port:null},navalWins:0,developmentWork:0,raids:{},events:[]};
 for(const p of activePorts){if(p.lat< -60||['아틀란티스','레무리아','뮤 대륙','집행 전단 임시 주둔 기지'].includes(p.name))continue;const base=portNation(p.id),region=tradeRegion(p),owner=base!=='독립'?base:countryPolity[p.nation]??`${region} 현지국`;
  if(!g.nations.some(n=>n.id===owner))g.nations.push(strategicNation(owner,false));
  const size=citySize(p);g.territories[p.id]={port:p.id,owner,controller:null,region,population:5000*(size+1)**2,development:size+1,supply:60,prosperity:55,unrest:5,garrison:15+size*10,blockade:null,resource:marketGoods(p)[0]??0};
 }
 for(let a=0;a<strategicMajorNations.length;a++)for(let b=a+1;b<strategicMajorNations.length;b++)g.relations.push({a:strategicMajorNations[a],b:strategicMajorNations[b],value:(strategyHash(s.seed+a*79+b*31)%61)-30,treaty:'none',truceUntil:0});
 strategicEvent(g,'국가 대전략을 시작했습니다. 개인 재산과 국고는 별도로 결산합니다.');return g;
}
export function relationFor(g:GrandStrategy,a:string,b:string){let r=strategyRelation(g,a,b);if(!r){r={a,b,value:0,treaty:'none',truceUntil:0};g.relations.push(r);}return r;}
export function beginStrategyWar(g:GrandStrategy,a:string,b:string,port:number){
 if(isProtectedAssaultPort(port))throw Error(protectedAssaultReason);
 if(g.wars.length>=8||a===b||strategyWar(g,a,b))throw Error('현재 선전포고할 수 없습니다.');
 const attacker=g.nations.find(n=>n.id===a),defender=g.nations.find(n=>n.id===b),target=g.territories[port],r=relationFor(g,a,b);
 if(!attacker||!defender||!target||target.owner!==b||attacker.overlord||attacker.subject==='vassal'||r.truceUntil>g.month||r.treaty==='alliance')throw Error('휴전·동맹·종속 관계와 목표 영토를 확인하세요.');
 if(attacker.treasury<30000)throw Error('국고가 부족합니다.');attacker.treasury-=30000;r.value=-100;r.treaty='none';
 g.wars.push({id:`war-${g.month}-${a}-${b}`,a,b,started:g.month,score:0,target:port});strategicEvent(g,`${a} · ${b} 전쟁 발발.`);
 // Defensive allies contribute bounded national forces; no recursive war graph.
 const allies=g.relations.filter(x=>x.treaty==='alliance'&&(x.a===b||x.b===b)).map(x=>x.a===b?x.b:x.a);
 defender.navy=clamp(defender.navy+allies.length*5);defender.army=clamp(defender.army+allies.length*5);
}
export function endStrategyWar(g:GrandStrategy,war:GrandStrategy['wars'][number],winner:string,terms:string,port?:number){
 if(terms==='cession'&&port!==undefined&&isProtectedAssaultPort(port))throw Error(protectedAssaultReason);
 const loser=war.a===winner?war.b:war.a,won=g.nations.find(n=>n.id===winner)!,lost=g.nations.find(n=>n.id===loser)!;
 const score=war.a===winner?war.score:-war.score,r=relationFor(g,winner,loser);
 if(terms!=='white'&&score<(terms==='cession'||terms==='vassal'?60:30))throw Error('이 평화 조건을 요구할 전쟁 점수가 부족합니다.');
 if(terms==='cession'){const t=g.territories[port??-1];if(!t||t.owner!==loser||t.controller!==winner)throw Error('직접 점령한 적국 영토만 할양받을 수 있습니다.');t.owner=winner;t.unrest=clamp(t.unrest+20);}
 else if(terms==='reparations'){const amount=Math.min(lost.treasury,100000);lost.treasury-=amount;won.treasury=Math.min(9e12,won.treasury+amount);}
 else if(terms==='access'||terms==='trade')r.treaty=terms;
 else if(['protectorate','tributary','vassal'].includes(terms)){if(loser===g.commission.nation||lost.overlord||won.overlord)throw Error('이 국가에는 종속 관계를 설정할 수 없습니다.');lost.overlord=winner;lost.subject=terms as StrategicNation['subject'];}
 else if(terms!=='white')throw Error('평화 조건을 선택하세요.');
 g.wars=g.wars.filter(w=>w.id!==war.id);r.truceUntil=g.month+6;r.value=-20;
 for(const t of Object.values(g.territories)){if(t.owner===war.a&&t.controller===war.b||t.owner===war.b&&t.controller===war.a||terms==='cession'&&t.port===port&&t.controller===winner)t.controller=null;if(t.owner===war.a&&t.blockade===war.b||t.owner===war.b&&t.blockade===war.a||terms==='cession'&&t.port===port)t.blockade=null;}
 strategicEvent(g,`${winner} · ${loser} 평화협정 체결.`);
}
function companyMarket(s:Game,port:number,good:number,stock:number,now:number){const context={...s,port,voyage:null,cargo:s.cargo.map((_,i)=>i===good?Math.max(1,stock):0),negotiation:s.negotiation?.port===port?s.negotiation:null};refreshMarket(context,now);return context;}
function companyEntry(c:StrategyCompany,month:number,kind:StrategyCompany['ledger'][number]['kind'],qty:number,amount:number){c.ledger.unshift({month,port:c.location,kind,qty,amount});c.ledger=c.ledger.slice(0,24);}
export function settleStrategyCompanies(s:Game,g:GrandStrategy,now:number){
 for(const c of g.companies){const charterState={...s,grandStrategy:{...g,commission:{...g.commission,nation:c.nation}}};if(!c.running)continue;const fleet=s.fleets.find(f=>f.id===c.fleetId);if(!fleet){c.running=false;c.status='운항 중단';continue;}
  if(c.arrives>g.month)continue;
  if(c.arrives&&strategyEntryRestriction(charterState,c.target)){c.status='전쟁·봉쇄로 대기';continue;}
  if(c.arrives){c.location=c.target;c.arrives=0;c.trips++;const risk=strategyRisk(s,c.location),loss=Math.floor(c.stock*risk);if(loss){const basis=c.stock?Math.floor(c.basis*loss/c.stock):0;c.stock-=loss;c.basis-=basis;c.profit-=basis;companyEntry(c,g.month,'loss',loss,-basis);}if(risk)for(const id of fleet.ships)s.shipHP[id]=Math.max(1,hullHP(s,id)-Math.ceil(vessel(s,id).hp*risk*.1));}
  if(c.recall){c.running=false;c.status='귀항 완료';continue;}
  if(strategyEntryRestriction(charterState,c.location)||strategyEntryRestriction(charterState,c.location===c.from?c.to:c.from)){c.status='전쟁·봉쇄로 대기';continue;}
  const context=companyMarket(s,c.location,c.good,c.stock,now),market=marketItem(context,c.good);
  if(c.stock&&c.location===c.to){if(culturalTradeBan(ports[c.to],c.good)){c.running=false;c.status='교역 금지';continue;}const reserved=s.negotiation?.port===c.to&&s.negotiation.good===c.good&&s.negotiation.sell?s.negotiation.qty:0;const qty=Math.min(c.stock,Math.max(0,market.demand-reserved)),unit=Math.max(1,Math.floor(ports[c.to].goods[c.good]*.9*(1-tariffs(charterState,c.to).rate)*(1+c.km/14000)*strategyPriceFactor(s,c.to)));if(qty){const revenue=qty*unit,basis=Math.floor(c.basis*qty/c.stock);c.stock-=qty;c.basis-=basis;c.capital=Math.min(9e12,c.capital+revenue);c.profit+=revenue-basis;settleMarket(context,c.good,qty,true,now);recordStrategyTrade(charterState,c.to,qty,true,Math.floor(revenue*tariffs(charterState,c.to).rate/Math.max(.2,1-tariffs(charterState,c.to).rate)));companyEntry(c,g.month,'sell',qty,revenue);s.tradeVolume=Math.min(1e9,s.tradeVolume+revenue);}if(c.stock){c.status='매입 수요 회복 대기';continue;}}
  const fee=Math.ceil(fleet.ships.length*120+c.km*.08),unit=Math.max(1,Math.ceil(ports[c.from].goods[c.good]*1.05*(1+tariffs(charterState,c.from).rate)*strategyPriceFactor(s,c.from)));
  if(c.location===c.from&&!c.stock){const reserved=s.negotiation?.port===c.from&&s.negotiation.good===c.good&&!s.negotiation.sell?s.negotiation.qty:0;const qty=Math.min(fleetCargo(s,fleet),Math.max(0,market.stock-reserved),Math.floor(Math.max(0,c.capital-fee)/unit));if(!qty){c.status='자본·재고 회복 대기';continue;}c.stock=qty;c.basis=qty*unit;c.capital-=c.basis;settleMarket(context,c.good,qty,false,now);recordStrategyTrade(charterState,c.from,qty,false,Math.floor(c.basis*tariffs(charterState,c.from).rate/(1+tariffs(charterState,c.from).rate)));companyEntry(c,g.month,'buy',qty,-c.basis);}
  if(c.capital<fee||fleet.ships.some(id=>hullHP(s,id)<vessel(s,id).hp*.3||crewCount(s,id)<minimumCrew(vessel(s,id)))){c.running=false;c.status='정비·운전자금 필요';continue;}
  c.capital-=fee;c.profit-=fee;companyEntry(c,g.month,'cost',0,-fee);c.target=c.location===c.from?c.to:c.from;c.arrives=g.month+Math.max(1,Math.ceil(c.km/Math.max(1,baseFleetSpeed(s,fleet))/30));c.status='자동 교역 운항 중';
 }
}
export function strategyMissionProgress(s:Game,kind:string){const g=strategyOf(s);return kind==='trade'?s.tradeVolume:kind==='explore'?s.visited.length:kind==='escort'?g?.navalWins??0:g?.developmentWork??0;}
function militaryObjective(territories:GrandStrategy['territories'],owner:string,region?:string){
 const available=Object.values(territories).filter(t=>t.owner===owner&&!isProtectedAssaultPort(t.port));
 return available.find(t=>t.region===region)??available[0];
}
function restoreProtectedPorts(g:GrandStrategy){
 for(const t of Object.values(g.territories)){
  if((t.controller||t.blockade)&&isProtectedAssaultPort(t.port)){t.controller=null;t.blockade=null;}
 }
 for(const war of g.wars){
  if(war.target===null||!isProtectedAssaultPort(war.target))continue;
  const objective=militaryObjective(g.territories,war.b,g.territories[war.target]?.region);
  war.target=objective?.port??null;
 }
}
function monthlyStrategy(s:Game,g:GrandStrategy,now:number){
 g.month++;const territories=Object.values(g.territories),byNation=new Map(g.nations.map(n=>[n.id,[] as typeof territories]));
 const regionSupply=new Map<string,{total:number;ports:number}>();for(const t of territories){const r=regionSupply.get(t.region)??{total:0,ports:0};r.total+=t.supply;r.ports++;regionSupply.set(t.region,r);}
 for(const t of territories){byNation.get(t.controller??t.owner)?.push(t);const n=g.nations.find(n=>n.id===t.owner)!,war=g.wars.some(w=>w.a===t.owner||w.b===t.owner),regional=regionSupply.get(t.region)!,target=50+t.development*4+(regional.total/regional.ports-60)*.2-(t.blockade?40:0)-(war?15:0)-(t.controller?10:0)+(n.policy==='commerce'?5:0);t.supply=clamp(t.supply+(target-t.supply)*.2);t.prosperity=clamp(t.prosperity+(t.supply>=45?2:-3)-(t.controller?4:0));t.unrest=clamp(t.unrest+(t.supply<25?6:-2)+(t.controller?4:0)+(n.treasury===0?4:0));if(t.unrest>=90){t.controller=null;t.blockade=null;}t.population=clamp(t.population*(1+(t.supply>=45?.001:-.002)),100,1e9);}
 for(const n of g.nations){const owned=byNation.get(n.id)??[];const productionIncome=Math.floor(owned.reduce((sum,t)=>sum+t.population*.015*(t.prosperity/100)*(t.unrest>=90?0:1),0));n.income=productionIncome+n.tradeIncome;n.tradeIncome=0;n.expense=Math.floor(n.army*100+n.navy*120+owned.length*200);const total=productionIncome-n.expense;n.treasury=clamp(n.treasury+total,0,9e12);n.stability=clamp(n.stability+(n.income>=n.expense?1:-1));if(!n.treasury){n.army=clamp(n.army-3);n.navy=clamp(n.navy-3);}if(n.overlord){const lord=g.nations.find(x=>x.id===n.overlord);const tribute=Math.min(n.treasury,Math.floor(n.income*(n.subject==='vassal'?.2:n.subject==='tributary'?.1:0)));if(lord){n.treasury-=tribute;lord.treasury=clamp(lord.treasury+tribute,0,9e12);}}
  if(n.active&&!playerRules(g,n.id)&&(n.id!==g.commission.nation||strategyRoles.indexOf(g.commission.role)<5)&&g.month%3===0){const pick=strategyHash(g.seed+g.month*79+g.nations.indexOf(n)*113)%4;n.policy=(['balanced','commerce','naval','protection'] as const)[pick];if(n.treasury>20000){n.treasury-=10000;n.navy=clamp(n.navy+(pick===2?6:2));n.army=clamp(n.army+3);}}
 }
 for(const war of [...g.wars]){const a=g.nations.find(n=>n.id===war.a)!,b=g.nations.find(n=>n.id===war.b)!,target=war.target===null?undefined:g.territories[war.target];const advantage=(a.army+a.navy-b.army-b.navy)/15;war.score=clamp(war.score+advantage+(strategyHash(g.seed+g.month*131+(war.target??0))%11)-5,-100,100);
  if(target&&target.owner===b.id&&a.navy>b.navy+8)target.blockade=a.id;
  if(target&&war.score>=25&&!target.controller){target.controller=a.id;target.unrest=clamp(target.unrest+15);strategicEvent(g,`${ports[target.port].name} 군사 점령. 주권은 평화협정 전까지 유지됩니다.`);}
  if(target&&war.score<0&&target.controller===a.id)target.controller=null;
  if((Math.abs(war.score)>=80||g.month-war.started>=12)&&war.a!==g.commission.nation&&war.b!==g.commission.nation&&!playerRules(g,war.a)&&!playerRules(g,war.b))endStrategyWar(g,war,war.score>=0?war.a:war.b,'white');
 }
 for(const c of g.colonies){const t=g.territories[c.port],n=g.nations.find(n=>n.id===c.nation)!;if(c.stage<3)continue;const expense=c.stage*800;if(n.treasury>=expense&&c.supplies>=10){n.treasury-=expense;c.supplies-=10;c.unrest=clamp(c.unrest-3);t.supply=clamp(t.supply+4);n.treasury=clamp(n.treasury+c.stage*t.development*500,0,9e12);}else c.unrest=clamp(c.unrest+15);if(strategyWar(g,c.nation,t.owner))c.unrest=clamp(c.unrest+10);if(c.leaseUntil<=g.month||c.unrest>=80){c.stage=1;c.governor=false;strategicEvent(g,`${ports[c.port].name} 거점 협정이 종료되었습니다.`);}}
 settleStrategyCompanies(s,g,now);
 if(g.month%3===0){const ai=g.nations.filter(n=>n.active&&!n.overlord&&!playerRules(g,n.id)&&byNation.get(n.id)?.length),a=ai[strategyHash(g.seed+g.month)%ai.length];if(a){const neighbor=territories.find(t=>t.owner!==a.id&&g.nations.find(n=>n.id===t.owner)?.active&&(byNation.get(a.id)??[]).some(x=>x.region===t.region));if(neighbor){const r=relationFor(g,a.id,neighbor.owner);r.value=clamp(r.value+(a.policy==='protection'?-15:8),-100,100);if(r.value>=50&&!strategyWar(g,a.id,neighbor.owner)&&!playerRules(g,neighbor.owner))r.treaty='trade';if(r.value<=-40&&r.truceUntil<=g.month&&r.treaty!=='alliance'&&g.wars.length<3&&a.treasury>=30000&&!strategyWar(g,a.id,neighbor.owner)){
    const objective=isProtectedAssaultPort(neighbor.port)?militaryObjective(g.territories,neighbor.owner,neighbor.region):neighbor;
    if(objective)beginStrategyWar(g,a.id,neighbor.owner,objective.port);
   }}}strategicEvent(g,'분기 결산 완료. 국가 정책·외교·무역 정세를 갱신했습니다.');}
}
export function advanceGrandStrategy(s:Game,now:number,manualMonths=0){const g=strategyOf(s);if(!g)return;restoreProtectedPorts(g);if(g.paused&&!manualMonths)return;const due=manualMonths||Math.max(0,Math.floor((now-g.lastAt)/STRATEGY_MONTH_MS)),ticks=Math.min(MAX_STRATEGY_CATCHUP,due);if(!ticks)return;for(let i=0;i<ticks;i++)monthlyStrategy(s,g,now);if(due>ticks){g.skipped+=due-ticks;strategicEvent(g,'미접속 결산은 최대 3개월만 반영했습니다. 나머지 시간은 진행하지 않았습니다.');}g.lastAt=manualMonths||due>ticks?now:g.lastAt+ticks*STRATEGY_MONTH_MS;}
export function recordStrategyNavalVictory(s:Game,enemy:string){const g=strategyOf(s);if(!g)return;g.navalWins++;const own=strategyAffiliation(s),war=strategyWar(g,own,enemy);if(war){war.score=clamp(war.score+(war.a===own?10:-10),-100,100);strategicEvent(g,'함대의 해전 승리를 국가 전쟁 점수에 반영했습니다.');}}

export function recordStrategyAssault(s:Game,port:number,success:boolean){
 if(isProtectedAssaultPort(port))return 0;
 const g=strategyOf(s),t=g?.territories[port];if(!g||!t)return 0;const own=strategyAffiliation(s),war=strategyWar(g,own,t.owner);if(war)war.score=clamp(war.score+(war.a===own?1:-1)*(success?15:-8),-100,100);if(!success)return 0;t.garrison=clamp(t.garrison-15);t.prosperity=clamp(t.prosperity-10);t.unrest=clamp(t.unrest+10);if(war&&strategyRoles.indexOf(g.commission.role)>=3){t.controller=own;strategicEvent(g,`${ports[port].name} 군사 점령. 주권은 평화협정 전까지 유지됩니다.`);}else{strategicEvent(g,`${ports[port].name} 해안 습격. 영유권은 변경되지 않습니다.`);relationFor(g,own,t.owner).value=clamp(relationFor(g,own,t.owner).value-25,-100,100);}if(g.raids[port]===g.month)return 0;g.raids[port]=g.month;const loot=t.development*2000;s.gold=Math.min(9e12,s.gold+loot);return loot;}
