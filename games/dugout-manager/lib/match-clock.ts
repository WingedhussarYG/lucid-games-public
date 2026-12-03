import type {Game} from './baseball-types';
import {createMatch,pitch,finishMatch,commitResult,pitchingChange,battingChange} from './match';
import {nextFixture,advanceToNext,afterResult,focusedFixture,pendingMatchup} from './game';
import {pendingDraft} from './draft';
import {pendingRedistribution} from './redistribution';
export type MatchCommand={type:'advance'|'start'|'pause'|'resume'|'speed'|'instant'|'restart'|'confirm'|'pitcher'|'batter'|'bunt'|'steal';speed?:number;playerId?:string;index?:number;runner?:boolean;fixture?:string};
export const PITCH_MS=3400;
export const isLiveMatchCommand=(g:Game,cmd:MatchCommand)=>!!g.match&&!['advance','start','confirm'].includes(cmd.type);
export function advanceRealtime(g:Game,now=Date.now()):Game{const old=g.match;if(!old||old.finished||!old.clock.running)return g;const elapsed=Math.max(0,now-old.clock.at)*old.clock.speed+old.clock.carry;const count=Math.min(15000,Math.floor(elapsed/PITCH_MS));if(!count)return g;const m=structuredClone(old),next={...g,match:m};for(let n=0;n<count&&!m.finished;n++)pitch(next,m);m.clock.at=now;m.clock.carry=elapsed-count*PITCH_MS;return next;}
export function commandMatch(original:Game,cmd:MatchCommand,now=Date.now(),calendarDays?:number):Game{
 if(!cmd||!['advance','start','pause','resume','speed','instant','restart','confirm','pitcher','batter','bunt','steal'].includes(cmd.type))throw Error('지원하지 않는 경기 명령입니다.');
 if(cmd.fixture&&original.match&&cmd.fixture!==original.match.fixture)throw Error('진행 중인 경기 일정이 변경되었습니다.');
 const current=advanceRealtime(original,now);
 // Live actions mutate Match only; retain the immutable career and checkpoint.
 let g=isLiveMatchCommand(original,cmd)?{...current,match:structuredClone(current.match)}:structuredClone(current);
 if(cmd.type==='advance'||cmd.type==='start'||cmd.type==='instant'&&!g.match){
  if(g.match)throw Error('이미 진행 중인 경기가 있습니다.');
  if(g.career.mode==='manager'&&pendingRedistribution(g))throw Error('이적 시장의 재분배 드래프트에서 지명하거나 위임하세요.');
  if(pendingDraft(g))throw Error('신인 드래프트에서 지명을 완료하거나 스카우트에게 위임하세요.');
  const first=nextFixture(g),waiting=pendingMatchup(g,first);
  const selected=cmd.fixture?g.fixtures.find(f=>f.id===cmd.fixture&&!f.done&&focusedFixture(g,f)):undefined;
  if(cmd.fixture&&(!selected||selected.date!==first?.date))throw Error('다음 경기 일정이 변경되었습니다.');
  const hasJob=!!(g.career.clubJob||g.career.nationalJob);
  if(!first&&!waiting&&!hasJob)throw Error('구단 또는 대표팀에 부임한 뒤 경기를 시작하세요.');
  advanceToNext(g,calendarDays,hasJob&&(cmd.type!=='advance'||!first&&!waiting));
  if(cmd.type==='advance'||pendingDraft(g)||pendingRedistribution(g))return g;
  const next=nextFixture(g),f=selected&&!selected.done&&selected.date===next?.date?selected:next;
  if(!f||f.date>g.day){
   if(g.day>original.day||waiting)return g;
   throw Error('배정된 다음 경기가 없습니다.');
  }
  // An older save can contain an unplayed round whose scheduled date has passed.
  if(f.date<g.day){
   f.date=g.day;
   const tour=g.tournaments.find(t=>t.id===f.tournament);
   if(tour&&tour.end<g.day)tour.end=g.day;
  }
  g.match=createMatch(g,f,now);g.checkpoint=structuredClone(g.match);g.match.clock.running=cmd.type==='start';
 }
 const m=g.match;if(!m)throw Error('먼저 경기를 시작하세요.');
 if(cmd.type==='restart'){if(!g.checkpoint)throw Error('시작 시점 기록이 없습니다.');const attempt=m.restart+1;g.match=structuredClone(g.checkpoint);g.match.restart=attempt;g.match.seed=(g.match.initialSeed+attempt*104729)>>>0;g.match.clock={running:false,speed:m.clock.speed,at:now,carry:0};return g;}
 if(cmd.type==='instant'){finishMatch(g,m);return g;}
 if(cmd.type==='confirm'){
  const attended=g.fixtures.find(f=>f.id===m.fixture);commitResult(g,m);afterResult(g,attended);
  if(calendarDays===undefined&&pendingMatchup(g))advanceToNext(g);
  return g;
 }
 if(m.finished)throw Error('경기가 종료되었습니다. 결과를 확정하거나 다시 시작하세요.');
 const elapsed=Math.max(0,now-m.clock.at)*m.clock.speed+m.clock.carry;if(m.clock.running)m.clock.carry=elapsed%PITCH_MS;m.clock.at=now;
 if(cmd.type==='pause')m.clock.running=false;if(cmd.type==='resume')m.clock.running=true;if(cmd.type==='speed'){if(![1,2,4,8,16,32].includes(cmd.speed||0))throw Error('지원하지 않는 배속입니다.');m.clock.speed=cmd.speed!;}
 const team=m.scope==='club'?g.career.clubJob:g.career.nationalJob;if(['pitcher','batter','bunt','steal'].includes(cmd.type)){if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 경기 지휘를 맡습니다.');if(!team)throw Error('지휘 중인 팀이 아닙니다.');if(cmd.type==='pitcher')pitchingChange(g,m,team,cmd.playerId||'');if(cmd.type==='batter')battingChange(g,m,team,cmd.playerId||'',cmd.index??-1,!!cmd.runner);if(cmd.type==='bunt'||cmd.type==='steal'){if((m.bottom?m.home:m.away)!==team)throw Error('우리 팀 공격 때 작전을 지시하세요.');if(cmd.type==='steal'&&(!m.bases[0]||m.bases[1]))throw Error('1루 주자와 비어 있는 2루가 필요합니다.');m.instruction=cmd.type;}}
 return g;
}
