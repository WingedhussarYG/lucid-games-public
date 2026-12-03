import {headers} from 'next/headers';
import {database} from '@/lib/storage';
import {campaignIdentity,existingCampaignKey} from '@/lib/identity';
import {gameCommandSchema} from '@/lib/action-schema';
import {PvpStore,PvpError} from '@/lib/pvp-store';
import {publicSharedGalaxy} from '@/lib/multiplayer-galaxy';
import type {PvpRoom} from '@/lib/pvp';
export const dynamic='force-dynamic';
const json=(value:unknown,status=200)=>Response.json(value,{status,headers:{'Cache-Control':'no-store'}});
async function context(req:Request){
 const who=await campaignIdentity(await headers());if(!who)throw new PvpError('플레이어 정보가 필요합니다.',401);
 const db=database(),user=await existingCampaignKey(who,async key=>!!await db.prepare('SELECT user_id FROM campaigns WHERE user_id=? UNION ALL SELECT user_id FROM pvp_memberships WHERE user_id=? LIMIT 1').bind(key,key).first()),store=new PvpStore(db),id=new URL(req.url).searchParams.get('room');
 if(!id||!/^[A-F0-9]{8}$/.test(id))throw new PvpError('대기실 코드는 8자리입니다.');
 const membership=await store.membership(user);if(membership?.room_id!==id)throw new PvpError('이 원정에 참가한 세력만 명령할 수 있습니다.',403);
 return {store,user,id};
}
function envelope(room:PvpRoom,user:string,now:number){const seat=room.players.find(p=>p.owner===user);if(!seat||room.game!=='galaxy'||!room.campaign)throw new PvpError('진행 중인 공유 은하 원정에 참가하세요.',403);const state=publicSharedGalaxy(room,seat);return{mode:'player',developer:false,state,revision:state.multiplayer!.revisions[seat.realm!],serverNow:now};}
function failure(e:unknown){if(e instanceof PvpError)return json({error:e.message},/다른 명령이 먼저|거대구조물 상태가 변경/.test(e.message)?409:e.status);console.error('Shared galaxy request failed',e);return json({error:'공유 은하에 연결하지 못했습니다. 다시 시도하세요.'},503);}
export async function GET(req:Request){try{const c=await context(req),now=Date.now(),room=await c.store.view(c.id,c.user,now);return json(envelope(room,c.user,now));}catch(e){return failure(e);}}
export async function POST(req:Request){try{
 if(req.headers.get('origin')!==new URL(req.url).origin)return json({error:'허용되지 않은 요청입니다.'},403);
 const c=await context(req),requestId=req.headers.get('x-game-request-id');if(!requestId||!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(requestId))throw new PvpError('명령 식별자를 확인하세요.');
 const text=await req.text();if(text.length>4096)return json({error:'요청이 너무 큽니다.'},413);
 let value;try{value=JSON.parse(text);}catch{throw new PvpError('잘못된 요청입니다.');}const result=gameCommandSchema.safeParse(value);if(!result.success)throw new PvpError('원정 명령을 확인하세요.');
 const now=Date.now(),room=await c.store.change(c.id,c.user,{type:'campaign',campaignAction:result.data.action,campaignRevision:result.data.revision},requestId,now);return json(envelope(room,c.user,now));
 }catch(e){return failure(e);}}
