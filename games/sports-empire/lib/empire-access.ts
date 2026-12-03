import {env} from 'cloudflare:workers';
import type {PlayerUser} from '@/app/player-identity';
import {ApiError,database} from './empire-store';

export type EmpireMode='normal'|'sandbox';
// Enrollment is limited to the configured developer. Later checks use the
// dispatch-authenticated Site user ID, never a flag supplied by the browser.
export async function developerAccount(user:PlayerUser){
 const email=String((env as unknown as Record<string,unknown>).DEVELOPER_BOOTSTRAP_EMAIL||'').trim().toLowerCase();
 const db=database();
 if(email&&user.email.trim().toLowerCase()===email)await db.prepare("INSERT INTO developer_identity(role_key,user_id) VALUES('primary',?) ON CONFLICT(role_key) DO NOTHING").bind(user.userId).run();
 const row=await db.prepare("SELECT user_id FROM developer_identity WHERE role_key='primary'").first<{user_id:string}>();
 return row?.user_id===user.userId;
}
export async function accountScope(user:PlayerUser,raw:unknown){
 const mode=raw??'normal';
 if(mode!=='normal'&&mode!=='sandbox')throw new ApiError(400,'플레이 모드를 선택하세요.');
 const isDeveloper=await developerAccount(user);
 return {mode:mode as EmpireMode,isDeveloper,key:mode==='sandbox'?'sandbox:'+user.userId:user.userId};
}
