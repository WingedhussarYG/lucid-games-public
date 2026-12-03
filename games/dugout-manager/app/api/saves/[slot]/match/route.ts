import {continuation} from '@/lib/match-client';
import {calendarBudget} from '@/lib/calendar-budget';
import {commandOperation} from '@/lib/saved-command';
import {json,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {requireCareerAccess} from '@/lib/account-access';
import {commandMatch,isLiveMatchCommand,type MatchCommand} from '@/lib/match-clock';
import {validateGame,validateMatch} from '@/lib/saves';
export const dynamic='force-dynamic';
export async function POST(request:Request,context:{params:Promise<{slot:string}>}){
 return withSaveAccount(request,async(store,user)=>{
  const slot=slotNumber((await context.params).slot),revision=revisionOf(request);
  const supplied=request.headers.get('x-dugout-operation');
  if(supplied&&!/^[a-f0-9-]{36}$/.test(supplied))throw new SaveError(400,'경기 요청 번호를 확인하세요.');
  const calendar=request.headers.get('x-dugout-match')==='calendar-cursor';
  const compact=request.headers.get('x-dugout-match')==='live';
  const reader=request.body?.getReader();if(!reader)throw new SaveError(400,'경기 명령이 없습니다.');
  let text='';const decoder=new TextDecoder();
  try{for(;;){const {done,value}=await reader.read();if(done)break;text+=decoder.decode(value,{stream:true});if(text.length>1024){await reader.cancel();throw new SaveError(413,'경기 명령이 너무 큽니다.');}}}finally{reader.releaseLock();}
  let cmd:MatchCommand;try{cmd=JSON.parse(text);}catch{throw new SaveError(400,'경기 명령을 확인하세요.');}
  const operation=supplied||await commandOperation(user.userId,slot,revision,cmd);
  const loaded=await store.load(user.userId,slot);requireCareerAccess(loaded.game,user.isDeveloper);
  if(loaded.slot.revision===operation)return json(compact?{slot:loaded.slot,match:loaded.game.match}:loaded);
  if(loaded.slot.revision!==revision)throw new SaveError(409,'다른 창이나 기기에서 이 슬롯이 변경되었습니다. 저장을 다시 불러오세요.');
  let game,live=false;
  try{live=isLiveMatchCommand(loaded.game,cmd);game=commandMatch(loaded.game,cmd,Date.now(),calendar?calendarBudget(loaded.game):1);if(live)game.match=validateMatch(game.match);else game=validateGame(game);}
  catch(e){throw new SaveError(400,(e as Error).message);}
  if(live){const saved=await store.updateMatch(user.userId,slot,revision,game,operation);return json(compact?saved:{slot:saved.slot,game:{...game,match:saved.match}});}
  const saved=await store.updateResult(user.userId,slot,revision,game,operation);
  // Read the committed winner if two identical retries arrived together.
  if(calendar&&!saved.replayed){
   const next=continuation(loaded.game,game,cmd);
   if(next)return json({slot:saved.slot,continueWith:next});
   return json({slot:saved.slot,game,calendarComplete:true});
  }
  return json(saved.replayed?await store.load(user.userId,slot):{game,slot:saved.slot});
 });
}
