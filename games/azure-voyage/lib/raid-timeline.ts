import type {Game} from './game.ts';

export const RAID_MIN_DURATION_MS=72_000;
export const RAID_OPENING_MS=3_000;
export const RAID_CLOSING_MS=4_000;
export const RAID_VOLLEY_MS=4_000;
export const RAID_RESET_GUARD_MS=90_000;
export type RaidRun=NonNullable<Game['raid']>;
export type RaidShip=RaidRun['initial'][number];
export type RaidAttack='broadside'|'tentacles'|'serpent'|'ram'|'autocannon';
export const raidAttack=(id:string):RaidAttack=>id==='kraken'?'tentacles':id==='serpent'?'serpent':id==='whitecrest'?'ram':id==='eltha'?'autocannon':'broadside';
export const raidAttackLabel=(id:string)=>({broadside:'측면 일제 포격',tentacles:'촉수 휘두르기',serpent:'몸을 비틀며 돌진',ram:'몸통 돌진 · 꼬리 내려치기',autocannon:'잔존 자동 함포 사격'}[raidAttack(id)]);

// Only the presentation is interpolated. Saved round outcomes, damage and rewards
// remain authoritative; no animation frame writes back to the real fleet.
export function raidMoment(run:RaidRun,now:number){
 const elapsed=Math.max(0,now-run.startedAt),duration=run.endsAt-run.startedAt;
 const next=run.frames.findIndex(f=>f.at>now);
 if(next<0){const last=run.frames.at(-1);return {ships:last?.ships??run.initial,total:last?.total??0,round:run.frames.length,elapsed,duration,phase:'withdrawal' as const};}
 const current=run.frames[next],previous=run.frames[next-1],from=previous?.ships??run.initial;
 const start=previous?.at??run.startedAt+RAID_OPENING_MS,p=Math.max(0,Math.min(1,(now-start)/Math.max(1,current.at-start)));
 return {ships:from.map(x=>{const to=current.ships.find(y=>y.id===x.id)??x;return {...x,hp:Math.ceil(x.hp+(to.hp-x.hp)*p),crew:Math.ceil(x.crew+(to.crew-x.crew)*p)};}),total:(previous?.total??0)+Math.floor(current.damage*p),round:next+1,elapsed,duration,phase:elapsed<RAID_OPENING_MS?'approach' as const:'engaged' as const};
}
