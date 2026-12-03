import type {Game,PlayCall,Tactics} from './football-types';
import {createMatch,stepPlay,finishMatch,commitResult} from './football-match';
import {advanceToNext,afterResult,bridgePostseason,nextFixture} from './game';
import {lineup,teamOf} from './football-common';
export type MatchCommand={type:'start'|'pause'|'resume'|'speed'|'instant'|'restart'|'confirm'|'call'|'defense'|'timeout'|'formation';speed?:number;call?:PlayCall;coverage?:'auto'|'zone'|'man'|'blitz';formation?:Tactics['offense'];fixture?:string};
export const PLAY_MS=4200;
export function advanceRealtime(g:Game,now=Date.now()):Game{const old=g.match;if(!old||old.finished||!old.clock.running)return g;const elapsed=Math.max(0,now-old.clock.at)*old.clock.speed+old.clock.carry,count=Math.min(6000,Math.floor(elapsed/PLAY_MS));if(!count)return g;const m=structuredClone(old),next={...g,match:m,managerFeatures:structuredClone(g.managerFeatures)};for(let i=0;i<count&&!m.finished;i++)stepPlay(next,m);m.clock.at=now;m.clock.carry=m.finished?0:elapsed-count*PLAY_MS;return next;}
export function commandMatch(original:Game,cmd:MatchCommand,now=Date.now()):Game{
 if(!cmd||!['start','pause','resume','speed','instant','restart','confirm','call','defense','timeout','formation'].includes(cmd.type))throw Error('지원하지 않는 경기 명령입니다.');
 // A live play changes the match and health/leadership state, not the world roster.
 // Calendar advancement and result confirmation still get an isolated full world.
 const advanced=advanceRealtime(original,now);
 let g:Game=cmd.type==='confirm'?structuredClone(advanced):original.match?{...advanced,match:structuredClone(advanced.match),teams:structuredClone(advanced.teams),managerFeatures:structuredClone(advanced.managerFeatures)}:advanced;
 if(cmd.type==='start'||cmd.type==='instant'&&!g.match){if(g.match)throw Error('이미 경기가 진행 중입니다.');g=advanceToNext(g);const f=nextFixture(g);if(!f||f.date>g.day)throw Error('현재 배정된 경기가 없습니다.');if(cmd.fixture&&cmd.fixture!==f.id)throw Error('다음 경기 일정이 변경되었습니다.');g.match=createMatch(g,f,now);g.checkpoint=structuredClone(g.match);g.match.clock.running=cmd.type==='start';}
 const m=g.match;if(!m)throw Error('먼저 경기를 시작하세요.');
 if(cmd.type==='restart'){if(!g.checkpoint)throw Error('경기 시작 기록이 없습니다.');const attempt=m.restart+1;g.match=structuredClone(g.checkpoint);g.match.restart=attempt;g.match.seed=(g.match.initialSeed+attempt*104729)>>>0;g.match.clock={running:false,speed:m.clock.speed,at:now,carry:0};return g;}
 if(cmd.type==='instant'){finishMatch(g,m);m.clock.running=false;return g;}
 if(cmd.type==='confirm'){commitResult(g,m);afterResult(g);return bridgePostseason(g);}
 if(m.finished)throw Error('경기가 종료되었습니다. 결과를 확정하거나 다시 시작하세요.');
 if(m.clock.running)m.clock.carry=(Math.max(0,now-m.clock.at)*m.clock.speed+m.clock.carry)%PLAY_MS;m.clock.at=now;
 if(cmd.type==='pause')m.clock.running=false;if(cmd.type==='resume')m.clock.running=true;if(cmd.type==='speed'){if(![1,2,4,8,16,32].includes(cmd.speed||0))throw Error('배속을 확인하세요.');m.clock.speed=cmd.speed!;}
 if(['call','defense','timeout','formation'].includes(cmd.type)){
  if(g.career.mode==='owner')throw Error('구단 운영 모드에서는 감독이 경기 지휘를 맡습니다.');const side=m.home===g.career.job?0:m.away===g.career.job?1:-1;if(side===-1)throw Error('담당 팀 경기가 아닙니다.');
  if(cmd.type==='call'){if(!['auto','inside','outside','short','deep','screen','punt','fieldgoal','kneel','spike','onside','two'].includes(cmd.call||''))throw Error('플레이를 선택하세요.');if(m.possession!==side&&cmd.call!=='onside')throw Error('우리 팀 공격 때 지시하세요.');if(cmd.call==='onside'&&(m.phase!=='kickoff'||m.possession===side))throw Error('우리 팀이 킥오프할 때만 온사이드 킥을 지시할 수 있습니다.');if(cmd.call==='two'&&m.phase!=='try')throw Error('터치다운 뒤 추가점 시도에서 선택하세요.');m.instruction=cmd.call!;}
  if(cmd.type==='defense'){if(!['auto','zone','man','blitz'].includes(cmd.coverage||''))throw Error('수비 전술을 선택하세요.');m.defensiveCall=cmd.coverage!;}
  if(cmd.type==='timeout'){if(m.timeouts[side]<=0)throw Error('타임아웃을 모두 사용했습니다.');m.timeouts[side]--;m.clockStopped=true;}
  if(cmd.type==='formation'){if(!['Shotgun','I-Form','Pistol','Singleback','Empty'].includes(cmd.formation||''))throw Error('포메이션을 선택하세요.');teamOf(g).tactics.offense=cmd.formation!;m.lineups[side]=lineup({...g,players:g.players.filter(p=>!m.injuries.includes(p.id))},teamOf(g));}
 }
 return g;
}
