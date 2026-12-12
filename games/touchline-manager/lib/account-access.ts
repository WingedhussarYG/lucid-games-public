import { env } from 'cloudflare:workers';
import type { PlayerUser } from '@/app/player-identity';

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
export {requireCareerAccess,requireSameCareerMode} from './career-access';
