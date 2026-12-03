import {identity} from '@/lib/store.server';
import {pvpOperation} from '@/lib/pvp.server';
export const dynamic='force-dynamic';
const json=(body:unknown,status=200)=>Response.json(body,{status,headers:{'Cache-Control':'private, no-store'}});
export async function GET(){try{const {user,developer}=await identity();if(!user)return json({error:'플레이어 정보가 필요합니다.'},401);return json(await pvpOperation(user,developer));}catch(e){return json({error:e instanceof Error?e.message:'대전 정보를 불러오지 못했습니다.'},503);}}
export async function POST(req:Request){try{const origin=req.headers.get('origin');if(origin&&new URL(origin).host!==new URL(req.url).host)return json({error:'잘못된 요청입니다.'},403);const {user,developer}=await identity();if(!user)return json({error:'플레이어 정보가 필요합니다.'},401);const text=await req.text();if(text.length>8000)return json({error:'요청이 너무 큽니다.'},413);const action=JSON.parse(text);if(!action||typeof action!=='object'||Array.isArray(action))return json({error:'요청을 확인하십시오.'},400);return json(await pvpOperation(user,developer,action));}catch(e){return json({error:e instanceof Error?e.message:'대전 명령을 처리하지 못했습니다.'},400);}}
