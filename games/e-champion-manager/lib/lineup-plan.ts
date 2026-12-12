// Backlog CM-06: the long-term plan (state.lineup, the five the manager picked) kept apart from today's exceptions.
// The plan is never rewritten by an injury, a rest day, a registration wait or a departure: lineupFor() fields a
// stand-in for the day only, and this module explains each stand-in. When the planned player can play again, he is
// back in the five without the user doing anything.
import type {GameState,Player,Role} from './types';
import {lineupFor,ownPlayers,dateLabel,eligible} from './engine';
import {injuryFor,injuryDay} from './injury-status';
import {delegationOf,restsToday} from './delegation';
import {ROLES} from './heroes';

export type LineupException={role:Role;planned?:Player;actual?:Player;reason:string;until?:string};
/** Why the planned starter of `role` is not in today's five (empty string when he plays). */
export function exceptionReason(s:GameState,role:Role,team=s.club):{reason:string;until?:string}{
 const id=s.lineup?.[role],p=id?s.players.find(x=>x.id===id):undefined;
 if(!id)return {reason:'선발 계획 없음'};
 if(!p)return {reason:'선수 정보 없음'};
 if(p.team!==team||!ownPlayers(s,team).some(x=>x.id===p.id))return {reason:'구단을 떠남'};
 if(p.role!==role)return {reason:'포지션 변경'};
 const r=injuryFor(s,p);if(r){const days=Math.max(0,r.until-injuryDay(s));return {reason:`부상 · ${days}일 뒤 복귀 예상`,until:dateLabel({year:s.year,day:Math.min(365,s.day+days)})};}
 if((p.availableDay||0)>s.day)return {reason:'등록 창이 열리면 출전',until:dateLabel({year:s.year,day:p.availableDay||0})};
 const pool=ownPlayers(s,team).filter(q=>eligible(q,s));
 if(restsToday(s,p,team,pool))return {reason:`컨디션 ${Math.round(p.fitness)}% · 휴식 기준 ${delegationOf(s).rest}% 미만`};
 return {reason:'지역 거주 선수 정원(선발 중 3명 이상)'};
}
/** Plan versus today, one row per position (manager careers; owner careers have no manager plan). */
export function lineupExceptions(s:GameState,team=s.club):LineupException[]{
 if(s.mode!=='manager'||team!==s.club)return [];
 const today=lineupFor(s,team);
 return ROLES.map(role=>{const planned=s.players.find(p=>p.id===s.lineup?.[role]),actual=today.find(p=>p.role===role);
  if(planned&&actual&&planned.id===actual.id)return {role,planned,actual,reason:''};
  return {role,planned,actual,...exceptionReason(s,role,team)};}).filter(x=>x.reason);
}
