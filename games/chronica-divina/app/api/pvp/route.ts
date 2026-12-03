import {headers} from 'next/headers';
import {z} from 'zod';
import {database} from '@/lib/storage';
import {campaignIdentity,existingCampaignKey} from '@/lib/identity';
import {PvpStore,PvpError} from '@/lib/pvp-store';
import {publicPvp,PVP_TEAMS,type PvpConfig,type PvpAction} from '@/lib/pvp';
export const dynamic='force-dynamic';
const roomCode=z.string().regex(/^[A-F0-9]{8}$/);
const layoutSchema=z.object({mode:z.enum(['teams','ffa']),capacities:z.array(z.number().int().min(1).max(9)).min(2).max(10)}).strict();
const bodySchema=z.object({requestId:z.string().uuid(),room:roomCode.optional(),action:z.object({type:z.enum(['create','join','configure','ready','start','leave','target','skill','layout','transferHost']),layout:layoutSchema.optional(),assignments:z.array(z.object({seat:z.string().regex(/^p([1-9]|10)$/),team:z.enum(PVP_TEAMS)}).strict()).max(10).optional(),setupVersion:z.number().int().min(0).optional(),rosterVersion:z.number().int().min(0).optional(),game:z.enum(['battle','galaxy']).optional(),title:z.string().trim().min(1).max(24).optional(),tier:z.number().int().min(1).max(20).optional(),name:z.string().trim().min(1).max(24).optional(),race:z.number().int().min(0).max(14).optional(),hull:z.number().int().min(0).max(200).optional(),team:z.enum(PVP_TEAMS).optional(),ready:z.boolean().optional(),target:z.string().regex(/^(p[1-9]|p10|ai[0-9])$/).optional(),skill:z.enum(['salvo','guard','repair']).optional()}).strict()}).strict();
const json=(data:unknown,status=200)=>Response.json(data,{status,headers:{'Cache-Control':'no-store'}});
async function account(){const identity=await campaignIdentity(await headers());if(!identity)return null;const db=database(),user=await existingCampaignKey(identity,async key=>!!await db.prepare('SELECT user_id FROM campaigns WHERE user_id=? UNION ALL SELECT user_id FROM pvp_memberships WHERE user_id=? LIMIT 1').bind(key,key).first());return{store:new PvpStore(db),user};}
const failure=(error:unknown)=>{if(error instanceof PvpError)return json({error:error.message},error.status);if(error instanceof Error){console.error('PVP request failed',error);return json({error:'대전 서버에 연결하지 못했습니다. 다시 시도하세요.'},503);}return json({error:'대전 요청을 처리하지 못했습니다.'},503);};
export async function GET(req:Request){try{const a=await account();if(!a)return json({error:'플레이어 정보가 필요합니다.'},401);const id=new URL(req.url).searchParams.get('room');if(id&&!roomCode.safeParse(id).success)return json({error:'대기실 코드는 8자리입니다.'},400);return json(await a.store.lobby(a.user,Date.now(),id));}catch(error){return failure(error);}}
export async function POST(req:Request){
 try{
  const a=await account();if(!a)return json({error:'플레이어 정보가 필요합니다.'},401);
  if(req.headers.get('origin')!==new URL(req.url).origin)return json({error:'허용되지 않은 요청입니다.'},403);
  const text=await req.text();if(text.length>4096)return json({error:'요청이 너무 큽니다.'},413);
  let parsed;try{parsed=bodySchema.safeParse(JSON.parse(text));}catch{return json({error:'잘못된 요청입니다.'},400);}if(!parsed.success)return json({error:'대전 명령을 확인하세요.'},400);
  const {room:id,action,requestId}=parsed.data,now=Date.now();let room;
   if(action.type==='create'||action.type==='join'){
    if(action.name===undefined||action.race===undefined||action.hull===undefined||action.team===undefined)throw new PvpError('지휘관 이름·종족·기함·진영을 선택하세요.');
   }
   if(action.type==='create'){
    if(action.title===undefined||action.tier===undefined)throw new PvpError('대기실 이름과 등급을 선택하세요.');
    room=await a.store.create(a.user,action.title,action.tier,action as PvpConfig,requestId,now,action.layout,action.game);
   }else{
    if(!id)throw new PvpError('대기실을 선택하세요.');
    if(action.type==='join')await a.store.available(a.user,now,id);
    room=await a.store.change(id,a.user,action as PvpAction,requestId,now);
   }
  if(action.type==='leave')return json(await a.store.lobby(a.user,now));
  return json({room:publicPvp(room,a.user,now),currentRoomId:room.id,serverNow:now});
 }catch(error){return failure(error);}
}
