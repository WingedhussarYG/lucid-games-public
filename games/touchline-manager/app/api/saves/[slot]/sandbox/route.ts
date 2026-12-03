import { json, gameJson, revisionOf, slotNumber, withSaveAccount } from '@/lib/save-api';
import { SaveError } from '@/lib/save-store';
import { sandboxRecruit } from '@/lib/career';
import { validateGame } from '@/lib/saves';
export const dynamic='force-dynamic';
export async function POST(request:Request,context:{params:Promise<{slot:string}>}){
 return withSaveAccount(request,async(store,user)=>{
  const slot=slotNumber((await context.params).slot),revision=revisionOf(request);
  const body=await request.text();if(body.length>2000)throw new SaveError(400,'잘못된 영입 요청입니다.');
  let pid:string;try{pid=JSON.parse(body).playerId;if(typeof pid!=='string'||pid.length>100)throw Error();}catch{throw new SaveError(400,'선수 ID를 확인하세요.');}
  const loaded=await store.load(user.userId,slot);
  if(!loaded.game.career?.sandbox)throw new SaveError(403,'샌드박스 커리어 전용 기능입니다.');
  if(loaded.slot.revision!==revision)throw new SaveError(409,'다른 기기에서 저장이 변경되었습니다. 최신 슬롯을 불러오세요.');
  let game;try{game=validateGame(sandboxRecruit(validateGame(loaded.game),pid));}catch(e){throw new SaveError(400,(e as Error).message);}
  game.updated=new Date().toISOString();
  return gameJson(request,{slot:await store.update(user.userId,slot,revision,game),game});
 });
}
