// Pending parent-company support coupons for one save (scratch spec support-coupon-spec.md §5.1). Read-only: the
// channel env.PARENT_SUPPORT is provided by the launcher/web runtime; without it the answer is {feed:null} and the
// club game hides the feature. Claiming happens in the game state and is saved with the normal save.
import {env} from 'cloudflare:workers';
import {json,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {loadFeed,visibleCoupons} from '@/lib/parent-support-client';
import {EDITION} from '@/lib/support-edition';
import {GAME_ID,FACILITY_KEYS} from '@/lib/parent-support';
export const dynamic='force-dynamic';
export async function GET(r:Request){return withSaveAccount(r,async()=>{
 const q=new URL(r.url).searchParams,slot=slotNumber(q.get('slot')||''),club=q.get('club')||'',mode=q.get('mode');
 if(!club||club.length>160||(mode!=='player'&&mode!=='sandbox'))throw new SaveError(400,'요청을 확인하세요.');
 const feed=await loadFeed(env as unknown as {PARENT_SUPPORT?:unknown});
 if(!feed)return json({feed:null});
 return json({feed:{...feed,coupons:visibleCoupons(feed,{edition:EDITION,game:GAME_ID,mode,slot,clubId:club,owned:true,facilityKeys:FACILITY_KEYS})}});
});}
