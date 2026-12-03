import type {Game} from './game.ts';
export const occupationAt=(s:Pick<Game,'sandbox'|'occupations'>,port:number,now=Date.now())=>s.occupations.find(o=>o.port===port&&now<o.expiresAt);
export function occupationEntryBlock(s:Game,port:number,now:number){return (s.occupationCooldowns[port]||0)>now?'침공 피해 수습 중 · '+new Date(s.occupationCooldowns[port]).toLocaleString('ko-KR',{timeZone:'Asia/Seoul'})+'까지 입항 불가':'';}
