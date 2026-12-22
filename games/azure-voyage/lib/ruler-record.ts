import {schema,restartGame,type Game} from './game.ts';
import {createGrandStrategy,strategicEvent} from './grand-strategy.ts';
import {canRule,strategyRoleNames,type GrandStrategy} from './grand-strategy-state.ts';
import type {PlayRecord} from './access-policy.ts';

// A sandbox row holds the ordinary sandbox state and, optionally, one separate "ruler" game under
// `rulerRecord`. The two never share progress: each has its own state, receipts and action revision.
type Raw=Record<string,any>;
export type RulerSummary={nation:string;month:number;day:number};

export function splitSave(raw:Raw):{main:Raw;ruler:Raw|null}{
 const {rulerRecord,...main}=raw;
 return {main,ruler:rulerRecord&&typeof rulerRecord==='object'&&!Array.isArray(rulerRecord)?rulerRecord:null};
}
export const joinSave=(main:Raw,ruler:Raw|null):Raw=>ruler?{...main,rulerRecord:ruler}:main;
export function rulerSummary(ruler:Raw|null):RulerSummary|null{
 const g=ruler?.grandStrategy;
 return typeof g?.ruler==='string'?{nation:g.ruler,month:Number(g.month)||0,day:Number(ruler!.day)||1}:null;
}
// Existing nations that hold at least one port. Regional polities without an AI court are not offered.
export const rulerNations=(g:GrandStrategy)=>{
 const held=new Set(Object.values(g.territories).map(t=>t.owner));
 return g.nations.filter(n=>n.active&&held.has(n.id)).map(n=>n.id);
};
export function startRuler(nation:unknown,now=Date.now()):Game{
 const s=restartGame(true,now),g=createGrandStrategy(s,now);
 if(typeof nation!=='string'||!rulerNations(g).includes(nation))throw Error('통치할 국가를 선택하세요.');
 g.ruler=nation;g.commission={nation,role:'sovereign',port:null};
 strategicEvent(g,`${nation} · ${strategyRoleNames.sovereign} 임명.`);
 s.grandStrategy=g;s.log=['새 국가 통치 기록을 시작했습니다. 제독을 선택하세요.'];
 return schema.parse(s);
}
const unlawful=(g:GrandStrategy)=>g.commission.role==='sovereign'&&!canRule(g,g.commission.nation);

// Restore and import: refuse data that carries authority its record cannot hold.
export function assertRule(state:Game,record:PlayRecord,nation?:string){
 const g=state.grandStrategy;
 if(record==='main'){
  if(g?.ruler)throw Error('국가 통치 기록의 백업은 국가 통치 기록에서만 복원할 수 있습니다.');
 }else if(!g?.ruler||!state.sandbox||!rulerNations(createGrandStrategy(state,0)).includes(g.ruler)||nation!==undefined&&g.ruler!==nation)
  throw Error('같은 국가로 시작한 국가 통치 기록의 백업을 선택하세요.');
 if(g&&unlawful(g))throw Error('이 기록에서는 해당 국가를 통치할 수 없습니다.');
}
// Load: a row edited outside the game still opens, but without the authority it does not own.
export function confineRule(state:Game,record:PlayRecord):Game{
 const g=state.grandStrategy;if(!g)return state;
 if(record==='main')delete g.ruler;
 if(unlawful(g))g.commission={nation:g.commission.nation,role:'minister',port:null};
 if(g.previous?.role==='sovereign'&&!canRule(g,g.previous.nation))g.previous=null;
 return state;
}
