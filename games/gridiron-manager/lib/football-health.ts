import {selectionHealthy} from './injury-status';
import type {Game,Match,Player,Play} from './football-types';
import {healthCandidate,commitHealth,healthState} from './health-adapter';
import {absoluteDay,recordLoad,migrateInjury} from './health';
import {blankStats} from './football-common';
const pools=new WeakMap<Match,Player[]>();
export function snapHealth(g:Game,m:Match,kind:Play['kind'],offense:number,phase:Match['phase']){
 if(kind==='penalty')return;let pool=pools.get(m);if(!pool){pool=g.players.filter(p=>p.team===m.home||p.team===m.away);pools.set(m,pool);}const map=new Map(pool.map(p=>[p.id,p]));
 const defense=1-offense,special=phase==='kickoff'||['pat','punt','fieldgoal'].includes(kind),attack=[...m.lineups[offense]],defend=[...m.defenses[defense]];
 if(phase==='kickoff'){attack[5]=m.special[offense].returner;defend[10]=m.special[defense].k;}else if(special){attack[5]=kind==='punt'?m.special[offense].p:m.special[offense].k;if(kind==='punt')defend[10]=m.special[defense].returner;}
 for(const id of new Set([...attack,...defend])){
  if(m.injuries.includes(id))continue;const p=map.get(id);if(!p)continue;(m.box[id]??=blankStats()).snaps++;
  const r=healthCandidate(g,p,`${m.fixture}:snap:${m.sequence}`,1,.00055);if(!r)continue;(m.healthEvents??=[]).push(r);m.injuries.push(id);
  const team=p.team,eligible=pool.filter(q=>q.team===team&&!m.injuries.includes(q.id)&&selectionHealthy(g,q)&&q.status==='active').sort((a,b)=>Number(b.pos===p.pos)-Number(a.pos===p.pos)||b.rating-a.rating);
  for(const group of [...m.lineups,...m.defenses]){const i=group.indexOf(id);if(i<0)continue;const sub=eligible.find(q=>!group.includes(q.id));if(sub)group[i]=sub.id;else {m.finished=true;const side=team===m.home?0:1;m.score[1-side]=Math.max(m.score[1-side],m.score[side]+3);}}
  for(const unit of m.special)for(const key of ['k','p','returner'] as const)if(unit[key]===id)unit[key]=eligible[0]?.id||id;
  m.play.label+=` · ${p.name} 부상 교체`;
 }
}
export function commitSnapHealth(g:Game,m:Match){const state=healthState(g);for(const id of m.injuries)if(!m.healthEvents?.some(r=>r.athlete===id))migrateInjury(state,id,absoluteDay(g.day),absoluteDay(g.day)+14);commitHealth(g,[...(m.healthEvents||[]),...m.injuries.filter(id=>!m.healthEvents?.some(r=>r.athlete===id)).map(id=>state.records[id]).filter(Boolean)]);for(const [id,row]of Object.entries(m.box))if(row.snaps)recordLoad(state,id,absoluteDay(g.day),row.snaps/60,m.fixture);}
