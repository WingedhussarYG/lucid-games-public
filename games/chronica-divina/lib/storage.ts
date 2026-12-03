import {env} from 'cloudflare:workers';
export function database(){const db=(env as unknown as {DB?:D1Database}).DB;if(!db)throw Error('저장 서버에 연결하지 못했습니다.');return db;}
