import {env} from 'cloudflare:workers';
import {database} from './storage';
import type {PlayerUser} from '@/app/player-identity';
export async function developerAccount(user:PlayerUser){const configured=String((env as unknown as Record<string,unknown>).DEVELOPER_BOOTSTRAP_EMAIL||'').trim().toLowerCase();const db=database();if(configured&&user.email.trim().toLowerCase()===configured)await db.prepare("INSERT INTO developer_identity(role_key,user_id) VALUES('primary',?) ON CONFLICT(role_key) DO NOTHING").bind(user.userId).run();const row=await db.prepare("SELECT user_id FROM developer_identity WHERE role_key='primary'").first<{user_id:string}>();return row?.user_id===user.userId;}
