import {stepTowardMatch} from './career-calendar';
import {beginMatch,tickMatch,hash,type Game,type Match,type Tactics} from './game';
import {beginNational,tickNational,changeNational,prepareOwnerMatch} from './career';
export type MatchClock={running:boolean;speed:number;at:number;carry:number};
export type MatchCheckpoint={scope:'club'|'national';initial:Match;tactics:Tactics;attempts:number};
export type MatchCommand={scope:'club'|'national';action:'start'|'pause'|'resume'|'speed'|'instant'|'restart';speed?:number};
export const activeMatch=(g:Game,scope:'club'|'national')=>scope==='club'?g.match:g.career?.national?.match;
function replace(g:Game,scope:'club'|'national',match:Match):Game{return scope==='club'?{...g,match}:changeNational(g,n=>({...n,match}));}
function tick(g:Game,scope:'club'|'national'){const m=activeMatch(g,scope)!;g=replace(g,scope,{...m,half:false});return scope==='club'?tickMatch(g):tickNational(g);}
export function advanceRealtime(g:Game,now=Date.now()):Game{const scope=g.match?'club':'national',m=activeMatch(g,scope),clock=m?.clock;if(!m||m.finished||!clock?.running||now<=clock.at)return g;const elapsed=(now-clock.at)*clock.speed/1000+clock.carry;let out=g;for(let i=0;i<Math.min(121,Math.floor(elapsed))&&!activeMatch(out,scope)!.finished;i++)out=tick(out,scope);const next=activeMatch(out,scope)!;return replace(out,scope,{...next,half:false,clock:{...clock,at:now,carry:elapsed%1,running:!next.finished}});}
export function commandMatch(g:Game,command:MatchCommand,now=Date.now(),boundedCalendar=false):Game{const {scope,action}=command;if(!['club','national'].includes(scope)||!['start','pause','resume','speed','instant','restart'].includes(action))throw Error('경기 명령을 확인하세요.');if(command.speed!==undefined&&![1,2,4,8,16].includes(command.speed))throw Error('경기 속도를 확인하세요.');if(boundedCalendar&&(action==='start'||action==='instant')){
 const step=stepTowardMatch(g,scope);
 if(step)return {...step,updated:new Date(now).toISOString()};
}
g=advanceRealtime(g,now);let m=activeMatch(g,scope);if(!m){if(!['start','instant'].includes(action))throw Error('진행 중인 경기가 없습니다.');g=scope==='club'?beginMatch(g):beginNational(g);m=activeMatch(g,scope)!;g={...g,matchCheckpoint:{scope,initial:structuredClone(m),tactics:structuredClone(scope==='club'?g.tactics:g.career!.national!.tactics),attempts:0}};}
const old=m.clock||{running:false,speed:4,at:now,carry:0};if(action==='restart'){const c=g.matchCheckpoint;if(!c||c.scope!==scope)throw Error('업데이트 전에 시작한 경기는 재시작할 수 없습니다.');m={...structuredClone(c.initial),seed:hash(c.initial.seed+':'+(c.attempts+1)),clock:{...old,running:true,at:now,carry:0}};g={...g,matchCheckpoint:{...c,attempts:c.attempts+1}};g=scope==='club'?{...g,tactics:structuredClone(c.tactics)}:changeNational(g,n=>({...n,tactics:structuredClone(c.tactics)}));}
else m={...m,half:false,clock:{...old,at:now,speed:command.speed||old.speed,running:!m.finished&&action!=='pause'&&(action!=='speed'||old.running)}};g=replace(g,scope,m);if(action==='instant'){for(let i=0;i<125&&!activeMatch(g,scope)!.finished;i++)g=tick(g,scope);m=activeMatch(g,scope)!;g=replace(g,scope,{...m,half:false,clock:{...m.clock!,at:now,running:false,carry:0}});}return {...g,updated:new Date(now).toISOString()};}
