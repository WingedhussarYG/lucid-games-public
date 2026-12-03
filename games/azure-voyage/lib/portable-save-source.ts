import {env} from 'cloudflare:workers';
import {currentIdentity} from './access';
import {gameScope} from './access-policy';
export async function saveSource(){
 const who=await currentIdentity();if(!who)throw Error('플레이어 정보가 필요합니다.');const db=env.DB;if(!db)throw Error('저장 서버에 연결하지 못했습니다.');
 const values:{id:string;mode:'player'|'sandbox';title:string;savedAt:string;state:unknown}[]=[];
 for(const mode of ['player','sandbox'] as ('player'|'sandbox')[]){
  const key=gameScope(who,mode).key;const row=await db.prepare('SELECT state,updated_at FROM saves WHERE user_id=?').bind(key).first<{state:string;updated_at:string|number}>();
  if(row)values.push({id:mode,mode,title:'청해의 항로',savedAt:new Date(row.updated_at).toISOString(),state:JSON.parse(row.state)});
 }
 return {slotted:false,items:values.map(({state,...meta})=>meta),async load(id:string){const value=values.find(v=>v.id===id);if(!value)throw Error('저장 기록이 없습니다.');return value;}};
}
