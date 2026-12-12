// Parent-company support coupons for the open save. The feed comes from the runtime's read-only env.PARENT_SUPPORT
// (website, desktop launcher); without it the answer is {available:false} and the screen stays hidden.
// A claim re-reads the feed and the save on the server and writes both the money and the receipt in one save.
import {env} from 'cloudflare:workers';
import {json,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {requireCareerAccess} from '@/lib/account-access';
import {validateGame} from '@/lib/saves';
import {loadFeed} from '@/lib/parent-support-client';
import {couponList,decideCoupon} from '@/lib/parent-support';
export const dynamic='force-dynamic';
type Context={params:Promise<{slot:string}>};
const feed=()=>loadFeed(env as unknown as {PARENT_SUPPORT?:unknown});
export async function GET(request:Request,context:Context){
 return withSaveAccount(request,async(store,user)=>{
  const slot=slotNumber((await context.params).slot),f=await feed();if(!f)return json({available:false,coupons:[]});
  const loaded=await store.load(user.userId,slot);requireCareerAccess(loaded.game,user.isDeveloper);
  return json({available:true,issuer:{company:f.issuer.company,week:f.issuer.week},coupons:couponList(f,loaded.game,slot)});
 });
}
export async function POST(request:Request,context:Context){
 return withSaveAccount(request,async(store,user)=>{
  const slot=slotNumber((await context.params).slot),revision=revisionOf(request);
  const text=await request.text();if(text.length>1000)throw new SaveError(400,'잘못된 요청입니다.');
  let id:string,decision:'claim'|'decline';try{const b=JSON.parse(text);id=b.id;decision=b.decision;if(typeof id!=='string'||id.length>120||!['claim','decline'].includes(decision))throw Error();}catch{throw new SaveError(400,'지원 약정과 처리 방식을 확인하세요.');}
  const f=await feed();if(!f)throw new SaveError(409,'지원 약정을 확인할 수 없습니다. 스포츠 엠파이어와 같은 실행 환경에서 다시 시도하세요.');
  const loaded=await store.load(user.userId,slot);requireCareerAccess(loaded.game,user.isDeveloper);
  if(loaded.slot.revision!==revision)throw new SaveError(409,'다른 창이나 기기에서 이 슬롯이 변경되었습니다. 최신 저장을 불러오세요.');
  const game=validateGame(loaded.game);
  try{decideCoupon(game,f,slot,id,decision);}catch(e){throw new SaveError(409,(e as Error).message);}
  game.updated=new Date().toISOString();
  // the revision check makes the receipt and the money one atomic write; a second click finds the receipt and is refused
  return json({slot:await store.update(user.userId,slot,revision,game),game});
 });
}
