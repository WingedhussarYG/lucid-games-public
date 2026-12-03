import {env} from 'cloudflare:workers';
import {identity} from './store.server';
import {modePlayerKey,projectFleet,type FleetMode} from './fleet-mode';
import {CATALOG} from './catalog.server';
import {normalizeProgress} from './progress';
import type {GameState} from './state';

export async function saveSource(){
  const {user}=await identity(),db=env.DB;
  if(!user||!db)throw Error('플레이어 정보가 필요합니다.');
  const values:{id:FleetMode;mode:FleetMode;title:string;savedAt:string;state:GameState}[]=[];
  for(const mode of ['player','sandbox'] as const){
    const key=await modePlayerKey(user.userId,mode);
    const row=await db.prepare('SELECT state,updated_at FROM players WHERE id=?').bind(key).first<{state:string;updated_at:number}>();
    if(!row)continue;
    const state=projectFleet(normalizeProgress(JSON.parse(row.state),CATALOG),mode);
    state.pvpRoomId=null;
    values.push({id:mode,mode,title:'대양 함대',savedAt:new Date(row.updated_at).toISOString(),state});
  }
  return {slotted:false,items:values.map(({state,...meta})=>meta),async load(id:string){
    const value=values.find(x=>x.id===id);if(!value)throw Error('저장 기록이 없습니다.');return value;
  }};
}
