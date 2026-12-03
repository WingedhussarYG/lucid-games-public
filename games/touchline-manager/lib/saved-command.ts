import type {Game} from './game';
import {SaveError, type SaveStore} from './save-store';

// Bind a retry to its original account, slot, revision and command. This also
// protects older clients which do not send an explicit idempotency header.
export async function commandOperation(owner:string,slot:number,revision:string,command:unknown) {
  const bytes=new TextEncoder().encode(JSON.stringify([owner,slot,revision,command]));
  const digest=await crypto.subtle.digest('SHA-256',bytes);
  const hex=Array.from(new Uint8Array(digest),b=>b.toString(16).padStart(2,'0')).join('').slice(0,32);
  return `${hex.slice(0,8)}-${hex.slice(8,12)}-${hex.slice(12,16)}-${hex.slice(16,20)}-${hex.slice(20)}`;
}

export async function runSavedCommand<C>(store:SaveStore,owner:string,slot:number,revision:string,command:C,authorize:(game:Game)=>void,execute:(game:Game,command:C)=>Game) {
  const loaded=await store.load(owner,slot);
  authorize(loaded.game);
  const operation=await commandOperation(owner,slot,revision,command);
  if(loaded.slot.revision===operation)return loaded;
  // Reject stale work before simulating a match or advancing the calendar.
  if(loaded.slot.revision!==revision)throw new SaveError(409,'다른 창이나 기기에서 이 슬롯이 변경되었습니다.');
  let game:Game;
  // The route validates the command result and builds its media once before storage.
  try { game=execute(loaded.game,command); }
  catch(error) { throw new SaveError(400,error instanceof Error?error.message:'경기 명령을 확인하세요.'); }
  const result=await store.updateResult(owner,slot,revision,game,operation);
  // A concurrent retry can compute a different clock/seed. Always return the
  // winning stored state in that case, never the discarded local calculation.
  if(result.replayed)return store.load(owner,slot);
  return {game,slot:result.slot};
}
