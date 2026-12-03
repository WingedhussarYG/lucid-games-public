import type {Game} from './game.ts';
import {refreshDiplomacy,protectionRemaining} from './nations.ts';
export const REFUSAL_COOLDOWN_MS=10*60*1000;
export const refusalKey=(attacker:string,defenderFleet:string)=>JSON.stringify([attacker,defenderFleet]);
export function attackBlockedUntil(s:Game,attacker:string,defenderFleet=s.activeFleet){return s.refusalBlocks[refusalKey(attacker,defenderFleet)]??0;}

// Shared authoritative gate for AI and a future multiplayer server. The server
// must supply a stable authenticated attacker fleet ID, never a client contact ID.
// Defender account identity is implicit in its separate save namespace.
export function incomingAttack(s:Game,attacker:string,now:number,defenderFleet=s.activeFleet){
 refreshDiplomacy(s,now);
 s.refusalBlocks=Object.fromEntries(Object.entries(s.refusalBlocks).filter(([,until])=>until>now));
 const key=refusalKey(attacker,defenderFleet),until=s.refusalBlocks[key]??0;
 if(until>now)return {allowed:false,reason:'cooldown' as const,until};
 if(s.protectionEnabled&&protectionRemaining(s,now)>0){
  s.protectionUsed++;s.refusalBlocks[key]=now+REFUSAL_COOLDOWN_MS;
  return {allowed:false,reason:'refused' as const,until:s.refusalBlocks[key]};
 }
 return {allowed:true,reason:'allowed' as const,until:0};
}
