import {strategyCosts} from './strategy-costs.ts';
import {isProtectedAssaultPort,ports} from './world.ts';
import {ministers,leads,playerRules,type GrandStrategy,type StrategicNation} from './grand-strategy-state.ts';
import {strategyRelation,strategyWar} from './grand-strategy-effects.ts';
import {clamp,strategyHash,strategicEvent,MAX_WARS,relationFor,nationById,warsOf,alliesOf,warForce,beginStrategyWar,endStrategyWar,joinWar,refuseWar,wouldJoin,propose,type War} from './strategy-wars.ts';

// The other nations' monthly politics. Every roll comes from the save's seed and month, and each
// step touches a fixed number of nations, so one settlement stays small and repeatable.
const pace={
 calm:{actors:1,wars:2,hostile:-45,war:50,step:12,pact:50},
 normal:{actors:3,wars:4,hostile:-34,war:75,step:16,pact:18},
 stormy:{actors:5,wars:6,hostile:-28,war:90,step:22,pact:32}
};
export const strategyPace=(g:GrandStrategy)=>pace[g.intensity??'normal'];
// Courts fight pirates but sign nothing with them, unless the player serves them.
const PIRATES='해적';
const outlaws=(g:GrandStrategy,a:string,b:string)=>g.commission.nation!==PIRATES&&(a===PIRATES||b===PIRATES);
const holdings=(g:GrandStrategy)=>{const map=new Map<string,{ports:number;regions:Set<string>}>();for(const t of Object.values(g.territories)){const h=map.get(t.owner)??{ports:0,regions:new Set<string>()};h.ports++;h.regions.add(t.region);map.set(t.owner,h);}return map;};
type Holdings=ReturnType<typeof holdings>;

export function desiredForce(g:GrandStrategy,nation:string,owned:number){
 const threatened=g.relations.some(r=>(r.a===nation||r.b===nation)&&r.value<=-40);
 return clamp(30+Math.sqrt(owned)*5+(warsOf(g,nation).length?25:threatened?12:0),20,90);
}
export function tradePartners(g:GrandStrategy){
 const map=new Map<string,number>();
 for(const r of g.relations)if((r.treaty==='trade'||r.treaty==='alliance')&&!strategyWar(g,r.a,r.b))for(const n of [r.a,r.b])map.set(n,(map.get(n)??0)+1);
 return map;
}
// Treaty partners move goods from a well supplied port to a short one. Blockades and occupation cut it.
export function worldTrade(g:GrandStrategy){
 const open=new Map<string,GrandStrategy['territories'][string][]>();
 for(const t of Object.values(g.territories))if(!t.blockade&&!t.controller&&t.unrest<90){const list=open.get(t.owner)??[];list.push(t);open.set(t.owner,list);}
 const pairs=g.relations.map((r,i)=>({r,order:strategyHash(g.seed+g.month*17+i*41)})).filter(({r})=>(r.treaty==='trade'||r.treaty==='alliance')&&!strategyWar(g,r.a,r.b)).sort((x,y)=>x.order-y.order).slice(0,8);
 g.flows=[];
 for(const {r} of pairs){
  const a=open.get(r.a),b=open.get(r.b);if(!a||!b)continue;
  const most=(list:typeof a)=>list.reduce((x,t)=>t.supply>x.supply?t:x),least=(list:typeof a)=>list.reduce((x,t)=>t.supply<x.supply?t:x);
  const out=most(a).supply-least(b).supply,back=most(b).supply-least(a).supply,[from,to]=out>=back?[most(a),least(b)]:[most(b),least(a)];
  const qty=Math.min(8,Math.floor((from.supply-to.supply)/2));if(qty<1)continue;
  from.supply-=qty;to.supply+=qty;g.flows.push({from:from.port,to:to.port,qty});
  for(const id of [r.a,r.b]){const n=nationById(g,id)!;n.treasury=Math.min(9e12,n.treasury+qty*30000);n.tradeIncome=Math.min(9e12,n.tradeIncome+qty*30000);}
 }
}

// The peace two tired courts sign. One occupied port at most, never a nation's last ones.
function courtPeace(g:GrandStrategy,war:War){
 const winner=war.score>=0?war.a:war.b,loser=winner===war.a?war.b:war.a,score=Math.abs(war.score);
 if(score>=60){
  const theirs=Object.values(g.territories).filter(t=>t.owner===loser),claim=theirs.find(t=>t.controller===winner&&!isProtectedAssaultPort(t.port));
  if(claim&&theirs.length>2&&!(winner===PIRATES&&outlaws(g,winner,loser)))return endStrategyWar(g,war,winner,'cession',claim.port);
 }
 endStrategyWar(g,war,winner,score<30?'white':nationById(g,loser)!.treasury>=6e6&&(g.month+g.nations.length+war.started)%3?'reparations':outlaws(g,winner,loser)?'white':'trade');
}
export function settleWars(g:GrandStrategy){
 for(const war of [...g.wars]){
  if(!g.wars.includes(war))continue;
  const a=nationById(g,war.a)!,b=nationById(g,war.b)!,target=war.target===null?undefined:g.territories[war.target];
  const force=(warForce(g,a)-warForce(g,b))/9,luck=strategyHash(g.seed+g.month*131+(war.target??0)+war.started*17)%13-6;
  war.score=clamp(war.score+force+luck,-100,100);
  if(target&&target.owner===b.id&&!target.blockade&&a.navy>b.navy+8)target.blockade=a.id;
  if(target&&target.owner===b.id&&war.score>=25&&!target.controller&&target.unrest<60){target.controller=a.id;target.unrest=clamp(target.unrest+15);strategicEvent(g,`${ports[target.port].name} 군사 점령. 주권은 평화협정 전까지 유지됩니다.`,{kind:'occupation',a:a.id,b:b.id,port:target.port});}
  if(target&&war.score<0&&target.controller===a.id)target.controller=null;
  // Losses and weariness fall on both sides, more on the one that is losing.
  const losing=war.score>=0?b:a;
  for(const n of [a,b])if(n===losing||g.month%2===0){n.army=clamp(n.army-1,5);n.navy=clamp(n.navy-1,5);}
  const tired=(n:StrategicNation)=>2+(n===losing?1:0)+(n.treasury<3e6?2:0)+(n.stability<40?1:0);
  war.wearyA=clamp((war.wearyA??0)+tired(a));war.wearyB=clamp((war.wearyB??0)+tired(b));
  // A ruling player signs peace in person, also while serving elsewhere. Every other court decides for itself.
  if(playerRules(g,war.a)||playerRules(g,war.b)||g.month-war.started<6)continue;
  const worn=Math.max(war.wearyA,war.wearyB),chance=Math.abs(war.score)>=80?60:worn>=75?45:worn>=55?14:0;
  if(strategyHash(g.seed+g.month*211+war.started*23+g.nations.indexOf(a))%100<chance)courtPeace(g,war);
 }
}

// What two nations would like of each other. Interests turn slowly, so rivals and friends change over the years.
function interest(g:GrandStrategy,a:StrategicNation,b:StrategicNation,held:Holdings){
 const i=g.nations.indexOf(a),j=g.nations.indexOf(b),pair=Math.min(i,j)*97+Math.max(i,j),era=Math.floor((g.month+strategyHash(pair+g.seed)%36)/36);
 let value=strategyHash(g.seed+pair*31+era*7919)%131-65;
 const mine=held.get(a.id)!,theirs=held.get(b.id)!,near=[...mine.regions].some(r=>theirs.regions.has(r));
 const foes=(id:string)=>new Set(g.relations.filter(r=>(r.a===id||r.b===id)&&r.value<=-40).map(r=>r.a===id?r.b:r.a).filter(id=>id!==PIRATES)),ours=foes(a.id),other=foes(b.id);
 const shared=[...ours].filter(id=>other.has(id)).length;value+=Math.min(40,shared*15);
 value-=alliesOf(g,b.id).some(id=>strategyWar(g,a.id,id))?35:0;
 if(near)value-=12+(b.army+b.navy>(a.army+a.navy)*1.4||theirs.ports>mine.ports*2?12:0);
 const treaty=strategyRelation(g,a.id,b.id)?.treaty;value+=treaty==='alliance'?20:treaty==='trade'?10:0;
 if(a.policy==='protection')value-=8;if(a.policy==='commerce')value+=8;
 return {value:clamp(value,-100,100),near,bond:near||shared>0};
}
function objective(g:GrandStrategy,owner:string,regions:Set<string>,salt:number){
 const list=Object.values(g.territories).filter(t=>t.owner===owner&&!t.controller&&regions.has(t.region)&&!isProtectedAssaultPort(t.port));
 return list.length?list[salt%list.length]:undefined;
}
function sign(g:GrandStrategy,a:string,b:string,treaty:'trade'|'alliance'){
 const r=relationFor(g,a,b);r.treaty=treaty;
 strategicEvent(g,treaty==='alliance'?`${a} · ${b} 방위 동맹 체결.`:`${a} · ${b} 무역 협정 체결.`,{kind:treaty,a,b});
}
// One nation, one decision. Returns true when something happened that others can see.
function act(g:GrandStrategy,a:StrategicNation,b:StrategicNation,near:boolean,bond:boolean,held:Holdings,salt:number){
 const rules=strategyPace(g),r=relationFor(g,a.id,b.id),truce=r.truceUntil>g.month,court=!ministers(g,a.id);
 if(court&&!truce&&r.treaty!=='none'&&!leads(g,b.id)&&r.value<(r.treaty==='alliance'?25:r.treaty==='trade'?5:-10)){r.treaty='none';strategicEvent(g,`${a.id} · ${b.id} 협정 파기.`,{kind:'break',a:a.id,b:b.id});return true;}
 const offer=(treaty:'trade'|'alliance')=>{
  if(!ministers(g,b.id)){a.treasury-=strategyCosts.treaty;sign(g,a.id,b.id,treaty);return true;}
  if((r.asked??0)>g.month||!propose(g,a.id,b.id,treaty))return false;
  r.asked=g.month+12;return true;
 };
 // The player's court hears offers earlier and more often than two foreign courts settle theirs.
 const hears=ministers(g,b.id),willing=(hears||salt%100<rules.pact)&&!outlaws(g,a.id,b.id);
 const treaties=(id:string)=>g.relations.filter(x=>(x.a===id||x.b===id)&&x.treaty==='trade').length;
 // An alliance needs a shared region or a shared enemy. Trade reaches any distance.
 if(court&&willing&&bond&&a.treasury>=6e6&&r.value>=(hears?45:60)&&r.treaty!=='alliance'&&Math.max(alliesOf(g,a.id).length,alliesOf(g,b.id).length)<2)return offer('alliance');
 if(court&&willing&&a.treasury>=6e6&&r.value>=(hears?28:40)&&(r.treaty==='none'||r.treaty==='access')&&Math.max(treaties(a.id),treaties(b.id))<4)return offer('trade');
 if(!near||truce||g.wars.length>=MAX_WARS||!!strategyWar(g,a.id,b.id)||a.overlord||r.value>rules.hostile||r.treaty==='alliance'||g.wars.filter(w=>!w.joined).length>=rules.wars||warsOf(g,a.id).length||warsOf(g,b.id).length>1||a.treasury<8e6||a.stability<40||held.get(b.id)!.ports<=2)return false;
 // A new war on the player's nation waits until the last one is over.
 if(b.id===g.commission.nation&&warsOf(g,b.id).length)return false;
 const help=(id:string)=>alliesOf(g,id).reduce((sum,x)=>sum+(warsOf(g,x).length?0:.4*warForce(g,nationById(g,x)!)),0);
 if(warForce(g,a)<.8*(warForce(g,b)+help(b.id))||(salt>>>8)%100>=rules.war)return false;
 const goal=objective(g,b.id,held.get(a.id)!.regions,salt);if(!goal)return false;
 beginStrategyWar(g,a.id,b.id,goal.port);return true;
}
export function worldDiplomacy(g:GrandStrategy){
 const held=holdings(g),rules=strategyPace(g),salt=(n:number)=>strategyHash(g.seed+g.month*389+n*53);
 const present=(n:StrategicNation)=>!n.overlord&&held.has(n.id);
 const actors=g.nations.filter(n=>n.active&&present(n)&&!playerRules(g,n.id)).map((n,i)=>({n,order:salt(i)})).sort((x,y)=>x.order-y.order).slice(0,rules.actors+salt(997)%2);
 // A ruler record keeps its nation out of play while its ruler serves elsewhere.
 const partners=g.nations.filter(n=>present(n)&&(n.active||n.id===g.commission.nation)&&(!playerRules(g,n.id)||n.id===g.commission.nation));
 for(const {n:a} of actors){
  const agenda=partners.filter(b=>b!==a&&!strategyWar(g,a.id,b.id)).map(b=>{const want=interest(g,a,b,held),i=g.nations.indexOf(b);return {b,...want,weight:Math.abs(want.value)/2+(want.near?25:0)+(ministers(g,b.id)?25:0)+salt(i+a.id.length*61)%50};}).sort((x,y)=>y.weight-x.weight).slice(0,4);
  for(const {b,value} of agenda){
   const r=relationFor(g,a.id,b.id),before=r.value;r.value=clamp(before+clamp(value-before,-rules.step,rules.step),-100,100);
   if(before>-45&&r.value<=-45)strategicEvent(g,`${a.id} · ${b.id} 긴장 고조.`,{kind:'tension',a:a.id,b:b.id});
  }
  agenda.some(({b,near,bond},i)=>act(g,a,b,near,bond,held,salt(i*7+g.nations.indexOf(a)*13)));
 }
}

// Offers wait for a minister or ruler. Below that office the court answers, and silence is a refusal.
function acceptProposal(g:GrandStrategy,p:NonNullable<GrandStrategy['proposals']>[number]){
 if(p.kind==='join'){const war=g.wars.find(w=>w.id===p.war);return !!war&&joinWar(g,p.to,war);}
 const from=nationById(g,p.from)!,to=nationById(g,p.to)!;
 if(strategyWar(g,p.from,p.to)||from.overlord||to.overlord||relationFor(g,p.from,p.to).value<20)return false;
 from.treasury=Math.max(0,from.treasury-strategyCosts.treaty);sign(g,p.from,p.to,p.kind);return true;
}
function declineProposal(g:GrandStrategy,p:NonNullable<GrandStrategy['proposals']>[number]){
 if(p.kind==='join'){if(g.wars.some(w=>w.id===p.war))refuseWar(g,p.to,p.from);return;}
 const r=relationFor(g,p.from,p.to);r.value=clamp(r.value-5,-100,100);
}
export function answerProposal(g:GrandStrategy,id:string,accept:boolean){
 const p=g.proposals?.find(p=>p.id===id&&p.to===g.commission.nation);
 if(!p||p.expires<=g.month)throw Error('이미 끝난 제안입니다.');
 if(accept&&!acceptProposal(g,p))throw Error('정세가 바뀌어 이 제안을 받아들일 수 없습니다.');
 if(!accept)declineProposal(g,p);
 g.proposals=g.proposals!.filter(x=>x!==p);
}
export function settleProposals(g:GrandStrategy){
 for(const p of [...g.proposals??[]]){
  const own=p.to===g.commission.nation,war=p.kind==='join'?g.wars.find(w=>w.id===p.war):undefined;
  const over=!own||p.kind==='join'&&!war||p.kind!=='join'&&!!strategyWar(g,p.from,p.to);
  if(!over&&ministers(g,p.to)&&p.expires>g.month)continue;
  g.proposals=g.proposals!.filter(x=>x!==p);if(over)continue;
  const agreed=!ministers(g,p.to)&&(!war||wouldJoin(g,p.to,war));
  if(!agreed||!acceptProposal(g,p))declineProposal(g,p);
 }
}
