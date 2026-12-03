import {env} from 'cloudflare:workers';
import {getPlayerUser} from '@/app/player-identity';
import {decodeEmpireState} from './empire-state-codec';
export async function saveSource(){
 const who=await getPlayerUser();if(!who)throw Error('저장 프로필을 사용할 수 없습니다.');const db=env.DB;if(!db)throw Error('저장 서버에 연결하지 못했습니다.');
 const values:{id:string;mode:'player'|'sandbox';title:string;savedAt:string;state:unknown}[]=[];
 for(const mode of ['player','sandbox'] as const){
  const key=mode==='sandbox'?'sandbox:'+who.userId:who.userId;const row=await db.prepare('SELECT state,updated_at FROM empire_profiles WHERE owner=?').bind(key).first<{state:string;updated_at:string|number}>();
  if(row)values.push({id:mode,mode,title:'스포츠 엠파이어',savedAt:new Date(row.updated_at).toISOString(),state:await decodeEmpireState(row.state)});
 }
 return {slotted:false,items:values.map(({state,...meta})=>meta),async load(id:string){const value=values.find(v=>v.id===id);if(!value)throw Error('저장 기록이 없습니다.');return value;}};
}
