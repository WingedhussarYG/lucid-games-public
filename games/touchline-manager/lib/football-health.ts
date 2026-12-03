import {selectionHealthy} from './injury-status';
import {eventPool} from './national-eligibility';
import type {Game,Match} from './game';
import {matchPlayers,role} from './game';
import {validateSub} from './registration';
import {healthCandidate,healthState,commitHealth,mirrorHealth} from './health-adapter';
import {recordLoad,absoluteDay} from './health';

export function matchHealth(g:Game,m:Match,context=g){
 m.healthEvents=[...(m.healthEvents||[])];m.homeXI=[...m.homeXI];m.awayXI=[...m.awayXI];m.off=[...m.off];
 const map=matchPlayers(g).byId;
 for(const key of ['homeXI','awayXI'] as const){const team=key==='homeXI'?m.home:m.away,own=team===g.teamId;
  for(const id of [...m[key]]){const p=map.get(id);if(!p||m.healthEvents.some(r=>r.athlete===id))continue;
   const r=healthCandidate(context,p,`${m.home}:${m.away}:${g.day}:${m.minute}`,1/60,.012);if(!r)continue;m.healthEvents.push(r);
   const national=context.career?.national,competition=context.world?.competitions[national?.fixtures[national.index]?.competition||''];
   const pool=(team.startsWith('NT:')?eventPool(g.players,competition):g.players).filter(q=>(team.startsWith('NT:')?q.nation===team.slice(3):q.teamId===team)&&selectionHealthy(g,q)&&!m[key].includes(q.id)&&!m.off.includes(q.id)&&(!own||!m.bench||m.bench.includes(q.id))&&(!own||!team.startsWith('NT:')||!!context.career?.national?.squad.includes(q.id))).sort((a,b)=>Number(role(b.pos)===role(p.pos))-Number(role(a.pos)===role(p.pos))||b.rating-a.rating);
   let replacement:string|undefined;
   if(own){for(const q of pool){try{const windows=validateSub({...g,match:m},id,q.id);m.subWindows=windows;replacement=q.id;m.subs++;break;}catch{}}}
   else if(m.off.filter(id=>{const p=map.get(id);return p&&(team.startsWith('NT:')?p.nation===team.slice(3):p.teamId===team);}).length<5)replacement=pool.find(q=>role(p.pos)!=='GK'||role(q.pos)==='GK')?.id;
   m[key]=replacement?m[key].map(x=>x===id?replacement!:x):m[key].filter(x=>x!==id);m.off.push(id);
   m.events.unshift({minute:m.minute,kind:'sub',text:replacement?`${p.name} 부상 이탈 · ${map.get(replacement)?.name} 교체 투입`:`${p.name} 부상 이탈 · 교체 한도 소진`,side:key==='homeXI'?'h':'a'});
   if(m[key].length<7){m.finished=true;if(key==='homeXI')m.ag=Math.max(m.ag,m.hg+3);else m.hg=Math.max(m.hg,m.ag+3);return;}
  }
 }
}
export function commitFootballHealth(g:Game,m:Match){commitHealth(g,m.healthEvents||[]);const state=healthState(g);for(const [id,minutes]of Object.entries(m.minutes||{})){recordLoad(state,id,absoluteDay(g.day),minutes/60,`${m.home}:${m.away}:${g.day}:final`);const p=matchPlayers(g).byId.get(id);if(p)mirrorHealth(g,p);}}
