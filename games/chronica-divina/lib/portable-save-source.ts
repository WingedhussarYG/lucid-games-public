import {env} from 'cloudflare:workers';
import {headers} from 'next/headers';
import {campaignIdentity} from './identity';
import {accountScope,developerAccess,type PlayMode} from './account';

type CampaignRow={state:string;updated_at:number|string};
type RecordItem={id:string;mode:PlayMode;title:string;savedAt:string;state:unknown;recoveryAlias?:'verified-email'};

export async function saveSource(){
  const h=await headers(),who=await campaignIdentity(h),db=env.DB;
  if(!who||!db)throw Error('저장소에 연결하지 못했습니다.');
  const values:RecordItem[]=[];
  const read=(key:string)=>db.prepare('SELECT state,updated_at FROM campaigns WHERE user_id=?').bind(key).first<CampaignRow>();
  for(const mode of ['player','sandbox'] as const){
    const {primary,emailKey}=accountScope(who,mode,developerAccess(h)).identity;
    const current=await read(primary),legacy=emailKey&&emailKey!==primary?await read(emailKey):null;
    const row=current??legacy;
    if(!row)continue;
    values.push({id:mode,mode,title:'신성 연대기',savedAt:new Date(row.updated_at).toISOString(),state:JSON.parse(row.state)});
    if(current&&legacy&&current.state!==legacy.state){
      values.push({id:'legacy-'+mode,mode,title:'신성 연대기 · 이전 저장 기록',savedAt:new Date(legacy.updated_at).toISOString(),
        state:JSON.parse(legacy.state),recoveryAlias:'verified-email'});
    }
  }
  return {slotted:false,items:values.map(({state,...meta})=>meta),async load(id:string){
    const value=values.find(v=>v.id===id);if(!value)throw Error('저장 기록이 없습니다.');return value;
  }};
}
