import {env} from 'cloudflare:workers';
import {getPlayerUser} from '@/app/player-identity';
import {initialState,ensureState,type State} from './empire-game';
import {encodeEmpireState,decodeEmpireState} from './empire-state-codec';
export class ApiError extends Error{constructor(public status:number,message:string){super(message)}}
export const json=(value:unknown,status=200)=>Response.json(value,{status,headers:{'Cache-Control':'private, no-store','X-Content-Type-Options':'nosniff','Vary':'Cookie'}});
export const database=()=>{if(!env.DB)throw new ApiError(503,'저장 연결을 준비 중입니다. 잠시 후 다시 시도하세요.');return env.DB;};
export async function body(request:Request){const text=await request.text();if(text.length>30000)throw new ApiError(413,'요청이 너무 큽니다.');try{return JSON.parse(text);}catch{throw new ApiError(400,'요청 형식을 확인하세요.')}}
export async function withAccount(request:Request,fn:(u:NonNullable<Awaited<ReturnType<typeof getPlayerUser>>>)=>Promise<Response>){try{const u=await getPlayerUser();if(!u)throw new ApiError(401,'저장 프로필을 사용할 수 없습니다.');if(request.method!=='GET'&&(request.headers.get('x-empire')!=='1'||request.headers.get('sec-fetch-site')==='cross-site'||(request.headers.get('origin')&&request.headers.get('origin')!==new URL(request.url).origin)))throw new ApiError(403,'허용되지 않는 요청입니다.');return await fn(u);}catch(e){if(e instanceof ApiError)return json({error:e.message},e.status);console.error('Empire request failed',e instanceof Error?e.message:'unknown');return json({error:e instanceof Error?e.message:'저장에 실패했습니다. 다시 시도하세요.'},400);}}
export async function readProfile(owner:string,sandbox=false){const db=database();await db.prepare('INSERT OR IGNORE INTO empire_profiles(owner,revision,state,updated_at) VALUES(?,1,?,?)').bind(owner,JSON.stringify(initialState(sandbox)),new Date().toISOString()).run();const row=await db.prepare('SELECT revision,state,updated_at FROM empire_profiles WHERE owner=?').bind(owner).first<{revision:number;state:string;updated_at:string}>();if(!row)throw new ApiError(503,'그룹을 불러올 수 없습니다.');const state=ensureState(await decodeEmpireState(row.state));return {revision:row.revision,state,savedAt:row.updated_at};}
export async function updateStatement(owner:string,revision:number,state:State,mutation=crypto.randomUUID()){return database().prepare('UPDATE empire_profiles SET state=?,revision=revision+1,updated_at=?,mutation=? WHERE owner=? AND revision=? RETURNING revision').bind(await encodeEmpireState(state),new Date().toISOString(),mutation,owner,revision);}
export async function writeProfile(owner:string,revision:number,state:State){const row=await (await updateStatement(owner,revision,state)).first();if(!row)throw new ApiError(409,'다른 창에서 그룹이 변경됐습니다. 최신 정보를 불러온 뒤 다시 실행하세요.');return readProfile(owner);}
export async function resetProfile(owner:string,revision:number,state:State){
 // Keep completed receipts for replay protection; cancel only this mode's pending operations
 // in the same transaction and only if the profile compare-and-swap succeeds.
 const mutation=crypto.randomUUID(),db=database();
 const results=await db.batch([await updateStatement(owner,revision,state,mutation),db.prepare("UPDATE empire_operations SET status='cancelled' WHERE owner=? AND status='pending' AND EXISTS(SELECT 1 FROM empire_profiles WHERE owner=? AND revision=? AND mutation=?)").bind(owner,owner,revision+1,mutation)]);
 if(!results[0].results.length)throw new ApiError(409,'다른 창에서 변경됐습니다. 새로고침 후 초기화하세요.');
 return readProfile(owner,!!state.sandbox);
}
export function assertRevision(actual:number,received:unknown){if(actual!==received)throw new ApiError(409,'다른 창에서 변경됐습니다. 최신 정보를 불러오세요.');}
export const signingKey=()=>String((env as unknown as Record<string,unknown>).EMPIRE_SIGNING_KEY||'');

export async function receiptStatement(owner:string,revision:number,state:State,id:string){return database().prepare("UPDATE empire_profiles SET state=?,revision=revision+1,updated_at=?,mutation=? WHERE owner=? AND revision=? AND EXISTS(SELECT 1 FROM empire_operations WHERE id=? AND owner=? AND status='pending') RETURNING revision").bind(await encodeEmpireState(state),new Date().toISOString(),id,owner,revision,id,owner);}
