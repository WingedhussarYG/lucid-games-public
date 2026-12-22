import {schema} from './game.ts';
import {OWNER_REPAIR_VERSION,repairOwnerSelections} from './account-repair.ts';
import {gameScope,type Identity} from './access-policy.ts';
import type {database} from './storage.ts';
import {splitSave,joinSave} from './ruler-record.ts';

export async function maintainOwnerSaves(db:ReturnType<typeof database>,identity:Identity,now=Date.now()){
 if(!identity.developer)return;
 for(const mode of ['player','sandbox'] as const){
  const {key}=gameScope(identity,mode);
  for(let attempt=0;attempt<4;attempt++){
   const row=await db.prepare('SELECT state,revision FROM saves WHERE user_id=?').bind(key).first<{state:string;revision:number}>();
   if(!row)break;
   const {main:raw,ruler}=splitSave(JSON.parse(row.state));
   if(raw.ownerRepair?.version===OWNER_REPAIR_VERSION&&(mode==='sandbox'||raw.ownerSupport27))break;
   const s=schema.parse({...raw,sandbox:mode==='sandbox'});
   const repaired=repairOwnerSelections(s,now);const grant=mode==='player'&&!s.ownerSupport27;if(grant){s.gold=Math.min(9e12,s.gold+2300000000);s.ownerSupport27=true;s.log=['개발자 샌드박스 일반 플레이 지원금 2,300,000,000 D 지급.',...s.log].slice(0,40);}if(!repaired&&!grant)break;
   s.saveControl.lastActionRevision=row.revision+1;
   const update=await db.prepare('UPDATE saves SET state=?,revision=revision+1,updated_at=? WHERE user_id=? AND revision=?').bind(JSON.stringify(joinSave(schema.parse(s),mode==='sandbox'?ruler:null)),new Date(now).toISOString(),key,row.revision).run();
   if(update.meta.changes===1)break;
   if(attempt===3)throw Error('개발자 샌드박스 선택 초기화 중 저장 충돌이 발생했습니다. 다시 연결하세요.');
  }
 }
}
