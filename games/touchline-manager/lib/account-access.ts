import {seedBusiness} from './club-business';
import { env } from 'cloudflare:workers';
import type { PlayerUser } from '@/app/player-identity';
import type { Game } from './game';
import { SaveError } from './save-store';

// The configured Site owner can enroll once. All subsequent authorization is tied
// to the dispatch-authenticated, Site-scoped user ID, never a role in save JSON.
export async function developerAccount(user: PlayerUser): Promise<boolean> {
 if (!env.DB) return false;
 const configured=(env.DEVELOPER_BOOTSTRAP_EMAIL||'').trim().toLowerCase();
 if (configured && user.email.toLowerCase()===configured) {
  await env.DB.prepare("INSERT INTO developer_identity (role_key, user_id) VALUES ('primary', ?) ON CONFLICT(role_key) DO NOTHING").bind(user.userId).run();
 }
 const row=await env.DB.prepare("SELECT user_id FROM developer_identity WHERE role_key = 'primary'").first<{user_id:string}>();
 return !!row && row.user_id===user.userId;
}
export function requireCareerAccess(g:Game,isDeveloper:boolean){
 if(g.career?.sandbox !== undefined && typeof g.career.sandbox !== 'boolean')throw new SaveError(400,'올바르지 않은 커리어 모드입니다.');
}
export function requireSameCareerMode(old:Game,next:Game){
 if((old.career?.mode||'manager')!=='owner'&&JSON.stringify(seedBusiness(old).business?.links||[])!==JSON.stringify(next.business?.links||[]))throw new SaveError(403,'제휴 계약 변경은 구단주 권한이 필요합니다.');
 if(!!old.career?.sandbox!==!!next.career?.sandbox||(old.career?.mode||'manager')!==(next.career?.mode||'manager'))throw new SaveError(400,'커리어 모드는 생성 후 변경할 수 없습니다. 새 슬롯에서 시작하세요.');
}
