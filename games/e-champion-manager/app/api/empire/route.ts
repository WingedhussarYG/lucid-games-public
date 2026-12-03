import {env} from 'cloudflare:workers';
import {getPlayerUser} from '@/app/player-identity';
import {developerAccount} from '@/lib/account-access';
import {careerRows,database,readCareer,writeCareer} from '@/lib/storage';
import {accountFingerprint,verifyPacket,signPacket,type BridgeRequest,type BridgeReceipt} from '@/lib/empire-protocol';
import {snapshot,applyCapital} from '@/lib/empire-state';
export const dynamic='force-dynamic';
const GAME='e-champion-manager';
const json=(body:unknown,status=200)=>Response.json(body,{status,headers:{'Cache-Control':'no-store'}});
const key=()=>String((env as unknown as Record<string,unknown>).EMPIRE_SIGNING_KEY||'');
class BridgeError extends Error{}
export async function GET(){
 try{
  const user=await getPlayerUser();
  if(!user)return json({error:'저장 프로필을 사용할 수 없습니다.'},401);
  const developer=await developerAccount(user),slots=[];
  for(const candidate of await careerRows(user.userId)){
   const saved=await readCareer(user.userId,candidate.slot,candidate);
   if(!saved||saved.state.mode!=='owner'||saved.state.sandbox&&!developer)continue;
   const info=snapshot(saved.state,user.userId,saved.row.revision,saved.row.updated_at);
   slots.push({...info,teamName:info.name});
  }
  return json({account:user.displayName,slots});
 }catch{return json({error:'구단주 저장을 불러오지 못했습니다. 다시 시도하세요.'},503);}
}
export async function POST(r:Request){try{
 const u=await getPlayerUser();if(!u)return json({error:'저장 프로필을 사용할 수 없습니다.'},401);const origin=r.headers.get('origin');if(origin&&origin!==new URL(r.url).origin)return json({error:'잘못된 요청 출처입니다.'},403);
 const raw=await r.text();if(raw.length>30000)return json({error:'요청이 너무 큽니다.'},413);let b;try{b=JSON.parse(raw);}catch{return json({error:'잘못된 연결 요청입니다.'},400);}
 let q:BridgeRequest;try{q=await verifyPacket<BridgeRequest>(b.packet,'sports-empire',GAME);}catch{return json({error:'연결 요청을 인증하지 못했습니다. 스포츠 엠파이어에서 다시 연결하세요.'},403);}
 if(q.account!==await accountFingerprint(u.email)||q.sourceOwner&&q.sourceOwner!==u.userId)return json({error:'두 게임을 같은 저장 프로필로 실행하세요.'},403);
 if(typeof q.id!=='string'||q.id.length>150||!q.id||typeof q.owner!=='string')return json({error:'잘못된 연결 요청입니다.'},400);
 const db=database();const cached=()=>db.prepare('SELECT packet FROM empire_receipts WHERE user_id=? AND operation_id=?').bind(u.userId,q.id).first<{packet:string}>();const old=await cached();if(old)return json(old);
 const at=new Date().toISOString();const receipt=(fields:Partial<BridgeReceipt>):BridgeReceipt=>({iss:GAME,aud:'sports-empire',id:q.id,owner:q.owner,account:q.account,kind:q.kind,outcome:'rejected',at,...fields});
 const remember=async(packet:string)=>{await db.prepare('INSERT INTO empire_receipts(user_id,operation_id,packet,created_at) VALUES(?,?,?,?) ON CONFLICT(user_id,operation_id) DO NOTHING').bind(u.userId,q.id,packet,at).run();return (await cached())!.packet;};
 try{
  if(!['link','refresh','invest','dividend'].includes(q.kind)||!Number.isFinite(q.exp)||q.exp<Date.now())throw new BridgeError('연결 요청이 만료됐습니다. 스포츠 엠파이어에서 다시 시도하세요.');
  const slot=Number(q.slot??b.slot);if(!Number.isInteger(slot)||slot<1||slot>5)throw new BridgeError('저장 슬롯을 선택하세요.');
  const saved=await readCareer(u.userId,slot);
  if(!saved)throw new BridgeError('연결할 구단주 저장이 없습니다.');
  const {state:s,row}=saved;
  if(s.mode!=='owner')throw new BridgeError('구단주 커리어만 연결할 수 있습니다.');if(s.sandbox&&!await developerAccount(u))throw new BridgeError('샌드박스는 개발자 모드 전용입니다.');if(q.teamId&&q.teamId!==s.club)throw new BridgeError('슬롯의 구단이 바뀌었습니다. 다시 연결하세요.');
  if(q.kind==='invest'||q.kind==='dividend'){
   if(q.revision!==String(row.revision))throw new BridgeError('원본 저장이 변경됐습니다. 스포츠 엠파이어에서 저장을 갱신하세요.');
   try{applyCapital(s,q.kind,q.amount!);}catch(e){throw new BridgeError((e as Error).message);}
   const packet=await signPacket(receipt({outcome:'applied',amount:q.amount,snapshot:snapshot(s,u.userId,row.revision+1,at)}),key());
   // The save revision and receipt are committed atomically. Replayed operations cannot move funds twice.
   await writeCareer(s,row.state,async value=>{
    const result=await db.batch([
     db.prepare('UPDATE careers SET state=?,revision=revision+1,updated_at=?,mutation=? WHERE user_id=? AND slot=? AND revision=? AND NOT EXISTS(SELECT 1 FROM empire_receipts WHERE user_id=? AND operation_id=?) RETURNING revision').bind(value,at,q.id,u.userId,slot,row.revision,u.userId,q.id),
     db.prepare('INSERT INTO empire_receipts(user_id,operation_id,packet,created_at) SELECT ?,?,?,? WHERE EXISTS(SELECT 1 FROM careers WHERE user_id=? AND slot=? AND revision=? AND mutation=?) ON CONFLICT(user_id,operation_id) DO NOTHING').bind(u.userId,q.id,packet,at,u.userId,slot,row.revision+1,q.id)
    ]);
    return !!result[0].results.length;
   });
   const applied=await cached();if(applied)return json(applied);throw new BridgeError('다른 화면에서 저장이 변경됐습니다. 저장을 갱신한 뒤 다시 시도하세요.');
  }
  const packet=await signPacket(receipt({outcome:'applied',snapshot:snapshot(s,u.userId,row.revision,row.updated_at)}),key());return json({packet:await remember(packet)});
 }catch(e){if(!(e instanceof BridgeError))throw e;return json({packet:await remember(await signPacket(receipt({error:e.message}),key()))});}
 }catch(e){console.error('Empire bridge failed',e);return json({error:'연결 처리를 완료하지 못했습니다. 스포츠 엠파이어에서 처리 결과를 다시 확인하세요.'},503);}}
