import type {Game} from './game.ts';
import {warMissionNames,type GrandStrategy} from './grand-strategy-state.ts';
import {strategyRelation,strategyWar} from './grand-strategy-effects.ts';
import {alliesOf} from './strategy-wars.ts';

type Mission=NonNullable<GrandStrategy['warMissions']>[number];
type Offer=Pick<Mission,'id'|'kind'|'war'|'enemy'|'port'|'goal'|'reward'>;
const terms={supply:{goal:30,reward:40000},runner:{goal:20,reward:70000},escort:{goal:1,reward:50000}};
// Work that the current wars of the player's nation call for. Derived from the save, never stored until accepted.
export function warMissionOffers(s:Pick<Game,'visited'>,g:GrandStrategy):Offer[]{
 const own=g.commission.nation,seen=new Set(s.visited),taken=new Set((g.warMissions??[]).map(m=>m.id));
 return g.wars.filter(w=>w.a===own||w.b===own).flatMap(w=>{
  const enemy=w.a===own?w.b:w.a,make=(kind:keyof typeof warMissionNames,port:number|null):Offer=>({id:`${kind}:${w.id}`,kind,war:w.id,enemy,port,...terms[kind]});
  const allies=alliesOf(g,own).filter(id=>strategyWar(g,id,enemy)),ours=Object.values(g.territories).filter(t=>(t.owner===own||allies.includes(t.owner))&&!t.controller&&t.unrest<90);
  // Ports the captain already knows come first, then the ones in the greatest need.
  const pick=(list:typeof ours)=>[...list].sort((x,y)=>Number(seen.has(y.port))-Number(seen.has(x.port))||x.supply-y.supply)[0];
  const cut=pick(ours.filter(t=>t.blockade===enemy)),short=pick(ours.filter(t=>!t.blockade&&t.supply<70));
  return [...(short?[make('supply',short.port)]:[]),...(cut?[make('runner',cut.port)]:[]),make('escort',null)];
 }).filter(o=>!taken.has(o.id));
}
export function acceptWarMission(s:Game,g:GrandStrategy,id:string){
 const offer=warMissionOffers(s,g).find(o=>o.id===id);if(!offer)throw Error('전시 임무의 조건이 바뀌었습니다. 목록을 다시 확인하세요.');
 const open=(g.warMissions??[]).filter(m=>!m.claimed&&m.expires>g.month);if(open.length>=6)throw Error('진행 중인 국가 임무를 먼저 완료하세요.');
 g.warMissions=[...open,{...offer,nation:g.commission.nation,progress:0,bought:0,expires:g.month+12,claimed:false}];
}
export function claimWarMission(s:Game,g:GrandStrategy,id:string){
 const m=g.warMissions?.find(m=>m.id===id),own=g.nations.find(n=>n.id===g.commission.nation)!;
 if(!m||m.nation!==own.id||m.claimed||m.expires<=g.month||m.progress<m.goal)throw Error('국가 임무의 목표·기한·보상 수령 여부를 확인하세요.');
 if(own.treasury<m.reward)throw Error('국고가 부족합니다.');
 own.treasury-=m.reward;m.claimed=true;s.gold=Math.min(9e12,s.gold+m.reward);s.fame=Math.min(1e9,s.fame+150);s.royalMerit=Math.min(1e9,s.royalMerit+150);
}
// Why a trading company between two ports may have to wait. A warning only: founding stays allowed.
export function routeDanger(g:GrandStrategy,from:number,to:number){
 const own=g.commission.nation,places=[g.territories[from],g.territories[to]].filter(Boolean),owners=[...new Set(places.map(t=>t.owner))];
 return {
  blockade:places.filter(t=>t.blockade||t.controller).map(t=>t.port),
  war:owners.filter(id=>g.wars.some(w=>w.a===id||w.b===id)),
  tense:owners.filter(id=>id!==own&&!strategyWar(g,own,id)&&(strategyRelation(g,own,id)?.value??0)<=-30)
 };
}
