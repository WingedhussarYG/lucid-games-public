// Pending support coupons from Sports Empire on this device, read through the runtime's read-only channel
// (env.PARENT_SUPPORT). Without the channel, or when it fails, the answer is {feed:null} and the game hides the feature.
import {env} from 'cloudflare:workers';
import {getPlayerUser} from '@/app/player-identity';
import {loadFeed} from '@/lib/parent-support-client';
export const dynamic='force-dynamic';
const json=(body:unknown)=>Response.json(body,{headers:{'Cache-Control':'no-store'}});
export async function GET(){
 try{const user=await getPlayerUser();if(!user)return json({feed:null});return json({feed:await loadFeed(env as unknown as {PARENT_SUPPORT?:unknown})});}
 catch{return json({feed:null});}
}
