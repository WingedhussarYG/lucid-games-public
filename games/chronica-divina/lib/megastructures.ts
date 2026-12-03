import {galaxyOf} from './galaxy-data';
import {needLocal,note,rng,shipStats,spend,type State,type Action} from './engine';

import {activeFleet,fleetStats,syncActive} from './operations';
import {realmColor} from './polity';
import {recordAttack} from './frontier';
export type MegaKind='sunshell'|'bioband'|'science'|'farsight'|'gravwell'|'shipyard'|'command'|'forum';
export type MegaRecord={id:number;kind:MegaKind;system:number;stage:number;startedDay:number;doneDay:number|null;ownerRealm?:string;builderRealm?:string;builderName?:string;builderColor?:string;condition?:'active'|'damaged'|'destroyed';revision?:number;lastAttackDay?:number};
export const MEGA_DESTRUCTION_CHANCE=.075;
export const megaOwner=(s:State,m:MegaRecord)=>m.ownerRealm??s.activeRealm??'player';
export const megaOperational=(s:State,m:MegaRecord)=>m.stage===3&&(!m.condition||m.condition==='active')&&megaOwner(s,m)===s.activeRealm;
export const megaUnlocked=(s:Pick<State,'rank'|'tech'>)=>s.rank>=4&&(['nav','arms','industry','society','physics'] as const).every(k=>s.tech[k]>=4);
export const megaBuildAllowed=(s:State)=>s.race!==14&&megaUnlocked(s);
const megaDesigns=[
 {key:'sunshell',name:'항성 집광각',role:'항성 에너지',desc:'항성을 둘러싼 집광망으로 문명의 에너지 수요를 충당합니다.',effect:'완공 시 크레딧 +20,000/일',cost:180000,alloy:7000,science:3000,days:24,credits:20000},
 {key:'bioband',name:'궤도 생태환',role:'인공 거주권',desc:'항성 궤도를 따라 거대한 생태 고리를 조성합니다.',effect:'완공 시 해당 성계 3개 행성 개발도 8·안정도 100, 영향력 +180/일',cost:240000,alloy:10000,science:5000,days:30,influence:180},
 {key:'science',name:'만학 연산원',role:'광역 연구',desc:'연구 시설과 관측 기지를 하나의 초대형 연산망으로 연결합니다.',effect:'완공 시 연구 +2,500/일',cost:160000,alloy:6000,science:4000,days:20,scienceYield:2500},
 {key:'farsight',name:'천리 관측망',role:'은하 관측',desc:'초장거리 센서로 은하 전역의 행성과 이상 신호를 조사합니다.',effect:'완공 시 전체 행성 조사, 함대 항속거리 +25%',cost:130000,alloy:5000,science:4500,days:18,range:.25},
 {key:'gravwell',name:'중력정 채굴탑',role:'질량 채굴',desc:'극한 중력장에서 물질을 추출해 산업용 합금으로 변환합니다.',effect:'완공 시 합금 +2,000/일',cost:220000,alloy:8000,science:5000,days:28,alloyYield:2000},
 {key:'shipyard',name:'성좌 대선거',role:'함대 생산',desc:'다층 궤도 도크에서 대형 함선과 이동 요새를 조립합니다.',effect:'완공 시 해당 성계 건조 속도 +200%',cost:200000,alloy:9000,science:2500,days:24,build:2},
 {key:'command',name:'대전선 통합 사령성',role:'함대 지휘',desc:'성간 전선의 표적 정보와 방어 체계를 통합합니다.',effect:'완공 시 전체 함대 화력 +25%, 행성 방어 +25%',cost:190000,alloy:7500,science:3500,days:22,power:.25,defense:.25},
 {key:'forum',name:'만종족 공회당',role:'은하 외교',desc:'다종족 대표단이 상주하는 거대한 외교 거점을 건설합니다.',effect:'완공 시 영향력 +300/일, 평화 중인 세력 호감도 +1/일',cost:150000,alloy:5000,science:2000,days:18,influence:300},
] as const;
export const megastructures=megaDesigns.map(m=>({...m,cost:m.cost*10,alloy:m.alloy*10,science:m.science*10,days:m.days*10}));
export const megaStages=['건설 기지','골조 조립','핵심 가동','완공'];
export function megaTotalCost(kind:MegaKind){const m=megastructures.find(d=>d.key===kind)!;return{credits:m.cost*6,alloy:m.alloy*6,science:m.science*3};}
export function megaRepairCost(kind:MegaKind){const c=megaTotalCost(kind);return{credits:c.credits/2,alloy:c.alloy/2,science:c.science/2};}
export function megaBonus(s:State,key:'range'|'build'|'power'|'defense',system?:number){return (s.megastructures||[]).filter(m=>megaOperational(s,m)&&(key!=='build'||m.system===system)).reduce((n,m)=>n+Number((megastructures.find(x=>x.key===m.kind) as unknown as Record<string,unknown>)?.[key]||0),0);}
export function megaYield(s:State){const y={credits:0,alloy:0,science:0,influence:0};for(const m of s.megastructures||[])if(megaOperational(s,m)){const def=megastructures.find(x=>x.key===m.kind)! as unknown as Record<string,number>;y.credits+=def.credits||0;y.alloy+=def.alloyYield||0;y.science+=def.scienceYield||0;y.influence+=def.influence||0;}return y;}
export function ensureMegastructures(s:State){const {systems}=galaxyOf(s);
 if(s.megaVersion===1)return;
 const result:MegaRecord[]=[],used=new Set<number>();let next=Math.max(1,s.nextMega||1);
 const add=(items:MegaRecord[],realm:string,name:string,color:string)=>{for(const item of items){if(!megastructures.some(d=>d.key===item.kind)||!systems[item.system])continue;const m={...item};if(!Number.isInteger(m.id)||m.id<1||used.has(m.id))m.id=next++;used.add(m.id);next=Math.max(next,m.id+1);m.ownerRealm??=realm;m.builderRealm??=realm;m.builderName??=name;m.builderColor??=color;m.condition??='active';m.revision??=1;result.push(m);}};
 add(s.megastructures||[],s.activeRealm||'player',s.name,realmColor(s,0));
 for(const [realm,value] of Object.entries(s.realmStates||{})){const legacy=value as typeof value&{megastructures?:MegaRecord[];nextMega?:number};add(legacy.megastructures||[],realm,value.name,s.realmColors?.[realm]||'#b5cadc');delete legacy.megastructures;delete legacy.nextMega;}
 s.megastructures=result;s.nextMega=next;s.megaVersion=1;
}
export function megaOwnerIndex(s:State,m:MegaRecord){return megaOwner(s,m)===s.activeRealm?0:s.factions.findIndex(f=>f.id===megaOwner(s,m))+1;}
export function megaOwnerName(s:State,m:MegaRecord){return megaOwner(s,m)===s.activeRealm?s.name:s.factions.find(f=>f.id===megaOwner(s,m))?.name||m.builderName||'독립 거점';}
export function megaColour(s:State,m:MegaRecord){return m.condition==='destroyed'?'#b77777':s.realmColors?.[megaOwner(s,m)]||m.builderColor||'#eacb74';}
export function megaPosition(m:MegaRecord,s?:State){const {systems}=galaxyOf(s);const st=systems[m.system];return{x:st.x+26,y:st.y-25};}
export function megaAssaultQuote(s:State,m:MegaRecord){const {planets}=galaxyOf(s);
 const owner=megaOwner(s,m),profile=owner===s.activeRealm?s:s.realmStates[owner],faction=s.factions.find(f=>f.id===owner),def=megastructures.find(d=>d.key===m.kind)!;
 const proxy=profile?{...s,...profile,activeRealm:owner,worlds:s.worlds.map(w=>({...w,owner:(w.owner===0?s.activeRealm:s.factions[w.owner-1]?.id)===owner?0:-1}))}:null;
 const defenders=proxy?proxy.fleets.filter(f=>planets[f.planet].system===m.system&&!f.dispatch&&!(proxy.journey&&proxy.activeFleet===f.id)).reduce((n,f)=>n+fleetStats(proxy,f).power*Math.min(1,f.hp/fleetStats(proxy,f).hp)*.5,0):0;
 const guard=(Math.sqrt(def.cost)*1.2+def.alloy*.012+defenders)*(m.condition==='damaged'?.5:1)*(faction?.gov===9?1.2:1);
 const fleet=shipStats(s),attack=Math.max(0,fleet.power*Math.min(1,s.hp/fleet.hp)),chance=Math.max(.05,Math.min(.95,attack/Math.max(1,attack+guard)));
 return {attack:Math.round(attack),defense:Math.round(guard),chance,destruction:MEGA_DESTRUCTION_CHANCE,cost:{credits:1500,alloy:100},cooldown:Math.max(0,(m.lastAttackDay??-100)+3-s.day)};
}
export function megaAction(s:State,a:Action,now:number){const {systems,planets}=galaxyOf(s);
 if(!['megaBuild','megaUpgrade','megaAttack','megaRepair'].includes(a.type))return false;
 ensureMegastructures(s);
 if(a.type==='megaBuild'||a.type==='megaUpgrade'){
  if(s.race===14)throw Error('우주해적은 거대구조물을 건설할 수 없습니다.');
  if(!megaUnlocked(s))throw Error('은하 제국 수립과 모든 분야 연구 4단계가 필요합니다.');
 }
 if(a.type==='megaBuild'){
  const def=megastructures.find(m=>m.key===a.key),system=a.target!;
  if(!def||!systems[system])throw Error('거대구조물과 성계를 선택하세요.');
  if(!s.worlds.slice(system*3,system*3+3).every(w=>w.owner===0))throw Error('성계의 행성 3곳을 모두 지배해야 합니다.');
  if(s.megastructures.some(m=>megaOwner(s,m)===s.activeRealm&&m.kind===def.key&&m.condition!=='destroyed'))throw Error('같은 종류의 거대구조물을 이미 보유하고 있습니다.');
  if(s.megastructures.some(m=>m.system===system&&m.condition!=='destroyed'))throw Error('한 성계에는 거대구조물 하나만 건설할 수 있습니다.');
  spend(s,{credits:def.cost,alloy:def.alloy,science:def.science});
  s.megastructures.push({id:s.nextMega++,kind:def.key,system,stage:0,startedDay:s.day,doneDay:s.day+def.days,ownerRealm:s.activeRealm,builderRealm:s.activeRealm,builderName:s.multiplayer?.players[s.activeRealm]?.name||s.admiral.name,builderColor:realmColor(s,0),condition:'active',revision:1});
  s.paused=false;if(!s.multiplayer)s.lastAt=now;note(s,`${def.name} 건설 기지 착공 · ${systems[system].name}.`,'colony');return true;
 }
 const m=s.megastructures.find(m=>m.id===a.target);if(!m)throw Error('거대구조물을 선택하세요.');
 const def=megastructures.find(d=>d.key===m.kind)!;
 if(m.condition==='destroyed')throw Error('완전히 파괴된 거대구조물은 사용할 수 없습니다.');
 if(a.type==='megaUpgrade'){
  if(megaOwner(s,m)!==s.activeRealm)throw Error('자국 거대구조물만 관리할 수 있습니다.');
  if(m.stage>=3||m.doneDay!==null)throw Error('진행 가능한 다음 단계가 없습니다.');
  if(!s.worlds.slice(m.system*3,m.system*3+3).every(w=>w.owner===0))throw Error('성계 지배권을 되찾아야 합니다.');
  spend(s,{credits:def.cost*(m.stage+1),alloy:def.alloy*(m.stage+1),science:def.science});m.startedDay=s.day;m.doneDay=s.day+def.days*(m.stage+1);m.revision=(m.revision??1)+1;s.paused=false;if(!s.multiplayer)s.lastAt=now;note(s,`${def.name} ${m.stage+1}단계 공사 시작.`,'colony');return true;
 }
 if(m.stage!==3)throw Error('완공된 거대구조물을 선택하세요.');
 if(a.amount!==undefined&&a.amount!==(m.revision??1)||s.multiplayer&&a.amount===undefined)throw Error('거대구조물 상태가 변경되었습니다. 최신 소유권을 확인하세요.');
 if(a.type==='megaRepair'){
  if(megaOwner(s,m)!==s.activeRealm)throw Error('자국 거대구조물만 관리할 수 있습니다.');
  if(m.condition!=='damaged')throw Error('수리가 필요한 거대구조물이 아닙니다.');
  if(!megaUnlocked(s))throw Error('은하 제국 수립과 모든 분야 연구 4단계가 필요합니다.');
  spend(s,megaRepairCost(m.kind));m.condition='active';m.revision=(m.revision??1)+1;note(s,`${def.name} 수리 완료 · 가동 재개.`,'colony');return true;
 }
 if(megaOwner(s,m)===s.activeRealm)throw Error('자국 거대구조물을 공격할 수 없습니다.');
 const team=s.multiplayer?.players[s.activeRealm]?.team,other=s.multiplayer?.players[megaOwner(s,m)]?.team;
 if(team&&team===other)throw Error('같은 진영의 거대구조물을 공격할 수 없습니다.');
 needLocal(s);if(planets[s.planet].system!==m.system)throw Error('거대구조물이 있는 성계로 먼저 이동하세요.');
 const fleet=activeFleet(s);if(fleet.dispatch||s.expedition?.fleet===fleet.id||s.shipyard.some(o=>o.fleet===fleet.id))throw Error('임무·건조가 끝난 함대로 공격하세요.');
 if(s.hp<shipStats(s).hp*.3)throw Error('공격 전 함대를 수리하세요.');
 const q=megaAssaultQuote(s,m);if(q.cooldown)throw Error('거대구조물의 교전 정리 후 다시 공격하세요.');
 spend(s,q.cost);recordAttack(s,megaOwnerIndex(s,m));m.lastAttackDay=s.day;m.revision=(m.revision??1)+1;
 const previous=megaOwner(s,m),destroyed=rng(s)<MEGA_DESTRUCTION_CHANCE,won=!destroyed&&rng(s)<q.chance;
 if(destroyed){m.condition='destroyed';m.doneDay=null;}
 else if(won){m.ownerRealm=s.activeRealm;m.condition='damaged';}
 const loss=Math.round(shipStats(s).hp*(won?.06:destroyed?.12:.2));s.hp=Math.max(1,s.hp-loss);syncActive(s);
 const result=destroyed?'완전 파괴 · 양측 사용 불가':won?'점령 성공 · 수리 전 사용 불가':'점령 실패 · 기존 소유권 유지';
 const text=`${def.name}: ${result}.`;note(s,text,won?'success':'danger');const defender=s.realmStates[previous];if(defender){defender.log.unshift({day:s.day,text,kind:'danger'});defender.log=defender.log.slice(0,70);}
 s.battle={id:s.nextEvent++,enemy:def.name,lines:[text,`점령 확률 ${Math.round(q.chance*(1-q.destruction)*100)}% · 완전 파괴 확률 7.5%`],victory:won,day:s.day};return true;
}
