import {env} from 'cloudflare:workers';
export function database(){if(!env.DB)throw Error('저장 서버에 연결할 수 없습니다.');return env.DB;}
