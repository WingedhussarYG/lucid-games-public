import {env} from 'cloudflare:workers';
import type {GameState} from './state';

export type FleetMode='player'|'sandbox';
export function fleetMode(req:Request):FleetMode|undefined {
  const mode=new URL(req.url).searchParams.get('mode');
  if(mode===null)return undefined;
  if(mode==='player'||mode==='sandbox')return mode;
  throw Error('지원하지 않는 함대 모드입니다.');
}
export async function modePlayerKey(userId:string,mode:FleetMode) {
  const db=env.DB;
  if(!db)throw Error('계정 저장소에 연결할 수 없습니다.');
  const trial='bluewater:sandbox:v1:'+userId;
  // Older releases kept both fleets in the player row. Copy before its first
  // normal-mode write, so an in-flight sandbox battle survives migration.
  await db.prepare(`INSERT OR IGNORE INTO players(id,state,revision,updated_at) SELECT ?,state,revision,updated_at FROM players WHERE id=? AND COALESCE(json_extract(state,'$.launcherFleetsSeparated'),0)=0`).bind(trial,userId).run();
  return mode==='sandbox'?trial:userId;
}
export function projectFleet(state:GameState,mode:FleetMode) {
  const sandbox=mode==='sandbox';
  state.launcherFleetsSeparated=true;
  state.sandbox=sandbox;
  if(sandbox)state.pvpRoomId=null;
  if(state.active && (!!state.active.sandbox!==sandbox || (sandbox&&state.active.mode==='pvp')))state.active=null;
  state.pending=(state.pending??[]).filter(x=>!!x.report.sandbox===sandbox&&(!sandbox||x.report.mode!=='pvp'));
  state.battleJobs=(state.battleJobs??[]).filter(x=>!!x.config.sandbox===sandbox&&(!sandbox||x.config.mode!=='pvp'));
  state.history=state.history.filter(x=>!!x.sandbox===sandbox&&(!sandbox||x.mode!=='pvp'));
  return state;
}
