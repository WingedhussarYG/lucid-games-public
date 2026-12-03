import {normalizeProgress} from './progress';
import {env} from 'cloudflare:workers';
import {getPlayer} from '@/app/player-identity';
import {CATALOG} from './catalog.server';
import {freshState,type GameState} from './state';
export async function identity(){const user=await getPlayer();const emails=String((env as unknown as Record<string,string>).DEVELOPER_EMAILS||'').split(',').map(x=>x.trim().toLowerCase()).filter(Boolean);return {user,developer:!!user&&emails.includes(user.email.toLowerCase())};}
function db(){if(!env.DB)throw new Error('계정 저장소에 연결할 수 없습니다. 잠시 후 다시 시도하십시오.');return env.DB;}
export async function readPlayer(id:string){const d=db();await d.prepare('INSERT OR IGNORE INTO players (id,state,revision,updated_at) VALUES (?,?,0,?)').bind(id,JSON.stringify(freshState(CATALOG)),Date.now()).run();const row=await d.prepare('SELECT state,revision FROM players WHERE id=?').bind(id).first<{state:string;revision:number}>();if(!row)throw new Error('계정 정보를 읽지 못했습니다.');return {state:normalizeProgress(JSON.parse(row.state) as GameState,CATALOG),revision:row.revision};}
export class PlayerConflictError extends Error{}
export async function writePlayer(id:string,state:GameState,revision:number){const r=await db().prepare('UPDATE players SET state=?,revision=revision+1,updated_at=? WHERE id=? AND revision=?').bind(JSON.stringify(state),Date.now(),id,revision).run();if(r.meta.changes!==1)throw new PlayerConflictError('다른 창에서 계정이 변경되었습니다. 새로고침한 뒤 다시 시도하십시오.');}
