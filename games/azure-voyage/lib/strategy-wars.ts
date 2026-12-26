import {strategyCosts,MAX_REPARATIONS} from './strategy-costs.ts';
import {isProtectedAssaultPort,protectedAssaultReason,ports} from './world.ts';
import {ministers,playerRules,strategyNewsKinds,strategyProposalNames,type GrandStrategy,type StrategicNation} from './grand-strategy-state.ts';
import {strategyRelation,strategyWar} from './grand-strategy-effects.ts';

// Shared steps of the national layer: relations, wars, allies and peace. No clock, no player state.
export type War=GrandStrategy['wars'][number];
type News={kind:typeof strategyNewsKinds[number];a?:string;b?:string;port?:number};
export const MAX_WARS=8;
export const clamp=(n:number,min=0,max=100)=>Math.max(min,Math.min(max,Math.round(n)));
export const strategyHash=(n:number)=>{n=Math.imul(n^n>>>16,0x45d9f3b);n=Math.imul(n^n>>>16,0x45d9f3b);return (n^n>>>16)>>>0;};
export function strategicEvent(g:GrandStrategy,text:string,news?:News){g.events.unshift({month:g.month,text,...news});g.events=g.events.slice(0,40);}
export function relationFor(g:GrandStrategy,a:string,b:string){let r=strategyRelation(g,a,b);if(!r){r={a,b,value:0,treaty:'none',truceUntil:0};g.relations.push(r);}return r;}
export const nationById=(g:GrandStrategy,id:string)=>g.nations.find(n=>n.id===id);
export const warsOf=(g:GrandStrategy,nation:string)=>g.wars.filter(w=>w.a===nation||w.b===nation);
export const alliesOf=(g:GrandStrategy,nation:string)=>g.relations.filter(r=>r.treaty==='alliance'&&(r.a===nation||r.b===nation)).map(r=>r.a===nation?r.b:r.a);
// Each further front takes a share of the same army and navy.
export function warForce(g:GrandStrategy,n:StrategicNation){return (n.army+n.navy)/(1+.35*Math.max(0,warsOf(g,n.id).length-1));}
export function militaryObjective(territories:GrandStrategy['territories'],owner:string,region?:string){
 const available=Object.values(territories).filter(t=>t.owner===owner&&!isProtectedAssaultPort(t.port));
 return available.find(t=>t.region===region)??available[0];
}
// Roll for one nation in one month, so repeated reads of the same save agree.
const roll=(g:GrandStrategy,nation:string,salt:number)=>strategyHash(g.seed+g.month*157+g.nations.findIndex(n=>n.id===nation)*89+salt)%100;

export function beginStrategyWar(g:GrandStrategy,a:string,b:string,port:number){
 if(isProtectedAssaultPort(port))throw Error(protectedAssaultReason);
 if(g.wars.length>=MAX_WARS||a===b||strategyWar(g,a,b))throw Error('현재 선전포고할 수 없습니다.');
 const attacker=nationById(g,a),defender=nationById(g,b),target=g.territories[port],r=relationFor(g,a,b);
 if(!attacker||!defender||!target||target.owner!==b||attacker.overlord||attacker.subject==='vassal'||r.truceUntil>g.month||r.treaty==='alliance')throw Error('휴전·동맹·종속 관계와 목표 영토를 확인하세요.');
 if(attacker.treasury<strategyCosts.war)throw Error('국고가 부족합니다.');attacker.treasury-=strategyCosts.war;r.value=-100;r.treaty='none';
 const war:War={id:`war-${g.month}-${a}-${b}`,a,b,started:g.month,score:0,target:port};
 g.wars.push(war);strategicEvent(g,`${a} · ${b} 전쟁 발발.`,{kind:'war',a,b,port});
 callAllies(g,war);
}
// Why an ally may stay out without breaking its word.
function neutral(g:GrandStrategy,ally:string,war:War){const r=strategyRelation(g,ally,war.a);return r?.treaty==='alliance'||(r?.truceUntil??0)>g.month;}
export function wouldJoin(g:GrandStrategy,ally:string,war:War){
 const n=nationById(g,ally);
 return !!n&&n.treasury>=2e6&&n.stability>=25&&warsOf(g,ally).length<2&&roll(g,ally,war.started*7+3)<((strategyRelation(g,ally,war.a)?.value??0)>=30?25:70);
}
// Allies of the attacked nation join as nations of their own, one step deep: their allies are not called.
function callAllies(g:GrandStrategy,war:War){
 for(const ally of alliesOf(g,war.b)){
  const n=nationById(g,ally);if(!n||n.overlord||ally===war.a||strategyWar(g,ally,war.a)||neutral(g,ally,war))continue;
  if(ministers(g,ally)){propose(g,war.b,ally,'join',war);continue;}
  if(playerRules(g,ally))continue;
  if(wouldJoin(g,ally,war)&&joinWar(g,ally,war))continue;
  refuseWar(g,ally,war.b);
 }
}
export function joinWar(g:GrandStrategy,ally:string,war:War){
 if(g.wars.length>=MAX_WARS||strategyWar(g,ally,war.a)||neutral(g,ally,war))return false;
 const enemy=relationFor(g,ally,war.a),friend=relationFor(g,ally,war.b);
 enemy.value=-100;enemy.treaty='none';friend.value=clamp(friend.value+10,-100,100);
 g.wars.push({id:`war-${g.month}-${ally}-${war.a}`,a:ally,b:war.a,started:g.month,score:0,target:militaryObjective(g.territories,war.a)?.port??null,joined:war.id});
 strategicEvent(g,`${ally} 참전: ${war.b} 지원, ${war.a} 상대.`,{kind:'join',a:ally,b:war.a});return true;
}
export function refuseWar(g:GrandStrategy,ally:string,friend:string){
 const r=relationFor(g,ally,friend);r.value=clamp(r.value-30,-100,100);if(r.value<40)r.treaty='none';
 strategicEvent(g,`${ally} 참전 거절: ${friend} 지원 요청.`,{kind:'refuse',a:ally,b:friend});
}
export function propose(g:GrandStrategy,from:string,to:string,kind:keyof typeof strategyProposalNames,war?:War){
 const list=g.proposals??=[];
 if(list.length>=6||list.some(p=>p.from===from&&p.to===to&&(p.kind===kind||kind!=='join'&&p.kind!=='join')))return false;
 list.push({id:`${kind}-${g.month}-${from}`,from,to,kind,month:g.month,expires:g.month+3,...(war?{war:war.id}:{})});
 strategicEvent(g,`${from} 제안 도착: ${strategyProposalNames[kind]}.`,{kind:'proposal',a:from,b:to});return true;
}

const termNames:Record<string,string>={white:'무조건 평화',access:'항구 사용권',trade:'무역 특권',reparations:'전쟁 배상금',cession:'영토 할양',protectorate:'보호국',tributary:'조공국',vassal:'속국'};
export function endStrategyWar(g:GrandStrategy,war:War,winner:string,terms:string,port?:number){
 if(terms==='cession'&&port!==undefined&&isProtectedAssaultPort(port))throw Error(protectedAssaultReason);
 const loser=war.a===winner?war.b:war.a,won=nationById(g,winner)!,lost=nationById(g,loser)!;
 const score=war.a===winner?war.score:-war.score,r=relationFor(g,winner,loser);
 if(terms!=='white'&&score<(terms==='cession'||terms==='vassal'?60:30))throw Error('이 평화 조건을 요구할 전쟁 점수가 부족합니다.');
 if(terms==='cession'){const t=g.territories[port??-1];if(!t||t.owner!==loser||t.controller!==winner)throw Error('직접 점령한 적국 영토만 할양받을 수 있습니다.');t.owner=winner;t.unrest=clamp(t.unrest+20);}
 else if(terms==='reparations'){const amount=Math.min(lost.treasury,MAX_REPARATIONS);lost.treasury-=amount;won.treasury=Math.min(9e12,won.treasury+amount);}
 else if(terms==='access'||terms==='trade')r.treaty=terms;
 else if(['protectorate','tributary','vassal'].includes(terms)){if(loser===g.commission.nation||lost.overlord||won.overlord)throw Error('이 국가에는 종속 관계를 설정할 수 없습니다.');lost.overlord=winner;lost.subject=terms as StrategicNation['subject'];}
 else if(terms!=='white')throw Error('평화 조건을 선택하세요.');
 g.wars=g.wars.filter(w=>w.id!==war.id);r.truceUntil=g.month+6;r.value=-20;
 for(const t of Object.values(g.territories)){if(t.owner===war.a&&t.controller===war.b||t.owner===war.b&&t.controller===war.a||terms==='cession'&&t.port===port&&t.controller===winner)t.controller=null;if(t.owner===war.a&&t.blockade===war.b||t.owner===war.b&&t.blockade===war.a||terms==='cession'&&t.port===port)t.blockade=null;}
 strategicEvent(g,`${winner} · ${loser} 평화협정 체결. 조건: ${termNames[terms]}.`,{kind:'peace',a:winner,b:loser});
 if(terms==='cession')strategicEvent(g,`${ports[port!].name} 영토 할양: ${loser} → ${winner}.`,{kind:'cession',a:winner,b:loser,port});
 // Nations that only came to help stop with the war they joined. A ruling player signs their own peace.
 for(const w of [...g.wars])if(w.joined===war.id&&!playerRules(g,w.a)&&!playerRules(g,w.b))endStrategyWar(g,w,w.a,'white');
}
