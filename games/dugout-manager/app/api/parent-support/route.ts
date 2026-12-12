// Support coupons waiting for this game (read-only). The runtime that hosts the game (website, desktop launcher)
// provides env.PARENT_SUPPORT; without it the answer is {feed:null} and the screen shows nothing.
import {env} from 'cloudflare:workers';
import {json} from '@/lib/save-api';
import {loadFeed} from '@/lib/parent-support-client';
import {SUPPORT_GAME} from '@/lib/parent-support';
export const dynamic='force-dynamic';
export async function GET(){
 const feed=await loadFeed(env as unknown as {PARENT_SUPPORT?:unknown});
 return json({feed:feed?{...feed,coupons:feed.coupons.filter(c=>c.game===SUPPORT_GAME)}:null});
}
